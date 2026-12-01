package service

import (
	"errors"
	"strconv"

	"gorm.io/gorm"

	"github.com/icon-manager/backend/internal/httpx"
	"github.com/icon-manager/backend/internal/model"
	"github.com/icon-manager/backend/internal/validation"
)

type IconService struct{ DB *gorm.DB }

func NewIconService(db *gorm.DB) *IconService { return &IconService{DB: db} }

type IconFilter struct {
	LibraryID  uint64
	Keyword    string
	CategoryID uint64
	TagID      uint64
	SourceType int8
	Favorite   bool
	UserID     uint64
	Status     *int8
}

// IconView is the API representation of an icon with resolved relations.
type IconView struct {
	model.IconItem
	Favorite   bool         `json:"favorite"`
	License    string       `json:"license"`
	Author     string       `json:"author"`
	Categories []CategoryRef `json:"categories"`
	Tags       []string     `json:"tags"`
}

type CategoryRef struct {
	ID   uint64 `json:"id"`
	Name string `json:"name"`
}

func (s *IconService) List(f IconFilter, page, pageSize int, sortCol string) ([]IconView, int64, *httpx.AppError) {
	q := s.DB.Model(&model.IconItem{})
	if f.LibraryID != 0 {
		q = q.Where("icon_item.library_id = ?", f.LibraryID)
	}
	if f.Keyword != "" {
		like := "%" + f.Keyword + "%"
		q = q.Where("icon_item.name LIKE ? OR icon_item.title LIKE ?", like, like)
	}
	if f.SourceType != 0 {
		q = q.Where("icon_item.source_type = ?", f.SourceType)
	}
	if f.Status != nil {
		q = q.Where("icon_item.status = ?", *f.Status)
	}
	if f.CategoryID != 0 {
		q = q.Where("icon_item.id IN (?)", s.DB.Model(&model.IconCategoryRelation{}).Select("icon_id").Where("category_id = ?", f.CategoryID))
	}
	if f.TagID != 0 {
		q = q.Where("icon_item.id IN (?)", s.DB.Model(&model.IconTagRelation{}).Select("icon_id").Where("tag_id = ?", f.TagID))
	}
	if f.Favorite {
		q = q.Where("icon_item.id IN (?)", s.DB.Model(&model.IconFavorite{}).Select("icon_id").Where("user_id = ?", f.UserID))
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, httpx.ErrInternal("查询图标失败")
	}
	var items []model.IconItem
	if err := q.Order("icon_item." + sortCol + " DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&items).Error; err != nil {
		return nil, 0, httpx.ErrInternal("查询图标失败")
	}
	views := s.decorate(items, f.UserID)
	return views, total, nil
}

