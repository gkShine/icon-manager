package api

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/icon-manager/backend/internal/authz"
	"github.com/icon-manager/backend/internal/httpx"
	"github.com/icon-manager/backend/internal/service"
)

func registerFavoriteRoutes(g *gin.RouterGroup, d Deps) {
	h := &favoriteHandler{svc: service.NewFavoriteService(d.DB)}
	use := authz.RequirePerm(d.Resolver, "favorite:use")
	g.GET("/favorites", use, h.list)
	g.POST("/favorites", use, h.add)
	g.DELETE("/favorites/:icon_id", use, h.remove)
	g.GET("/recent-icons", use, h.recent)
}

type favoriteHandler struct{ svc *service.FavoriteService }

func (h *favoriteHandler) list(c *gin.Context) {
	p := httpx.ParsePagination(c)
	views, total, e := h.svc.List(httpx.UserID(c), p.Page, p.PageSize)
	if e != nil {
		httpx.Fail(c, e)
		return
	}
	httpx.Paged(c, views, p.Page, p.PageSize, total)
}

type favReq struct {
	IconID uint64 `json:"icon_id" binding:"required"`
}

func (h *favoriteHandler) add(c *gin.Context) {
	var req favReq
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Fail(c, httpx.ErrValidation("icon_id 必填"))
		return
	}
	if e := h.svc.Add(httpx.UserID(c), req.IconID); e != nil {
		httpx.Fail(c, e)
		return
	}
	httpx.Created(c, gin.H{"icon_id": req.IconID, "favorite": true})
}

func (h *favoriteHandler) remove(c *gin.Context) {
	iconID, err := strconv.ParseUint(c.Param("icon_id"), 10, 64)
	if err != nil || iconID == 0 {
		httpx.Fail(c, httpx.ErrBadRequest("无效的 icon_id"))
		return
	}
	if e := h.svc.Remove(httpx.UserID(c), iconID); e != nil {
		httpx.Fail(c, e)
		return
	}
	httpx.Success(c, gin.H{"icon_id": iconID, "favorite": false})
}

func (h *favoriteHandler) recent(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "30"))
	views, e := h.svc.Recent(httpx.UserID(c), limit)
	if e != nil {
		httpx.Fail(c, e)
		return
	}
	httpx.Success(c, views)
}