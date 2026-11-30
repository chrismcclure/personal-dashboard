package countdown

import (
	"net/url"
	"testing"
	"time"
)

// Verifies: CD-002, CD-003
func TestCountdownStates(t *testing.T) {
	asOf := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	title, raw, errs := Validate(url.Values{"title": {"Trip"}, "target_date": {"2026-06-20"}, "description": {"Pack"}}, nil, asOf)
	if len(errs) > 0 || title != "Trip" {
		t.Fatal(errs)
	}
	doc, err := Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	if State(doc, asOf) != "5 days to go" {
		t.Fatalf("future = %s", State(doc, asOf))
	}
	if State(doc, time.Date(2026, 6, 20, 23, 0, 0, 0, time.UTC)) != "Today" {
		t.Fatal("target day")
	}
	if State(doc, time.Date(2026, 6, 21, 1, 0, 0, 0, time.UTC)) != "1 day ago" {
		t.Fatal("past day")
	}
	loc, err := time.LoadLocation("Pacific/Auckland")
	if err != nil {
		t.Fatal(err)
	}
	zone := time.Date(2026, 6, 20, 8, 0, 0, 0, loc)
	if State(doc, zone) != "Today" {
		t.Fatalf("zone state = %s", State(doc, zone))
	}
	leapTarget := time.Date(2024, 3, 1, 12, 0, 0, 0, time.UTC)
	_, leapRaw, errs := Validate(url.Values{"title": {"Leap"}, "target_date": {"2024-02-29"}}, nil, leapTarget)
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	leap, _ := Parse(leapRaw)
	if State(leap, time.Date(2024, 2, 28, 12, 0, 0, 0, time.UTC)) != "1 day to go" {
		t.Fatal("leap countdown")
	}
	if _, _, errs := Validate(url.Values{"title": {"Trip"}, "target_date": {"2026-02-31"}}, nil, asOf); len(errs) == 0 {
		t.Fatal("invalid date accepted")
	}
}
