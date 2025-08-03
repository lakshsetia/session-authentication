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
	_ "github.com/lib/pq"
)

type app struct {
	address   string
	postgres  db.DB
}

func NewApp(config *config.Config) (*app, error) {
	postgres, err := postgres.NewPostgres(config)
	if err != nil {
		return nil, err
	}
	return &app{
		address: config.HTTPServer.Address,
		postgres: postgres,
	}, nil
}

func (app *app) Run() {
	server := http.Server{
		Addr: app.address,
		Handler: app.Routes(),		
	}
	slog.Info("server starting at ", slog.String("address", app.address))
	done := make(chan os.Signal, 1)
	signal.Notify(done, os.Interrupt, syscall.SIGTERM, syscall.SIGINT)
	go func() {
		if err := server.ListenAndServe(); err != nil {
			log.Fatal("failed to start server: %w", err)
		}
	}()
	<-done
	ctx, cancel := context.WithTimeout(context.Background(), time.Second * 5)
	defer cancel()
	server.Shutdown(ctx)
	slog.Info("server shutdown successfully")
}