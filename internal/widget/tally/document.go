package tally

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"personal-dashboard/internal/widget"
)

const (
	TypeID       = "tally"
	typeName     = "Tally"
	typeDesc     = "Count discrete events and keep the history."
	maxTitle     = 120
	maxUnit      = 40
	maxNote      = 500
	maxAbs       = 1_000_000_000
	openingNote  = "Opening count"
	DemoOpenNote = "Demo opening count"
)

// Document is the tally history. The total is the sum of the entries.
type Document struct {
	Unit    string
	Goal    *int
	Entries []Entry
}

// Entry is one recorded adjustment.
type Entry struct {
	ID    string
	Op    string
	Delta int
	Note  string
	At    time.Time
}

type documentFile struct {
	Unit    string      `json:"unit"`
	Goal    *int        `json:"goal,omitempty"`
	Entries []entryFile `json:"entries"`
}

type entryFile struct {
	ID    string `json:"id"`
	Op    string `json:"op"`
	Delta int    `json:"delta"`
	Note  string `json:"note,omitempty"`
	At    string `json:"at"`
}

// Parse decodes a Tally document and rejects unknown fields.
// Implements: TLY-002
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
	if strings.TrimSpace(file.Unit) == "" || file.Goal != nil && *file.Goal <= 0 {
		return Document{}, errors.New("invalid tally")
	}
	doc := Document{Unit: file.Unit, Goal: file.Goal, Entries: []Entry{}}
	for _, entry := range file.Entries {
		at, err := time.Parse(time.RFC3339, entry.At)
		if err != nil || entry.ID == "" || entry.Op == "" {
			return Document{}, errors.New("invalid entry")
		}
		doc.Entries = append(doc.Entries, Entry{ID: entry.ID, Op: entry.Op, Delta: entry.Delta, Note: entry.Note, At: at})
	}
	if len(doc.Entries) == 0 || Total(doc) < 0 {
		return Document{}, errors.New("invalid history")
	}
	return doc, nil
}

func (doc Document) Marshal() ([]byte, error) {
	file := documentFile{Unit: doc.Unit, Goal: doc.Goal, Entries: []entryFile{}}
	for _, entry := range doc.Entries {
		file.Entries = append(file.Entries, entryFile{
			ID: entry.ID, Op: entry.Op, Delta: entry.Delta, Note: entry.Note, At: entry.At.UTC().Format(time.RFC3339),
		})
	}
	return json.Marshal(file)
}

// Total is the sum of the history.
// Implements: TLY-003
// Spec: docs/specs/0003-more-widgets.md
func Total(doc Document) int {
	sum := 0
	for _, entry := range doc.Entries {
		sum += entry.Delta
	}
	return sum
}

// Progress caps the bar at 100 while the caller still shows the actual total.
// Implements: TLY-005
// Spec: docs/specs/0003-more-widgets.md
func Progress(total int, goal *int) (int, bool) {
	if goal == nil || *goal <= 0 {
		return 0, false
	}
	pct := total * 100 / *goal
	if pct < 0 {
		pct = 0
	}
	if pct > 100 {
		pct = 100
	}
	return pct, true
}

// Opening builds a new tally whose initial count is one history entry.
func Opening(unit string, count int, goal *int, note string, at time.Time) (Document, error) {
	if count < 0 || strings.TrimSpace(unit) == "" {
		return Document{}, errors.New("invalid opening")
	}
	if note == "" {
		note = openingNote
	}
	return Document{
		Unit: strings.TrimSpace(unit), Goal: goal,
		Entries: []Entry{{ID: newID(), Op: newID(), Delta: count, Note: note, At: at.UTC()}},
	}, nil
}

// Apply appends one adjustment. A repeated operation id is ignored. The total cannot go below zero.
// Implements: TLY-003, TLY-004
// Spec: docs/specs/0003-more-widgets.md
func Apply(doc Document, delta int, op, note string, at time.Time) (Document, bool, error) {
	if !validOp(op) {
		return doc, false, errors.New("invalid operation")
	}
	for _, entry := range doc.Entries {
		if entry.Op == op {
			return doc, false, nil
		}
	}
	if delta == 0 || delta > maxAbs || delta < -maxAbs {
		return doc, false, errors.New("invalid delta")
	}
	total := Total(doc)
	if delta > 0 && total > maxAbs-delta {
		return doc, false, errors.New("invalid delta")
	}
	if total+delta < 0 {
		return doc, false, errors.New("negative")
	}
	doc.Entries = append(append([]Entry{}, doc.Entries...), Entry{
		ID: newID(), Op: op, Delta: delta, Note: strings.TrimSpace(note), At: at.UTC(),
	})
	return doc, true, nil
}

