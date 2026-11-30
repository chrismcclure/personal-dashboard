package civil

import (
	"testing"
	"time"
)

// Verifies: STK-003, CD-003
func TestCivilDatesUseTheCalendar(t *testing.T) {
	loc, err := time.LoadLocation("America/Chicago")
	if err != nil {
		t.Fatal(err)
	}
	evening := time.Date(2026, 3, 8, 22, 30, 0, 0, loc)
	if got := From(evening); got != (Date{2026, 3, 8}) {
		t.Fatalf("chicago date = %s", got)
	}
	if got := From(evening.UTC()); got != (Date{2026, 3, 9}) {
		t.Fatalf("utc date = %s", got)
	}
	feb28 := Date{2024, 2, 28}
	if feb28.AddDays(1) != (Date{2024, 2, 29}) || feb28.AddDays(2) != (Date{2024, 3, 1}) {
		t.Fatal("leap day was skipped")
	}
	if feb28.DaysUntil(Date{2024, 3, 1}) != 2 {
		t.Fatal("leap span is not two calendar days")
	}
	if _, ok := Parse("2023-02-29"); ok {
		t.Fatal("accepted a non-leap day")
	}
	if Phrase(1, "to go") != "1 day to go" || Phrase(2, "ago") != "2 days ago" {
		t.Fatal("phrase pluralization")
	}
}
