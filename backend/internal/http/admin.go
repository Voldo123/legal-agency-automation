package http

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"legal-agency/backend/internal/audit"
	"legal-agency/backend/internal/rbac"

	"github.com/gin-gonic/gin"
)

func (a *API) TemplatesList(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()
	dtype := c.Query("type")
	q := `SELECT id, name, type, created_at, updated_at FROM document_templates WHERE is_deleted = false`
	args := []any{}
	if dtype != "" {
		q += ` AND type = $1`
		args = append(args, dtype)
	}
	q += ` ORDER BY updated_at DESC`
	rows, err := a.DB.Pool.Query(ctx, q, args...)
	if err != nil {
		jsonErr(c, http.StatusInternalServerError, "db_error")
		return
	}
	defer rows.Close()
	list := make([]map[string]any, 0)
	for rows.Next() {
		var id int64
		var name, typ string
		var created, updated time.Time
		if err := rows.Scan(&id, &name, &typ, &created, &updated); err != nil {
			jsonErr(c, http.StatusInternalServerError, "db_error")
			return
		}
		list = append(list, map[string]any{
			"id": id, "name": name, "type": typ,
			"created_at": created.Format(time.RFC3339),
			"updated_at": updated.Format(time.RFC3339),
		})
	}
	c.JSON(http.StatusOK, gin.H{"templates": list})
}

func (a *API) TemplatesGet(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		jsonErr(c, http.StatusBadRequest, "bad_id")
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	var name, typ, content string
	err = a.DB.Pool.QueryRow(ctx, `
		SELECT name, type, content FROM document_templates WHERE id=$1 AND is_deleted=false
	`, id).Scan(&name, &typ, &content)
	if err != nil {
		jsonErr(c, http.StatusNotFound, "not_found")
		return
	}
	c.JSON(http.StatusOK, gin.H{"id": id, "name": name, "type": typ, "content": content})
}

type tplCreate struct {
	Name    string `json:"name" binding:"required"`
	Type    string `json:"type" binding:"required"`
	Content string `json:"content" binding:"required"`
}

func (a *API) TemplatesCreate(c *gin.Context) {
	var req tplCreate
	if err := c.ShouldBindJSON(&req); err != nil {
		jsonErr(c, http.StatusUnprocessableEntity, "validation_error")
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	u, _ := rbac.CurrentUser(c)
	var id int64
	err := a.DB.Pool.QueryRow(ctx, `
		INSERT INTO document_templates (name, type, content) VALUES ($1,$2,$3) RETURNING id
	`, req.Name, req.Type, req.Content).Scan(&id)
	if err != nil {
		jsonErr(c, http.StatusConflict, "conflict")
		return
	}
	audit.Log(ctx, a.DB.Pool, &u.ID, clientIP(c), "template_create", "template", fmt.Sprintf("%d", id))
	c.JSON(http.StatusCreated, gin.H{"id": id, "name": req.Name, "type": req.Type, "content": req.Content})
}

type tplUpdate struct {
	Name    string `json:"name" binding:"required"`
	Content string `json:"content" binding:"required"`
}

func (a *API) TemplatesUpdate(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		jsonErr(c, http.StatusBadRequest, "bad_id")
		return
	}
	var req tplUpdate
	if err := c.ShouldBindJSON(&req); err != nil {
		jsonErr(c, http.StatusUnprocessableEntity, "validation_error")
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	u, _ := rbac.CurrentUser(c)
	ct, err := a.DB.Pool.Exec(ctx, `
		UPDATE document_templates SET name=$1, content=$2 WHERE id=$3 AND is_deleted=false
	`, req.Name, req.Content, id)
	if err != nil || ct.RowsAffected() == 0 {
		jsonErr(c, http.StatusNotFound, "not_found")
		return
	}
	audit.Log(ctx, a.DB.Pool, &u.ID, clientIP(c), "template_update", "template", fmt.Sprintf("%d", id))
	c.JSON(http.StatusOK, gin.H{"id": id, "name": req.Name, "content": req.Content})
}

func (a *API) TemplatesDelete(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		jsonErr(c, http.StatusBadRequest, "bad_id")
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	u, _ := rbac.CurrentUser(c)
	ct, err := a.DB.Pool.Exec(ctx, `UPDATE document_templates SET is_deleted=true, deleted_at=NOW() WHERE id=$1`, id)
	if err != nil || ct.RowsAffected() == 0 {
		jsonErr(c, http.StatusNotFound, "not_found")
		return
	}
	audit.Log(ctx, a.DB.Pool, &u.ID, clientIP(c), "template_delete", "template", fmt.Sprintf("%d", id))
	c.JSON(http.StatusOK, gin.H{"message": "ok"})
}

func (a *API) SettingsGet(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Second)
	defer cancel()
	m, err := a.loadAgencySettings(ctx)
	if err != nil {
		jsonErr(c, http.StatusInternalServerError, "db_error")
		return
	}
	c.JSON(http.StatusOK, m)
}

func (a *API) SettingsPut(c *gin.Context) {
	var body map[string]any
	if err := c.ShouldBindJSON(&body); err != nil {
		jsonErr(c, http.StatusUnprocessableEntity, "validation_error")
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	u, _ := rbac.CurrentUser(c)
	_, err := a.DB.Pool.Exec(ctx, `
		UPDATE app_settings SET
		  agency_name=$1, agency_inn=$2, agency_address=$3, agency_phone=$4, agency_email=$5,
		  pdf_font_path=$6,
		  pdf_margin_left_mm=$7, pdf_margin_right_mm=$8, pdf_margin_top_mm=$9, pdf_margin_bottom_mm=$10,
		  updated_at=NOW()
		WHERE id=1
	`,
		str(body["agency_name"]), str(body["agency_inn"]), str(body["agency_address"]), str(body["agency_phone"]), str(body["agency_email"]),
		str(body["pdf_font_path"]),
		atof(str(body["pdf_margin_left_mm"]), 25), atof(str(body["pdf_margin_right_mm"]), 15),
		atof(str(body["pdf_margin_top_mm"]), 20), atof(str(body["pdf_margin_bottom_mm"]), 20),
	)
	if err != nil {
		jsonErr(c, http.StatusInternalServerError, "db_error")
		return
	}
	audit.Log(ctx, a.DB.Pool, &u.ID, clientIP(c), "settings_update", "app_settings", "1")
	a.SettingsGet(c)
}

func atof(s string, def float64) float64 {
	if s == "" {
		return def
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return def
	}
	return v
}

