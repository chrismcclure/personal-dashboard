package streak

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"personal-dashboard/internal/widget"
	"personal-dashboard/internal/widget/civil"
)

const (
	TypeID   = "streak"
	typeName = "Streak"
	typeDesc = "Count calendar days since a start date, with an explicit reset."

	checkinNote = "Calendar days since the start. This is not a daily check-in."
	cardNote    = "Since start · no check-ins"
	maxTitle    = 120
	maxText     = 2000
	maxNote     = 500
)

// Document is one Streak. Runs are archived. The current start is the active run.
type Document struct {
	Description  string
	CurrentStart civil.Date
	Runs         []Run
}

// Run is an archived streak. End is the reset date and belongs to the next run.
type Run struct {
	Start civil.Date
	End   civil.Date
	Note  string
}

type documentFile struct {
	Description  string    `json:"description"`
	CurrentStart string    `json:"current_start"`
	Runs         []runFile `json:"runs"`
}

type runFile struct {
	Start string `json:"start"`
	End   string `json:"end"`
	Note  string `json:"note,omitempty"`
}

// Parse decodes a Streak document and rejects unknown fields.
// Implements: STK-002
// Spec: docs/specs/0003-more-widgets.md
func Parse(data []byte) (Document, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	var file documentFile
	if err := decoder.Decode(&file); err != nil {
		return Document{}, err
	}
	if decoder.More() {
		return Document{}, errors.New("extra json")
	}
	start, ok := civil.Parse(file.CurrentStart)
	if !ok {
		return Document{}, errors.New("invalid start")
	}
	doc := Document{Description: file.Description, CurrentStart: start, Runs: []Run{}}
	for _, run := range file.Runs {
		item, ok := parseRun(run)
		if !ok {
			return Document{}, errors.New("invalid run")
		}
		doc.Runs = append(doc.Runs, item)
	}
	return doc, nil
}

func parseRun(file runFile) (Run, bool) {
	start, ok := civil.Parse(file.Start)
	if !ok {
		return Run{}, false
	}
	end, ok := civil.Parse(file.End)
	if !ok || end.Before(start) {
		return Run{}, false
	}
	return Run{Start: start, End: end, Note: file.Note}, true
}

func (doc Document) Marshal() ([]byte, error) {
	file := documentFile{
		Description: doc.Description, CurrentStart: doc.CurrentStart.String(), Runs: []runFile{},
	}
	for _, run := range doc.Runs {
		file.Runs = append(file.Runs, runFile{Start: run.Start.String(), End: run.End.String(), Note: run.Note})
	}
	return json.Marshal(file)
}

// CurrentDays includes the start date. A future start has no positive count.
// Implements: STK-003
// Spec: docs/specs/0003-more-widgets.md
func CurrentDays(doc Document, asOf time.Time) (int, bool) {
	today := civil.From(asOf)
	if doc.CurrentStart.After(today) {
		return 0, false
	}
	return doc.CurrentStart.DaysUntil(today) + 1, true
}

// ArchivedDays excludes the reset date, which belongs to the new run.
// Implements: STK-004
// Spec: docs/specs/0003-more-widgets.md
func ArchivedDays(run Run) int {
	return run.Start.DaysUntil(run.End)
}

// Longest is the longer of the current run and every archived run.
// Implements: STK-004
// Spec: docs/specs/0003-more-widgets.md
func Longest(doc Document, asOf time.Time) int {
	best, _ := CurrentDays(doc, asOf)
	for _, run := range doc.Runs {
		if days := ArchivedDays(run); days > best {
			best = days
		}
	}
	return best
}

// Reset archives the current run and starts today. The reset date is not part of the archive.
// Implements: STK-004
// Spec: docs/specs/0003-more-widgets.md
func Reset(doc Document, asOf time.Time, note string) Document {
	today := civil.From(asOf)
	doc.Runs = append(append([]Run{}, doc.Runs...), Run{Start: doc.CurrentStart, End: today, Note: strings.TrimSpace(note)})
	doc.CurrentStart = today
	return doc
}

func DayLabel(days int) string {
	return civil.Phrase(days, "")
}

// Validate reads a create or edit form. Archived runs are kept from the stored document.
// Implements: STK-002, STK-005
// Spec: docs/specs/0003-more-widgets.md
func Validate(form url.Values, existing []byte, asOf time.Time) (string, []byte, []widget.FieldError) {
	today := civil.From(asOf)
	var prior Document
	var hasPrior bool
	if len(bytes.TrimSpace(existing)) > 0 {
		parsed, err := Parse(existing)
		if err != nil {
			return "", nil, []widget.FieldError{{Field: "title", Message: "This widget could not be displayed."}}
		}
		prior = parsed
		hasPrior = true
	}
	title, errs := cleanTitle(form.Get("title"))
	description := strings.TrimSpace(form.Get("description"))
	if utf8.RuneCountInString(description) > maxText {
		errs = append(errs, widget.FieldError{Field: "description", Message: "Enter a commitment of at most 2000 characters."})
	}
	start, ok := civil.Parse(strings.TrimSpace(form.Get("start_date")))
	if !ok {
		errs = append(errs, widget.FieldError{Field: "start_date", Message: "Enter a date as YYYY-MM-DD."})
	} else if message := startAllowed(start, today, prior.Runs); message != "" {
		errs = append(errs, widget.FieldError{Field: "start_date", Message: message})
	}
	if len(errs) > 0 {
		return "", nil, errs
	}
	doc := Document{Description: description, CurrentStart: start}
	if hasPrior {
		doc.Runs = prior.Runs
	}
	raw, err := doc.Marshal()
	if err != nil {
		return "", nil, []widget.FieldError{{Field: "title", Message: "This widget could not be displayed."}}
	}
	return title, raw, nil
}

func startAllowed(start, today civil.Date, runs []Run) string {
	if start.After(today) {
		return "Enter a start date that is not in the future."
	}
	if len(runs) > 0 && start.Before(runs[len(runs)-1].End) {
		return "Enter a start date on or after the latest reset."
	}
	for _, run := range runs {
		if !start.Before(run.Start) && start.Before(run.End) {
			return "Enter a start date that does not overlap an earlier run."
		}
	}
	return ""
}

func cleanTitle(value string) (string, []widget.FieldError) {
	title := strings.TrimSpace(value)
	if title == "" {
		return "", []widget.FieldError{{Field: "title", Message: "Enter a title."}}
	}
	if utf8.RuneCountInString(title) > maxTitle {
		return "", []widget.FieldError{{Field: "title", Message: "Enter a title of at most 120 characters."}}
	}
	return title, nil
}

// Act resets the streak when the confirmation is present.
// Implements: STK-004
// Spec: docs/specs/0003-more-widgets.md
func Act(item widget.Instance, form url.Values, asOf time.Time) ([]byte, []widget.FieldError, error) {
	doc, err := Parse(item.Data)
	if err != nil {
		return nil, nil, err
	}
	if form.Get("confirm") != "yes" {
		return nil, []widget.FieldError{{Field: "confirm", Message: "Confirm the reset to start a new run today."}}, nil
	}
	note := strings.TrimSpace(form.Get("note"))
	if utf8.RuneCountInString(note) > maxNote {
		return nil, []widget.FieldError{{Field: "note", Message: "Enter a note of at most 500 characters."}}, nil
	}
	raw, err := Reset(doc, asOf, note).Marshal()
	return raw, nil, err
}
