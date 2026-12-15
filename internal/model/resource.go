package model

import "uuid"

type (
	// DTO ресурса.
	Resource struct {
		// uuid в json ради соответствия схеме ответа в тз.
		ID            int32      `json:"uuid"`
		OriginalURL   string     `json:"original_url"`
		ShortURL      string     `json:"short_url"`
		CorrelationID *string    `json:"correlation_id,omitempty"`
		UserID        *uuid.UUID `json:"-"`
		IsDeleted     bool       `json:"-"`
	}
	// DTO ресурса для удаления.
	ToDelete struct {
		UserID   uuid.UUID
		ShortURL string
	}
	// Модель запроса создания ресурса.
	ResourceInput struct {
		URL string `json:"url"`
	}
	// Модель ответа на создание ресурса.
	ResourceResult struct {
		Result string `json:"result"`
	}
	// Модель запроса на создание нескольких ресурсов.
	ResourceBatchInput struct {
		CorrelationID string `json:"correlation_id"`
		OriginalURL   string `json:"original_url"`
	}
	// Модель ответа на создание нескольких ресурсов.
	ResourceBatchOutput struct {
		CorrelationID string `json:"correlation_id"`
		ShortURL      string `json:"short_url"`
	}
	// Модель ответа на запрос ресурсов пользователя.
	ResourcesByUser struct {
		OriginalURL string `json:"original_url"`
		ShortURL    string `json:"short_url"`
	}
)
