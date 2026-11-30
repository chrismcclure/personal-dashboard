package demo

import (
	"testing"
	"time"

	"personal-dashboard/internal/widget/burndown"
	"personal-dashboard/internal/widget/countdown"
	"personal-dashboard/internal/widget/decision"
	"personal-dashboard/internal/widget/streak"
	"personal-dashboard/internal/widget/tally"
)

// Verifies: DATA-009, STK-003, CD-003, DC-003, TLY-002
func TestMoreDemosUseTheSeedDate(t *testing.T) {
	start := burndown.Date{Year: 2026, Month: 1, Day: 31}
	asOf := time.Date(2026, 1, 31, 15, 0, 0, 0, time.UTC)
	items, err := MoreInstances(start)
	if err != nil || len(items) != 4 {
		t.Fatal(err, len(items))
	}
	reading, err := streak.Parse(items[0].Data)
	if err != nil || items[0].Title != ReadingTitle || reading.Description != readingCommitment {
		t.Fatal(err, items[0].Title)
	}
	if days, ok := streak.CurrentDays(reading, asOf); !ok || days != 12 || len(reading.Runs) != 0 {
		t.Fatalf("streak = %d %v runs %d", days, ok, len(reading.Runs))
	}
	trip, err := countdown.Parse(items[1].Data)
	if err != nil || items[1].Title != GetawayTitle || countdown.State(trip, asOf) != "45 days to go" {
		t.Fatal(err, countdown.State(trip, asOf))
	}
	focus, err := decision.Parse(items[2].Data)
	if err != nil || items[2].Title != FocusExperimentTitle || focus.Decision != nil {
		t.Fatal(err)
	}
	if decision.Status(focus, asOf) != "14 days to go" || focus.Commitment != focusCommitment {
		t.Fatalf("decision = %s", decision.Status(focus, asOf))
	}
	sessions, err := tally.Parse(items[3].Data)
	if err != nil || items[3].Title != SessionsTitle || tally.Total(sessions) != 12 || sessions.Goal == nil || *sessions.Goal != 30 {
		t.Fatal(err, sessions)
	}
	if len(sessions.Entries) != 1 || sessions.Entries[0].Note != tally.DemoOpenNote || sessions.Unit != "sessions" {
		t.Fatalf("history = %+v", sessions.Entries)
	}
}
