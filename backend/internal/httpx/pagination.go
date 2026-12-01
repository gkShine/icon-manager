package httpx

import (
	"strconv"

	"github.com/gin-gonic/gin"
)

const (
	DefaultPageSize = 50
	MaxPageSize     = 200
)

type Pagination struct {
	Page     int
	PageSize int
	Offset   int
}

func ParsePagination(c *gin.Context) Pagination {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	if page < 1 {
		page = 1
	}
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", strconv.Itoa(DefaultPageSize)))
	if pageSize < 1 {
		pageSize = DefaultPageSize
	}
	if pageSize > MaxPageSize {
		pageSize = MaxPageSize
	}
	return Pagination{Page: page, PageSize: pageSize, Offset: (page - 1) * pageSize}
}

// SortField maps a client sort key to a safe column via allowlist.
func SortField(c *gin.Context, allowed map[string]string, def string) string {
	key := c.DefaultQuery("sort", def)
	if col, ok := allowed[key]; ok {
		return col
	}
	if col, ok := allowed[def]; ok {
		return col
	}
	return "id"
}