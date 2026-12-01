package api

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/icon-manager/backend/internal/authz"
	"github.com/icon-manager/backend/internal/httpx"
	"github.com/icon-manager/backend/internal/service"
)

func registerUserRoutes(g *gin.RouterGroup, d Deps) {
	h := &userHandler{svc: service.NewUserService(d.DB, d.Resolver)}
	perm := authz.RequirePerm(d.Resolver, "user:manage")
	g.GET("/users", perm, h.list)
	g.POST("/users", perm, auditMw(d, "user:create", "user"), h.create)
	g.PUT("/users/:id", perm, auditMw(d, "user:update", "user"), h.update)
	g.DELETE("/users/:id", perm, auditMw(d, "user:delete", "user"), h.delete)
	g.PUT("/users/:id/password", perm, auditMw(d, "user:reset_password", "user"), h.resetPassword)
}

type userHandler struct{ svc *service.UserService }

func (h *userHandler) list(c *gin.Context) {
	p := httpx.ParsePagination(c)
	f := service.UserFilter{Keyword: c.Query("keyword"), Role: c.Query("role")}
	if s := c.Query("status"); s != "" {
		if v, err := strconv.ParseInt(s, 10, 8); err == nil {
			st := int8(v)
			f.Status = &st
		}
	}
	items, total, e := h.svc.List(f, p.Page, p.PageSize)
	if e != nil {
		httpx.Fail(c, e)
		return
	}
	httpx.Paged(c, items, p.Page, p.PageSize, total)
}

func (h *userHandler) create(c *gin.Context) {
	var in service.UserCreateInput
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

func (h *userHandler) update(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	var in service.UserUpdateInput
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Fail(c, httpx.ErrValidation("请求体无效"))
		return
	}
	v, e := h.svc.Update(id, in, httpx.UserID(c))
	if e != nil {
		httpx.Fail(c, e)
		return
	}
	httpx.Success(c, v)
}

func (h *userHandler) delete(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	if e := h.svc.Delete(id, httpx.UserID(c)); e != nil {
		httpx.Fail(c, e)
		return
	}
	httpx.Success(c, gin.H{"deleted": id})
}

type resetPasswordReq struct {
	Password string `json:"password" binding:"required"`
}

func (h *userHandler) resetPassword(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	var req resetPasswordReq
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Fail(c, httpx.ErrValidation("password 必填"))
		return
	}
	if e := h.svc.ResetPassword(id, req.Password); e != nil {
		httpx.Fail(c, e)
		return
	}
	httpx.Success(c, gin.H{"reset": id})
}