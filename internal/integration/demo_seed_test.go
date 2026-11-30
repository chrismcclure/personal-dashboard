package integration

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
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
	"personal-dashboard/internal/widget/tally"
)

// Verifies: DATA-007, DATA-008, BD-011, UI-016, UI-017
func TestFreshDemoSeedIsIdempotentAndRenderable(t *testing.T) {
	pool := openPool(t, "")
	prepareEmptyApp(t, pool)
	start := burndown.Date{Year: 2026, Month: 1, Day: 31}
	if err := demo.Ensure(t.Context(), pool, true, start); err != nil {
		t.Fatal(err)
	}
	items := listTitles(t, pool)
	if len(items) != 6 || items[0] != demo.StandardTitle || items[1] != demo.AcceleratedTitle {
		t.Fatalf("titles = %#v", items)
	}
	for _, title := range []string{demo.ReadingTitle, demo.GetawayTitle, demo.FocusExperimentTitle, demo.SessionsTitle} {
		if !containsTitle(items, title) {
			t.Fatalf("titles = %#v", items)
		}
	}
	if present, seeded := markerState(t, pool); !present || !seeded {
		t.Fatalf("marker present=%v seeded=%v", present, seeded)
	}
	ids := listIDs(t, pool)
	if err := demo.Ensure(t.Context(), pool, true, start); err != nil {
		t.Fatal(err)
	}
	if again := listIDs(t, pool); len(again) != 6 || again[0] != ids[0] || again[1] != ids[1] {
		t.Fatalf("restart changed ids from %v to %v", ids, again)
	}

	body := demoPage(t, pool, start, "/")
	for _, text := range []string{
		demo.StandardTitle,
		demo.AcceleratedTitle,
		demo.ReadingTitle,
		"12 days",
		demo.GetawayTitle,
		"45 days to go",
		demo.FocusExperimentTitle,
		demo.SessionsTitle,
		"12",
		"Projected remaining",
		"$102,000",
		"Estimated completion",
		"days remaining",
		"Principal-only estimate",
		"Recorded / Projected",
		"Since start",
	} {
		if !strings.Contains(body, text) {
			t.Fatalf("homepage missing %q", text)
		}
	}
	if strings.Contains(body, "exclude interest") || strings.Contains(body, "102,000.00") {
		t.Fatal("homepage kept the detail-page amount or disclosure")
	}
	if strings.Count(body, "pd-icon") < 6 {
		t.Fatal("a summary card is missing its type icon")
	}
	if strings.Contains(body, "Your dashboard is ready") {
		t.Fatal("seeded homepage showed the empty state")
	}
	for _, id := range ids[:2] {
		detail := demoPage(t, pool, start, "/widgets/"+id)
		if !strings.Contains(detail, "Projected remaining") || !strings.Contains(detail, "Estimated completion") || !strings.Contains(detail, "days remaining") || !strings.Contains(detail, "102,000.00") || !strings.Contains(detail, "Latest recorded balance") || !strings.Contains(detail, "Projections include principal reductions only and exclude interest, escrow, fees, and other balance changes.") {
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
	if titles := listTitles(t, pool); len(titles) != 6 || titles[0] != demo.StandardTitle || titles[1] != demo.AcceleratedTitle {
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
	if count := widgetCount(t, pool); count != 6 {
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
	if count := widgetCount(t, pool); count != 6 {
		t.Fatalf("recovery inserted %d", count)
	}
}

// Verifies: DATA-008, DATA-009
func TestWidgetBatchUpgradesASeededInstallOnce(t *testing.T) {
	pool := openPool(t, "")
	prepareEmptyApp(t, pool)
	start := burndown.Date{Year: 2026, Month: 1, Day: 31}
	examples := demo.Examples(start)
	for i := len(examples) - 1; i >= 0; i-- {
		raw, err := examples[i].Doc.Marshal()
		if err != nil {
			t.Fatal(err)
		}
		if _, err := store.NewPostgres(pool).Create(t.Context(), widget.Instance{
			Type: "burndown", Title: examples[i].Title, Data: raw,
		}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := pool.Exec(t.Context(), `INSERT INTO demo_initialization (singleton, seeded) VALUES (true, true)`); err != nil {
		t.Fatal(err)
	}
	before := listIDs(t, pool)
	if err := demo.Ensure(t.Context(), pool, true, start); err != nil {
		t.Fatal(err)
	}
	titles := listTitles(t, pool)
	if len(titles) != 6 {
		t.Fatalf("titles = %#v", titles)
	}
	for _, title := range []string{demo.StandardTitle, demo.AcceleratedTitle, demo.ReadingTitle, demo.GetawayTitle, demo.FocusExperimentTitle, demo.SessionsTitle} {
		if !containsTitle(titles, title) {
			t.Fatalf("missing %s in %#v", title, titles)
		}
	}
	after := listIDs(t, pool)
	for _, id := range before {
		if !containsTitle(after, id) {
			t.Fatalf("upgrade replaced %s", id)
		}
	}
	if err := demo.Ensure(t.Context(), pool, true, start); err != nil {
		t.Fatal(err)
	}
	if widgetCount(t, pool) != 6 {
		t.Fatalf("second upgrade count = %d", widgetCount(t, pool))
	}

	prepareEmptyApp(t, pool)
	if _, err := store.NewPostgres(pool).Create(t.Context(), widget.Instance{Type: "burndown", Title: "Kept", Data: []byte(`{"unit":"USD"}`)}); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(t.Context(), `INSERT INTO demo_initialization (singleton, seeded) VALUES (true, true)`); err != nil {
		t.Fatal(err)
	}
	if err := demo.Ensure(t.Context(), pool, false, start); err != nil {
		t.Fatal(err)
	}
	if titles := listTitles(t, pool); len(titles) != 1 || titles[0] != "Kept" {
		t.Fatalf("disabled upgrade = %#v", titles)
	}
	if err := demo.Ensure(t.Context(), pool, true, start); err != nil {
		t.Fatal(err)
	}
	if widgetCount(t, pool) != 1 {
		t.Fatal("a later enable inserted the widget batch")
	}
}

// Verifies: TLY-004
func TestConcurrentTallyKeepsEveryIncrement(t *testing.T) {
	pool := openPool(t, "")
	prepareEmptyApp(t, pool)
	asOf := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	doc, err := tally.Opening("sessions", 0, nil, "", asOf)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := doc.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	created, err := store.NewPostgres(pool).Create(t.Context(), widget.Instance{Type: tally.TypeID, Title: "Sessions", Data: raw})
	if err != nil {
		t.Fatal(err)
	}
	const workers = 20
	var group sync.WaitGroup
	group.Add(workers)
	errCh := make(chan error, workers)
	for i := range workers {
		go func(op string) {
			defer group.Done()
			_, err := store.NewPostgres(pool).Amend(context.Background(), created.ID, func(current widget.Instance) (widget.Instance, bool, error) {
				data, ferrs, actErr := tally.Act(current, url.Values{"delta": {"1"}, "op": {op}}, asOf)
				if actErr != nil || len(ferrs) > 0 {
					return current, false, actErr
				}
				if bytes.Equal(data, current.Data) {
					return current, false, nil
				}
				current.Data = data
				return current, true, nil
			})
			errCh <- err
		}(fmt.Sprintf("op-%d", i))
	}
	group.Wait()
	close(errCh)
	for err := range errCh {
		if err != nil {
			t.Fatal(err)
		}
	}
	stored, err := store.NewPostgres(pool).Get(t.Context(), created.ID)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := tally.Parse(stored.Data)
	if err != nil || tally.Total(parsed) != workers {
		t.Fatalf("total = %d %v", tally.Total(parsed), err)
	}

	dupes := make(chan error, 8)
	group.Add(8)
	for range 8 {
		go func() {
			defer group.Done()
			_, err := store.NewPostgres(pool).Amend(context.Background(), created.ID, func(current widget.Instance) (widget.Instance, bool, error) {
				data, ferrs, actErr := tally.Act(current, url.Values{"delta": {"1"}, "op": {"same"}}, asOf)
				if actErr != nil || len(ferrs) > 0 {
					return current, false, actErr
				}
				if bytes.Equal(data, current.Data) {
					return current, false, nil
				}
				current.Data = data
				return current, true, nil
			})
			dupes <- err
		}()
	}
	group.Wait()
	close(dupes)
	for err := range dupes {
		if err != nil {
			t.Fatal(err)
		}
	}
	stored, err = store.NewPostgres(pool).Get(t.Context(), created.ID)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err = tally.Parse(stored.Data)
	if err != nil || tally.Total(parsed) != workers+1 {
		t.Fatalf("duplicate total = %d %v", tally.Total(parsed), err)
	}
}

func containsTitle(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

func prepareEmptyApp(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	if err := migrate.Up(t.Context(), pool, migrate.Files()); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(t.Context(), `TRUNCATE widgets, demo_initialization, demo_batches`); err != nil {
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
