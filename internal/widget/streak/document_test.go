package streak

import (
	"net/url"
	"testing"
	"time"

	"personal-dashboard/internal/widget/civil"
)

// Verifies: STK-002, STK-003, STK-004, STK-005
func TestStreakCalendarAndReset(t *testing.T) {
	loc, err := time.LoadLocation("America/Chicago")
	if err != nil {
		t.Fatal(err)
	}
	start := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	title, raw, errs := Validate(url.Values{"title": {"Read"}, "start_date": {"2026-06-15"}, "description": {"Pages"}}, nil, start)
	if len(errs) > 0 || title != "Read" {
		t.Fatal(errs)
	}
	doc, err := Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	if days, ok := CurrentDays(doc, start); !ok || days != 1 || DayLabel(days) != "1 day" {
		t.Fatalf("today = %d %v", days, ok)
	}
	tomorrow := start.AddDate(0, 0, 1)
	if days, _ := CurrentDays(doc, tomorrow); days != 2 {
		t.Fatalf("tomorrow = %d", days)
	}
	if _, _, errs := Validate(url.Values{"title": {"Read"}, "start_date": {"2026-06-16"}}, nil, start); len(errs) == 0 {
		t.Fatal("future start accepted")
	}

	leapAsOf := time.Date(2024, 3, 1, 12, 0, 0, 0, time.UTC)
	_, leapRaw, errs := Validate(url.Values{"title": {"Leap"}, "start_date": {"2024-02-27"}}, nil, leapAsOf)
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	leap, err := Parse(leapRaw)
	if err != nil {
		t.Fatal(err)
	}
	if days, _ := CurrentDays(leap, leapAsOf); days != 4 {
		t.Fatalf("leap days = %d", days)
	}
	chicago := time.Date(2026, 3, 8, 22, 30, 0, 0, loc)
	_, zoneRaw, errs := Validate(url.Values{"title": {"Zone"}, "start_date": {"2026-03-08"}}, nil, chicago)
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	zone, _ := Parse(zoneRaw)
	if days, ok := CurrentDays(zone, chicago); !ok || days != 1 {
		t.Fatalf("chicago streak = %d %v", days, ok)
	}

	reset := Reset(doc, tomorrow, "travel")
	if days, _ := CurrentDays(reset, tomorrow); days != 1 {
		t.Fatalf("new run = %d", days)
	}
	if len(reset.Runs) != 1 || ArchivedDays(reset.Runs[0]) != 1 || reset.Runs[0].Note != "travel" {
		t.Fatalf("archive = %+v", reset.Runs)
	}
	if Longest(reset, tomorrow) != 1 {
		t.Fatalf("best = %d", Longest(reset, tomorrow))
	}
	same := Reset(doc, start, "")
	if ArchivedDays(same.Runs[0]) != 0 {
		t.Fatalf("same-day archive = %d", ArchivedDays(same.Runs[0]))
	}

	stored, _ := reset.Marshal()
	edited, raw, errs := Validate(url.Values{"title": {"Renamed"}, "description": {"Still pages"}, "start_date": {reset.CurrentStart.String()}}, stored, tomorrow)
	if len(errs) > 0 || edited != "Renamed" {
		t.Fatal(errs)
	}
	kept, _ := Parse(raw)
	if len(kept.Runs) != 1 || kept.Description != "Still pages" {
		t.Fatalf("edit changed history: %+v", kept)
	}
	if _, _, errs := Validate(url.Values{"title": {"Renamed"}, "start_date": {"2026-06-15"}}, stored, tomorrow); len(errs) == 0 {
		t.Fatal("overlapping start accepted")
	}
	if _, ok := civil.Parse(kept.CurrentStart.String()); !ok {
		t.Fatal("start missing")
	}
}
