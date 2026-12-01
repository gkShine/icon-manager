package api

import (
	"io"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/icon-manager/backend/internal/authz"
	"github.com/icon-manager/backend/internal/httpx"
	"github.com/icon-manager/backend/internal/service"
	"github.com/icon-manager/backend/internal/taskq"
)

func registerImportRoutes(g *gin.RouterGroup, d Deps) {
	svc := service.NewImportService(d.DB, d.Store, taskq.New(d.DB), d.Cfg)
	h := &importHandler{svc: svc}
	manage := authz.RequirePerm(d.Resolver, "import:manage")
	g.POST("/imports/svg", manage, auditMw(d, "import:svg", "import"), h.svg)
	g.POST("/imports/iconify-json", manage, auditMw(d, "import:iconify_json", "import"), h.iconifyJSON)
	g.POST("/imports/iconfont-js", manage, auditMw(d, "import:iconfont_js", "import"), h.iconfontJS)
}

type importHandler struct {
	svc *service.ImportService
}

func (h *importHandler) iconfontJS(c *gin.Context) {
	in := parseUploadInput(c)
	files, e := readUploadFiles(c, "file")
	if e != nil {
		httpx.Fail(c, e)
		return
	}
	if len(files) != 1 {
		httpx.Fail(c, httpx.ErrValidation("iconfont.js 仅支持单文件导入"))
		return
	}
	impID, taskID, e := h.svc.UploadIconfontJS(in, files[0], httpx.UserID(c), c.GetHeader("Idempotency-Key"))
	if e != nil {
		httpx.Fail(c, e)
		return
	}
	httpx.Accepted(c, gin.H{"import_id": impID, "task_id": taskID})
}

func parseUploadInput(c *gin.Context) service.UploadInput {
	in := service.UploadInput{}
	in.LibraryID, _ = strconv.ParseUint(c.PostForm("library_id"), 10, 64)
	in.ColorMode = c.PostForm("color_mode")
	in.NameStrategy = c.PostForm("name_strategy")
	in.NamePrefix = c.PostForm("name_prefix")
	in.StripPrefix = c.PostForm("strip_prefix")
	in.CategoryIDs = parseUintList(c.PostForm("category_ids"))
	in.TagIDs = parseUintList(c.PostForm("tag_ids"))
	return in
}

func parseUintList(s string) []uint64 {
	var out []uint64
	if s == "" {
		return out
	}
	for _, part := range splitComma(s) {
		if v, err := strconv.ParseUint(part, 10, 64); err == nil {
			out = append(out, v)
		}
	}
	return out
}

func splitComma(s string) []string {
	var out []string
	cur := ""
	for _, r := range s {
		if r == ',' {
			if cur != "" {
				out = append(out, cur)
			}
			cur = ""
		} else {
			cur += string(r)
		}
	}
	if cur != "" {
		out = append(out, cur)
	}
	return out
}

func readUploadFiles(c *gin.Context, field string) ([]service.FileInput, *httpx.AppError) {
	form, err := c.MultipartForm()
	if err != nil {
		return nil, httpx.ErrBadRequest("需要 multipart/form-data")
	}
	fhs := form.File[field]
	if len(fhs) == 0 {
		fhs = form.File["file"]
	}
	if len(fhs) == 0 {
		return nil, httpx.ErrValidation("未上传文件")
	}
	var files []service.FileInput
	for _, fh := range fhs {
		f, err := fh.Open()
		if err != nil {
			return nil, httpx.ErrInternal("读取上传文件失败")
		}
		data, err := io.ReadAll(io.LimitReader(f, 64<<20))
		f.Close()
		if err != nil {
			return nil, httpx.ErrInternal("读取上传文件失败")
		}
		files = append(files, service.FileInput{Filename: fh.Filename, Data: data})
	}
	return files, nil
}

func (h *importHandler) svg(c *gin.Context) {
	in := parseUploadInput(c)
	files, e := readUploadFiles(c, "files")
	if e != nil {
		httpx.Fail(c, e)
		return
	}
	impID, taskID, e := h.svc.UploadSVG(in, files, httpx.UserID(c), c.GetHeader("Idempotency-Key"))
	if e != nil {
		httpx.Fail(c, e)
		return
	}
	httpx.Accepted(c, gin.H{"import_id": impID, "task_id": taskID})
}

func (h *importHandler) iconifyJSON(c *gin.Context) {
	var in service.JSONImportInput
	in.LibraryID, _ = strconv.ParseUint(c.PostForm("library_id"), 10, 64)
	in.ColorMode = c.PostForm("color_mode")
	in.NameStrategy = c.PostForm("name_strategy")
	in.NamePrefix = c.PostForm("name_prefix")
	in.CategoryIDs = parseUintList(c.PostForm("category_ids"))
	in.TagIDs = parseUintList(c.PostForm("tag_ids"))
	in.Source.Provider = c.PostForm("provider")
	in.Source.CollectionPrefix = c.PostForm("collection_prefix")
	in.Source.SourceURL = c.PostForm("source_url")
	in.Source.Author = c.PostForm("author")
	in.Source.License = c.PostForm("license")
	in.Source.LicenseURL = c.PostForm("license_url")
	in.Source.Attribution = c.PostForm("attribution")

	files, e := readUploadFiles(c, "file")
	if e != nil {
		httpx.Fail(c, e)
		return
	}
	impID, taskID, e := h.svc.ImportIconifyJSON(in, files[0].Data, httpx.UserID(c), c.GetHeader("Idempotency-Key"))
	if e != nil {
		httpx.Fail(c, e)
		return
	}
	httpx.Accepted(c, gin.H{"import_id": impID, "task_id": taskID})
}