package burndown

import (
	"strings"
	"testing"
	"time"
)

// Verifies: BD-009
func TestMonthlyDatesClampAndLeapYears(t *testing.T) {
	anchor := Date{2024, 1, 31}
	got := []string{
		MonthlyDate(anchor, 0).String(),
		MonthlyDate(anchor, 1).String(),
		MonthlyDate(anchor, 2).String(),
		MonthlyDate(anchor, 3).String(),
	}
	want := []string{"2024-01-31", "2024-02-29", "2024-03-31", "2024-04-30"}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("leap clamp %v", got)
		}
	}
	if MonthlyDate(Date{2026, 1, 31}, 1).String() != "2026-02-28" {
		t.Fatal("non-leap February")
	}
	if MonthlyDate(Date{2024, 2, 29}, 12).String() != "2025-02-28" {
		t.Fatal("anchor leap day next year")
	}
}

// Verifies: BD-009
func TestWeeklyAndBiweeklySteps(t *testing.T) {
	weekly := scheduleOccurrences(Schedule{ID: "w", Amount: 1, Cadence: CadenceWeekly, FirstDate: Date{2026, 1, 1}}, Date{2026, 1, 1}, Date{2026, 1, 20})
	if len(weekly) != 2 || weekly[0].Date.String() != "2026-01-08" || weekly[1].Date.String() != "2026-01-15" {
		t.Fatalf("weekly = %+v", weekly)
	}
	biweekly := scheduleOccurrences(Schedule{ID: "b", Amount: 1, Cadence: CadenceBiweekly, FirstDate: Date{2026, 1, 1}}, Date{2025, 12, 31}, Date{2026, 2, 1})
	if len(biweekly) != 3 || biweekly[1].Date.String() != "2026-01-15" {
		t.Fatalf("biweekly = %+v", biweekly)
	}
}

// Verifies: BD-004, BD-005, BD-006, BD-007, BD-008, BD-009, BD-010, UI-011
func TestProjectionCases(t *testing.T) {
	asOf := Date{2026, 6, 15}
	base := Document{
		Unit: "USD", Scale: 2, StartAmount: 10000, StartDate: Date{2026, 1, 1}, TargetAmount: 0,
		Schedules: []Schedule{{ID: "s", Amount: 1000, Cadence: CadenceMonthly, FirstDate: Date{2026, 2, 1}}},
	}
	view, err := Project(base, asOf)
	if err != nil {
		t.Fatal(err)
	}
	if view.Projected != 10000 || view.Completion == nil || view.Completion.String() != "2027-04-01" {
		t.Fatalf("schedule = %+v", view)
	}
	if view.DaysRemaining == nil || *view.DaysRemaining != asOf.DaysUntil(*view.Completion) {
		t.Fatal("days remaining")
	}
	if len(view.RecordedPoints) != 0 {
		t.Fatal("invented recorded history")
	}

	none := base
	none.Schedules = nil
	view, err = Project(none, asOf)
	if err != nil || view.Completion != nil || view.DaysRemaining != nil || view.Projected != 10000 {
		t.Fatalf("no schedule = %+v %v", view, err)
	}

	reached := none
	reached.StartAmount = 0
	view, err = Project(reached, asOf)
	if err != nil || !view.TargetReached || view.Progress != 100 || view.DaysRemaining == nil || *view.DaysRemaining != 0 {
		t.Fatalf("reached = %+v %v", view, err)
	}

	future := base
	future.StartDate = Date{2026, 8, 1}
	future.Schedules = []Schedule{{ID: "s", Amount: 1000, Cadence: CadenceMonthly, FirstDate: Date{2026, 9, 1}}}
	view, err = Project(future, asOf)
	if err != nil || !view.NotStarted || view.Projected != 10000 || view.Completion == nil {
		t.Fatalf("future start = %+v %v", view, err)
	}

	large := none
	large.Actuals = []Actual{{ID: "a", Date: Date{2026, 3, 1}, Amount: 15000}}
	view, err = Project(large, asOf)
	if err != nil || view.Projected != 0 || !view.TargetReached || view.Completion.String() != "2026-03-01" {
		t.Fatalf("oversized actual = %+v %v", view, err)
	}

	linked := base
	linked.Actuals = []Actual{{ID: "a", Date: Date{2026, 1, 10}, Amount: 1000, ScheduleID: "s", OccurrenceDate: Date{2026, 2, 1}}}
	view, err = Project(linked, Date{2026, 1, 15})
	if err != nil || view.Projected != 9000 || view.Completion == nil || view.Completion.String() != "2026-11-01" {
		completion := ""
		if view.Completion != nil {
			completion = view.Completion.String()
		}
		t.Fatalf("linked projected %d completion %s err %v", view.Projected, completion, err)
	}

	unlinked := base
	unlinked.Actuals = []Actual{{ID: "a", Date: Date{2026, 2, 1}, Amount: 1000}}
	view, err = Project(unlinked, Date{2026, 2, 15})
	if err != nil || view.Projected != 9000 {
		t.Fatalf("unlinked past schedule counted twice or not at all: %d", view.Projected)
	}

	missed := base
	view, err = Project(missed, Date{2026, 2, 15})
	if err != nil || view.Projected != 10000 {
		t.Fatalf("unconfirmed forecast changed today: %d", view.Projected)
	}

	reset := base
	reset.Schedules = nil
	reset.Observations = []Observation{{ID: "o", Date: Date{2026, 3, 1}, Amount: 8000}}
	reset.Actuals = []Actual{
		{ID: "before", Date: Date{2026, 2, 1}, Amount: 500},
		{ID: "after", Date: Date{2026, 4, 1}, Amount: 250},
	}
	view, err = Project(reset, Date{2026, 4, 15})
	if err != nil || !view.HasRecorded || view.Recorded != 8000 || view.RecordedDate.String() != "2026-03-01" || view.Projected != 7750 {
		t.Fatalf("observation = recorded %d projected %d date %s err %v", view.Recorded, view.Projected, view.RecordedDate, err)
	}

	if _, err := Project(Document{StartAmount: 10, TargetAmount: 20}, asOf); err == nil {
		t.Fatal("target above start")
	}
	if _, err := Project(Document{Schedules: []Schedule{{Amount: 0, Cadence: CadenceMonthly, FirstDate: asOf}}}, asOf); err == nil {
		t.Fatal("zero schedule")
	}
}

