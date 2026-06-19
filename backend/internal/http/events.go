package http

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"legal-agency/backend/internal/audit"
	"legal-agency/backend/internal/rbac"

	"github.com/gin-gonic/gin"
)

func (a *API) EventTypesList(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	rows, err := a.DB.Pool.Query(ctx, `
		SELECT code, name, requires_attachment, workflow_order
		FROM event_types ORDER BY workflow_order, code
	`)
	if err != nil {
		jsonErr(c, http.StatusInternalServerError, "db_error")
		return
	}
	defer rows.Close()
	list := make([]map[string]any, 0)
	for rows.Next() {
		var code, name string
		var reqAttach bool
		var order int
		if err := rows.Scan(&code, &name, &reqAttach, &order); err != nil {
			jsonErr(c, http.StatusInternalServerError, "db_error")
			return
		}
		list = append(list, map[string]any{
			"code": code, "name": name,
			"requires_attachment": reqAttach, "workflow_order": order,
		})
	}
	c.JSON(http.StatusOK, gin.H{"event_types": list})
}

func (a *API) EventsList(c *gin.Context) {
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

	evType := c.Query("type")
	limit, offset := limitOffset(c, 20, 200)

	where := `e.case_id = $1 AND e.is_deleted = false`
	args := []any{caseID}
	n := 2
	if evType != "" {
		where += fmt.Sprintf(` AND e.type = $%d`, n)
		args = append(args, evType)
		n++
	}

	q := fmt.Sprintf(`
		SELECT e.id, e.type, e.comment, e.event_date, e.created_at, e.created_by,
		  ecd.court_name,
		  ehd.hearing_date, ehd.hearing_format_code,
		  edd.decision_result_code,
		  epd.payment_amount, epd.payment_purpose,
		  erd.from_whom,
		  ead.instance,
		  ewd.writ_number
		FROM events e
		LEFT JOIN event_claim_details ecd ON ecd.event_id = e.id
		LEFT JOIN event_hearing_details ehd ON ehd.event_id = e.id
		LEFT JOIN event_decision_details edd ON edd.event_id = e.id
		LEFT JOIN event_payment_details epd ON epd.event_id = e.id
		LEFT JOIN event_response_details erd ON erd.event_id = e.id
		LEFT JOIN event_appeal_details ead ON ead.event_id = e.id
		LEFT JOIN event_writ_details ewd ON ewd.event_id = e.id
		WHERE %s
		ORDER BY e.event_date DESC, e.created_at DESC
		LIMIT $%d OFFSET $%d
	`, where, n, n+1)
	args = append(args, limit, offset)

	rows, err := a.DB.Pool.Query(ctx, q, args...)
	if err != nil {
		jsonErr(c, http.StatusInternalServerError, "db_error")
		return
	}
	defer rows.Close()

	list := make([]map[string]any, 0)
	for rows.Next() {
		var (
			id, createdBy      int64
			typ, comment       string
			evDate             time.Time
			created            time.Time
			courtName          *string
			hearingDate        *time.Time
			hearingFmt         *string
			decision           *string
			payAmt             *float64
			payPurpose         *string
			fromWhom, inst, wn *string
		)
		if err := rows.Scan(&id, &typ, &comment, &evDate, &created, &createdBy, &courtName, &hearingDate, &hearingFmt, &decision, &payAmt, &payPurpose, &fromWhom, &inst, &wn); err != nil {
			jsonErr(c, http.StatusInternalServerError, "db_error")
			return
		}
		m := map[string]any{
			"id": id, "type": typ, "comment": comment,
			"event_date": evDate.Format("2006-01-02"), "created_at": created.Format(time.RFC3339),
			"created_by": createdBy,
		}
		if courtName != nil {
			m["court_name"] = *courtName
		}
		if hearingDate != nil {
			m["hearing_date"] = hearingDate.Format(time.RFC3339)
		}
		if hearingFmt != nil {
			m["hearing_format"] = *hearingFmt
		}
		if decision != nil {
			m["decision_result"] = *decision
		}
		if payAmt != nil {
			m["payment_amount"] = *payAmt
		}
		if payPurpose != nil {
			m["payment_purpose"] = *payPurpose
		}
		if fromWhom != nil {
			m["from_whom"] = *fromWhom
		}
		if inst != nil {
			m["instance"] = *inst
		}
		if wn != nil {
			m["writ_number"] = *wn
		}

		files, _ := a.eventFiles(ctx, id)
		m["files"] = files

		list = append(list, m)
	}

	var total int
	countQ := fmt.Sprintf(`SELECT COUNT(*)::int FROM events e WHERE %s`, where)
	_ = a.DB.Pool.QueryRow(ctx, countQ, args[:len(args)-2]...).Scan(&total)

	c.JSON(http.StatusOK, gin.H{"events": list, "total": total})
}

