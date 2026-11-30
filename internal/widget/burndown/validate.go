package burndown

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"personal-dashboard/internal/widget"
)

const maxTitle = 120

// Validate reads a create or edit submission. Existing actuals and observations are preserved.
// Implements: BD-003, BD-012, BD-015
// Spec: docs/specs/0002-burndown.md
func Validate(form url.Values, existing json.RawMessage, asOf time.Time) (string, json.RawMessage, []widget.FieldError) {
	today := DateFrom(asOf)
	var prior Document
	var hasPrior bool
	if len(bytesTrim(existing)) > 0 {
		parsed, err := Parse(existing)
		if err != nil {
			return "", nil, []widget.FieldError{{Field: "title", Message: "This widget could not be displayed."}}
		}
		prior = parsed
		hasPrior = true
	}
	title, titleErrs := validateTitle(form.Get("title"))
	unit, unitErrs := validateUnit(form.Get("unit"))
	scale, scaleErrs := validateScale(form.Get("scale"), hasPrior, prior.Scale)
	errs := append(titleErrs, append(unitErrs, scaleErrs...)...)
	startAmount, startKind := parseMinor(form.Get("start_amount"), scale)
	targetText := form.Get("target_amount")
	if strings.TrimSpace(targetText) == "" {
		targetText = "0"
	}
	targetAmount, targetKind := parseMinor(targetText, scale)
	startDate, startDateOK := ParseDate(strings.TrimSpace(form.Get("start_date")))
	errs = append(errs, amountErrors("start_amount", startKind)...)
	errs = append(errs, amountErrors("target_amount", targetKind)...)
	if !startDateOK {
		errs = append(errs, widget.FieldError{Field: "start_date", Message: "Enter a date as YYYY-MM-DD."})
	}
	if startKind == amountOK && targetKind == amountOK && targetAmount > startAmount {
		errs = append(errs, widget.FieldError{Field: "target_amount", Message: "Enter a target at or below the starting amount."})
	}
	schedules, scheduleErrs := schedulesFromForm(form, scale, startDate, startDateOK)
	errs = append(errs, scheduleErrs...)
	if hasPrior && startDateOK {
		for _, actual := range prior.Actuals {
			if actual.Date.Before(startDate) {
				errs = append(errs, widget.FieldError{Field: "start_date", Message: "Enter a start date on or before recorded events."})
				break
			}
		}
		for _, observation := range prior.Observations {
			if observation.Date.Before(startDate) {
				errs = append(errs, widget.FieldError{Field: "start_date", Message: "Enter a start date on or before recorded events."})
				break
			}
		}
	}
	if len(errs) > 0 {
		return "", nil, errs
	}
	doc := Document{
		Unit: unit, Scale: scale, StartAmount: startAmount, StartDate: startDate, TargetAmount: targetAmount,
		Schedules: schedules,
	}
	if hasPrior {
		doc.Actuals = prior.Actuals
		doc.Observations = prior.Observations
		if removedLinkedSchedule(prior.Schedules, schedules, doc.Actuals) {
			return "", nil, []widget.FieldError{{Field: "schedule_amount", Message: "Keep a schedule that has a recorded reduction."}}
		}
	}
	for _, actual := range doc.Actuals {
		if actual.Date.After(today) || (!actual.OccurrenceDate.IsZero() && actual.OccurrenceDate.After(today)) {
			return "", nil, []widget.FieldError{{Field: "start_date", Message: "Enter a date that is not in the future."}}
		}
	}
	raw, err := doc.Marshal()
	if err != nil {
		return "", nil, []widget.FieldError{{Field: "title", Message: "The form could not be read."}}
	}
	return title, raw, nil
}

func bytesTrim(data []byte) []byte {
	return []byte(strings.TrimSpace(string(data)))
}

func validateTitle(value string) (string, []widget.FieldError) {
	if !utf8.ValidString(value) || hasControls(value) {
		return "", []widget.FieldError{{Field: "title", Message: "Enter the title as plain text."}}
	}
	value = strings.TrimSpace(value)
	if value == "" {
		return "", []widget.FieldError{{Field: "title", Message: "Enter a title."}}
	}
	if utf8.RuneCountInString(value) > maxTitle {
		return "", []widget.FieldError{{Field: "title", Message: "Use 120 characters or fewer for the title."}}
	}
	return value, nil
}

func validateUnit(value string) (string, []widget.FieldError) {
	if !utf8.ValidString(value) {
		return "", []widget.FieldError{{Field: "unit", Message: "Use letters, numbers, and spaces for the unit."}}
	}
	value = strings.TrimSpace(value)
	if value == "" {
		return "", []widget.FieldError{{Field: "unit", Message: "Enter a unit."}}
	}
	if utf8.RuneCountInString(value) > 16 {
		return "", []widget.FieldError{{Field: "unit", Message: "Use letters, numbers, and spaces for the unit."}}
	}
	for _, r := range value {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || strings.ContainsRune(" ._%-", r) {
			continue
		}
		return "", []widget.FieldError{{Field: "unit", Message: "Use letters, numbers, and spaces for the unit."}}
	}
	return value, nil
}

