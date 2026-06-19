package http

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"legal-agency/backend/internal/auth"
	"legal-agency/backend/internal/rbac"

	"github.com/gin-gonic/gin"
)

func (a *API) DashboardStats(c *gin.Context) {
	u, ok := rbac.CurrentUser(c)
	if !ok {
		jsonErr(c, http.StatusUnauthorized, "unauthorized")
		return
	}
	if u.Role == auth.RoleObserver {
		jsonErr(c, http.StatusForbidden, "forbidden")
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 8*time.Second)
	defer cancel()

	lawyerFilter := ""
	args := []any{}
	if u.Role == auth.RoleLawyer {
		lawyerFilter = " AND c.lawyer_id = $1"
		args = append(args, u.ID)
	}

	var active, court, deadline int
	q1 := fmt.Sprintf(`
		SELECT COUNT(*)::int FROM cases c
		WHERE c.is_deleted = false %s
		  AND c.status NOT IN ('closed','archived')
	`, lawyerFilter)
	_ = a.DB.Pool.QueryRow(ctx, q1, args...).Scan(&active)

	q2 := fmt.Sprintf(`
		SELECT COUNT(*)::int FROM cases c
		WHERE c.is_deleted = false %s AND c.status = 'court'
	`, lawyerFilter)
	_ = a.DB.Pool.QueryRow(ctx, q2, args...).Scan(&court)

	q3 := fmt.Sprintf(`
		SELECT COUNT(DISTINCT c.id)::int
		FROM cases c
		JOIN events e ON e.case_id = c.id AND e.is_deleted = false AND e.type = 'hearing_scheduled'
		JOIN event_hearing_details ehd ON ehd.event_id = e.id
		WHERE c.is_deleted = false %s
		  AND ehd.hearing_date::date <= (CURRENT_DATE + 3)
		  AND ehd.hearing_date::date >= CURRENT_DATE
	`, lawyerFilter)
	_ = a.DB.Pool.QueryRow(ctx, q3, args...).Scan(&deadline)

	c.JSON(http.StatusOK, gin.H{
		"active_cases":        active,
		"court_cases":         court,
		"upcoming_deadlines": deadline,
	})
}

type dashCaseRow struct {
	ID            int64  `json:"id"`
	Number        string `json:"number"`
	Client        string `json:"client"`
	Status        string `json:"status"`
	LastEvent     string `json:"last_event,omitempty"`
	LastEventType string `json:"last_event_type,omitempty"`
}

func (a *API) DashboardMyCases(c *gin.Context) {
	u, ok := rbac.CurrentUser(c)
	if !ok {
		jsonErr(c, http.StatusUnauthorized, "unauthorized")
		return
	}
	if u.Role == auth.RoleObserver {
		jsonErr(c, http.StatusForbidden, "forbidden")
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()
	limit, offset := limitOffset(c, 20, 100)

	lawyerFilter := ""
	args := []any{}
	idx := 1
	if u.Role == auth.RoleLawyer {
		lawyerFilter = fmt.Sprintf(" AND c.lawyer_id = $%d", idx)
		args = append(args, u.ID)
		idx++
	}

	q := fmt.Sprintf(`
		WITH lc AS (
		  SELECT e.case_id, MAX(e.event_date) AS d
		  FROM events e WHERE e.is_deleted = false GROUP BY e.case_id
		),
		le AS (
		  SELECT DISTINCT ON (e.case_id)
		    e.case_id, e.event_date, e.type
		  FROM events e
		  JOIN lc ON lc.case_id = e.case_id AND lc.d = e.event_date
		  WHERE e.is_deleted = false
		  ORDER BY e.case_id, e.created_at DESC
		),
		fc AS (
		  SELECT cc.case_id, ` + sqlClientDisplayLabel + ` AS lbl
		  FROM case_clients cc
		  JOIN clients c ON c.id = cc.client_id AND c.is_deleted = false
		  ` + sqlJoinClientSubtypes + `
		)
		SELECT c.id, c.number, COALESCE(fc2.lbl,''), c.status, le.event_date, le.type
		FROM cases c
		LEFT JOIN LATERAL (
		  SELECT lbl FROM fc WHERE fc.case_id = c.id ORDER BY lbl LIMIT 1
		) fc2 ON true
		LEFT JOIN le ON le.case_id = c.id
		WHERE c.is_deleted = false %s
		ORDER BY c.id DESC
		LIMIT $%d OFFSET $%d
	`, lawyerFilter, idx, idx+1)
	args = append(args, limit, offset)

	rows, err := a.DB.Pool.Query(ctx, q, args...)
	if err != nil {
		jsonErr(c, http.StatusInternalServerError, "db_error")
		return
	}
	defer rows.Close()
	out := make([]dashCaseRow, 0)
	for rows.Next() {
		var r dashCaseRow
		var lastD *time.Time
		var lastT *string
		if err := rows.Scan(&r.ID, &r.Number, &r.Client, &r.Status, &lastD, &lastT); err != nil {
			jsonErr(c, http.StatusInternalServerError, "db_error")
			return
		}
		if lastD != nil {
			r.LastEvent = lastD.Format("2006-01-02")
		}
		if lastT != nil {
			r.LastEventType = *lastT
		}
		out = append(out, r)
	}
	c.JSON(http.StatusOK, gin.H{"cases": out})
}

func (a *API) DashboardHearings(c *gin.Context) {
	u, ok := rbac.CurrentUser(c)
	if !ok {
		jsonErr(c, http.StatusUnauthorized, "unauthorized")
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	lawyerFilter := ""
	args := []any{}
	if u.Role == auth.RoleLawyer {
		lawyerFilter = " AND c.lawyer_id = $1"
		args = append(args, u.ID)
	}

	q := fmt.Sprintf(`
		SELECT ehd.hearing_date, c.number, c.id, COALESCE(ecd.court_name,'')
		FROM events e
		JOIN event_hearing_details ehd ON ehd.event_id = e.id
		LEFT JOIN event_claim_details ecd ON ecd.event_id = e.id
		JOIN cases c ON c.id = e.case_id
		WHERE e.is_deleted = false AND c.is_deleted = false
		  AND e.type = 'hearing_scheduled'
		  AND ehd.hearing_date::date >= CURRENT_DATE
		  AND ehd.hearing_date::date <= CURRENT_DATE + 7
		  %s
		ORDER BY ehd.hearing_date ASC
	`, lawyerFilter)

	rows, err := a.DB.Pool.Query(ctx, q, args...)
	if err != nil {
		jsonErr(c, http.StatusInternalServerError, "db_error")
		return
	}
	defer rows.Close()
	list := make([]map[string]any, 0)
	for rows.Next() {
		var hd time.Time
		var num string
		var cid int64
		var court string
		if err := rows.Scan(&hd, &num, &cid, &court); err != nil {
			jsonErr(c, http.StatusInternalServerError, "db_error")
			return
		}
		list = append(list, map[string]any{
			"hearing_date": hd.Format(time.RFC3339),
			"case_number":  num,
			"case_id":      cid,
			"court":        court,
		})
	}
	c.JSON(http.StatusOK, gin.H{"hearings": list})
}
