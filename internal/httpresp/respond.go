package httpresp

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/ibra172/information-exchange-service/internal/api"
	"github.com/ibra172/information-exchange-service/internal/apperr"
	"github.com/ibra172/information-exchange-service/internal/ctxlog"
)

func RespondJSON(ctx context.Context, w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		ctxlog.FromContext(ctx).ErrorContext(ctx,
			"write response failed", "error", err,
		)
	}
}

func RespondError(ctx context.Context, w http.ResponseWriter, status int, message string) {
	RespondJSON(ctx, w, status, api.ErrorResponse{
		Message: message,
	})
}

func StatusFromError(err error) int {
	switch {
	case errors.Is(err, apperr.ErrNotFound):
		return http.StatusNotFound
	case errors.Is(err, apperr.ErrInvalidArgument):
		return http.StatusBadRequest
	case errors.Is(err, apperr.ErrConflict):
		return http.StatusConflict

	default:
		return http.StatusInternalServerError
	}
}