func validateScale(value string, hasPrior bool, prior int) (int, []widget.FieldError) {
	value = strings.TrimSpace(value)
	if value == "" {
		value = "2"
	}
	if len(value) != 1 || value[0] < '0' || value[0] > '4' {
		return 0, []widget.FieldError{{Field: "scale", Message: "Choose a scale from 0 to 4."}}
	}
	scale := int(value[0] - '0')
	if hasPrior && scale != prior {
		return prior, []widget.FieldError{{Field: "scale", Message: "Scale cannot change after the widget is created."}}
	}
	return scale, nil
}

func amountErrors(field string, kind amountKind) []widget.FieldError {
	switch kind {
	case amountOK:
		return nil
	case amountMissing, amountInvalid:
		return []widget.FieldError{{Field: field, Message: "Enter an amount."}}
	case amountScale:
		return []widget.FieldError{{Field: field, Message: "Use at most the selected decimal places."}}
	case amountNegative:
		return []widget.FieldError{{Field: field, Message: "Enter zero or a positive amount."}}
	default:
		return []widget.FieldError{{Field: field, Message: "Enter an amount."}}
	}
}

func schedulesFromForm(form url.Values, scale int, start Date, startOK bool) ([]Schedule, []widget.FieldError) {
	amounts := form["schedule_amount"]
	cadences := form["schedule_cadence"]
	firsts := form["schedule_first"]
	ids := form["schedule_id"]
	width := len(amounts)
	if len(cadences) > width {
		width = len(cadences)
	}
	if len(firsts) > width {
		width = len(firsts)
	}
	if len(ids) > width {
		width = len(ids)
	}
	var schedules []Schedule
	var errs []widget.FieldError
	for i := 0; i < width; i++ {
		amountText := at(amounts, i)
		cadence := strings.TrimSpace(at(cadences, i))
		firstText := strings.TrimSpace(at(firsts, i))
		id := strings.TrimSpace(at(ids, i))
		if strings.TrimSpace(amountText) == "" && cadence == "" && firstText == "" {
			continue
		}
		amount, kind := parseMinor(amountText, scale)
		if kind != amountOK {
			errs = append(errs, amountErrors("schedule_amount", kind)...)
			continue
		}
		if amount <= 0 {
			errs = append(errs, widget.FieldError{Field: "schedule_amount", Message: "Enter a reduction greater than zero."})
			continue
		}
		if !validCadence(cadence) {
			errs = append(errs, widget.FieldError{Field: "schedule_cadence", Message: "Choose a weekly, biweekly, or monthly reduction."})
			continue
		}
		first, ok := ParseDate(firstText)
		if !ok {
			errs = append(errs, widget.FieldError{Field: "schedule_first", Message: "Enter a date as YYYY-MM-DD."})
			continue
		}
		if startOK && first.Before(start) {
			errs = append(errs, widget.FieldError{Field: "schedule_first", Message: "Enter a date on or after the start date."})
			continue
		}
		if id == "" {
			next, err := newID()
			if err != nil {
				errs = append(errs, widget.FieldError{Field: "schedule_amount", Message: "The form could not be read."})
				continue
			}
			id = next
		}
		schedules = append(schedules, Schedule{ID: id, Amount: amount, Cadence: cadence, FirstDate: first})
	}
	if len(schedules) > 12 {
		errs = append(errs, widget.FieldError{Field: "schedule_amount", Message: "Use 12 scheduled reductions or fewer."})
	}
	return schedules, errs
}

func at(values []string, index int) string {
	if index < 0 || index >= len(values) {
		return ""
	}
	return values[index]
}

func removedLinkedSchedule(prior, next []Schedule, actuals []Actual) bool {
	keep := map[string]bool{}
	for _, schedule := range next {
		keep[schedule.ID] = true
	}
	for _, actual := range actuals {
		if actual.ScheduleID != "" && !keep[actual.ScheduleID] {
			had := false
			for _, schedule := range prior {
				if schedule.ID == actual.ScheduleID {
					had = true
				}
			}
			if had {
				return true
			}
		}
	}
	return false
}

func hasControls(value string) bool {
	for _, r := range value {
		if unicode.IsControl(r) {
			return true
		}
	}
	return false
}

func newID() (string, error) {
	var buf [16]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return "", err
	}
	buf[6] = (buf[6] & 0x0f) | 0x40
	buf[8] = (buf[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", buf[0:4], buf[4:6], buf[6:8], buf[8:10], buf[10:16]), nil
}
