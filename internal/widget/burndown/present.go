package burndown

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"personal-dashboard/internal/widget"
)

// CardModel is the display data for a Burndown card and detail summary.
type CardModel struct {
	ID            string
	Title         string
	Palette       string
	Amount        string
	Unit          string
	CardAmount    string
	CardUnit      string
	Days          string
	Completion    string
	Progress      int
	ProgressText  string
	Recorded      string
	ShortRecorded string
	Caption       string
	Legend        string
	Footnote      string
	RecordedLine  string
	ForecastLine  string
	ForecastFill  string
	RecordedDot   string
	ForecastStart string
	ForecastEnd   string
	Broken        bool
}

// FormModel is the Burndown create and edit form.
type FormModel struct {
	Token       string
	Heading     string
	Action      string
	Cancel      string
	IncludeType bool
	Title       string
	Unit        string
	Scale       string
	StartAmount string
	StartDate   string
	Target      string
	Schedules   []ScheduleField
	Errors      []widget.FieldError
	ScaleLocked bool
}

// ScheduleField is one schedule row in the form.
type ScheduleField struct {
	ID      string
	Amount  string
	Cadence string
	First   string
}

// cardModel builds the Burndown summary, including labels for missing values.
// Implements: UI-007, UI-008, UI-012, BD-011
// Spec: docs/specs/dashboard-design.md
func cardModel(item widget.Instance, asOf time.Time) CardModel {
	doc, err := Parse(item.Data)
	if err != nil {
		return brokenModel(item)
	}
	view, err := Project(doc, DateFrom(asOf))
	if err != nil {
		return brokenModel(item)
	}
	cardValue, cardUnit := cardAmount(view.Projected, doc.Scale, doc.Unit)
	model := CardModel{
		ID: item.ID, Title: item.Title, Palette: Palette(item.ID), Unit: doc.Unit,
		Amount: FormatMinor(view.Projected, doc.Scale), CardAmount: cardValue, CardUnit: cardUnit,
		Progress: view.Progress, ProgressText: fmt.Sprintf("%d%% complete", view.Progress),
		Footnote: "Projections include principal reductions only and exclude interest, escrow, fees, and other balance changes.",
		Days:     daysText(view), Completion: completionText(view),
		Recorded: recordedText(doc, view), ShortRecorded: shortRecorded(view),
		Caption: captionText(view), Legend: legendText(view),
	}
	model.RecordedLine, model.ForecastLine, model.RecordedDot, model.ForecastStart, model.ForecastEnd, model.ForecastFill = chartLines(view.RecordedPoints, view.ForecastPoints)
	return model
}

// cardAmount formats a homepage amount. Whole USD dollars use a dollar sign.
// Implements: UI-016
// Spec: docs/specs/dashboard-design.md
func cardAmount(amount int64, scale int, unit string) (string, string) {
	if !strings.EqualFold(unit, "USD") || scale != 2 {
		return FormatMinor(amount, scale), unit
	}
	sign := ""
	value := amount
	if value < 0 {
		sign = "-"
		value = -value
	}
	if value%100 == 0 {
		return sign + "$" + groupDigits(strconv.FormatInt(value/100, 10)), ""
	}
	return sign + "$" + FormatMinor(value, scale), ""
}

func brokenModel(item widget.Instance) CardModel {
	return CardModel{ID: item.ID, Title: item.Title, Palette: Palette(item.ID), Broken: true}
}

func daysText(view Projection) string {
	if view.TargetReached {
		return "Target reached"
	}
	if view.DaysRemaining == nil {
		return "No estimate"
	}
	return fmt.Sprintf("%d days remaining", *view.DaysRemaining)
}

func completionText(view Projection) string {
	if view.Completion == nil {
		return "No completion estimate"
	}
	if view.TargetReached {
		return "Reached on " + view.Completion.Display()
	}
	return "Estimated completion " + view.Completion.Display()
}

func shortRecorded(view Projection) string {
	if !view.HasRecorded {
		return "No balance recorded"
	}
	return "Recorded " + view.RecordedDate.Display()
}

func recordedText(doc Document, view Projection) string {
	if !view.HasRecorded {
		return "No balance recorded"
	}
	return "Latest recorded balance " + FormatMinor(view.Recorded, doc.Scale) + " " + doc.Unit + " on " + view.RecordedDate.Display()
}

func legendText(view Projection) string {
	recorded := len(view.RecordedPoints) > 0
	forecast := len(view.ForecastPoints) > 0
	switch {
	case recorded && forecast:
		return "Recorded / Projected"
	case recorded:
		return "Recorded"
	case forecast:
		return "Projected"
	default:
		return "No recorded history."
	}
}

func captionText(view Projection) string {
	recorded := len(view.RecordedPoints) > 0
	forecast := len(view.ForecastPoints) > 1
	switch {
	case recorded && forecast:
		return "Solid line shows recorded history. Dashed line shows the projected schedule."
	case recorded:
		return "Solid line shows recorded history. No projected schedule is drawn."
	case forecast:
		return "Dashed line shows the projected schedule. No recorded history."
	default:
		return "No recorded history."
	}
}

// Palette returns a stable accent name for a widget id.
// Palette chooses a stable accent from the widget id.
// Implements: UI-009
// Spec: docs/specs/dashboard-design.md
func Palette(id string) string {
	names := []string{"violet", "cyan", "pink", "green"}
	sum := 0
	for _, r := range id {
		sum += int(r)
	}
	return names[sum%len(names)]
}

