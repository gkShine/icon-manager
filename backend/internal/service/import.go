package service

import (
	"bytes"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/icon-manager/backend/internal/config"
	"github.com/icon-manager/backend/internal/httpx"
	"github.com/icon-manager/backend/internal/model"
	"github.com/icon-manager/backend/internal/storage"
	"github.com/icon-manager/backend/internal/taskq"
)

type ImportService struct {
	DB    *gorm.DB
	Store *storage.Local
	Queue *taskq.Queue
	Cfg   *config.Config
}

func NewImportService(db *gorm.DB, store *storage.Local, q *taskq.Queue, cfg *config.Config) *ImportService {
	return &ImportService{DB: db, Store: store, Queue: q, Cfg: cfg}
}

type FileInput struct {
	Filename string
	Data     []byte
}

type UploadInput struct {
	LibraryID    uint64            `json:"library_id"`
	ColorMode    string            `json:"color_mode"`
	NameStrategy string            `json:"name_strategy"`
	NamePrefix   string            `json:"name_prefix"`
	StripPrefix  string            `json:"strip_prefix"`
	NameMap      map[string]string `json:"name_map"`
	CategoryIDs  []uint64          `json:"category_ids"`
	TagIDs       []uint64          `json:"tag_ids"`
}

type sanitizeItem struct {
	ItemKey      string `json:"item_key"`
	OriginalKey  string `json:"original_key"`
	Filename     string `json:"filename"`
	DeclaredName string `json:"declared_name,omitempty"`
}

// looksLikeSVG sniffs content (never parses) to reject obvious non-SVG uploads.
func looksLikeSVG(data []byte) bool {
	trimmed := bytes.TrimSpace(data)
	trimmed = bytes.TrimPrefix(trimmed, []byte{0xEF, 0xBB, 0xBF}) // BOM
	trimmed = bytes.TrimSpace(trimmed)
	lower := strings.ToLower(string(trimmed[:min(len(trimmed), 256)]))
	return strings.HasPrefix(lower, "<svg") || strings.HasPrefix(lower, "<?xml")
}

func (s *ImportService) UploadSVG(in UploadInput, files []FileInput, userID uint64, idempotencyKey string) (uint64, uint64, *httpx.AppError) {
	if in.LibraryID == 0 {
		return 0, 0, httpx.ErrValidation("library_id 必填")
	}
	var lib model.IconLibrary
	if err := s.DB.First(&lib, in.LibraryID).Error; err != nil {
		return 0, 0, httpx.ErrNotFound("图标库不存在")
	}
	if len(files) == 0 {
		return 0, 0, httpx.ErrValidation("未上传文件")
	}
	if len(files) > s.Cfg.MaxUploadFiles {
		return 0, 0, httpx.ErrBadRequest(fmt.Sprintf("文件数量超出限制 %d", s.Cfg.MaxUploadFiles))
	}

	items := make([]sanitizeItem, 0, len(files))
	for _, f := range files {
		if int64(len(f.Data)) > s.Cfg.MaxUploadBytes {
			return 0, 0, httpx.ErrUploadTooLarge().WithDetails(map[string]any{"filename": f.Filename})
		}
		if !looksLikeSVG(f.Data) {
			return 0, 0, httpx.ErrInvalidSVG("文件内容不是 SVG").WithDetails(map[string]any{"filename": f.Filename})
		}
		key := storage.OriginalKey(".svg")
		if err := s.Store.Put(key, f.Data, s.Cfg.MaxUploadBytes); err != nil {
			return 0, 0, httpx.ErrInternal("保存原始文件失败")
		}
		items = append(items, sanitizeItem{
			ItemKey:     key,
			OriginalKey: key,
			Filename:    f.Filename,
		})
	}

	colorMode := in.ColorMode
	if colorMode == "" {
		colorMode = "currentColor"
	}
	strategy := in.NameStrategy
	if strategy == "" {
		strategy = "keep"
	}
	payload := map[string]any{
		"library_id":    in.LibraryID,
		"color_mode":    colorMode,
		"name_strategy": strategy,
		"name_prefix":   in.NamePrefix,
		"name_map":      in.NameMap,
		"category_ids":  in.CategoryIDs,
		"tag_ids":       in.TagIDs,
		"items":         items,
	}

	imp := model.IconImport{
		LibraryID: in.LibraryID, ImportType: 1, NameStrategy: strategy,
		TotalCount: len(items), Status: 0, CreatedBy: userID,
	}
	if err := s.DB.Create(&imp).Error; err != nil {
		return 0, 0, httpx.ErrInternal("创建导入记录失败")
	}
	task, e := s.Queue.Create(taskq.CreateInput{
		TaskType: "sanitize_svg", Payload: payload, RefType: "import", RefID: imp.ID,
		IdempotencyKey: idempotencyKey, CreatedBy: userID,
	})
	if e != nil {
		return 0, 0, e
	}
	s.DB.Model(&imp).Update("task_id", task.ID)
	return imp.ID, task.ID, nil
}

type JSONImportInput struct {
	LibraryID    uint64            `json:"library_id"`
	ColorMode    string            `json:"color_mode"`
	NameStrategy string            `json:"name_strategy"`
	NamePrefix   string            `json:"name_prefix"`
	NameMap      map[string]string `json:"name_map"`
	CategoryIDs  []uint64          `json:"category_ids"`
	TagIDs       []uint64          `json:"tag_ids"`
	Names        []string          `json:"names"`
	Source       struct {
		Provider         string `json:"provider"`
		CollectionPrefix string `json:"collection_prefix"`
		SourceVersion    string `json:"source_version"`
		SourceURL        string `json:"source_url"`
		Author           string `json:"author"`
		License          string `json:"license"`
		LicenseURL       string `json:"license_url"`
		Attribution      string `json:"attribution"`
	} `json:"source"`
}

