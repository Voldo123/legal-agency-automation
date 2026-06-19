package http

import (
	"context"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"legal-agency/backend/internal/audit"
	"legal-agency/backend/internal/auth"
	"legal-agency/backend/internal/rbac"

	"github.com/gin-gonic/gin"
)

// maxCaseAmount соответствует DECIMAL(15,2) в БД (13 цифр до запятой).
const maxCaseAmount = 9999999999999.99

var caseTransitions = map[string][]string{
	"new":           {"in_progress"},
	"in_progress":   {"court", "closed"},
	"court":         {"enforcement", "closed"},
	"enforcement":   {"closed"},
	"closed":        {"archived"},
	"archived":      {},
}

func canCaseTransition(from, to string) bool {
	if from == to {
		return true
	}
	for _, t := range caseTransitions[from] {
		if t == to {
			return true
		}
	}
	return false
}

func (a *API) caseReadable(ctx context.Context, u rbac.ContextUser, caseID int64) bool {
	if u.Role == auth.RoleAdmin || u.Role == auth.RoleObserver || u.Role == auth.RoleLawyer {
		var n int
		err := a.DB.Pool.QueryRow(ctx, `
			SELECT COUNT(*)::int FROM cases WHERE id = $1 AND is_deleted = false
		`, caseID).Scan(&n)
		return err == nil && n > 0
	}
	return false
}

func (a *API) caseCategoryExists(ctx context.Context, code string) bool {
	var n int
	_ = a.DB.Pool.QueryRow(ctx, `SELECT COUNT(*)::int FROM case_categories WHERE code = $1`, code).Scan(&n)
	return n > 0
}

func (a *API) caseWritable(ctx context.Context, u rbac.ContextUser, caseID int64) bool {
	if u.Role == auth.RoleObserver {
		return false
	}
	if u.Role == auth.RoleAdmin || u.Role == auth.RoleLawyer {
		var n int
		err := a.DB.Pool.QueryRow(ctx, `
			SELECT COUNT(*)::int FROM cases WHERE id = $1 AND is_deleted = false
		`, caseID).Scan(&n)
		return err == nil && n > 0
	}
	return false
}

type caseListRow struct {
	ID          int64   `json:"id"`
	Number      string  `json:"number"`
	Title       string  `json:"title"`
	Status      string  `json:"status"`
	ClientLabel string  `json:"client_label,omitempty"`
	LawyerName  string  `json:"lawyer_name,omitempty"`
	Amount      float64 `json:"amount"`
}