func (a *API) eventFiles(ctx context.Context, eventID int64) ([]map[string]any, error) {
	rows, err := a.DB.Pool.Query(ctx, `
		SELECT f.id, f.file_name, f.file_size, f.mime_type
		FROM files f
		JOIN event_files ef ON ef.file_id = f.id
		WHERE ef.event_id = $1 AND f.is_deleted = false
	`, eventID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]map[string]any, 0)
	for rows.Next() {
		var id, size int64
		var name, mime string
		if err := rows.Scan(&id, &name, &size, &mime); err != nil {
			return nil, err
		}
		out = append(out, map[string]any{
			"id": id, "file_name": name, "file_size": size, "mime_type": mime,
			"download_url": fmt.Sprintf("%s/api/files/%d/download", a.Cfg.BaseURL, id),
		})
	}
	return out, nil
}

// EventsCreateJSON — создание события JSON (без файлов); файлы отдельно через multipart можно расширить.
func (a *API) EventsCreate(c *gin.Context) {
	if a.forbidObserverWrite(c) {
		return
	}
	caseID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		jsonErr(c, http.StatusBadRequest, "bad_id")
		return
	}
	u, _ := rbac.CurrentUser(c)
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()
	if !a.caseWritable(ctx, u, caseID) {
		jsonErr(c, http.StatusForbidden, "forbidden")
		return
	}

	var body map[string]any
	if err := c.ShouldBindJSON(&body); err != nil {
		jsonErr(c, http.StatusUnprocessableEntity, "validation_error")
		return
	}
	typ := str(body["type"])
	if typ == "" || len(str(body["comment"])) == 0 || len(str(body["comment"])) > 2000 {
		jsonValidation(c, "тип и комментарий обязательны (комментарий до 2000)")
		return
	}

	var requiresAttachment bool
	_ = a.DB.Pool.QueryRow(ctx, `
		SELECT requires_attachment FROM event_types WHERE code = $1
	`, typ).Scan(&requiresAttachment)

	fileIDs := parseInt64Slice(body["file_ids"])
	sourceTask := str(body["source_document_task_id"])
	if requiresAttachment && len(fileIDs) == 0 && sourceTask == "" {
		jsonValidation(c, "Для этого типа события нужно прикрепить документ (файл или сгенерированный документ по делу)")
		return
	}
	evDate := str(body["event_date"])
	if evDate == "" {
		evDate = time.Now().Format("2006-01-02")
	}

	var sourceTaskPtr *string
	if sourceTask != "" {
		sourceTaskPtr = &sourceTask
	}

	var id int64
	err = a.DB.Pool.QueryRow(ctx, `
		INSERT INTO events (type, comment, event_date, case_id, created_by, source_document_task_id)
		VALUES ($1, $2, $3::date, $4, $5, NULLIF($6,'')::uuid)
		RETURNING id
	`,
		typ, str(body["comment"]), evDate, caseID, u.ID, sourceTaskPtr,
	).Scan(&id)
	if err != nil {
		jsonErr(c, http.StatusInternalServerError, "db_error")
		return
	}
	if err := a.insertEventDetails(ctx, id, typ, body); err != nil {
		jsonErr(c, http.StatusInternalServerError, "db_error")
		return
	}

	if sourceTask != "" {
		if fid, err := a.ensureFileForDocumentTask(ctx, sourceTask, caseID, u.ID); err == nil && fid > 0 {
			fileIDs = appendUniqueInt64(fileIDs, fid)
		}
	}

	for _, fid := range fileIDs {
		_, _ = a.DB.Pool.Exec(ctx, `
			INSERT INTO event_files (event_id, file_id) VALUES ($1, $2)
			ON CONFLICT (event_id, file_id) DO NOTHING
		`, id, fid)
	}

	audit.Log(ctx, a.DB.Pool, &u.ID, clientIP(c), "event_create", "event", fmt.Sprintf("%d", id))

	a.notifyCaseClientsAboutTimeline(caseID, eventTimelineHeadline(typ), str(body["comment"]))

	var lid int64
	_ = a.DB.Pool.QueryRow(ctx, `SELECT lawyer_id FROM cases WHERE id=$1`, caseID).Scan(&lid)
	caseNum := ""
	_ = a.DB.Pool.QueryRow(ctx, `SELECT number FROM cases WHERE id=$1`, caseID).Scan(&caseNum)

	a.notifyNewEventDB(ctx, lid, caseID, id, typ)
	a.Hub.SendToUser(lid, "new_event", map[string]any{
		"event_id":    id,
		"case_id":     caseID,
		"case_number": caseNum,
		"event_type":  typ,
	})

	c.JSON(http.StatusCreated, gin.H{"id": id})
}

