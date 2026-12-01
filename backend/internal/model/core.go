package model

import "time"

// AppUser is an account bound to a single role code (app_role.code).
type AppUser struct {
	ID           uint64     `gorm:"primaryKey;autoIncrement" json:"id"`
	Username     string     `gorm:"size:100;uniqueIndex;not null" json:"username"`
	PasswordHash string     `gorm:"size:255;not null" json:"-"`
	Role         string     `gorm:"size:64;not null;default:admin;index:idx_user_role" json:"role"`
	DisplayName  string     `gorm:"size:100;not null;default:''" json:"display_name"`
	Email        string     `gorm:"size:255;not null;default:''" json:"email"`
	Status       int8       `gorm:"not null;default:1" json:"status"` // 1 active; 0 disabled
	LastLoginAt  *time.Time `json:"last_login_at"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

func (AppUser) TableName() string { return "app_user" }

// IconLibrary is an icon collection with a globally unique prefix.
type IconLibrary struct {
	ID          uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	Name        string    `gorm:"size:100;not null" json:"name"`
	Prefix      string    `gorm:"size:64;uniqueIndex;not null" json:"prefix"`
	Description string    `gorm:"size:500;not null;default:''" json:"description"`
	LibraryType int8      `gorm:"not null;default:3" json:"library_type"` // 1 public cache; 2 custom; 3 enterprise
	Status      int8      `gorm:"not null;default:1" json:"status"`       // 1 normal; 0 disabled
	Version     string    `gorm:"size:50;not null;default:1.0.0" json:"version"`
	CreatedBy   uint64    `gorm:"not null;default:0" json:"created_by"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (IconLibrary) TableName() string { return "icon_library" }

// IconItem is an icon entity belonging to one enterprise library.
type IconItem struct {
	ID            uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	LibraryID     uint64    `gorm:"not null;uniqueIndex:uk_library_name,priority:1;index:idx_library_status,priority:1" json:"library_id"`
	Name          string    `gorm:"size:128;not null;uniqueIndex:uk_library_name,priority:2" json:"name"`
	Title         string    `gorm:"size:255;not null;default:''" json:"title"`
	Width         int       `gorm:"not null;default:24" json:"width"`
	Height        int       `gorm:"not null;default:24" json:"height"`
	Body          string    `gorm:"type:longtext;not null" json:"body"`
	OriginalFile  string    `gorm:"size:500;not null;default:''" json:"original_file"`
	ProcessedFile string    `gorm:"size:500;not null;default:''" json:"processed_file"`
	ContentHash   string    `gorm:"size:64;not null;index:idx_content_hash" json:"content_hash"`
	SourceType    int8      `gorm:"not null" json:"source_type"` // 1 public import; 2 upload; 3 manual
	SourceID      uint64    `gorm:"not null;default:0" json:"source_id"`
	Status        int8      `gorm:"not null;default:1;index:idx_library_status,priority:2" json:"status"` // 1 normal; 0 disabled; 2 pending
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func (IconItem) TableName() string { return "icon_item" }

// IconSource tracks the upstream provenance and license of an icon.
type IconSource struct {
	ID               uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	Provider         string    `gorm:"size:50;not null;default:''" json:"provider"`
	CollectionPrefix string    `gorm:"size:64;not null;default:''" json:"collection_prefix"`
	SourceName       string    `gorm:"size:128;not null;default:''" json:"source_name"`
	SourceVersion    string    `gorm:"size:100;not null;default:''" json:"source_version"`
	SourceURL        string    `gorm:"size:1000;not null;default:''" json:"source_url"`
	Author           string    `gorm:"size:255;not null;default:''" json:"author"`
	License          string    `gorm:"size:100;not null;default:''" json:"license"`
	LicenseURL       string    `gorm:"size:1000;not null;default:''" json:"license_url"`
	LicenseStatus    string    `gorm:"size:20;not null;default:unknown" json:"license_status"`
	Attribution      string    `gorm:"type:text" json:"attribution"`
	ImportedAt       time.Time `json:"imported_at"`
}

func (IconSource) TableName() string { return "icon_source" }