package httpapi

import (
	"time"

	"github.com/Waloid24/system_design_2/internal/analysis/domain"
)

type analyzeRequest struct {
	AssignmentID string `json:"assignment_id"`
	ArtifactID   string `json:"artifact_id"`
	OriginalName string `json:"original_name"`
}

type checkDTO struct {
	Name    string `json:"name"`
	Passed  bool   `json:"passed"`
	Message string `json:"message"`
}

type reportDTO struct {
	ID           string             `json:"id"`
	SubmissionID string             `json:"submission_id"`
	AssignmentID string             `json:"assignment_id"`
	Status       domain.BuildStatus `json:"status"`
	Success      bool               `json:"success"`
	Checks       []checkDTO         `json:"checks"`
	AnalyzedAt   time.Time          `json:"analyzed_at"`
}

func reportResponse(report domain.BuildReport) reportDTO {
	checks := make([]checkDTO, len(report.Checks))
	for i, check := range report.Checks {
		checks[i] = checkDTO(check)
	}
	return reportDTO{
		ID: report.ID, SubmissionID: report.SubmissionID, AssignmentID: report.AssignmentID,
		Status: report.Status, Success: report.Success, Checks: checks, AnalyzedAt: report.AnalyzedAt,
	}
}
