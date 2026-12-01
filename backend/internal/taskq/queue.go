package taskq

import (
	"encoding/json"
	"errors"
	"time"

	"gorm.io/gorm"

	"github.com/icon-manager/backend/internal/httpx"
	"github.com/icon-manager/backend/internal/model"
)

type Queue struct{ DB *gorm.DB }

func New(db *gorm.DB) *Queue { return &Queue{DB: db} }

type CreateInput struct {
	TaskType       string
	Payload        any
	RefType        string
	RefID          uint64
	IdempotencyKey string
	CreatedBy      uint64
	Priority       int
}

// Create enqueues a task. If IdempotencyKey matches an existing task, returns it.
func (q *Queue) Create(in CreateInput) (*model.EngineTask, *httpx.AppError) {
	if in.IdempotencyKey != "" {
		var existing model.EngineTask
		err := q.DB.Where("idempotency_key = ?", in.IdempotencyKey).First(&existing).Error
		if err == nil {
			return &existing, nil
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, httpx.ErrInternal("查询任务失败")
		}
	}
	payload, err := json.Marshal(in.Payload)
	if err != nil {
		return nil, httpx.ErrInternal("序列化任务载荷失败")
	}
	task := model.EngineTask{
		TaskType:  in.TaskType,
		Status:    model.TaskQueued,
		Priority:  in.Priority,
		Payload:   string(payload),
		RefType:   in.RefType,
		RefID:     in.RefID,
		CreatedBy: in.CreatedBy,
		NextRunAt: time.Now().UTC(),
	}
	if in.IdempotencyKey != "" {
		k := in.IdempotencyKey
		task.IdempotencyKey = &k
	}
	if err := q.DB.Create(&task).Error; err != nil {
		return nil, httpx.ErrInternal("创建任务失败")
	}
	return &task, nil
}

func (q *Queue) Get(id uint64) (*model.EngineTask, *httpx.AppError) {
	var task model.EngineTask
	if err := q.DB.First(&task, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, httpx.ErrNotFound("任务不存在")
		}
		return nil, httpx.ErrInternal("查询任务失败")
	}
	return &task, nil
}

// Cancel cancels a queued task directly, or flags a running task for cancellation.
func (q *Queue) Cancel(id uint64) (*model.EngineTask, *httpx.AppError) {
	task, e := q.Get(id)
	if e != nil {
		return nil, e
	}
	switch task.Status {
	case model.TaskQueued:
		now := time.Now().UTC()
		q.DB.Model(task).Updates(map[string]any{"status": model.TaskCancelled, "finished_at": now})
		task.Status = model.TaskCancelled
	case model.TaskRunning:
		q.DB.Model(task).Update("cancel_requested", 1)
		task.CancelRequested = 1
	default:
		return nil, httpx.ErrBadRequest("任务已结束，无法取消")
	}
	return task, nil
}

// ReapExpired recovers tasks whose worker lease expired (crash recovery).
func (q *Queue) ReapExpired() {
	now := time.Now().UTC()
	q.DB.Model(&model.EngineTask{}).
		Where("status = ? AND lease_expires_at < ? AND attempts < max_attempts", model.TaskRunning, now).
		Updates(map[string]any{"status": model.TaskQueued, "worker_id": "", "next_run_at": now.Add(10 * time.Second)})
	q.DB.Model(&model.EngineTask{}).
		Where("status = ? AND lease_expires_at < ? AND attempts >= max_attempts", model.TaskRunning, now).
		Updates(map[string]any{"status": model.TaskFailed, "error_code": "LEASE_EXPIRED", "error_message": "worker lease expired", "finished_at": now})
}

// StatusString maps numeric status to the API string.
func StatusString(s int8) string {
	switch s {
	case model.TaskQueued:
		return "queued"
	case model.TaskRunning:
		return "running"
	case model.TaskSucceeded:
		return "succeeded"
	case model.TaskFailed:
		return "failed"
	case model.TaskCancelled:
		return "cancelled"
	default:
		return "unknown"
	}
}