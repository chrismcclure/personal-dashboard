package web

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"runtime/debug"
	"strings"
	"time"

	"github.com/a-h/templ"

	"personal-dashboard/internal/config"
	"personal-dashboard/internal/csrf"
	"personal-dashboard/internal/store"
	// Implements: WIDGET-001, WIDGET-002
	// Spec: docs/specs/architecture.md
	_ "personal-dashboard/internal/widget/burndown"
	_ "personal-dashboard/internal/widget/countdown"
	_ "personal-dashboard/internal/widget/decision"
	_ "personal-dashboard/internal/widget/streak"
	_ "personal-dashboard/internal/widget/tally"
	"personal-dashboard/ui"
)

const maxFormBytes = 256 * 1024

var (
	errTooLarge    = errors.New("too large")
	errBadForm     = errors.New("bad form")
	errUnsupported = errors.New("unsupported media type")
)

// Handler serves the dashboard.
type Handler struct {
	Store       store.Store
	Ping        func(context.Context) error
	CSRF        *csrf.Protector
	Log         *slog.Logger
	DatabaseURL string
	Location    *time.Location
	Now         func() time.Time
}

// Routes returns the application handler, including middleware.
func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", h.dashboard)
	mux.HandleFunc("GET /healthz", h.health)
	mux.HandleFunc("GET /favicon.ico", h.favicon)
	mux.HandleFunc("GET /static/app.css", h.staticCSS)
	mux.HandleFunc("GET /static/htmx.min.js", h.staticHTMX)
	mux.HandleFunc("GET /static/brand/{path...}", h.brand)
	mux.HandleFunc("GET /widgets/new", h.newWidget)
	mux.HandleFunc("GET /new/{type}", h.newWidgetForm)
	mux.HandleFunc("POST /widgets", h.createWidget)
	mux.HandleFunc("GET /widgets/{id}", h.detail)
	mux.HandleFunc("GET /widgets/{id}/edit", h.editForm)
	mux.HandleFunc("POST /widgets/{id}", h.updateWidget)
	mux.HandleFunc("GET /widgets/{id}/delete", h.deleteConfirm)
	mux.HandleFunc("POST /widgets/{id}/delete", h.deleteWidget)
	mux.HandleFunc("POST /widgets/{id}/act", h.act)
	mux.HandleFunc("GET /widgets/{id}/reset", h.resetForm)
	mux.HandleFunc("POST /widgets/{id}/reset", h.reset)
	mux.HandleFunc("/", h.pageNotFound)
	return h.recover(h.secure(h.logRequests(h.protect(mux))))
}

// render writes a templ component. User content stays escaped by templ.
// Implements: SEC-003
// Spec: docs/specs/architecture.md
func (h *Handler) render(w http.ResponseWriter, r *http.Request, status int, component templ.Component) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if err := component.Render(r.Context(), w); err != nil {
		h.logger().Error("render failed", "error", err.Error())
	}
}

// redirect sends the browser to the next page after a successful change.
// Implements: CORE-005, CORE-010
// Spec: docs/specs/0001-dashboard-foundation.md
func (h *Handler) redirect(w http.ResponseWriter, r *http.Request, path string) {
	if r.Header.Get("HX-Request") == "true" {
		w.Header().Set("HX-Redirect", path)
		w.WriteHeader(http.StatusNoContent)
		return
	}
	http.Redirect(w, r, path, http.StatusSeeOther)
}

// serverError shows the shared failure page without internal details.
// Implements: CORE-009
// Spec: docs/specs/0001-dashboard-foundation.md
func (h *Handler) serverError(w http.ResponseWriter, r *http.Request, err error) {
	h.logger().Error("request failed", "error", config.Redact(err, h.DatabaseURL))
	h.render(w, r, http.StatusInternalServerError, ui.ErrorPage(csrf.Token(r.Context()), "Something went wrong", "Something went wrong. Try again in a moment."))
}

// pageNotFound answers an unknown path.
// Implements: CORE-006
// Spec: docs/specs/0001-dashboard-foundation.md
func (h *Handler) pageNotFound(w http.ResponseWriter, r *http.Request) {
	h.render(w, r, http.StatusNotFound, ui.ErrorPage(csrf.Token(r.Context()), "Page not found", "Page not found."))
}

