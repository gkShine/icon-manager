package service

import (
	"gorm.io/gorm"

	"github.com/icon-manager/backend/internal/httpx"
	"github.com/icon-manager/backend/internal/model"
)

type DashboardService struct{ DB *gorm.DB }

func NewDashboardService(db *gorm.DB) *DashboardService { return &DashboardService{DB: db} }

type DashboardStats struct {
	LibraryCount      int64               `json:"library_count"`
	IconCount         int64               `json:"icon_count"`
	FavoriteCount     int64               `json:"favorite_count"`
	LicensePending    int64               `json:"license_pending"`
	RecentImports     []model.IconImport  `json:"recent_imports"`
	RecentExports     []model.IconExport  `json:"recent_exports"`
	RecentSyncTasks   []model.IconSyncTask `json:"recent_sync_tasks"`
}

func (s *DashboardService) Stats(userID uint64) (*DashboardStats, *httpx.AppError) {
	st := &DashboardStats{}
	s.DB.Model(&model.IconLibrary{}).Count(&st.LibraryCount)
	s.DB.Model(&model.IconItem{}).Count(&st.IconCount)
	s.DB.Model(&model.IconFavorite{}).Where("user_id = ?", userID).Count(&st.FavoriteCount)
	s.DB.Model(&model.IconSource{}).Where("license_status IN ?", []string{"unknown", "review_required", "needs_attribution"}).Count(&st.LicensePending)

	s.DB.Order("id DESC").Limit(5).Find(&st.RecentImports)
	s.DB.Order("id DESC").Limit(5).Find(&st.RecentExports)
	s.DB.Order("id DESC").Limit(5).Find(&st.RecentSyncTasks)
	return st, nil
}