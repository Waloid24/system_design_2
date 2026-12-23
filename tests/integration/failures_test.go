package integration_test

import (
	"bytes"
	"reflect"
	"testing"
)

func TestAnalysisRecovery(t *testing.T) {
	s := startSystem(t, t.TempDir())
	s.analysis.Close()
	saved := s.submit(t, "ivanov", "hw-2", "valid.zip", 503)
	path := submissions + "/" + saved.Submission.ID
	if saved.Error.Code != "ANALYSIS_UNAVAILABLE" || saved.Submission.ID == "" ||
		saved.Report.ID != "" || saved.RetryURL != path+"/analyze" {
		t.Fatalf("expected a saved submission with a retry URL: %+v", saved)
	}
	if data := s.get(t, "/api/v1/artifacts/"+saved.Submission.ArtifactID); !bytes.Equal(data, fixture(t, "valid.zip")) {
		t.Fatal("artifact unavailable during analysis outage")
	}
	s.request(t, "GET", summaryPath, nil, "", 503)
	restore(t, s.analysis)

	pending := decode[report](t, s.get(t, path+"/report"))
	if pending.SubmissionID != saved.Submission.ID || pending.Status != "NOT_ANALYZED" || pending.Success != nil {
		t.Fatalf("unexpected pending report: %+v", pending)
	}
	before := checkSummary(t, s, counts{Total: 1, NotAnalyzed: 1})
	if row := before.Submissions[0]; row.Status != "NOT_ANALYZED" || string(row.Success) != "null" {
		t.Fatalf("incorrect pending attempt: %+v", row)
	}

	retry := func() report {
		return decode[report](t, s.request(t, "POST", saved.RetryURL, nil, "", 200))
	}
	r := retry()
	if r.ID == "" || r.SubmissionID != saved.Submission.ID || r.Status != "PASSED" {
		t.Fatalf("unexpected retry result: %+v", r)
	}
	if again := retry(); !reflect.DeepEqual(r, again) {
		t.Fatalf("duplicate retry changed the report: %+v", again)
	}
	checkSummary(t, s, counts{Total: 1, Passed: 1})
	saved.Report = r
	verifyStored(t, s, saved, "valid.zip")
}

func TestStoreRecovery(t *testing.T) {
	s := startSystem(t, t.TempDir())
	saved := s.submit(t, "petrov", "hw-2", "valid.zip", 201)
	s.store.Close()
	failed := s.submit(t, "ivanov", "hw-2", "valid.zip", 503)
	if failed.Error.Code != "STORE_UNAVAILABLE" || failed.Submission.ID != "" || failed.RetryURL != "" {
		t.Fatalf("unexpected failure response: %+v", failed)
	}
	s.request(t, "GET", summaryPath, nil, "", 503)
	path := submissions + "/" + saved.Submission.ID + "/report"
	if got := decode[report](t, s.get(t, path)); !reflect.DeepEqual(got, saved.Report) {
		t.Fatalf("saved report unavailable during Store outage: %+v", got)
	}
	restore(t, s.store)
	checkSummary(t, s, counts{Total: 1, Passed: 1})
	s.submit(t, "ivanov", "hw-2", "valid.zip", 201)
	checkSummary(t, s, counts{Total: 2, Passed: 2})
}
