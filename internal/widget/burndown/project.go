package burndown

import (
	"fmt"
	"sort"
	"strconv"
)

// Projection is the as-of view of a Burndown. Forecasts exclude interest and other increases.
type Projection struct {
	AsOf           Date
	NotStarted     bool
	Projected      int64
	TargetReached  bool
	HasRecorded    bool
	Recorded       int64
	RecordedDate   Date
	Progress       int
	Completion     *Date
	DaysRemaining  *int
	RecordedPoints []Point
	ForecastPoints []Point
}

// Point is one chart coordinate in minor units.
type Point struct {
	Date   Date
	Amount int64
}

type occurrence struct {
	ScheduleID string
	Date       Date
	Amount     int64
}

// Project calculates the forecast as of the supplied date. It does not read the clock.
// Implements: BD-004, BD-005, BD-006, BD-007, BD-008, BD-009, BD-010, BD-011
// Spec: docs/specs/0002-burndown.md
func Project(doc Document, asOf Date) (Projection, error) {
	if err := doc.invariant(); err != nil {
		return Projection{}, err
	}
	recorded, recordedDate, hasRecorded := latestObservation(doc, asOf)
	baselineDate := doc.StartDate.AddDays(-1)
	baseline := doc.StartAmount
	if hasRecorded {
		baseline = recorded
		baselineDate = recordedDate
	}
	projected := baseline
	reachedOn := (*Date)(nil)
	if !hasRecorded && asOf.Before(doc.StartDate) {
		projected = doc.StartAmount
	} else if projected <= doc.TargetAmount {
		when := doc.StartDate
		if hasRecorded {
			when = recordedDate
		}
		reachedOn = &when
		if projected < doc.TargetAmount && !hasRecorded {
			projected = doc.TargetAmount
		}
	} else {
		for _, actual := range orderedActuals(doc) {
			if !actual.Date.After(baselineDate) || actual.Date.After(asOf) || actual.Date.Before(doc.StartDate) {
				continue
			}
			if observationOn(doc, actual.Date) {
				continue
			}
			projected = reduce(projected, actual.Amount, doc.TargetAmount)
			if projected <= doc.TargetAmount {
				when := actual.Date
				reachedOn = &when
				break
			}
		}
	}

	view := Projection{
		AsOf: asOf, NotStarted: asOf.Before(doc.StartDate) && !hasRecorded,
		Projected: projected, HasRecorded: hasRecorded, Recorded: recorded, RecordedDate: recordedDate,
		Progress: progress(doc.StartAmount, doc.TargetAmount, projected), TargetReached: projected <= doc.TargetAmount,
		RecordedPoints: recordedPoints(doc, asOf),
	}
	if reachedOn != nil {
		view.Completion = reachedOn
		zero := 0
		view.DaysRemaining = &zero
		view.TargetReached = true
	} else if projected > doc.TargetAmount {
		if completion, ok := forecastCompletion(doc, asOf, projected); ok {
			view.Completion = &completion
			days := asOf.DaysUntil(completion)
			if days < 0 {
				days = 0
			}
			view.DaysRemaining = &days
		}
	}
	view.ForecastPoints = forecastPoints(doc, asOf, projected, view.Completion)
	return view, nil
}

func (doc Document) invariant() error {
	if doc.StartAmount < 0 || doc.TargetAmount < 0 || doc.TargetAmount > doc.StartAmount {
		return fmt.Errorf("invalid amounts")
	}
	for _, schedule := range doc.Schedules {
		if schedule.Amount <= 0 || !validCadence(schedule.Cadence) {
			return fmt.Errorf("invalid schedule")
		}
	}
	for _, actual := range doc.Actuals {
		if actual.Amount <= 0 {
			return fmt.Errorf("invalid actual")
		}
	}
	return nil
}

func latestObservation(doc Document, asOf Date) (int64, Date, bool) {
	var found Observation
	ok := false
	for _, observation := range doc.Observations {
		if observation.Date.After(asOf) {
			continue
		}
		if !ok || observation.Date.After(found.Date) {
			found = observation
			ok = true
		}
	}
	if !ok {
		return 0, Date{}, false
	}
	return found.Amount, found.Date, true
}

func observationOn(doc Document, date Date) bool {
	for _, observation := range doc.Observations {
		if observation.Date.Equal(date) {
			return true
		}
	}
	return false
}

func orderedActuals(doc Document) []Actual {
	items := append([]Actual(nil), doc.Actuals...)
	sort.Slice(items, func(i, j int) bool {
		if cmp := items[i].Date.Compare(items[j].Date); cmp != 0 {
			return cmp < 0
		}
		return items[i].ID < items[j].ID
	})
	return items
}

func reduce(remaining, amount, target int64) int64 {
	if remaining <= target {
		return remaining
	}
	room := remaining - target
	if amount >= room {
		return target
	}
	return remaining - amount
}

func progress(start, target, projected int64) int {
	span := start - target
	if span <= 0 {
		return 100
	}
	done := start - projected
	if done < 0 {
		return 0
	}
	if done > span {
		return 100
	}
	return int(done * 100 / span)
}

