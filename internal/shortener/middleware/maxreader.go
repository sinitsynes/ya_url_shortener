package middleware

import (
	"net/http"
)

// LimitMaxRequestSize - middleware для ограничения размера запроса.
// Ограничивает размер тела запроса до maxSize байт, но не прерывает обработку запроса с ошибкой при превышении размера.
func LimitMaxRequestSize(maxSize int64) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				r.Body = http.MaxBytesReader(w, r.Body, maxSize)
				next.ServeHTTP(w, r)
			},
		)
	}
}
