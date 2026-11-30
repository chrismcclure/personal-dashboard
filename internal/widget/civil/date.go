// Package civil counts calendar dates without reading the clock.
package civil

import (
	"fmt"
	"time"
)

// Date is a year, month, and day in the location of the time it came from.
type Date struct {
	Year  int
	Month int
	Day   int
}

// From returns the civil date of value in value's location.
// Implements: STK-003, CD-003, DC-003
// Spec: docs/specs/0003-more-widgets.md
func From(value time.Time) Date {
	year, month, day := value.Date()
	return Date{Year: year, Month: int(month), Day: day}
}

// Parse reads YYYY-MM-DD and rejects dates the calendar does not contain.
func Parse(value string) (Date, bool) {
	parsed, err := time.Parse(time.DateOnly, value)
	if err != nil || parsed.Format(time.DateOnly) != value {
		return Date{}, false
	}
	return Date{Year: parsed.Year(), Month: int(parsed.Month()), Day: parsed.Day()}, true
}

func (d Date) String() string {
	return fmt.Sprintf("%04d-%02d-%02d", d.Year, d.Month, d.Day)
}

func (d Date) Display() string {
	return d.utc().Format("2 Jan 2006")
}

func (d Date) utc() time.Time {
	return time.Date(d.Year, time.Month(d.Month), d.Day, 0, 0, 0, 0, time.UTC)
}

func (d Date) Compare(other Date) int {
	if d.Year != other.Year {
		return d.Year - other.Year
	}
	if d.Month != other.Month {
		return d.Month - other.Month
	}
	return d.Day - other.Day
}

func (d Date) Before(other Date) bool { return d.Compare(other) < 0 }
func (d Date) After(other Date) bool  { return d.Compare(other) > 0 }
func (d Date) Equal(other Date) bool  { return d.Compare(other) == 0 }

// AddDays returns the civil date n calendar days away.
func (d Date) AddDays(days int) Date {
	next := d.utc().AddDate(0, 0, days)
	return Date{Year: next.Year(), Month: int(next.Month()), Day: next.Day()}
}

// DaysUntil returns the civil days from d to other. A later date is positive.
func (d Date) DaysUntil(other Date) int {
	return int(other.utc().Sub(d.utc()).Hours() / 24)
}

// Phrase formats a calendar-day count. One uses singular.
func Phrase(n int, suffix string) string {
	if n < 0 {
		n = -n
	}
	unit := "days"
	if n == 1 {
		unit = "day"
	}
	if suffix == "" {
		return fmt.Sprintf("%d %s", n, unit)
	}
	return fmt.Sprintf("%d %s %s", n, unit, suffix)
}
