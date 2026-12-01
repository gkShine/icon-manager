package model

import "time"

// IconVersion is reserved for post-MVP content change history. Schema only.
type IconVersion struct {
	ID           uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	IconID       uint64    `gorm:"not null;index:idx_version_icon" json:"icon_id"`
	VersionNo    int       `gorm:"not null;default:1" json:"version_no"`
	ContentHash  string    `gorm:"size:64;not null;default:''" json:"content_hash"`
	BodySnapshot string    `gorm:"type:longtext" json:"body_snapshot"`
	ChangeType   string    `gorm:"size:32;not null;default:''" json:"change_type"`
	ChangedBy    uint64    `gorm:"not null;default:0" json:"changed_by"`
	CreatedAt    time.Time `json:"created_at"`
}

func (IconVersion) TableName() string { return "icon_version" }

// IconOperationLog records key operations for the audit view.
type IconOperationLog struct {
	ID           uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID       uint64    `gorm:"not null;default:0;index:idx_oplog_user" json:"user_id"`
	Username     string    `gorm:"size:100;not null;default:''" json:"username"`
	Operation    string    `gorm:"size:64;not null;default:'';index:idx_oplog_operation" json:"operation"`
	ResourceType string    `gorm:"size:32;not null;default:''" json:"resource_type"`
	ResourceID   uint64    `gorm:"not null;default:0" json:"resource_id"`
	Summary      string    `gorm:"size:500;not null;default:''" json:"summary"`
	IP           string    `gorm:"size:64;not null;default:''" json:"ip"`
	CreatedAt    time.Time `gorm:"index:idx_oplog_created" json:"created_at"`
}

func (IconOperationLog) TableName() string { return "icon_operation_log" }