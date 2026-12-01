package service

import (
	"encoding/json"
	"fmt"

	"gorm.io/gorm"

	"github.com/icon-manager/backend/internal/httpx"
	"github.com/icon-manager/backend/internal/model"
	"github.com/icon-manager/backend/internal/storage"
	"github.com/icon-manager/backend/internal/taskq"
	"github.com/icon-manager/backend/internal/validation"
)

type ExportService struct {
	DB    *gorm.DB
	Store *storage.Local
	Queue *taskq.Queue
}

func NewExportService(db *gorm.DB, store *storage.Local, q *taskq.Queue) *ExportService {
	return &ExportService{DB: db, Store: store, Queue: q}
}

type ExportInput struct {
	LibraryID         uint64   `json:"library_id"`
	Prefix            string   `json:"prefix"`
	ExportType        int8     `json:"export_type"`
	IconIDs           []uint64 `json:"icon_ids"`
	CategoryIDs       []uint64 `json:"category_ids"`
	IncludeInfo       *bool    `json:"include_info"`
	IncludeCategories *bool    `json:"include_categories"`
	IncludeAliases    *bool    `json:"include_aliases"`
	Version           string   `json:"version"`
	Format            string   `json:"format"`
}

func boolDefault(b *bool, def bool) bool {
	if b == nil {
		return def
	}
	return *b
}

func (s *ExportService) resolveScope(in ExportInput) ([]model.IconItem, *httpx.AppError) {
	if in.LibraryID == 0 {
		return nil, httpx.ErrValidation("library_id 必填")
	}
	var lib model.IconLibrary
	if err := s.DB.First(&lib, in.LibraryID).Error; err != nil {
		return nil, httpx.ErrNotFound("图标库不存在")
	}
	q := s.DB.Where("library_id = ? AND status = 1", in.LibraryID)
	switch in.ExportType {
	case 1:
		// all
	case 2:
		if len(in.CategoryIDs) == 0 {
			return nil, httpx.ErrValidation("分类导出需要 category_ids")
		}
		q = q.Where("id IN (?)", s.DB.Model(&model.IconCategoryRelation{}).Select("icon_id").Where("category_id IN ?", in.CategoryIDs))
	case 3:
		if len(in.IconIDs) == 0 {
			return nil, httpx.ErrValidation("指定导出需要 icon_ids")
		}
		q = q.Where("id IN ?", in.IconIDs)
	default:
		return nil, httpx.ErrValidation("export_type 必须为 1/2/3")
	}
	var icons []model.IconItem
	if err := q.Order("name ASC").Find(&icons).Error; err != nil {
		return nil, httpx.ErrInternal("查询导出图标失败")
	}
	return icons, nil
}

type licenseGroup struct {
	License string   `json:"license"`
	Count   int      `json:"count"`
	Icons   []string `json:"icons"`
}

type ExportPreview struct {
	IconCount      int            `json:"icon_count"`
	Prefix         string         `json:"prefix"`
	Version        string         `json:"version"`
	LicenseSummary []licenseGroup `json:"license_summary"`
	Warnings       []string       `json:"warnings"`
}

func (s *ExportService) Preview(in ExportInput) (*ExportPreview, *httpx.AppError) {
	icons, e := s.resolveScope(in)
	if e != nil {
		return nil, e
	}
	prefix := in.Prefix
	if prefix == "" {
		var lib model.IconLibrary
		s.DB.First(&lib, in.LibraryID)
		prefix = lib.Prefix
	}
	if !validation.PrefixValid(prefix) {
		return nil, httpx.ErrPrefixInvalid()
	}
	pv := &ExportPreview{IconCount: len(icons), Prefix: prefix, Version: defaultStr(in.Version, "1.0.0")}
	groups := map[string]*licenseGroup{}
	var unknown []string
	for _, ic := range icons {
		lic := "unknown"
		if ic.SourceID != 0 {
			var src model.IconSource
			if s.DB.First(&src, ic.SourceID).Error == nil && src.License != "" {
				lic = src.License
			}
		}
		g := groups[lic]
		if g == nil {
			g = &licenseGroup{License: lic}
			groups[lic] = g
		}
		g.Count++
		g.Icons = append(g.Icons, ic.Name)
		if lic == "unknown" {
			unknown = append(unknown, ic.Name)
		}
	}
	for _, g := range groups {
		pv.LicenseSummary = append(pv.LicenseSummary, *g)
	}
	if len(unknown) > 0 {
		pv.Warnings = append(pv.Warnings, fmt.Sprintf("%d 个图标许可证未知", len(unknown)))
	}
	if len(icons) == 0 {
		pv.Warnings = append(pv.Warnings, "导出范围内没有图标")
	}
	return pv, nil
}

type snapshotIcon struct {
	IconID      uint64 `json:"icon_id"`
	Name        string `json:"name"`
	Body        string `json:"body"`
	Width       int    `json:"width"`
	Height      int    `json:"height"`
	ContentHash string `json:"content_hash"`
}

type snapshotSource struct {
	IconName         string `json:"icon_name"`
	License          string `json:"license"`
	Author           string `json:"author"`
	SourceURL        string `json:"source_url"`
	Attribution      string `json:"attribution"`
	CollectionPrefix string `json:"collection_prefix"`
}

