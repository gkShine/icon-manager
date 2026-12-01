package api

import (
	"encoding/json"

	"github.com/gin-gonic/gin"

	"github.com/icon-manager/backend/internal/authz"
	"github.com/icon-manager/backend/internal/httpx"
	"github.com/icon-manager/backend/internal/taskq"
)

func registerTaskRoutes(g *gin.RouterGroup, d Deps) {
	h := &taskHandler{q: taskq.New(d.DB)}
	g.GET("/tasks/:id", authz.RequireAnyPerm(d.Resolver, "import:manage", "export:view", "sync:manage", "source:import"), h.get)
	g.POST("/tasks/:id/cancel", authz.RequireAnyPerm(d.Resolver, "import:manage", "export:create", "sync:manage", "source:import"), h.cancel)
}

type taskHandler struct{ q *taskq.Queue }

func (h *taskHandler) get(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	t, e := h.q.Get(id)
	if e != nil {
		httpx.Fail(c, e)
		return
	}
	var result any
	if t.Result != "" {
		_ = json.Unmarshal([]byte(t.Result), &result)
	}
	progress := gin.H{}
	if result != nil {
		if m, ok := result.(map[string]any); ok {
			for _, k := range []string{"succeeded", "failed", "total", "icon_count"} {
				if v, exists := m[k]; exists {
					progress[k] = v
				}
			}
		}
	}
	httpx.Success(c, gin.H{
		"task_id":   t.ID,
		"task_type": t.TaskType,
		"status":    taskq.StatusString(t.Status),
		"progress":  progress,
		"result":    result,
		"error": gin.H{
			"code":    t.ErrorCode,
			"message": t.ErrorMessage,
		},
		"ref_type":   t.RefType,
		"ref_id":     t.RefID,
		"created_at": t.CreatedAt,
	})
}

func (h *taskHandler) cancel(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	t, e := h.q.Cancel(id)
	if e != nil {
		httpx.Fail(c, e)
		return
	}
	httpx.Success(c, gin.H{"task_id": t.ID, "status": taskq.StatusString(t.Status)})
}