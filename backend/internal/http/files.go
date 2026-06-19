package http

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"legal-agency/backend/internal/audit"
	"legal-agency/backend/internal/auth"
	"legal-agency/backend/internal/rbac"

	"github.com/gin-gonic/gin"
)

// FileUpload — multipart: file, optional client_id, case_id, event_id
func (a *API) FileUpload(c *gin.Context) {
	if a.forbidObserverWrite(c) {
		return
	}
	u, _ := rbac.CurrentUser(c)
	file, err := c.FormFile("file")
	if err != nil {
		jsonErr(c, http.StatusUnprocessableEntity, "file_required")
		return
	}
	if file.Size > 20<<20 {
		jsonErr(c, http.StatusUnprocessableEntity, "file_too_large")
		return
	}

	var clientID, caseID, eventID *int64
	if s := c.PostForm("client_id"); s != "" {
		v, _ := strconv.ParseInt(s, 10, 64)
		clientID = &v
	}
	if s := c.PostForm("case_id"); s != "" {
		v, _ := strconv.ParseInt(s, 10, 64)
		caseID = &v
	}
	if s := c.PostForm("event_id"); s != "" {
		v, _ := strconv.ParseInt(s, 10, 64)
		eventID = &v
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 60*time.Second)
	defer cancel()

	if caseID != nil {
		if !a.caseWritable(ctx, u, *caseID) {
			jsonErr(c, http.StatusForbidden, "forbidden")
			return
		}
	}
	if eventID != nil {
		var cid int64
		if err := a.DB.Pool.QueryRow(ctx, `SELECT case_id FROM events WHERE id=$1 AND is_deleted=false`, *eventID).Scan(&cid); err != nil {
			jsonErr(c, http.StatusNotFound, "not_found")
			return
		}
		if !a.caseWritable(ctx, u, cid) {
			jsonErr(c, http.StatusForbidden, "forbidden")
			return
		}
	}
	if clientID != nil && caseID == nil && eventID == nil {
		if !a.clientWritable(ctx, u, *clientID) {
			jsonErr(c, http.StatusForbidden, "forbidden")
			return
		}
	}

	base := filepath.Join(a.Cfg.StorageRoot, "uploads")
	sub := "misc"
	if clientID != nil {
		sub = fmt.Sprintf("client_%d", *clientID)
	}
	if caseID != nil {
		sub = fmt.Sprintf("case_%d", *caseID)
	}
	destDir := filepath.Join(base, sub)
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		jsonErr(c, http.StatusInternalServerError, "fs_error")
		return
	}
	destPath := filepath.Join(destDir, filepath.Base(file.Filename))
	if err := c.SaveUploadedFile(file, destPath); err != nil {
		jsonErr(c, http.StatusInternalServerError, "upload_failed")
		return
	}

	rel := filepath.ToSlash(filepath.Join("uploads", sub, filepath.Base(file.Filename)))

	ctx2, cancel2 := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel2()

	var fid int64
	err = a.DB.Pool.QueryRow(ctx2, `
		INSERT INTO files (file_name, file_path, file_size, mime_type, uploaded_by, client_id, case_id)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id
	`, file.Filename, rel, file.Size, file.Header.Get("Content-Type"), u.ID, clientID, caseID).Scan(&fid)
	if err != nil {
		jsonErr(c, http.StatusInternalServerError, "db_error")
		return
	}

	if eventID != nil {
		_, _ = a.DB.Pool.Exec(ctx2, `INSERT INTO event_files (event_id, file_id) VALUES ($1,$2) ON CONFLICT DO NOTHING`, *eventID, fid)
	}

	audit.Log(ctx2, a.DB.Pool, &u.ID, clientIP(c), "file_upload", "file", fmt.Sprintf("%d", fid))

	c.JSON(http.StatusCreated, gin.H{
		"id": fid, "file_name": file.Filename, "file_size": file.Size,
		"download_url": fmt.Sprintf("%s/api/files/%d/download", a.Cfg.BaseURL, fid),
	})
}

