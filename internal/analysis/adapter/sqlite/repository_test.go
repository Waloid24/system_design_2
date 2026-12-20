package sqlite_test

import (
	"context"
	"errors"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/Waloid24/system_design_2/internal/analysis/adapter/archive"
	"github.com/Waloid24/system_design_2/internal/analysis/adapter/sqlite"
	"github.com/Waloid24/system_design_2/internal/analysis/domain"
	"github.com/Waloid24/system_design_2/internal/analysis/usecase"
)

func TestReportsAfterReopen(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "analysis", "analysis.db")
	db, err := sqlite.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	repo := sqlite.NewRepository(db)
	passed := domain.NewBuildReport("s1", "hw-2", domain.CheckFile("work", []byte("x"), nil))
	failed := domain.NewBuildReport("s2", "hw-2", domain.CheckFile("work.zip", []byte("broken"), archive.ZIPReader{}))
	failed.AnalyzedAt = passed.AnalyzedAt.Add(time.Second)
	other := domain.NewBuildReport("s3", "hw-1", passed.Checks)
	for _, report := range []domain.BuildReport{failed, other, passed} {
		if created, err := repo.CreateIfAbsent(ctx, report); err != nil || !created {
			t.Fatalf("create report: %v, %v", created, err)
		}
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	db, err = sqlite.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	repo = sqlite.NewRepository(db)
	got, err := repo.GetBySubmissionID(ctx, "s2")
	if err != nil || !reflect.DeepEqual(got, failed) {
		t.Fatalf("got %+v, %v; want %+v", got, err, failed)
	}
	list, err := repo.ListByAssignment(ctx, "hw-2")
	if err != nil || !reflect.DeepEqual(list, []domain.BuildReport{passed, failed}) {
		t.Fatalf("unexpected assignment reports: %+v, %v", list, err)
	}
	if _, err := repo.GetBySubmissionID(ctx, "missing"); !errors.Is(err, domain.ErrReportNotFound) {
		t.Fatalf("unexpected lookup error: %v", err)
	}
}

// Both requests must observe a missing report before either can finish the download.
type simultaneousDownloads struct {
	started chan struct{}
}

func (d simultaneousDownloads) GetArtifact(ctx context.Context, _ string) ([]byte, error) {
	select {
	case d.started <- struct{}{}:
	case <-d.started:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	return []byte("work"), nil
}

func TestConcurrentAnalysis(t *testing.T) {
	db, err := sqlite.Open(filepath.Join(t.TempDir(), "analysis.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	service := usecase.NewService(sqlite.NewRepository(db), simultaneousDownloads{make(chan struct{})}, archive.ZIPReader{})
	input := usecase.AnalyzeSubmissionInput{
		SubmissionID: "s1", AssignmentID: "hw-2", ArtifactID: "a1", OriginalName: "work.txt",
	}
	results := make(chan usecase.AnalysisResult, 2)
	for range 2 {
		go func() {
			result, err := service.AnalyzeSubmission(ctx, input)
			if err != nil {
				t.Errorf("analysis: %v", err)
			}
			results <- result
		}()
	}
	a, b := <-results, <-results
	if a.Created == b.Created || !reflect.DeepEqual(a.Report, b.Report) {
		t.Fatalf("expected one creation and identical reports: %+v, %+v", a, b)
	}
	list, err := service.ListAssignmentReports(ctx, input.AssignmentID)
	if err != nil || len(list) != 1 || list[0].ID != a.Report.ID {
		t.Fatalf("unexpected stored reports: %+v, %v", list, err)
	}
}
