package burndown

import (
	"fmt"
	"time"
)

// Date is a civil date. Calculations compare these values and never a clock reading.
type Date struct {
	Year  int
	Month int
	Day   int
}

func DateFrom(value time.Time) Date {
	utc := value.UTC()
	return Date{Year: utc.Year(), Month: int(utc.Month()), Day: utc.Day()}
}

func ParseDate(value string) (Date, bool) {
	parsed, err := time.Parse(time.DateOnly, value)
	if err != nil || parsed.Format(time.DateOnly) != value {
		return Date{}, false
	}
	return Date{Year: parsed.Year(), Month: int(parsed.Month()), Day: parsed.Day()}, true
}

func (d Date) IsZero() bool {
	return d.Year == 0 && d.Month == 0 && d.Day == 0
}

func (d Date) String() string {
	return fmt.Sprintf("%04d-%02d-%02d", d.Year, d.Month, d.Day)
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

func (d Date) Time() time.Time {
	return time.Date(d.Year, time.Month(d.Month), d.Day, 0, 0, 0, 0, time.UTC)
}

func (d Date) AddDays(days int) Date {
	return DateFrom(d.Time().AddDate(0, 0, days))
}

func (d Date) DaysUntil(other Date) int {
	return int(other.Time().Sub(d.Time()).Hours() / 24)
}

func (d Date) Display() string {
	return d.Time().Format("2 Jan 2006")
}

// MonthlyDate returns the monthly occurrence index months after anchor.
// The day is the anchor day, clamped to the last day of a shorter month.
// MonthlyDate returns one monthly occurrence, clamping short months and leap days.
// Implements: BD-009
// Spec: docs/specs/0002-burndown.md
func MonthlyDate(anchor Date, index int) Date {
	monthIndex := anchor.Month - 1 + index
	year := anchor.Year + monthIndex/12
	month := monthIndex % 12
	if month < 0 {
		month += 12
		year--
	}
	month++
	day := anchor.Day
	last := daysInMonth(year, month)
	if day > last {
		day = last
	}
	return Date{Year: year, Month: month, Day: day}
}

func daysInMonth(year, month int) int {
	return time.Date(year, time.Month(month)+1, 0, 0, 0, 0, 0, time.UTC).Day()
}
