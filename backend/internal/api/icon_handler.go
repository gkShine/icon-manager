package api

import (
	"fmt"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/icon-manager/backend/internal/authz"
	"github.com/icon-manager/backend/internal/httpx"
	"github.com/icon-manager/backend/internal/service"
	"github.com/icon-manager/backend/internal/storage"
	"github.com/icon-manager/backend/internal/taskq"
	"github.com/icon-manager/backend/internal/validation"
)

func registerIconRoutes(g *gin.RouterGroup, d Deps) {
	h := &iconHandler{
		svc:    service.NewIconService(d.DB),
		store:  d.Store,
		fav:    service.NewFavoriteService(d.DB),
		imp:    service.NewImportService(d.DB, d.Store, taskq.New(d.DB), d.Cfg),
	}
	view := authz.RequirePerm(d.Resolver, "icon:view")
	create := authz.RequirePerm(d.Resolver, "icon:create")
	update := authz.RequirePerm(d.Resolver, "icon:update")
	del := authz.RequirePerm(d.Resolver, "icon:delete")
	g.GET("/icons", view, h.list)
	g.POST("/icons", create, auditMw(d, "icon:create", "icon"), h.create)
	g.POST("/icons/upload", create, auditMw(d, "icon:upload", "icon"), h.upload)
	g.POST("/icons/batch-upload", create, auditMw(d, "icon:batch_upload", "icon"), h.batchUpload)
	g.GET("/icons/:id", view, h.get)
	g.PUT("/icons/:id", update, auditMw(d, "icon:update", "icon"), h.update)
	g.DELETE("/icons/:id", del, auditMw(d, "icon:delete", "icon"), h.delete)
	g.GET("/icons/:id/svg", view, h.svg)
	g.POST("/icons/batch-delete", del, auditMw(d, "icon:batch_delete", "icon"), h.batchDelete)
	g.POST("/icons/batch-move", update, auditMw(d, "icon:batch_move", "icon"), h.batchMove)
	g.POST("/icons/:id/duplicate", create, auditMw(d, "icon:duplicate", "icon"), h.duplicate)
}

type iconHandler struct {
	svc    *service.IconService
	store  *storage.Local
	fav    *service.FavoriteService
	imp    *service.ImportService
}

var iconSortAllowlist = map[string]string{
	"updated_at": "updated_at",
	"created_at": "created_at",
	"name":       "name",
	"id":         "id",
}

func (h *iconHandler) list(c *gin.Context) {
	p := httpx.ParsePagination(c)
	f := service.IconFilter{UserID: httpx.UserID(c)}
	f.LibraryID, _ = strconv.ParseUint(c.Query("library_id"), 10, 64)
	f.Keyword = c.Query("keyword")
	f.CategoryID, _ = strconv.ParseUint(c.Query("category_id"), 10, 64)
	f.TagID, _ = strconv.ParseUint(c.Query("tag_id"), 10, 64)
	st, _ := strconv.Atoi(c.Query("source_type"))
	f.SourceType = int8(st)
	f.Favorite = c.Query("favorite") == "true" || c.Query("favorite") == "1"
	if s := c.Query("status"); s != "" {
		v, _ := strconv.Atoi(s)
		v8 := int8(v)
		f.Status = &v8
	}
	sortCol := httpx.SortField(c, iconSortAllowlist, "updated_at")
	views, total, e := h.svc.List(f, p.Page, p.PageSize, sortCol)
	if e != nil {
		httpx.Fail(c, e)
		return
	}
	httpx.Paged(c, views, p.Page, p.PageSize, total)
}

func (h *iconHandler) get(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	v, e := h.svc.Get(id, httpx.UserID(c))
	if e != nil {
		httpx.Fail(c, e)
		return
	}
	if uid := httpx.UserID(c); uid != 0 {
		go h.fav.RecordRecent(uid, id)
	}
	httpx.Success(c, v)
}

func (h *iconHandler) update(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	var in service.IconUpdateInput
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Fail(c, httpx.ErrValidation("请求体无效"))
		return
	}
	v, e := h.svc.Update(id, in)
	if e != nil {
		httpx.Fail(c, e)
		return
	}
	httpx.Success(c, v)
}

