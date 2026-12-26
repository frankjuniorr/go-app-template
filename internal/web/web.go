// Package web serves the pages and the health check of the app.
package web

import (
	"embed"
	"html/template"
	"net/http"
)

//go:embed about.html
var files embed.FS

var about = template.Must(template.ParseFS(files, "about.html"))

// Handler returns the routes of the app; version is shown on the About page.
func Handler(version string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("ok\n"))
	})
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_ = about.Execute(w, map[string]string{"Version": version})
	})
	return mux
}
