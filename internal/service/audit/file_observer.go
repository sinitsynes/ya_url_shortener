package audit

import (
	"context"
	"encoding/json/v2"
	"log/slog"
	"os"

	"github.com/sinitsynes/ya_url_shortener/internal/model"
)

type FileObserver struct {
	logger *slog.Logger
	path   string
}

func NewFileObserver(path string, logger *slog.Logger) *FileObserver {
	return &FileObserver{logger: logger, path: path}
}

// Notify записывает событие аудита в файл.
func (o *FileObserver) Notify(_ context.Context, event model.Event) {
	data, err := json.Marshal(event)
	if err != nil {
		o.logger.Error("audit file marshal", "error", err) //nolint:sloglint
		return
	}
	f, openErr := os.OpenFile(o.path, os.O_RDWR|os.O_CREATE|os.O_APPEND, 0600)
	if openErr != nil {
		o.logger.Error("audit file open", "error", openErr) //nolint:sloglint
		return
	}
	defer f.Close()
	if _, writeErr := f.Write(append(data, '\n')); writeErr != nil {
		o.logger.Error("audit file write", "error", writeErr) //nolint:sloglint
	}
}
