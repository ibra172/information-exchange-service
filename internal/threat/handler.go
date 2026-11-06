package threat

import (
	"context"
	"encoding/json"
	"io"
	"net/http"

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
	UpdateThreat(ctx context.Context, md5, name, description string) error
}

func NewHandler(threatService ThreatService) *Handler {
	return &Handler{
		service: threatService,
	}
}

func (h *Handler) CreateThreat(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	logger := ctxlog.FromContext(ctx)

	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		httpresp.RespondError(ctx, w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	var req api.ThreatCreateRequest
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&req); err != nil {
		httpresp.RespondError(ctx, w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := decoder.Decode(new(any)); err != io.EOF {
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
