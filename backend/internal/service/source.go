package service

import (
	"encoding/json"
	"sort"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/icon-manager/backend/internal/config"
	"github.com/icon-manager/backend/internal/httpx"
	"github.com/icon-manager/backend/internal/model"
	"github.com/icon-manager/backend/internal/storage"
	"github.com/icon-manager/backend/internal/taskq"
)

type SourceService struct {
	DB    *gorm.DB
	Store *storage.Local
	Queue *taskq.Queue
	Cfg   *config.Config
}

func NewSourceService(db *gorm.DB, store *storage.Local, q *taskq.Queue, cfg *config.Config) *SourceService {
	return &SourceService{DB: db, Store: store, Queue: q, Cfg: cfg}
}

func (s *SourceService) Collections(page, pageSize int, keyword, license string) ([]model.IconCollection, int64, *httpx.AppError) {
	q := s.DB.Model(&model.IconCollection{})
	if keyword != "" {
		like := "%" + keyword + "%"
		q = q.Where("name LIKE ? OR prefix LIKE ? OR author LIKE ?", like, like, like)
	}
	if license != "" {
		q = q.Where("license LIKE ?", "%"+license+"%")
	}
	var total int64
	q.Count(&total)
	var items []model.IconCollection
	if err := q.Order("total DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&items).Error; err != nil {
		return nil, 0, httpx.ErrInternal("查询图标集失败")
	}
	return items, total, nil
}

func (s *SourceService) Collection(prefix string) (*model.IconCollection, *httpx.AppError) {
	var coll model.IconCollection
	if err := s.DB.Where("prefix = ?", prefix).First(&coll).Error; err != nil {
		return nil, httpx.ErrNotFound("图标集不存在")
	}
	return &coll, nil
}

// readCachedNames extracts icon names from the cached JSON (metadata only).
func (s *SourceService) readCachedNames(prefix string) ([]string, *httpx.AppError) {
	key := storage.CacheCollectionKey(prefix)
	if !s.Store.Exists(key) {
		return nil, nil
	}
	data, err := s.Store.Get(key)
	if err != nil {
		return nil, httpx.ErrInternal("读取缓存失败")
	}
	var doc map[string]json.RawMessage
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, httpx.ErrInternal("缓存解析失败")
	}
	var icons map[string]json.RawMessage
	_ = json.Unmarshal(doc["icons"], &icons)
	names := make([]string, 0, len(icons))
	for n := range icons {
		names = append(names, n)
	}
	sort.Strings(names)
	return names, nil
}

// Icons returns paginated icon names; triggers content sync if not cached.
func (s *SourceService) Icons(prefix, keyword string, page, pageSize int, userID uint64) ([]string, int64, uint64, *httpx.AppError) {
	if _, e := s.Collection(prefix); e != nil {
		return nil, 0, 0, e
	}
	names, e := s.readCachedNames(prefix)
	if e != nil {
		return nil, 0, 0, e
	}
	if names == nil {
		taskID, e := s.SyncContent(prefix, userID)
		if e != nil {
			return nil, 0, 0, e
		}
		return nil, 0, taskID, httpx.ErrCollectionNotCached(taskID)
	}
	if keyword != "" {
		kw := strings.ToLower(keyword)
		filtered := names[:0]
		for _, n := range names {
			if strings.Contains(strings.ToLower(n), kw) {
				filtered = append(filtered, n)
			}
		}
		names = filtered
	}
	total := int64(len(names))
	start := (page - 1) * pageSize
	if start > len(names) {
		start = len(names)
	}
	end := start + pageSize
	if end > len(names) {
		end = len(names)
	}
	return names[start:end], total, 0, nil
}

// IconDetail returns a single icon's data from the cached JSON plus provenance.
func (s *SourceService) IconDetail(prefix, name string) (map[string]any, *httpx.AppError) {
	coll, e := s.Collection(prefix)
	if e != nil {
		return nil, e
	}
	key := storage.CacheCollectionKey(prefix)
	if !s.Store.Exists(key) {
		return nil, httpx.ErrNotFound("图标集尚未缓存")
	}
	data, err := s.Store.Get(key)
	if err != nil {
		return nil, httpx.ErrInternal("读取缓存失败")
	}
	var doc map[string]json.RawMessage
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, httpx.ErrInternal("缓存解析失败")
	}
	var icons map[string]json.RawMessage
	_ = json.Unmarshal(doc["icons"], &icons)
	iconRaw, ok := icons[name]
	if !ok {
		return nil, httpx.ErrNotFound("图标不存在")
	}
	var iconData any
	_ = json.Unmarshal(iconRaw, &iconData)
	return map[string]any{
		"prefix": prefix, "name": name, "icon": iconData,
		"author": coll.Author, "license": coll.License, "license_url": coll.LicenseURL,
		"version": coll.CachedVersion, "source_url": "https://github.com/iconify/icon-sets",
	}, nil
}

// CachedJSON streams the cached collection JSON for frontend addCollection.
func (s *SourceService) CachedJSON(prefix string) ([]byte, *httpx.AppError) {
	if _, e := s.Collection(prefix); e != nil {
		return nil, e
	}
	key := storage.CacheCollectionKey(prefix)
	if !s.Store.Exists(key) {
		return nil, httpx.ErrNotFound("图标集尚未缓存")
	}
	data, err := s.Store.Get(key)
	if err != nil {
		return nil, httpx.ErrInternal("读取缓存失败")
	}
	return data, nil
}

