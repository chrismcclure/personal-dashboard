package demo

import (
	"time"

	"personal-dashboard/internal/widget"
	"personal-dashboard/internal/widget/burndown"
	"personal-dashboard/internal/widget/civil"
	"personal-dashboard/internal/widget/countdown"
	"personal-dashboard/internal/widget/decision"
	"personal-dashboard/internal/widget/streak"
	"personal-dashboard/internal/widget/tally"
)

const (
	// ReadingTitle is the approved streak example.
	ReadingTitle = "Demo — Daily Reading"
	// GetawayTitle is the approved countdown example.
	GetawayTitle = "Demo — Mountain Getaway"
	// FocusExperimentTitle is the approved decision example.
	FocusExperimentTitle = "Demo — Morning Focus Experiment"
	// SessionsTitle is the approved tally example.
	SessionsTitle = "Demo — Focus Sessions"

	readingCommitment = "Read for at least 15 minutes each day."
	getawayText       = "A fictional trip to demonstrate the countdown."
	focusCommitment   = "Spend the first 30 minutes of each weekday on one important task before opening messages."
	focusCriteria     = "Review whether the routine helped me finish important work and whether I want to continue."
)

// MoreInstances returns the four approved non-Burndown demos for one seed date.
// Implements: DATA-009
// Spec: docs/specs/architecture.md
func MoreInstances(start burndown.Date) ([]widget.Instance, error) {
	return moreInstances(start)
}

func moreInstances(start burndown.Date) ([]widget.Instance, error) {
	seed := civil.Date{Year: start.Year, Month: start.Month, Day: start.Day}
	at := time.Date(seed.Year, time.Month(seed.Month), seed.Day, 0, 0, 0, 0, time.UTC)
	goal := 30
	examples := []struct {
		title string
		kind  string
		raw   []byte
		err   error
	}{}
	streakRaw, err := (streak.Document{Description: readingCommitment, CurrentStart: seed.AddDays(-11)}).Marshal()
	if err != nil {
		return nil, err
	}
	countRaw, err := (countdown.Document{Description: getawayText, Target: seed.AddDays(45)}).Marshal()
	if err != nil {
		return nil, err
	}
	decisionRaw, err := (decision.Document{
		Commitment: focusCommitment, Criteria: focusCriteria, Start: seed.AddDays(-7), Review: seed.AddDays(14),
	}).Marshal()
	if err != nil {
		return nil, err
	}
	tallyDoc, err := tally.Opening("sessions", 12, &goal, tally.DemoOpenNote, at)
	if err != nil {
		return nil, err
	}
	tallyRaw, err := tallyDoc.Marshal()
	if err != nil {
		return nil, err
	}
	examples = []struct {
		title string
		kind  string
		raw   []byte
		err   error
	}{
		{ReadingTitle, streak.TypeID, streakRaw, nil},
		{GetawayTitle, countdown.TypeID, countRaw, nil},
		{FocusExperimentTitle, decision.TypeID, decisionRaw, nil},
		{SessionsTitle, tally.TypeID, tallyRaw, nil},
	}
	items := make([]widget.Instance, 0, len(examples))
	for _, example := range examples {
		if _, err := parseKnown(example.kind, example.raw); err != nil {
			return nil, err
		}
		items = append(items, widget.Instance{Type: example.kind, Title: example.title, Data: example.raw})
	}
	return items, nil
}

func parseKnown(kind string, raw []byte) (any, error) {
	switch kind {
	case streak.TypeID:
		return streak.Parse(raw)
	case countdown.TypeID:
		return countdown.Parse(raw)
	case decision.TypeID:
		return decision.Parse(raw)
	default:
		return tally.Parse(raw)
	}
}
