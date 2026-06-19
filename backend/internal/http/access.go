package http

import (
	"context"

	"legal-agency/backend/internal/auth"
	"legal-agency/backend/internal/rbac"

	"github.com/gin-gonic/gin"
)

func (a *API) forbidObserverWrite(c *gin.Context) bool {
	u, ok := rbac.CurrentUser(c)
	if !ok {
		return true
	}
	if u.Role == auth.RoleObserver {
		jsonErr(c, 403, "forbidden")
		return true
	}
	return false
}

func (a *API) lawyerOwnsClient(ctx context.Context, lawyerID, clientID int64) (bool, error) {
	var n int
	err := a.DB.Pool.QueryRow(ctx, `
		SELECT COUNT(*)::int
		FROM case_clients cc
		JOIN cases c ON c.id = cc.case_id
		WHERE cc.client_id = $1 AND c.lawyer_id = $2 AND c.is_deleted = false
	`, clientID, lawyerID).Scan(&n)
	return n > 0, err
}

// clientReadable: admin/observer/lawyer — полный реестр клиентов (картотека).
func (a *API) clientReadable(ctx context.Context, u rbac.ContextUser, clientID int64) bool {
	if u.Role == auth.RoleAdmin || u.Role == auth.RoleObserver || u.Role == auth.RoleLawyer {
		var n int
		err := a.DB.Pool.QueryRow(ctx, `
			SELECT COUNT(*)::int FROM clients WHERE id = $1 AND is_deleted = false
		`, clientID).Scan(&n)
		return err == nil && n > 0
	}
	return false
}

// clientWritable: observer — нет; admin и lawyer — редактирование картотеки клиентов.
func (a *API) clientWritable(ctx context.Context, u rbac.ContextUser, clientID int64) bool {
	if u.Role == auth.RoleObserver {
		return false
	}
	if u.Role == auth.RoleAdmin || u.Role == auth.RoleLawyer {
		var n int
		err := a.DB.Pool.QueryRow(ctx, `
			SELECT COUNT(*)::int FROM clients WHERE id = $1 AND is_deleted = false
		`, clientID).Scan(&n)
		return err == nil && n > 0
	}
	return false
}
