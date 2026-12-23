package httpapi

import (
	"net/http"
	"time"

	"github.com/Waloid24/system_design_2/internal/gateway/adapter/dto"
	"github.com/Waloid24/system_design_2/internal/gateway/usecase"
	"github.com/Waloid24/system_design_2/internal/platform/httpx"
)

func (h *handler) report(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	report, err := h.service.GetReport(r.Context(), id)
	if err != nil {
		writeError(w, r, err)
		return
	}
	if report == nil {
		httpx.WriteJSON(w, http.StatusOK, map[string]any{
			"submission_id": id, "status": usecase.NotAnalyzed, "success": nil, "report": nil,
		})
		return
	}
	httpx.WriteJSON(w, http.StatusOK, dto.ReportResponse(*report))
}

func (h *handler) retry(w http.ResponseWriter, r *http.Request) {
	report, err := h.service.RetryAnalysis(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, dto.ReportResponse(report))
}

type attemptDTO struct {
	SubmissionID string    `json:"submission_id"`
	StudentID    string    `json:"student_id"`
	SubmittedAt  time.Time `json:"submitted_at"`
	Status       string    `json:"status"`
	Success      *bool     `json:"success"`
}

func (h *handler) summary(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	counts, attempts, err := h.service.AssignmentSummary(r.Context(), id)
	if err != nil {
		writeError(w, r, err)
		return
	}
	items := make([]attemptDTO, len(attempts))
	for i, a := range attempts {
		items[i] = attemptDTO{
			SubmissionID: a.ID, StudentID: a.StudentID, SubmittedAt: a.SubmittedAt,
			Status: a.Status, Success: a.Success,
		}
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"assignment_id": id,
		"summary": map[string]int{
			"total": counts.Total, "passed": counts.Passed, "failed": counts.Failed, "not_analyzed": counts.NotAnalyzed,
		},
		"submissions": items,
	})
}
