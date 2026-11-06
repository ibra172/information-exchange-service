package threat

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/ibra172/information-exchange-service/internal/api"
	"github.com/ibra172/information-exchange-service/internal/apperr"
)

type memoryRepository struct {
	mu      sync.Mutex
	items   map[string]Threat
	failure error
}

func (r *memoryRepository) CreateThreat(_ context.Context, threat *Threat) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.failure != nil {
		return r.failure
	}
	if _, ok := r.items[threat.MD5]; ok {
		return apperr.ErrConflict
	}
	r.items[threat.MD5] = *threat
	return nil
}
func (r *memoryRepository) GetThreat(_ context.Context, md5 string) (Threat, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.failure != nil {
		return Threat{}, r.failure
	}
	threat, ok := r.items[md5]
	if !ok {
		return Threat{}, apperr.ErrNotFound
	}
	return threat, nil
}
func (r *memoryRepository) UpdateThreat(_ context.Context, threat Threat) (Threat, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.failure != nil {
		return Threat{}, r.failure
	}
	old, ok := r.items[threat.MD5]
	if !ok {
		return Threat{}, apperr.ErrNotFound
	}
	threat.CreatedAt = old.CreatedAt
	r.items[threat.MD5] = threat
	return threat, nil
}

func request(t *testing.T, handler http.Handler, method, path, body string, status int) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)
	if recorder.Code != status {
		t.Fatalf("%s %s: got %d %s, want %d", method, path, recorder.Code, recorder.Body.String(), status)
	}
	if recorder.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("wrong content type: %v", recorder.Header())
	}
	if status >= 400 {
		var response api.ErrorResponse
		if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil || response.Message == "" {
			t.Fatalf("invalid error response: %s", recorder.Body.String())
		}
	}
	return recorder
}

func response(t *testing.T, rec *httptest.ResponseRecorder) api.ThreatResponse {
	t.Helper()
	var value api.ThreatResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &value); err != nil {
		t.Fatal(err)
	}
	return value
}

