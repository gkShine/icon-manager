package api

import (
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/icon-manager/backend/internal/authz"
	"github.com/icon-manager/backend/internal/httpx"
	"github.com/icon-manager/backend/internal/service"
	"github.com/icon-manager/backend/internal/taskq"
)

func registerExportRoutes(g *gin.RouterGroup, d Deps) {
	h := &exportHandler{svc: service.NewExportService(d.DB, d.Store, taskq.New(d.DB))}
	view := authz.RequirePerm(d.Resolver, "export:view")
	g.POST("/exports", authz.RequirePerm(d.Resolver, "export:create"), auditMw(d, "export:create", "export"), h.create)
	g.POST("/exports/preview", view, h.preview)
	g.POST("/exports/validate", view, h.validate)
	g.GET("/exports", view, h.list)
	g.GET("/exports/:id", view, h.get)
	g.GET("/exports/:id/download", authz.RequirePerm(d.Resolver, "export:download"), auditMw(d, "export:download", "export"), h.download)
	g.GET("/exports/:id/diff", view, h.diff)
}

type exportHandler struct{ svc *service.ExportService }

func (h *exportHandler) create(c *gin.Context) {
	var in service.ExportInput
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Fail(c, httpx.ErrValidation("请求体无效"))
		return
	}
	exp, taskID, e := h.svc.Create(in, httpx.UserID(c), c.GetHeader("Idempotency-Key"))
	if e != nil {
		httpx.Fail(c, e)
		return
	}
	httpx.Accepted(c, gin.H{"export_id": exp.ID, "task_id": taskID, "icon_count": exp.IconCount})
}

func (h *exportHandler) preview(c *gin.Context) {
	var in service.ExportInput
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Fail(c, httpx.ErrValidation("请求体无效"))
		return
	}
	pv, e := h.svc.Preview(in)
	if e != nil {
		httpx.Fail(c, e)
		return
	}
	httpx.Success(c, pv)
}

func (h *exportHandler) validate(c *gin.Context) {
	data, err := io.ReadAll(io.LimitReader(c.Request.Body, 64<<20))
	if err != nil || len(data) == 0 {
		httpx.Fail(c, httpx.ErrValidation("需要 JSON 请求体"))
		return
	}
	taskID, e := h.svc.ValidateJSON(data, httpx.UserID(c))
	if e != nil {
		httpx.Fail(c, e)
		return
	}
	httpx.Accepted(c, gin.H{"task_id": taskID})
}

func (h *exportHandler) list(c *gin.Context) {
	p := httpx.ParsePagination(c)
	libID, _ := strconv.ParseUint(c.Query("library_id"), 10, 64)
	items, total, e := h.svc.List(p.Page, p.PageSize, libID)
	if e != nil {
		httpx.Fail(c, e)
		return
	}
	httpx.Paged(c, items, p.Page, p.PageSize, total)
}

func (h *exportHandler) get(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	exp, e := h.svc.Get(id)
	if e != nil {
		httpx.Fail(c, e)
		return
	}
	httpx.Success(c, exp)
}

func (h *exportHandler) download(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	exp, e := h.svc.Get(id)
	if e != nil {
		httpx.Fail(c, e)
		return
	}
	if exp.Status != 2 || exp.FilePath == "" {
		httpx.Fail(c, httpx.ErrBadRequest("导出尚未完成"))
		return
	}
	f, err := h.svc.Store.Open(exp.FilePath)
	if err != nil {
		httpx.Fail(c, httpx.ErrNotFound("导出文件不存在"))
		return
	}
	defer f.Close()
	if strings.HasSuffix(exp.FilePath, ".zip") {
		c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s-%s.zip"`, exp.Prefix, exp.Version))
		c.Header("Content-Type", "application/zip")
	} else {
		c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s-%s.json"`, exp.Prefix, exp.Version))
		c.Header("Content-Type", "application/json; charset=utf-8")
	}
	io.Copy(c.Writer, f)
}

func (h *exportHandler) diff(c *gin.Context) {
	httpx.Fail(c, httpx.ErrNotImplemented("导出差异比较将在后续版本提供"))
}