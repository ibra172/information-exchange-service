package threat

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"unicode/utf8"

	"github.com/ibra172/information-exchange-service/internal/api"
	"github.com/ibra172/information-exchange-service/internal/ctxlog"
	"github.com/ibra172/information-exchange-service/internal/httpresp"
)

type Handler struct {
	service ThreatService
}

type ThreatService interface {
	CreateThreat(ctx context.Context, md5, name, description string) (*Threat, error)
	GetThreat(ctx context.Context, md5 string) (Threat, error)
	UpdateThreat(ctx context.Context, md5, name, description string) (Threat, error)
}

func NewHandler(threatService ThreatService) *Handler {
	return &Handler{
		service: threatService,
	}
}

// CreateThreat разбирает POST-запрос, передаёт данные сервису и возвращает
// созданную запись с кодом 201. Отсутствующее описание преобразуется в пустую строку.
func (h *Handler) CreateThreat(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	logger := ctxlog.FromContext(ctx)

	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		httpresp.RespondError(ctx, w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	var req api.ThreatCreateRequest
	if err := decodeRequest(w, r, &req, "md5", "name"); err != nil {
		httpresp.RespondError(ctx, w, http.StatusBadRequest, "Invalid request body")
		return
	}

	description := ""
	if req.Description != nil {
		description = *req.Description
	}

	threat, err := h.service.CreateThreat(ctx, req.Md5, req.Name, description)
	if err != nil {
		status := httpresp.StatusFromError(err)

		if status >= 500 {
			logger.ErrorContext(ctx, "create threat failed", "error", err)
		}

		httpresp.RespondError(ctx, w, status, "Failed to create threat")
		return
	}

	resp := api.ThreatResponse{
		Md5:         threat.MD5,
		Name:        threat.Name,
		Description: threat.Description,
		CreatedAt:   threat.CreatedAt,
		UpdatedAt:   threat.UpdatedAt,
	}

	httpresp.RespondJSON(ctx, w, http.StatusCreated, resp)
}

// Routes связывает пути из OpenAPI с обработчиками создания, получения и обновления.
// Для неподдерживаемых методов возвращается 405 с перечнем допустимых методов в Allow.
func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/info", h.CreateThreat)
	mux.HandleFunc("/info/{md5}", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			h.GetThreat(w, r)
		case http.MethodPut:
			h.UpdateThreat(w, r)
		default:
			w.Header().Set("Allow", "GET, PUT")
			httpresp.RespondError(r.Context(), w, http.StatusMethodNotAllowed, "Method not allowed")
		}
	})
	return mux
}

// GetThreat получает MD5 из пути и возвращает сохранённую запись.
// Некорректный MD5 и отсутствие записи преобразуются в ответы 400 и 404.
func (h *Handler) GetThreat(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	threat, err := h.service.GetThreat(ctx, r.PathValue("md5"))
	if err != nil {
		status := httpresp.StatusFromError(err)
		if status >= 500 {
			ctxlog.FromContext(ctx).ErrorContext(ctx, "get threat failed", "error", err)
		}
		httpresp.RespondError(ctx, w, status, "Failed to get threat")
		return
	}
	httpresp.RespondJSON(ctx, w, http.StatusOK, toResponse(threat))
}

// UpdateThreat заменяет изменяемые поля существующей записи.
// Если описание пропущено, оно очищается; отсутствующая запись не создаётся.
func (h *Handler) UpdateThreat(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var req api.ThreatUpdateRequest
	if err := decodeRequest(w, r, &req, "name"); err != nil {
		httpresp.RespondError(ctx, w, http.StatusBadRequest, "Invalid request body")
		return
	}
	description := ""
	if req.Description != nil {
		description = *req.Description
	}
	threat, err := h.service.UpdateThreat(ctx, r.PathValue("md5"), req.Name, description)
	if err != nil {
		status := httpresp.StatusFromError(err)
		if status >= 500 {
			ctxlog.FromContext(ctx).ErrorContext(ctx, "update threat failed", "error", err)
		}
		httpresp.RespondError(ctx, w, status, "Failed to update threat")
		return
	}
	httpresp.RespondJSON(ctx, w, http.StatusOK, toResponse(threat))
}

func toResponse(threat Threat) api.ThreatResponse {
	return api.ThreatResponse{
		Md5: threat.MD5, Name: threat.Name, Description: threat.Description,
		CreatedAt: threat.CreatedAt, UpdatedAt: threat.UpdatedAt,
	}
}

// decodeRequest читает ровно один JSON-объект и ограничивает размер тела одним MiB.
// Обязательные поля проверяются по точным именам из OpenAPI. Необязательное
// описание может отсутствовать, но явный null для строковых полей не допускается.
func decodeRequest(w http.ResponseWriter, r *http.Request, dst any, required ...string) error {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	var raw json.RawMessage
	if err := decoder.Decode(&raw); err != nil {
		return err
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return fmt.Errorf("expected a single JSON object")
	}
	if !utf8.Valid(raw) {
		return fmt.Errorf("invalid UTF-8")
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		return err
	}
	if fields == nil {
		return fmt.Errorf("expected an object")
	}
	// Проверяем точное написание обязательных полей: обычный encoding/json
	// принимает имена без учёта регистра, а OpenAPI различает name и NAME.
	for _, key := range required {
		if _, ok := fields[key]; !ok {
			return fmt.Errorf("%s is required", key)
		}
	}
	known := make(map[string]json.RawMessage)
	for _, key := range append(required, "description") {
		if value, ok := fields[key]; ok {
			if bytes.Equal(bytes.TrimSpace(value), []byte("null")) {
				return fmt.Errorf("%s must be a string", key)
			}
			known[key] = value
		}
	}
	// Спецификация разрешает неизвестные поля, поэтому игнорируем их.
	// В декодирование передаём только известные поля с точными именами,
	// чтобы, например, NAME не могло переопределить значение name.
	body, err := json.Marshal(known)
	if err != nil {
		return err
	}
	return json.Unmarshal(body, dst)
}
