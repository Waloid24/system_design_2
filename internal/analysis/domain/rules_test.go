package domain_test

import (
	"testing"

	"github.com/Waloid24/system_design_2/internal/analysis/domain"
)

type stubReader struct {
	result domain.ArchiveResult
}

func (r stubReader) Inspect([]byte) domain.ArchiveResult {
	return r.result
}

func TestBuildReport(t *testing.T) {
	for _, tc := range []struct {
		name      string
		file      string
		content   string
		reader    domain.ArchiveReader
		wantCount int
		wantLast  string
		wantPass  bool
	}{
		{"empty file", "work.txt", "", nil, 1, "non_empty", false},
		{"empty upload", "work.zip", "", nil, 1, "non_empty", false},
		{"whitespace counts", "work", " ", nil, 1, "non_empty", true},
		{"other extension", "work.zip.txt", "x", nil, 1, "non_empty", true},
		{"invalid ZIP", "work.zip", "x", stubReader{domain.ArchiveInvalid}, 2, "valid_archive", false},
		{"over limit", "work.zip", "x", stubReader{domain.ArchiveLimitExceeded}, 2, "valid_archive", false},
		{"empty ZIP", "work.zip", "x", stubReader{domain.ArchiveEmpty}, 3, "non_empty_content", false},
		{"valid ZIP", "work.ZIP", "x", stubReader{domain.ArchiveNonEmpty}, 3, "non_empty_content", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			checks := domain.CheckFile(tc.file, []byte(tc.content), tc.reader)
			report := domain.NewBuildReport("sub-1", "hw-2", checks)
			if report.ID == "" || report.SubmissionID != "sub-1" || report.AssignmentID != "hw-2" || report.AnalyzedAt.IsZero() {
				t.Fatalf("missing report metadata: %+v", report)
			}
			wantStatus := domain.Failed
			if tc.wantPass {
				wantStatus = domain.Passed
			}
			if report.Status != wantStatus || report.Success != tc.wantPass || len(report.Checks) != tc.wantCount {
				t.Fatalf("unexpected report: %+v", report)
			}
			last := report.Checks[tc.wantCount-1]
			if last.Name != tc.wantLast || last.Passed != tc.wantPass || last.Message == "" {
				t.Fatalf("unexpected final check: %+v", last)
			}
		})
	}
}
