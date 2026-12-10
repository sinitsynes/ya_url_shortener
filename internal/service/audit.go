package service

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"log/slog"
	"net/http"
	"os"
	"time"

	"ya_url_shortener/internal/config"
	"ya_url_shortener/internal/model"
)

type AuditService struct {
	client  *http.Client
	logger  *slog.Logger
	timeout time.Duration
	URL     string
	File    string
}

func NewAuditService(config *config.AuditConfig, logger *slog.Logger) *AuditService {
	return &AuditService{
		client:  &http.Client{},
		logger:  logger,
		timeout: time.Duration(config.Timeout) * time.Second,
		URL:     config.URL,
		File:    config.File,
	}
}

func (a *AuditService) Log(ctx context.Context, event model.Event) {
	if a.URL == "" && a.File == "" {
		return
	}

	if a.URL != "" {
		go func() {
			logCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), a.timeout)
			defer cancel()
			a.logToURL(logCtx, event)
		}()
	}
	if a.File != "" {
		a.logToFile(event)
	}
}

func (a *AuditService) logToURL(ctx context.Context, event model.Event) {
	data, err := json.Marshal(event)
	if err != nil {
		a.logger.ErrorContext(ctx, "failed to marshal event", "error", err)
		return
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.URL, bytes.NewReader(data))
	if err != nil {
		a.logger.ErrorContext(ctx, "failed to create request", "error", err)
		return
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := a.client.Do(req)
	if err != nil {
		a.logger.ErrorContext(ctx, "failed to log to URL", "error", err)
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		a.logger.ErrorContext(ctx, "failed to log to URL", "status", resp.StatusCode)
		return
	}
}

func (a *AuditService) logToFile(event model.Event) {
	data, err := json.Marshal(event)
	if err != nil {
		a.logger.Error("failed to marshal event", "error", err)
		return
	}
	file, openErr := os.OpenFile(a.File, os.O_RDWR|os.O_CREATE|os.O_APPEND, 0600)
	if openErr != nil {
		a.logger.Error("failed to open file", "error", openErr)
		return
	}
	defer file.Close()
	if _, writeErr := file.Write(append(data, '\n')); writeErr != nil {
		a.logger.Error("failed to log to file", "error", writeErr)
		return
	}
}