func (h *iconHandler) delete(c *gin.Context) {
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

func (h *iconHandler) svg(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	v, e := h.svc.Get(id, 0)
	if e != nil {
		httpx.Fail(c, e)
		return
	}
	var content []byte
	if v.ProcessedFile != "" && h.store.Exists(v.ProcessedFile) {
		content, _ = h.store.Get(v.ProcessedFile)
	}
	if len(content) == 0 {
		// body is engine-sanitized; wrap into a standalone SVG document.
		content = []byte(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">%s</svg>`, v.Width, v.Height, v.Width, v.Height, v.Body))
	}
	c.Header("Content-Disposition", fmt.Sprintf(`inline; filename="%s.svg"`, v.Name))
	c.Data(200, "image/svg+xml; charset=utf-8", content)
}

type batchIDsReq struct {
	IDs []uint64 `json:"ids" binding:"required"`
}

func (h *iconHandler) batchDelete(c *gin.Context) {
	var req batchIDsReq
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Fail(c, httpx.ErrValidation("ids 必填"))
		return
	}
	n, e := h.svc.BatchDelete(req.IDs)
	if e != nil {
		httpx.Fail(c, e)
		return
	}
	httpx.Success(c, gin.H{"deleted": n})
}

type batchMoveReq struct {
	IDs         []uint64 `json:"ids" binding:"required"`
	CategoryIDs []uint64 `json:"category_ids"`
}

func (h *iconHandler) batchMove(c *gin.Context) {
	var req batchMoveReq
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Fail(c, httpx.ErrValidation("ids 必填"))
		return
	}
	n, e := h.svc.BatchMove(req.IDs, req.CategoryIDs)
	if e != nil {
		httpx.Fail(c, e)
		return
	}
	httpx.Success(c, gin.H{"moved": n})
}

func (h *iconHandler) duplicate(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	v, e := h.svc.Duplicate(id, httpx.UserID(c))
	if e != nil {
		httpx.Fail(c, e)
		return
	}
	httpx.Created(c, v)
}

func (h *iconHandler) upload(c *gin.Context) {
	in := parseUploadInput(c)
	files, e := readUploadFiles(c, "file")
	if e != nil {
		httpx.Fail(c, e)
		return
	}
	impID, taskID, e := h.imp.UploadSVG(in, files, httpx.UserID(c), c.GetHeader("Idempotency-Key"))
	if e != nil {
		httpx.Fail(c, e)
		return
	}
	httpx.Accepted(c, gin.H{"import_id": impID, "task_id": taskID})
}

func (h *iconHandler) batchUpload(c *gin.Context) {
	in := parseUploadInput(c)
	files, e := readUploadFiles(c, "files")
	if e != nil {
		httpx.Fail(c, e)
		return
	}
	impID, taskID, e := h.imp.UploadSVG(in, files, httpx.UserID(c), c.GetHeader("Idempotency-Key"))
	if e != nil {
		httpx.Fail(c, e)
		return
	}
	httpx.Accepted(c, gin.H{"import_id": impID, "task_id": taskID})
}

type manualCreateReq struct {
	LibraryID   uint64   `json:"library_id" binding:"required"`
	Name        string   `json:"name" binding:"required"`
	Title       string   `json:"title"`
	Body        string   `json:"body" binding:"required"`
	Width       int      `json:"width"`
	Height      int      `json:"height"`
	ColorMode   string   `json:"color_mode"`
	CategoryIDs []uint64 `json:"category_ids"`
	TagIDs      []uint64 `json:"tag_ids"`
}

func (h *iconHandler) create(c *gin.Context) {
	var req manualCreateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Fail(c, httpx.ErrValidation("library_id/name/body 必填"))
		return
	}
	if !validation.NameValid(req.Name) {
		httpx.Fail(c, httpx.ErrNameInvalid())
		return
	}
	w, ht := req.Width, req.Height
	if w <= 0 {
		w = 24
	}
	if ht <= 0 {
		ht = 24
	}
	svg := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">%s</svg>`, w, ht, w, ht, req.Body)
	in := service.UploadInput{
		LibraryID: req.LibraryID, ColorMode: req.ColorMode, NameStrategy: "keep",
		CategoryIDs: req.CategoryIDs, TagIDs: req.TagIDs,
	}
	files := []service.FileInput{{Filename: req.Name + ".svg", Data: []byte(svg)}}
	impID, taskID, e := h.imp.UploadSVG(in, files, httpx.UserID(c), c.GetHeader("Idempotency-Key"))
	if e != nil {
		httpx.Fail(c, e)
		return
	}
	httpx.Accepted(c, gin.H{"import_id": impID, "task_id": taskID, "name": req.Name})
}