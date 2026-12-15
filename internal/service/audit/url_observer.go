package audit

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"log/slog"
	"net/http"
	"time"

	"github.com/sinitsynes/ya_url_shortener/internal/model"
)

type URLObserver struct {
	client  *http.Client
	logger  *slog.Logger
	url     string
	timeout time.Duration
}

func NewURLObserver(url string, timeout time.Duration, logger *slog.Logger) *URLObserver {
	return &URLObserver{
		client:  &http.Client{},
		logger:  logger,
		url:     url,
		timeout: timeout,
	}
}

// Notify отправляет событие аудита в удаленный сервис по HTTP.
func (o *URLObserver) Notify(ctx context.Context, event model.Event) {
	go func() {
		logCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), o.timeout)
		defer cancel()

		data, err := json.Marshal(event)
		if err != nil {
			o.logger.ErrorContext(logCtx, "audit url marshal", "error", err)
			return
		}
		req, err := http.NewRequestWithContext(logCtx, http.MethodPost, o.url, bytes.NewReader(data))
		if err != nil {
			o.logger.ErrorContext(logCtx, "audit url request", "error", err)
			return
		}
		req.Header.Set("Content-Type", "application/json")
		resp, err := o.client.Do(req)
		if err != nil {
			o.logger.ErrorContext(logCtx, "audit url post", "error", err)
			return
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			o.logger.ErrorContext(logCtx, "audit url status", "status", resp.StatusCode)
		}
	}()
}
