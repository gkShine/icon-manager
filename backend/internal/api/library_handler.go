package api

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/icon-manager/backend/internal/authz"
	"github.com/icon-manager/backend/internal/httpx"
	"github.com/icon-manager/backend/internal/service"
)

func registerLibraryRoutes(g *gin.RouterGroup, d Deps) {
	h := &libraryHandler{svc: service.NewLibraryService(d.DB)}
	view := authz.RequirePerm(d.Resolver, "library:view")
	manage := authz.RequirePerm(d.Resolver, "library:manage")
	g.GET("/libraries", view, h.list)
	g.POST("/libraries", manage, auditMw(d, "library:create", "library"), h.create)
	g.GET("/libraries/:id", view, h.get)
	g.PUT("/libraries/:id", manage, auditMw(d, "library:update", "library"), h.update)
	g.DELETE("/libraries/:id", manage, auditMw(d, "library:delete", "library"), h.delete)
	g.GET("/libraries/:id/stats", view, h.stats)
}

type libraryHandler struct{ svc *service.LibraryService }

func parseID(c *gin.Context) (uint64, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		httpx.Fail(c, httpx.ErrBadRequest("无效的 ID"))
		return 0, false
	}
	return id, true
}

func (h *libraryHandler) list(c *gin.Context) {
	p := httpx.ParsePagination(c)
	items, total, e := h.svc.List(p.Page, p.PageSize, c.Query("keyword"))
	if e != nil {
		httpx.Fail(c, e)
		return
	}
	httpx.Paged(c, items, p.Page, p.PageSize, total)
}

func (h *libraryHandler) create(c *gin.Context) {
	var in service.LibraryInput
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Fail(c, httpx.ErrValidation("请求体无效"))
		return
	}
	lib, e := h.svc.Create(in, httpx.UserID(c))
	if e != nil {
		httpx.Fail(c, e)
		return
	}
	httpx.Created(c, lib)
}

func (h *libraryHandler) get(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	lib, e := h.svc.Get(id)
	if e != nil {
		httpx.Fail(c, e)
		return
	}
	httpx.Success(c, lib)
}

func (h *libraryHandler) update(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	var in service.LibraryInput
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Fail(c, httpx.ErrValidation("请求体无效"))
		return
	}
	lib, e := h.svc.Update(id, in)
	if e != nil {
		httpx.Fail(c, e)
		return
	}
	httpx.Success(c, lib)
}

func (h *libraryHandler) delete(c *gin.Context) {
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

func (h *libraryHandler) stats(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	st, e := h.svc.Stats(id)
	if e != nil {
		httpx.Fail(c, e)
		return
	}
	httpx.Success(c, st)
}