// chartLines draws recorded history as a solid series and the forecast as a dashed series.
// Implements: UI-011
// Spec: docs/specs/dashboard-design.md
func chartLines(recorded, forecast []Point) (string, string, string, string, string, string) {
	all := append(append([]Point{}, recorded...), forecast...)
	if len(all) == 0 {
		return "", "", "", "", "", ""
	}
	minDate, maxDate := all[0].Date, all[0].Date
	minAmount, maxAmount := all[0].Amount, all[0].Amount
	for _, point := range all[1:] {
		if point.Date.Before(minDate) {
			minDate = point.Date
		}
		if point.Date.After(maxDate) {
			maxDate = point.Date
		}
		if point.Amount < minAmount {
			minAmount = point.Amount
		}
		if point.Amount > maxAmount {
			maxAmount = point.Amount
		}
	}
	line := func(points []Point) (string, string) {
		if len(points) == 0 {
			return "", ""
		}
		coords := make([]string, 0, len(points))
		for _, point := range points {
			coords = append(coords, strconv.Itoa(chartX(point.Date, minDate, maxDate))+","+strconv.Itoa(chartY(point.Amount, minAmount, maxAmount)))
		}
		if len(points) == 1 {
			return "", coords[0]
		}
		return strings.Join(coords, " "), ""
	}
	solid, solidDot := line(recorded)
	dashed, dashedDot := line(forecast)
	start, end := "", ""
	if dashed != "" {
		parts := strings.Fields(dashed)
		start = parts[0]
		end = parts[len(parts)-1]
	} else if dashedDot != "" {
		start = dashedDot
	}
	return solid, dashed, solidDot, start, end, fillUnder(dashed)
}

func fillUnder(line string) string {
	parts := strings.Fields(line)
	if len(parts) < 2 {
		return ""
	}
	firstX, _, _ := strings.Cut(parts[0], ",")
	lastX, _, _ := strings.Cut(parts[len(parts)-1], ",")
	return line + " " + lastX + ",56 " + firstX + ",56"
}

func chartX(date, minDate, maxDate Date) int {
	span := minDate.DaysUntil(maxDate)
	if span <= 0 {
		return 80
	}
	return 8 + minDate.DaysUntil(date)*144/span
}

func chartY(amount, minAmount, maxAmount int64) int {
	span := maxAmount - minAmount
	if span <= 0 {
		return 32
	}
	return 8 + int((maxAmount-amount)*48/span)
}

func formModel(view widget.FormView) FormModel {
	model := FormModel{
		Token: view.Token, Heading: view.Heading, Action: view.Action, Cancel: view.Cancel,
		IncludeType: view.IncludeType, Errors: view.Errors, Scale: "2", Target: "0",
	}
	if len(view.Errors) > 0 && view.Submitted != nil {
		model.Title = view.Submitted.Get("title")
		model.Unit = view.Submitted.Get("unit")
		model.Scale = view.Submitted.Get("scale")
		model.StartAmount = view.Submitted.Get("start_amount")
		model.StartDate = view.Submitted.Get("start_date")
		model.Target = view.Submitted.Get("target_amount")
		model.Schedules = submittedSchedules(view.Submitted)
		model.ScaleLocked = len(view.Existing) > 0
		return model
	}
	if len(view.Existing) > 0 {
		if doc, err := Parse(view.Existing); err == nil {
			model.Title = view.Title
			model.Unit = doc.Unit
			model.Scale = strconv.Itoa(doc.Scale)
			model.StartAmount = FormatInput(doc.StartAmount, doc.Scale)
			model.StartDate = doc.StartDate.String()
			model.Target = FormatInput(doc.TargetAmount, doc.Scale)
			model.ScaleLocked = true
			for _, schedule := range doc.Schedules {
				model.Schedules = append(model.Schedules, ScheduleField{
					ID: schedule.ID, Amount: FormatInput(schedule.Amount, doc.Scale),
					Cadence: schedule.Cadence, First: schedule.FirstDate.String(),
				})
			}
		}
	}
	if len(model.Schedules) == 0 {
		model.Schedules = []ScheduleField{{}}
	} else if len(model.Schedules) < 12 {
		model.Schedules = append(model.Schedules, ScheduleField{})
	}
	return model
}

func progressValue(progress int) string {
	if progress < 0 {
		progress = 0
	}
	if progress > 100 {
		progress = 100
	}
	return strconv.Itoa(progress)
}

func dotX(pair string) string {
	x, _, _ := strings.Cut(pair, ",")
	return x
}

func dotY(pair string) string {
	_, y, _ := strings.Cut(pair, ",")
	return y
}

func scheduleCount(doc Document) string {
	if len(doc.Schedules) == 0 {
		return "None"
	}
	return strconv.Itoa(len(doc.Schedules))
}

func countLabel(count int) string {
	return strconv.Itoa(count)
}

func invalidAttr(err string) string {
	if err != "" {
		return "true"
	}
	return "false"
}

func submittedSchedules(form map[string][]string) []ScheduleField {
	width := len(form["schedule_amount"])
	if len(form["schedule_cadence"]) > width {
		width = len(form["schedule_cadence"])
	}
	if len(form["schedule_first"]) > width {
		width = len(form["schedule_first"])
	}
	if width == 0 {
		return []ScheduleField{{}}
	}
	rows := make([]ScheduleField, 0, width)
	for i := 0; i < width; i++ {
		rows = append(rows, ScheduleField{ID: at(form["schedule_id"], i), Amount: at(form["schedule_amount"], i), Cadence: at(form["schedule_cadence"], i), First: at(form["schedule_first"], i)})
	}
	return rows
}
