package audit

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"log/slog"
	"net/http"
	"time"

	"github.com/sinitsynes/ya_url_shortener/internal/shortener/model"
)

const (
	workers   = 5
	queueSize = 100
)

type URLObserver struct {
	client  *http.Client
	logger  *slog.Logger
	url     string
	timeout time.Duration
	inbox   chan model.Event
}

// NewURLObserver создает новый URLObserver, который отправляет события в указанный URL.
// У наблюдателя есть очередь событий и воркеры, которые обрабатывают их. Они привязаны к контексту приложения.
func NewURLObserver(ctx context.Context, url string, timeout time.Duration, logger *slog.Logger) *URLObserver {
	o := &URLObserver{
		client: &http.Client{
			Transport: &http.Transport{
				MaxIdleConns:        100, //nolint:mnd
				MaxIdleConnsPerHost: workers,
			},
		},
		logger:  logger,
		url:     url,
		timeout: timeout,
		inbox:   make(chan model.Event, queueSize),
	}
	o.start(ctx)
	return o
}

func (o *URLObserver) start(ctx context.Context) {
	for range workers {
		go o.work(ctx)
	}
}

func (o *URLObserver) enqueue(event model.Event) {
	select {
	case o.inbox <- event:
	default:
		o.logger.Warn("events inbox full, event dropped",
			"resourceURL", event.URL,
			"action", event.Action,
			"userID", event.UserID,
			"timestamp", event.Timestamp,
		)
	}
}

func (o *URLObserver) work(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case job := <-o.inbox:
			o.processEvent(ctx, job)
		}
	}
}

func (o *URLObserver) processEvent(ctx context.Context, event model.Event) {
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
}

// Notify кладет событие аудита в очередь на отправку в удаленный сервис.
func (o *URLObserver) Notify(event model.Event) {
	o.enqueue(event)
}
