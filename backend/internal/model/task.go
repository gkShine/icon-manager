package model

import "time"

// EngineTask is the DB-backed work queue consumed by the Node icon-engine worker.
type EngineTask struct {
	ID              uint64     `gorm:"primaryKey;autoIncrement" json:"id"`
	TaskType        string     `gorm:"size:32;not null" json:"task_type"`
	Status          int8       `gorm:"not null;default:0;index:idx_claim,priority:1;index:idx_lease,priority:1" json:"status"` // 0 queued 1 running 2 succeeded 3 failed 4 cancelled
	Priority        int        `gorm:"not null;default:0;index:idx_claim,priority:3" json:"priority"`
	Payload         string     `gorm:"type:longtext;not null" json:"payload"`
	Result          string     `gorm:"type:longtext" json:"result"`
	ErrorCode       string     `gorm:"size:64;not null;default:''" json:"error_code"`
	ErrorMessage    string     `gorm:"type:text" json:"error_message"`
	RefType         string     `gorm:"size:32;not null;default:'';index:idx_ref,priority:1" json:"ref_type"`
	RefID           uint64     `gorm:"not null;default:0;index:idx_ref,priority:2" json:"ref_id"`
	IdempotencyKey  *string    `gorm:"size:64;uniqueIndex:uk_idempotency" json:"idempotency_key"`
	Attempts        int        `gorm:"not null;default:0" json:"attempts"`
	MaxAttempts     int        `gorm:"not null;default:3" json:"max_attempts"`
	WorkerID        string     `gorm:"size:64;not null;default:''" json:"worker_id"`
	CancelRequested int8       `gorm:"not null;default:0" json:"cancel_requested"`
	LeaseExpiresAt  *time.Time `gorm:"index:idx_lease,priority:2" json:"lease_expires_at"`
	HeartbeatAt     *time.Time `json:"heartbeat_at"`
	NextRunAt       time.Time  `gorm:"not null;index:idx_claim,priority:2" json:"next_run_at"`
	CreatedBy       uint64     `gorm:"not null;default:0" json:"created_by"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
	StartedAt       *time.Time `json:"started_at"`
	FinishedAt      *time.Time `json:"finished_at"`
}

func (EngineTask) TableName() string { return "engine_task" }

// Task status constants.
const (
	TaskQueued    int8 = 0
	TaskRunning   int8 = 1
	TaskSucceeded int8 = 2
	TaskFailed    int8 = 3
	TaskCancelled int8 = 4
)

type IconExport struct {
	ID           uint64     `gorm:"primaryKey;autoIncrement" json:"id"`
	LibraryID    uint64     `gorm:"not null;index:idx_export_lib" json:"library_id"`
	Version      string     `gorm:"size:50;not null" json:"version"`
	Prefix       string     `gorm:"size:64;not null" json:"prefix"`
	ExportType   int8       `gorm:"not null" json:"export_type"` // 1 all; 2 category; 3 selected
	IconCount    int        `gorm:"not null;default:0" json:"icon_count"`
	FilePath     string     `gorm:"size:500;not null;default:''" json:"file_path"`
	ContentHash  string     `gorm:"size:64;not null;default:''" json:"content_hash"`
	Status       int8       `gorm:"not null;default:0" json:"status"` // 0 queued 1 running 2 success 3 failed
	ErrorMessage string     `gorm:"type:text" json:"error_message"`
	TaskID       uint64     `gorm:"not null;default:0" json:"task_id"`
	CreatedBy    uint64     `gorm:"not null;default:0" json:"created_by"`
	CreatedAt    time.Time  `json:"created_at"`
	FinishedAt   *time.Time `json:"finished_at"`
}

func (IconExport) TableName() string { return "icon_export" }

type IconImport struct {
	ID           uint64     `gorm:"primaryKey;autoIncrement" json:"id"`
	LibraryID    uint64     `gorm:"not null;index:idx_import_lib" json:"library_id"`
	ImportType   int8       `gorm:"not null" json:"import_type"` // 1 svg; 2 iconify_json; 3 iconfont_js
	FileKey      string     `gorm:"size:500;not null;default:''" json:"file_key"`
	NameStrategy string     `gorm:"size:20;not null;default:keep" json:"name_strategy"`
	TotalCount   int        `gorm:"not null;default:0" json:"total_count"`
	SuccessCount int        `gorm:"not null;default:0" json:"success_count"`
	FailCount    int        `gorm:"not null;default:0" json:"fail_count"`
	Status       int8       `gorm:"not null;default:0" json:"status"`
	ErrorMessage string     `gorm:"type:text" json:"error_message"`
	TaskID       uint64     `gorm:"not null;default:0" json:"task_id"`
	CreatedBy    uint64     `gorm:"not null;default:0" json:"created_by"`
	CreatedAt    time.Time  `json:"created_at"`
	FinishedAt   *time.Time `json:"finished_at"`
}

func (IconImport) TableName() string { return "icon_import" }

// IconCollection is the cached public icon-set catalog entry.
type IconCollection struct {
	ID            uint64     `gorm:"primaryKey;autoIncrement" json:"id"`
	Prefix        string     `gorm:"size:64;uniqueIndex;not null" json:"prefix"`
	Name          string     `gorm:"size:255;not null;default:''" json:"name"`
	Total         int        `gorm:"not null;default:0" json:"total"`
	Author        string     `gorm:"size:255;not null;default:''" json:"author"`
	License       string     `gorm:"size:100;not null;default:''" json:"license"`
	LicenseURL    string     `gorm:"size:1000;not null;default:''" json:"license_url"`
	Version       string     `gorm:"size:100;not null;default:''" json:"version"`
	Category      string     `gorm:"size:100;not null;default:''" json:"category"`
	Cached        int8       `gorm:"not null;default:0" json:"cached"`
	CachedVersion string     `gorm:"size:100;not null;default:''" json:"cached_version"`
	ETag          string     `gorm:"size:255;not null;default:''" json:"etag"`
	SyncedAt      *time.Time `json:"synced_at"`
}

func (IconCollection) TableName() string { return "icon_collection" }

type IconSyncTask struct {
	ID              uint64     `gorm:"primaryKey;autoIncrement" json:"id"`
	Mode            string     `gorm:"size:20;not null" json:"mode"` // catalog | content
	Prefix          string     `gorm:"size:64;not null;default:''" json:"prefix"`
	UpstreamVersion string     `gorm:"size:100;not null;default:''" json:"upstream_version"`
	Status          int8       `gorm:"not null;default:0" json:"status"`
	TaskID          uint64     `gorm:"not null;default:0" json:"task_id"`
	ErrorMessage    string     `gorm:"type:text" json:"error_message"`
	CreatedBy       uint64     `gorm:"not null;default:0" json:"created_by"`
	CreatedAt       time.Time  `json:"created_at"`
	FinishedAt      *time.Time `json:"finished_at"`
}

func (IconSyncTask) TableName() string { return "icon_sync_task" }