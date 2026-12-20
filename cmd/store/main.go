package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Waloid24/system_design_2/internal/store/adapter/filesystem"
	"github.com/Waloid24/system_design_2/internal/store/adapter/httpapi"
	"github.com/Waloid24/system_design_2/internal/store/adapter/sqlite"
	"github.com/Waloid24/system_design_2/internal/store/config"
	"github.com/Waloid24/system_design_2/internal/store/usecase"
)

func main() {
	if err := run(); err != nil {
		slog.Error("store stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	db, err := sqlite.Open(cfg.DBPath)
	if err != nil {
		return err
	}
	defer db.Close()
	storage, err := filesystem.NewStorage(cfg.ArtifactsDir)
	if err != nil {
		return err
	}
	service := usecase.NewService(sqlite.NewRepository(db), storage)
	server := &http.Server{
		Addr:              cfg.Addr,
		Handler:           httpapi.NewRouter(service, cfg.MaxFileSize),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      45 * time.Second,
		IdleTimeout:       time.Minute,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	serverErr := make(chan error, 1)
	go func() {
		slog.Info("starting store", "addr", cfg.Addr)
		serverErr <- server.ListenAndServe()
	}()
	select {
	case err := <-serverErr:
		return err
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return server.Shutdown(shutdown)
	}
}
