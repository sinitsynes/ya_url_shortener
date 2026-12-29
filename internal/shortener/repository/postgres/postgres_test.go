package postgres_test

import (
	"context"
	"log/slog"
	"os"
	"testing"
	"uuid"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"

	dbConfig "github.com/sinitsynes/ya_url_shortener/internal/shortener/config/db"
	"github.com/sinitsynes/ya_url_shortener/internal/shortener/infra/db"
	"github.com/sinitsynes/ya_url_shortener/internal/shortener/model"
	"github.com/sinitsynes/ya_url_shortener/internal/shortener/repository"
	pgrepo "github.com/sinitsynes/ya_url_shortener/internal/shortener/repository/postgres"
	"github.com/sinitsynes/ya_url_shortener/internal/shortener/testutil"
)

var pgCtr *tcpostgres.PostgresContainer //nolint:gochecknoglobals

func TestMain(m *testing.M) {
	ctx := context.Background()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	ctr, err := testutil.NewPostgresContainer(ctx, "shortener_test")
	if err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}
	pgCtr = ctr

	code := m.Run()
	_ = pgCtr.Terminate(ctx)
	os.Exit(code)
}

func newTestStore(t *testing.T) *pgrepo.Store {
	t.Helper()
	ctx := t.Context()

	require.NoError(t, pgCtr.Restore(ctx))

	dsn, err := testutil.ConnectionString(ctx, pgCtr)
	require.NoError(t, err)

	pool, err := db.InitDB(ctx, &dbConfig.PostgresConfig{
		DSN:               dsn,
		ConnectionTimeout: dbConfig.ConnectionTimeout,
	})
	require.NoError(t, err)
	t.Cleanup(pool.Close)

	return pgrepo.NewStore(pool)
}

func TestCreateAndGetResource(t *testing.T) { //nolint: paralleltest
	userID := uuid.New()

	tests := []struct {
		name string
		want model.Resource
	}{
		{
			name: "happy CreateAndGetResource #1",
			want: model.Resource{
				OriginalURL: "https://practicum.yandex.ru/",
				ShortURL:    "abc1234",
				UserID:      &userID,
			},
		},
	}

	for _, test := range tests { //nolint: paralleltest
		t.Run(test.name, func(t *testing.T) {
			store := newTestStore(t)
			ctx := t.Context()

			created, err := store.CreateResource(ctx, test.want)
			require.NoError(t, err)
			require.NotZero(t, created.ID)
			assert.Equal(t, test.want.OriginalURL, created.OriginalURL)
			assert.Equal(t, test.want.ShortURL, created.ShortURL)
			assert.Equal(t, test.want.UserID, created.UserID)

			byShort, err := store.GetResourceByShortURL(ctx, created.ShortURL)
			require.NoError(t, err)
			assert.Equal(t, created.ID, byShort.ID)
			assert.Equal(t, created.OriginalURL, byShort.OriginalURL)
			assert.Equal(t, created.ShortURL, byShort.ShortURL)
			assert.False(t, byShort.IsDeleted)

			byOriginal, err := store.GetResourceByOriginalURL(ctx, created.OriginalURL)
			require.NoError(t, err)
			assert.Equal(t, created.ID, byOriginal.ID)
			assert.Equal(t, created.ShortURL, byOriginal.ShortURL)

			byID, err := store.GetResourceByID(ctx, created.ID)
			require.NoError(t, err)
			assert.Equal(t, created.OriginalURL, byID.OriginalURL)
			assert.Equal(t, created.ShortURL, byID.ShortURL)
		})
	}
}

