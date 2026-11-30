package integration

import (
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
	"testing/fstest"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"personal-dashboard/internal/csrf"
	"personal-dashboard/internal/migrate"
	"personal-dashboard/internal/store"
	"personal-dashboard/internal/web"
	"personal-dashboard/internal/widget"
)

var errBadDatabase = errors.New("refusing to use a database whose name does not end in _test")

// Verifies: CORE-002, DATA-007
func TestMigrationsOnEmptyDatabase(t *testing.T) {
	pool := openPool(t, "")
	ctx := context.Background()
	resetAppSchema(t, pool)
	if err := migrate.Up(ctx, pool, migrate.Files()); err != nil {
		t.Fatal(err)
	}
	if err := migrate.Up(ctx, pool, migrate.Files()); err != nil {
		t.Fatal(err)
	}
	var count int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM widgets`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("widgets = %d", count)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM demo_initialization`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("demo initialization rows = %d", count)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM demo_batches`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("demo batches = %d", count)
	}
}

// Verifies: CORE-003
func TestMigrationFailureRollsBackAndChecksumIsStable(t *testing.T) {
	pool := openPool(t, "dashboard_migrate_test")
	ctx := context.Background()
	resetMigrateSchema(t, pool)

	bad := fstest.MapFS{
		"sql/001_sample.sql": {Data: []byte("CREATE TABLE sample (id integer PRIMARY KEY);\nINSERT INTO sample (id) VALUES ('no');\n")},
	}
	if err := migrate.Up(ctx, pool, bad); err == nil {
		t.Fatal("expected failing migration")
	}
	var recorded int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM schema_migrations`).Scan(&recorded); err != nil {
		t.Fatal(err)
	}
	if recorded != 0 {
		t.Fatalf("recorded %d failed migrations", recorded)
	}
	var sample *string
	if err := pool.QueryRow(ctx, `SELECT to_regclass('public.sample')`).Scan(&sample); err != nil {
		t.Fatal(err)
	}
	if sample != nil {
		t.Fatal("failed migration left a table behind")
	}

	resetMigrateSchema(t, pool)
	valid := fstest.MapFS{
		"sql/001_sample.sql": {Data: []byte("CREATE TABLE sample (id integer PRIMARY KEY);\n")},
	}
	if err := migrate.Up(ctx, pool, valid); err != nil {
		t.Fatal(err)
	}
	if err := migrate.Up(ctx, pool, valid); err != nil {
		t.Fatal(err)
	}
	changed := fstest.MapFS{
		"sql/001_sample.sql": {Data: []byte("CREATE TABLE sample (id integer PRIMARY KEY, extra text);\n")},
	}
	if err := migrate.Up(ctx, pool, changed); err == nil {
		t.Fatal("expected checksum mismatch")
	}
}

// Verifies: DATA-001
func TestPersistenceSurvivesReconnect(t *testing.T) {
	pool := openPool(t, "")
	ctx := context.Background()
	if err := migrate.Up(ctx, pool, migrate.Files()); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `TRUNCATE widgets`); err != nil {
		t.Fatal(err)
	}
	widgets := store.NewPostgres(pool)
	injection := `'); DROP TABLE widgets; --`
	first, err := widgets.Create(ctx, widget.Instance{
		Type: "burndown", Title: injection, Data: []byte(`{"unit":"USD","marker":"alpha"}`),
	})
	if err != nil {
		t.Fatal(err)
	}
	second, err := widgets.Create(ctx, widget.Instance{
		Type: "burndown", Title: "Beta", Data: []byte(`{"unit":"USD","marker":"beta"}`),
	})
	if err != nil {
		t.Fatal(err)
	}
	updated, err := widgets.Update(ctx, widget.Instance{
		ID: first.ID, Type: first.Type, Title: "Alpha", Data: []byte(`{"unit":"USD","marker":"alpha revised"}`),
	})
	if err != nil {
		t.Fatal(err)
	}
	if !updated.CreatedAt.Equal(first.CreatedAt) {
		t.Fatalf("created_at changed from %s to %s", first.CreatedAt, updated.CreatedAt)
	}
	if updated.UpdatedAt.Before(first.UpdatedAt) {
		t.Fatal("updated_at moved backwards")
	}
	untouched, err := widgets.Get(ctx, second.ID)
	if err != nil {
		t.Fatal(err)
	}
	if untouched.Title != "Beta" {
		t.Fatalf("second title = %q", untouched.Title)
	}

	again := store.NewPostgres(reopen(t, pool))
	got, err := again.Get(ctx, first.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != "Alpha" {
		t.Fatalf("reconnected title = %q", got.Title)
	}
	if !strings.Contains(string(got.Data), "alpha revised") {
		t.Fatalf("data = %s", got.Data)
	}
	items, err := again.List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 || items[0].ID != first.ID {
		t.Fatalf("list = %+v", items)
	}
	var count int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM widgets`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 2 {
		t.Fatalf("table damaged, count = %d", count)
	}
	if err := again.Delete(ctx, second.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := again.Get(ctx, second.ID); err != store.ErrNotFound {
		t.Fatalf("get after delete = %v", err)
	}
}

func TestHTTPRoundTripAgainstPostgres(t *testing.T) {
	pool := openPool(t, "")
	ctx := context.Background()
	if err := migrate.Up(ctx, pool, migrate.Files()); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `TRUNCATE widgets`); err != nil {
		t.Fatal(err)
	}
	handler := (&web.Handler{
		Store: store.NewPostgres(pool),
		Ping:  pool.Ping,
		CSRF:  csrf.New(false),
		Log:   slog.New(slog.NewTextHandler(io.Discard, nil)),
	}).Routes()

	page := httptest.NewRecorder()
	handler.ServeHTTP(page, httptest.NewRequest(http.MethodGet, "/", nil))
	if page.Code != http.StatusOK || !strings.Contains(page.Body.String(), "Your dashboard is ready") {
		t.Fatalf("empty = %d %s", page.Code, page.Body.String())
	}
	var cookie *http.Cookie
	for _, candidate := range page.Result().Cookies() {
		if candidate.Name == csrf.CookieName {
			cookie = candidate
		}
	}
	if cookie == nil {
		t.Fatal("missing csrf cookie")
	}
	token := csrfValue(page.Body.String())
	if token == "" {
		t.Fatal("missing csrf token")
	}
	form := url.Values{"type": {"burndown"}, "title": {"Persisted"}, "unit": {"USD"}, "scale": {"2"}, "start_amount": {"10"}, "start_date": {"2026-01-01"}, "target_amount": {"0"}, "_csrf": {token}}
	req := httptest.NewRequest(http.MethodPost, "/widgets", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.AddCookie(cookie)
	created := httptest.NewRecorder()
	handler.ServeHTTP(created, req)
	if created.Code != http.StatusSeeOther {
		t.Fatalf("create = %d %s", created.Code, created.Body.String())
	}
	items, err := store.NewPostgres(pool).List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].Title != "Persisted" {
		t.Fatalf("stored = %+v", items)
	}
}

func csrfValue(body string) string {
	const marker = `name="csrf-token" content="`
	start := strings.Index(body, marker)
	if start < 0 {
		return ""
	}
	rest := body[start+len(marker):]
	end := strings.Index(rest, `"`)
	if end < 0 {
		return ""
	}
	return rest[:end]
}

