package httpapi

import (
	"net/http"

	"github.com/Waloid24/system_design_2/api"
	"github.com/Waloid24/system_design_2/internal/platform/httpx"
	"github.com/Waloid24/system_design_2/internal/store/usecase"
)

func NewRouter(service *usecase.Service, maxFileSize int64) http.Handler {
	h := &handler{service: service, maxFileSize: maxFileSize}
	mux := http.NewServeMux()
	api.Register(mux, api.Store)
	mux.HandleFunc("POST /submissions", h.createSubmission)
	mux.HandleFunc("GET /submissions/{id}", h.getSubmission)
	mux.HandleFunc("GET /assignments/{id}/submissions", h.listSubmissions)
	mux.HandleFunc("GET /artifacts/{id}", h.getArtifact)
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	return httpx.WithRequestID(mux)
}
