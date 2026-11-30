package web

import (
	"embed"
	"net/http"
	"strings"
)

//go:embed staticfiles/app.css staticfiles/htmx.min.js
var staticFiles embed.FS

//go:embed brand
var brandFiles embed.FS

var brandTypes = map[string]string{
	"icons/app-icon-192.png":     "image/png",
	"icons/app-icon-512.png":     "image/png",
	"icons/app-icon.svg":         "image/svg+xml",
	"icons/apple-touch-icon.png": "image/png",
	"icons/favicon-16.png":       "image/png",
	"icons/favicon-32.png":       "image/png",
	"icons/favicon.ico":          "image/x-icon",
	"icons/favicon.svg":          "image/svg+xml",
	"icons/logo-mark.svg":        "image/svg+xml",
	"site.webmanifest":           "application/manifest+json",
}

// staticCSS serves the compiled stylesheet.
// Implements: CORE-015
// Spec: docs/specs/0001-dashboard-foundation.md
func (h *Handler) staticCSS(w http.ResponseWriter, r *http.Request) {
	h.staticFile(w, r, "staticfiles/app.css", "text/css; charset=utf-8")
}

// staticHTMX serves the same-origin HTMX script.
// Implements: CORE-015
// Spec: docs/specs/0001-dashboard-foundation.md
func (h *Handler) staticHTMX(w http.ResponseWriter, r *http.Request) {
	h.staticFile(w, r, "staticfiles/htmx.min.js", "text/javascript; charset=utf-8")
}

// brand serves one supplied brand file. The name must be in brandTypes.
// Implements: UI-014, CORE-015
// Spec: docs/specs/dashboard-design.md
func (h *Handler) brand(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, "/static/brand/")
	if r.URL.Path == "/favicon.ico" {
		name = "icons/favicon.ico"
	}
	contentType, ok := brandTypes[name]
	if !ok || strings.Contains(name, "..") {
		h.pageNotFound(w, r)
		return
	}
	body, err := brandFiles.ReadFile("brand/" + name)
	if err != nil {
		h.pageNotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Cache-Control", "no-cache")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(body)
}

func (h *Handler) staticFile(w http.ResponseWriter, r *http.Request, name string, contentType string) {
	body, err := staticFiles.ReadFile(name)
	if err != nil {
		h.pageNotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Cache-Control", "no-cache")
	_, _ = w.Write(body)
}
