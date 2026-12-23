package integration_test

import (
	"bytes"
	"reflect"
	"testing"
)

type submission struct {
	ID           string `json:"id"`
	StudentID    string `json:"student_id"`
	AssignmentID string `json:"assignment_id"`
	ArtifactID   string `json:"artifact_id"`
}

type report struct {
	ID           string `json:"id"`
	SubmissionID string `json:"submission_id"`
	AssignmentID string `json:"assignment_id"`
	Status       string `json:"status"`
	Success      *bool  `json:"success"`
	Checks       []struct {
		Name   string `json:"name"`
		Passed bool   `json:"passed"`
	} `json:"checks"`
}

type submissionResponse struct {
	Submission submission `json:"submission"`
	Report     report     `json:"report"`
	RetryURL   string     `json:"retry_url"`
	Error      struct {
		Code string `json:"code"`
	} `json:"error"`
}

func TestSubmissionWorkflow(t *testing.T) {
	s := startSystem(t, t.TempDir())
	for _, tc := range []struct {
		file, status, lastCheck string
	}{
		{"valid.zip", "PASSED", "non_empty_content"},
		{"empty.zip", "FAILED", "non_empty_content"},
		{"empty-files.zip", "FAILED", "non_empty_content"},
		{"corrupted.zip", "FAILED", "valid_archive"},
		{"non-empty.txt", "PASSED", "non_empty"},
		{"empty.txt", "FAILED", "non_empty"},
	} {
		t.Run(tc.file, func(t *testing.T) {
			got := s.submit(t, "ivanov", "hw-2", tc.file, 201)
			sub, r := got.Submission, got.Report
			if sub.ID == "" || sub.ArtifactID == "" || sub.StudentID != "ivanov" || sub.AssignmentID != "hw-2" {
				t.Fatalf("unexpected submission: %+v", sub)
			}
			if r.ID == "" || r.SubmissionID != sub.ID || r.AssignmentID != sub.AssignmentID ||
				r.Status != tc.status || r.Success == nil || *r.Success != (tc.status == "PASSED") || len(r.Checks) == 0 {
				t.Fatalf("unexpected report: %+v", r)
			}
			if last := r.Checks[len(r.Checks)-1]; last.Name != tc.lastCheck || last.Passed != *r.Success {
				t.Fatalf("unexpected checks: %+v", r.Checks)
			}
			verifyStored(t, s, got, tc.file)
		})
	}
}

func verifyStored(t *testing.T, s *system, saved submissionResponse, name string) {
	t.Helper()
	path := submissions + "/" + saved.Submission.ID
	type submissionDetails struct {
		Submission submission `json:"submission"`
		Artifact   struct {
			ID   string `json:"id"`
			Name string `json:"original_name"`
			Size int    `json:"size_bytes"`
		} `json:"artifact"`
	}
	expected := fixture(t, name)
	details := decode[submissionDetails](t, s.get(t, path))
	if details.Submission != saved.Submission || details.Artifact.ID != saved.Submission.ArtifactID ||
		details.Artifact.Name != name || details.Artifact.Size != len(expected) {
		t.Fatalf("incorrect submission details: %+v", details)
	}
	if data := s.get(t, "/api/v1/artifacts/"+details.Artifact.ID); !bytes.Equal(data, expected) {
		t.Fatalf("download differs from %s", name)
	}
	if r := decode[report](t, s.get(t, path+"/report")); !reflect.DeepEqual(r, saved.Report) {
		t.Fatalf("stored report differs: %+v", r)
	}
}

func TestPersistenceAfterRestart(t *testing.T) {
	dir := t.TempDir()
	s := startSystem(t, dir)
	saved := s.submit(t, "ivanov", "hw-2", "valid.zip", 201)
	s.close()
	verifyStored(t, startSystem(t, dir), saved, "valid.zip")
}
