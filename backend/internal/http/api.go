package http

import (
	"legal-agency/backend/internal/config"
	"legal-agency/backend/internal/db"
	"legal-agency/backend/internal/queue"
	"legal-agency/backend/internal/ws"
)

// API aggregates HTTP dependencies.
type API struct {
	Cfg config.Config
	DB  *db.DB
	Hub *ws.Hub
	Pub *queue.Publisher
}

func NewAPI(cfg config.Config, database *db.DB, hub *ws.Hub, pub *queue.Publisher) *API {
	return &API{Cfg: cfg, DB: database, Hub: hub, Pub: pub}
}
