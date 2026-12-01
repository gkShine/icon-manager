package api

import (
	"errors"
	"sort"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/icon-manager/backend/internal/auth"
	"github.com/icon-manager/backend/internal/httpx"
	"github.com/icon-manager/backend/internal/model"
	"github.com/icon-manager/backend/internal/validation"
)

func registerAuthRoutes(public, authed *gin.RouterGroup, d Deps) {
	h := &authHandler{d: d}
	public.POST("/auth/login", h.login)
	authed.GET("/auth/me", h.me)
	authed.POST("/auth/change-password", h.changePassword)
}

type authHandler struct{ d Deps }

type loginReq struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func (h *authHandler) userPayload(u model.AppUser) gin.H {
	snap := h.d.Resolver.Snapshot(u.ID)
	perms := make([]string, 0, len(snap.Perms))
	for code := range snap.Perms {
		perms = append(perms, code)
	}
	sort.Strings(perms)
	roleName := u.Role
	var role model.AppRole
	if h.d.DB.Where("code = ?", u.Role).First(&role).Error == nil {
		roleName = role.Name
	}
	return gin.H{
		"id":            u.ID,
		"username":      u.Username,
		"role":          u.Role,
		"role_name":     roleName,
		"display_name":  u.DisplayName,
		"email":         u.Email,
		"status":        u.Status,
		"last_login_at": u.LastLoginAt,
		"created_at":    u.CreatedAt,
		"permissions":   perms,
	}
}

func (h *authHandler) login(c *gin.Context) {
	var req loginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Fail(c, httpx.ErrValidation("用户名和密码必填"))
		return
	}
	var user model.AppUser
	if err := h.d.DB.Where("username = ?", req.Username).First(&user).Error; err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			httpx.Fail(c, httpx.ErrInternal("数据库不可用，请稍后重试"))
			return
		}
		h.d.Audit.Log(0, req.Username, "login:fail", "auth", 0, "用户名不存在", c.ClientIP())
		httpx.Fail(c, httpx.ErrUnauthorized("用户名或密码错误"))
		return
	}
	if !auth.CheckPassword(user.PasswordHash, req.Password) {
		h.d.Audit.Log(user.ID, user.Username, "login:fail", "auth", user.ID, "密码错误", c.ClientIP())
		httpx.Fail(c, httpx.ErrUnauthorized("用户名或密码错误"))
		return
	}
	if user.Status != 1 {
		h.d.Audit.Log(user.ID, user.Username, "login:fail", "auth", user.ID, "账号已禁用", c.ClientIP())
		httpx.Fail(c, httpx.ErrForbidden("账号已禁用，请联系管理员"))
		return
	}
	now := time.Now().UTC()
	h.d.DB.Model(&user).Update("last_login_at", now)
	user.LastLoginAt = &now
	h.d.Resolver.InvalidateUser(user.ID)
	token, err := h.d.Auth.Sign(user.ID, user.Username, user.Role)
	if err != nil {
		httpx.Fail(c, httpx.ErrInternal("令牌签发失败"))
		return
	}
	h.d.Audit.Log(user.ID, user.Username, "login", "auth", user.ID, "登录成功", c.ClientIP())
	httpx.Success(c, gin.H{"token": token, "user": h.userPayload(user)})
}

func (h *authHandler) me(c *gin.Context) {
	var user model.AppUser
	if err := h.d.DB.First(&user, httpx.UserID(c)).Error; err != nil {
		httpx.Fail(c, httpx.ErrUnauthorized("用户不存在"))
		return
	}
	if user.Status != 1 {
		httpx.Fail(c, httpx.ErrUnauthorized("账号已禁用"))
		return
	}
	httpx.Success(c, h.userPayload(user))
}

type changePasswordReq struct {
	OldPassword string `json:"old_password" binding:"required"`
	NewPassword string `json:"new_password" binding:"required"`
}

func (h *authHandler) changePassword(c *gin.Context) {
	var req changePasswordReq
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Fail(c, httpx.ErrValidation("old_password 和 new_password 必填"))
		return
	}
	var user model.AppUser
	if err := h.d.DB.First(&user, httpx.UserID(c)).Error; err != nil {
		httpx.Fail(c, httpx.ErrUnauthorized("用户不存在"))
		return
	}
	if !auth.CheckPassword(user.PasswordHash, req.OldPassword) {
		httpx.Fail(c, httpx.ErrValidation("原密码错误"))
		return
	}
	if !validation.PasswordValid(req.NewPassword) {
		httpx.Fail(c, httpx.ErrValidation("密码至少 8 位，且包含字母和数字"))
		return
	}
	hash, err := auth.HashPassword(req.NewPassword)
	if err != nil {
		httpx.Fail(c, httpx.ErrInternal("密码加密失败"))
		return
	}
	if err := h.d.DB.Model(&user).Update("password_hash", hash).Error; err != nil {
		httpx.Fail(c, httpx.ErrInternal("修改密码失败"))
		return
	}
	h.d.Resolver.InvalidateUser(user.ID)
	h.d.Audit.Log(user.ID, user.Username, "password:change", "auth", user.ID, "修改密码", c.ClientIP())
	httpx.Success(c, gin.H{"changed": true})
}