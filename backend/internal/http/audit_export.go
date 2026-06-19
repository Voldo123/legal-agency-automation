package http

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"legal-agency/backend/internal/audit"

	"github.com/gin-gonic/gin"
	"github.com/xuri/excelize/v2"
)

func (a *API) AuditList(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()
	limit, offset := limitOffset(c, 50, 500)
	userID := c.Query("user_id")
	action := c.Query("action")
	from := c.Query("from_date")
	to := c.Query("to_date")

	where := `1=1`
	args := []any{}
	n := 1
	if userID != "" {
		uid, err := strconv.ParseInt(userID, 10, 64)
		if err == nil {
			where += fmt.Sprintf(` AND a.user_id = $%d`, n)
			args = append(args, uid)
			n++
		}
	}
	if action != "" {
		where += fmt.Sprintf(` AND a.action = $%d`, n)
		args = append(args, action)
		n++
	}
	if from != "" {
		where += fmt.Sprintf(` AND a.created_at::date >= $%d::date`, n)
		args = append(args, from)
		n++
	}
	if to != "" {
		where += fmt.Sprintf(` AND a.created_at::date <= $%d::date`, n)
		args = append(args, to)
		n++
	}

	orderSQL := orderClause(c, map[string]string{
		"created_at": "a.created_at",
		"action":     "a.action",
		"user":       "u.full_name",
	}, "created_at")

	q := fmt.Sprintf(`
		SELECT a.created_at, COALESCE(u.full_name, '—'), a.action, a.object_type, COALESCE(a.object_id,'')
		FROM audit_logs a
		LEFT JOIN users u ON u.id = a.user_id
		WHERE %s ORDER BY %s LIMIT $%d OFFSET $%d
	`, where, orderSQL, n, n+1)
	args = append(args, limit, offset)

	rows, err := a.DB.Pool.Query(ctx, q, args...)
	if err != nil {
		jsonErr(c, http.StatusInternalServerError, "db_error")
		return
	}
	defer rows.Close()
	list := make([]map[string]any, 0)
	for rows.Next() {
		var ts time.Time
		var userName, act, ot, oid string
		if err := rows.Scan(&ts, &userName, &act, &ot, &oid); err != nil {
			jsonErr(c, http.StatusInternalServerError, "db_error")
			return
		}
		list = append(list, map[string]any{
			"created_at":        ts.Format(time.RFC3339),
			"user_name":         userName,
			"action":            act,
			"action_label":      audit.ActionLabel(act),
			"object_type":       ot,
			"object_type_label": audit.ObjectTypeLabel(ot),
		})
	}

	var total int
	countQ := fmt.Sprintf(`SELECT COUNT(*)::int FROM audit_logs a WHERE %s`, where)
	_ = a.DB.Pool.QueryRow(ctx, countQ, args[:len(args)-2]...).Scan(&total)

	c.JSON(http.StatusOK, gin.H{"logs": list, "total": total})
}

func (a *API) AuditExportXLSX(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 60*time.Second)
	defer cancel()
	userID := c.Query("user_id")
	action := c.Query("action")
	from := c.Query("from_date")
	to := c.Query("to_date")
	where := `1=1`
	args := []any{}
	n := 1
	if userID != "" {
		uid, err := strconv.ParseInt(userID, 10, 64)
		if err == nil {
			where += fmt.Sprintf(` AND a.user_id = $%d`, n)
			args = append(args, uid)
			n++
		}
	}
	if action != "" {
		where += fmt.Sprintf(` AND a.action = $%d`, n)
		args = append(args, action)
		n++
	}
	if from != "" {
		where += fmt.Sprintf(` AND a.created_at::date >= $%d::date`, n)
		args = append(args, from)
		n++
	}
	if to != "" {
		where += fmt.Sprintf(` AND a.created_at::date <= $%d::date`, n)
		args = append(args, to)
		n++
	}
	q := fmt.Sprintf(`
		SELECT a.created_at, COALESCE(u.full_name, '—'), a.action, a.object_type, COALESCE(a.object_id,'')
		FROM audit_logs a
		LEFT JOIN users u ON u.id = a.user_id
		WHERE %s ORDER BY a.created_at ASC
	`, where)
	rows, err := a.DB.Pool.Query(ctx, q, args...)
	if err != nil {
		jsonErr(c, http.StatusInternalServerError, "db_error")
		return
	}
	defer rows.Close()

	f := excelize.NewFile()
	sheet := "Журнал"
	f.SetSheetName("Sheet1", sheet)
	headers := []string{"Дата и время", "Сотрудник", "Действие", "Тип объекта"}
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		_ = f.SetCellValue(sheet, cell, h)
	}
	row := 2
	for rows.Next() {
		var ts time.Time
		var userName, act, ot, oid string
		if err := rows.Scan(&ts, &userName, &act, &ot, &oid); err != nil {
			jsonErr(c, http.StatusInternalServerError, "db_error")
			return
		}
		_ = oid
		vals := []any{ts.Format("2006-01-02 15:04:05"), userName, audit.ActionLabel(act), audit.ObjectTypeLabel(ot)}
		for col, v := range vals {
			cell, _ := excelize.CoordinatesToCellName(col+1, row)
			_ = f.SetCellValue(sheet, cell, v)
		}
		row++
	}

	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", "attachment; filename=audit_journal.xlsx")
	if err := f.Write(c.Writer); err != nil {
		jsonErr(c, http.StatusInternalServerError, "export_failed")
	}
}
