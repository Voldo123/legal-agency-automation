package http

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"legal-agency/backend/internal/audit"
	"legal-agency/backend/internal/auth"
	"legal-agency/backend/internal/rbac"

	"github.com/gin-gonic/gin"
)

var phoneRE = regexp.MustCompile(`^\+7\d{10}$`)

type clientDTO struct {
	ID         int64  `json:"id"`
	ClientType string `json:"client_type"`
	CreatedAt  string `json:"created_at"`

	Phone string `json:"phone,omitempty"`
	Email string `json:"email,omitempty"`

	FirstName            *string `json:"first_name,omitempty"`
	LastName             *string `json:"last_name,omitempty"`
	MiddleName           *string `json:"middle_name,omitempty"`
	PassportSeries       *string `json:"passport_series,omitempty"`
	PassportNumber       *string `json:"passport_number,omitempty"`
	PassportIssuedBy     *string `json:"passport_issued_by,omitempty"`
	PassportIssueDate    *string `json:"passport_issue_date,omitempty"`
	Inn                  *string `json:"inn,omitempty"`
	Snils                *string `json:"snils,omitempty"`
	RegistrationAddress  *string `json:"registration_address,omitempty"`
	BirthDate            *string `json:"birth_date,omitempty"`
	FullNameLegal        *string `json:"full_name_legal,omitempty"`
	ShortNameLegal       *string `json:"short_name_legal,omitempty"`
	InnLegal             *string `json:"inn_legal,omitempty"`
	Kpp                  *string `json:"kpp,omitempty"`
	Ogrn                 *string `json:"ogrn,omitempty"`
	DirectorName         *string `json:"director_name,omitempty"`
	LegalAddress         *string `json:"legal_address,omitempty"`
	Bik                  *string `json:"bik,omitempty"`
	CorrespondentAccount *string `json:"correspondent_account,omitempty"`
	SettlementAccount    *string `json:"settlement_account,omitempty"`
}

func (a *API) ClientsList(c *gin.Context) {
	u, ok := rbac.CurrentUser(c)
	if !ok {
		jsonErr(c, http.StatusUnauthorized, "unauthorized")
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	assignable := c.Query("assignable") == "1" || c.Query("assignable") == "true"

	ctype := c.Query("type")
	search := strings.TrimSpace(c.Query("search"))
	inn := strings.TrimSpace(c.Query("inn"))

	sort := c.DefaultQuery("sort", "created_at")
	order := strings.ToLower(c.DefaultQuery("order", "desc"))
	if order != "asc" && order != "desc" {
		order = "desc"
	}
	limit, offset := limitOffset(c, 20, 100)

	var typeArg any
	if ctype == "individual" || ctype == "legal" {
		typeArg = ctype
	} else {
		typeArg = nil
	}

	var searchArg any
	if search != "" {
		searchArg = "%" + search + "%"
	} else {
		searchArg = nil
	}

	var innArg any
	if inn != "" {
		innArg = inn
	} else {
		innArg = nil
	}

	lawyerScope := ""
	scopeArgs := []any{}
	scopeN := 4
	if u.Role == auth.RoleLawyer && assignable {
		lawyerScope = fmt.Sprintf(` AND EXISTS (
			SELECT 1 FROM case_clients cc
			JOIN cases cs ON cs.id = cc.case_id AND cs.is_deleted = false AND cs.lawyer_id = $%d
			WHERE cc.client_id = c.id
		)`, scopeN)
		scopeArgs = append(scopeArgs, u.ID)
		scopeN++
	}

	orderSQL := "created_at DESC"
	if sort == "name" {
		if order == "asc" {
			orderSQL = "sort_name ASC NULLS LAST"
		} else {
			orderSQL = "sort_name DESC NULLS LAST"
		}
	} else {
		if order == "asc" {
			orderSQL = "created_at ASC"
		} else {
			orderSQL = "created_at DESC"
		}
	}

	q := fmt.Sprintf(`
		WITH base AS (
		  SELECT c.id, c.created_at,
		    CASE
		      WHEN c.client_type = 'individual' THEN ci.last_name || ' ' || ci.first_name
		      ELSE cl.full_name_legal
		    END AS sort_name
		  FROM clients c
		  LEFT JOIN clients_individual ci ON ci.client_id = c.id
		  LEFT JOIN clients_legal cl ON cl.client_id = c.id
		  WHERE c.is_deleted = false
		    AND ($1::text IS NULL OR c.client_type = $1)
		    AND ($2::text IS NULL OR ci.inn = $2 OR cl.inn_legal = $2)
		    AND ($3::text IS NULL OR (
		      (c.client_type = 'individual' AND (
		        ci.last_name ILIKE $3 OR ci.first_name ILIKE $3 OR COALESCE(ci.middle_name,'') ILIKE $3
		      ))
		      OR (c.client_type = 'legal' AND cl.full_name_legal ILIKE $3)
		    ))
		    %s
		)
		SELECT id FROM base
		ORDER BY %s
		LIMIT $%d OFFSET $%d
	`, lawyerScope, orderSQL, scopeN, scopeN+1)

	listArgs := append([]any{typeArg, innArg, searchArg}, scopeArgs...)
	listArgs = append(listArgs, limit, offset)
	rows, err := a.DB.Pool.Query(ctx, q, listArgs...)
	if err != nil {
		jsonErr(c, http.StatusInternalServerError, "db_error")
		return
	}
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			jsonErr(c, http.StatusInternalServerError, "db_error")
			return
		}
		ids = append(ids, id)
	}
	rows.Close()

	var total int
	countQ := fmt.Sprintf(`
		SELECT COUNT(*)::int
		FROM clients c
		LEFT JOIN clients_individual ci ON ci.client_id = c.id
		LEFT JOIN clients_legal cl ON cl.client_id = c.id
		WHERE c.is_deleted = false
		  AND ($1::text IS NULL OR c.client_type = $1)
		  AND ($2::text IS NULL OR ci.inn = $2 OR cl.inn_legal = $2)
		  AND ($3::text IS NULL OR (
		    (c.client_type = 'individual' AND (
		      ci.last_name ILIKE $3 OR ci.first_name ILIKE $3 OR COALESCE(ci.middle_name,'') ILIKE $3
		    ))
		    OR (c.client_type = 'legal' AND cl.full_name_legal ILIKE $3)
		  ))
		  %s
	`, lawyerScope)
	countArgs := append([]any{typeArg, innArg, searchArg}, scopeArgs...)
	_ = a.DB.Pool.QueryRow(ctx, countQ, countArgs...).Scan(&total)

	clients := make([]clientDTO, 0, len(ids))
	for _, id := range ids {
		dto, err := a.loadClientDTO(ctx, id)
		if err != nil {
			continue
		}
		clients = append(clients, dto)
	}

	c.JSON(http.StatusOK, gin.H{"clients": clients, "total": total})
}

func strPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func (a *API) loadClientDTO(ctx context.Context, id int64) (clientDTO, error) {
	var dto clientDTO
	var created time.Time
	var phone, email *string
	var (
		fn, mn, ln, ps, pn, pib *string
		pid                      *time.Time
		inn, snils, reg          *string
		bd                       *time.Time
		fl, sl, il, kpp, ogrn, dn, la, bik, ca, sa *string
	)
	err := a.DB.Pool.QueryRow(ctx, `
		SELECT
		  c.id, c.client_type, c.created_at,
		  c.phone, c.email,
		  ci.first_name, ci.middle_name, ci.last_name,
		  ci.passport_series, ci.passport_number, ci.passport_issued_by, ci.passport_issue_date,
		  ci.inn, ci.snils, ci.registration_address, ci.birth_date,
		  cl.full_name_legal, cl.short_name_legal, cl.inn_legal, cl.kpp, cl.ogrn, cl.director_name, cl.legal_address,
		  cl.bik, cl.correspondent_account, cl.settlement_account
		FROM clients c
		LEFT JOIN clients_individual ci ON ci.client_id = c.id
		LEFT JOIN clients_legal cl ON cl.client_id = c.id
		WHERE c.id = $1 AND c.is_deleted = false
	`, id).Scan(
		&dto.ID, &dto.ClientType, &created,
		&phone, &email,
		&fn, &mn, &ln,
		&ps, &pn, &pib, &pid,
		&inn, &snils, &reg, &bd,
		&fl, &sl, &il, &kpp, &ogrn, &dn, &la,
		&bik, &ca, &sa,
	)
	if err != nil {
		return dto, err
	}
	dto.CreatedAt = created.Format(time.RFC3339)
	if phone != nil {
		dto.Phone = *phone
	}
	if email != nil {
		dto.Email = *email
	}
	dto.FirstName, dto.MiddleName, dto.LastName = fn, mn, ln
	dto.PassportSeries, dto.PassportNumber, dto.PassportIssuedBy = ps, pn, pib
	if pid != nil {
		s := pid.Format("2006-01-02")
		dto.PassportIssueDate = &s
	}
	dto.Inn, dto.Snils, dto.RegistrationAddress = inn, snils, reg
	if bd != nil {
		s := bd.Format("2006-01-02")
		dto.BirthDate = &s
	}
	dto.FullNameLegal, dto.ShortNameLegal, dto.InnLegal = fl, sl, il
	dto.Kpp, dto.Ogrn, dto.DirectorName, dto.LegalAddress = kpp, ogrn, dn, la
	dto.Bik, dto.CorrespondentAccount, dto.SettlementAccount = bik, ca, sa
	return dto, nil
}

