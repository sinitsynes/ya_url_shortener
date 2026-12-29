package resource_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"uuid"

	"github.com/sinitsynes/ya_url_shortener/internal/shortener/config"
	"github.com/sinitsynes/ya_url_shortener/internal/shortener/model"
)

func benchmarkGetResourcesByUser(b *testing.B, size int) {
	b.Helper()

	cfg := testAppConfig()
	userID := uuid.MustParse("69ccdd10-14b5-4ddd-9378-521e6513cc0d")
	items := make([]model.ResourcesByUser, size)
	for i := range items {
		items[i] = model.ResourcesByUser{
			OriginalURL: fmt.Sprintf("https://example.com/%d", i),
			ShortURL:    fmt.Sprintf("%s/%07d", cfg.BaseURL, i),
		}
	}

	controller := stubController{
		getResourcesByUserFn: func(_ context.Context, _ *uuid.UUID) ([]model.ResourcesByUser, error) {
			return items, nil
		},
	}
	h := setupHandler(b, controller)

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		req := httptest.NewRequest(http.MethodGet, "/api/user/urls", nil)
		req = req.WithContext(context.WithValue(req.Context(), config.UserIDKey, userID))
		rec := httptest.NewRecorder()
		h.GetResourcesByUser(rec, req)
		if rec.Code != http.StatusOK && rec.Code != http.StatusNoContent {
			b.Fatalf("unexpected status: %d", rec.Code)
		}
	}
}

func BenchmarkGetResourcesByUser(b *testing.B) {
	cases := []int{0, 1, 10, 100}
	for _, size := range cases {
		b.Run(fmt.Sprintf("urls_%d", size), func(b *testing.B) {
			benchmarkGetResourcesByUser(b, size)
		})
	}
}
