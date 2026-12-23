package integration_test

import (
	"encoding/json"
	"strconv"
	"testing"
)

type counts struct {
	Total       int `json:"total"`
	Passed      int `json:"passed"`
	Failed      int `json:"failed"`
	NotAnalyzed int `json:"not_analyzed"`
}

type summaryResponse struct {
	AssignmentID string `json:"assignment_id"`
	Summary      counts `json:"summary"`
	Submissions  []struct {
		SubmissionID string          `json:"submission_id"`
		StudentID    string          `json:"student_id"`
		Status       string          `json:"status"`
		Success      json.RawMessage `json:"success"`
	} `json:"submissions"`
}

func checkSummary(t *testing.T, s *system, want counts) summaryResponse {
	t.Helper()
	got := decode[summaryResponse](t, s.get(t, summaryPath))
	if got.AssignmentID != "hw-2" || got.Summary != want || got.Submissions == nil || len(got.Submissions) != want.Total {
		t.Fatalf("got %+v, want counts %+v", got, want)
	}
	return got
}

func TestAssignmentSummary(t *testing.T) {
	s := startSystem(t, t.TempDir())
	checkSummary(t, s, counts{})
	first := s.submit(t, "ivanov", "hw-2", "empty.zip", 201)
	second := s.submit(t, "ivanov", "hw-2", "valid.zip", 201)
	third := s.submit(t, "petrov", "hw-2", "non-empty.txt", 201)
	s.submit(t, "petrov", "hw-1", "valid.zip", 201)

	got := checkSummary(t, s, counts{Total: 3, Passed: 2, Failed: 1})
	want := map[string]submissionResponse{
		first.Submission.ID:  first,
		second.Submission.ID: second,
		third.Submission.ID:  third,
	}
	for _, row := range got.Submissions {
		saved, ok := want[row.SubmissionID]
		if !ok || row.StudentID != saved.Submission.StudentID || row.Status != saved.Report.Status ||
			string(row.Success) != strconv.FormatBool(row.Status == "PASSED") {
			t.Fatalf("unexpected attempt: %+v", row)
		}
		delete(want, row.SubmissionID)
	}
}
