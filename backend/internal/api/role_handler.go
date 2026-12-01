package api

import (
	"github.com/gin-gonic/gin"

	"github.com/icon-manager/backend/internal/authz"
	"github.com/icon-manager/backend/internal/httpx"
	"github.com/icon-manager/backend/internal/service"
)

func registerRoleRoutes(g *gin.RouterGroup, d Deps) {
	h := &roleHandler{svc: service.NewRoleService(d.DB, d.Resolver)}
	read := authz.RequireAnyPerm(d.Resolver, "user:manage", "role:manage")
	write := authz.RequirePerm(d.Resolver, "role:manage")
	g.GET("/roles", read, h.list)
	g.GET("/roles/:id", read, h.get)
	g.POST("/roles", write, auditMw(d, "role:create", "role"), h.create)
	g.PUT("/roles/:id", write, auditMw(d, "role:update", "role"), h.update)
	g.DELETE("/roles/:id", write, auditMw(d, "role:delete", "role"), h.delete)
	g.GET("/permissions", write, h.catalog)
}

type roleHandler struct{ svc *service.RoleService }

func (h *roleHandler) list(c *gin.Context) {
	items, e := h.svc.List()
	if e != nil {
		httpx.Fail(c, e)
		return
	}
	httpx.Success(c, items)
}

func (h *roleHandler) get(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	v, e := h.svc.Get(id)
	if e != nil {
		httpx.Fail(c, e)
		return
	}
	httpx.Success(c, v)
}

func (h *roleHandler) create(c *gin.Context) {
	var in service.RoleInput
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Fail(c, httpx.ErrValidation("请求体无效"))
		return
	}
	v, e := h.svc.Create(in)
	if e != nil {
		httpx.Fail(c, e)
		return
	}
	httpx.Created(c, v)
}

func (h *roleHandler) update(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	var in service.RoleUpdateInput
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Fail(c, httpx.ErrValidation("请求体无效"))
		return
	}
	v, e := h.svc.Update(id, in)
	if e != nil {
		httpx.Fail(c, e)
		return
	}
	httpx.Success(c, v)
}

func (h *roleHandler) delete(c *gin.Context) {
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

func (h *roleHandler) catalog(c *gin.Context) {
	httpx.Success(c, h.svc.Catalog())
}