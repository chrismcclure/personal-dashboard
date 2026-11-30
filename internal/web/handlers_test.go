package web

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"personal-dashboard/internal/csrf"
	"personal-dashboard/internal/store"
	"personal-dashboard/internal/widget"
)

// Verifies: UI-015, UI-002
func TestEmptyDashboard(t *testing.T) {
	_, handler := newApp(t, store.NewMemory())
	session := startSession(t, handler)
	page := session.get(t, "/")
	if page.Code != http.StatusOK {
		t.Fatalf("status = %d", page.Code)
	}
	body := page.Body.String()
	for _, text := range []string{
		`<title>Eventually™</title>`,
		`class="pd-wordmark"`,
		`class="pd-tm"`,
		"Eventually",
		"™",
		"Tracking things until they actually happen.",
		"Your dashboard is ready",
		"Widgets track the things you care about.",
		"Add your first widget",
		"+ Add widget",
	} {
		if !strings.Contains(body, text) {
			t.Fatalf("missing %q", text)
		}
	}
	if strings.Contains(body, "My dashboard") || strings.Contains(body, "A little progress") {
		t.Fatal("old product name is still on the homepage")
	}
	added := session.get(t, "/widgets/new")
	if !strings.Contains(added.Body.String(), "<title>Add widget | Eventually™</title>") {
		t.Fatal("add page document title")
	}
}

// Verifies: CORE-005, CORE-007, UI-002, UI-006, UI-007, BD-011, BD-012, DATA-004, WIDGET-004
func TestNoteLifecycle(t *testing.T) {
	mem := store.NewMemory()
	var logs bytes.Buffer
	handler := newAppWithLog(t, mem, &logs)
	session := startSession(t, handler)

	created := session.post(t, "/widgets", burndownForm("  Alpha  ", "100.00"))
	if created.Code != http.StatusSeeOther {
		t.Fatalf("create status = %d body = %s", created.Code, created.Body.String())
	}
	detail := session.follow(t, created)
	detailBody := detail.Body.String()
	for _, text := range []string{"Alpha", "Projected remaining", "Projections include principal reductions only and exclude interest, escrow, fees, and other balance changes.", "Back to dashboard"} {
		if !strings.Contains(detailBody, text) {
			t.Fatalf("detail missing %q\n%s", text, detailBody)
		}
	}
	if strings.Contains(detailBody, "  Alpha  ") {
		t.Fatal("title was not trimmed")
	}
	if strings.Contains(logs.String(), "Alpha") || strings.Contains(logs.String(), "line one") {
		t.Fatalf("log contains widget content: %s", logs.String())
	}

	dashboard := session.get(t, "/")
	dash := dashboard.Body.String()
	if !strings.Contains(dash, "Alpha") || !strings.Contains(dash, "Projected remaining") || !strings.Contains(dash, "Principal-only estimate") || strings.Contains(dash, "<button") || strings.Contains(dash, "exclude interest") {
		t.Fatalf("card missing summary or contains a nested control: %s", dash)
	}
	if strings.Count(dash, `href="/widgets/new"`) < 2 || !strings.Contains(dash, "Add a widget") {
		t.Fatal("missing an add-widget entry point")
	}
	if !strings.Contains(dash, `href="/widgets/`) {
		t.Fatal("card is not a link")
	}

	id := strings.TrimPrefix(created.Header().Get("Location"), "/widgets/")
	edit := session.get(t, "/widgets/"+id+"/edit")
	if !strings.Contains(edit.Body.String(), "100.00") {
		t.Fatalf("edit form missing amount: %s", edit.Body.String())
	}
	revised := burndownForm("Alpha revised", "80")
	revised.Del("type")
	updated := session.post(t, "/widgets/"+id, revised)
	updatedPage := session.follow(t, updated)
	if !strings.Contains(updatedPage.Body.String(), "Alpha revised") || !strings.Contains(updatedPage.Body.String(), "80.00") {
		t.Fatalf("updated page = %s", updatedPage.Body.String())
	}
	if strings.Contains(updatedPage.Body.String(), "100.00") {
		t.Fatal("old amount remained")
	}

	confirm := session.get(t, "/widgets/"+id+"/delete")
	if confirm.Code != http.StatusOK || !strings.Contains(confirm.Body.String(), "Delete this widget?") {
		t.Fatalf("confirm = %d %s", confirm.Code, confirm.Body.String())
	}
	if _, err := mem.Get(context.Background(), id); err != nil {
		t.Fatal("confirmation page deleted the widget")
	}
	rejected := session.post(t, "/widgets/"+id+"/delete", url.Values{"confirm": {"no"}})
	if rejected.Code != http.StatusBadRequest || !strings.Contains(rejected.Body.String(), "Confirm deletion to remove this widget.") {
		t.Fatalf("reject = %d %s", rejected.Code, rejected.Body.String())
	}
	if _, err := mem.Get(context.Background(), id); err != nil {
		t.Fatal("unconfirmed delete removed the widget")
	}
	removed := session.post(t, "/widgets/"+id+"/delete", url.Values{"confirm": {"yes"}})
	home := session.follow(t, removed)
	if !strings.Contains(home.Body.String(), "Your dashboard is ready") {
		t.Fatalf("home after delete = %s", home.Body.String())
	}
}