func (s *ExportService) Create(in ExportInput, userID uint64, idempotencyKey string) (*model.IconExport, uint64, *httpx.AppError) {
	if in.Format != "" && in.Format != "json" && in.Format != "minify" && in.Format != "vue" {
		return nil, 0, httpx.ErrValidation("format 必须为 json/minify/vue")
	}
	icons, e := s.resolveScope(in)
	if e != nil {
		return nil, 0, e
	}
	var lib model.IconLibrary
	s.DB.First(&lib, in.LibraryID)
	prefix := in.Prefix
	if prefix == "" {
		prefix = lib.Prefix
	}
	if !validation.PrefixValid(prefix) {
		return nil, 0, httpx.ErrPrefixInvalid()
	}
	version := defaultStr(in.Version, "1.0.0")

	snapIcons := make([]snapshotIcon, 0, len(icons))
	snapSources := make([]snapshotSource, 0, len(icons))
	iconIDs := make([]uint64, 0, len(icons))
	nameByID := map[uint64]string{}
	for _, ic := range icons {
		snapIcons = append(snapIcons, snapshotIcon{
			IconID: ic.ID, Name: ic.Name, Body: ic.Body, Width: ic.Width, Height: ic.Height, ContentHash: ic.ContentHash,
		})
		iconIDs = append(iconIDs, ic.ID)
		nameByID[ic.ID] = ic.Name
		src := snapshotSource{IconName: ic.Name}
		if ic.SourceID != 0 {
			var sr model.IconSource
			if s.DB.First(&sr, ic.SourceID).Error == nil {
				src.License = sr.License
				src.Author = sr.Author
				src.SourceURL = sr.SourceURL
				src.Attribution = sr.Attribution
				src.CollectionPrefix = sr.CollectionPrefix
			}
		}
		snapSources = append(snapSources, src)
	}

	// categories map for included icons
	categories := map[string][]string{}
	if len(iconIDs) > 0 {
		var rels []model.IconCategoryRelation
		s.DB.Where("icon_id IN ?", iconIDs).Find(&rels)
		catIDs := []uint64{}
		for _, r := range rels {
			catIDs = append(catIDs, r.CategoryID)
		}
		catNames := map[uint64]string{}
		if len(catIDs) > 0 {
			var cats []model.IconCategory
			s.DB.Where("id IN ?", catIDs).Find(&cats)
			for _, ct := range cats {
				catNames[ct.ID] = ct.Name
			}
		}
		for _, r := range rels {
			if n, ok := catNames[r.CategoryID]; ok {
				if icon, ok2 := nameByID[r.IconID]; ok2 {
					categories[n] = append(categories[n], icon)
				}
			}
		}
	}

	snapshot := map[string]any{
		"library_id":         in.LibraryID,
		"prefix":             prefix,
		"version":            version,
		"include_info":       boolDefault(in.IncludeInfo, true),
		"include_categories": boolDefault(in.IncludeCategories, true),
		"include_aliases":    boolDefault(in.IncludeAliases, true),
		"format":             defaultStr(in.Format, "json"),
		"info": map[string]any{
			"name":    lib.Name,
			"prefix":  prefix,
			"version": version,
		},
		"icons":      snapIcons,
		"categories": categories,
		"aliases":    map[string]string{},
		"sources":    snapSources,
	}

	exp := model.IconExport{
		LibraryID: in.LibraryID, Version: version, Prefix: prefix, ExportType: in.ExportType,
		IconCount: len(icons), Status: 0, CreatedBy: userID,
	}
	if err := s.DB.Create(&exp).Error; err != nil {
		return nil, 0, httpx.ErrInternal("创建导出记录失败")
	}
	snapshot["export_id"] = exp.ID

	snapKey := fmt.Sprintf("tmp/export-%d/snapshot.json", exp.ID)
	snapBytes, _ := json.Marshal(snapshot)
	if err := s.Store.Put(snapKey, snapBytes, 0); err != nil {
		return nil, 0, httpx.ErrInternal("写入导出快照失败")
	}

	task, e := s.Queue.Create(taskq.CreateInput{
		TaskType: "build_iconify_json",
		Payload:  map[string]any{"snapshot_key": snapKey, "export_id": exp.ID},
		RefType:  "export", RefID: exp.ID, IdempotencyKey: idempotencyKey, CreatedBy: userID,
	})
	if e != nil {
		return nil, 0, e
	}
	s.DB.Model(&exp).Update("task_id", task.ID)
	exp.TaskID = task.ID
	return &exp, task.ID, nil
}

func (s *ExportService) List(page, pageSize int, libraryID uint64) ([]model.IconExport, int64, *httpx.AppError) {
	q := s.DB.Model(&model.IconExport{})
	if libraryID != 0 {
		q = q.Where("library_id = ?", libraryID)
	}
	var total int64
	q.Count(&total)
	var items []model.IconExport
	if err := q.Order("id DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&items).Error; err != nil {
		return nil, 0, httpx.ErrInternal("查询导出历史失败")
	}
	return items, total, nil
}

func (s *ExportService) Get(id uint64) (*model.IconExport, *httpx.AppError) {
	var exp model.IconExport
	if err := s.DB.First(&exp, id).Error; err != nil {
		return nil, httpx.ErrNotFound("导出记录不存在")
	}
	return &exp, nil
}

func (s *ExportService) ValidateJSON(data []byte, userID uint64) (uint64, *httpx.AppError) {
	key := storage.TmpKey("validate.json")
	if err := s.Store.Put(key, data, 0); err != nil {
		return 0, httpx.ErrInternal("保存 JSON 失败")
	}
	task, e := s.Queue.Create(taskq.CreateInput{
		TaskType: "validate_iconify_json", Payload: map[string]any{"json_key": key},
		CreatedBy: userID,
	})
	if e != nil {
		return 0, e
	}
	return task.ID, nil
}