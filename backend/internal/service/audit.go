package service

import (
	"log/slog"
	"time"

	"gorm.io/gorm"

	"github.com/icon-manager/backend/internal/httpx"
	"github.com/icon-manager/backend/internal/model"
)

type AuditService struct{ DB *gorm.DB }

func NewAuditService(db *gorm.DB) *AuditService { return &AuditService{DB: db} }

// Log never fails the caller's request; persistence errors are only logged.
func (s *AuditService) Log(userID uint64, username, operation, resourceType string, resourceID uint64, summary, ip string) {
	if len(summary) > 500 {
		summary = summary[:500]
	}
	rec := model.IconOperationLog{
		UserID: userID, Username: username, Operation: operation,
		ResourceType: resourceType, ResourceID: resourceID, Summary: summary, IP: ip,
	}
	if err := s.DB.Create(&rec).Error; err != nil {
		slog.Warn("audit log write failed", "operation", operation, "error", err)
	}
}

type AuditFilter struct {
	UserID       uint64
	Operation    string
	ResourceType string
	Start        *time.Time
	End          *time.Time
}

func (s *AuditService) List(f AuditFilter, page, pageSize int) ([]model.IconOperationLog, int64, *httpx.AppError) {
	q := s.DB.Model(&model.IconOperationLog{})
	if f.UserID != 0 {
		q = q.Where("user_id = ?", f.UserID)
	}
	if f.Operation != "" {
		q = q.Where("operation = ?", f.Operation)
	}
	if f.ResourceType != "" {
		q = q.Where("resource_type = ?", f.ResourceType)
	}
	if f.Start != nil {
		q = q.Where("created_at >= ?", *f.Start)
	}
	if f.End != nil {
		q = q.Where("created_at < ?", *f.End)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, httpx.ErrInternal("查询审计日志失败")
	}
	var items []model.IconOperationLog
	if err := q.Order("id DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&items).Error; err != nil {
		return nil, 0, httpx.ErrInternal("查询审计日志失败")
	}
	return items, total, nil
}