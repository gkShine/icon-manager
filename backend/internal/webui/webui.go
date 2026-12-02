package webui

import (
	"embed"
	"io/fs"
	"net/http"
	"path"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/icon-manager/backend/internal/httpx"
)

// 生产镜像由 Dockerfile 注入构建好的前端；源码 checkout 只有 dist/.gitkeep，
// 此时 Available()=false，本地开发继续走 Vite :5173。
//
//go:embed all:dist
var dist embed.FS

func Available() bool {
	_, err := fs.Stat(dist, "dist/index.html")
	return err == nil
}

func Register(r *gin.Engine) {
	if !Available() {
		return
	}
	sub, err := fs.Sub(dist, "dist")
	if err != nil {
		return
	}
	fileServer := http.FileServer(http.FS(sub))

	r.GET("/assets/*filepath", func(c *gin.Context) {
		c.Header("Cache-Control", "public, max-age=604800, immutable")
		fileServer.ServeHTTP(c.Writer, c.Request)
	})

	r.NoRoute(func(c *gin.Context) {
		p := c.Request.URL.Path
		if strings.HasPrefix(p, "/api/") {
			httpx.Fail(c, httpx.ErrNotFound("route not found"))
			return
		}
		if c.Request.Method != http.MethodGet && c.Request.Method != http.MethodHead {
			httpx.Fail(c, httpx.ErrNotFound("route not found"))
			return
		}
		if name := strings.TrimPrefix(path.Clean(p), "/"); name != "" && name != "." {
			if f, err := sub.Open(name); err == nil {
				st, statErr := f.Stat()
				f.Close()
				if statErr == nil && !st.IsDir() {
					c.Header("Cache-Control", "no-cache")
					fileServer.ServeHTTP(c.Writer, c.Request)
					return
				}
			}
		}
		index, err := fs.ReadFile(sub, "index.html")
		if err != nil {
			httpx.FailMsg(c, http.StatusInternalServerError, "UI_MISSING", "embedded index.html unreadable")
			return
		}
		c.Header("Cache-Control", "no-cache")
		c.Data(http.StatusOK, "text/html; charset=utf-8", index)
	})
}