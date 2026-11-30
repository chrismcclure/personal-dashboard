package tally

import (
	"net/url"
	"testing"
	"time"

	"personal-dashboard/internal/widget"
)

// Verifies: TLY-002, TLY-003, TLY-004, TLY-005
func TestTallyHistoryAndDuplicates(t *testing.T) {
	asOf := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	title, raw, errs := Validate(url.Values{"title": {"Sessions"}, "unit": {"sessions"}, "initial": {"2"}, "goal": {"3"}}, nil, asOf)
	if len(errs) > 0 || title != "Sessions" {
		t.Fatal(errs)
	}
	doc, err := Parse(raw)
	if err != nil || Total(doc) != 2 || len(doc.Entries) != 1 || doc.Entries[0].Note != openingNote {
		t.Fatalf("opening = %+v %v", doc, err)
	}
	next, changed, err := Apply(doc, 1, "plus", "", asOf)
	if err != nil || !changed || Total(next) != 3 {
		t.Fatal(err, changed, Total(next))
	}
	again, changed, err := Apply(next, 1, "plus", "", asOf)
	if err != nil || changed || Total(again) != 3 || len(again.Entries) != 2 {
		t.Fatal("duplicate operation changed the count")
	}
	fresh, changed, err := Apply(again, 1, "plus-again", "", asOf)
	if err != nil || !changed || Total(fresh) != 4 {
		t.Fatal("new operation did not count")
	}
	pct, ok := Progress(Total(fresh), fresh.Goal)
	if !ok || pct != 100 {
		t.Fatalf("progress = %d %v", pct, ok)
	}
	if _, _, err := Apply(fresh, -10, "down", "", asOf); err == nil {
		t.Fatal("negative total accepted")
	}
	_, kept, errs := Validate(url.Values{"title": {"Renamed"}, "unit": {"books"}, "goal": {"10"}, "initial": {"99"}}, raw, asOf)
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	edited, err := Parse(kept)
	if err != nil || edited.Unit != "books" || Total(edited) != 2 || *edited.Goal != 10 {
		t.Fatalf("edit changed the count: %+v", edited)
	}
	item := widget.Instance{Data: raw}
	added, ferrs, err := Act(item, url.Values{"delta": {"1"}, "op": {"card-1"}}, asOf)
	if err != nil || len(ferrs) > 0 {
		t.Fatal(err, ferrs)
	}
	if got, _ := Parse(added); Total(got) != 3 {
		t.Fatal(Total(got))
	}
	same, ferrs, err := Act(widget.Instance{Data: added}, url.Values{"delta": {"1"}, "op": {"card-1"}}, asOf)
	if err != nil || len(ferrs) > 0 || string(same) != string(added) {
		t.Fatal("repeated card operation changed the document")
	}
	_, zeroRaw, errs := Validate(url.Values{"title": {"Zero"}, "unit": {"sessions"}, "initial": {"0"}}, nil, asOf)
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	if _, ferrs, err := Act(widget.Instance{Data: zeroRaw}, url.Values{"delta": {"-1"}, "op": {"card-down"}}, asOf); err != nil || len(ferrs) == 0 {
		t.Fatal("card decrement below zero was stored")
	}
}
