package http

import (
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgconn"
)

func atoiDef(s string, def int) int {
	if s == "" {
		return def
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return def
	}
	return n
}

func limitOffset(c *gin.Context, defLimit int, maxLimit int) (limit, offset int) {
	limit = atoiDef(c.Query("limit"), defLimit)
	if limit <= 0 {
		limit = defLimit
	}
	if limit > maxLimit {
		limit = maxLimit
	}
	offset = atoiDef(c.Query("offset"), 0)
	if offset < 0 {
		offset = 0
	}
	return limit, offset
}

// orderClause строит ORDER BY из query sort/order и белого списка колонок.
func orderClause(c *gin.Context, allowed map[string]string, defaultKey string) string {
	sortKey := c.Query("sort")
	if sortKey == "" {
		sortKey = defaultKey
	}
	col, ok := allowed[sortKey]
	if !ok {
		col = allowed[defaultKey]
	}
	order := strings.ToLower(c.DefaultQuery("order", "desc"))
	if order != "asc" && order != "desc" {
		order = "desc"
	}
	dir := "DESC"
	if order == "asc" {
		dir = "ASC"
	}
	return col + " " + dir
}

func clientIP(c *gin.Context) string {
	if xff := c.GetHeader("X-Forwarded-For"); xff != "" {
		return xff
	}
	return c.ClientIP()
}

func jsonErr(c *gin.Context, code int, msg string) {
	c.AbortWithStatusJSON(code, gin.H{"error": msg})
}

func jsonValidation(c *gin.Context, msg string) {
	c.AbortWithStatusJSON(http.StatusUnprocessableEntity, gin.H{"error": "validation_error", "message": msg})
}

// respondPgErr maps PostgreSQL errors to a validation-style JSON response.
func respondPgErr(c *gin.Context, err error) bool {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		return false
	}
	switch pgErr.Code {
	case "23503":
		jsonValidation(c, "Ошибка связи данных: проверьте юриста по делу и список клиентов")
		return true
	case "23505":
		jsonValidation(c, "Конфликт уникальности при сохранении")
		return true
	case "22001":
		jsonValidation(c, "Слишком длинное значение поля (например, название дела не более 255 символов)")
		return true
	case "22003":
		jsonValidation(c, "Числовое значение вне допустимого диапазона (проверьте сумму)")
		return true
	default:
		return false
	}
}

func parseInt64Slice(v any) []int64 {
	switch t := v.(type) {
	case []any:
		out := make([]int64, 0, len(t))
		for _, x := range t {
			switch n := x.(type) {
			case float64:
				out = append(out, int64(n))
			case int64:
				out = append(out, n)
			case int:
				out = append(out, int64(n))
			}
		}
		return out
	case []int64:
		return t
	default:
		return nil
	}
}

func appendUniqueInt64(slice []int64, v int64) []int64 {
	for _, x := range slice {
		if x == v {
			return slice
		}
	}
	return append(slice, v)
}

func jsonErrOrPg(c *gin.Context, err error, logHint string) {
	if respondPgErr(c, err) {
		return
	}
	if logHint != "" {
		log.Printf("%s: %v", logHint, err)
	}
	jsonErr(c, http.StatusInternalServerError, "db_error")
}
