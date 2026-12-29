package postgres

import (
	"context"

	dbConfig "github.com/sinitsynes/ya_url_shortener/internal/shortener/config/db"
	"github.com/sinitsynes/ya_url_shortener/internal/shortener/infra/db"
)

// NewPostgresStore создает новый экземпляр хранилища Postgres и применяет миграции.
func NewPostgresStore(ctx context.Context, pg *dbConfig.PostgresConfig) (*Store, db.Pinger, error) {
	err := db.RunMigrations(pg.DSN)
	if err != nil {
		return nil, nil, err
	}
	pool, err := db.InitDB(ctx, pg)
	if err != nil {
		return nil, nil, err
	}
	return NewStore(pool), pool, nil
}
