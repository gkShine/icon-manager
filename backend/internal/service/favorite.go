package service

import (
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/icon-manager/backend/internal/httpx"
	"github.com/icon-manager/backend/internal/model"
)

type FavoriteService struct {
	DB   *gorm.DB
	icons *IconService
}

func NewFavoriteService(db *gorm.DB) *FavoriteService {
	return &FavoriteService{DB: db, icons: NewIconService(db)}
}

func (s *FavoriteService) List(userID uint64, page, pageSize int) ([]IconView, int64, *httpx.AppError) {
	var total int64
	s.DB.Model(&model.IconFavorite{}).Where("user_id = ?", userID).Count(&total)
	var favs []model.IconFavorite
	if err := s.DB.Where("user_id = ?", userID).Order("id DESC").
		Offset((page - 1) * pageSize).Limit(pageSize).Find(&favs).Error; err != nil {
		return nil, 0, httpx.ErrInternal("查询收藏失败")
	}
	ids := make([]uint64, len(favs))
	for i, f := range favs {
		ids[i] = f.IconID
	}
	var items []model.IconItem
	if len(ids) > 0 {
		s.DB.Where("id IN ?", ids).Find(&items)
	}
	// preserve favorite order
	byID := map[uint64]model.IconItem{}
	for _, it := range items {
		byID[it.ID] = it
	}
	ordered := make([]model.IconItem, 0, len(ids))
	for _, id := range ids {
		if it, ok := byID[id]; ok {
			ordered = append(ordered, it)
		}
	}
	return s.icons.decorate(ordered, userID), total, nil
}

func (s *FavoriteService) Add(userID, iconID uint64) *httpx.AppError {
	var count int64
	s.DB.Model(&model.IconItem{}).Where("id = ?", iconID).Count(&count)
	if count == 0 {
		return httpx.ErrNotFound("图标不存在")
	}
	fav := model.IconFavorite{UserID: userID, IconID: iconID}
	err := s.DB.Clauses(clause.OnConflict{DoNothing: true}).Create(&fav).Error
	if err != nil {
		return httpx.ErrInternal("收藏失败")
	}
	return nil
}

func (s *FavoriteService) Remove(userID, iconID uint64) *httpx.AppError {
	if err := s.DB.Where("user_id = ? AND icon_id = ?", userID, iconID).Delete(&model.IconFavorite{}).Error; err != nil {
		return httpx.ErrInternal("取消收藏失败")
	}
	return nil
}

func (s *FavoriteService) RecordRecent(userID, iconID uint64) {
	now := time.Now().UTC()
	rec := model.IconRecent{UserID: userID, IconID: iconID, LastViewedAt: now}
	s.DB.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "user_id"}, {Name: "icon_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"last_viewed_at"}),
	}).Create(&rec)
}

func (s *FavoriteService) Recent(userID uint64, limit int) ([]IconView, *httpx.AppError) {
	if limit <= 0 || limit > 100 {
		limit = 30
	}
	var recs []model.IconRecent
	if err := s.DB.Where("user_id = ?", userID).Order("last_viewed_at DESC").Limit(limit).Find(&recs).Error; err != nil {
		return nil, httpx.ErrInternal("查询最近使用失败")
	}
	ids := make([]uint64, len(recs))
	for i, r := range recs {
		ids[i] = r.IconID
	}
	var items []model.IconItem
	if len(ids) > 0 {
		s.DB.Where("id IN ?", ids).Find(&items)
	}
	byID := map[uint64]model.IconItem{}
	for _, it := range items {
		byID[it.ID] = it
	}
	ordered := make([]model.IconItem, 0, len(ids))
	for _, id := range ids {
		if it, ok := byID[id]; ok {
			ordered = append(ordered, it)
		}
	}
	return s.icons.decorate(ordered, userID), nil
}