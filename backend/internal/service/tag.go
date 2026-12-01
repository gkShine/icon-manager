package service

import (
	"gorm.io/gorm"

	"github.com/icon-manager/backend/internal/httpx"
	"github.com/icon-manager/backend/internal/model"
)

type TagService struct{ DB *gorm.DB }

func NewTagService(db *gorm.DB) *TagService { return &TagService{DB: db} }

func (s *TagService) List() ([]model.IconTag, *httpx.AppError) {
	var tags []model.IconTag
	if err := s.DB.Order("name ASC").Find(&tags).Error; err != nil {
		return nil, httpx.ErrInternal("查询标签失败")
	}
	return tags, nil
}

func (s *TagService) Create(name string) (*model.IconTag, *httpx.AppError) {
	if name == "" {
		return nil, httpx.ErrValidation("标签名称必填")
	}
	var count int64
	s.DB.Model(&model.IconTag{}).Where("name = ?", name).Count(&count)
	if count > 0 {
		var existing model.IconTag
		s.DB.Where("name = ?", name).First(&existing)
		return &existing, nil
	}
	tag := model.IconTag{Name: name}
	if err := s.DB.Create(&tag).Error; err != nil {
		return nil, httpx.ErrInternal("创建标签失败")
	}
	return &tag, nil
}

func (s *TagService) Update(id uint64, name string) (*model.IconTag, *httpx.AppError) {
	var tag model.IconTag
	if err := s.DB.First(&tag, id).Error; err != nil {
		return nil, httpx.ErrNotFound("标签不存在")
	}
	if name != "" {
		tag.Name = name
	}
	if err := s.DB.Save(&tag).Error; err != nil {
		return nil, httpx.ErrInternal("更新标签失败")
	}
	return &tag, nil
}

func (s *TagService) Delete(id uint64) *httpx.AppError {
	err := s.DB.Transaction(func(tx *gorm.DB) error {
		tx.Where("tag_id = ?", id).Delete(&model.IconTagRelation{})
		return tx.Delete(&model.IconTag{}, id).Error
	})
	if err != nil {
		return httpx.ErrInternal("删除标签失败")
	}
	return nil
}