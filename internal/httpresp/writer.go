package httpresp

import "net/http"

// ResponseWriter запоминает отправленный HTTP-статус для логирования
// и позволяет определить, началась ли отправка ответа. Тело ответа не буферизуется.
type ResponseWriter struct {
	http.ResponseWriter
	statusCode int
	written    bool
}

// NewResponseWriter создаёт обёртку; ответ без явного статуса считается успешным (200).
func NewResponseWriter(w http.ResponseWriter) *ResponseWriter {
	return &ResponseWriter{ResponseWriter: w, statusCode: http.StatusOK}
}

// WriteHeader запоминает первый итоговый статус. Повторная отправка заголовков
// игнорируется; промежуточные ответы 1xx не фиксируют окончательный статус.
func (w *ResponseWriter) WriteHeader(status int) {
	if w.written {
		return
	}
	if status >= 100 && status < 200 && status != http.StatusSwitchingProtocols {
		w.ResponseWriter.WriteHeader(status)
		return
	}
	w.ResponseWriter.WriteHeader(status)
	w.statusCode = status
	w.written = true
}

// Write фиксирует неявный статус 200, если заголовки ещё не отправлялись.
func (w *ResponseWriter) Write(body []byte) (int, error) {
	if !w.written {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(body)
}

// GetStatusCode возвращает итоговый статус для журнала запросов.
func (w *ResponseWriter) GetStatusCode() int { return w.statusCode }

// Written сообщает, отправлены ли итоговые заголовки ответа.
func (w *ResponseWriter) Written() bool { return w.written }

// Unwrap возвращает исходный ResponseWriter, чтобы http.ResponseController
// мог обращаться к возможностям нижележащего HTTP-соединения.
func (w *ResponseWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }
