package config

import (
	"flag"

	"github.com/sinitsynes/ya_url_shortener/internal/shortener/config/db"

	"github.com/caarlos0/env/v11"
)

type Config struct {
	ServerAddress   string        `env:"SERVER_ADDRESS"`
	BaseURL         string        `env:"BASE_URL"`
	FileStoragePath string        `env:"FILE_STORAGE_PATH"`
	SecretKey       AuthSecretKey `env:"SECRET_KEY"`
	Database        *db.PostgresConfig
	Audit           *AuditConfig
	Profiler        *ProfilerConfig
}

func Load() (*Config, error) {
	var secretKey string
	cfg := &Config{
		ServerAddress:   "0.0.0.0:8080",
		BaseURL:         "http://localhost:8080",
		FileStoragePath: "",
		Database:        &db.PostgresConfig{},
		SecretKey:       AuthSecretKey(secretKey),
		Audit:           &AuditConfig{Timeout: AuditDefaultTimeout},
		Profiler:        &ProfilerConfig{Host: "127.0.0.1"},
	}

	flag.StringVar(&cfg.ServerAddress, "a", cfg.ServerAddress, "application address")
	flag.StringVar(&cfg.BaseURL, "b", cfg.BaseURL, "shortened base url address")
	flag.StringVar(&cfg.FileStoragePath, "f", cfg.FileStoragePath, "storage file path")
	flag.StringVar(&cfg.Database.DSN, "d", cfg.Database.DSN, "database DSN")
	flag.StringVar(&cfg.Audit.URL, "audit-url", cfg.Audit.URL, "audit URL")
	flag.StringVar(&cfg.Audit.File, "audit-file", cfg.Audit.File, "audit file")
	flag.StringVar(&secretKey, "s", secretKey, "secret key")

	flag.Parse()

	err := env.Parse(cfg)
	if err != nil {
		return nil, err
	}

	return cfg, nil
}
