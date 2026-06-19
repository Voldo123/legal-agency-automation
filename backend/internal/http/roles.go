package http

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type roleDTO struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

func (a *API) RolesList(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Second)
	defer cancel()

	rows, err := a.DB.Pool.Query(ctx, `SELECT id, name, description FROM roles ORDER BY id`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "db_error"})
		return
	}
	defer rows.Close()

	out := make([]roleDTO, 0, 8)
	for rows.Next() {
		var r roleDTO
		if err := rows.Scan(&r.ID, &r.Name, &r.Description); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "db_error"})
			return
		}
		out = append(out, r)
	}
	c.JSON(http.StatusOK, gin.H{"roles": out})
}

