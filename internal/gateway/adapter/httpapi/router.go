package httpapi

import (
	"context"
	"net/http"
	"time"

	"github.com/Waloid24/system_design_2/api"
	"github.com/Waloid24/system_design_2/internal/gateway/usecase"
	"github.com/Waloid24/system_design_2/internal/platform/httpx"
)

type handler struct {
	service     *usecase.Service
	maxFileSize int64
}

func NewRouter(service *usecase.Service, maxFileSize int64) http.Handler {
	h := &handler{service: service, maxFileSize: maxFileSize}
	mux := http.NewServeMux()
	api.Register(mux, api.Gateway)
	mux.HandleFunc("POST /api/v1/submissions", h.submit)
	mux.HandleFunc("GET /api/v1/submissions/{id}", h.submission)
	mux.HandleFunc("GET /api/v1/artifacts/{id}", h.download)
	mux.HandleFunc("GET /api/v1/submissions/{id}/report", h.report)
	mux.HandleFunc("POST /api/v1/submissions/{id}/analyze", h.retry)
	mux.HandleFunc("GET /api/v1/assignments/{id}/reports", h.summary)
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	return httpx.WithRequestID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
		defer cancel()
		mux.ServeHTTP(w, r.WithContext(ctx))
	}))
}
