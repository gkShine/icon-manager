package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/icon-manager/backend/internal/api"
	"github.com/icon-manager/backend/internal/auth"
	"github.com/icon-manager/backend/internal/config"
	"github.com/icon-manager/backend/internal/db"
	"github.com/icon-manager/backend/internal/httpx"
	"github.com/icon-manager/backend/internal/storage"
	"github.com/icon-manager/backend/internal/taskq"
	"github.com/icon-manager/backend/internal/webui"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})))

	cfg, err := config.Load()
	if err != nil {
		slog.Error("config load failed", "error", err)
		os.Exit(1)
	}
	slog.Info("starting icon-manager api", "env", cfg.AppEnv, "addr", cfg.APIAddr, "db", cfg.RedactedDSN())

	gdb, err := db.Connect(cfg)
	if err != nil {
		slog.Error("database init failed", "error", err)
		os.Exit(1)
	}
	if err := db.SeedRBAC(gdb); err != nil {
		slog.Error("seed rbac failed", "error", err)
		os.Exit(1)
	}
	if err := db.SeedAdmin(gdb, cfg); err != nil {
		slog.Error("seed admin failed", "error", err)
		os.Exit(1)
	}

	store, err := storage.NewLocal(cfg.StorageRoot)
	if err != nil {
		slog.Error("storage init failed", "error", err)
		os.Exit(1)
	}

	if cfg.AppEnv == "prod" {
		gin.SetMode(gin.ReleaseMode)
	}
	authMgr := auth.NewManager(cfg.JWTSecret, cfg.JWTTTLHours)
	queue := taskq.New(gdb)

	reaperCtx, stopReaper := context.WithCancel(context.Background())
	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-reaperCtx.Done():
				return
			case <-ticker.C:
				queue.ReapExpired()
			}
		}
	}()

	r := gin.New()
	// prod 下 api 仅绑定宿主机回环端口（compose 127.0.0.1:8080），由外部 nginx 反代并缓存静态资源；nginx 覆写 X-Real-IP 为真实客户端地址。
	if cfg.AppEnv == "prod" {
		r.TrustedPlatform = "X-Real-IP"
	}
	r.Use(httpx.Recover(), httpx.RequestIDMiddleware())
	if cfg.AppEnv == "dev" {
		r.Use(httpx.CORS("http://localhost:5173"))
	}
	r.MaxMultipartMemory = 8 << 20

	api.Register(r, api.Deps{Cfg: cfg, DB: gdb, Store: store, Auth: authMgr, Queue: queue})
	webui.Register(r)

	srv := &http.Server{
		Addr:              cfg.APIAddr,
		Handler:           r,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		slog.Info("api listening", "addr", cfg.APIAddr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("server error", "error", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	slog.Info("shutting down")
	stopReaper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		slog.Error("shutdown error", "error", err)
	}
}