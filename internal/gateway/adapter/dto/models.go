// Package dto describes the HTTP contracts used by the gateway's adapters.
package dto

import (
	"time"

	"github.com/Waloid24/system_design_2/internal/gateway/usecase"
)

type Submission struct {
	ID           string    `json:"id"`
	StudentID    string    `json:"student_id"`
	AssignmentID string    `json:"assignment_id"`
	ArtifactID   string    `json:"artifact_id"`
	SubmittedAt  time.Time `json:"submitted_at"`
}

type Artifact struct {
	ID           string    `json:"id"`
	OriginalName string    `json:"original_name"`
	SizeBytes    int64     `json:"size_bytes"`
	CreatedAt    time.Time `json:"created_at"`
}

type Details struct {
	Submission Submission `json:"submission"`
	Artifact   Artifact   `json:"artifact"`
}

type Check struct {
	Name    string `json:"name"`
	Passed  bool   `json:"passed"`
	Message string `json:"message"`
}

type Report struct {
	ID           string    `json:"id"`
	SubmissionID string    `json:"submission_id"`
	AssignmentID string    `json:"assignment_id"`
	Status       string    `json:"status"`
	Success      *bool     `json:"success"`
	Checks       []Check   `json:"checks"`
	AnalyzedAt   time.Time `json:"analyzed_at"`
}

func ReportResponse(r usecase.Report) Report {
	checks := make([]Check, len(r.Checks))
	for i, check := range r.Checks {
		checks[i] = Check(check)
	}
	return Report{
		ID: r.ID, SubmissionID: r.SubmissionID, AssignmentID: r.AssignmentID,
		Status: r.Status, Success: &r.Success, Checks: checks, AnalyzedAt: r.AnalyzedAt,
	}
}
