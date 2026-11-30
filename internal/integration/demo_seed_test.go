package integration

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"personal-dashboard/internal/csrf"
	"personal-dashboard/internal/demo"
	"personal-dashboard/internal/migrate"
	"personal-dashboard/internal/store"
	"personal-dashboard/internal/web"
	"personal-dashboard/internal/widget"
	"personal-dashboard/internal/widget/burndown"
)

// Verifies: DATA-007, DATA-008, BD-011
func TestFreshDemoSeedIsIdempotentAndRenderable(t *testing.T) {
	pool := openPool(t, "")
	prepareEmptyApp(t, pool)
	start := burndown.Date{Year: 2026, Month: 1, Day: 31}
	if err := demo.Ensure(t.Context(), pool, true, start); err != nil {
		t.Fatal(err)
	}
	items := listTitles(t, pool)
	if len(items) != 2 || items[0] != demo.StandardTitle || items[1] != demo.AcceleratedTitle {
		t.Fatalf("titles = %#v", items)
	}
	if present, seeded := markerState(t, pool); !present || !seeded {
		t.Fatalf("marker present=%v seeded=%v", present, seeded)
	}
	ids := listIDs(t, pool)
	if err := demo.Ensure(t.Context(), pool, true, start); err != nil {
		t.Fatal(err)
	}
	if again := listIDs(t, pool); len(again) != 2 || again[0] != ids[0] || again[1] != ids[1] {
		t.Fatalf("restart changed ids from %v to %v", ids, again)
	}

	body := demoPage(t, pool, start, "/")
	for _, text := range []string{
		demo.StandardTitle,
		demo.AcceleratedTitle,
		"Projected remaining",
		"102,000.00",
		"Estimated completion",
		"days remaining",
		"Latest recorded balance",
		"Projections include principal reductions only and exclude interest, escrow, fees, and other balance changes.",
	} {
		if !strings.Contains(body, text) {
			t.Fatalf("homepage missing %q", text)
		}
	}
	if strings.Contains(body, "Your dashboard is ready") {
		t.Fatal("seeded homepage showed the empty state")
	}
	for _, id := range ids {
		detail := demoPage(t, pool, start, "/widgets/"+id)
		if !strings.Contains(detail, "Projected remaining") || !strings.Contains(detail, "Estimated completion") || !strings.Contains(detail, "days remaining") {
			t.Fatalf("detail missing projection: %s", detail)
		}
	}
}

// Verifies: DATA-008
func TestConcurrentDemoSeedInsertsOnePair(t *testing.T) {
	pool := openPool(t, "")
	prepareEmptyApp(t, pool)
	start := burndown.Date{Year: 2026, Month: 1, Day: 31}
	const workers = 8
	var ready sync.WaitGroup
	var run sync.WaitGroup
	ready.Add(workers)
	run.Add(workers)
	errCh := make(chan error, workers)
	for range workers {
		go func() {
			ready.Done()
			ready.Wait()
			errCh <- demo.Ensure(context.Background(), pool, true, start)
			run.Done()
		}()
	}
	run.Wait()
	close(errCh)
	for err := range errCh {
		if err != nil {
			t.Fatal(err)
		}
	}
	if titles := listTitles(t, pool); len(titles) != 2 || titles[0] != demo.StandardTitle || titles[1] != demo.AcceleratedTitle {
		t.Fatalf("titles = %#v", titles)
	}
	if present, seeded := markerState(t, pool); !present || !seeded {
		t.Fatalf("marker present=%v seeded=%v", present, seeded)
	}
}

// Verifies: DATA-008
func TestEditedAndDeletedDemosStayChanged(t *testing.T) {
	pool := openPool(t, "")
	prepareEmptyApp(t, pool)
	start := burndown.Date{Year: 2026, Month: 1, Day: 31}
	if err := demo.Ensure(t.Context(), pool, true, start); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(t.Context(), `
		UPDATE widgets
		SET title = 'Edited demo', data = jsonb_set(data, '{target_amount}', '"1"')
		WHERE title = $1`, demo.StandardTitle); err != nil {
		t.Fatal(err)
	}
	if err := demo.Ensure(t.Context(), pool, true, start); err != nil {
		t.Fatal(err)
	}
	var title, target string
	if err := pool.QueryRow(t.Context(), `SELECT title, data->>'target_amount' FROM widgets WHERE title = 'Edited demo'`).Scan(&title, &target); err != nil {
		t.Fatal(err)
	}
	if title != "Edited demo" || target != "1" {
		t.Fatalf("edited widget = %s %s", title, target)
	}
	if count := widgetCount(t, pool); count != 2 {
		t.Fatalf("widgets after edit = %d", count)
	}

	if _, err := pool.Exec(t.Context(), `DELETE FROM widgets`); err != nil {
		t.Fatal(err)
	}
	if err := demo.Ensure(t.Context(), pool, true, start); err != nil {
		t.Fatal(err)
	}
	if count := widgetCount(t, pool); count != 0 {
		t.Fatalf("widgets after delete = %d", count)
	}
	if present, _ := markerState(t, pool); !present {
		t.Fatal("delete removed the initialization marker")
	}
}

