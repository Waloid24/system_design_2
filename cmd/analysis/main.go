package main

import (
	"log/slog"
	"os"

	"github.com/Waloid24/system_design_2/internal/analysis/adapter/archive"
	"github.com/Waloid24/system_design_2/internal/analysis/adapter/httpapi"
	"github.com/Waloid24/system_design_2/internal/analysis/adapter/sqlite"
	"github.com/Waloid24/system_design_2/internal/analysis/adapter/storeclient"
	"github.com/Waloid24/system_design_2/internal/analysis/config"
	"github.com/Waloid24/system_design_2/internal/analysis/usecase"
	"github.com/Waloid24/system_design_2/internal/platform/httpx"
)

func main() {
	if err := run(); err != nil {
		slog.Error("analysis stopped", "error", err)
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
	store := storeclient.New(cfg.StoreURL, cfg.MaxFileSize)
	service := usecase.NewService(sqlite.NewRepository(db), store, archive.ZIPReader{})
	return httpx.Run(cfg.Addr, httpapi.NewRouter(service))
}
