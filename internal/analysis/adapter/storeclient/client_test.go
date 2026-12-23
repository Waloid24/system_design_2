package storeclient_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Waloid24/system_design_2/internal/analysis/adapter/storeclient"
	"github.com/Waloid24/system_design_2/internal/analysis/usecase"
)

func TestGetArtifact(t *testing.T) {
	const binary = "application/octet-stream"
	for _, tc := range []struct {
		name        string
		status      int
		contentType string
		body        string
		wantErr     error
	}{
		{"at limit", 200, binary, "\x00abc", nil},
		{"empty", 200, binary, "", nil},
		{"too large", 200, binary, "12345", usecase.ErrStoreResponse},
		{"unexpected JSON", 200, "application/json", "{}", usecase.ErrStoreResponse},
		{"missing", 404, "application/json", "{}", usecase.ErrArtifactNotFound},
		{"unavailable", 503, "application/json", "{}", usecase.ErrStoreUnavailable},
		{"unexpected status", 500, "text/plain", "oops", usecase.ErrStoreResponse},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != "GET" || r.URL.Path != "/artifacts/art-1" {
					t.Errorf("unexpected request: %s %s", r.Method, r.URL)
				}
				w.Header().Set("Content-Type", tc.contentType)
				w.WriteHeader(tc.status)
				w.(http.Flusher).Flush() // Exercise the size limit without Content-Length.
				w.Write([]byte(tc.body))
			}))
			defer server.Close()
			client := storeclient.New(server.URL+"/", 4)
			data, err := client.GetArtifact(context.Background(), "art-1")
			if !errors.Is(err, tc.wantErr) || (err == nil && string(data) != tc.body) {
				t.Fatalf("got %q, %v; expected error %v", data, err, tc.wantErr)
			}
		})
	}
}

func TestRequestDeadlineAndUnavailableStore(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
	}))
	defer server.Close()
	client := storeclient.New(server.URL, 100)
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	if _, err := client.GetArtifact(ctx, "art-1"); !errors.Is(err, usecase.ErrStoreTimeout) {
		t.Fatalf("expected timeout, got %v", err)
	}
	server.Close()
	if _, err := client.GetArtifact(context.Background(), "art-1"); !errors.Is(err, usecase.ErrStoreUnavailable) {
		t.Fatalf("expected unavailable store, got %v", err)
	}
}
