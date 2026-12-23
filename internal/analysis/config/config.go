package config

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
)

type Config struct {
	Addr        string
	DBPath      string
	StoreURL    string
	MaxFileSize int64
}

func Load() (Config, error) {
	cfg := Config{
		Addr:        env("ANALYSIS_ADDR", "127.0.0.1:8082"),
		DBPath:      env("ANALYSIS_DB_PATH", "./data/analysis/analysis.db"),
		StoreURL:    env("STORE_URL", "http://127.0.0.1:8081"),
		MaxFileSize: 10 << 20,
	}
	u, err := url.Parse(cfg.StoreURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.RawQuery != "" || u.Fragment != "" {
		return Config{}, fmt.Errorf("STORE_URL must be an HTTP base URL")
	}
	if value := os.Getenv("MAX_FILE_SIZE"); value != "" {
		size, err := strconv.ParseInt(value, 10, 63)
		if err != nil || size <= 0 {
			return Config{}, fmt.Errorf("MAX_FILE_SIZE must be a positive byte count, got %q", value)
		}
		cfg.MaxFileSize = size
	}
	return cfg, nil
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
