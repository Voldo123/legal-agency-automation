package http

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"legal-agency/backend/internal/auth"
	"legal-agency/backend/internal/rbac"

	"github.com/gin-gonic/gin"
)

type searchClientHit struct {
	ID         int64  `json:"id"`
	Label      string `json:"label"`
	ClientType string `json:"client_type"`
}

type searchCaseHit struct {
	ID     int64  `json:"id"`
	Number string `json:"number"`
	Title  string `json:"title"`
	Status string `json:"status"`
}

// GlobalSearch — быстрый поиск клиентов и дел с учётом RBAC.
func (a *API) GlobalSearch(c *gin.Context) {
	u, ok := rbac.CurrentUser(c)
	if !ok {
		jsonErr(c, http.StatusUnauthorized, "unauthorized")
		return
	}
	q := strings.TrimSpace(c.Query("q"))
	if len([]rune(q)) < 2 {
		c.JSON(http.StatusOK, gin.H{"clients": []searchClientHit{}, "cases": []searchCaseHit{}})
		return
	}
	limit := 12
	if v := c.Query("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= 30 {
			limit = n
		}
	}
	pat := "%" + q + "%"
	ctx, cancel := context.WithTimeout(c.Request.Context(), 8*time.Second)
	defer cancel()

	clients, err := a.searchClients(ctx, u, pat, limit)
	if err != nil {
		jsonErr(c, http.StatusInternalServerError, "db_error")
		return
	}
	cases, err := a.searchCases(ctx, u, pat, limit)
	if err != nil {
		jsonErr(c, http.StatusInternalServerError, "db_error")
		return
	}
	c.JSON(http.StatusOK, gin.H{"clients": clients, "cases": cases, "q": q})
}

func (a *API) searchClients(ctx context.Context, u rbac.ContextUser, pat string, limit int) ([]searchClientHit, error) {
	where := `c.is_deleted = false AND (
		COALESCE(c.email,'') ILIKE $1 OR COALESCE(c.phone,'') ILIKE $1 OR
		(c.client_type = 'individual' AND (
			COALESCE(ci.last_name,'') ILIKE $1 OR COALESCE(ci.first_name,'') ILIKE $1 OR
			COALESCE(ci.middle_name,'') ILIKE $1 OR
			(COALESCE(ci.last_name,'') || ' ' || COALESCE(ci.first_name,'')) ILIKE $1
		)) OR
		(c.client_type = 'legal' AND COALESCE(clg.full_name_legal,'') ILIKE $1) OR
		COALESCE(ci.inn,'') ILIKE $1 OR COALESCE(clg.inn_legal,'') ILIKE $1
	)`
	args := []any{pat}
	n := 2
	if u.Role == auth.RoleLawyer {
		where += fmt.Sprintf(` AND EXISTS (
			SELECT 1 FROM case_clients cc
			JOIN cases cs ON cs.id = cc.case_id AND cs.is_deleted = false AND cs.lawyer_id = $%d
			WHERE cc.client_id = c.id
		)`, n)
		args = append(args, u.ID)
		n++
	}
	q := fmt.Sprintf(`
		SELECT c.id,
		  CASE
		    WHEN c.client_type = 'individual' THEN TRIM(COALESCE(ci.last_name,'') || ' ' || COALESCE(ci.first_name,'') || ' ' || COALESCE(ci.middle_name,''))
		    ELSE COALESCE(clg.full_name_legal,'')
		  END,
		  c.client_type::text
		FROM clients c
		LEFT JOIN clients_individual ci ON ci.client_id = c.id
		LEFT JOIN clients_legal clg ON clg.client_id = c.id
		WHERE %s
		ORDER BY c.id DESC
		LIMIT $%d
	`, where, n)
	args = append(args, limit)

	rows, err := a.DB.Pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []searchClientHit
	for rows.Next() {
		var r searchClientHit
		if err := rows.Scan(&r.ID, &r.Label, &r.ClientType); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, nil
}

func (a *API) searchCases(ctx context.Context, u rbac.ContextUser, pat string, limit int) ([]searchCaseHit, error) {
	where := `c.is_deleted = false AND (c.number ILIKE $1 OR c.title ILIKE $1)`
	args := []any{pat}
	n := 2
	if u.Role == auth.RoleLawyer {
		where += fmt.Sprintf(" AND c.lawyer_id = $%d", n)
		args = append(args, u.ID)
		n++
	}
	q := fmt.Sprintf(`
		SELECT c.id, c.number, c.title, c.status::text
		FROM cases c
		WHERE %s
		ORDER BY c.id DESC
		LIMIT $%d
	`, where, n)
	args = append(args, limit)
	rows, err := a.DB.Pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []searchCaseHit
	for rows.Next() {
		var r searchCaseHit
		if err := rows.Scan(&r.ID, &r.Number, &r.Title, &r.Status); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, nil
}
