package http

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"legal-agency/backend/internal/audit"
	"legal-agency/backend/internal/queue"
	"legal-agency/backend/internal/rbac"

	"github.com/gin-gonic/gin"
)

type queueDepthDTO struct {
	Messages   int    `json:"messages"`
	Consumers  int    `json:"consumers"`
	OK         bool   `json:"ok"`
	ErrMessage string `json:"error,omitempty"`
}

// AdminPDFQueueStats exposes RabbitMQ queue depths for PDF pipeline (admin only).
func (a *API) AdminPDFQueueStats(c *gin.Context) {
	queues := gin.H{}
	names := []struct {
		Key   string
		Queue string
	}{
		{"pdf_tasks", a.Cfg.RabbitQueueTasks},
		{"pdf_results", a.Cfg.RabbitQueueRes},
		{"pdf_tasks_dlq", a.Cfg.RabbitQueueDLQ},
	}
	for _, qn := range names {
		dto := queueDepthDTO{}
		n, cons, err := queue.QueueDepth(a.Cfg.RabbitURL, qn.Queue)
		if err != nil {
			dto.ErrMessage = err.Error()
		} else {
			dto.OK = true
			dto.Messages = n
			dto.Consumers = cons
		}
		queues[qn.Key] = dto
	}
	c.JSON(http.StatusOK, gin.H{
		"queues": queues,
	})
}

type adminDocTaskRow struct {
	TaskID       string     `json:"task_id"`
	DocumentType string     `json:"document_type"`
	Status       string     `json:"status"`
	CreatedAt    time.Time  `json:"created_at"`
	CompletedAt  *time.Time `json:"completed_at,omitempty"`
	RetryCount   int        `json:"retry_count"`
	AgeMinutes   float64    `json:"age_minutes"`
	ErrorMessage *string    `json:"error_message,omitempty"`
	UserID       int64      `json:"user_id"`
	CaseID       *int64     `json:"case_id,omitempty"`
}

// AdminDocumentTasksList lists document generation tasks (optionally only stale pending).
func (a *API) AdminDocumentTasksList(c *gin.Context) {
	stale := 0
	if s := c.Query("stale_minutes"); s != "" {
		if v, err := strconv.Atoi(s); err == nil && v >= 0 {
			stale = v
		}
	}
	status := c.Query("status")
	limit, offset := limitOffset(c, 50, 200)
	orderSQL := orderClause(c, map[string]string{
		"created_at":  "created_at",
		"status":      "status",
		"retry_count": "retry_count",
	}, "created_at")

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	q := `
		SELECT task_id::text, document_type, status, created_at, completed_at, retry_count,
		  EXTRACT(EPOCH FROM (NOW() - created_at)) / 60.0 AS age_minutes,
		  NULLIF(TRIM(error_message), '') AS err,
		  user_id, case_id
		FROM document_tasks
		WHERE 1=1`
	args := []any{}
	n := 1
	if stale > 0 {
		q += fmt.Sprintf(" AND status = 'pending' AND created_at < NOW() - ($%d * interval '1 minute')", n)
		args = append(args, stale)
		n++
	} else if status != "" {
		q += fmt.Sprintf(" AND status = $%d", n)
		args = append(args, status)
		n++
	}
	q += fmt.Sprintf(" ORDER BY %s LIMIT $%d OFFSET $%d", orderSQL, n, n+1)
	args = append(args, limit, offset)

	rows, err := a.DB.Pool.Query(ctx, q, args...)
	if err != nil {
		jsonErr(c, http.StatusInternalServerError, "db_error")
		return
	}
	defer rows.Close()

	var list []adminDocTaskRow
	for rows.Next() {
		var r adminDocTaskRow
		if err := rows.Scan(&r.TaskID, &r.DocumentType, &r.Status, &r.CreatedAt, &r.CompletedAt, &r.RetryCount, &r.AgeMinutes, &r.ErrorMessage, &r.UserID, &r.CaseID); err != nil {
			jsonErr(c, http.StatusInternalServerError, "db_error")
			return
		}
		list = append(list, r)
	}
	c.JSON(http.StatusOK, gin.H{"tasks": list})
}

// AdminDocumentTaskRetry re-publishes a task to pdf_tasks (pending / failed recovery).
func (a *API) AdminDocumentTaskRetry(c *gin.Context) {
	if a.Pub == nil {
		jsonErr(c, http.StatusServiceUnavailable, "queue_unavailable")
		return
	}
	tid := c.Param("task_id")
	ctx, cancel := context.WithTimeout(c.Request.Context(), 15*time.Second)
	defer cancel()

	var docType string
	var status string
	var ctxJSON []byte
	var uid int64
	var caseID *int64
	err := a.DB.Pool.QueryRow(ctx, `
		SELECT document_type, status, context_json, user_id, case_id
		FROM document_tasks WHERE task_id = $1::uuid
	`, tid).Scan(&docType, &status, &ctxJSON, &uid, &caseID)
	if err != nil {
		jsonErr(c, http.StatusNotFound, "not_found")
		return
	}
	if status == "completed" {
		jsonErr(c, http.StatusBadRequest, "already_completed")
		return
	}
	if caseID == nil {
		jsonErr(c, http.StatusBadRequest, "missing_case")
		return
	}

	msg := map[string]any{
		"task_id":       tid,
		"document_type": docType,
		"user_id":       uid,
		"case_id":       *caseID,
		"context":       json.RawMessage(ctxJSON),
	}
	body, err := json.Marshal(msg)
	if err != nil {
		jsonErr(c, http.StatusInternalServerError, "encode_error")
		return
	}
	if err := a.Pub.PublishPDFTask(ctx, body); err != nil {
		jsonErr(c, http.StatusBadGateway, "queue_publish_failed")
		return
	}

	_, err = a.DB.Pool.Exec(ctx, `
		UPDATE document_tasks
		SET status = 'pending', error_message = NULL, completed_at = NULL, retry_count = retry_count + 1
		WHERE task_id = $1::uuid
	`, tid)
	if err != nil {
		jsonErr(c, http.StatusInternalServerError, "db_error")
		return
	}

	u, _ := rbac.CurrentUser(c)
	uidPtr := u.ID
	audit.Log(ctx, a.DB.Pool, &uidPtr, clientIP(c), "pdf_task_retry", "document_task", tid)

	c.JSON(http.StatusOK, gin.H{"task_id": tid, "status": "pending"})
}
