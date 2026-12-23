package config

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
)

type Config struct {
	Addr        string
	StoreURL    string
	AnalysisURL string
	MaxFileSize int64
}

func Load() (Config, error) {
	cfg := Config{
		Addr:        env("GATEWAY_ADDR", "127.0.0.1:8080"),
		StoreURL:    env("STORE_URL", "http://127.0.0.1:8081"),
		AnalysisURL: env("ANALYSIS_URL", "http://127.0.0.1:8082"),
	}
	for key, base := range map[string]string{"STORE_URL": cfg.StoreURL, "ANALYSIS_URL": cfg.AnalysisURL} {
		u, err := url.Parse(base)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.RawQuery != "" || u.Fragment != "" {
			return Config{}, fmt.Errorf("%s must be an HTTP base URL", key)
		}
	}
	size, err := strconv.ParseInt(env("MAX_FILE_SIZE", "10485760"), 10, 63)
	if err != nil || size <= 0 {
		return Config{}, fmt.Errorf("MAX_FILE_SIZE must be a positive byte count")
	}
	cfg.MaxFileSize = size
	return cfg, nil
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
