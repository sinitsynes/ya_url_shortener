// Package postgres реализует хранение в базе данных Postgres. //nolint: revive
package postgres

import (
	"context"
	"errors"
	"uuid"

	"github.com/sinitsynes/ya_url_shortener/internal/shortener/model"
	"github.com/sinitsynes/ya_url_shortener/internal/shortener/repository"

	storage "github.com/sinitsynes/ya_url_shortener/internal/shortener/repository/postgres/sqlc"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Store struct {
	pool    *pgxpool.Pool
	queries *storage.Queries
}

func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{
		pool:    pool,
		queries: storage.New(pool),
	}
}

// CreateResource создает новый ресурс в базе данных.
func (pg *Store) CreateResource(ctx context.Context, r model.Resource) (model.Resource, error) {
	createParams := storage.CreateResourceParams{
		OriginalUrl: r.OriginalURL,
		ShortUrl:    r.ShortURL,
		UserID:      r.UserID,
	}
	created, err := pg.queries.CreateResource(ctx, createParams)
	if err != nil {
		if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
			if pgErr.Code == pgerrcode.UniqueViolation &&
				pgErr.ConstraintName == "resource_original_url_key" {
				return model.Resource{}, repository.ErrOriginalURLExists(pgErr.Message)
			}
			return model.Resource{}, repository.ErrConflict
		}
		return model.Resource{}, err
	}
	return model.Resource{
		OriginalURL: created.OriginalUrl,
		ShortURL:    created.ShortUrl,
		ID:          created.ID,
		UserID:      created.UserID,
	}, nil
}

// GetResourceByID возвращает ресурс по его ID.
func (pg *Store) GetResourceByID(ctx context.Context, id int32) (model.Resource, error) {
	item, err := pg.queries.GetResourceByID(ctx, id)
	if err != nil {
		return model.Resource{}, err
	}
	return model.Resource{
		ID:          item.ID,
		OriginalURL: item.OriginalUrl,
		ShortURL:    item.ShortUrl,
	}, nil
}

// GetResourceByShortURL возвращает ресурс по его короткой ссылке.
func (pg *Store) GetResourceByShortURL(ctx context.Context, url string) (model.Resource, error) {
	item, err := pg.queries.GetResourceByShortURL(ctx, url)
	if err != nil {
		return model.Resource{}, err
	}
	return model.Resource{
		ID:            item.ID,
		OriginalURL:   item.OriginalUrl,
		ShortURL:      item.ShortUrl,
		CorrelationID: item.CorrelationID,
		IsDeleted:     item.IsDeleted,
	}, nil
}

// GetResourceByOriginalURL возвращает ресурс по его оригинальной ссылке.
func (pg *Store) GetResourceByOriginalURL(ctx context.Context, url string) (model.Resource, error) {
	item, err := pg.queries.GetResourceByOriginalURL(ctx, url)
	if err != nil {
		return model.Resource{}, err
	}
	return model.Resource{
		ID:            item.ID,
		OriginalURL:   item.OriginalUrl,
		ShortURL:      item.ShortUrl,
		CorrelationID: item.CorrelationID,
	}, nil
}

// CreateBatch создает пакет ресурсов в базе данных.
func (pg *Store) CreateBatch(ctx context.Context, resources []model.Resource) ([]model.Resource, error) {
	params := storage.CreateBatchParams{}
	for _, r := range resources {
		params.OriginalUrls = append(params.OriginalUrls, r.OriginalURL)
		params.ShortUrls = append(params.ShortUrls, r.ShortURL)
		params.CorrelationIds = append(params.CorrelationIds, *r.CorrelationID)
		params.UserIds = append(params.UserIds, *r.UserID)
	}
	items, err := pg.queries.CreateBatch(ctx, params)
	if err != nil {
		if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
			if pgErr.Code == pgerrcode.UniqueViolation &&
				pgErr.ConstraintName == "resource_original_url_key" {
				return nil, repository.ErrOriginalURLExists(pgErr.Message)
			}
			return nil, repository.ErrConflict
		}
		return nil, err
	}
	out := make([]model.Resource, len(items))
	for i, item := range items {
		out[i] = model.Resource{
			ID:            item.ID,
			OriginalURL:   item.OriginalUrl,
			ShortURL:      item.ShortUrl,
			CorrelationID: item.CorrelationID,
		}
	}
	return out, nil
}

// GetResourcesByUserID возвращает ресурсы по ID пользователя.
func (pg *Store) GetResourcesByUserID(ctx context.Context, userID *uuid.UUID) ([]model.Resource, error) {
	resources, err := pg.queries.GetResourcesByUserID(ctx, userID)
	if err != nil {
		return []model.Resource{}, err
	}
	out := make([]model.Resource, len(resources))
	for i, item := range resources {
		out[i] = model.Resource{
			ID:            item.ID,
			OriginalURL:   item.OriginalUrl,
			ShortURL:      item.ShortUrl,
			CorrelationID: item.CorrelationID,
			UserID:        item.UserID,
		}
	}
	return out, nil
}

// SoftDeleteResources помечает ресурсы как удалённые по их короткой ссылке и ID пользователя.
func (pg *Store) SoftDeleteResources(ctx context.Context, items []model.ToDelete) error {
	ids := make([]uuid.UUID, 0, len(items))
	urls := make([]string, 0, len(items))
	for _, item := range items {
		ids = append(ids, item.UserID)
		urls = append(urls, item.ShortURL)
	}
	params := storage.SoftDeleteResourcesParams{
		UserIds:   ids,
		ShortUrls: urls,
	}
	return pg.queries.SoftDeleteResources(ctx, params)
}

// Close возвращает error ради соответствия интерфейсу репозитория.
func (pg *Store) Close() error {
	pg.pool.Close()
	return nil
}
