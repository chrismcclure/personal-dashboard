package burndown

import "testing"

// Verifies: UI-016
func TestCardAmountUsesDollarsForWholeUSD(t *testing.T) {
	amount, unit := cardAmount(10200000, 2, "USD")
	if amount != "$102,000" || unit != "" {
		t.Fatalf("whole dollars = %q %q", amount, unit)
	}
	cents, unit := cardAmount(10200050, 2, "USD")
	if cents != "$102,000.50" || unit != "" {
		t.Fatalf("cents = %q %q", cents, unit)
	}
	pages, unit := cardAmount(1200, 0, "pages")
	if pages != "1,200" || unit != "pages" {
		t.Fatalf("other unit = %q %q", pages, unit)
	}
}

// Verifies: UI-011
func TestChartKeepsOneRecordedPoint(t *testing.T) {
	recorded := []Point{{Date: Date{Year: 2026, Month: 3, Day: 1}, Amount: 8000}}
	forecast := []Point{
		{Date: Date{Year: 2026, Month: 3, Day: 1}, Amount: 8000},
		{Date: Date{Year: 2026, Month: 6, Day: 1}, Amount: 0},
	}
	solid, dashed, dot, start, end, fill := chartLines(recorded, forecast)
	if solid != "" || dot == "" || dashed == "" || start == "" || end == "" || fill == "" {
		t.Fatalf("solid=%q dashed=%q dot=%q start=%q end=%q fill=%q", solid, dashed, dot, start, end, fill)
	}
}
