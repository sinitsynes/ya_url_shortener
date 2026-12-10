package audit

import (
	"context"
	"encoding/json/v2"
	"log/slog"
	"os"

	"ya_url_shortener/internal/model"
)

type FileObserver struct {
	logger *slog.Logger
	path   string
}

func NewFileObserver(path string, logger *slog.Logger) *FileObserver {
	return &FileObserver{logger: logger, path: path}
}

func (o *FileObserver) Notify(_ context.Context, event model.Event) {
	data, err := json.Marshal(event)
	if err != nil {
		o.logger.ErrorContext(_, "audit file marshal", "error", err)
		return
	}
	f, err := os.OpenFile(o.path, os.O_RDWR|os.O_CREATE|os.O_APPEND, 0600)
	if err != nil {
		o.logger.ErrorContext(_, "audit file open", "error", err)
		return
	}
	defer f.Close()
	if _, err := f.Write(append(data, '\n')); err != nil {
		o.logger.ErrorContext(_, "audit file write", "error", err)
	}
}
