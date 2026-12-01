package authz

import (
	"github.com/gin-gonic/gin"

	"github.com/icon-manager/backend/internal/httpx"
)

func resolve(c *gin.Context, r *Resolver) (Snapshot, bool) {
	snap := r.Snapshot(httpx.UserID(c))
	if !snap.Exists || snap.Status != 1 {
		httpx.Fail(c, httpx.ErrUnauthorized("账号已禁用或不存在"))
		return snap, false
	}
	c.Set(httpx.CtxRole, snap.Role)
	c.Set(httpx.CtxUsername, snap.Username)
	return snap, true
}

// RequirePerm demands every listed permission; admin bypasses.
func RequirePerm(r *Resolver, codes ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		snap, ok := resolve(c, r)
		if !ok {
			return
		}
		if snap.IsAdmin() {
			c.Next()
			return
		}
		for _, code := range codes {
			if !snap.Has(code) {
				httpx.Fail(c, httpx.ErrForbidden("无权限执行此操作"))
				return
			}
		}
		c.Next()
	}
}

// RequireAnyPerm demands at least one listed permission; admin bypasses.
func RequireAnyPerm(r *Resolver, codes ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		snap, ok := resolve(c, r)
		if !ok {
			return
		}
		if snap.IsAdmin() {
			c.Next()
			return
		}
		for _, code := range codes {
			if snap.Has(code) {
				c.Next()
				return
			}
		}
		httpx.Fail(c, httpx.ErrForbidden("无权限执行此操作"))
	}
}