type SourceImportInput struct {
	SourcePrefix    string            `json:"source_prefix"`
	Names           []string          `json:"names"`
	TargetLibraryID uint64            `json:"target_library_id"`
	NameStrategy    string            `json:"name_strategy"`
	NamePrefix      string            `json:"name_prefix"`
	NameMap         map[string]string `json:"name_map"`
	ColorMode       string            `json:"color_mode"`
	CategoryIDs     []uint64          `json:"category_ids"`
	TagIDs          []uint64          `json:"tag_ids"`
}

func (s *SourceService) Import(in SourceImportInput, userID uint64, idempotencyKey string) (uint64, uint64, *httpx.AppError) {
	coll, e := s.Collection(in.SourcePrefix)
	if e != nil {
		return 0, 0, e
	}
	if in.TargetLibraryID == 0 {
		return 0, 0, httpx.ErrValidation("target_library_id 必填")
	}
	var lib model.IconLibrary
	if err := s.DB.First(&lib, in.TargetLibraryID).Error; err != nil {
		return 0, 0, httpx.ErrNotFound("目标图标库不存在")
	}
	if len(in.Names) == 0 {
		return 0, 0, httpx.ErrValidation("names 必填")
	}
	cacheKey := storage.CacheCollectionKey(in.SourcePrefix)
	if !s.Store.Exists(cacheKey) {
		taskID, e := s.SyncContent(in.SourcePrefix, userID)
		if e != nil {
			return 0, 0, e
		}
		return 0, taskID, httpx.ErrCollectionNotCached(taskID)
	}
	data, err := s.Store.Get(cacheKey)
	if err != nil {
		return 0, 0, httpx.ErrInternal("读取缓存失败")
	}
	jsonKey := storage.TmpKey("source-import.json")
	if err := s.Store.Put(jsonKey, data, 0); err != nil {
		return 0, 0, httpx.ErrInternal("写入导入文件失败")
	}
	strategy := in.NameStrategy
	if strategy == "" {
		strategy = "keep"
	}
	colorMode := in.ColorMode
	if colorMode == "" {
		colorMode = "currentColor"
	}
	payload := map[string]any{
		"json_key":      jsonKey,
		"library_id":    in.TargetLibraryID,
		"names":         in.Names,
		"color_mode":    colorMode,
		"name_strategy": strategy,
		"name_prefix":   in.NamePrefix,
		"name_map":      in.NameMap,
		"category_ids":  in.CategoryIDs,
		"tag_ids":       in.TagIDs,
		"source": map[string]any{
			"provider":          "iconify",
			"collection_prefix": in.SourcePrefix,
			"source_version":    coll.CachedVersion,
			"source_url":        "https://github.com/iconify/icon-sets/tree/master/json/" + in.SourcePrefix + ".json",
			"author":            coll.Author,
			"license":           coll.License,
			"license_url":       coll.LicenseURL,
			"attribution":       "",
		},
	}
	imp := model.IconImport{
		LibraryID: in.TargetLibraryID, ImportType: 2, FileKey: jsonKey, NameStrategy: strategy,
		TotalCount: len(in.Names), Status: 0, CreatedBy: userID,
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

// SyncCatalog enqueues a catalog sync task.
func (s *SourceService) SyncCatalog(userID uint64) (uint64, uint64, *httpx.AppError) {
	st := model.IconSyncTask{Mode: "catalog", Status: 0, CreatedBy: userID}
	if err := s.DB.Create(&st).Error; err != nil {
		return 0, 0, httpx.ErrInternal("创建同步任务失败")
	}
	task, e := s.Queue.Create(taskq.CreateInput{
		TaskType: "sync_collection", Payload: map[string]any{"mode": "catalog", "sync_task_id": st.ID},
		RefType: "sync", RefID: st.ID, CreatedBy: userID,
	})
	if e != nil {
		return 0, 0, e
	}
	s.DB.Model(&st).Update("task_id", task.ID)
	return st.ID, task.ID, nil
}

// SyncContent enqueues a content cache sync for one prefix (deduped while active).
func (s *SourceService) SyncContent(prefix string, userID uint64) (uint64, *httpx.AppError) {
	idem := "sync:content:" + prefix
	var existing model.EngineTask
	err := s.DB.Where("idempotency_key = ?", idem).First(&existing).Error
	if err == nil {
		if existing.Status == model.TaskQueued || existing.Status == model.TaskRunning {
			return existing.ID, nil
		}
		// Terminal task (failed/cancelled/succeeded): reset so a retry can run.
		s.DB.Model(&existing).Updates(map[string]any{
			"status": model.TaskQueued, "worker_id": "", "attempts": 0,
			"error_code": "", "error_message": "", "cancel_requested": 0,
			"next_run_at": time.Now().UTC(), "finished_at": nil,
		})
		return existing.ID, nil
	}
	st := model.IconSyncTask{Mode: "content", Prefix: prefix, Status: 0, CreatedBy: userID}
	if err := s.DB.Create(&st).Error; err != nil {
		return 0, httpx.ErrInternal("创建同步任务失败")
	}
	task, e := s.Queue.Create(taskq.CreateInput{
		TaskType: "sync_collection", Payload: map[string]any{"mode": "content", "prefix": prefix, "sync_task_id": st.ID},
		RefType: "sync", RefID: st.ID, IdempotencyKey: idem, CreatedBy: userID,
	})
	if e != nil {
		return 0, e
	}
	s.DB.Model(&st).Update("task_id", task.ID)
	return task.ID, nil
}