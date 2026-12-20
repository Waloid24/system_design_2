package httpapi_test

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Waloid24/system_design_2/internal/store/adapter/filesystem"
	"github.com/Waloid24/system_design_2/internal/store/adapter/httpapi"
	"github.com/Waloid24/system_design_2/internal/store/adapter/sqlite"
	"github.com/Waloid24/system_design_2/internal/store/usecase"
)

func router(t *testing.T, limit int64) http.Handler {
	t.Helper()
	dir := t.TempDir()
	db, err := sqlite.Open(filepath.Join(dir, "store.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	storage, err := filesystem.NewStorage(filepath.Join(dir, "files"))
	if err != nil {
		t.Fatal(err)
	}
	return httpapi.NewRouter(usecase.NewService(sqlite.NewRepository(db), storage), limit)
}

func upload(t *testing.T, student string, contents ...string) *http.Request {
	t.Helper()
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	if err := form.WriteField("student_id", student); err != nil {
		t.Fatal(err)
	}
	if err := form.WriteField("assignment_id", "hw-2"); err != nil {
		t.Fatal(err)
	}
	for _, content := range contents {
		file, err := form.CreateFormFile("file", "work.zip")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := file.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := form.Close(); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/submissions", &body)
	req.Header.Set("Content-Type", form.FormDataContentType())
	return req
}

func request(t *testing.T, h http.Handler, req *http.Request, status int) *httptest.ResponseRecorder {
	t.Helper()
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != status {
		t.Fatalf("%s %s: got %d, want %d: %s", req.Method, req.URL, w.Code, status, w.Body)
	}
	return w
}

func TestSubmissionHTTP(t *testing.T) {
	h := router(t, 4)
	for _, content := range []string{"\x00abc", ""} {
		w := request(t, h, upload(t, "ivanov", content), http.StatusCreated)
		var details struct {
			Submission struct {
				ID         string `json:"id"`
				ArtifactID string `json:"artifact_id"`
			} `json:"submission"`
			Artifact struct {
				ID   string `json:"id"`
				Name string `json:"original_name"`
				Size int    `json:"size_bytes"`
			} `json:"artifact"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &details); err != nil {
			t.Fatal(err)
		}
		a := details.Artifact
		if a.ID == "" || a.ID != details.Submission.ArtifactID || a.Name != "work.zip" || a.Size != len(content) {
			t.Fatalf("unexpected metadata: %s", w.Body)
		}
		path := "/submissions/" + details.Submission.ID
		got := request(t, h, httptest.NewRequest("GET", path, nil), http.StatusOK)
		if w.Header().Get("Location") != path || got.Body.String() != w.Body.String() {
			t.Fatalf("submission lookup differs from creation: %s", got.Body)
		}
		file := request(t, h, httptest.NewRequest("GET", "/artifacts/"+a.ID, nil), http.StatusOK)
		if file.Body.String() != content || file.Header().Get("Content-Type") != "application/octet-stream" {
			t.Fatalf("unexpected download: %v %q", file.Header(), file.Body.Bytes())
		}
	}
	list := request(t, h, httptest.NewRequest("GET", "/assignments/hw-2/submissions", nil), http.StatusOK)
	var attempts []map[string]string
	if err := json.Unmarshal(list.Body.Bytes(), &attempts); err != nil || len(attempts) != 2 ||
		attempts[0]["student_id"] != "ivanov" || attempts[0]["assignment_id"] != "hw-2" {
		t.Fatalf("unexpected submissions: %s", list.Body)
	}
}

func TestRequestErrors(t *testing.T) {
	h := router(t, 4)
	for _, tc := range []struct {
		name string
		req  *http.Request
		want int
	}{
		{"missing file", upload(t, "ivanov"), 400},
		{"multiple files", upload(t, "ivanov", "a", "b"), 400},
		{"missing student", upload(t, "", "a"), 400},
		{"oversized file", upload(t, "ivanov", "12345"), 413},
		{"oversized request", upload(t, "ivanov", strings.Repeat("x", 70<<10)), 413},
		{"wrong media type", httptest.NewRequest("POST", "/submissions", nil), 415},
		{"unknown submission", httptest.NewRequest("GET", "/submissions/missing", nil), 404},
		{"unknown artifact", httptest.NewRequest("GET", "/artifacts/missing", nil), 404},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := request(t, h, tc.req, tc.want)
			var body struct {
				Error struct{ Code, Message string }
			}
			if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil || body.Error.Code == "" || body.Error.Message == "" {
				t.Fatalf("unexpected error response: %s", w.Body)
			}
		})
	}
	list := request(t, h, httptest.NewRequest("GET", "/assignments/hw-2/submissions", nil), http.StatusOK)
	if strings.TrimSpace(list.Body.String()) != "[]" {
		t.Fatalf("rejected uploads were registered: %s", list.Body)
	}
}