// runContract проверяет общий HTTP-контракт. Один набор сценариев выполняется
// как с репозиторием в памяти, так и с настоящей PostgreSQL в интеграционном тесте.
func runContract(t *testing.T, handler http.Handler) {
	t.Helper()
	const md5 = "d41d8cd98f00b204e9800998ecf8427e"
	const upper = "D41D8CD98F00B204E9800998ECF8427E"
	const missing = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	created := response(t, request(t, handler, "POST", "/info", `{"md5":"`+upper+`","name":"  Угроза  ","description":"original"}`, 201))
	if created.Md5 != md5 || created.Name != "Угроза" || created.Description != "original" {
		t.Fatalf("bad normalization: %+v", created)
	}
	if created.CreatedAt.IsZero() || !created.CreatedAt.Equal(created.UpdatedAt) || !strings.HasSuffix(created.CreatedAt.Format("Z07:00"), "Z") {
		t.Fatalf("bad timestamps: %+v", created)
	}
	got := response(t, request(t, handler, "GET", "/info/"+upper, "", 200))
	if got != created {
		t.Fatalf("GET differs from POST: %+v / %+v", got, created)
	}
	request(t, handler, "POST", "/info", `{"md5":"`+md5+`","name":"duplicate"}`, 409)
	request(t, handler, "POST", "/info", `{"md5":"`+upper+`","name":"duplicate"}`, 409)
	updated := response(t, request(t, handler, "PUT", "/info/"+upper, `{"name":" updated ","description":"new"}`, 200))
	if updated.Name != "updated" || updated.Description != "new" || updated.Md5 != md5 || !updated.CreatedAt.Equal(created.CreatedAt) || updated.UpdatedAt.Before(created.UpdatedAt) {
		t.Fatalf("bad PUT result: %+v", updated)
	}
	cleared := response(t, request(t, handler, "PUT", "/info/"+md5, `{"name":"cleared"}`, 200))
	if cleared.Description != "" || !cleared.CreatedAt.Equal(created.CreatedAt) {
		t.Fatalf("description not cleared or created_at changed: %+v", cleared)
	}
	got = response(t, request(t, handler, "GET", "/info/"+md5, "", 200))
	if got != cleared {
		t.Fatalf("PUT was not persisted: %+v / %+v", got, cleared)
	}
	request(t, handler, "GET", "/info/"+missing, "", 404)
	request(t, handler, "PUT", "/info/"+missing, `{"name":"absent"}`, 404)
	request(t, handler, "GET", "/info/"+missing, "", 404)
	request(t, handler, "GET", "/info/invalid", "", 400)
	request(t, handler, "PUT", "/info/invalid", `{"name":"valid"}`, 400)
	request(t, handler, "PUT", "/info/"+md5, `{}`, 400)
	request(t, handler, "PUT", "/info/"+md5, `{"NAME":"invalid"}`, 400)
	request(t, handler, "PUT", "/info/"+md5, `{"name":" "}`, 400)
	request(t, handler, "PUT", "/info/"+md5, `{"name":"valid","description":null}`, 400)
	for _, body := range []string{
		``, `{`, `null`, `[]`, `{}`, `{"MD5":"` + md5 + `","name":"valid"}`, `{"md5":"` + md5 + `","NAME":"valid"}`, `{"md5":"bad","name":"valid"}`,
		`{"md5":"` + md5 + `","name":" "}`,
		`{"md5":"` + md5 + `","name":null}`,
		`{"md5":"` + md5 + `","name":42}`,
		`{"md5":"` + md5 + `","name":"valid","description":null}`,
		`{"md5":"` + md5 + `","name":"valid"} {}`,
		`{"md5":"` + md5 + `","name":"valid"} garbage`,
		`{"md5":"` + md5 + `","name":"\u0000"}`,
	} {
		request(t, handler, "POST", "/info", body, 400)
	}
	// Ограничения длины считаются в Unicode-символах, а не в байтах UTF-8.
	name := strings.Repeat("Я", 255)
	description := strings.Repeat("界", 2000)
	body, _ := json.Marshal(map[string]string{"md5": "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb", "name": name, "description": description})
	accepted := response(t, request(t, handler, "POST", "/info", string(body), 201))
	if accepted.Name != name || accepted.Description != description {
		t.Fatal("Unicode fields changed")
	}
	for _, fields := range []map[string]string{
		{"md5": md5, "name": name + "Я"},
		{"md5": md5, "name": "valid", "description": description + "界"},
	} {
		body, _ := json.Marshal(fields)
		request(t, handler, "POST", "/info", string(body), 400)
	}
	request(t, handler, "GET", "/info", "", 405)
	request(t, handler, "DELETE", "/info/"+md5, "", 405)
}

func TestHTTPContract(t *testing.T) {
	repo := &memoryRepository{items: make(map[string]Threat)}
	runContract(t, NewHandler(NewService(repo)).Routes())
}

func TestInternalErrorsAreNotExposed(t *testing.T) {
	secret := "postgres internal secret password=do-not-expose"
	repo := &memoryRepository{failure: errors.New(secret)}
	handler := NewHandler(NewService(repo)).Routes()
	for _, tc := range []struct{ method, path, body string }{
		{"POST", "/info", `{"md5":"d41d8cd98f00b204e9800998ecf8427e","name":"valid"}`},
		{"GET", "/info/d41d8cd98f00b204e9800998ecf8427e", ""},
		{"PUT", "/info/d41d8cd98f00b204e9800998ecf8427e", `{"name":"valid"}`},
	} {
		rec := request(t, handler, tc.method, tc.path, tc.body, 500)
		if strings.Contains(rec.Body.String(), secret) || strings.Contains(rec.Body.String(), "postgres") {
			t.Fatalf("internal error leaked: %s", rec.Body.String())
		}
	}
}

func TestValidationDoesNotCallRepository(t *testing.T) {
	// Репозиторий намеренно возвращает внутреннюю ошибку. Если сервис обратится
	// к нему до валидации, вместо ErrInvalidArgument тест получит эту ошибку.
	service := NewService(&memoryRepository{failure: fmt.Errorf("repository must not be called")})
	if _, err := service.CreateThreat(context.Background(), "bad", "valid", ""); !errors.Is(err, apperr.ErrInvalidArgument) {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := service.UpdateThreat(context.Background(), "d41d8cd98f00b204e9800998ecf8427e", " ", ""); !errors.Is(err, apperr.ErrInvalidArgument) {
		t.Fatalf("unexpected error: %v", err)
	}
}
