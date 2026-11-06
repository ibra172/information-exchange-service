package middleware

import (
	"net/http"
	"time"

	"github.com/ibra172/information-exchange-service/internal/ctxlog"
	"github.com/ibra172/information-exchange-service/internal/httpresp"
)

// Logging записывает метод, путь, итоговый статус и длительность обработки запроса.
// Запись выполняется через defer, поэтому в лог попадут и запросы,
// при обработке которых внутренний middleware перехватил панику.
func Logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rw := httpresp.NewResponseWriter(w)
		defer func() {
			ctxlog.FromContext(r.Context()).InfoContext(r.Context(), "http request",
				"method", r.Method, "path", r.URL.Path,
				"status", rw.GetStatusCode(), "duration", time.Since(start),
			)
		}()
		next.ServeHTTP(rw, r)
	})
}