func confirmedOccurrences(doc Document, asOf Date) map[string]bool {
	confirmed := map[string]bool{}
	for _, actual := range doc.Actuals {
		if actual.ScheduleID == "" || actual.OccurrenceDate.IsZero() || actual.Date.After(asOf) {
			continue
		}
		confirmed[actual.ScheduleID+"|"+actual.OccurrenceDate.String()] = true
	}
	return confirmed
}

func forecastCompletion(doc Document, asOf Date, projected int64) (Date, bool) {
	remaining := projected
	limit := asOf.AddDays(36500)
	count := 0
	for _, event := range futureOccurrences(doc, asOf, limit) {
		count++
		if count > 6000 {
			return Date{}, false
		}
		remaining = reduce(remaining, event.Amount, doc.TargetAmount)
		if remaining <= doc.TargetAmount {
			return event.Date, true
		}
	}
	return Date{}, false
}

func futureOccurrences(doc Document, asOf, limit Date) []occurrence {
	confirmed := confirmedOccurrences(doc, asOf)
	var events []occurrence
	for _, schedule := range doc.Schedules {
		for _, event := range scheduleOccurrences(schedule, asOf, limit) {
			if confirmed[event.ScheduleID+"|"+event.Date.String()] {
				continue
			}
			events = append(events, event)
		}
	}
	sort.Slice(events, func(i, j int) bool {
		if cmp := events[i].Date.Compare(events[j].Date); cmp != 0 {
			return cmp < 0
		}
		return events[i].ScheduleID < events[j].ScheduleID
	})
	return events
}

func scheduleOccurrences(schedule Schedule, after, limit Date) []occurrence {
	var events []occurrence
	switch schedule.Cadence {
	case CadenceWeekly, CadenceBiweekly:
		step := 7
		if schedule.Cadence == CadenceBiweekly {
			step = 14
		}
		date := schedule.FirstDate
		if !date.After(after) {
			gap := date.DaysUntil(after)
			jumps := gap / step
			date = date.AddDays(jumps * step)
			if !date.After(after) {
				date = date.AddDays(step)
			}
		}
		for !date.After(limit) && len(events) < 6000 {
			if !date.Before(schedule.FirstDate) {
				events = append(events, occurrence{ScheduleID: schedule.ID, Date: date, Amount: schedule.Amount})
			}
			date = date.AddDays(step)
		}
	default:
		for index := 0; index < 6000; index++ {
			date := MonthlyDate(schedule.FirstDate, index)
			if date.After(limit) {
				break
			}
			if date.After(after) {
				events = append(events, occurrence{ScheduleID: schedule.ID, Date: date, Amount: schedule.Amount})
			}
		}
	}
	return events
}

func recordedPoints(doc Document, asOf Date) []Point {
	dates := map[string]Date{}
	for _, actual := range doc.Actuals {
		if !actual.Date.Before(doc.StartDate) && !actual.Date.After(asOf) {
			dates[actual.Date.String()] = actual.Date
		}
	}
	for _, observation := range doc.Observations {
		if !observation.Date.After(asOf) {
			dates[observation.Date.String()] = observation.Date
		}
	}
	if len(dates) == 0 {
		return nil
	}
	ordered := make([]Date, 0, len(dates))
	for _, date := range dates {
		ordered = append(ordered, date)
	}
	sort.Slice(ordered, func(i, j int) bool { return ordered[i].Before(ordered[j]) })
	points := []Point{{Date: doc.StartDate, Amount: doc.StartAmount}}
	running := doc.StartAmount
	for _, date := range ordered {
		if observation, ok := observationAmount(doc, date); ok {
			running = observation
		} else {
			for _, actual := range doc.Actuals {
				if actual.Date.Equal(date) {
					running = reduce(running, actual.Amount, doc.TargetAmount)
				}
			}
		}
		points = append(points, Point{Date: date, Amount: running})
	}
	return points
}

func observationAmount(doc Document, date Date) (int64, bool) {
	for _, observation := range doc.Observations {
		if observation.Date.Equal(date) {
			return observation.Amount, true
		}
	}
	return 0, false
}

func forecastPoints(doc Document, asOf Date, projected int64, completion *Date) []Point {
	start := asOf
	amount := projected
	if asOf.Before(doc.StartDate) {
		start = doc.StartDate
		amount = doc.StartAmount
	}
	points := []Point{{Date: start, Amount: amount}}
	limit := asOf.AddDays(365 * 3)
	if completion != nil && completion.Before(limit) {
		limit = *completion
	}
	remaining := amount
	for _, event := range futureOccurrences(doc, start, limit) {
		if !event.Date.After(start) {
			continue
		}
		remaining = reduce(remaining, event.Amount, doc.TargetAmount)
		points = append(points, Point{Date: event.Date, Amount: remaining})
		if len(points) >= 24 {
			break
		}
	}
	if completion != nil && completion.After(points[len(points)-1].Date) {
		points = append(points, Point{Date: *completion, Amount: doc.TargetAmount})
	}
	return points
}

func strconvFormat(value int64) string {
	return strconv.FormatInt(value, 10)
}
