package middleware

import (
	"net/http"
	"runtime/debug"

	"github.com/ibra172/information-exchange-service/internal/ctxlog"
	"github.com/ibra172/information-exchange-service/internal/httpresp"
)

// Panic перехватывает паники обработчика и записывает причину со стеком вызовов в лог.
// Если заголовки ещё не отправлены, клиент получает JSON с кодом 500.
// Если ответ уже начат, соединение прерывается: изменить статус и дописать
// корректный ответ об ошибке в этом случае уже нельзя.
func Panic(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rw, ok := w.(*httpresp.ResponseWriter)
		if !ok {
			rw = httpresp.NewResponseWriter(w)
		}
		defer func() {
			if p := recover(); p != nil {
				if p == http.ErrAbortHandler {
					panic(p)
				}
				ctxlog.FromContext(r.Context()).ErrorContext(r.Context(), "panic recovered", "panic", p, "stack", string(debug.Stack()))
				if rw.Written() {
					panic(http.ErrAbortHandler)
				}
				httpresp.RespondError(r.Context(), rw, http.StatusInternalServerError, "Internal server error")
			}
		}()
		next.ServeHTTP(rw, r)
	})
}
