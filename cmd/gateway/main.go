package main

import (
	"log/slog"
	"os"

	"github.com/Waloid24/system_design_2/internal/gateway/adapter/client"
	"github.com/Waloid24/system_design_2/internal/gateway/adapter/httpapi"
	"github.com/Waloid24/system_design_2/internal/gateway/config"
	"github.com/Waloid24/system_design_2/internal/gateway/usecase"
	"github.com/Waloid24/system_design_2/internal/platform/httpx"
)

func main() {
	if err := run(); err != nil {
		slog.Error("gateway stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	store := client.NewStore(cfg.StoreURL, cfg.MaxFileSize)
	analysis := client.NewAnalysis(cfg.AnalysisURL)
	service := usecase.NewService(store, analysis)
	return httpx.Run(cfg.Addr, httpapi.NewRouter(service, cfg.MaxFileSize))
}
