package http

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"time"

	"legal-agency/backend/internal/rbac"

	"github.com/gin-gonic/gin"
)

// CaseWorkflow возвращает этапы документооборота по справочнику event_types.
func (a *API) CaseWorkflow(c *gin.Context) {
	caseID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		jsonErr(c, http.StatusBadRequest, "bad_id")
		return
	}
	u, ok := rbac.CurrentUser(c)
	if !ok {
		jsonErr(c, http.StatusUnauthorized, "unauthorized")
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 8*time.Second)
	defer cancel()
	if !a.caseReadable(ctx, u, caseID) {
		jsonErr(c, http.StatusForbidden, "forbidden")
		return
	}

	rows, err := a.DB.Pool.Query(ctx, `
		SELECT et.code, et.name, et.workflow_order,
		  (SELECT e.id FROM events e
		   WHERE e.case_id = $1 AND e.type = et.code AND e.is_deleted = false
		   ORDER BY e.event_date DESC, e.id DESC LIMIT 1) AS last_event_id,
		  (SELECT e.comment FROM events e
		   WHERE e.case_id = $1 AND e.type = et.code AND e.is_deleted = false
		   ORDER BY e.event_date DESC, e.id DESC LIMIT 1) AS last_comment,
		  (SELECT COUNT(*) FROM events e
		   WHERE e.case_id = $1 AND e.type = et.code AND e.is_deleted = false) AS cnt
		FROM event_types et
		WHERE et.workflow_order > 0 AND et.workflow_order < 100
		ORDER BY et.workflow_order
	`, caseID)
	if err != nil {
		jsonErr(c, http.StatusInternalServerError, "db_error")
		return
	}
	defer rows.Close()

	stages := make([]map[string]any, 0)
	for rows.Next() {
		var code, name string
		var order int
		var lastID *int64
		var lastComment *string
		var cnt int
		if err := rows.Scan(&code, &name, &order, &lastID, &lastComment, &cnt); err != nil {
			jsonErr(c, http.StatusInternalServerError, "db_error")
			return
		}
		status := "Не начат"
		if cnt > 0 {
			status = "Выполнено"
		}
		item := map[string]any{
			"code": code, "name": name, "order": order,
			"status_label": status, "events_count": cnt, "last_event_id": lastID,
		}
		if lastComment != nil && strings.TrimSpace(*lastComment) != "" {
			item["last_comment"] = strings.TrimSpace(*lastComment)
		}
		stages = append(stages, item)
	}
	c.JSON(http.StatusOK, gin.H{"stages": stages})
}