func (s *IconService) decorate(items []model.IconItem, userID uint64) []IconView {
	views := make([]IconView, 0, len(items))
	if len(items) == 0 {
		return views
	}
	ids := make([]uint64, len(items))
	srcIDs := make([]uint64, 0, len(items))
	for i, it := range items {
		ids[i] = it.ID
		if it.SourceID != 0 {
			srcIDs = append(srcIDs, it.SourceID)
		}
	}

	favSet := map[uint64]bool{}
	if userID != 0 {
		var favs []model.IconFavorite
		s.DB.Where("user_id = ? AND icon_id IN ?", userID, ids).Find(&favs)
		for _, fv := range favs {
			favSet[fv.IconID] = true
		}
	}

	srcMap := map[uint64]model.IconSource{}
	if len(srcIDs) > 0 {
		var srcs []model.IconSource
		s.DB.Where("id IN ?", srcIDs).Find(&srcs)
		for _, src := range srcs {
			srcMap[src.ID] = src
		}
	}

	// category relations -> names
	catRel := map[uint64][]uint64{}
	var rels []model.IconCategoryRelation
	s.DB.Where("icon_id IN ?", ids).Find(&rels)
	catIDSet := map[uint64]bool{}
	for _, r := range rels {
		catRel[r.IconID] = append(catRel[r.IconID], r.CategoryID)
		catIDSet[r.CategoryID] = true
	}
	catNames := map[uint64]string{}
	if len(catIDSet) > 0 {
		catIDs := make([]uint64, 0, len(catIDSet))
		for id := range catIDSet {
			catIDs = append(catIDs, id)
		}
		var cats []model.IconCategory
		s.DB.Where("id IN ?", catIDs).Find(&cats)
		for _, ct := range cats {
			catNames[ct.ID] = ct.Name
		}
	}

	// tag relations -> names
	tagRel := map[uint64][]uint64{}
	var trels []model.IconTagRelation
	s.DB.Where("icon_id IN ?", ids).Find(&trels)
	tagIDSet := map[uint64]bool{}
	for _, r := range trels {
		tagRel[r.IconID] = append(tagRel[r.IconID], r.TagID)
		tagIDSet[r.TagID] = true
	}
	tagNames := map[uint64]string{}
	if len(tagIDSet) > 0 {
		tagIDs := make([]uint64, 0, len(tagIDSet))
		for id := range tagIDSet {
			tagIDs = append(tagIDs, id)
		}
		var tags []model.IconTag
		s.DB.Where("id IN ?", tagIDs).Find(&tags)
		for _, t := range tags {
			tagNames[t.ID] = t.Name
		}
	}

	for _, it := range items {
		v := IconView{IconItem: it, Favorite: favSet[it.ID]}
		if src, ok := srcMap[it.SourceID]; ok {
			v.License = src.License
			v.Author = src.Author
		}
		for _, cid := range catRel[it.ID] {
			v.Categories = append(v.Categories, CategoryRef{ID: cid, Name: catNames[cid]})
		}
		for _, tid := range tagRel[it.ID] {
			v.Tags = append(v.Tags, tagNames[tid])
		}
		views = append(views, v)
	}
	return views
}

func (s *IconService) Get(id uint64, userID uint64) (*IconView, *httpx.AppError) {
	var it model.IconItem
	if err := s.DB.First(&it, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, httpx.ErrNotFound("图标不存在")
		}
		return nil, httpx.ErrInternal("查询图标失败")
	}
	views := s.decorate([]model.IconItem{it}, userID)
	return &views[0], nil
}

type IconUpdateInput struct {
	Title       string   `json:"title"`
	Name        string   `json:"name"`
	Status      *int8    `json:"status"`
	CategoryIDs []uint64 `json:"category_ids"`
	TagIDs      []uint64 `json:"tag_ids"`
}

func (s *IconService) Update(id uint64, in IconUpdateInput) (*IconView, *httpx.AppError) {
	var it model.IconItem
	if err := s.DB.First(&it, id).Error; err != nil {
		return nil, httpx.ErrNotFound("图标不存在")
	}
	if in.Name != "" && in.Name != it.Name {
		if !validation.NameValid(in.Name) {
			return nil, httpx.ErrNameInvalid()
		}
		var count int64
		s.DB.Model(&model.IconItem{}).Where("library_id = ? AND name = ? AND id <> ?", it.LibraryID, in.Name, id).Count(&count)
		if count > 0 {
			return nil, httpx.ErrNameConflict(in.Name)
		}
		it.Name = in.Name
	}
	it.Title = in.Title
	if in.Status != nil {
		it.Status = *in.Status
	}
	err := s.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Save(&it).Error; err != nil {
			return err
		}
		if in.CategoryIDs != nil {
			tx.Where("icon_id = ?", id).Delete(&model.IconCategoryRelation{})
			for _, cid := range in.CategoryIDs {
				tx.Create(&model.IconCategoryRelation{IconID: id, CategoryID: cid})
			}
		}
		if in.TagIDs != nil {
			tx.Where("icon_id = ?", id).Delete(&model.IconTagRelation{})
			for _, tid := range in.TagIDs {
				tx.Create(&model.IconTagRelation{IconID: id, TagID: tid})
			}
		}
		return nil
	})
	if err != nil {
		return nil, httpx.ErrInternal("更新图标失败")
	}
	return s.Get(id, 0)
}

