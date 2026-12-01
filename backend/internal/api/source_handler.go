package api

import (
	"github.com/gin-gonic/gin"

	"github.com/icon-manager/backend/internal/authz"
	"github.com/icon-manager/backend/internal/httpx"
	"github.com/icon-manager/backend/internal/service"
)

type sourceHandler struct {
	svc *service.SourceService
}

func registerSourceRoutes(authed *gin.RouterGroup, d Deps) {
	h := &sourceHandler{svc: service.NewSourceService(d.DB, d.Store, d.Queue, d.Cfg)}
	g := authed.Group("/sources")
	browse := authz.RequirePerm(d.Resolver, "source:browse")
	imp := authz.RequirePerm(d.Resolver, "source:import")
	sync := authz.RequirePerm(d.Resolver, "sync:manage")
	{
		g.GET("/collections", browse, h.collections)
		g.GET("/collections/:prefix", browse, h.collection)
		g.GET("/collections/:prefix/icons", browse, h.icons)
		g.GET("/collections/:prefix/icons/:name", browse, h.iconDetail)
		g.GET("/collections/:prefix/json", browse, h.cachedJSON)
		g.POST("/collections/:prefix/import", imp, auditMw(d, "source:import", "source"), h.importIcons)
		g.POST("/sync", sync, auditMw(d, "sync:catalog", "sync"), h.syncCatalog)
		g.POST("/collections/:prefix/sync", sync, auditMw(d, "sync:content", "sync"), h.syncContent)
	}
}

func (h *sourceHandler) collections(c *gin.Context) {
	p := httpx.ParsePagination(c)
	items, total, e := h.svc.Collections(p.Page, p.PageSize, c.Query("keyword"), c.Query("license"))
	if e != nil {
		httpx.Fail(c, e)
		return
	}
	httpx.Paged(c, items, p.Page, p.PageSize, total)
}

func (h *sourceHandler) collection(c *gin.Context) {
	coll, e := h.svc.Collection(c.Param("prefix"))
	if e != nil {
		httpx.Fail(c, e)
		return
	}
	httpx.Success(c, coll)
}

func (h *sourceHandler) icons(c *gin.Context) {
	p := httpx.ParsePagination(c)
	names, total, taskID, e := h.svc.Icons(c.Param("prefix"), c.Query("keyword"), p.Page, p.PageSize, httpx.UserID(c))
	if e != nil {
		if e.Code == httpx.ErrCollectionNotCached(0).Code {
			httpx.Fail(c, e.WithDetails(map[string]any{"task_id": taskID}))
			return
		}
		httpx.Fail(c, e)
		return
	}
	httpx.Paged(c, names, p.Page, p.PageSize, total)
}

func (h *sourceHandler) iconDetail(c *gin.Context) {
	data, e := h.svc.IconDetail(c.Param("prefix"), c.Param("name"))
	if e != nil {
		httpx.Fail(c, e)
		return
	}
	httpx.Success(c, data)
}

func (h *sourceHandler) cachedJSON(c *gin.Context) {
	data, e := h.svc.CachedJSON(c.Param("prefix"))
	if e != nil {
		httpx.Fail(c, e)
		return
	}
	c.Data(200, "application/json; charset=utf-8", data)
}

func (h *sourceHandler) importIcons(c *gin.Context) {
	var in service.SourceImportInput
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Fail(c, httpx.ErrValidation("请求体格式错误"))
		return
	}
	in.SourcePrefix = c.Param("prefix")
	importID, taskID, e := h.svc.Import(in, httpx.UserID(c), c.GetHeader("Idempotency-Key"))
	if e != nil {
		httpx.Fail(c, e)
		return
	}
	httpx.Accepted(c, gin.H{"import_id": importID, "task_id": taskID})
}

func (h *sourceHandler) syncCatalog(c *gin.Context) {
	syncID, taskID, e := h.svc.SyncCatalog(httpx.UserID(c))
	if e != nil {
		httpx.Fail(c, e)
		return
	}
	httpx.Accepted(c, gin.H{"sync_task_id": syncID, "task_id": taskID})
}

func (h *sourceHandler) syncContent(c *gin.Context) {
	taskID, e := h.svc.SyncContent(c.Param("prefix"), httpx.UserID(c))
	if e != nil {
		httpx.Fail(c, e)
		return
	}
	httpx.Accepted(c, gin.H{"task_id": taskID})
}