func (a *API) ClientsGet(c *gin.Context) {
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
	ctx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Second)
	defer cancel()
	if !a.clientReadable(ctx, u, id) {
		jsonErr(c, http.StatusForbidden, "forbidden")
		return
	}
	dto, err := a.loadClientDTO(ctx, id)
	if err != nil {
		jsonErr(c, http.StatusNotFound, "not_found")
		return
	}
	raw, _ := json.Marshal(dto)
	out := map[string]any{}
	_ = json.Unmarshal(raw, &out)
	out["can_write"] = a.clientWritable(ctx, u, id)
	c.JSON(http.StatusOK, out)
}

func (a *API) ClientsCreate(c *gin.Context) {
	if a.forbidObserverWrite(c) {
		return
	}
	var body map[string]any
	if err := c.ShouldBindJSON(&body); err != nil {
		jsonErr(c, http.StatusUnprocessableEntity, "validation_error")
		return
	}
	ctype, _ := body["client_type"].(string)
	if ctype != "individual" && ctype != "legal" {
		jsonValidation(c, "client_type invalid")
		return
	}
	if err := validateClientPayload(ctype, body, true); err != nil {
		jsonValidation(c, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	u, _ := rbac.CurrentUser(c)
	if u.Role == auth.RoleLawyer {
		// lawyers may create clients
	}

	var id int64
	if ctype == "individual" {
		tx, err := a.DB.Pool.Begin(ctx)
		if err != nil {
			jsonErr(c, http.StatusInternalServerError, "db_error")
			return
		}
		defer tx.Rollback(ctx)
		if err := tx.QueryRow(ctx, `
			INSERT INTO clients (client_type, phone, email) VALUES ('individual', $1, $2) RETURNING id
		`, str(body["phone"]), str(body["email"])).Scan(&id); err != nil {
			jsonErr(c, http.StatusConflict, "conflict")
			return
		}
		_, err = tx.Exec(ctx, `
			INSERT INTO clients_individual (
			  client_id, first_name, last_name, middle_name,
			  passport_series, passport_number, passport_issued_by, passport_issue_date,
			  inn, snils, registration_address, birth_date
			) VALUES (
			  $1, $2, $3, NULLIF($4,''),
			  $5, $6, $7, $8::date,
			  NULLIF($9,''), NULLIF($10,''), $11, NULLIF($12,'')::date
			)
		`,
			id,
			str(body["first_name"]), str(body["last_name"]), str(body["middle_name"]),
			str(body["passport_series"]), str(body["passport_number"]), str(body["passport_issued_by"]), str(body["passport_issue_date"]),
			str(body["inn"]), str(body["snils"]), str(body["registration_address"]), str(body["birth_date"]),
		)
		if err != nil {
			jsonErr(c, http.StatusConflict, "conflict")
			return
		}
		if err := tx.Commit(ctx); err != nil {
			jsonErr(c, http.StatusInternalServerError, "db_error")
			return
		}
	} else {
		tx, err := a.DB.Pool.Begin(ctx)
		if err != nil {
			jsonErr(c, http.StatusInternalServerError, "db_error")
			return
		}
		defer tx.Rollback(ctx)
		if err := tx.QueryRow(ctx, `
			INSERT INTO clients (client_type, phone, email) VALUES ('legal', $1, $2) RETURNING id
		`, str(body["phone"]), str(body["email"])).Scan(&id); err != nil {
			jsonErr(c, http.StatusConflict, "conflict")
			return
		}
		_, err = tx.Exec(ctx, `
			INSERT INTO clients_legal (
			  client_id, full_name_legal, short_name_legal, inn_legal, kpp, ogrn,
			  director_name, legal_address, bik, correspondent_account, settlement_account
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		`,
			id,
			str(body["full_name_legal"]), str(body["short_name_legal"]), str(body["inn_legal"]), str(body["kpp"]), str(body["ogrn"]),
			str(body["director_name"]), str(body["legal_address"]),
			str(body["bik"]), str(body["correspondent_account"]), str(body["settlement_account"]),
		)
		if err != nil {
			jsonErr(c, http.StatusConflict, "conflict")
			return
		}
		if err := tx.Commit(ctx); err != nil {
			jsonErr(c, http.StatusInternalServerError, "db_error")
			return
		}
	}

	uid := u.ID
	audit.Log(ctx, a.DB.Pool, &uid, clientIP(c), "client_create", "client", fmt.Sprintf("%d", id))

	dto, _ := a.loadClientDTO(ctx, id)
	c.JSON(http.StatusCreated, dto)
}

func (a *API) ClientsUpdate(c *gin.Context) {
	if a.forbidObserverWrite(c) {
		return
	}
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		jsonErr(c, http.StatusBadRequest, "bad_id")
		return
	}
	var body map[string]any
	if err := c.ShouldBindJSON(&body); err != nil {
		jsonErr(c, http.StatusUnprocessableEntity, "validation_error")
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 8*time.Second)
	defer cancel()

	u, _ := rbac.CurrentUser(c)
	if !a.clientWritable(ctx, u, id) {
		jsonErr(c, http.StatusForbidden, "forbidden")
		return
	}

	var ctype string
	err = a.DB.Pool.QueryRow(ctx, `SELECT client_type FROM clients WHERE id=$1 AND is_deleted=false`, id).Scan(&ctype)
	if err != nil {
		jsonErr(c, http.StatusNotFound, "not_found")
		return
	}
	if err := validateClientPayload(ctype, body, false); err != nil {
		jsonValidation(c, err.Error())
		return
	}

	_, err = a.DB.Pool.Exec(ctx, `
		UPDATE clients SET phone = $1, email = $2 WHERE id = $3 AND is_deleted = false
	`, str(body["phone"]), str(body["email"]), id)
	if err != nil {
		jsonErr(c, http.StatusConflict, "conflict")
		return
	}
	if ctype == "individual" {
		_, err = a.DB.Pool.Exec(ctx, `
			UPDATE clients_individual SET
			  first_name = $1, last_name = $2, middle_name = NULLIF($3,''),
			  passport_series = $4, passport_number = $5, passport_issued_by = $6, passport_issue_date = $7::date,
			  inn = NULLIF($8,''), snils = NULLIF($9,''), registration_address = $10, birth_date = NULLIF($11,'')::date
			WHERE client_id = $12
		`,
			str(body["first_name"]), str(body["last_name"]), str(body["middle_name"]),
			str(body["passport_series"]), str(body["passport_number"]), str(body["passport_issued_by"]), str(body["passport_issue_date"]),
			str(body["inn"]), str(body["snils"]), str(body["registration_address"]), str(body["birth_date"]),
			id,
		)
	} else {
		_, err = a.DB.Pool.Exec(ctx, `
			UPDATE clients_legal SET
			  full_name_legal = $1, short_name_legal = $2, inn_legal = $3, kpp = $4, ogrn = $5,
			  director_name = $6, legal_address = $7,
			  bik = $8, correspondent_account = $9, settlement_account = $10
			WHERE client_id = $11
		`,
			str(body["full_name_legal"]), str(body["short_name_legal"]), str(body["inn_legal"]), str(body["kpp"]), str(body["ogrn"]),
			str(body["director_name"]), str(body["legal_address"]),
			str(body["bik"]), str(body["correspondent_account"]), str(body["settlement_account"]),
			id,
		)
	}
	if err != nil {
		jsonErr(c, http.StatusConflict, "conflict")
		return
	}
	uid := u.ID
	audit.Log(ctx, a.DB.Pool, &uid, clientIP(c), "client_update", "client", fmt.Sprintf("%d", id))
	dto, _ := a.loadClientDTO(ctx, id)
	c.JSON(http.StatusOK, dto)
}

func (a *API) ClientsDelete(c *gin.Context) {
	if a.forbidObserverWrite(c) {
		return
	}
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		jsonErr(c, http.StatusBadRequest, "bad_id")
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	u, _ := rbac.CurrentUser(c)
	if !a.clientWritable(ctx, u, id) {
		jsonErr(c, http.StatusForbidden, "forbidden")
		return
	}
	ct, err := a.DB.Pool.Exec(ctx, `UPDATE clients SET is_deleted=true, deleted_at=NOW() WHERE id=$1 AND is_deleted=false`, id)
	if err != nil || ct.RowsAffected() == 0 {
		jsonErr(c, http.StatusNotFound, "not_found")
		return
	}
	uid := u.ID
	audit.Log(ctx, a.DB.Pool, &uid, clientIP(c), "client_delete", "client", fmt.Sprintf("%d", id))
	c.JSON(http.StatusOK, gin.H{"message": "ok"})
}

func str(v any) string {
	if v == nil {
		return ""
	}
	switch t := v.(type) {
	case string:
		return t
	default:
		return fmt.Sprint(t)
	}
}

func validateClientPayload(ctype string, m map[string]any, create bool) error {
	today := time.Now().Truncate(24 * time.Hour)

	if ctype == "individual" {
		if l := len(str(m["first_name"])); l < 2 || l > 100 {
			return fmt.Errorf("имя: 2-100 символов")
		}
		if l := len(str(m["last_name"])); l < 2 || l > 100 {
			return fmt.Errorf("фамилия: 2-100 символов")
		}
		if mid := str(m["middle_name"]); mid != "" && len(mid) > 100 {
			return fmt.Errorf("отчество: до 100 символов")
		}
		if !regexp.MustCompile(`^\d{4}$`).MatchString(str(m["passport_series"])) {
			return fmt.Errorf("серия паспорта: 4 цифры")
		}
		if !regexp.MustCompile(`^\d{6}$`).MatchString(str(m["passport_number"])) {
			return fmt.Errorf("номер паспорта: 6 цифр")
		}
		if len(str(m["passport_issued_by"])) < 1 || len(str(m["passport_issued_by"])) > 255 {
			return fmt.Errorf("кем выдан: до 255")
		}
		if pd := str(m["passport_issue_date"]); pd != "" {
			d, err := time.Parse("2006-01-02", pd)
			if err != nil || d.After(today) {
				return fmt.Errorf("дата выдачи паспорта неверна")
			}
		} else if create {
			return fmt.Errorf("дата выдачи обязательна")
		}
		if inn := str(m["inn"]); inn != "" && (!regexp.MustCompile(`^\d{12}$`).MatchString(inn)) {
			return fmt.Errorf("ИНН физлица: 12 цифр")
		}
		if sn := str(m["snils"]); sn != "" && (!regexp.MustCompile(`^\d{14}$`).MatchString(sn)) {
			return fmt.Errorf("СНИЛС: 14 цифр")
		}
		if len(str(m["registration_address"])) < 1 || len(str(m["registration_address"])) > 500 {
			return fmt.Errorf("адрес регистрации: до 500")
		}
		if !phoneRE.MatchString(str(m["phone"])) {
			return fmt.Errorf("телефон: формат +7XXXXXXXXXX")
		}
		if str(m["email"]) == "" {
			return fmt.Errorf("email обязателен")
		}
		if bd := str(m["birth_date"]); bd != "" {
			d, err := time.Parse("2006-01-02", bd)
			if err != nil || d.After(today) {
				return fmt.Errorf("дата рождения неверна")
			}
		}
		return nil
	}

	if len(str(m["full_name_legal"])) < 1 || len(str(m["full_name_legal"])) > 255 {
		return fmt.Errorf("полное наименование: до 255")
	}
	if l := len(str(m["short_name_legal"])); l < 1 || l > 100 {
		return fmt.Errorf("сокращённое наименование: до 100")
	}
	inn := str(m["inn_legal"])
	if !(regexp.MustCompile(`^\d{10}$`).MatchString(inn) || regexp.MustCompile(`^\d{12}$`).MatchString(inn)) {
		return fmt.Errorf("ИНН юрлица: 10 или 12 цифр")
	}
	if !regexp.MustCompile(`^\d{9}$`).MatchString(str(m["kpp"])) {
		return fmt.Errorf("КПП: 9 цифр")
	}
	og := str(m["ogrn"])
	if !(regexp.MustCompile(`^\d{13}$`).MatchString(og) || regexp.MustCompile(`^\d{15}$`).MatchString(og)) {
		return fmt.Errorf("ОГРН: 13 или 15 цифр")
	}
	if len(str(m["director_name"])) < 1 || len(str(m["director_name"])) > 255 {
		return fmt.Errorf("директор: до 255")
	}
	if len(str(m["legal_address"])) < 1 || len(str(m["legal_address"])) > 500 {
		return fmt.Errorf("юр. адрес: до 500")
	}
	if !regexp.MustCompile(`^\d{9}$`).MatchString(str(m["bik"])) {
		return fmt.Errorf("БИК: 9 цифр")
	}
	if !regexp.MustCompile(`^\d{20}$`).MatchString(str(m["correspondent_account"])) {
		return fmt.Errorf("корр. счёт: 20 цифр")
	}
	if !regexp.MustCompile(`^\d{20}$`).MatchString(str(m["settlement_account"])) {
		return fmt.Errorf("расчётный счёт: 20 цифр")
	}
	if !phoneRE.MatchString(str(m["phone"])) {
		return fmt.Errorf("телефон: формат +7XXXXXXXXXX")
	}
	if str(m["email"]) == "" {
		return fmt.Errorf("email обязателен")
	}
	return nil
}
