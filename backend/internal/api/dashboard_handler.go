package api

import (
	"github.com/gin-gonic/gin"

	"github.com/icon-manager/backend/internal/authz"
	"github.com/icon-manager/backend/internal/httpx"
	"github.com/icon-manager/backend/internal/service"
)

func registerDashboardRoutes(g *gin.RouterGroup, d Deps) {
	h := &dashboardHandler{svc: service.NewDashboardService(d.DB)}
	g.GET("/dashboard/stats", authz.RequirePerm(d.Resolver, "dashboard:view"), h.stats)
}

type dashboardHandler struct{ svc *service.DashboardService }

func (h *dashboardHandler) stats(c *gin.Context) {
	st, e := h.svc.Stats(httpx.UserID(c))
	if e != nil {
		httpx.Fail(c, e)
		return
	}
	httpx.Success(c, st)
}