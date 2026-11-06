package middleware

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRequestLoggingAndPanicRecovery(t *testing.T) {
	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, nil))
	handler := RequestID(logger)(Logging(Panic(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("private panic details")
	}))))
	req := httptest.NewRequest(http.MethodGet, "/info/test", nil)
	req.Header.Set("X-Request-ID", "test-request")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != 500 || rec.Header().Get("X-Request-ID") != "test-request" {
		t.Fatalf("bad response: %d %v", rec.Code, rec.Header())
	}
	if rec.Body.String() != "{\"message\":\"Internal server error\"}\n" {
		t.Fatalf("panic details leaked: %s", rec.Body.String())
	}
	var requestLogged bool
	for _, line := range strings.Split(strings.TrimSpace(logs.String()), "\n") {
		var entry map[string]any
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			t.Fatal(err)
		}
		if entry["request_id"] != "test-request" {
			t.Fatalf("missing request ID: %s", line)
		}
		if entry["msg"] == "http request" {
			requestLogged = true
			if entry["status"] != float64(500) || entry["method"] != "GET" || entry["path"] != "/info/test" {
				t.Fatalf("bad request log: %s", line)
			}
		}
	}
	if !requestLogged {
		t.Fatal("request was not logged")
	}
}

func TestGeneratedRequestIDAndImplicitStatus(t *testing.T) {
	var logs bytes.Buffer
	handler := RequestID(slog.New(slog.NewJSONHandler(&logs, nil)))(Logging(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("ok"))
	})))
	for _, supplied := range []string{"", strings.Repeat("x", 129), "invalid id"} {
		req := httptest.NewRequest("GET", "/", nil)
		req.Header.Set("X-Request-ID", supplied)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		id := rec.Header().Get("X-Request-ID")
		if !validRequestID(id) || id == supplied || rec.Code != 200 {
			t.Fatalf("bad generated request ID or status: %q %d", id, rec.Code)
		}
	}
	if !strings.Contains(logs.String(), `"status":200`) {
		t.Fatal("implicit 200 was not logged")
	}
}

func TestPanicAfterHeadersAbortsResponse(t *testing.T) {
	var logs bytes.Buffer
	handler := RequestID(slog.New(slog.NewTextHandler(&logs, nil)))(Logging(Panic(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
		panic("after headers")
	}))))
	rec := httptest.NewRecorder()
	defer func() {
		if p := recover(); p != http.ErrAbortHandler {
			t.Errorf("expected ErrAbortHandler, got %v", p)
		}
		if rec.Code != http.StatusCreated || rec.Body.Len() != 0 {
			t.Errorf("recovery appended an invalid response: %d %s", rec.Code, rec.Body.String())
		}
	}()
	handler.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
}
