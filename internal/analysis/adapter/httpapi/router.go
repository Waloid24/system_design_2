package httpapi

import (
	"net/http"

	"github.com/Waloid24/system_design_2/api"
	"github.com/Waloid24/system_design_2/internal/analysis/usecase"
	"github.com/Waloid24/system_design_2/internal/platform/httpx"
)

func NewRouter(service *usecase.Service) http.Handler {
	h := &handler{service: service}
	mux := http.NewServeMux()
	api.Register(mux, api.Analysis)
	mux.HandleFunc("PUT /reports/{submission_id}", h.analyze)
	mux.HandleFunc("GET /reports/{submission_id}", h.getReport)
	mux.HandleFunc("GET /assignments/{id}/reports", h.listReports)
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	return httpx.WithRequestID(mux)
}
