package api

import (
	"github.com/gin-gonic/gin"

	"github.com/icon-manager/backend/internal/authz"
	"github.com/icon-manager/backend/internal/httpx"
	"github.com/icon-manager/backend/internal/service"
)

func registerTagRoutes(g *gin.RouterGroup, d Deps) {
	h := &tagHandler{svc: service.NewTagService(d.DB)}
	view := authz.RequirePerm(d.Resolver, "tag:view")
	manage := authz.RequirePerm(d.Resolver, "tag:manage")
	g.GET("/tags", view, h.list)
	g.POST("/tags", manage, auditMw(d, "tag:create", "tag"), h.create)
	g.PUT("/tags/:id", manage, auditMw(d, "tag:update", "tag"), h.update)
	g.DELETE("/tags/:id", manage, auditMw(d, "tag:delete", "tag"), h.delete)
}

type tagHandler struct{ svc *service.TagService }

type tagReq struct {
	Name string `json:"name" binding:"required"`
}

func (h *tagHandler) list(c *gin.Context) {
	tags, e := h.svc.List()
	if e != nil {
		httpx.Fail(c, e)
		return
	}
	httpx.Success(c, tags)
}

func (h *tagHandler) create(c *gin.Context) {
	var req tagReq
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Fail(c, httpx.ErrValidation("名称必填"))
		return
	}
	tag, e := h.svc.Create(req.Name)
	if e != nil {
		httpx.Fail(c, e)
		return
	}
	httpx.Created(c, tag)
}

func (h *tagHandler) update(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	var req tagReq
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Fail(c, httpx.ErrValidation("名称必填"))
		return
	}
	tag, e := h.svc.Update(id, req.Name)
	if e != nil {
		httpx.Fail(c, e)
		return
	}
	httpx.Success(c, tag)
}

func (h *tagHandler) delete(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	if e := h.svc.Delete(id); e != nil {
		httpx.Fail(c, e)
		return
	}
	httpx.Success(c, gin.H{"deleted": id})
}