func (a *API) FileDownload(c *gin.Context) {
	u, ok := rbac.CurrentUser(c)
	if !ok {
		jsonErr(c, http.StatusUnauthorized, "unauthorized")
		return
	}
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		jsonErr(c, http.StatusBadRequest, "bad_id")
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	var rel, name, mime string
	var clientID, caseID *int64
	err = a.DB.Pool.QueryRow(ctx, `
		SELECT file_path, file_name, mime_type, client_id, case_id
		FROM files WHERE id=$1 AND is_deleted=false
	`, id).Scan(&rel, &name, &mime, &clientID, &caseID)
	if err != nil {
		jsonErr(c, http.StatusNotFound, "not_found")
		return
	}

	allowed := u.Role == auth.RoleAdmin
	if !allowed && clientID != nil {
		ok, _ := a.lawyerOwnsClient(ctx, u.ID, *clientID)
		if ok {
			allowed = true
		}
	}
	if !allowed && caseID != nil && a.caseReadable(ctx, u, *caseID) {
		allowed = true
	}
	if !allowed {
		// file linked only via event
		var n int
		_ = a.DB.Pool.QueryRow(ctx, `
			SELECT COUNT(*)::int FROM event_files ef
			JOIN events e ON e.id = ef.event_id
			WHERE ef.file_id = $1 AND e.is_deleted = false
		`, id).Scan(&n)
		if n > 0 {
			var cid int64
			_ = a.DB.Pool.QueryRow(ctx, `
				SELECT e.case_id FROM event_files ef JOIN events e ON e.id = ef.event_id WHERE ef.file_id=$1 LIMIT 1
			`, id).Scan(&cid)
			if a.caseReadable(ctx, u, cid) {
				allowed = true
			}
		}
	}
	if !allowed {
		jsonErr(c, http.StatusForbidden, "forbidden")
		return
	}

	full := filepath.Join(a.Cfg.StorageRoot, rel)
	f, err := os.Open(full)
	if err != nil {
		jsonErr(c, http.StatusNotFound, "not_found")
		return
	}
	defer f.Close()
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%q", name))
	c.DataFromReader(http.StatusOK, -1, mime, f, nil)
}

func (a *API) ClientFilesList(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		jsonErr(c, http.StatusBadRequest, "bad_id")
		return
	}
	u, ok := rbac.CurrentUser(c)
	if !ok {
		jsonErr(c, http.StatusUnauthorized, "unauthorized")
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()
	if !a.clientReadable(ctx, u, id) {
		jsonErr(c, http.StatusForbidden, "forbidden")
		return
	}

	rows, err := a.DB.Pool.Query(ctx, `
		SELECT f.id, f.file_name, f.file_size, f.mime_type, f.uploaded_at
		FROM files f
		WHERE f.client_id = $1 AND f.is_deleted = false
		ORDER BY f.uploaded_at DESC
	`, id)
	if err != nil {
		jsonErr(c, http.StatusInternalServerError, "db_error")
		return
	}
	defer rows.Close()
	list := make([]map[string]any, 0)
	for rows.Next() {
		var fid, size int64
		var name, mime string
		var up time.Time
		if err := rows.Scan(&fid, &name, &size, &mime, &up); err != nil {
			jsonErr(c, http.StatusInternalServerError, "db_error")
			return
		}
		list = append(list, map[string]any{
			"id": fid, "file_name": name, "file_size": size, "mime_type": mime,
			"uploaded_at":  up.Format(time.RFC3339),
			"download_url": fmt.Sprintf("%s/api/files/%d/download", a.Cfg.BaseURL, fid),
		})
	}
	c.JSON(http.StatusOK, gin.H{"files": list})
}

func (a *API) CaseFilesList(c *gin.Context) {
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
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()
	if !a.caseReadable(ctx, u, caseID) {
		jsonErr(c, http.StatusForbidden, "forbidden")
		return
	}

	rows, err := a.DB.Pool.Query(ctx, `
		SELECT DISTINCT f.id, f.file_name, f.file_size, f.mime_type, f.uploaded_at
		FROM files f
		WHERE f.is_deleted = false AND (
		  f.case_id = $1
		  OR f.id IN (
		    SELECT ef.file_id FROM event_files ef
		    JOIN events e ON e.id = ef.event_id
		    WHERE e.case_id = $1 AND e.is_deleted = false
		  )
		)
		ORDER BY f.uploaded_at DESC
	`, caseID)
	if err != nil {
		jsonErr(c, http.StatusInternalServerError, "db_error")
		return
	}
	defer rows.Close()
	list := make([]map[string]any, 0)
	for rows.Next() {
		var fid, size int64
		var name, mime string
		var up time.Time
		if err := rows.Scan(&fid, &name, &size, &mime, &up); err != nil {
			jsonErr(c, http.StatusInternalServerError, "db_error")
			return
		}
		list = append(list, map[string]any{
			"id": fid, "file_name": name, "file_size": size, "mime_type": mime,
			"uploaded_at":  up.Format(time.RFC3339),
			"download_url": fmt.Sprintf("%s/api/files/%d/download", a.Cfg.BaseURL, fid),
		})
	}
	c.JSON(http.StatusOK, gin.H{"files": list})
}
