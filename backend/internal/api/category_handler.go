package api

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/icon-manager/backend/internal/authz"
	"github.com/icon-manager/backend/internal/httpx"
	"github.com/icon-manager/backend/internal/service"
)

func registerCategoryRoutes(g *gin.RouterGroup, d Deps) {
	h := &categoryHandler{svc: service.NewCategoryService(d.DB)}
	view := authz.RequirePerm(d.Resolver, "category:view")
	manage := authz.RequirePerm(d.Resolver, "category:manage")
	g.GET("/categories", view, h.tree)
	g.POST("/categories", manage, auditMw(d, "category:create", "category"), h.create)
	g.PUT("/categories/sort", manage, auditMw(d, "category:sort", "category"), h.sort)
	g.PUT("/categories/:id", manage, auditMw(d, "category:update", "category"), h.update)
	g.DELETE("/categories/:id", manage, auditMw(d, "category:delete", "category"), h.delete)
}

type categoryHandler struct{ svc *service.CategoryService }

func (h *categoryHandler) tree(c *gin.Context) {
	libID, _ := strconv.ParseUint(c.Query("library_id"), 10, 64)
	nodes, e := h.svc.Tree(libID)
	if e != nil {
		httpx.Fail(c, e)
		return
	}
	httpx.Success(c, nodes)
}

func (h *categoryHandler) create(c *gin.Context) {
	var in service.CategoryInput
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Fail(c, httpx.ErrValidation("请求体无效"))
		return
	}
	cat, e := h.svc.Create(in)
	if e != nil {
		httpx.Fail(c, e)
		return
	}
	httpx.Created(c, cat)
}

func (h *categoryHandler) update(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	var in service.CategoryInput
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Fail(c, httpx.ErrValidation("请求体无效"))
		return
	}
	cat, e := h.svc.Update(id, in)
	if e != nil {
		httpx.Fail(c, e)
		return
	}
	httpx.Success(c, cat)
}

func (h *categoryHandler) delete(c *gin.Context) {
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

func (h *categoryHandler) sort(c *gin.Context) {
	var items []service.SortItem
	if err := c.ShouldBindJSON(&items); err != nil {
		httpx.Fail(c, httpx.ErrValidation("请求体无效"))
		return
	}
	if e := h.svc.Sort(items); e != nil {
		httpx.Fail(c, e)
		return
	}
	httpx.Success(c, gin.H{"sorted": len(items)})
}