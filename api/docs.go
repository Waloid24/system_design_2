// Package api serves each service's OpenAPI contract and a local Swagger UI.
package api

import (
	_ "embed"
	"io"
	"net/http"

	swaggerfiles "github.com/swaggo/files/v2"
)

//go:embed gateway.yaml
var Gateway string

//go:embed store.yaml
var Store string

//go:embed analysis.yaml
var Analysis string

//go:embed swagger/index.html
var index string

func Register(mux *http.ServeMux, spec string) {
	mux.HandleFunc("GET /openapi.yaml", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/yaml; charset=utf-8")
		io.WriteString(w, spec)
	})
	mux.HandleFunc("GET /swagger/{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		io.WriteString(w, index)
	})
	assets := http.StripPrefix("/swagger/", http.FileServerFS(swaggerfiles.FS))
	mux.Handle("GET /swagger/swagger-ui.css", assets)
	mux.Handle("GET /swagger/swagger-ui-bundle.js", assets)
}
