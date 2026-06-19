package audit

import (
	"context"
	"net"

	"github.com/jackc/pgx/v5/pgxpool"
)

func Log(ctx context.Context, pool *pgxpool.Pool, userID *int64, ip, action, objectType, objectID string) {
	var ipAddr any
	if ip != "" {
		if parsed := net.ParseIP(ip); parsed != nil {
			ipAddr = parsed
		}
	}
	_, _ = pool.Exec(ctx, `
		INSERT INTO audit_logs (user_id, action, object_type, object_id, ip_address)
		VALUES ($1, $2, $3, $4, $5::inet)
	`, userID, action, objectType, nullIfEmpty(objectID), ipAddr)
}

func nullIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}
