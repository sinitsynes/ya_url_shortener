package inmemory_test

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sinitsynes/ya_url_shortener/internal/shortener/model"
	filestorage "github.com/sinitsynes/ya_url_shortener/internal/shortener/repository/file_storage"
	inmemory "github.com/sinitsynes/ya_url_shortener/internal/shortener/repository/in_memory"
)

type batch struct {
	input  []model.Resource
	output []model.ResourceBatchOutput
}

func strPtr(s string) *string {
	return &(s)
}

func newTestStore(t *testing.T) (*inmemory.Store, *filestorage.FileStorage, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "storage.txt")
	fStorage, err := filestorage.NewFileStorage(path)
	require.NoError(t, err)
	s, err := inmemory.NewStore(fStorage)
	require.NoError(t, err)
	t.Cleanup(func() { _ = fStorage.Close() })
	return s, fStorage, path
}

func TestCreateResource(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		want model.Resource
	}{
		{
			name: "happy CreateResource #1",
			want: model.Resource{
				ID:          1,
				OriginalURL: "http://ya.ru",
				ShortURL:    "mocked",
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			s, fStorage, path := newTestStore(t)
			got, err := s.CreateResource(t.Context(), test.want)
			require.NoError(t, err)
			require.Equal(t, test.want.OriginalURL, got.OriginalURL)
			require.Equal(t, test.want.ShortURL, got.ShortURL)
			require.NoError(t, fStorage.Close()) // освобождаем файл перед повторным открытием

			// переоткрываем файл и пересоздаем репозиторий: должен сработать бэкфилл
			fStorage, err = filestorage.NewFileStorage(path)
			require.NoError(t, err)
			recreatedStore, err := inmemory.NewStore(fStorage)
			require.NoError(t, err)
			t.Cleanup(func() { _ = fStorage.Close() })

			got, err = recreatedStore.GetResourceByID(t.Context(), test.want.ID)
			require.NoError(t, err)
			assert.Equal(t, test.want, got)
		})
	}
}

func TestGetResourceByID(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		want    model.Resource
		wantErr error
	}{
		{
			name: "happy GetResourceByID #1",
			want: model.Resource{
				ID:          1,
				OriginalURL: "http://ya.ru",
				ShortURL:    "mocked",
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			s, _, _ := newTestStore(t)
			created, err := s.CreateResource(t.Context(), test.want)
			if test.wantErr != nil {
				require.Error(t, err)
				assert.Equal(t, test.wantErr, err)
				return
			}
			require.NoError(t, err)
			got, err := s.GetResourceByID(t.Context(), test.want.ID)
			require.NoError(t, err)
			assert.Equal(t, created, got)
		})
	}
}

func TestGetResourceByURL(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		want    model.Resource
		wantErr error
	}{
		{
			name: "happy GetResourceByURL #1",
			want: model.Resource{
				ID:          1,
				OriginalURL: "http://ya.ru",
				ShortURL:    "mocked",
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			s, _, _ := newTestStore(t)
			created, err := s.CreateResource(t.Context(), test.want)
			if test.wantErr != nil {
				require.Error(t, err)
				assert.Equal(t, test.wantErr, err)
				return
			}
			require.NoError(t, err)
			got, err := s.GetResourceByShortURL(t.Context(), created.ShortURL)
			require.NoError(t, err)
			assert.Equal(t, created, got)
		})
	}
}

func TestCreateBatch(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		want batch
	}{
		{
			name: "happy CreateBatch #1",
			want: batch{
				input: []model.Resource{
					{
						ID:            1,
						OriginalURL:   "http://ya.ru",
						ShortURL:      "mocked",
						CorrelationID: strPtr("example1"),
					},
					{
						ID:            2,
						OriginalURL:   "http://yandex.ru",
						ShortURL:      "mocked2",
						CorrelationID: strPtr("example2"),
					},
				},
				output: []model.ResourceBatchOutput{
					{CorrelationID: "example1", ShortURL: "mocked"},
					{CorrelationID: "example2", ShortURL: "mocked2"},
				},
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			s, fStorage, path := newTestStore(t)
			got, err := s.CreateBatch(t.Context(), test.want.input)
			require.NoError(t, err)
			for i, item := range got {
				have := model.ResourceBatchOutput{CorrelationID: *item.CorrelationID, ShortURL: item.ShortURL}
				assert.Equal(t, test.want.output[i], have)
			}
			require.NoError(t, fStorage.Close()) // освобождаем файл перед повторным открытием

			// переоткрываем файл и пересоздаем репозиторий: должен сработать бэкфилл
			fStorage, err = filestorage.NewFileStorage(path)
			require.NoError(t, err)
			recreatedStore, err := inmemory.NewStore(fStorage)
			require.NoError(t, err)
			t.Cleanup(func() { _ = fStorage.Close() })

			refilled, err := recreatedStore.GetResourceByID(t.Context(), test.want.input[0].ID)
			require.NoError(t, err)
			assert.Equal(t, test.want.input[0], refilled)
		})
	}
}
