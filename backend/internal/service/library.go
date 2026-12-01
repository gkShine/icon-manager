package service

import (
	"errors"

	"gorm.io/gorm"

	"github.com/icon-manager/backend/internal/httpx"
	"github.com/icon-manager/backend/internal/model"
	"github.com/icon-manager/backend/internal/validation"
)

type LibraryService struct{ DB *gorm.DB }

func NewLibraryService(db *gorm.DB) *LibraryService { return &LibraryService{DB: db} }

type LibraryInput struct {
	Name        string `json:"name"`
	Prefix      string `json:"prefix"`
	Description string `json:"description"`
	LibraryType int8   `json:"library_type"`
	Status      *int8  `json:"status"`
	Version     string `json:"version"`
}

func (s *LibraryService) List(page, pageSize int, keyword string) ([]model.IconLibrary, int64, *httpx.AppError) {
	var total int64
	q := s.DB.Model(&model.IconLibrary{})
	if keyword != "" {
		like := "%" + keyword + "%"
		q = q.Where("name LIKE ? OR prefix LIKE ?", like, like)
	}
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, httpx.ErrInternal("查询图标库失败")
	}
	var items []model.IconLibrary
	if err := q.Order("id DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&items).Error; err != nil {
		return nil, 0, httpx.ErrInternal("查询图标库失败")
	}
	return items, total, nil
}

func (s *LibraryService) Get(id uint64) (*model.IconLibrary, *httpx.AppError) {
	var lib model.IconLibrary
	if err := s.DB.First(&lib, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, httpx.ErrNotFound("图标库不存在")
		}
		return nil, httpx.ErrInternal("查询图标库失败")
	}
	return &lib, nil
}

func (s *LibraryService) Create(in LibraryInput, userID uint64) (*model.IconLibrary, *httpx.AppError) {
	if in.Name == "" {
		return nil, httpx.ErrValidation("名称必填")
	}
	if !validation.PrefixValid(in.Prefix) {
		return nil, httpx.ErrPrefixInvalid()
	}
	var count int64
	s.DB.Model(&model.IconLibrary{}).Where("prefix = ?", in.Prefix).Count(&count)
	if count > 0 {
		return nil, httpx.ErrPrefixConflict(in.Prefix)
	}
	libType := in.LibraryType
	if libType == 0 {
		libType = 3
	}
	lib := model.IconLibrary{
		Name:        in.Name,
		Prefix:      in.Prefix,
		Description: in.Description,
		LibraryType: libType,
		Status:      1,
		Version:     defaultStr(in.Version, "1.0.0"),
		CreatedBy:   userID,
	}
	if err := s.DB.Create(&lib).Error; err != nil {
		return nil, httpx.ErrInternal("创建图标库失败")
	}
	return &lib, nil
}

func (s *LibraryService) Update(id uint64, in LibraryInput) (*model.IconLibrary, *httpx.AppError) {
	lib, e := s.Get(id)
	if e != nil {
		return nil, e
	}
	if in.Name != "" {
		lib.Name = in.Name
	}
	if in.Prefix != "" && in.Prefix != lib.Prefix {
		if !validation.PrefixValid(in.Prefix) {
			return nil, httpx.ErrPrefixInvalid()
		}
		var count int64
		s.DB.Model(&model.IconLibrary{}).Where("prefix = ? AND id <> ?", in.Prefix, id).Count(&count)
		if count > 0 {
			return nil, httpx.ErrPrefixConflict(in.Prefix)
		}
		lib.Prefix = in.Prefix
	}
	lib.Description = in.Description
	if in.LibraryType != 0 {
		lib.LibraryType = in.LibraryType
	}
	if in.Status != nil {
		lib.Status = *in.Status
	}
	if in.Version != "" {
		lib.Version = in.Version
	}
	if err := s.DB.Save(lib).Error; err != nil {
		return nil, httpx.ErrInternal("更新图标库失败")
	}
	return lib, nil
}

func (s *LibraryService) Delete(id uint64) *httpx.AppError {
	if _, e := s.Get(id); e != nil {
		return e
	}
	var count int64
	s.DB.Model(&model.IconItem{}).Where("library_id = ?", id).Count(&count)
	if count > 0 {
		return httpx.ErrLibraryNotEmpty()
	}
	// Remove taxonomy scoped to this library, then the library.
	err := s.DB.Transaction(func(tx *gorm.DB) error {
		tx.Where("library_id = ?", id).Delete(&model.IconCategory{})
		if err := tx.Delete(&model.IconLibrary{}, id).Error; err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return httpx.ErrInternal("删除图标库失败")
	}
	return nil
}

type LibraryStats struct {
	IconCount     int64            `json:"icon_count"`
	CategoryCount int64            `json:"category_count"`
	BySourceType  map[string]int64 `json:"by_source_type"`
	ByLicense     map[string]int64 `json:"by_license"`
}

func (s *LibraryService) Stats(id uint64) (*LibraryStats, *httpx.AppError) {
	if _, e := s.Get(id); e != nil {
		return nil, e
	}
	st := &LibraryStats{BySourceType: map[string]int64{}, ByLicense: map[string]int64{}}
	s.DB.Model(&model.IconItem{}).Where("library_id = ?", id).Count(&st.IconCount)
	s.DB.Model(&model.IconCategory{}).Where("library_id = ?", id).Count(&st.CategoryCount)

	type kv struct {
		K string
		C int64
	}
	var src []kv
	s.DB.Model(&model.IconItem{}).Select("source_type as k, count(*) as c").Where("library_id = ?", id).Group("source_type").Scan(&src)
	for _, r := range src {
		st.BySourceType[r.K] = r.C
	}
	var lic []kv
	s.DB.Model(&model.IconItem{}).
		Joins("JOIN icon_source ON icon_source.id = icon_item.source_id").
		Select("icon_source.license as k, count(*) as c").
		Where("icon_item.library_id = ?", id).Group("icon_source.license").Scan(&lic)
	for _, r := range lic {
		key := r.K
		if key == "" {
			key = "unknown"
		}
		st.ByLicense[key] = r.C
	}
	return st, nil
}

func defaultStr(v, def string) string {
	if v == "" {
		return def
	}
	return v
}