// Validate reads descriptive fields. It does not change the history.
// Implements: TLY-002, TLY-005
// Spec: docs/specs/0003-more-widgets.md
func Validate(form url.Values, existing []byte, asOf time.Time) (string, []byte, []widget.FieldError) {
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
	unit := strings.TrimSpace(form.Get("unit"))
	if unit == "" {
		errs = append(errs, widget.FieldError{Field: "unit", Message: "Enter a unit, such as sessions."})
	} else if utf8.RuneCountInString(unit) > maxUnit {
		errs = append(errs, widget.FieldError{Field: "unit", Message: "Enter a unit of at most 40 characters."})
	}
	goal, goalErr := parseGoal(form.Get("goal"))
	if goalErr != "" {
		errs = append(errs, widget.FieldError{Field: "goal", Message: goalErr})
	}
	initial := 0
	if !hasPrior {
		var ok bool
		initial, ok = parseInitial(form.Get("initial"))
		if !ok {
			errs = append(errs, widget.FieldError{Field: "initial", Message: "Enter zero or a positive whole number."})
		}
	}
	if len(errs) > 0 {
		return "", nil, errs
	}
	doc := Document{Unit: unit, Goal: goal}
	if hasPrior {
		doc.Entries = prior.Entries
	} else {
		opened, err := Opening(unit, initial, goal, openingNote, asOf)
		if err != nil {
			return "", nil, []widget.FieldError{{Field: "initial", Message: "Enter zero or a positive whole number."}}
		}
		doc.Entries = opened.Entries
	}
	raw, err := doc.Marshal()
	if err != nil {
		return "", nil, []widget.FieldError{{Field: "title", Message: "This widget could not be displayed."}}
	}
	return title, raw, nil
}

// Act applies +1, -1, or a signed adjustment.
// Implements: TLY-003, TLY-004, TLY-006
// Spec: docs/specs/0003-more-widgets.md
func Act(item widget.Instance, form url.Values, asOf time.Time) ([]byte, []widget.FieldError, error) {
	doc, err := Parse(item.Data)
	if err != nil {
		return nil, nil, err
	}
	delta, note, ferr := deltaFrom(form)
	if ferr != "" {
		return nil, []widget.FieldError{{Field: "adjustment", Message: ferr}}, nil
	}
	op := strings.TrimSpace(form.Get("op"))
	if !validOp(op) {
		return nil, []widget.FieldError{{Field: "adjustment", Message: "Reload the page and try again."}}, nil
	}
	next, changed, err := Apply(doc, delta, op, note, asOf)
	if err != nil && err.Error() == "negative" {
		return nil, []widget.FieldError{{Field: "adjustment", Message: "The count cannot go below zero."}}, nil
	}
	if err != nil {
		return nil, []widget.FieldError{{Field: "adjustment", Message: "Enter a whole number other than zero."}}, nil
	}
	if !changed {
		return item.Data, nil, nil
	}
	raw, err := next.Marshal()
	return raw, nil, err
}

func deltaFrom(form url.Values) (int, string, string) {
	quick := strings.TrimSpace(form.Get("delta"))
	adjust := strings.TrimSpace(form.Get("adjustment"))
	if quick != "" && adjust != "" {
		return 0, "", "Use either the quick buttons or the adjustment field."
	}
	if quick != "" {
		if quick != "1" && quick != "-1" {
			return 0, "", "Enter a whole number other than zero."
		}
		value, _ := strconv.Atoi(quick)
		return value, "", ""
	}
	if adjust == "" {
		return 0, "", "Enter a whole number other than zero."
	}
	value, err := strconv.Atoi(adjust)
	if err != nil || value == 0 {
		return 0, "", "Enter a whole number other than zero."
	}
	note := strings.TrimSpace(form.Get("note"))
	if utf8.RuneCountInString(note) > maxNote {
		return 0, "", "Enter a note of at most 500 characters."
	}
	return value, note, ""
}

func parseInitial(value string) (int, bool) {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0, true
	}
	n, err := strconv.Atoi(value)
	return n, err == nil && n >= 0 && n <= maxAbs
}

func parseGoal(value string) (*int, string) {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil, ""
	}
	n, err := strconv.Atoi(value)
	if err != nil || n <= 0 || n > maxAbs {
		return nil, "Enter a goal greater than zero, or leave it empty."
	}
	return &n, ""
}

func validOp(value string) bool {
	if value == "" || len(value) > 80 {
		return false
	}
	for _, r := range value {
		if (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') && (r < '0' || r > '9') && r != '-' && r != '_' {
			return false
		}
	}
	return true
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

// NewOp is a fresh operation id for one rendered action.
func NewOp() string { return newID() }

func newID() string {
	var buf [16]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return fmt.Sprintf("op-%d", time.Now().UnixNano())
	}
	buf[6] = (buf[6] & 0x0f) | 0x40
	buf[8] = (buf[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", buf[0:4], buf[4:6], buf[6:8], buf[8:10], buf[10:16])
}
