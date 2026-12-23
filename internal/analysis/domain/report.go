package domain

import (
	"time"

	"github.com/google/uuid"
)

type BuildStatus string

const (
	Passed BuildStatus = "PASSED"
	Failed BuildStatus = "FAILED"
)

type BuildReport struct {
	ID           string
	SubmissionID string
	AssignmentID string
	Status       BuildStatus
	Success      bool
	Checks       []CheckResult
	AnalyzedAt   time.Time
}

func NewBuildReport(submissionID, assignmentID string, checks []CheckResult) BuildReport {
	report := BuildReport{
		ID:           uuid.NewString(),
		SubmissionID: submissionID,
		AssignmentID: assignmentID,
		Status:       Failed,
		Checks:       checks,
		AnalyzedAt:   time.Now().UTC(),
	}
	if len(checks) == 0 {
		return report
	}
	for _, check := range checks {
		if !check.Passed {
			return report
		}
	}
	report.Status = Passed
	report.Success = true
	return report
}