// Verifies: DATA-008
func TestExistingWidgetsAndDisabledSeedArePreserved(t *testing.T) {
	pool := openPool(t, "")
	prepareEmptyApp(t, pool)
	start := burndown.Date{Year: 2026, Month: 1, Day: 31}
	if _, err := store.NewPostgres(pool).Create(t.Context(), widget.Instance{
		Type: "burndown", Title: "User runway", Data: []byte(`{"unit":"USD"}`),
	}); err != nil {
		t.Fatal(err)
	}
	if err := demo.Ensure(t.Context(), pool, true, start); err != nil {
		t.Fatal(err)
	}
	if titles := listTitles(t, pool); len(titles) != 1 || titles[0] != "User runway" {
		t.Fatalf("existing titles = %#v", titles)
	}
	if present, seeded := markerState(t, pool); !present || seeded {
		t.Fatalf("existing marker present=%v seeded=%v", present, seeded)
	}
	if err := demo.Ensure(t.Context(), pool, true, start); err != nil {
		t.Fatal(err)
	}
	if count := widgetCount(t, pool); count != 1 {
		t.Fatalf("widgets after second pass = %d", count)
	}

	prepareEmptyApp(t, pool)
	if err := demo.Ensure(t.Context(), pool, false, start); err != nil {
		t.Fatal(err)
	}
	if count := widgetCount(t, pool); count != 0 {
		t.Fatalf("disabled seed inserted %d widgets", count)
	}
	if present, seeded := markerState(t, pool); !present || seeded {
		t.Fatalf("disabled marker present=%v seeded=%v", present, seeded)
	}
	if err := demo.Ensure(t.Context(), pool, true, start); err != nil {
		t.Fatal(err)
	}
	if count := widgetCount(t, pool); count != 0 {
		t.Fatalf("later enable inserted %d widgets", count)
	}
}

// Verifies: DATA-008
func TestFailedDemoSeedLeavesNothing(t *testing.T) {
	pool := openPool(t, "")
	prepareEmptyApp(t, pool)
	err := demo.Ensure(demo.WithInsertFault(t.Context()), pool, true, burndown.Date{Year: 2026, Month: 1, Day: 31})
	if !errors.Is(err, demo.ErrIncomplete) {
		t.Fatalf("err = %v", err)
	}
	if count := widgetCount(t, pool); count != 0 {
		t.Fatalf("partial widgets = %d", count)
	}
	if present, _ := markerState(t, pool); present {
		t.Fatal("failed initialization wrote the marker")
	}
	if err := demo.Ensure(t.Context(), pool, true, burndown.Date{Year: 2026, Month: 1, Day: 31}); err != nil {
		t.Fatal(err)
	}
	if count := widgetCount(t, pool); count != 2 {
		t.Fatalf("recovery inserted %d", count)
	}
}

func prepareEmptyApp(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	if err := migrate.Up(t.Context(), pool, migrate.Files()); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(t.Context(), `TRUNCATE widgets, demo_initialization`); err != nil {
		t.Fatal(err)
	}
}

func widgetCount(t *testing.T, pool *pgxpool.Pool) int {
	t.Helper()
	var count int
	if err := pool.QueryRow(t.Context(), `SELECT count(*) FROM widgets`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	return count
}

func listTitles(t *testing.T, pool *pgxpool.Pool) []string {
	t.Helper()
	rows, err := pool.Query(t.Context(), `SELECT title FROM widgets ORDER BY updated_at DESC, id ASC`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var titles []string
	for rows.Next() {
		var title string
		if err := rows.Scan(&title); err != nil {
			t.Fatal(err)
		}
		titles = append(titles, title)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return titles
}

func listIDs(t *testing.T, pool *pgxpool.Pool) []string {
	t.Helper()
	rows, err := pool.Query(t.Context(), `SELECT id::text FROM widgets ORDER BY updated_at DESC, id ASC`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			t.Fatal(err)
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return ids
}

func markerState(t *testing.T, pool *pgxpool.Pool) (bool, bool) {
	t.Helper()
	var seeded bool
	err := pool.QueryRow(t.Context(), `SELECT seeded FROM demo_initialization WHERE singleton`).Scan(&seeded)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, false
	}
	if err != nil {
		t.Fatal(err)
	}
	return true, seeded
}

func demoPage(t *testing.T, pool *pgxpool.Pool, start burndown.Date, path string) string {
	t.Helper()
	handler := (&web.Handler{
		Store:    store.NewPostgres(pool),
		Ping:     pool.Ping,
		CSRF:     csrf.New(false),
		Log:      slog.New(slog.NewTextHandler(io.Discard, nil)),
		Location: time.UTC,
		Now:      func() time.Time { return start.Time().Add(15 * time.Hour) },
	}).Routes()
	page := httptest.NewRecorder()
	handler.ServeHTTP(page, httptest.NewRequest(http.MethodGet, path, nil))
	if page.Code != http.StatusOK {
		t.Fatalf("%s = %d", path, page.Code)
	}
	return page.Body.String()
}