// Verifies: CORE-008
func TestMultipleNotesStayIndependent(t *testing.T) {
	_, handler := newApp(t, store.NewMemory())
	session := startSession(t, handler)
	first := session.create(t, "Alpha", "100")
	second := session.create(t, "Beta", "40")
	revised := burndownForm("Alpha revised", "80")
	revised.Del("type")
	session.post(t, first, revised)
	beta := session.get(t, second)
	if !strings.Contains(beta.Body.String(), "Beta") || !strings.Contains(beta.Body.String(), "40.00") {
		t.Fatalf("beta changed: %s", beta.Body.String())
	}
	if strings.Contains(beta.Body.String(), "Alpha revised") {
		t.Fatal("alpha content leaked into beta")
	}
}

// Verifies: CORE-005, BD-003
func TestInvalidInputDoesNotChangeData(t *testing.T) {
	mem := store.NewMemory()
	_, handler := newApp(t, mem)
	session := startSession(t, handler)
	rejected := session.post(t, "/widgets", burndownForm("  ", "10"))
	if rejected.Code != http.StatusUnprocessableEntity || !strings.Contains(rejected.Body.String(), "Enter a title.") {
		t.Fatalf("create = %d %s", rejected.Code, rejected.Body.String())
	}
	items, err := mem.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 0 {
		t.Fatalf("stored %d widgets", len(items))
	}

	location := session.create(t, "Alpha", "10")
	id := strings.TrimPrefix(location, "/widgets/")
	controlForm := burndownForm("bad\ntitle", "10")
	controlForm.Del("type")
	control := session.post(t, location, controlForm)
	if control.Code != http.StatusUnprocessableEntity || !strings.Contains(control.Body.String(), "Enter the title as plain text.") {
		t.Fatalf("edit = %d %s", control.Code, control.Body.String())
	}
	got, err := mem.Get(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != "Alpha" || !strings.Contains(string(got.Data), `"start_amount":"1000"`) {
		t.Fatalf("stored data changed: %+v", got)
	}
}

// Verifies: SEC-003, CORE-006
func TestEscapingAndNotFound(t *testing.T) {
	_, handler := newApp(t, store.NewMemory())
	session := startSession(t, handler)
	location := session.create(t, `<script>alert(1)</script>`, "10")
	page := session.get(t, location)
	body := page.Body.String()
	if strings.Contains(body, "<script>") || strings.Contains(body, "<b>") {
		t.Fatalf("raw html in response: %s", body)
	}
	if !strings.Contains(body, "&lt;script&gt;") {
		t.Fatalf("content was not escaped: %s", body)
	}

	missing := session.get(t, "/widgets/00000000-0000-4000-8000-000000000099")
	if missing.Code != http.StatusNotFound || !strings.Contains(missing.Body.String(), "Widget not found") {
		t.Fatalf("missing = %d %s", missing.Code, missing.Body.String())
	}
	malformed := session.get(t, "/widgets/not-an-id")
	if malformed.Code != http.StatusNotFound || !strings.Contains(malformed.Body.String(), "Widget not found") {
		t.Fatalf("malformed = %d %s", malformed.Code, malformed.Body.String())
	}
	unknown := session.get(t, "/missing")
	if unknown.Code != http.StatusNotFound || !strings.Contains(unknown.Body.String(), "Page not found") {
		t.Fatalf("unknown = %d %s", unknown.Code, unknown.Body.String())
	}
}

// Verifies: SEC-004, SEC-006
func TestCSRFAndSubmissionErrors(t *testing.T) {
	mem := store.NewMemory()
	_, handler := newApp(t, mem)
	session := startSession(t, handler)

	req := httptest.NewRequest(http.MethodPost, "/widgets", strings.NewReader(url.Values{
		"type": {"burndown"}, "title": {"Alpha"}, "_csrf": {"nope"},
	}.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), "The form expired. Reload the page and try again.") {
		t.Fatalf("csrf = %d %s", rec.Code, rec.Body.String())
	}

	wrong := session.post(t, "/widgets", url.Values{"type": {"burndown"}, "title": {"Alpha"}, "_csrf": {"not-the-token"}})
	if wrong.Code != http.StatusForbidden {
		t.Fatalf("wrong token = %d", wrong.Code)
	}
	items, err := mem.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 0 {
		t.Fatal("csrf failure stored a widget")
	}

	large := session.post(t, "/widgets", url.Values{"type": {"burndown"}, "title": {"Alpha"}, "unit": {strings.Repeat("a", 300*1024)}})
	if large.Code != http.StatusBadRequest || !strings.Contains(large.Body.String(), "The submission is too large.") {
		t.Fatalf("large = %d %s", large.Code, large.Body.String())
	}

	jsonReq := httptest.NewRequest(http.MethodPost, "/widgets", strings.NewReader(`{"title":"Alpha"}`))
	jsonReq.Header.Set("Content-Type", "application/json")
	jsonReq.AddCookie(session.cookie)
	jsonRec := httptest.NewRecorder()
	handler.ServeHTTP(jsonRec, jsonReq)
	if jsonRec.Code != http.StatusUnsupportedMediaType || !strings.Contains(jsonRec.Body.String(), "The form could not be read.") {
		t.Fatalf("json = %d %s", jsonRec.Code, jsonRec.Body.String())
	}
}

// Verifies: CORE-010
func TestHTMXValidationAndRedirect(t *testing.T) {
	_, handler := newApp(t, store.NewMemory())
	session := startSession(t, handler)
	form := burndownForm("", "10")
	form.Set("_csrf", session.token)
	req := httptest.NewRequest(http.MethodPost, "/widgets", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("HX-Request", "true")
	req.AddCookie(session.cookie)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "<!DOCTYPE html>") || !strings.Contains(rec.Body.String(), "Enter a title.") {
		t.Fatalf("partial = %s", rec.Body.String())
	}

	okForm := burndownForm("Alpha", "10")
	okForm.Set("_csrf", session.token)
	okReq := httptest.NewRequest(http.MethodPost, "/widgets", strings.NewReader(okForm.Encode()))
	okReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	okReq.Header.Set("HX-Request", "true")
	okReq.AddCookie(session.cookie)
	okRec := httptest.NewRecorder()
	handler.ServeHTTP(okRec, okReq)
	if okRec.Code != http.StatusNoContent || !strings.HasPrefix(okRec.Header().Get("HX-Redirect"), "/widgets/") {
		t.Fatalf("htmx create = %d %s", okRec.Code, okRec.Header().Get("HX-Redirect"))
	}
}

// Verifies: CORE-004, CORE-015, UI-014
func TestHealthAndStatic(t *testing.T) {
	handler := (&Handler{
		Store: store.NewMemory(),
		Ping:  func(context.Context) error { return nil },
		CSRF:  csrf.New(false),
		Log:   slog.New(slog.NewTextHandler(io.Discard, nil)),
	}).Routes()
	ok := httptest.NewRecorder()
	handler.ServeHTTP(ok, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if ok.Code != http.StatusOK || ok.Body.String() != "ok\n" {
		t.Fatalf("health = %d %q", ok.Code, ok.Body.String())
	}

	down := (&Handler{
		Store: store.NewMemory(),
		Ping:  func(context.Context) error { return errors.New("password=s3cret") },
		CSRF:  csrf.New(false),
		Log:   slog.New(slog.NewTextHandler(io.Discard, nil)),
	}).Routes()
	bad := httptest.NewRecorder()
	down.ServeHTTP(bad, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if bad.Code != http.StatusServiceUnavailable || bad.Body.String() != "unavailable\n" || strings.Contains(bad.Body.String(), "s3cret") {
		t.Fatalf("unhealthy = %d %q", bad.Code, bad.Body.String())
	}

	css := httptest.NewRecorder()
	handler.ServeHTTP(css, httptest.NewRequest(http.MethodGet, "/static/app.css", nil))
	if css.Code != http.StatusOK || !strings.Contains(css.Header().Get("Content-Type"), "text/css") || !strings.Contains(css.Body.String(), "user-text") {
		t.Fatalf("css = %d %s %q", css.Code, css.Header().Get("Content-Type"), css.Body.String()[:min(80, css.Body.Len())])
	}
	script := httptest.NewRecorder()
	handler.ServeHTTP(script, httptest.NewRequest(http.MethodGet, "/static/htmx.min.js", nil))
	if script.Code != http.StatusOK || !strings.Contains(script.Body.String(), "htmx") {
		t.Fatalf("htmx = %d", script.Code)
	}
	icon := httptest.NewRecorder()
	handler.ServeHTTP(icon, httptest.NewRequest(http.MethodGet, "/favicon.ico", nil))
	if icon.Code != http.StatusOK || icon.Header().Get("Location") != "" || !strings.Contains(icon.Header().Get("Content-Type"), "image/x-icon") || icon.Body.Len() < 16 {
		t.Fatalf("favicon = %d %s %d", icon.Code, icon.Header().Get("Content-Type"), icon.Body.Len())
	}
}

// Verifies: UI-014, UI-015, CORE-015
func TestBrandAssets(t *testing.T) {
	_, handler := newApp(t, store.NewMemory())
	session := startSession(t, handler)
	page := session.get(t, "/")
	body := page.Body.String()
	for _, text := range []string{
		`src="/static/brand/icons/logo-mark.svg"`,
		`alt=""`,
		`content="#0B1026"`,
		`href="/static/brand/icons/favicon.svg"`,
		`href="/favicon.ico"`,
		`href="/static/brand/icons/favicon-16.png"`,
		`href="/static/brand/icons/favicon-32.png"`,
		`href="/static/brand/icons/apple-touch-icon.png"`,
		`href="/static/brand/site.webmanifest"`,
	} {
		if !strings.Contains(body, text) {
			t.Fatalf("head missing %s", text)
		}
	}
	if strings.Contains(body, "serviceWorker") || strings.Contains(body, "service-worker") {
		t.Fatal("page claims a service worker")
	}

	manifest := session.get(t, "/static/brand/site.webmanifest")
	if manifest.Code != http.StatusOK || !strings.Contains(manifest.Header().Get("Content-Type"), "application/manifest+json") {
		t.Fatalf("manifest = %d %s", manifest.Code, manifest.Header().Get("Content-Type"))
	}
	if !strings.Contains(manifest.Body.String(), `"name": "Eventually™"`) || !strings.Contains(manifest.Body.String(), `"short_name": "Eventually"`) {
		t.Fatal("manifest name")
	}
	css, err := os.ReadFile("../../assets/app.css")
	if err != nil {
		t.Fatal(err)
	}
	sheet := string(css)
	for _, text := range []string{
		"--pd-blue: #3264ff",
		"@supports ((-webkit-background-clip: text) or (background-clip: text))",
		"color: var(--pd-text)",
		"var(--pd-pink)",
		"var(--pd-yellow)",
	} {
		if !strings.Contains(sheet, text) {
			t.Fatalf("stylesheet missing %s", text)
		}
	}
	wordmark := sheet[strings.Index(sheet, ".pd-wordmark"):strings.Index(sheet, ".pd-tm")]
	if strings.Contains(wordmark, "animation") {
		t.Fatal("wordmark gradient animates")
	}
	for _, path := range []string{"/static/brand/icons/app-icon-192.png", "/static/brand/icons/app-icon-512.png"} {
		if !strings.Contains(manifest.Body.String(), path) {
			t.Fatalf("manifest missing %s", path)
		}
		got := session.get(t, path)
		if got.Code != http.StatusOK || !strings.Contains(got.Header().Get("Content-Type"), "image/png") || got.Body.Len() < 16 {
			t.Fatalf("%s = %d %s %d", path, got.Code, got.Header().Get("Content-Type"), got.Body.Len())
		}
	}
	logo := session.get(t, "/static/brand/icons/logo-mark.svg")
	if logo.Code != http.StatusOK || !strings.Contains(logo.Header().Get("Content-Type"), "image/svg+xml") || !strings.Contains(logo.Body.String(), "#22D3EE") {
		t.Fatalf("logo = %d %s", logo.Code, logo.Header().Get("Content-Type"))
	}
	missing := session.get(t, "/static/brand/icons/not-a-file.png")
	if missing.Code != http.StatusNotFound {
		t.Fatalf("unknown brand file = %d", missing.Code)
	}
}

// Verifies: CORE-009, DATA-004
func TestServerErrorHidesDetails(t *testing.T) {
	handler := (&Handler{
		Store:       errorStore{},
		Ping:        func(context.Context) error { return nil },
		CSRF:        csrf.New(false),
		Log:         slog.New(slog.NewTextHandler(io.Discard, nil)),
		DatabaseURL: "postgres://dashboard:s3cret@postgres/dashboard",
	}).Routes()
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "s3cret") || strings.Contains(rec.Body.String(), "backend exploded") {
		t.Fatalf("error leaked: %s", rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "Something went wrong. Try again in a moment.") {
		t.Fatalf("body = %s", rec.Body.String())
	}
}

// Verifies: WIDGET-003
func TestUnavailableWidgetCanBeDeleted(t *testing.T) {
	mem := store.NewMemory()
	created, err := mem.Create(context.Background(), widget.Instance{
		Type:  "future",
		Title: "Future box",
		Data:  []byte(`{"n":1}`),
	})
	if err != nil {
		t.Fatal(err)
	}
	_, handler := newApp(t, mem)
	session := startSession(t, handler)
	page := session.get(t, "/")
	if !strings.Contains(page.Body.String(), "Future box") || !strings.Contains(page.Body.String(), "This widget type is not available in this version.") {
		t.Fatalf("dashboard = %s", page.Body.String())
	}
	if strings.Contains(page.Body.String(), `"n"`) {
		t.Fatal("raw data was rendered")
	}
	edit := session.get(t, "/widgets/"+created.ID+"/edit")
	if edit.Code != http.StatusBadRequest || !strings.Contains(edit.Body.String(), "This widget cannot be edited") {
		t.Fatalf("edit = %d %s", edit.Code, edit.Body.String())
	}
	removed := session.post(t, "/widgets/"+created.ID+"/delete", url.Values{"confirm": {"yes"}})
	if removed.Code != http.StatusSeeOther {
		t.Fatalf("delete = %d", removed.Code)
	}
}

// Verifies: WIDGET-001, WIDGET-002, WIDGET-004, BD-001, CORE-006
func TestChooserOffersNote(t *testing.T) {
	_, handler := newApp(t, store.NewMemory())
	session := startSession(t, handler)
	page := session.get(t, "/widgets/new")
	body := page.Body.String()
	for _, label := range []string{"Add Burndown", "Track a remaining amount", "Add Streak", "Add Countdown", "Add Decision Countdown", "Add Tally"} {
		if !strings.Contains(body, label) {
			t.Fatalf("chooser missing %q", label)
		}
	}
	if strings.Contains(body, "Add Note") {
		t.Fatalf("chooser = %s", page.Body.String())
	}
	missing := session.get(t, "/new/future")
	if missing.Code != http.StatusNotFound {
		t.Fatalf("unknown type = %d", missing.Code)
	}
}

type errorStore struct{}

func (errorStore) List(context.Context) ([]widget.Instance, error) {
	return nil, errors.New("backend exploded")
}
func (errorStore) Get(context.Context, string) (widget.Instance, error) {
	return widget.Instance{}, errors.New("backend exploded")
}
func (errorStore) Create(context.Context, widget.Instance) (widget.Instance, error) {
	return widget.Instance{}, errors.New("backend exploded")
}
func (errorStore) Update(context.Context, widget.Instance) (widget.Instance, error) {
	return widget.Instance{}, errors.New("backend exploded")
}
func (errorStore) Delete(context.Context, string) error {
	return errors.New("backend exploded")
}
func (errorStore) Amend(context.Context, string, func(widget.Instance) (widget.Instance, bool, error)) (widget.Instance, error) {
	return widget.Instance{}, errors.New("backend exploded")
}

func newApp(t *testing.T, st store.Store) (*Handler, http.Handler) {
	t.Helper()
	h := &Handler{
		Store: st,
		Ping:  func(context.Context) error { return nil },
		CSRF:  csrf.New(false),
		Log:   slog.New(slog.NewTextHandler(io.Discard, nil)),
		Now:   fixedNow,
	}
	return h, h.Routes()
}

func newAppWithLog(t *testing.T, st store.Store, dest *bytes.Buffer) http.Handler {
	t.Helper()
	h := &Handler{
		Store: st,
		Ping:  func(context.Context) error { return nil },
		CSRF:  csrf.New(false),
		Log:   slog.New(slog.NewTextHandler(dest, nil)),
		Now:   fixedNow,
	}
	return h.Routes()
}

type session struct {
	handler http.Handler
	cookie  *http.Cookie
	token   string
}

func startSession(t *testing.T, handler http.Handler) *session {
	t.Helper()
	s := &session{handler: handler}
	page := s.get(t, "/")
	if page.Code != http.StatusOK || s.token == "" || s.cookie == nil {
		t.Fatalf("session status=%d token=%q cookie=%v", page.Code, s.token, s.cookie)
	}
	return s
}

func (s *session) get(t *testing.T, path string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	if s.cookie != nil {
		req.AddCookie(s.cookie)
	}
	rec := httptest.NewRecorder()
	s.handler.ServeHTTP(rec, req)
	s.absorb(rec)
	return rec
}

func (s *session) post(t *testing.T, path string, form url.Values) *httptest.ResponseRecorder {
	t.Helper()
	if form == nil {
		form = url.Values{}
	}
	form = cloneValues(form)
	if form.Get("_csrf") == "" && s.token != "" {
		form.Set("_csrf", s.token)
	}
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if s.cookie != nil {
		req.AddCookie(s.cookie)
	}
	rec := httptest.NewRecorder()
	s.handler.ServeHTTP(rec, req)
	s.absorb(rec)
	return rec
}

func (s *session) follow(t *testing.T, rec *httptest.ResponseRecorder) *httptest.ResponseRecorder {
	t.Helper()
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	return s.get(t, rec.Header().Get("Location"))
}

func (s *session) create(t *testing.T, title, amount string) string {
	t.Helper()
	rec := s.post(t, "/widgets", burndownForm(title, amount))
	page := s.follow(t, rec)
	if page.Code != http.StatusOK || !strings.HasPrefix(rec.Header().Get("Location"), "/widgets/") {
		t.Fatalf("created page = %d %s", page.Code, page.Body.String())
	}
	return rec.Header().Get("Location")
}

func (s *session) absorb(rec *httptest.ResponseRecorder) {
	for _, cookie := range rec.Result().Cookies() {
		if cookie.Name == csrf.CookieName && cookie.Value != "" {
			s.cookie = cookie
		}
	}
	if token := csrfToken(rec.Body.String()); token != "" {
		s.token = token
	}
}

var tokenPatterns = []*regexp.Regexp{
	regexp.MustCompile(`name="csrf-token"[^>]*content="([^"]+)"`),
	regexp.MustCompile(`name="_csrf"[^>]*value="([^"]+)"`),
}

func csrfToken(body string) string {
	for _, pattern := range tokenPatterns {
		if match := pattern.FindStringSubmatch(body); len(match) == 2 {
			return match[1]
		}
	}
	return ""
}

func cloneValues(form url.Values) url.Values {
	out := url.Values{}
	for key, values := range form {
		out[key] = append([]string(nil), values...)
	}
	return out
}

func fixedNow() time.Time {
	return time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
}

func burndownForm(title, amount string) url.Values {
	return url.Values{
		"type": {"burndown"}, "title": {title}, "unit": {"USD"}, "scale": {"2"},
		"start_amount": {amount}, "start_date": {"2026-01-01"}, "target_amount": {"0"},
		"schedule_amount": {"10"}, "schedule_cadence": {"monthly"}, "schedule_first": {"2026-02-01"},
	}
}

// Verifies: UI-007, UI-008, UI-011, UI-012, BD-008, BD-011
func TestDashboardEdgeStates(t *testing.T) {
	_, handler := newApp(t, store.NewMemory())
	session := startSession(t, handler)
	openEnded := burndownForm("Open ended", "50")
	openEnded.Del("schedule_amount")
	openEnded.Del("schedule_cadence")
	openEnded.Del("schedule_first")
	page := session.follow(t, session.post(t, "/widgets", openEnded))
	if strings.Contains(page.Body.String(), "pd-spark-recorded") {
		t.Fatal("projected-only chart drew recorded history")
	}
	if !strings.Contains(page.Body.String(), "No estimate") || !strings.Contains(page.Body.String(), "No completion estimate") || strings.Contains(page.Body.String(), "0 days") {
		t.Fatalf("missing projection rendered as zero: %s", page.Body.String())
	}
	if strings.Contains(page.Body.String(), "Reading goal") || strings.Contains(page.Body.String(), "Midnight Spectrum") {
		t.Fatal("reference artwork content was hardcoded")
	}

	longTitle := strings.Repeat("A", 120)
	large := session.follow(t, session.post(t, "/widgets", burndownForm(longTitle, "9999999999999.99")))
	if !strings.Contains(large.Body.String(), longTitle) || !strings.Contains(large.Body.String(), "9,999,999,999,999.99") {
		t.Fatalf("long content missing: %s", large.Body.String())
	}

	reached := burndownForm("Done", "0")
	reached.Set("target_amount", "0")
	done := session.follow(t, session.post(t, "/widgets", reached))
	if !strings.Contains(done.Body.String(), "Target reached") {
		t.Fatalf("reached = %s", done.Body.String())
	}

	recordedStore := store.NewMemory()
	if _, err := recordedStore.Create(context.Background(), widget.Instance{
		Type:  "burndown",
		Title: "Reconciled",
		Data:  []byte(`{"unit":"USD","scale":2,"start_amount":"10000","start_date":"2026-01-01","target_amount":"0","schedules":[],"actuals":[],"observations":[{"id":"o1","date":"2026-03-01","amount":"8000"}]}`),
	}); err != nil {
		t.Fatal(err)
	}
	_, recordedHandler := newApp(t, recordedStore)
	recorded := startSession(t, recordedHandler).get(t, "/")
	body := recorded.Body.String()
	if !strings.Contains(body, "Recorded 1 Mar 2026") || !strings.Contains(body, "$80") || !strings.Contains(body, "pd-spark-recorded") {
		t.Fatalf("recorded balance missing: %s", body)
	}
	items, err := recordedStore.List(context.Background())
	if err != nil || len(items) != 1 {
		t.Fatal(err)
	}
	detail := startSession(t, recordedHandler).get(t, "/widgets/"+items[0].ID)
	detailBody := detail.Body.String()
	if !strings.Contains(detailBody, "Latest recorded balance") || !strings.Contains(detailBody, "80.00") {
		t.Fatalf("detail recorded balance missing: %s", detailBody)
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
