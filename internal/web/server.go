package web

import (
	"context"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/lakshsetia/session-authentication/internal/config"
	"github.com/lakshsetia/session-authentication/internal/db"
	"github.com/lakshsetia/session-authentication/internal/db/postgres"
	"github.com/lakshsetia/session-authentication/internal/session"
	_ "github.com/lib/pq"
)

type app struct {
	address   string
	db  db.DB
}

func NewApp(config *config.Config) (*app, error) {
	postgres, err := postgres.NewPostgres(config)
	if err != nil {
		return nil, err
	}
	return &app{
		address: config.HTTPServer.Address,
		db: postgres,
	}, nil
}

func (app *app) Run() {
	// setup server
	server := http.Server{
		Addr: app.address,
		Handler: app.Routes(),		
	}
	slog.Info("server starting at", slog.String("address", app.address))
	done := make(chan os.Signal, 1)
	signal.Notify(done, os.Interrupt, syscall.SIGTERM, syscall.SIGINT)

	// start automatic cleanup of expired session concurrently
	stopCh := make(chan struct{})
	go session.CleanupExpiredSessions(app.db, stopCh)

	// start server
	go func() {
		if err := server.ListenAndServe(); err != nil {
			log.Fatal("failed to start server: %w", err)
		}
	}()

	// shutdown server
	<-done
	// shutdown automatic cleanup
	stopCh <- struct{}{}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second * 5)
	defer cancel()
	server.Shutdown(ctx)
	slog.Info("server shutdown successfully")
}