func (s *ImportService) ImportIconifyJSON(in JSONImportInput, data []byte, userID uint64, idempotencyKey string) (uint64, uint64, *httpx.AppError) {
	if in.LibraryID == 0 {
		return 0, 0, httpx.ErrValidation("library_id 必填")
	}
	var lib model.IconLibrary
	if err := s.DB.First(&lib, in.LibraryID).Error; err != nil {
		return 0, 0, httpx.ErrNotFound("图标库不存在")
	}
	if int64(len(data)) > s.Cfg.MaxJSONBytes {
		return 0, 0, httpx.ErrUploadTooLarge()
	}
	key := storage.TmpKey("import.json")
	if err := s.Store.Put(key, data, s.Cfg.MaxJSONBytes); err != nil {
		return 0, 0, httpx.ErrInternal("保存 JSON 失败")
	}
	colorMode := in.ColorMode
	if colorMode == "" {
		colorMode = "currentColor"
	}
	strategy := in.NameStrategy
	if strategy == "" {
		strategy = "keep"
	}
	payload := map[string]any{
		"json_key":      key,
		"library_id":    in.LibraryID,
		"color_mode":    colorMode,
		"name_strategy": strategy,
		"name_prefix":   in.NamePrefix,
		"name_map":      in.NameMap,
		"category_ids":  in.CategoryIDs,
		"tag_ids":       in.TagIDs,
		"names":         in.Names,
		"source":        in.Source,
	}
	imp := model.IconImport{
		LibraryID: in.LibraryID, ImportType: 2, FileKey: key, NameStrategy: strategy,
		Status: 0, CreatedBy: userID,
	}
	if err := s.DB.Create(&imp).Error; err != nil {
		return 0, 0, httpx.ErrInternal("创建导入记录失败")
	}
	task, e := s.Queue.Create(taskq.CreateInput{
		TaskType: "import_iconify_json", Payload: payload, RefType: "import", RefID: imp.ID,
		IdempotencyKey: idempotencyKey, CreatedBy: userID,
	})
	if e != nil {
		return 0, 0, e
	}
	s.DB.Model(&imp).Update("task_id", task.ID)
	return imp.ID, task.ID, nil
}

// looksLikeIconfontJS sniffs for an embedded SVG sprite (never parses) to reject obvious non-iconfont uploads.
func looksLikeIconfontJS(data []byte) bool {
	lower := strings.ToLower(string(data))
	return strings.Contains(lower, "<symbol") && strings.Contains(lower, "<svg")
}

func (s *ImportService) UploadIconfontJS(in UploadInput, file FileInput, userID uint64, idempotencyKey string) (uint64, uint64, *httpx.AppError) {
	if in.LibraryID == 0 {
		return 0, 0, httpx.ErrValidation("library_id 必填")
	}
	var lib model.IconLibrary
	if err := s.DB.First(&lib, in.LibraryID).Error; err != nil {
		return 0, 0, httpx.ErrNotFound("图标库不存在")
	}
	if int64(len(file.Data)) > s.Cfg.MaxJSONBytes {
		return 0, 0, httpx.ErrUploadTooLarge().WithDetails(map[string]any{"filename": file.Filename})
	}
	if !looksLikeIconfontJS(file.Data) {
		return 0, 0, httpx.ErrInvalidSVG("文件内容不是 iconfont.js 精灵图").WithDetails(map[string]any{"filename": file.Filename})
	}
	key := storage.OriginalKey(".js")
	if err := s.Store.Put(key, file.Data, s.Cfg.MaxJSONBytes); err != nil {
		return 0, 0, httpx.ErrInternal("保存原始文件失败")
	}
	colorMode := in.ColorMode
	if colorMode == "" {
		colorMode = "currentColor"
	}
	strategy := in.NameStrategy
	if strategy == "" {
		strategy = "keep"
	}
	payload := map[string]any{
		"js_key":        key,
		"filename":      file.Filename,
		"library_id":    in.LibraryID,
		"color_mode":    colorMode,
		"name_strategy": strategy,
		"name_prefix":   in.NamePrefix,
		"strip_prefix":  in.StripPrefix,
		"name_map":      in.NameMap,
		"category_ids":  in.CategoryIDs,
		"tag_ids":       in.TagIDs,
	}
	imp := model.IconImport{
		LibraryID: in.LibraryID, ImportType: 3, FileKey: key, NameStrategy: strategy,
		Status: 0, CreatedBy: userID,
	}
	if err := s.DB.Create(&imp).Error; err != nil {
		return 0, 0, httpx.ErrInternal("创建导入记录失败")
	}
	task, e := s.Queue.Create(taskq.CreateInput{
		TaskType: "import_iconfont_js", Payload: payload, RefType: "import", RefID: imp.ID,
		IdempotencyKey: idempotencyKey, CreatedBy: userID,
	})
	if e != nil {
		return 0, 0, e
	}
	s.DB.Model(&imp).Update("task_id", task.ID)
	return imp.ID, task.ID, nil
}

// SyncImportCounts updates an import record from a finished task result.
func (s *ImportService) SyncImportCounts(importID uint64, succeeded, failed int) {
	now := time.Now().UTC()
	s.DB.Model(&model.IconImport{}).Where("id = ?", importID).Updates(map[string]any{
		"success_count": succeeded, "fail_count": failed, "status": 2, "finished_at": now,
	})
}