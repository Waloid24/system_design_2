package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"mime"
	"net/http"

	"github.com/Waloid24/system_design_2/internal/analysis/domain"
	"github.com/Waloid24/system_design_2/internal/analysis/usecase"
	"github.com/Waloid24/system_design_2/internal/platform/httpx"
)

type handler struct {
	service *usecase.Service
}

func (h *handler) analyze(w http.ResponseWriter, r *http.Request) {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		httpx.WriteError(w, http.StatusUnsupportedMediaType, "UNSUPPORTED_MEDIA_TYPE", "expected application/json")
		return
	}
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 64<<10))
	var limitErr *http.MaxBytesError
	if errors.As(err, &limitErr) {
		httpx.WriteError(w, http.StatusRequestEntityTooLarge, "REQUEST_TOO_LARGE", "report request exceeds size limit")
		return
	}
	var body analyzeRequest
	if err != nil || json.Unmarshal(data, &body) != nil {
		httpx.WriteError(w, http.StatusBadRequest, "INVALID_JSON", "invalid JSON request")
		return
	}
	result, err := h.service.AnalyzeSubmission(r.Context(), usecase.AnalyzeSubmissionInput{
		SubmissionID: r.PathValue("submission_id"),
		AssignmentID: body.AssignmentID,
		ArtifactID:   body.ArtifactID,
		OriginalName: body.OriginalName,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	status := http.StatusOK
	if result.Created {
		status = http.StatusCreated
		w.Header().Set("Location", r.URL.EscapedPath())
	}
	httpx.WriteJSON(w, status, reportResponse(result.Report))
}

func (h *handler) getReport(w http.ResponseWriter, r *http.Request) {
	report, err := h.service.GetReport(r.Context(), r.PathValue("submission_id"))
	if err != nil {
		writeError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, reportResponse(report))
}

func (h *handler) listReports(w http.ResponseWriter, r *http.Request) {
	reports, err := h.service.ListAssignmentReports(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	result := make([]reportDTO, len(reports))
	for i, report := range reports {
		result[i] = reportResponse(report)
	}
	httpx.WriteJSON(w, http.StatusOK, result)
}

func writeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrMissingSubmissionID), errors.Is(err, domain.ErrMissingAssignmentID),
		errors.Is(err, domain.ErrMissingArtifactID), errors.Is(err, domain.ErrMissingFileName):
		httpx.WriteError(w, http.StatusBadRequest, "INVALID_SUBMISSION", err.Error())
	case errors.Is(err, domain.ErrReportNotFound):
		httpx.WriteError(w, http.StatusNotFound, "REPORT_NOT_FOUND", domain.ErrReportNotFound.Error())
	case errors.Is(err, usecase.ErrArtifactNotFound):
		httpx.WriteError(w, http.StatusNotFound, "ARTIFACT_NOT_FOUND", usecase.ErrArtifactNotFound.Error())
	case errors.Is(err, usecase.ErrStoreUnavailable):
		httpx.WriteError(w, http.StatusServiceUnavailable, "STORE_UNAVAILABLE", usecase.ErrStoreUnavailable.Error())
	case errors.Is(err, usecase.ErrStoreTimeout):
		httpx.WriteError(w, http.StatusGatewayTimeout, "STORE_TIMEOUT", usecase.ErrStoreTimeout.Error())
	case errors.Is(err, usecase.ErrStoreResponse):
		httpx.WriteError(w, http.StatusBadGateway, "INVALID_STORE_RESPONSE", usecase.ErrStoreResponse.Error())
	default:
		slog.Error("analysis request failed", "error", err)
		httpx.WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "internal server error")
	}
}
