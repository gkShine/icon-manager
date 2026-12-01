package model

import "time"

type IconCategory struct {
	ID        uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	LibraryID uint64    `gorm:"not null;index:idx_cat_lib_parent_sort,priority:1" json:"library_id"`
	ParentID  uint64    `gorm:"not null;default:0;index:idx_cat_lib_parent_sort,priority:2" json:"parent_id"`
	Name      string    `gorm:"size:100;not null" json:"name"`
	Sort      int       `gorm:"not null;default:0;index:idx_cat_lib_parent_sort,priority:3" json:"sort"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (IconCategory) TableName() string { return "icon_category" }

type IconCategoryRelation struct {
	IconID     uint64 `gorm:"primaryKey;autoIncrement:false" json:"icon_id"`
	CategoryID uint64 `gorm:"primaryKey;autoIncrement:false;index:idx_cat_rel_category" json:"category_id"`
}

func (IconCategoryRelation) TableName() string { return "icon_category_relation" }

type IconTag struct {
	ID        uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	Name      string    `gorm:"size:100;uniqueIndex;not null" json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

func (IconTag) TableName() string { return "icon_tag" }

type IconTagRelation struct {
	IconID uint64 `gorm:"primaryKey;autoIncrement:false" json:"icon_id"`
	TagID  uint64 `gorm:"primaryKey;autoIncrement:false;index:idx_tag_rel_tag" json:"tag_id"`
}

func (IconTagRelation) TableName() string { return "icon_tag_relation" }

type IconFavorite struct {
	ID        uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID    uint64    `gorm:"not null;uniqueIndex:uk_fav_user_icon,priority:1" json:"user_id"`
	IconID    uint64    `gorm:"not null;uniqueIndex:uk_fav_user_icon,priority:2" json:"icon_id"`
	CreatedAt time.Time `json:"created_at"`
}

func (IconFavorite) TableName() string { return "icon_favorite" }

type IconRecent struct {
	ID           uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID       uint64    `gorm:"not null;uniqueIndex:uk_recent_user_icon,priority:1" json:"user_id"`
	IconID       uint64    `gorm:"not null;uniqueIndex:uk_recent_user_icon,priority:2" json:"icon_id"`
	LastViewedAt time.Time `gorm:"not null" json:"last_viewed_at"`
}

func (IconRecent) TableName() string { return "icon_recent" }