func (s *IconService) Delete(id uint64) *httpx.AppError {
	var it model.IconItem
	if err := s.DB.First(&it, id).Error; err != nil {
		return httpx.ErrNotFound("图标不存在")
	}
	err := s.DB.Transaction(func(tx *gorm.DB) error {
		tx.Where("icon_id = ?", id).Delete(&model.IconCategoryRelation{})
		tx.Where("icon_id = ?", id).Delete(&model.IconTagRelation{})
		tx.Where("icon_id = ?", id).Delete(&model.IconFavorite{})
		tx.Where("icon_id = ?", id).Delete(&model.IconRecent{})
		return tx.Delete(&model.IconItem{}, id).Error
	})
	if err != nil {
		return httpx.ErrInternal("删除图标失败")
	}
	return nil
}

func (s *IconService) BatchDelete(ids []uint64) (int64, *httpx.AppError) {
	if len(ids) == 0 {
		return 0, httpx.ErrValidation("ids 必填")
	}
	var deleted int64
	err := s.DB.Transaction(func(tx *gorm.DB) error {
		tx.Where("icon_id IN ?", ids).Delete(&model.IconCategoryRelation{})
		tx.Where("icon_id IN ?", ids).Delete(&model.IconTagRelation{})
		tx.Where("icon_id IN ?", ids).Delete(&model.IconFavorite{})
		tx.Where("icon_id IN ?", ids).Delete(&model.IconRecent{})
		res := tx.Where("id IN ?", ids).Delete(&model.IconItem{})
		deleted = res.RowsAffected
		return res.Error
	})
	if err != nil {
		return 0, httpx.ErrInternal("批量删除失败")
	}
	return deleted, nil
}

// BatchMove sets the category set for the given icons (replace strategy).
func (s *IconService) BatchMove(ids, categoryIDs []uint64) (int64, *httpx.AppError) {
	if len(ids) == 0 {
		return 0, httpx.ErrValidation("ids 必填")
	}
	var affected int64
	err := s.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("icon_id IN ?", ids).Delete(&model.IconCategoryRelation{}).Error; err != nil {
			return err
		}
		for _, iid := range ids {
			for _, cid := range categoryIDs {
				if err := tx.Create(&model.IconCategoryRelation{IconID: iid, CategoryID: cid}).Error; err != nil {
					return err
				}
				affected++
			}
		}
		return nil
	})
	if err != nil {
		return 0, httpx.ErrInternal("批量移动失败")
	}
	return affected, nil
}

func (s *IconService) Duplicate(id uint64, userID uint64) (*IconView, *httpx.AppError) {
	var it model.IconItem
	if err := s.DB.First(&it, id).Error; err != nil {
		return nil, httpx.ErrNotFound("图标不存在")
	}
	newName := it.Name + "-copy"
	for i := 2; ; i++ {
		var count int64
		s.DB.Model(&model.IconItem{}).Where("library_id = ? AND name = ?", it.LibraryID, newName).Count(&count)
		if count == 0 {
			break
		}
		newName = it.Name + "-copy-" + strconv.Itoa(i)
	}
	dup := model.IconItem{
		LibraryID: it.LibraryID, Name: newName, Title: it.Title,
		Width: it.Width, Height: it.Height, Body: it.Body,
		OriginalFile: it.OriginalFile, ProcessedFile: it.ProcessedFile,
		ContentHash: it.ContentHash, SourceType: it.SourceType, SourceID: it.SourceID, Status: 1,
	}
	err := s.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&dup).Error; err != nil {
			return err
		}
		var rels []model.IconCategoryRelation
		tx.Where("icon_id = ?", id).Find(&rels)
		for _, r := range rels {
			tx.Create(&model.IconCategoryRelation{IconID: dup.ID, CategoryID: r.CategoryID})
		}
		var trels []model.IconTagRelation
		tx.Where("icon_id = ?", id).Find(&trels)
		for _, r := range trels {
			tx.Create(&model.IconTagRelation{IconID: dup.ID, TagID: r.TagID})
		}
		return nil
	})
	if err != nil {
		return nil, httpx.ErrInternal("复制图标失败")
	}
	return s.Get(dup.ID, userID)
}