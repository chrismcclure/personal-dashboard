// Package demo holds the approved synthetic Burndown examples.
// Generic Burndown calculation and rendering stay in internal/widget/burndown.
package demo

import (
	"personal-dashboard/internal/widget"
	"personal-dashboard/internal/widget/burndown"
)

const (
	// StandardTitle is the approved slower principal-reduction example.
	StandardTitle = "Demo Mortgage — Standard"
	// AcceleratedTitle is the approved faster principal-reduction example.
	AcceleratedTitle = "Demo Mortgage — Accelerated"

	openingBalance       int64 = 10_200_000
	standardReduction    int64 = 100_000
	acceleratedReduction int64 = 500_000
)

// Example is one approved demo widget before it is stored.
type Example struct {
	Title string
	Doc   burndown.Document
}

// Examples builds the two approved demos for a fixed civil start date.
// The schedule amount stays the full monthly reduction. The engine caps the
// final projected step at the target. Completion is not stored.
// Implements: DATA-007
// Spec: docs/specs/architecture.md
func Examples(start burndown.Date) []Example {
	first := burndown.MonthlyDate(start, 1)
	return []Example{
		{Title: StandardTitle, Doc: mortgage(start, first, standardReduction)},
		{Title: AcceleratedTitle, Doc: mortgage(start, first, acceleratedReduction)},
	}
}

// Instances returns stored-widget values for Examples. The JSON is the
// ordinary Burndown document, with no completion date or percentage.
func Instances(start burndown.Date) ([]widget.Instance, error) {
	examples := Examples(start)
	items := make([]widget.Instance, len(examples))
	for i, example := range examples {
		raw, err := example.Doc.Marshal()
		if err != nil {
			return nil, err
		}
		if _, err := burndown.Parse(raw); err != nil {
			return nil, err
		}
		items[i] = widget.Instance{Type: burndown.TypeID, Title: example.Title, Data: raw}
	}
	more, err := moreInstances(start)
	if err != nil {
		return nil, err
	}
	return append(items, more...), nil
}

func mortgage(start, first burndown.Date, reduction int64) burndown.Document {
	return burndown.Document{
		Unit:         "USD",
		Scale:        2,
		StartAmount:  openingBalance,
		StartDate:    start,
		TargetAmount: 0,
		Schedules: []burndown.Schedule{{
			ID:        "principal",
			Amount:    reduction,
			Cadence:   burndown.CadenceMonthly,
			FirstDate: first,
		}},
		Observations: []burndown.Observation{{
			ID:     "opening",
			Date:   start,
			Amount: openingBalance,
		}},
	}
}