// Verifies: BD-015, DATA-001
func TestFormatAndParseMinor(t *testing.T) {
	if FormatMinor(123456, 2) != "1,234.56" || FormatInput(123456, 2) != "1234.56" {
		t.Fatalf("format %s %s", FormatMinor(123456, 2), FormatInput(123456, 2))
	}
	value, kind := parseMinor("10.5", 2)
	if kind != amountOK || value != 1050 {
		t.Fatalf("parse = %d %d", value, kind)
	}
	if _, kind := parseMinor("10.501", 2); kind != amountScale {
		t.Fatal("scale")
	}
	if _, kind := parseMinor("-1", 2); kind != amountNegative {
		t.Fatal("negative")
	}
	if _, kind := parseMinor("", 2); kind != amountMissing {
		t.Fatal("missing")
	}
}

// Verifies: UI-009
func TestPaletteIsStable(t *testing.T) {
	if Palette("abc") != Palette("abc") {
		t.Fatal("palette changed")
	}
}

// Verifies: BD-003, BD-012, BD-015, DATA-001
func TestValidateAndPreserveRecordedEvents(t *testing.T) {
	asOf := time.Date(2026, 6, 15, 0, 0, 0, 0, time.UTC)
	form := map[string][]string{
		"title": {"  Alpha  "}, "unit": {"USD"}, "scale": {"2"},
		"start_amount": {"100.00"}, "start_date": {"2026-01-01"}, "target_amount": {"0"},
		"schedule_amount": {"25"}, "schedule_cadence": {"monthly"}, "schedule_first": {"2026-02-01"},
	}
	title, raw, errs := Validate(form, nil, asOf)
	if len(errs) != 0 || title != "Alpha" || !strings.Contains(string(raw), `"start_amount":"10000"`) {
		t.Fatalf("create %q %s %v", title, raw, errs)
	}
	doc, err := Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	doc.Actuals = []Actual{{ID: "a1", Date: Date{2026, 3, 1}, Amount: 100, ScheduleID: doc.Schedules[0].ID, OccurrenceDate: Date{2026, 3, 1}}}
	doc.Observations = []Observation{{ID: "o1", Date: Date{2026, 3, 1}, Amount: 9000}}
	existing, err := doc.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	edit := map[string][]string{
		"title": {"Alpha revised"}, "unit": {"items"}, "scale": {"2"},
		"start_amount": {"90"}, "start_date": {"2026-01-01"}, "target_amount": {"0"},
		"schedule_id": {doc.Schedules[0].ID}, "schedule_amount": {"20"}, "schedule_cadence": {"monthly"}, "schedule_first": {"2026-02-01"},
	}
	_, updated, errs := Validate(edit, existing, asOf)
	if len(errs) != 0 {
		t.Fatal(errs)
	}
	got, err := Parse(updated)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Actuals) != 1 || len(got.Observations) != 1 || got.Actuals[0].ScheduleID != doc.Schedules[0].ID {
		t.Fatalf("recorded events dropped: %+v", got)
	}
	_, _, errs = Validate(map[string][]string{
		"title": {"Alpha"}, "unit": {"USD"}, "scale": {"0"},
		"start_amount": {"100"}, "start_date": {"2026-01-01"}, "target_amount": {"0"},
	}, existing, asOf)
	if len(errs) == 0 || errs[0].Message != "Scale cannot change after the widget is created." {
		t.Fatal(errs)
	}
	_, _, errs = Validate(map[string][]string{
		"title": {""}, "unit": {"USD"}, "scale": {"2"}, "start_amount": {"1"}, "start_date": {"2026-01-01"},
	}, nil, asOf)
	if len(errs) == 0 || errs[0].Message != "Enter a title." {
		t.Fatal(errs)
	}
}

// Verifies: BD-002, DATA-005
func TestParseRejectsUnknownFields(t *testing.T) {
	if _, err := Parse([]byte(`{"unit":"USD","scale":2,"start_amount":"1","start_date":"2026-01-01","target_amount":"0","schedules":[],"actuals":[],"observations":[],"extra":1}`)); err == nil {
		t.Fatal("accepted unknown field")
	}
}
