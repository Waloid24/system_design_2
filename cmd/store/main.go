package main

import (
	"log/slog"
	"os"

	"github.com/Waloid24/system_design_2/internal/platform/httpx"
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
	return httpx.Run(cfg.Addr, httpapi.NewRouter(service, cfg.MaxFileSize))
}
