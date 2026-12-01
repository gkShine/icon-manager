package httpx

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

const ctxRequestID = "request_id"

// Success writes the standard success envelope {data, meta:{request_id}}.
func Success(c *gin.Context, data any) {
	c.JSON(http.StatusOK, gin.H{
		"data": data,
		"meta": gin.H{"request_id": RequestID(c)},
	})
}

// Created writes a 201 success envelope.
func Created(c *gin.Context, data any) {
	c.JSON(http.StatusCreated, gin.H{
		"data": data,
		"meta": gin.H{"request_id": RequestID(c)},
	})
}

// Accepted writes a 202 success envelope (async task created).
func Accepted(c *gin.Context, data any) {
	c.JSON(http.StatusAccepted, gin.H{
		"data": data,
		"meta": gin.H{"request_id": RequestID(c)},
	})
}

// Paged writes a success envelope with pagination meta.
func Paged(c *gin.Context, list any, page, pageSize int, total int64) {
	c.JSON(http.StatusOK, gin.H{
		"data": list,
		"meta": gin.H{
			"request_id": RequestID(c),
			"page":       page,
			"page_size":  pageSize,
			"total":      total,
		},
	})
}

// Fail writes the standard error envelope from an AppError.
func Fail(c *gin.Context, e *AppError) {
	c.AbortWithStatusJSON(e.HTTPStatus, gin.H{
		"code":       e.Code,
		"message":    e.Message,
		"details":    e.Details,
		"request_id": RequestID(c),
	})
}

// FailMsg is a convenience for internal errors without a catalog code.
func FailMsg(c *gin.Context, status int, code, message string) {
	Fail(c, &AppError{HTTPStatus: status, Code: code, Message: message})
}

func RequestID(c *gin.Context) string {
	if v, ok := c.Get(ctxRequestID); ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}