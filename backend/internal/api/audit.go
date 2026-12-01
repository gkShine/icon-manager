package api

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/icon-manager/backend/internal/httpx"
)

// auditMw records successful mutations after the handler chain completes.
func auditMw(d Deps, operation, resourceType string) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
		if c.Writer.Status() >= 400 {
			return
		}
		var rid uint64
		if v := c.Param("id"); v != "" {
			rid, _ = strconv.ParseUint(v, 10, 64)
		}
		d.Audit.Log(httpx.UserID(c), httpx.Username(c), operation, resourceType, rid,
			c.Request.Method+" "+c.FullPath(), c.ClientIP())
	}
}