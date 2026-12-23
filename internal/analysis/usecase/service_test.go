package usecase_test

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/Waloid24/system_design_2/internal/analysis/domain"
	"github.com/Waloid24/system_design_2/internal/analysis/usecase"
)

type reports struct {
	saved   domain.BuildReport
	saveErr error
}

func (r *reports) GetBySubmissionID(_ context.Context, id string) (domain.BuildReport, error) {
	if r.saved.SubmissionID != id {
		return domain.BuildReport{}, domain.ErrReportNotFound
	}
	return r.saved, nil
}

func (r *reports) CreateIfAbsent(_ context.Context, report domain.BuildReport) (bool, error) {
	if r.saveErr != nil {
		return false, r.saveErr
	}
	if r.saved.SubmissionID == report.SubmissionID {
		return false, nil
	}
	r.saved = report
	return true, nil
}

func (r *reports) ListByAssignment(_ context.Context, id string) ([]domain.BuildReport, error) {
	if r.saved.AssignmentID == id {
		return []domain.BuildReport{r.saved}, nil
	}
	return nil, nil
}

type provider struct {
	data  []byte
	err   error
	calls int
}

func (p *provider) GetArtifact(_ context.Context, id string) ([]byte, error) {
	p.calls++
	if id != "art-1" {
		return nil, errors.New("unknown artifact")
	}
	return p.data, p.err
}

func input() usecase.AnalyzeSubmissionInput {
	return usecase.AnalyzeSubmissionInput{
		SubmissionID: "sub-1", AssignmentID: "hw-2", ArtifactID: "art-1", OriginalName: "work.txt",
	}
}

func TestAnalyzeAndRetry(t *testing.T) {
	ctx := context.Background()
	for _, tc := range []struct {
		content string
		status  domain.BuildStatus
	}{
		{"work", domain.Passed},
		{"", domain.Failed},
	} {
		t.Run(string(tc.status), func(t *testing.T) {
			files := &provider{data: []byte(tc.content)}
			service := usecase.NewService(&reports{}, files, nil)
			first, err := service.AnalyzeSubmission(ctx, input())
			if err != nil || !first.Created || first.Report.Status != tc.status {
				t.Fatalf("first analysis: %+v, %v", first, err)
			}
			files.err = errors.New("store offline")
			retry, err := service.AnalyzeSubmission(ctx, input())
			if err != nil || retry.Created || files.calls != 1 || !reflect.DeepEqual(retry.Report, first.Report) {
				t.Fatalf("retry: %+v, %v; downloads: %d", retry, err, files.calls)
			}
			list, err := service.ListAssignmentReports(ctx, "hw-2")
			if err != nil || !reflect.DeepEqual(list, []domain.BuildReport{first.Report}) {
				t.Fatalf("unexpected assignment reports: %+v, %v", list, err)
			}
		})
	}
}

func TestTechnicalFailureLeavesSubmissionRetryable(t *testing.T) {
	ctx := context.Background()
	offline := errors.New("store offline")
	diskFull := errors.New("disk full")
	repo := &reports{}
	files := &provider{data: []byte("work")}
	service := usecase.NewService(repo, files, nil)
	expectFailure := func(failure error) {
		t.Helper()
		if _, err := service.AnalyzeSubmission(ctx, input()); !errors.Is(err, failure) {
			t.Fatalf("expected %v, got %v", failure, err)
		}
		if _, err := service.GetReport(ctx, "sub-1"); !errors.Is(err, domain.ErrReportNotFound) {
			t.Fatalf("expected no report after %v, got %v", failure, err)
		}
	}
	files.err = offline
	expectFailure(offline)
	files.err = nil
	repo.saveErr = diskFull
	expectFailure(diskFull)
	repo.saveErr = nil
	result, err := service.AnalyzeSubmission(ctx, input())
	if err != nil || !result.Created || !result.Report.Success {
		t.Fatalf("recovery: %+v, %v", result, err)
	}
}
