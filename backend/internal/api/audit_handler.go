package api

import (
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/icon-manager/backend/internal/authz"
	"github.com/icon-manager/backend/internal/httpx"
	"github.com/icon-manager/backend/internal/service"
)

func registerAuditRoutes(g *gin.RouterGroup, d Deps) {
	h := &auditHandler{svc: service.NewAuditService(d.DB)}
	g.GET("/audit/logs", authz.RequirePerm(d.Resolver, "audit:view"), h.list)
}

type auditHandler struct{ svc *service.AuditService }

func (h *auditHandler) list(c *gin.Context) {
	p := httpx.ParsePagination(c)
	f := service.AuditFilter{
		Operation:    c.Query("operation"),
		ResourceType: c.Query("resource_type"),
	}
	if s := c.Query("user_id"); s != "" {
		f.UserID, _ = strconv.ParseUint(s, 10, 64)
	}
	f.Start = parseTimeParam(c.Query("start"), false)
	f.End = parseTimeParam(c.Query("end"), true)
	items, total, e := h.svc.List(f, p.Page, p.PageSize)
	if e != nil {
		httpx.Fail(c, e)
		return
	}
	httpx.Paged(c, items, p.Page, p.PageSize, total)
}

// parseTimeParam accepts RFC3339 or YYYY-MM-DD; date-only end is exclusive (+1 day).
func parseTimeParam(s string, end bool) *time.Time {
	if s == "" {
		return nil
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return &t
	}
	if t, err := time.Parse("2006-01-02", s); err == nil {
		if end {
			t = t.Add(24 * time.Hour)
		}
		return &t
	}
	return nil
}