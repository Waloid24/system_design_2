package integration_test

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"io"
	"mime/multipart"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Waloid24/system_design_2/internal/analysis/adapter/archive"
	analysisapi "github.com/Waloid24/system_design_2/internal/analysis/adapter/httpapi"
	analysisdb "github.com/Waloid24/system_design_2/internal/analysis/adapter/sqlite"
	"github.com/Waloid24/system_design_2/internal/analysis/adapter/storeclient"
	analysis "github.com/Waloid24/system_design_2/internal/analysis/usecase"
	"github.com/Waloid24/system_design_2/internal/gateway/adapter/client"
	gatewayapi "github.com/Waloid24/system_design_2/internal/gateway/adapter/httpapi"
	gateway "github.com/Waloid24/system_design_2/internal/gateway/usecase"
	"github.com/Waloid24/system_design_2/internal/store/adapter/filesystem"
	storeapi "github.com/Waloid24/system_design_2/internal/store/adapter/httpapi"
	storedb "github.com/Waloid24/system_design_2/internal/store/adapter/sqlite"
	store "github.com/Waloid24/system_design_2/internal/store/usecase"
)

const (
	maxFileSize = 10 << 20
	submissions = "/api/v1/submissions"
	summaryPath = "/api/v1/assignments/hw-2/reports"
)

type system struct {
	store     *httptest.Server
	analysis  *httptest.Server
	gateway   *httptest.Server
	filesDB   *sql.DB
	reportsDB *sql.DB
}

func (s *system) close() {
	for _, server := range []*httptest.Server{s.gateway, s.analysis, s.store} {
		if server != nil {
			server.Close()
		}
	}
	for _, db := range []*sql.DB{s.reportsDB, s.filesDB} {
		if db != nil {
			db.Close()
		}
	}
	*s = system{}
}

func startSystem(t *testing.T, dir string) *system {
	t.Helper()
	filesDB, err := storedb.Open(filepath.Join(dir, "store.db"))
	if err != nil {
		t.Fatal(err)
	}
	s := &system{filesDB: filesDB}
	t.Cleanup(s.close)
	files, err := filesystem.NewStorage(filepath.Join(dir, "artifacts"))
	if err != nil {
		t.Fatal(err)
	}
	storing := store.NewService(storedb.NewRepository(filesDB), files)
	s.store = httptest.NewServer(storeapi.NewRouter(storing, maxFileSize))

	reportsDB, err := analysisdb.Open(filepath.Join(dir, "analysis.db"))
	if err != nil {
		t.Fatal(err)
	}
	s.reportsDB = reportsDB
	analyzer := analysis.NewService(analysisdb.NewRepository(reportsDB),
		storeclient.New(s.store.URL, maxFileSize), archive.ZIPReader{})
	s.analysis = httptest.NewServer(analysisapi.NewRouter(analyzer))

	gw := gateway.NewService(client.NewStore(s.store.URL, maxFileSize), client.NewAnalysis(s.analysis.URL))
	s.gateway = httptest.NewServer(gatewayapi.NewRouter(gw, maxFileSize))
	return s
}

// Restore the original address so the running gateway keeps its existing client.
func restore(t *testing.T, stopped *httptest.Server) {
	t.Helper()
	listener, err := net.Listen("tcp", stopped.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	server := &httptest.Server{Listener: listener, Config: &http.Server{Handler: stopped.Config.Handler}}
	server.Start()
	t.Cleanup(server.Close)
}

func fixture(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func (s *system) request(t *testing.T, method, path string, body io.Reader, contentType string, want int) []byte {
	t.Helper()
	req, err := http.NewRequest(method, s.gateway.URL+path, body)
	if err != nil {
		t.Fatal(err)
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	c := http.Client{Timeout: 10 * time.Second}
	resp, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != want {
		t.Fatalf("%s %s: got %d, want %d: %s", method, path, resp.StatusCode, want, data)
	}
	return data
}

func decode[T any](t *testing.T, data []byte) T {
	t.Helper()
	var result T
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("invalid response: %s: %v", data, err)
	}
	return result
}

func (s *system) submit(t *testing.T, student, assignment, name string, status int) submissionResponse {
	t.Helper()
	var buf bytes.Buffer
	form := multipart.NewWriter(&buf)
	if err := form.WriteField("student_id", student); err != nil {
		t.Fatal(err)
	}
	if err := form.WriteField("assignment_id", assignment); err != nil {
		t.Fatal(err)
	}
	file, err := form.CreateFormFile("file", name)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := file.Write(fixture(t, name)); err != nil {
		t.Fatal(err)
	}
	if err := form.Close(); err != nil {
		t.Fatal(err)
	}
	data := s.request(t, "POST", submissions, &buf, form.FormDataContentType(), status)
	return decode[submissionResponse](t, data)
}

func (s *system) get(t *testing.T, path string) []byte {
	t.Helper()
	return s.request(t, "GET", path, nil, "", http.StatusOK)
}