func TestCreateResourceOriginalURLConflict(t *testing.T) { //nolint: paralleltest
	userID := uuid.New()

	tests := []struct {
		name    string
		first   model.Resource
		second  model.Resource
		wantErr error
	}{
		{
			name: "duplicate original url",
			first: model.Resource{
				OriginalURL: "https://ya.ru/",
				ShortURL:    "first01",
				UserID:      &userID,
			},
			second: model.Resource{
				OriginalURL: "https://ya.ru/",
				ShortURL:    "second2",
				UserID:      &userID,
			},
			wantErr: repository.ErrOriginalURLConflict,
		},
	}

	for _, test := range tests { //nolint: paralleltest
		t.Run(test.name, func(t *testing.T) {
			store := newTestStore(t)
			ctx := t.Context()

			_, err := store.CreateResource(ctx, test.first)
			require.NoError(t, err)

			_, err = store.CreateResource(ctx, test.second)
			require.Error(t, err)
			assert.ErrorIs(t, err, test.wantErr)
		})
	}
}

func TestGetResourcesByUserID(t *testing.T) { //nolint: paralleltest
	userID := uuid.New()
	otherUser := uuid.New()

	tests := []struct {
		name  string
		seed  []model.Resource
		query *uuid.UUID
		want  int
	}{
		{
			name: "returns only resources for user",
			seed: []model.Resource{
				{OriginalURL: "https://example.com/1", ShortURL: "user001", UserID: &userID},
				{OriginalURL: "https://example.com/2", ShortURL: "user002", UserID: &userID},
				{OriginalURL: "https://example.com/other", ShortURL: "other01", UserID: &otherUser},
			},
			query: &userID,
			want:  2,
		},
		{
			name: "empty for unknown user",
			seed: []model.Resource{
				{OriginalURL: "https://example.com/1", ShortURL: "user001", UserID: &userID},
			},
			query: &otherUser,
			want:  0,
		},
	}

	for _, test := range tests { //nolint: paralleltest
		t.Run(test.name, func(t *testing.T) {
			store := newTestStore(t)
			ctx := t.Context()

			for _, item := range test.seed {
				_, err := store.CreateResource(ctx, item)
				require.NoError(t, err)
			}

			got, err := store.GetResourcesByUserID(ctx, test.query)
			require.NoError(t, err)
			require.Len(t, got, test.want)
			for _, item := range got {
				assert.Equal(t, test.query, item.UserID)
			}
		})
	}
}

func TestCreateBatch(t *testing.T) { //nolint: paralleltest
	userID := uuid.New()

	tests := []struct {
		name string
		want []model.Resource
	}{
		{
			name: "happy CreateBatch #1",
			want: []model.Resource{
				{
					OriginalURL:   "https://batch.example/1",
					ShortURL:      "batch01",
					CorrelationID: new(string("c1")),
					UserID:        &userID,
				},
				{
					OriginalURL:   "https://batch.example/2",
					ShortURL:      "batch02",
					CorrelationID: new(string("c2")),
					UserID:        &userID,
				},
			},
		},
	}

	for _, test := range tests { //nolint: paralleltest
		t.Run(test.name, func(t *testing.T) {
			store := newTestStore(t)
			ctx := t.Context()

			created, err := store.CreateBatch(ctx, test.want)
			require.NoError(t, err)
			require.Len(t, created, len(test.want))
			for i, item := range created {
				assert.Equal(t, test.want[i].ShortURL, item.ShortURL)
				assert.Equal(t, test.want[i].CorrelationID, item.CorrelationID)
			}
		})
	}
}

func TestSoftDeleteResources(t *testing.T) { //nolint: paralleltest
	userID := uuid.New()

	tests := []struct {
		name string
		want model.Resource
	}{
		{
			name: "marks resource as deleted",
			want: model.Resource{
				OriginalURL: "https://delete.me/",
				ShortURL:    "del0001",
				UserID:      &userID,
			},
		},
	}

	for _, test := range tests { //nolint: paralleltest
		t.Run(test.name, func(t *testing.T) {
			store := newTestStore(t)
			ctx := t.Context()

			created, err := store.CreateResource(ctx, test.want)
			require.NoError(t, err)

			err = store.SoftDeleteResources(ctx, []model.ToDelete{
				{UserID: userID, ShortURL: created.ShortURL},
			})
			require.NoError(t, err)

			got, err := store.GetResourceByShortURL(ctx, created.ShortURL)
			require.NoError(t, err)
			assert.True(t, got.IsDeleted)
		})
	}
}
