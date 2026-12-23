package usecase_test

import (
	"context"
	"errors"
	"testing"

	"github.com/Waloid24/system_design_2/internal/gateway/usecase"
)

type store struct {
	usecase.Store
	submissions []usecase.Submission
}

func (s store) ListSubmissions(context.Context, string) ([]usecase.Submission, error) {
	return s.submissions, nil
}

type analysis struct {
	usecase.Analysis
	reports []usecase.Report
	err     error
}

func (a analysis) ListReports(context.Context, string) ([]usecase.Report, error) {
	return a.reports, a.err
}

func TestSummaryMatchesAttemptsBySubmissionID(t *testing.T) {
	s := store{submissions: []usecase.Submission{
		{ID: "one", StudentID: "ivanov"},
		{ID: "two", StudentID: "ivanov"},
		{ID: "three", StudentID: "petrov"},
	}}
	a := analysis{reports: []usecase.Report{
		{SubmissionID: "two", Status: usecase.Passed, Success: true},
		{SubmissionID: "one", Status: usecase.Failed},
		{SubmissionID: "not-in-store", Status: usecase.Failed},
	}}
	counts, attempts, err := usecase.NewService(s, a).AssignmentSummary(context.Background(), "hw-2")
	want := usecase.Summary{Total: 3, Passed: 1, Failed: 1, NotAnalyzed: 1}
	if err != nil || counts != want || len(attempts) != 3 {
		t.Fatalf("summary: %+v, attempts: %+v, error: %v", counts, attempts, err)
	}
	if attempts[0].ID != "one" || attempts[0].Status != usecase.Failed || attempts[0].Success == nil || *attempts[0].Success ||
		attempts[1].ID != "two" || attempts[1].Status != usecase.Passed || attempts[1].Success == nil || !*attempts[1].Success ||
		attempts[2].Status != usecase.NotAnalyzed || attempts[2].Success != nil {
		t.Fatalf("unexpected attempts: %+v", attempts)
	}
}

func TestSummaryDoesNotTreatOutageAsMissingReports(t *testing.T) {
	offline := errors.New("offline")
	s := store{submissions: []usecase.Submission{{ID: "one"}}}
	svc := usecase.NewService(s, analysis{err: offline})
	_, attempts, err := svc.AssignmentSummary(context.Background(), "hw-2")
	if !errors.Is(err, offline) || len(attempts) != 0 {
		t.Fatalf("unexpected partial summary: %+v, %v", attempts, err)
	}
}
