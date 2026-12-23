package httpapi_test

import (
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/Waloid24/system_design_2/internal/gateway/adapter/client"
	"github.com/Waloid24/system_design_2/internal/gateway/adapter/httpapi"
	"github.com/Waloid24/system_design_2/internal/gateway/usecase"
)

const (
	details = `{"submission":{"id":"s1","student_id":"ivanov","assignment_id":"hw-2","artifact_id":"a1","submitted_at":"2026-01-01T10:00:00Z"},
		"artifact":{"id":"a1","original_name":"work.zip","size_bytes":4}}`
	report = `{"id":"r1","submission_id":"s1","assignment_id":"hw-2","status":"FAILED","success":false,
		"checks":[{"name":"valid_archive","passed":false,"message":"invalid"}],"analyzed_at":"2026-01-01T10:00:01Z"}`
)

func router(t *testing.T, store, analysis http.HandlerFunc) http.Handler {
	t.Helper()
	s := httptest.NewServer(store)
	t.Cleanup(s.Close)
	a := httptest.NewServer(analysis)
	t.Cleanup(a.Close)
	return httpapi.NewRouter(usecase.NewService(client.NewStore(s.URL, 4), client.NewAnalysis(a.URL)), 4)
}

func upload(t *testing.T, content string) *http.Request {
	t.Helper()
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	form.WriteField("student_id", "ivanov")
	form.WriteField("assignment_id", "hw-2")
	part, err := form.CreateFormFile("file", "work.zip")
	if err != nil {
		t.Fatal(err)
	}
	io.WriteString(part, content)
	form.Close()
	req := httptest.NewRequest("POST", "/api/v1/submissions", &body)
	req.Header.Set("Content-Type", form.FormDataContentType())
	req.Header.Set("X-Request-ID", "trace-1")
	return req
}

func respond(w http.ResponseWriter, status int, body string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	io.WriteString(w, body)
}

func request(t *testing.T, h http.Handler, req *http.Request, status int) *httptest.ResponseRecorder {
	t.Helper()
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != status || w.Header().Get("X-Request-ID") == "" {
		t.Fatalf("%s %s: got %d %s, expected %d and request ID", req.Method, req.URL, w.Code, w.Body, status)
	}
	return w
}

func TestSubmissionWorkflow(t *testing.T) {
	var saved atomic.Bool
	h := router(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.Path != "/submissions" || r.Header.Get("X-Request-ID") != "trace-1" {
			t.Errorf("unexpected Store request: %s %s %v", r.Method, r.URL, r.Header)
		}
		file, header, err := r.FormFile("file")
		if err != nil {
			t.Error(err)
			return
		}
		defer file.Close()
		data, err := io.ReadAll(file)
		if err != nil || string(data) != "work" || header.Filename != "work.zip" ||
			r.PostForm.Get("student_id") != "ivanov" || r.PostForm.Get("assignment_id") != "hw-2" {
			t.Errorf("incorrect multipart payload: %v, %q, %v", r.PostForm, data, err)
		}
		saved.Store(true)
		respond(w, 201, details)
	}, func(w http.ResponseWriter, r *http.Request) {
		var body map[string]string
		if !saved.Load() || r.Method != "PUT" || r.URL.Path != "/reports/s1" || r.Header.Get("X-Request-ID") != "trace-1" ||
			json.NewDecoder(r.Body).Decode(&body) != nil || body["artifact_id"] != "a1" ||
			body["original_name"] != "work.zip" || body["assignment_id"] != "hw-2" {
			t.Errorf("unexpected Analysis request: %s %s %v", r.Method, r.URL, body)
		}
		respond(w, 201, report)
	})
	w := request(t, h, upload(t, "work"), 201)
	var result struct {
		Submission struct{ ID string }
		Report     struct{ ID, Status string }
	}
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil || result.Submission.ID != "s1" ||
		result.Report.ID != "r1" || result.Report.Status != "FAILED" || w.Header().Get("Location") != "/api/v1/submissions/s1" {
		t.Fatalf("unexpected response: %s", w.Body)
	}
}

func TestAnalysisFailureAndRetry(t *testing.T) {
	var uploads, checks atomic.Int32
	h := router(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			uploads.Add(1)
			respond(w, 201, details)
			return
		}
		if r.URL.Path != "/submissions/s1" {
			t.Errorf("unexpected lookup: %s", r.URL)
		}
		respond(w, 200, details)
	}, func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "GET" {
			respond(w, 404, `{"error":{"code":"REPORT_NOT_FOUND"}}`)
		} else if checks.Add(1) == 1 {
			respond(w, 503, `{}`)
		} else {
			respond(w, 201, report)
		}
	})
	w := request(t, h, upload(t, "work"), 503)
	var failure struct {
		Submission struct{ ID string }
		RetryURL   string `json:"retry_url"`
		Error      struct{ Code string }
	}
	if err := json.Unmarshal(w.Body.Bytes(), &failure); err != nil || failure.Submission.ID != "s1" ||
		failure.Error.Code != "ANALYSIS_UNAVAILABLE" || failure.RetryURL != "/api/v1/submissions/s1/analyze" {
		t.Fatalf("missing recovery details: %s", w.Body)
	}
	w = request(t, h, httptest.NewRequest("GET", "/api/v1/submissions/s1/report", nil), 200)
	if !bytes.Contains(w.Body.Bytes(), []byte(`"status":"NOT_ANALYZED"`)) || !bytes.Contains(w.Body.Bytes(), []byte(`"success":null`)) {
		t.Fatalf("unexpected pending status: %s", w.Body)
	}
	request(t, h, httptest.NewRequest("POST", failure.RetryURL, nil), 200)
	if uploads.Load() != 1 || checks.Load() != 2 {
		t.Fatalf("uploads=%d checks=%d", uploads.Load(), checks.Load())
	}
}

func TestRejectedSubmissionSkipsAnalysis(t *testing.T) {
	var calls atomic.Int32
	h := router(t, func(w http.ResponseWriter, r *http.Request) {
		switch calls.Add(1) {
		case 1:
			respond(w, 503, `{}`)
		case 2:
			respond(w, 504, `{}`)
		default:
			respond(w, 201, `{"submission":{}}`)
		}
	}, func(http.ResponseWriter, *http.Request) { t.Error("analysis called without a saved submission") })
	request(t, h, upload(t, "12345"), 413)
	request(t, h, upload(t, "work"), 503)
	request(t, h, upload(t, "work"), 504)
	request(t, h, upload(t, "work"), 502)
	if calls.Load() != 3 {
		t.Fatalf("unexpected uploads: %d", calls.Load())
	}
}