func (a *API) notifyNewEventDB(ctx context.Context, lawyerID, caseID, eventID int64, eventType string) {
	caseNum := ""
	_ = a.DB.Pool.QueryRow(ctx, `SELECT number FROM cases WHERE id=$1`, caseID).Scan(&caseNum)
	p := map[string]any{
		"event_id":    eventID,
		"case_number": caseNum,
		"case_id":     caseID,
		"event_type":  eventType,
	}
	b, err := json.Marshal(p)
	if err != nil {
		return
	}
	_, _ = a.DB.Pool.Exec(ctx, `
		INSERT INTO notifications (type, payload, user_id)
		VALUES ('new_event', $1::jsonb, $2)
	`, b, lawyerID)
}

func (a *API) EventsUpdate(c *gin.Context) {
	if a.forbidObserverWrite(c) {
		return
	}
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		jsonErr(c, http.StatusBadRequest, "bad_id")
		return
	}
	u, _ := rbac.CurrentUser(c)
	ctx, cancel := context.WithTimeout(c.Request.Context(), 8*time.Second)
	defer cancel()

	var caseID int64
	if err := a.DB.Pool.QueryRow(ctx, `SELECT case_id FROM events WHERE id=$1 AND is_deleted=false`, id).Scan(&caseID); err != nil {
		jsonErr(c, http.StatusNotFound, "not_found")
		return
	}
	if !a.caseWritable(ctx, u, caseID) {
		jsonErr(c, http.StatusForbidden, "forbidden")
		return
	}

	var body map[string]any
	if err := c.ShouldBindJSON(&body); err != nil {
		jsonErr(c, http.StatusUnprocessableEntity, "validation_error")
		return
	}
	newTyp := str(body["type"])
	_, err = a.DB.Pool.Exec(ctx, `
		UPDATE events SET
		  type = COALESCE(NULLIF($1,''), type),
		  comment = COALESCE(NULLIF($2,''), comment),
		  event_date = COALESCE(NULLIF($3,'')::date, event_date)
		WHERE id = $4 AND is_deleted = false
	`,
		newTyp, str(body["comment"]), str(body["event_date"]), id,
	)
	if err != nil {
		jsonErr(c, http.StatusInternalServerError, "db_error")
		return
	}
	var curTyp string
	_ = a.DB.Pool.QueryRow(ctx, `SELECT type FROM events WHERE id=$1`, id).Scan(&curTyp)
	if newTyp != "" {
		curTyp = newTyp
	}
	a.clearEventDetails(ctx, id)
	if err := a.insertEventDetails(ctx, id, curTyp, body); err != nil {
		jsonErr(c, http.StatusInternalServerError, "db_error")
		return
	}
	audit.Log(ctx, a.DB.Pool, &u.ID, clientIP(c), "event_update", "event", fmt.Sprintf("%d", id))
	c.JSON(http.StatusOK, gin.H{"message": "ok"})
}

func (a *API) EventsDelete(c *gin.Context) {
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
	var caseID int64
	if err := a.DB.Pool.QueryRow(ctx, `SELECT case_id FROM events WHERE id=$1 AND is_deleted=false`, id).Scan(&caseID); err != nil {
		jsonErr(c, http.StatusNotFound, "not_found")
		return
	}
	if !a.caseWritable(ctx, u, caseID) {
		jsonErr(c, http.StatusForbidden, "forbidden")
		return
	}
	ct, err := a.DB.Pool.Exec(ctx, `UPDATE events SET is_deleted=true, deleted_at=NOW() WHERE id=$1`, id)
	if err != nil || ct.RowsAffected() == 0 {
		jsonErr(c, http.StatusNotFound, "not_found")
		return
	}
	audit.Log(ctx, a.DB.Pool, &u.ID, clientIP(c), "event_delete", "event", fmt.Sprintf("%d", id))
	c.JSON(http.StatusOK, gin.H{"message": "ok"})
}
