package model

//go:generate go run ../../../cmd/reset

import "uuid"

type (
	// Resource представляет DTO ресурса.
	// generate:reset
	Resource struct {
		// uuid в json ради соответствия схеме ответа в тз.
		ID            int32      `json:"uuid"`
		OriginalURL   string     `json:"original_url"`
		ShortURL      string     `json:"short_url"`
		CorrelationID *string    `json:"correlation_id,omitempty"`
		UserID        *uuid.UUID `json:"-"`
		IsDeleted     bool       `json:"-"`
	}
	// ToDelete представляет DTO ресурса для удаления.
	// generate:reset
	ToDelete struct {
		UserID   uuid.UUID
		ShortURL string
	}
	// ResourceInput представляет модель запроса создания ресурса.
	// generate:reset
	ResourceInput struct {
		URL string `json:"url"`
	}
	// ResourceResult представляет модель ответа на создание ресурса.
	// generate:reset
	ResourceResult struct {
		Result string `json:"result"`
	}
	// ResourceBatchInput представляет модель запроса на создание нескольких ресурсов.
	// generate:reset
	ResourceBatchInput struct {
		CorrelationID string `json:"correlation_id"`
		OriginalURL   string `json:"original_url"`
	}
	// ResourceBatchOutput представляет модель ответа на создание нескольких ресурсов.
	// generate:reset
	ResourceBatchOutput struct {
		CorrelationID string `json:"correlation_id"`
		ShortURL      string `json:"short_url"`
	}
	// ResourcesByUser представляет модель ответа на запрос ресурсов пользователя.
	// generate:reset
	ResourcesByUser struct {
		OriginalURL string `json:"original_url"`
		ShortURL    string `json:"short_url"`
	}
)
