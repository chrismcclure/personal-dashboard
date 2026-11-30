package countdown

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
	TypeID   = "countdown"
	typeName = "Countdown"
	typeDesc = "Count calendar days until an event."
	maxTitle = 120
	maxText  = 2000
)

// Document is one Countdown.
type Document struct {
	Description string
	Target      civil.Date
}

type documentFile struct {
	Description string `json:"description"`
	Target      string `json:"target"`
}

// Parse decodes a Countdown document and rejects unknown fields.
// Implements: CD-002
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
	target, ok := civil.Parse(file.Target)
	if !ok {
		return Document{}, errors.New("invalid target")
	}
	return Document{Description: file.Description, Target: target}, nil
}

func (doc Document) Marshal() ([]byte, error) {
	return json.Marshal(documentFile{Description: doc.Description, Target: doc.Target.String()})
}

// State is the calendar-day label for the target. The widget stays visible after that date.
// Implements: CD-003
// Spec: docs/specs/0003-more-widgets.md
func State(doc Document, asOf time.Time) string {
	n := civil.From(asOf).DaysUntil(doc.Target)
	switch {
	case n > 0:
		return civil.Phrase(n, "to go")
	case n == 0:
		return "Today"
	default:
		return civil.Phrase(-n, "ago")
	}
}

// Validate reads a create or edit form.
// Implements: CD-002
// Spec: docs/specs/0003-more-widgets.md
func Validate(form url.Values, existing []byte, _ time.Time) (string, []byte, []widget.FieldError) {
	if len(bytes.TrimSpace(existing)) > 0 {
		if _, err := Parse(existing); err != nil {
			return "", nil, []widget.FieldError{{Field: "title", Message: "This widget could not be displayed."}}
		}
	}
	title, errs := cleanTitle(form.Get("title"))
	description := strings.TrimSpace(form.Get("description"))
	if utf8.RuneCountInString(description) > maxText {
		errs = append(errs, widget.FieldError{Field: "description", Message: "Enter a description of at most 2000 characters."})
	}
	target, ok := civil.Parse(strings.TrimSpace(form.Get("target_date")))
	if !ok {
		errs = append(errs, widget.FieldError{Field: "target_date", Message: "Enter a date as YYYY-MM-DD."})
	}
	if len(errs) > 0 {
		return "", nil, errs
	}
	raw, err := (Document{Description: description, Target: target}).Marshal()
	if err != nil {
		return "", nil, []widget.FieldError{{Field: "title", Message: "This widget could not be displayed."}}
	}
	return title, raw, nil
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
