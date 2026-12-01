package service

import (
	"gorm.io/gorm"

	"github.com/icon-manager/backend/internal/httpx"
	"github.com/icon-manager/backend/internal/model"
)

type CategoryService struct{ DB *gorm.DB }

func NewCategoryService(db *gorm.DB) *CategoryService { return &CategoryService{DB: db} }

type CategoryNode struct {
	model.IconCategory
	Children []*CategoryNode `json:"children"`
}

func (s *CategoryService) Tree(libraryID uint64) ([]*CategoryNode, *httpx.AppError) {
	var cats []model.IconCategory
	q := s.DB.Order("sort ASC, id ASC")
	if libraryID != 0 {
		q = q.Where("library_id = ?", libraryID)
	}
	if err := q.Find(&cats).Error; err != nil {
		return nil, httpx.ErrInternal("查询分类失败")
	}
	nodes := make(map[uint64]*CategoryNode, len(cats))
	for i := range cats {
		nodes[cats[i].ID] = &CategoryNode{IconCategory: cats[i], Children: []*CategoryNode{}}
	}
	roots := []*CategoryNode{}
	for _, n := range nodes {
		if n.ParentID == 0 {
			roots = append(roots, n)
		} else if parent, ok := nodes[n.ParentID]; ok {
			parent.Children = append(parent.Children, n)
		} else {
			roots = append(roots, n)
		}
	}
	return roots, nil
}

type CategoryInput struct {
	LibraryID uint64 `json:"library_id"`
	ParentID  uint64 `json:"parent_id"`
	Name      string `json:"name"`
	Sort      int    `json:"sort"`
}

func (s *CategoryService) Create(in CategoryInput) (*model.IconCategory, *httpx.AppError) {
	if in.Name == "" {
		return nil, httpx.ErrValidation("分类名称必填")
	}
	if in.LibraryID == 0 {
		return nil, httpx.ErrValidation("library_id 必填")
	}
	cat := model.IconCategory{LibraryID: in.LibraryID, ParentID: in.ParentID, Name: in.Name, Sort: in.Sort}
	if err := s.DB.Create(&cat).Error; err != nil {
		return nil, httpx.ErrInternal("创建分类失败")
	}
	return &cat, nil
}

func (s *CategoryService) Update(id uint64, in CategoryInput) (*model.IconCategory, *httpx.AppError) {
	var cat model.IconCategory
	if err := s.DB.First(&cat, id).Error; err != nil {
		return nil, httpx.ErrNotFound("分类不存在")
	}
	if in.Name != "" {
		cat.Name = in.Name
	}
	cat.ParentID = in.ParentID
	cat.Sort = in.Sort
	if err := s.DB.Save(&cat).Error; err != nil {
		return nil, httpx.ErrInternal("更新分类失败")
	}
	return &cat, nil
}

func (s *CategoryService) Delete(id uint64) *httpx.AppError {
	var cat model.IconCategory
	if err := s.DB.First(&cat, id).Error; err != nil {
		return httpx.ErrNotFound("分类不存在")
	}
	var children int64
	s.DB.Model(&model.IconCategory{}).Where("parent_id = ?", id).Count(&children)
	if children > 0 {
		return httpx.ErrCategoryNotEmpty()
	}
	var rels int64
	s.DB.Model(&model.IconCategoryRelation{}).Where("category_id = ?", id).Count(&rels)
	if rels > 0 {
		return httpx.ErrCategoryNotEmpty()
	}
	if err := s.DB.Delete(&model.IconCategory{}, id).Error; err != nil {
		return httpx.ErrInternal("删除分类失败")
	}
	return nil
}

type SortItem struct {
	ID       uint64 `json:"id"`
	ParentID uint64 `json:"parent_id"`
	Sort     int    `json:"sort"`
}

func (s *CategoryService) Sort(items []SortItem) *httpx.AppError {
	err := s.DB.Transaction(func(tx *gorm.DB) error {
		for _, it := range items {
			if err := tx.Model(&model.IconCategory{}).Where("id = ?", it.ID).
				Updates(map[string]any{"parent_id": it.ParentID, "sort": it.Sort}).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return httpx.ErrInternal("排序失败")
	}
	return nil
}