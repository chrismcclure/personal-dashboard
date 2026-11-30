package decision

import (
	"net/url"
	"testing"
	"time"

	"personal-dashboard/internal/widget"
)

// Verifies: DC-002, DC-003, DC-004, DC-005
func TestDecisionLifecycle(t *testing.T) {
	asOf := time.Date(2026, 6, 15, 15, 4, 0, 0, time.UTC)
	form := url.Values{
		"title": {"Focus"}, "commitment": {"One task"}, "criteria": {"Did it help?"},
		"start_date": {"2026-06-20"}, "review_date": {"2026-06-10"},
	}
	if _, _, errs := Validate(form, nil, asOf); len(errs) == 0 {
		t.Fatal("review before start accepted")
	}
	form.Set("review_date", "2026-06-27")
	title, raw, errs := Validate(form, nil, asOf)
	if len(errs) > 0 || title != "Focus" {
		t.Fatal(errs)
	}
	doc, err := Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	if Status(doc, asOf) != "Starts in 5 days" {
		t.Fatalf("before = %s", Status(doc, asOf))
	}
	started := time.Date(2026, 6, 20, 12, 0, 0, 0, time.UTC)
	if Status(doc, started) != "7 days to go" {
		t.Fatalf("running = %s", Status(doc, started))
	}
	ready := time.Date(2026, 6, 27, 12, 0, 0, 0, time.UTC)
	if Status(doc, ready) != "Ready to review" || !Due(doc, ready) {
		t.Fatalf("ready = %s due %v", Status(doc, ready), Due(doc, ready))
	}
	overdue := ready.AddDate(0, 0, 2)
	if Status(doc, overdue) != "Review overdue by 2 days" {
		t.Fatalf("overdue = %s", Status(doc, overdue))
	}
	if _, ferrs, err := Act(widget.Instance{Data: raw}, url.Values{"outcome": {"continue"}}, ready); err != nil || len(ferrs) == 0 {
		t.Fatal("review without notes was stored")
	}
	reviewed, ferrs, err := Act(widget.Instance{Data: raw}, url.Values{"outcome": {"adjust"}, "notes": {"Keep the morning block."}}, ready)
	if err != nil || len(ferrs) > 0 {
		t.Fatal(err, ferrs)
	}
	doc, err = Parse(reviewed)
	if err != nil || doc.Decision == nil || doc.Decision.Outcome != "adjust" || doc.Decision.At.IsZero() {
		t.Fatalf("decision = %+v %v", doc.Decision, err)
	}
	if Status(doc, overdue) != "Reviewed" {
		t.Fatalf("after = %s", Status(doc, overdue))
	}
	if _, ferrs, err := actAgain(reviewed, overdue); err != nil || len(ferrs) == 0 {
		t.Fatal("second review accepted")
	}
	_, _, errs = Validate(url.Values{
		"title": {"Renamed"}, "commitment": {"Changed"}, "criteria": {"Did it help?"},
		"start_date": {"2026-06-20"}, "review_date": {"2026-06-27"},
	}, reviewed, overdue)
	if len(errs) == 0 {
		t.Fatal("reviewed history was rewritten")
	}
	keptTitle, kept, errs := Validate(url.Values{
		"title": {"Renamed"}, "commitment": {"One task"}, "criteria": {"Did it help?"},
		"start_date": {"2026-06-20"}, "review_date": {"2026-06-27"},
	}, reviewed, overdue)
	if len(errs) > 0 || keptTitle != "Renamed" {
		t.Fatal(errs)
	}
	keptDoc, _ := Parse(kept)
	if keptDoc.Decision == nil || keptDoc.Commitment != "One task" {
		t.Fatal("title edit dropped the review")
	}
}

func actAgain(data []byte, asOf time.Time) ([]byte, []widget.FieldError, error) {
	return Act(widget.Instance{Data: data}, url.Values{"outcome": {"stop"}, "notes": {"Done"}}, asOf)
}
