package http

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"legal-agency/backend/internal/audit"
	"legal-agency/backend/internal/auth"
	"legal-agency/backend/internal/rbac"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type generateDocReq struct {
	DocumentType string         `json:"document_type"`
	CaseID       int64          `json:"case_id"`
	FormData     map[string]any `json:"form_data"`
	OutputFormat string         `json:"output_format"`
}

// CaseDocumentsList — завершённые задачи генерации документов по делу (для привязки к хронологии).
func (a *API) CaseDocumentsList(c *gin.Context) {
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
		SELECT task_id::text, document_type, COALESCE(output_format, 'pdf'),
		  completed_at, file_url
		FROM document_tasks
		WHERE case_id = $1 AND status = 'completed' AND file_url IS NOT NULL
		ORDER BY completed_at DESC NULLS LAST
		LIMIT 50
	`, caseID)
	if err != nil {
		jsonErr(c, http.StatusInternalServerError, "db_error")
		return
	}
	defer rows.Close()
	list := make([]map[string]any, 0)
	for rows.Next() {
		var taskID, docType, outFmt string
		var completed *time.Time
		var fileURL *string
		if err := rows.Scan(&taskID, &docType, &outFmt, &completed, &fileURL); err != nil {
			jsonErr(c, http.StatusInternalServerError, "db_error")
			return
		}
		m := map[string]any{
			"task_id": taskID, "document_type": docType, "output_format": outFmt,
			"download_url": fmt.Sprintf("%s/api/documents/download/%s", a.Cfg.BaseURL, taskID),
		}
		if completed != nil {
			m["completed_at"] = completed.Format(time.RFC3339)
		}
		if fileURL != nil {
			m["file_path"] = *fileURL
		}
		list = append(list, m)
	}
	c.JSON(http.StatusOK, gin.H{"documents": list})
}

func (a *API) DocumentsGenerate(c *gin.Context) {
	if a.forbidObserverWrite(c) {
		return
	}
	if a.Pub == nil {
		jsonErr(c, http.StatusServiceUnavailable, "queue_unavailable")
		return
	}
	var req generateDocReq
	if err := c.ShouldBindJSON(&req); err != nil || req.CaseID == 0 || req.DocumentType == "" {
		jsonErr(c, http.StatusUnprocessableEntity, "validation_error")
		return
	}
	u, _ := rbac.CurrentUser(c)
	ctx, cancel := context.WithTimeout(c.Request.Context(), 15*time.Second)
	defer cancel()
	if !a.caseWritable(ctx, u, req.CaseID) && u.Role != auth.RoleAdmin {
		jsonErr(c, http.StatusForbidden, "forbidden")
		return
	}

	tplContent, tplName, err := a.loadTemplate(ctx, req.DocumentType)
	if err != nil {
		jsonErr(c, http.StatusInternalServerError, "template_missing")
		return
	}
	agency, err := a.loadAgencySettings(ctx)
	if err != nil {
		jsonErr(c, http.StatusInternalServerError, "settings_error")
		return
	}
	caseCtx, err := a.caseDetailJSON(ctx, req.CaseID)
	if err != nil {
		jsonErr(c, http.StatusNotFound, "not_found")
		return
	}
	caseCtx["client_summary"] = formatClientsSummary(caseCtx)
	normalizeCaseDocFields(caseCtx)

	outFmt := strings.ToLower(strings.TrimSpace(req.OutputFormat))
	if outFmt == "" {
		outFmt = "pdf"
	}
	if outFmt != "pdf" && outFmt != "rtf" && outFmt != "docx" {
		jsonValidation(c, "Формат: pdf, rtf или docx")
		return
	}

	taskID := uuid.New()
	now := time.Now()
	ctxData := map[string]any{
		"form":            req.FormData,
		"agency":          agency,
		"case":            caseCtx,
		"template_html":   tplContent,
		"template_name":   tplName,
		"document_type":   req.DocumentType,
		"output_format": outFmt,
		"today":           now.Format("02.01.2006"),
		"today_long":      formatRussianLongDate(now),
		"storage_root":    a.Cfg.StorageRoot,
		"base_url":        a.Cfg.BaseURL,
		"pdf_font_path":   agency["pdf_font_path"],
		"pdf_margins_mm":  map[string]any{"left": agency["pdf_margin_left_mm"], "right": agency["pdf_margin_right_mm"], "top": agency["pdf_margin_top_mm"], "bottom": agency["pdf_margin_bottom_mm"]},
	}
	// clients already in caseCtx["clients"]

	blob, _ := json.Marshal(ctxData)

	_, err = a.DB.Pool.Exec(ctx, `
		INSERT INTO document_tasks (task_id, document_type, status, context_json, user_id, case_id, output_format)
		VALUES ($1, $2, 'pending', $3::jsonb, $4, $5, $6)
	`, taskID, req.DocumentType, blob, u.ID, req.CaseID, outFmt)
	if err != nil {
		jsonErr(c, http.StatusInternalServerError, "db_error")
		return
	}

	msg := map[string]any{
		"task_id":        taskID.String(),
		"document_type":  req.DocumentType,
		"user_id":        u.ID,
		"case_id":        req.CaseID,
		"context":        json.RawMessage(blob),
	}
	msgBytes, _ := json.Marshal(msg)
	if err := a.Pub.PublishPDFTask(ctx, msgBytes); err != nil {
		jsonErr(c, http.StatusBadGateway, "queue_publish_failed")
		return
	}

	audit.Log(ctx, a.DB.Pool, &u.ID, clientIP(c), "pdf_generate", "document_task", taskID.String())

	c.JSON(http.StatusAccepted, gin.H{"task_id": taskID.String(), "status": "pending"})
}

func (a *API) loadTemplate(ctx context.Context, docType string) (content, name string, err error) {
	err = a.DB.Pool.QueryRow(ctx, `
		SELECT content, name FROM document_templates
		WHERE type = $1 AND is_deleted = false
		ORDER BY id ASC LIMIT 1
	`, docType).Scan(&content, &name)
	return
}

func (a *API) loadAgencySettings(ctx context.Context) (map[string]any, error) {
	var (
		nm, inn, addr, phone, email, font string
		ml, mr, mt, mb                      float64
	)
	err := a.DB.Pool.QueryRow(ctx, `
		SELECT agency_name, agency_inn, agency_address, agency_phone, agency_email,
		  pdf_font_path, pdf_margin_left_mm, pdf_margin_right_mm, pdf_margin_top_mm, pdf_margin_bottom_mm
		FROM app_settings WHERE id = 1
	`).Scan(&nm, &inn, &addr, &phone, &email, &font, &ml, &mr, &mt, &mb)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"name": nm, "inn": inn, "address": addr, "phone": phone, "email": email,
		"agency_name": nm, "agency_inn": inn, "agency_address": addr, "agency_phone": phone, "agency_email": email,
		"pdf_font_path": font,
		"pdf_margin_left_mm": ml, "pdf_margin_right_mm": mr, "pdf_margin_top_mm": mt, "pdf_margin_bottom_mm": mb,
	}, nil
}

func (a *API) DocumentsStatus(c *gin.Context) {
	u, ok := rbac.CurrentUser(c)
	if !ok {
		jsonErr(c, http.StatusUnauthorized, "unauthorized")
		return
	}
	tid := c.Param("task_id")
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	var status string
	var fileURL, errMsg *string
	var caseID *int64
	var owner int64
	err := a.DB.Pool.QueryRow(ctx, `
		SELECT status, file_url, error_message, case_id, user_id
		FROM document_tasks WHERE task_id = $1::uuid
	`, tid).Scan(&status, &fileURL, &errMsg, &caseID, &owner)
	if err != nil {
		jsonErr(c, http.StatusNotFound, "not_found")
		return
	}
	if u.Role != auth.RoleAdmin && owner != u.ID {
		if caseID == nil || !a.caseReadable(ctx, u, *caseID) {
			jsonErr(c, http.StatusForbidden, "forbidden")
			return
		}
	}

	out := gin.H{"task_id": tid, "status": status, "file_url": nil, "error_message": nil}
	if fileURL != nil {
		out["file_url"] = fmt.Sprintf("%s/api/documents/download/%s", a.Cfg.BaseURL, tid)
	}
	if errMsg != nil {
		out["error_message"] = *errMsg
	}
	c.JSON(http.StatusOK, out)
}

func (a *API) DocumentsDownload(c *gin.Context) {
	u, ok := rbac.CurrentUser(c)
	if !ok {
		jsonErr(c, http.StatusUnauthorized, "unauthorized")
		return
	}
	tid := c.Param("task_id")
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	var status string
	var rel *string
	var caseID *int64
	var owner int64
	err := a.DB.Pool.QueryRow(ctx, `
		SELECT status, file_url, case_id, user_id FROM document_tasks WHERE task_id=$1::uuid
	`, tid).Scan(&status, &rel, &caseID, &owner)
	if err != nil || rel == nil || *rel == "" || status != "completed" {
		jsonErr(c, http.StatusNotFound, "not_found")
		return
	}
	if u.Role != auth.RoleAdmin && owner != u.ID {
		if caseID == nil || !a.caseReadable(ctx, u, *caseID) {
			jsonErr(c, http.StatusForbidden, "forbidden")
			return
		}
	}
	full := filepath.Join(a.Cfg.StorageRoot, *rel)
	f, err := os.Open(full)
	if err != nil {
		jsonErr(c, http.StatusNotFound, "not_found")
		return
	}
	defer f.Close()
	ext := strings.ToLower(filepath.Ext(full))
	mime := "application/octet-stream"
	name := "document" + ext
	switch ext {
	case ".pdf":
		mime = "application/pdf"
	case ".rtf":
		mime = "application/rtf"
	case ".docx":
		mime = "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
	}
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%q", name))
	c.DataFromReader(http.StatusOK, -1, mime, f, nil)
}

func normalizeCaseDocFields(m map[string]any) {
	for _, k := range []string{"defendant", "title", "category"} {
		v, ok := m[k]
		if !ok || v == nil {
			m[k] = ""
			continue
		}
		if s, okStr := v.(string); okStr {
			m[k] = s
		} else {
			m[k] = fmt.Sprint(v)
		}
	}
}

func formatClientsSummary(caseCtx map[string]any) string {
	raw, ok := caseCtx["clients"]
	if !ok || raw == nil {
		return "—"
	}
	clients, ok := raw.([]clientDTO)
	if !ok || len(clients) == 0 {
		return "—"
	}
	parts := make([]string, 0, len(clients))
	for _, c := range clients {
		if c.ClientType == "legal" && c.FullNameLegal != nil && strings.TrimSpace(*c.FullNameLegal) != "" {
			parts = append(parts, strings.TrimSpace(*c.FullNameLegal))
			continue
		}
		var b strings.Builder
		if c.LastName != nil {
			b.WriteString(strings.TrimSpace(*c.LastName))
		}
		if c.FirstName != nil {
			if b.Len() > 0 {
				b.WriteString(" ")
			}
			b.WriteString(strings.TrimSpace(*c.FirstName))
		}
		if c.MiddleName != nil && strings.TrimSpace(*c.MiddleName) != "" {
			b.WriteString(" ")
			b.WriteString(strings.TrimSpace(*c.MiddleName))
		}
		if s := strings.TrimSpace(b.String()); s != "" {
			parts = append(parts, s)
		}
	}
	if len(parts) == 0 {
		return "—"
	}
	return strings.Join(parts, ", ")
}

var russianMonths = []string{
	"января", "февраля", "марта", "апреля", "мая", "июня",
	"июля", "августа", "сентября", "октября", "ноября", "декабря",
}

func formatRussianLongDate(t time.Time) string {
	d := t.Day()
	m := russianMonths[int(t.Month())-1]
	y := t.Year()
	return fmt.Sprintf("«%02d» %s %d г.", d, m, y)
}

// HandlePDFResult вызывается consumer-ом RabbitMQ.
func (a *API) HandlePDFResult(ctx context.Context, body []byte) error {
	var r struct {
		TaskID       string `json:"task_id"`
		Status       string `json:"status"`
		FileURL      string `json:"file_url"`
		ErrorMessage string `json:"error_message"`
	}
	if err := json.Unmarshal(body, &r); err != nil {
		return err
	}
	var uid int64
	var caseID *int64
	var caseNum string
	_ = a.DB.Pool.QueryRow(ctx, `SELECT user_id, case_id FROM document_tasks WHERE task_id=$1::uuid`, r.TaskID).Scan(&uid, &caseID)
	if caseID != nil {
		_ = a.DB.Pool.QueryRow(ctx, `SELECT number FROM cases WHERE id=$1`, *caseID).Scan(&caseNum)
	}

	if r.Status == "completed" {
		_, err := a.DB.Pool.Exec(ctx, `
			UPDATE document_tasks
			SET status='completed', file_url=$2, error_message=NULL, completed_at=NOW()
			WHERE task_id=$1::uuid
		`, r.TaskID, r.FileURL)
		if err != nil {
			return err
		}
		if caseID != nil {
			_, _ = a.ensureFileForDocumentTask(ctx, r.TaskID, *caseID, uid)
		}
		p := map[string]any{"task_id": r.TaskID, "file_url": fmt.Sprintf("%s/api/documents/download/%s", a.Cfg.BaseURL, r.TaskID), "case_number": caseNum}
		if caseID != nil {
			p["case_id"] = *caseID
		}
		b, _ := json.Marshal(p)
		_, _ = a.DB.Pool.Exec(ctx, `INSERT INTO notifications (type, payload, user_id) VALUES ('pdf_ready', $1::jsonb, $2)`, b, uid)
		a.Hub.SendToUser(uid, "pdf_ready", p)
		return nil
	}

	_, err := a.DB.Pool.Exec(ctx, `
		UPDATE document_tasks
		SET status='failed', error_message=$2, completed_at=NOW()
		WHERE task_id=$1::uuid
	`, r.TaskID, r.ErrorMessage)
	return err
}
