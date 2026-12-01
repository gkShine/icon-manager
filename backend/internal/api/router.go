package api

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/icon-manager/backend/internal/auth"
	"github.com/icon-manager/backend/internal/authz"
	"github.com/icon-manager/backend/internal/config"
	"github.com/icon-manager/backend/internal/httpx"
	"github.com/icon-manager/backend/internal/service"
	"github.com/icon-manager/backend/internal/storage"
	"github.com/icon-manager/backend/internal/taskq"
)

type Deps struct {
	Cfg      *config.Config
	DB       *gorm.DB
	Store    *storage.Local
	Auth     *auth.Manager
	Queue    *taskq.Queue
	Resolver *authz.Resolver
	Audit    *service.AuditService
}

func Register(r *gin.Engine, d Deps) {
	d.Resolver = authz.NewResolver(d.DB)
	d.Audit = service.NewAuditService(d.DB)

	v1 := r.Group("/api/v1")
	v1.GET("/healthz", func(c *gin.Context) {
		sqlDB, err := d.DB.DB()
		dbOK := "ok"
		if err != nil || sqlDB.Ping() != nil {
			dbOK = "error"
		}
		httpx.Success(c, gin.H{"status": "ok", "db": dbOK})
	})

	authed := v1.Group("")
	authed.Use(httpx.Auth(d.Auth))
	authed.GET("/ping", func(c *gin.Context) {
		httpx.Success(c, gin.H{"pong": true, "user_id": httpx.UserID(c)})
	})

	registerAuthRoutes(v1, authed, d)
	registerLibraryRoutes(authed, d)
	registerIconRoutes(authed, d)
	registerCategoryRoutes(authed, d)
	registerTagRoutes(authed, d)
	registerFavoriteRoutes(authed, d)
	registerDashboardRoutes(authed, d)
	registerSourceRoutes(authed, d)
	registerImportRoutes(authed, d)
	registerExportRoutes(authed, d)
	registerTaskRoutes(authed, d)
	registerUserRoutes(authed, d)
	registerRoleRoutes(authed, d)
	registerAuditRoutes(authed, d)
}