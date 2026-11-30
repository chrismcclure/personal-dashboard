package web

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"personal-dashboard/internal/store"
)

// Verifies: STK-001, STK-004, STK-006, CD-001, CD-003, CD-004, DC-001, DC-004, DC-006, TLY-001, TLY-004, TLY-006
func TestNewWidgetLifecycles(t *testing.T) {
	mem := store.NewMemory()
	_, handler := newApp(t, mem)
	session := startSession(t, handler)

	home := session.follow(t, session.post(t, "/widgets", url.Values{
		"type": {"streak"}, "title": {"Reading"}, "start_date": {"2026-06-15"}, "description": {"Pages"},
	}))
	if !strings.Contains(home.Body.String(), "1 day") || !strings.Contains(home.Body.String(), "not a daily check-in") {
		t.Fatalf("streak detail = %s", home.Body.String())
	}
	id := newest(t, mem)
	streakCard := session.get(t, "/")
	if !strings.Contains(streakCard.Body.String(), "Since start · no check-ins") || strings.Contains(streakCard.Body.String(), "not a daily check-in") {
		t.Fatalf("streak card = %s", streakCard.Body.String())
	}
	detail := session.get(t, "/widgets/"+id)
	if !strings.Contains(detail.Body.String(), "No earlier runs.") || !strings.Contains(detail.Body.String(), "Pages") {
		t.Fatalf("streak detail = %s", detail.Body.String())
	}
	reset := session.get(t, "/widgets/"+id+"/reset")
	if reset.Code != http.StatusOK || !strings.Contains(reset.Body.String(), "Reset this streak?") {
		t.Fatalf("reset = %d %s", reset.Code, reset.Body.String())
	}
	after := session.follow(t, session.post(t, "/widgets/"+id+"/reset", url.Values{"confirm": {"yes"}, "note": {"travel"}}))
	if !strings.Contains(after.Body.String(), "travel") || !strings.Contains(after.Body.String(), "0 days") {
		t.Fatalf("reset result = %s", after.Body.String())
	}

	future := session.follow(t, session.post(t, "/widgets", url.Values{
		"type": {"countdown"}, "title": {"Trip"}, "target_date": {"2026-06-20"}, "description": {"Pack"},
	}))
	if !strings.Contains(future.Body.String(), "Trip") || !strings.Contains(future.Body.String(), "5 days to go") {
		t.Fatalf("countdown = %s", future.Body.String())
	}
	trip := session.get(t, "/widgets/"+newest(t, mem))
	if !strings.Contains(trip.Body.String(), "Pack") || !strings.Contains(trip.Body.String(), "Target") {
		t.Fatalf("countdown detail = %s", trip.Body.String())
	}
	today := session.follow(t, session.post(t, "/widgets", url.Values{
		"type": {"countdown"}, "title": {"Due"}, "target_date": {"2026-06-15"},
	}))
	if !strings.Contains(today.Body.String(), "Today") {
		t.Fatalf("today = %s", today.Body.String())
	}
	past := session.follow(t, session.post(t, "/widgets", url.Values{
		"type": {"countdown"}, "title": {"Gone"}, "target_date": {"2026-06-14"},
	}))
	if !strings.Contains(past.Body.String(), "1 day ago") || !strings.Contains(past.Body.String(), "Gone") {
		t.Fatalf("past countdown = %s", past.Body.String())
	}

	experiment := session.follow(t, session.post(t, "/widgets", url.Values{
		"type": {"decision"}, "title": {"Focus"}, "commitment": {"One task before messages"},
		"criteria": {"Did the work get done?"}, "start_date": {"2026-06-01"}, "review_date": {"2026-06-15"},
	}))
	if !strings.Contains(experiment.Body.String(), "Ready to review") {
		t.Fatalf("decision = %s", experiment.Body.String())
	}
	decisionID := newest(t, mem)
	page := session.get(t, "/widgets/"+decisionID)
	if !strings.Contains(page.Body.String(), "Save review") || !strings.Contains(page.Body.String(), "One task before messages") {
		t.Fatalf("decision detail = %s", page.Body.String())
	}
	reviewed := session.follow(t, session.post(t, "/widgets/"+decisionID+"/act", url.Values{
		"outcome": {"continue"}, "notes": {"It helped."}, "next": {"/widgets/" + decisionID},
	}))
	if !strings.Contains(reviewed.Body.String(), "Reviewed") || !strings.Contains(reviewed.Body.String(), "Continue") || strings.Contains(reviewed.Body.String(), "Save review") {
		t.Fatalf("reviewed = %s", reviewed.Body.String())
	}

	tally := session.follow(t, session.post(t, "/widgets", url.Values{
		"type": {"tally"}, "title": {"Sessions"}, "unit": {"sessions"}, "initial": {"0"}, "goal": {"2"},
	}))
	if !strings.Contains(tally.Body.String(), "History") || !strings.Contains(tally.Body.String(), "Opening count") {
		t.Fatalf("tally detail = %s", tally.Body.String())
	}
	board := session.get(t, "/")
	body := board.Body.String()
	if !strings.Contains(body, "TALLY") {
		t.Fatalf("tally card missing: %s", body)
	}
	card := body[strings.Index(body, "TALLY"):]
	card = card[:strings.Index(card, "</article>")]
	if strings.Index(card, "</a>") < 0 || strings.Index(card, "</a>") > strings.Index(card, ">+1<") {
		t.Fatal("quick action is inside the card link")
	}
	tallyID := newest(t, mem)
	op := opFrom(t, card)
	session.follow(t, session.post(t, "/widgets/"+tallyID+"/act", url.Values{"delta": {"1"}, "op": {op}, "next": {"/"}}))
	session.follow(t, session.post(t, "/widgets/"+tallyID+"/act", url.Values{"delta": {"1"}, "op": {op}, "next": {"/"}}))
	items, err := mem.List(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range items {
		if item.ID == tallyID && strings.Count(string(item.Data), `"delta":1`) != 1 {
			t.Fatalf("duplicate changed history: %s", item.Data)
		}
	}
	session.follow(t, session.post(t, "/widgets", url.Values{
		"type": {"tally"}, "title": {"Books"}, "unit": {"books"}, "initial": {"4"},
	}))
	items, err = mem.List(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	var sessions, books string
	for _, item := range items {
		if item.Title == "Sessions" {
			sessions = string(item.Data)
		}
		if item.Title == "Books" {
			books = string(item.Data)
		}
	}
	if !strings.Contains(sessions, `"delta":1`) || !strings.Contains(books, `"delta":4`) || strings.Contains(books, `"unit":"sessions"`) {
		t.Fatalf("isolation sessions=%s books=%s", sessions, books)
	}
	blocked := session.post(t, "/widgets/"+tallyID+"/act", url.Values{"delta": {"1"}, "op": {"fresh-op"}, "_csrf": {"nope"}})
	if blocked.Code != http.StatusForbidden {
		t.Fatalf("csrf = %d", blocked.Code)
	}
}

func newest(t *testing.T, mem *store.Memory) string {
	t.Helper()
	items, err := mem.List(t.Context())
	if err != nil || len(items) == 0 {
		t.Fatal(err)
	}
	return items[0].ID
}

func opFrom(t *testing.T, body string) string {
	t.Helper()
	const marker = `name="op" value="`
	at := strings.Index(body, marker)
	if at < 0 {
		t.Fatal("missing operation id")
	}
	rest := body[at+len(marker):]
	return rest[:strings.Index(rest, `"`)]
}