// Verifies: TEST-001
func TestRejectsNonTestDatabaseName(t *testing.T) {
	err := ensureDatabase(context.Background(), "postgres://dashboard:dashboard@postgres/dashboard")
	if !errors.Is(err, errBadDatabase) {
		t.Fatalf("err = %v", err)
	}
}

func openPool(t *testing.T, name string) *pgxpool.Pool {
	t.Helper()
	raw := os.Getenv("DATABASE_URL")
	if raw == "" {
		t.Skip("DATABASE_URL not set; skipping postgres integration test")
	}
	if name != "" {
		var err error
		raw, err = withDatabase(raw, name)
		if err != nil {
			t.Fatal(err)
		}
	}
	if err := ensureDatabase(t.Context(), raw); err != nil {
		t.Fatal(err)
	}
	pool, err := pgxpool.New(t.Context(), raw)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func reopen(t *testing.T, pool *pgxpool.Pool) *pgxpool.Pool {
	t.Helper()
	next, err := pgxpool.New(t.Context(), pool.Config().ConnString())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(next.Close)
	return next
}

func withDatabase(raw, name string) (string, error) {
	parsed, err := url.Parse(raw)
	if err != nil {
		return "", err
	}
	parsed.Path = "/" + name
	return parsed.String(), nil
}

var dbName = regexp.MustCompile(`^[a-z0-9_]+$`)

// ensureDatabase refuses any database whose name does not end in _test.
// Implements: TEST-001
// Spec: docs/testing.md
func ensureDatabase(ctx context.Context, raw string) error {
	parsed, err := url.Parse(raw)
	if err != nil {
		return err
	}
	name := strings.TrimPrefix(parsed.Path, "/")
	if !dbName.MatchString(name) || !strings.HasSuffix(name, "_test") {
		return errBadDatabase
	}
	admin := *parsed
	admin.Path = "/postgres"
	conn, err := pgx.Connect(ctx, admin.String())
	if err != nil {
		return err
	}
	defer conn.Close(ctx)
	var exists bool
	if err := conn.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM pg_database WHERE datname = $1)`, name).Scan(&exists); err != nil {
		return err
	}
	if exists {
		return nil
	}
	_, err = conn.Exec(ctx, `CREATE DATABASE `+pgx.Identifier{name}.Sanitize())
	if err != nil && !migrate.IsDuplicateDatabase(err) {
		return err
	}
	return nil
}

func resetAppSchema(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	for _, stmt := range []string{
		`DROP TABLE IF EXISTS widgets`,
		`DROP TABLE IF EXISTS demo_initialization`,
		`DROP TABLE IF EXISTS demo_batches`,
		`DROP TABLE IF EXISTS schema_migrations`,
	} {
		if _, err := pool.Exec(t.Context(), stmt); err != nil {
			t.Fatal(err)
		}
	}
}

func resetMigrateSchema(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	for _, stmt := range []string{
		`DROP TABLE IF EXISTS sample`,
		`DROP TABLE IF EXISTS schema_migrations`,
	} {
		if _, err := pool.Exec(t.Context(), stmt); err != nil {
			t.Fatal(err)
		}
	}
}
