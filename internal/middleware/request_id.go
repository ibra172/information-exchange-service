package middleware

import (
	"crypto/rand"
	"log/slog"
	"net/http"

	"github.com/ibra172/information-exchange-service/internal/ctxlog"
)

const requestIDHeader = "X-Request-ID"

// RequestID добавляет идентификатор запроса в логгер и сохраняет логгер в контексте.
// Допустимый X-Request-ID клиента сохраняется; отсутствующий или некорректный
// идентификатор заменяется случайным. Итоговое значение возвращается в заголовке ответа.
func RequestID(baseLogger *slog.Logger) func(http.Handler) http.Handler {
	if baseLogger == nil {
		baseLogger = slog.Default()
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			requestID := r.Header.Get(requestIDHeader)
			if !validRequestID(requestID) {
				requestID = rand.Text()
			}
			w.Header().Set(requestIDHeader, requestID)
			logger := baseLogger.With("request_id", requestID)
			next.ServeHTTP(w, r.WithContext(ctxlog.ToContext(r.Context(), logger)))
		})
	}
}

func validRequestID(value string) bool {
	if len(value) == 0 || len(value) > 128 {
		return false
	}
	for _, c := range value {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' || c == '_' || c == '.') {
			return false
		}
	}
	return true
}