// widgetNotFound answers a missing or malformed widget id.
// Implements: CORE-006
// Spec: docs/specs/0001-dashboard-foundation.md
func (h *Handler) widgetNotFound(w http.ResponseWriter, r *http.Request) {
	h.render(w, r, http.StatusNotFound, ui.ErrorPage(csrf.Token(r.Context()), "Widget not found", "Widget not found."))
}

func (h *Handler) formProblem(w http.ResponseWriter, r *http.Request, err error) {
	status := http.StatusBadRequest
	message := "The form could not be read."
	if errors.Is(err, errTooLarge) {
		message = "The submission is too large."
	}
	if errors.Is(err, errUnsupported) {
		status = http.StatusUnsupportedMediaType
	}
	h.render(w, r, status, ui.ErrorPage(csrf.Token(r.Context()), "Form problem", message))
}

func (h *Handler) logger() *slog.Logger {
	if h.Log != nil {
		return h.Log
	}
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func (h *Handler) recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				h.logger().Error("request panic", "error", fmt.Sprint(rec), "stack", string(debug.Stack()))
				http.Error(w, "Something went wrong. Try again in a moment.", http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func (h *Handler) secure(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "same-origin")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src 'self'; style-src 'self'; script-src 'self'; base-uri 'self'; form-action 'self'; frame-ancestors 'none'")
		next.ServeHTTP(w, r)
	})
}

// logRequests records the method, path, status, and duration without widget content.
// Implements: DATA-004
// Spec: docs/specs/architecture.md
func (h *Handler) logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w}
		next.ServeHTTP(sw, r)
		if sw.status == 0 {
			sw.status = http.StatusOK
		}
		level := slog.LevelInfo
		if r.URL.Path == "/healthz" {
			level = slog.LevelDebug
		}
		h.logger().Log(r.Context(), level, "request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", sw.status,
			"duration", time.Since(start).String(),
		)
	})
}

// protect checks the double-submit CSRF token on state-changing requests.
// Implements: SEC-004
// Spec: docs/specs/architecture.md
func (h *Handler) protect(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/healthz" || strings.HasPrefix(r.URL.Path, "/static/") {
			next.ServeHTTP(w, r)
			return
		}
		token, ok := csrf.TokenFromRequest(r)
		if !ok {
			var err error
			token, err = csrf.NewToken()
			if err != nil {
				h.serverError(w, r, err)
				return
			}
		}
		if h.CSRF != nil {
			h.CSRF.SetCookie(w, token)
		}
		r = r.WithContext(csrf.WithToken(r.Context(), token))
		if r.Method == http.MethodGet || r.Method == http.MethodHead || r.Method == http.MethodOptions {
			next.ServeHTTP(w, r)
			return
		}
		if err := parseSubmission(r); err != nil {
			h.formProblem(w, r, err)
			return
		}
		if !csrf.Matches(token, r.Header.Get("X-CSRF-Token"), r.PostFormValue("_csrf")) {
			h.render(w, r, http.StatusForbidden, ui.ErrorPage(token, "Form expired", "The form expired. Reload the page and try again."))
			return
		}
		next.ServeHTTP(w, r)
	})
}

// parseSubmission enforces the form size and encoding limits.
// Implements: SEC-006
// Spec: docs/specs/architecture.md
func parseSubmission(r *http.Request) error {
	// A nil writer keeps MaxBytesReader from writing its own 413 response.
	r.Body = http.MaxBytesReader(nil, r.Body, maxFormBytes)
	media, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || media != "application/x-www-form-urlencoded" {
		return errUnsupported
	}
	if err := r.ParseForm(); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			return errTooLarge
		}
		return errBadForm
	}
	return nil
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (s *statusWriter) WriteHeader(code int) {
	if s.status == 0 {
		s.status = code
		s.ResponseWriter.WriteHeader(code)
	}
}

func (s *statusWriter) Write(b []byte) (int, error) {
	if s.status == 0 {
		s.status = http.StatusOK
	}
	return s.ResponseWriter.Write(b)
}