func (a *API) CasesList(c *gin.Context) {
	u, ok := rbac.CurrentUser(c)
	if !ok {
		jsonErr(c, http.StatusUnauthorized, "unauthorized")
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	status := c.Query("status")
	lawyerIDParam := c.Query("lawyer_id")
	searchNumber := c.Query("search")

	limit, offset := limitOffset(c, 20, 100)

	where := `c.is_deleted = false`
	args := []any{}
	n := 1

	if status != "" {
		where += fmt.Sprintf(" AND c.status = $%d", n)
		args = append(args, status)
		n++
	}
	if lawyerIDParam != "" && u.Role == auth.RoleAdmin {
		lid, _ := strconv.ParseInt(lawyerIDParam, 10, 64)
		where += fmt.Sprintf(" AND c.lawyer_id = $%d", n)
		args = append(args, lid)
		n++
	}
	if searchNumber != "" {
		where += fmt.Sprintf(" AND c.number ILIKE $%d", n)
		args = append(args, "%"+searchNumber+"%")
		n++
	}
	if clientIDParam := c.Query("client_id"); clientIDParam != "" {
		cid, _ := strconv.ParseInt(clientIDParam, 10, 64)
		where += fmt.Sprintf(" AND EXISTS (SELECT 1 FROM case_clients cc_f WHERE cc_f.case_id = c.id AND cc_f.client_id = $%d)", n)
		args = append(args, cid)
		n++
	}

	orderSQL := orderClause(c, map[string]string{
		"id":        "c.id",
		"number":    "c.number",
		"title":     "c.title",
		"status":    "c.status",
		"amount":    "c.amount",
		"opened_at": "c.opened_at",
	}, "id")

	q := fmt.Sprintf(`
		WITH first_client AS (
		  SELECT cc.case_id, %s AS lbl
		  FROM case_clients cc
		  JOIN clients c ON c.id = cc.client_id AND c.is_deleted = false
		  %s
		)
		SELECT c.id, c.number, c.title, c.status, fc.lbl, u.full_name, COALESCE(c.amount,0)::float8
		FROM cases c
		LEFT JOIN LATERAL (
		  SELECT lbl FROM first_client f WHERE f.case_id = c.id ORDER BY lbl LIMIT 1
		) fc ON true
		JOIN users u ON u.id = c.lawyer_id
		WHERE %s
		ORDER BY %s
		LIMIT $%d OFFSET $%d
	`, sqlClientDisplayLabel, sqlJoinClientSubtypes, where, orderSQL, n, n+1)

	args = append(args, limit, offset)

	rows, err := a.DB.Pool.Query(ctx, q, args...)
	if err != nil {
		jsonErr(c, http.StatusInternalServerError, "db_error")
		return
	}
	defer rows.Close()

	out := make([]caseListRow, 0)
	for rows.Next() {
		var r caseListRow
		var lbl *string
		if err := rows.Scan(&r.ID, &r.Number, &r.Title, &r.Status, &lbl, &r.LawyerName, &r.Amount); err != nil {
			jsonErr(c, http.StatusInternalServerError, "db_error")
			return
		}
		if lbl != nil {
			r.ClientLabel = *lbl
		}
		out = append(out, r)
	}

	var total int
	countQ := fmt.Sprintf(`SELECT COUNT(*)::int FROM cases c WHERE %s`, where)
	_ = a.DB.Pool.QueryRow(ctx, countQ, args[:len(args)-2]...).Scan(&total)

	c.JSON(http.StatusOK, gin.H{"cases": out, "total": total})
}

type createCaseReq struct {
	Title     string  `json:"title"`
	ClientIDs []int64 `json:"client_ids"`
	Status    string  `json:"status"`
	Category  string  `json:"category"`
	Amount    float64 `json:"amount"`
	Defendant string  `json:"defendant"`
	LawyerID  int64   `json:"lawyer_id"`
}

func (a *API) CasesCreate(c *gin.Context) {
	if a.forbidObserverWrite(c) {
		return
	}
	var req createCaseReq
	if err := c.ShouldBindJSON(&req); err != nil || len(req.ClientIDs) == 0 || req.Title == "" {
		jsonErr(c, http.StatusUnprocessableEntity, "validation_error")
		return
	}
	u, _ := rbac.CurrentUser(c)
	lawyerID := req.LawyerID
	if u.Role == auth.RoleLawyer {
		lawyerID = u.ID
	}
	if lawyerID == 0 {
		jsonErr(c, http.StatusUnprocessableEntity, "lawyer_id required")
		return
	}
	st := req.Status
	if st == "" {
		st = "new"
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 8*time.Second)
	defer cancel()

	cat := strings.TrimSpace(req.Category)
	if cat != "" && !a.caseCategoryExists(ctx, cat) {
		jsonValidation(c, "недопустимая категория дела")
		return
	}

	tx, err := a.DB.Pool.Begin(ctx)
	if err != nil {
		jsonErr(c, http.StatusInternalServerError, "db_error")
		return
	}
	defer tx.Rollback(ctx)

	var caseID int64
	err = tx.QueryRow(ctx, `
		INSERT INTO cases (title, status, category, amount, defendant, lawyer_id)
		VALUES ($1, $2, NULLIF($3,''), $4, NULLIF($5,''), $6)
		RETURNING id
	`, req.Title, st, cat, req.Amount, req.Defendant, lawyerID).Scan(&caseID)
	if err != nil {
		jsonErr(c, http.StatusInternalServerError, "db_error")
		return
	}

	for _, cid := range req.ClientIDs {
		if _, err := tx.Exec(ctx, `INSERT INTO case_clients (case_id, client_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, caseID, cid); err != nil {
			jsonErr(c, http.StatusBadRequest, "bad_client")
			return
		}
	}

	if err := tx.Commit(ctx); err != nil {
		jsonErr(c, http.StatusInternalServerError, "db_error")
		return
	}

	uid := u.ID
	audit.Log(ctx, a.DB.Pool, &uid, clientIP(c), "case_create", "case", fmt.Sprintf("%d", caseID))

	detail, err := a.caseDetailJSON(ctx, caseID)
	if err != nil {
		c.JSON(http.StatusCreated, gin.H{"id": caseID})
		return
	}
	detail["id"] = caseID
	c.JSON(http.StatusCreated, detail)
}

func (a *API) CasesGet(c *gin.Context) {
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
	ctx, cancel := context.WithTimeout(c.Request.Context(), 8*time.Second)
	defer cancel()
	if !a.caseReadable(ctx, u, id) {
		jsonErr(c, http.StatusForbidden, "forbidden")
		return
	}
	detail, err := a.caseDetailJSON(ctx, id)
	if err != nil {
		jsonErr(c, http.StatusNotFound, "not_found")
		return
	}
	detail["can_write"] = a.caseWritable(ctx, u, id)
	c.JSON(http.StatusOK, detail)
}

type updateCaseReq struct {
	Title              string   `json:"title"`
	ClientIDs          []int64  `json:"client_ids"`
	Status             string   `json:"status"`
	StatusComment      string   `json:"status_change_comment"`
	Category           *string  `json:"category"`
	Amount             *float64 `json:"amount"`
	Defendant          string   `json:"defendant"`
	LawyerID           *int64   `json:"lawyer_id"`
	ClosedAt           *string  `json:"closed_at"`
}

func (a *API) CasesUpdate(c *gin.Context) {
	if a.forbidObserverWrite(c) {
		return
	}
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		jsonErr(c, http.StatusBadRequest, "bad_id")
		return
	}
	var req updateCaseReq
	if err := c.ShouldBindJSON(&req); err != nil {
		jsonErr(c, http.StatusUnprocessableEntity, "validation_error")
		return
	}
	if len(req.ClientIDs) > 0 {
		cleaned := make([]int64, 0, len(req.ClientIDs))
		seen := map[int64]struct{}{}
		for _, cid := range req.ClientIDs {
			if cid <= 0 {
				continue
			}
			if _, ok := seen[cid]; ok {
				continue
			}
			seen[cid] = struct{}{}
			cleaned = append(cleaned, cid)
		}
		if len(cleaned) == 0 {
			jsonValidation(c, "некорректные идентификаторы клиентов в деле")
			return
		}
		req.ClientIDs = cleaned
	}
	u, _ := rbac.CurrentUser(c)
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()
	if !a.caseWritable(ctx, u, id) {
		jsonErr(c, http.StatusForbidden, "forbidden")
		return
	}

	var oldStatus string
	if err := a.DB.Pool.QueryRow(ctx, `SELECT status FROM cases WHERE id=$1 AND is_deleted=false`, id).Scan(&oldStatus); err != nil {
		jsonErr(c, http.StatusNotFound, "not_found")
		return
	}

	newStatus := oldStatus
	if req.Status != "" {
		newStatus = req.Status
	}
	if newStatus != oldStatus {
		if req.StatusComment == "" {
			jsonValidation(c, "нужен комментарий к смене статуса")
			return
		}
		if !canCaseTransition(oldStatus, newStatus) {
			next := caseTransitions[oldStatus]
			msg := fmt.Sprintf("из статуса «%s» нельзя перейти в «%s»", oldStatus, newStatus)
			if len(next) > 0 {
				msg = fmt.Sprintf("из статуса «%s» можно перейти в: %s", oldStatus, strings.Join(next, ", "))
			} else {
				msg = fmt.Sprintf("статус «%s» финальный, смена невозможна", oldStatus)
			}
			c.AbortWithStatusJSON(http.StatusUnprocessableEntity, gin.H{
				"error":   "invalid_status_transition",
				"message": msg,
			})
			return
		}
	}

	tx, err := a.DB.Pool.Begin(ctx)
	if err != nil {
		jsonErrOrPg(c, err, "cases update begin")
		return
	}
	defer tx.Rollback(ctx)

	var lawyerID int64
	if err := tx.QueryRow(ctx, `SELECT lawyer_id FROM cases WHERE id=$1 FOR UPDATE`, id).Scan(&lawyerID); err != nil {
		jsonErr(c, http.StatusNotFound, "not_found")
		return
	}
	if u.Role == auth.RoleAdmin && req.LawyerID != nil && *req.LawyerID > 0 {
		newL := *req.LawyerID
		var exists int64
		if err := tx.QueryRow(ctx, `SELECT id FROM users WHERE id=$1`, newL).Scan(&exists); err != nil {
			jsonValidation(c, "указанный юрист не найден")
			return
		}
		lawyerID = newL
	}

	amount := 0.0
	if req.Amount != nil {
		amount = *req.Amount
	} else {
		if err := tx.QueryRow(ctx, `SELECT COALESCE(amount,0) FROM cases WHERE id=$1`, id).Scan(&amount); err != nil {
			jsonErrOrPg(c, err, "cases update load amount")
			return
		}
	}
	if math.Abs(amount) > maxCaseAmount {
		jsonValidation(c, "сумма по делу слишком велика или выходит за допустимый диапазон")
		return
	}

	title := strings.TrimSpace(req.Title)
	if title == "" {
		if err := tx.QueryRow(ctx, `SELECT title FROM cases WHERE id=$1`, id).Scan(&title); err != nil {
			jsonErrOrPg(c, err, "cases update load title")
			return
		}
	}
	if utf8.RuneCountInString(title) > 255 {
		jsonValidation(c, "название дела не длиннее 255 символов")
		return
	}

	defendant := req.Defendant
	var oldDef *string
	_ = tx.QueryRow(ctx, `SELECT defendant FROM cases WHERE id=$1`, id).Scan(&oldDef)
	if defendant == "" && oldDef != nil {
		defendant = *oldDef
	}

	var category string
	var oldCat *string
	_ = tx.QueryRow(ctx, `SELECT category FROM cases WHERE id=$1`, id).Scan(&oldCat)
	if req.Category != nil {
		category = strings.TrimSpace(*req.Category)
		if category != "" {
			if !a.caseCategoryExists(ctx, category) {
				jsonValidation(c, "недопустимая категория дела")
				return
			}
		}
	} else if oldCat != nil {
		category = *oldCat
	}

	closedAt := any(nil)
	if newStatus == "closed" && req.ClosedAt != nil && *req.ClosedAt != "" {
		closedAt = *req.ClosedAt
	} else if newStatus != "closed" {
		closedAt = nil
	}

	// Один и тот же $2 в "(status = $2) AND (CASE WHEN $2 = ...)" даёт в PostgreSQL 42P08
	// (разный вывод типа параметра). Явное приведение к типу колонки status.
	_, err = tx.Exec(ctx, `
		UPDATE cases SET
		  title = $1,
		  status = CAST($2 AS VARCHAR(30)),
		  category = NULLIF($3,''),
		  amount = $4,
		  defendant = NULLIF($5,''),
		  lawyer_id = $6,
		  closed_at = CASE WHEN CAST($2 AS VARCHAR(30)) = 'closed'
		    THEN COALESCE($7::date, closed_at, CURRENT_DATE) ELSE NULL END
		WHERE id = $8 AND is_deleted = false
	`, title, newStatus, category, amount, defendant, lawyerID, closedAt, id)
	if err != nil {
		jsonErrOrPg(c, err, fmt.Sprintf("cases update exec id=%d", id))
		return
	}

	if len(req.ClientIDs) > 0 {
		_, _ = tx.Exec(ctx, `DELETE FROM case_clients WHERE case_id=$1`, id)
		for _, cid := range req.ClientIDs {
			if _, err := tx.Exec(ctx, `INSERT INTO case_clients (case_id, client_id) VALUES ($1,$2)`, id, cid); err != nil {
				if respondPgErr(c, err) {
					return
				}
				jsonErr(c, http.StatusBadRequest, "bad_client")
				return
			}
		}
	}

	if newStatus != oldStatus {
		_, _ = tx.Exec(ctx, `
			INSERT INTO events (type, comment, event_date, case_id, created_by)
			VALUES ('lawyer_comment', $1, CURRENT_DATE, $2, $3)
		`, fmt.Sprintf("Смена статуса: %s → %s. %s", oldStatus, newStatus, req.StatusComment), id, u.ID)
	}

	if err := tx.Commit(ctx); err != nil {
		jsonErrOrPg(c, err, fmt.Sprintf("cases update commit id=%d", id))
		return
	}

	audit.Log(ctx, a.DB.Pool, &u.ID, clientIP(c), "case_update", "case", fmt.Sprintf("%d", id))
	if newStatus != oldStatus {
		audit.Log(ctx, a.DB.Pool, &u.ID, clientIP(c), "case_status_change", "case", fmt.Sprintf("%d", id))
		statusMsg := fmt.Sprintf("Смена статуса: %s → %s. %s", oldStatus, newStatus, req.StatusComment)
		a.notifyCaseClientsAboutTimeline(id, "Смена статуса дела", statusMsg)
	}

	detail, err := a.caseDetailJSON(ctx, id)
	if err != nil {
		jsonErrOrPg(c, err, fmt.Sprintf("cases detail after update id=%d", id))
		return
	}
	c.JSON(http.StatusOK, detail)
}

func (a *API) CasesDelete(c *gin.Context) {
	if a.forbidObserverWrite(c) {
		return
	}
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		jsonErr(c, http.StatusBadRequest, "bad_id")
		return
	}
	u, _ := rbac.CurrentUser(c)
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	if !a.caseWritable(ctx, u, id) {
		jsonErr(c, http.StatusForbidden, "forbidden")
		return
	}
	ct, err := a.DB.Pool.Exec(ctx, `UPDATE cases SET is_deleted=true, deleted_at=NOW() WHERE id=$1 AND is_deleted=false`, id)
	if err != nil || ct.RowsAffected() == 0 {
		jsonErr(c, http.StatusNotFound, "not_found")
		return
	}
	audit.Log(ctx, a.DB.Pool, &u.ID, clientIP(c), "case_delete", "case", fmt.Sprintf("%d", id))
	c.JSON(http.StatusOK, gin.H{"message": "ok"})
}

func (a *API) caseDetailJSON(ctx context.Context, caseID int64) (map[string]any, error) {
	var (
		number, title, status string
		category              *string
		amount                float64
		defendant             *string
		opened                time.Time
		closed                *time.Time
		lawyerID              int64
	)
	err := a.DB.Pool.QueryRow(ctx, `
		SELECT number, title, status, category, COALESCE(amount,0)::float8, defendant, opened_at, closed_at, lawyer_id
		FROM cases WHERE id = $1 AND is_deleted = false
	`, caseID).Scan(&number, &title, &status, &category, &amount, &defendant, &opened, &closed, &lawyerID)
	if err != nil {
		return nil, err
	}

	var lawyerName string
	var lawyerActive bool
	_ = a.DB.Pool.QueryRow(ctx, `SELECT full_name, is_active FROM users WHERE id=$1`, lawyerID).Scan(&lawyerName, &lawyerActive)

	clients := make([]clientDTO, 0)
	rows, err := a.DB.Pool.Query(ctx, `
		SELECT c.id FROM clients c
		JOIN case_clients cc ON cc.client_id = c.id
		WHERE cc.case_id = $1 AND c.is_deleted = false
		ORDER BY c.id
	`, caseID)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var cid int64
		if err := rows.Scan(&cid); err != nil {
			rows.Close()
			return nil, err
		}
		dto, err := a.loadClientDTO(ctx, cid)
		if err != nil {
			continue
		}
		clients = append(clients, dto)
	}
	rows.Close()

	out := map[string]any{
		"id":             caseID,
		"number":         number,
		"title":          title,
		"status":         status,
		"clients":        clients,
		"amount":         amount,
		"lawyer_id":      lawyerID,
		"lawyer_name":    lawyerName,
		"lawyer_active":  lawyerActive,
		"lawyer_former":  !lawyerActive,
		"opened_at":      opened.Format("2006-01-02"),
	}
	if category != nil {
		out["category"] = *category
	}
	if defendant != nil {
		out["defendant"] = *defendant
	}
	if closed != nil {
		out["closed_at"] = closed.Format("2006-01-02")
	}
	return out, nil
}
