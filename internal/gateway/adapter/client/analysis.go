package client

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"time"

	"github.com/Waloid24/system_design_2/internal/gateway/adapter/dto"
	"github.com/Waloid24/system_design_2/internal/gateway/usecase"
)

type Analysis struct{ upstream }

func NewAnalysis(baseURL string) *Analysis {
	return &Analysis{upstream{"ANALYSIS", baseURL}}
}

func (a *Analysis) Analyze(ctx context.Context, d usecase.Details) (usecase.Report, error) {
	body, err := json.Marshal(map[string]string{
		"assignment_id": d.Submission.AssignmentID,
		"artifact_id":   d.Artifact.ID,
		"original_name": d.Artifact.OriginalName,
	})
	if err != nil {
		return usecase.Report{}, err
	}
	var report dto.Report
	path := "/reports/" + url.PathEscape(d.Submission.ID)
	if err := a.json(ctx, http.MethodPut, path, "application/json", bytes.NewReader(body), 15*time.Second, &report); err != nil {
		return usecase.Report{}, err
	}
	if report.AssignmentID != d.Submission.AssignmentID || report.SubmissionID != d.Submission.ID {
		return usecase.Report{}, a.invalid()
	}
	return a.report(report)
}

func (a *Analysis) GetReport(ctx context.Context, id string) (usecase.Report, error) {
	var report dto.Report
	if err := a.get(ctx, "/reports/"+url.PathEscape(id), &report); err != nil {
		return usecase.Report{}, err
	}
	if report.SubmissionID != id {
		return usecase.Report{}, a.invalid()
	}
	return a.report(report)
}

func (a *Analysis) ListReports(ctx context.Context, id string) ([]usecase.Report, error) {
	var list []dto.Report
	if err := a.get(ctx, "/assignments/"+url.PathEscape(id)+"/reports", &list); err != nil {
		return nil, err
	}
	if list == nil {
		return nil, a.invalid()
	}
	result := make([]usecase.Report, len(list))
	for i, r := range list {
		if r.AssignmentID != id {
			return nil, a.invalid()
		}
		report, err := a.report(r)
		if err != nil {
			return nil, err
		}
		result[i] = report
	}
	return result, nil
}

func (a *Analysis) report(r dto.Report) (usecase.Report, error) {
	if r.ID == "" || r.SubmissionID == "" || r.AssignmentID == "" || r.Success == nil ||
		(r.Status != usecase.Passed && r.Status != usecase.Failed) || *r.Success != (r.Status == usecase.Passed) {
		return usecase.Report{}, a.invalid()
	}
	checks := make([]usecase.Check, len(r.Checks))
	for i, check := range r.Checks {
		checks[i] = usecase.Check(check)
	}
	return usecase.Report{
		ID: r.ID, SubmissionID: r.SubmissionID, AssignmentID: r.AssignmentID,
		Status: r.Status, Success: *r.Success, Checks: checks, AnalyzedAt: r.AnalyzedAt,
	}, nil
}
