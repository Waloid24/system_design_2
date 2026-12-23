package httpapi_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Waloid24/system_design_2/internal/analysis/adapter/archive"
	"github.com/Waloid24/system_design_2/internal/analysis/adapter/httpapi"
	"github.com/Waloid24/system_design_2/internal/analysis/adapter/sqlite"
	"github.com/Waloid24/system_design_2/internal/analysis/adapter/storeclient"
	"github.com/Waloid24/system_design_2/internal/analysis/usecase"
)

func router(t *testing.T, storeURL string) http.Handler {
	t.Helper()
	db, err := sqlite.Open(filepath.Join(t.TempDir(), "analysis.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	service := usecase.NewService(sqlite.NewRepository(db), storeclient.New(storeURL, 1024), archive.ZIPReader{})
	return httpapi.NewRouter(service)
}

func request(t *testing.T, h http.Handler, method, path, body string, status int) string {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != status || w.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("%s %s: got %d %s, want %d JSON", method, path, w.Code, w.Body, status)
	}
	return strings.TrimSpace(w.Body.String())
}

const payload = `{"assignment_id":"hw-2","artifact_id":"art-1","original_name":"work.txt"}`

func TestReportAPI(t *testing.T) {
	store := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Write([]byte("work"))
	}))
	defer store.Close()
	h := router(t, store.URL)
	path := "/reports/sub-1"
	first := request(t, h, "PUT", path, payload, 201)
	var report struct {
		ID           string                  `json:"id"`
		SubmissionID string                  `json:"submission_id"`
		AssignmentID string                  `json:"assignment_id"`
		Status       string                  `json:"status"`
		Success      bool                    `json:"success"`
		Checks       []struct{ Name string } `json:"checks"`
	}
	if err := json.Unmarshal([]byte(first), &report); err != nil || report.ID == "" ||
		report.SubmissionID != "sub-1" || report.AssignmentID != "hw-2" || report.Status != "PASSED" ||
		!report.Success || len(report.Checks) != 1 || report.Checks[0].Name != "non_empty" {
		t.Fatalf("unexpected report: %s", first)
	}
	store.Close()
	if got := request(t, h, "PUT", path, payload, 200); got != first {
		t.Fatalf("retry changed report: %s", got)
	}
	if got := request(t, h, "GET", path, "", 200); got != first {
		t.Fatalf("lookup changed report: %s", got)
	}
	if got := request(t, h, "GET", "/assignments/hw-2/reports", "", 200); got != "["+first+"]" {
		t.Fatalf("unexpected reports: %s", got)
	}
	request(t, h, "PUT", "/reports/sub-2", payload, 503)
	request(t, h, "GET", "/reports/sub-2", "", 404)
}

func TestInvalidRequestsAndStoreFailures(t *testing.T) {
	store := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/artifacts/missing":
			w.WriteHeader(404)
		case "/artifacts/timeout":
			w.WriteHeader(504)
		default:
			w.WriteHeader(500)
		}
	}))
	defer store.Close()
	h := router(t, store.URL)
	for _, tc := range []struct {
		body string
		want int
		code string
	}{
		{"", 415, "UNSUPPORTED_MEDIA_TYPE"},
		{"{", 400, "INVALID_JSON"},
		{"{}", 400, "INVALID_SUBMISSION"},
		{strings.Repeat("x", 65537), 413, "REQUEST_TOO_LARGE"},
		{strings.ReplaceAll(payload, "art-1", "missing"), 404, "ARTIFACT_NOT_FOUND"},
		{strings.ReplaceAll(payload, "art-1", "timeout"), 504, "STORE_TIMEOUT"},
		{payload, 502, "INVALID_STORE_RESPONSE"},
	} {
		got := request(t, h, "PUT", "/reports/sub-1", tc.body, tc.want)
		if !strings.Contains(got, `"code":"`+tc.code+`"`) {
			t.Fatalf("expected %s, got %s", tc.code, got)
		}
	}
	if got := request(t, h, "GET", "/assignments/hw-2/reports", "", 200); got != "[]" {
		t.Fatalf("unexpected reports after failed requests: %s", got)
	}
}
