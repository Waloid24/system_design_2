package httpapi

import (
	"errors"
	"log/slog"
	"net/http"
	"net/url"

	"github.com/Waloid24/system_design_2/internal/gateway/adapter/client"
	"github.com/Waloid24/system_design_2/internal/gateway/adapter/dto"
	"github.com/Waloid24/system_design_2/internal/gateway/usecase"
	"github.com/Waloid24/system_design_2/internal/platform/httpx"
)

func writeError(w http.ResponseWriter, r *http.Request, err error) {
	writeFailure(w, r, err, usecase.Submission{})
}

func writeFailure(w http.ResponseWriter, r *http.Request, err error, saved usecase.Submission) {
	status, code, message := http.StatusInternalServerError, "INTERNAL_ERROR", "internal server error"
	var upstream *client.Error
	if errors.As(err, &upstream) {
		status, code, message = upstream.Status, upstream.Code, upstream.Message
	}
	if status >= 500 {
		slog.Error("gateway request failed", "request_id", httpx.RequestID(r.Context()), "code", code,
			"submission_id", saved.ID, "error", err)
	}
	if saved.ID == "" {
		httpx.WriteError(w, status, code, message)
		return
	}
	httpx.WriteJSON(w, status, map[string]any{
		"error":      map[string]string{"code": code, "message": "Submission saved. " + message},
		"submission": dto.Submission(saved),
		"retry_url":  "/api/v1/submissions/" + url.PathEscape(saved.ID) + "/analyze",
	})
}
