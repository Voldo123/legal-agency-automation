package main

import (
	"context"
	"log"
	"strings"

	"legal-agency/backend/internal/auth"
	"legal-agency/backend/internal/config"

	"github.com/jackc/pgx/v5/pgxpool"
)

func bootstrapAdmin(ctx context.Context, pool *pgxpool.Pool, cfg config.Config) {
	if cfg.BootstrapAdminPassword == "" {
		return
	}
	hash, err := auth.HashPassword(cfg.BootstrapAdminPassword)
	if err != nil {
		log.Printf("bootstrap admin: hash: %v", err)
		return
	}
	var rid int64
	if err := pool.QueryRow(ctx, `SELECT id FROM roles WHERE name = 'admin' LIMIT 1`).Scan(&rid); err != nil {
		log.Printf("bootstrap admin: role: %v", err)
		return
	}
	email := strings.ToLower(strings.TrimSpace(cfg.BootstrapAdminEmail))
	_, err = pool.Exec(ctx, `
		INSERT INTO users (email, password, full_name, is_active, role_id)
		VALUES ($1, $2, $3, true, $4)
		ON CONFLICT (email) DO UPDATE
		SET password = EXCLUDED.password, is_active = true, role_id = EXCLUDED.role_id
	`, email, hash, "Администратор", rid)
	if err != nil {
		log.Printf("bootstrap admin: %v", err)
	} else {
		log.Printf("bootstrap admin ensured: %s", email)
	}
}
