package resource_test

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"uuid"

	"github.com/sinitsynes/ya_url_shortener/internal/shortener/config"
	"github.com/sinitsynes/ya_url_shortener/internal/shortener/handler/resource"
	"github.com/sinitsynes/ya_url_shortener/internal/shortener/model"
	"github.com/sinitsynes/ya_url_shortener/internal/shortener/service/audit"
)

func exampleHandler() *resource.Handler {
	ctrl := stubController{
		createFn: func(_ context.Context, url string, userID *uuid.UUID) (model.Resource, error) {
			return model.Resource{
				ID:          1,
				OriginalURL: url,
				ShortURL:    "http://localhost:8080/abc123",
				UserID:      userID,
			}, nil
		},
		getFn: func(_ context.Context, short string) (model.Resource, error) {
			return model.Resource{
				ID:          1,
				OriginalURL: "https://practicum.yandex.ru/",
				ShortURL:    short,
			}, nil
		},
		createBatchFn: func(_ context.Context, input []model.ResourceBatchInput, _ *uuid.UUID) ([]model.ResourceBatchOutput, error) {
			out := make([]model.ResourceBatchOutput, 0, len(input))
			for _, item := range input {
				out = append(out, model.ResourceBatchOutput{
					CorrelationID: item.CorrelationID,
					ShortURL:      "http://localhost:8080/abc123",
				})
			}
			return out, nil
		},
		getResourcesByUserFn: func(_ context.Context, _ *uuid.UUID) ([]model.ResourcesByUser, error) {
			return []model.ResourcesByUser{{
				OriginalURL: "https://practicum.yandex.ru/",
				ShortURL:    "http://localhost:8080/abc123",
			}}, nil
		},
		deleteResourcesFn: func(_ context.Context, _ *uuid.UUID, _ []string) error {
			return nil
		},
	}
	return resource.NewResourceHandler(ctrl, slog.New(slog.DiscardHandler), audit.NewAuditor())
}

func ExampleHandler_CreateURL() {
	h := exampleHandler()
	req := httptest.NewRequest(http.MethodPost, "/", bytes.NewBufferString("https://practicum.yandex.ru/"))
	w := httptest.NewRecorder()

	h.CreateURL(w, req)

	res := w.Result()
	defer res.Body.Close()
	body, _ := io.ReadAll(res.Body)

	fmt.Println(res.StatusCode)
	fmt.Println(res.Header.Get(resource.ContentTypeHeader))
	fmt.Println(string(body))
	// Output:
	// 201
	// text/plain; charset=utf-8
	// http://localhost:8080/abc123
}

func ExampleHandler_GetURL() {
	h := exampleHandler()
	req := httptest.NewRequest(http.MethodGet, "/abc123", nil)
	req.SetPathValue("url", "abc123")
	w := httptest.NewRecorder()

	h.GetURL(w, req)

	res := w.Result()
	defer res.Body.Close()

	fmt.Println(res.StatusCode)
	fmt.Println(res.Header.Get("Location"))
	// Output:
	// 307
	// https://practicum.yandex.ru/
}

func ExampleHandler_ShortenURL() {
	h := exampleHandler()
	req := httptest.NewRequest(
		http.MethodPost,
		"/api/shorten",
		bytes.NewBufferString(`{"url":"https://practicum.yandex.ru/"}`),
	)
	req.Header.Set(resource.ContentTypeHeader, resource.ContentTypeJSON)
	w := httptest.NewRecorder()

	h.ShortenURL(w, req)

	res := w.Result()
	defer res.Body.Close()
	body, _ := io.ReadAll(res.Body)

	fmt.Println(res.StatusCode)
	fmt.Println(res.Header.Get(resource.ContentTypeHeader))
	fmt.Println(string(body))
	// Output:
	// 201
	// application/json
	// {"result":"http://localhost:8080/abc123"}
}

func ExampleHandler_CreateBatch() {
	h := exampleHandler()
	req := httptest.NewRequest(
		http.MethodPost,
		"/api/shorten/batch",
		bytes.NewBufferString(`[
			{"correlation_id":"1","original_url":"https://ya.ru"},
			{"correlation_id":"2","original_url":"https://yandex.ru"}
		]`),
	)
	req.Header.Set(resource.ContentTypeHeader, resource.ContentTypeJSON)
	w := httptest.NewRecorder()

	h.CreateBatch(w, req)

	res := w.Result()
	defer res.Body.Close()
	body, _ := io.ReadAll(res.Body)

	fmt.Println(res.StatusCode)
	fmt.Println(string(body))
	// Output:
	// 201
	// [{"correlation_id":"1","short_url":"http://localhost:8080/abc123"},{"correlation_id":"2","short_url":"http://localhost:8080/abc123"}]
}

func ExampleHandler_GetResourcesByUser() {
	h := exampleHandler()
	userID := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	req := httptest.NewRequest(http.MethodGet, "/api/user/urls", nil)
	req = req.WithContext(context.WithValue(req.Context(), config.UserIDKey, userID))
	w := httptest.NewRecorder()

	h.GetResourcesByUser(w, req)

	res := w.Result()
	defer res.Body.Close()
	body, _ := io.ReadAll(res.Body)

	fmt.Println(res.StatusCode)
	fmt.Println(string(body))
	// Output:
	// 200
	// [{"original_url":"https://practicum.yandex.ru/","short_url":"http://localhost:8080/abc123"}]
}

func ExampleHandler_DeleteResources() {
	h := exampleHandler()
	req := httptest.NewRequest(
		http.MethodDelete,
		"/api/user/urls",
		bytes.NewBufferString(`["abc123"]`),
	)
	w := httptest.NewRecorder()

	h.DeleteResources(w, req)

	res := w.Result()
	defer res.Body.Close()

	fmt.Println(res.StatusCode)
	// Output:
	// 202
}
