package http

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
)

// ensureFileForDocumentTask регистрирует сгенерированный документ в files для привязки к событию.
func (a *API) ensureFileForDocumentTask(ctx context.Context, taskID string, caseID int64, uploadedBy int64) (int64, error) {
	taskID = strings.TrimSpace(taskID)
	if taskID == "" {
		return 0, fmt.Errorf("empty task")
	}
	if _, err := uuid.Parse(taskID); err != nil {
		return 0, err
	}

	var rel, docType, outFmt string
	var owner int64
	err := a.DB.Pool.QueryRow(ctx, `
		SELECT COALESCE(file_url,''), document_type, COALESCE(output_format,'pdf'), user_id
		FROM document_tasks
		WHERE task_id = $1::uuid AND case_id = $2 AND status = 'completed'
	`, taskID, caseID).Scan(&rel, &docType, &outFmt, &owner)
	if err != nil || rel == "" {
		return 0, fmt.Errorf("task not ready")
	}

	var existing int64
	_ = a.DB.Pool.QueryRow(ctx, `
		SELECT id FROM files WHERE file_path = $1 AND is_deleted = false LIMIT 1
	`, rel).Scan(&existing)
	if existing > 0 {
		return existing, nil
	}

	full := filepath.Join(a.Cfg.StorageRoot, rel)
	info, err := os.Stat(full)
	if err != nil {
		return 0, err
	}
	ext := strings.ToLower(filepath.Ext(full))
	mime := "application/octet-stream"
	switch ext {
	case ".pdf":
		mime = "application/pdf"
	case ".rtf":
		mime = "application/rtf"
	case ".docx":
		mime = "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
	}
	name := documentDisplayName(docType) + ext
	if uploadedBy == 0 {
		uploadedBy = owner
	}

	var fid int64
	err = a.DB.Pool.QueryRow(ctx, `
		INSERT INTO files (file_name, file_path, file_size, mime_type, uploaded_by, case_id)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id
	`, name, rel, info.Size(), mime, uploadedBy, caseID).Scan(&fid)
	return fid, err
}

func documentDisplayName(docType string) string {
	names := map[string]string{
		"claim": "Исковое заявление", "contract": "Договор", "prejudice": "Претензия",
		"motion": "Ходатайство", "report": "Отчёт", "info_request": "Запрос", "statement": "Заявление",
	}
	if n, ok := names[docType]; ok {
		return n
	}
	return "Документ"
}
