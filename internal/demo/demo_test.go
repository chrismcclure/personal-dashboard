package demo

import (
	"strings"
	"testing"

	"personal-dashboard/internal/widget/burndown"
)

// Verifies: DATA-007, BD-004, BD-006, BD-007, BD-008, BD-009, BD-015
func TestDemoProjectionsUseTheCalendar(t *testing.T) {
	start := burndown.Date{Year: 2026, Month: 1, Day: 31}
	first := burndown.Date{Year: 2026, Month: 2, Day: 28}
	standardDone := burndown.Date{Year: 2034, Month: 7, Day: 28}
	acceleratedDone := burndown.Date{Year: 2027, Month: 10, Day: 28}
	examples := Examples(start)
	if len(examples) != 2 {
		t.Fatalf("examples = %d", len(examples))
	}

	standard := examples[0]
	accelerated := examples[1]
	if standard.Title != StandardTitle || accelerated.Title != AcceleratedTitle {
		t.Fatalf("titles = %q %q", standard.Title, accelerated.Title)
	}
	assertOpening(t, standard.Doc, start, first, 100_000)
	assertOpening(t, accelerated.Doc, start, first, 500_000)

	standardView := projectAt(t, standard.Doc, start)
	if standardView.Projected != openingBalance || standardView.Progress != 0 {
		t.Fatalf("standard today = %d progress %d", standardView.Projected, standardView.Progress)
	}
	if standardView.Completion == nil || *standardView.Completion != standardDone {
		t.Fatalf("standard completion = %v, want payment 102 on %s", standardView.Completion, standardDone)
	}
	assertNonNegative(t, standardView, standardDone)

	acceleratedView := projectAt(t, accelerated.Doc, start)
	if acceleratedView.Completion == nil || *acceleratedView.Completion != acceleratedDone {
		t.Fatalf("accelerated completion = %v, want payment 21 on %s", acceleratedView.Completion, acceleratedDone)
	}
	assertCappedFinalReduction(t, acceleratedView, acceleratedDone)

	missed := burndown.Date{Year: 2026, Month: 3, Day: 1}
	later := projectAt(t, standard.Doc, missed)
	if later.Projected != openingBalance {
		t.Fatalf("unconfirmed schedule changed today's balance to %d", later.Projected)
	}
	if later.Completion == nil || *later.Completion != (burndown.Date{Year: 2034, Month: 8, Day: 28}) {
		t.Fatalf("completion after a missed payment = %v", later.Completion)
	}
	laterFast := projectAt(t, accelerated.Doc, missed)
	if laterFast.Projected != openingBalance {
		t.Fatalf("accelerated unconfirmed schedule changed today's balance to %d", laterFast.Projected)
	}
	assertCappedFinalReduction(t, laterFast, burndown.Date{Year: 2027, Month: 11, Day: 28})

	leap := Examples(burndown.Date{Year: 2024, Month: 1, Day: 31})[0].Doc
	if leap.Schedules[0].FirstDate != (burndown.Date{Year: 2024, Month: 2, Day: 29}) {
		t.Fatalf("leap first date = %s", leap.Schedules[0].FirstDate)
	}
}

func assertOpening(t *testing.T, doc burndown.Document, start, first burndown.Date, reduction int64) {
	t.Helper()
	if doc.Unit != "USD" || doc.Scale != 2 || doc.StartAmount != openingBalance || doc.TargetAmount != 0 || doc.StartDate != start {
		t.Fatalf("document = %+v", doc)
	}
	if len(doc.Actuals) != 0 || len(doc.Schedules) != 1 || len(doc.Observations) != 1 {
		t.Fatalf("events = schedules %d actuals %d observations %d", len(doc.Schedules), len(doc.Actuals), len(doc.Observations))
	}
	if doc.Schedules[0].Amount != reduction || doc.Schedules[0].Cadence != burndown.CadenceMonthly || doc.Schedules[0].FirstDate != first {
		t.Fatalf("schedule = %+v", doc.Schedules[0])
	}
	if doc.Observations[0].Date != start || doc.Observations[0].Amount != openingBalance {
		t.Fatalf("observation = %+v", doc.Observations[0])
	}
	raw, err := doc.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	for _, forbidden := range []string{"completion", "percent", "days"} {
		if strings.Contains(text, forbidden) {
			t.Fatalf("stored document contains %s: %s", forbidden, text)
		}
	}
	if _, err := burndown.Parse(raw); err != nil {
		t.Fatal(err)
	}
}

func projectAt(t *testing.T, doc burndown.Document, asOf burndown.Date) burndown.Projection {
	t.Helper()
	view, err := burndown.Project(doc, asOf)
	if err != nil {
		t.Fatal(err)
	}
	if view.Completion == nil || view.DaysRemaining == nil || *view.DaysRemaining != asOf.DaysUntil(*view.Completion) {
		t.Fatalf("days = %v", view.DaysRemaining)
	}
	if !view.HasRecorded || view.Recorded != openingBalance || view.RecordedDate != doc.StartDate {
		t.Fatalf("recorded = %d %s", view.Recorded, view.RecordedDate)
	}
	return view
}

func assertNonNegative(t *testing.T, view burndown.Projection, completion burndown.Date) {
	t.Helper()
	if len(view.ForecastPoints) == 0 || view.ForecastPoints[len(view.ForecastPoints)-1].Amount != 0 {
		t.Fatalf("forecast end = %+v", view.ForecastPoints)
	}
	if view.ForecastPoints[len(view.ForecastPoints)-1].Date != completion {
		t.Fatalf("forecast end date = %s", view.ForecastPoints[len(view.ForecastPoints)-1].Date)
	}
	for _, point := range view.ForecastPoints {
		if point.Amount < 0 {
			t.Fatalf("negative forecast %+v", point)
		}
	}
}

func assertCappedFinalReduction(t *testing.T, view burndown.Projection, completion burndown.Date) {
	t.Helper()
	assertNonNegative(t, view, completion)
	if len(view.ForecastPoints) != 22 {
		t.Fatalf("forecast points = %d, want the baseline and all 21 payments", len(view.ForecastPoints))
	}
	before := view.ForecastPoints[len(view.ForecastPoints)-2]
	last := view.ForecastPoints[len(view.ForecastPoints)-1]
	if before.Amount != 200_000 || last.Amount != 0 || last.Date != completion {
		t.Fatalf("final step = %+v then %+v, want 200000 then 0", before, last)
	}
}
