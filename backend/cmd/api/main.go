package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"legal-agency/backend/internal/config"
	"legal-agency/backend/internal/db"
	apihttp "legal-agency/backend/internal/http"
	"legal-agency/backend/internal/queue"
	"legal-agency/backend/internal/ws"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	database, err := db.Connect(ctx, cfg.PostgresDSN)
	if err != nil {
		log.Fatalf("db connect: %v", err)
	}
	defer database.Pool.Close()

	bootstrapAdmin(ctx, database.Pool, cfg)

	hub := ws.NewHub()

	var pub *queue.Publisher
	if p, err := queue.NewPublisher(cfg.RabbitURL, cfg.RabbitQueueTasks); err != nil {
		log.Printf("rabbitmq publisher: %v (PDF queue disabled)", err)
	} else {
		pub = p
		defer pub.Close()
		if err := queue.EnsureDLQ(cfg.RabbitURL, cfg.RabbitQueueDLQ); err != nil {
			log.Printf("rabbitmq dlq: %v", err)
		}
	}

	api := apihttp.NewAPI(cfg, database, hub, pub)

	if pub != nil {
		go func() {
			cons := queue.NewResultsConsumer(cfg.RabbitURL, cfg.RabbitQueueRes)
			if err := cons.Run(context.Background(), api.HandlePDFResult); err != nil {
				log.Printf("pdf_results consumer: %v", err)
			}
		}()
	}

	gin.SetMode(gin.ReleaseMode)
	r := apihttp.NewRouter(api)

	srv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           r,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Printf("api listening on %s", cfg.HTTPAddr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %v", err)
		}
	}()

	stop := make(chan os.Signal, 2)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	_ = srv.Shutdown(shutdownCtx)
}
