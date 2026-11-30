package decision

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
	TypeID   = "decision"
	typeName = "Decision Countdown"
	typeDesc = "Commit to an experiment until a review date, then record a decision."
	maxTitle = 120
	maxText  = 2000
)

// Document is one experiment and at most one review.
type Document struct {
	Commitment string
	Criteria   string
	Start      civil.Date
	Review     civil.Date
	Decision   *Review
}

// Review is the one recorded outcome.
type Review struct {
	Outcome string
	Notes   string
	At      time.Time
}

type documentFile struct {
	Commitment string      `json:"commitment"`
	Criteria   string      `json:"criteria"`
	Start      string      `json:"start"`
	Review     string      `json:"review"`
	Decision   *reviewFile `json:"decision,omitempty"`
}

type reviewFile struct {
	Outcome string `json:"outcome"`
	Notes   string `json:"notes"`
	At      string `json:"at"`
}

// Parse decodes a Decision Countdown and rejects unknown fields.
// Implements: DC-002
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
	start, ok := civil.Parse(file.Start)
	if !ok {
		return Document{}, errors.New("invalid start")
	}
	review, ok := civil.Parse(file.Review)
	if !ok || review.Before(start) {
		return Document{}, errors.New("invalid review")
	}
	doc := Document{Commitment: file.Commitment, Criteria: file.Criteria, Start: start, Review: review}
	if file.Decision != nil {
		at, err := time.Parse(time.RFC3339, file.Decision.At)
		if err != nil || !validOutcome(file.Decision.Outcome) || strings.TrimSpace(file.Decision.Notes) == "" {
			return Document{}, errors.New("invalid decision")
		}
		doc.Decision = &Review{Outcome: file.Decision.Outcome, Notes: file.Decision.Notes, At: at}
	}
	return doc, nil
}

func (doc Document) Marshal() ([]byte, error) {
	file := documentFile{
		Commitment: doc.Commitment, Criteria: doc.Criteria, Start: doc.Start.String(), Review: doc.Review.String(),
	}
	if doc.Decision != nil {
		file.Decision = &reviewFile{
			Outcome: doc.Decision.Outcome, Notes: doc.Decision.Notes, At: doc.Decision.At.UTC().Format(time.RFC3339),
		}
	}
	return json.Marshal(file)
}

func validOutcome(value string) bool {
	return value == "continue" || value == "adjust" || value == "stop"
}

// OutcomeLabel is the visible name of a stored outcome.
func OutcomeLabel(value string) string {
	switch value {
	case "continue":
		return "Continue"
	case "adjust":
		return "Adjust"
	case "stop":
		return "Stop"
	default:
		return value
	}
}

// Status is the countdown or review state. It never marks the experiment successful by itself.
// Implements: DC-003, DC-005
// Spec: docs/specs/0003-more-widgets.md
func Status(doc Document, asOf time.Time) string {
	if doc.Decision != nil {
		return "Reviewed"
	}
	today := civil.From(asOf)
	if today.Before(doc.Start) {
		return "Starts in " + civil.Phrase(today.DaysUntil(doc.Start), "")
	}
	if today.Before(doc.Review) {
		return civil.Phrase(today.DaysUntil(doc.Review), "to go")
	}
	if today.Equal(doc.Review) {
		return "Ready to review"
	}
	return "Review overdue by " + civil.Phrase(today.DaysUntil(doc.Review)*-1, "")
}

// Due reports whether the review form should be shown.
func Due(doc Document, asOf time.Time) bool {
	return doc.Decision == nil && !civil.From(asOf).Before(doc.Review)
}

// Preview is the short commitment shown on the card.
func Preview(text string) string {
	rs := []rune(strings.TrimSpace(text))
	if len(rs) <= 80 {
		return string(rs)
	}
	return string(rs[:79]) + "…"
}

// Validate reads a create or edit form. A recorded review keeps the original commitment and dates.
// Implements: DC-002, DC-005
// Spec: docs/specs/0003-more-widgets.md
func Validate(form url.Values, existing []byte, _ time.Time) (string, []byte, []widget.FieldError) {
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
	commitment := strings.TrimSpace(form.Get("commitment"))
	criteria := strings.TrimSpace(form.Get("criteria"))
	if commitment == "" {
		errs = append(errs, widget.FieldError{Field: "commitment", Message: "Enter what you are committing to."})
	} else if utf8.RuneCountInString(commitment) > maxText {
		errs = append(errs, widget.FieldError{Field: "commitment", Message: "Enter a commitment of at most 2000 characters."})
	}
	if criteria == "" {
		errs = append(errs, widget.FieldError{Field: "criteria", Message: "Enter what you will evaluate."})
	} else if utf8.RuneCountInString(criteria) > maxText {
		errs = append(errs, widget.FieldError{Field: "criteria", Message: "Enter criteria of at most 2000 characters."})
	}
	start, startOK := civil.Parse(strings.TrimSpace(form.Get("start_date")))
	review, reviewOK := civil.Parse(strings.TrimSpace(form.Get("review_date")))
	if !startOK {
		errs = append(errs, widget.FieldError{Field: "start_date", Message: "Enter a date as YYYY-MM-DD."})
	}
	if !reviewOK {
		errs = append(errs, widget.FieldError{Field: "review_date", Message: "Enter a date as YYYY-MM-DD."})
	}
	if startOK && reviewOK && review.Before(start) {
		errs = append(errs, widget.FieldError{Field: "review_date", Message: "Enter a review date on or after the start date."})
	}
	if hasPrior && prior.Decision != nil {
		if commitment != prior.Commitment || criteria != prior.Criteria || (startOK && start != prior.Start) || (reviewOK && review != prior.Review) {
			errs = append(errs, widget.FieldError{Field: "commitment", Message: "This experiment has been reviewed. Its commitment and dates stay as recorded."})
		}
	}
	if len(errs) > 0 {
		return "", nil, errs
	}
	doc := Document{Commitment: commitment, Criteria: criteria, Start: start, Review: review}
	if hasPrior {
		doc.Decision = prior.Decision
	}
	raw, err := doc.Marshal()
	if err != nil {
		return "", nil, []widget.FieldError{{Field: "title", Message: "This widget could not be displayed."}}
	}
	return title, raw, nil
}

// Act records the one review. Continue and Adjust do not open another cycle.
// Implements: DC-004
// Spec: docs/specs/0003-more-widgets.md
func Act(item widget.Instance, form url.Values, asOf time.Time) ([]byte, []widget.FieldError, error) {
	doc, err := Parse(item.Data)
	if err != nil {
		return nil, nil, err
	}
	var errs []widget.FieldError
	if doc.Decision != nil {
		errs = append(errs, widget.FieldError{Field: "outcome", Message: "This experiment already has a review."})
	}
	if !Due(doc, asOf) {
		errs = append(errs, widget.FieldError{Field: "outcome", Message: "The review date has not arrived."})
	}
	outcome := form.Get("outcome")
	if !validOutcome(outcome) {
		errs = append(errs, widget.FieldError{Field: "outcome", Message: "Choose Continue, Adjust, or Stop."})
	}
	notes := strings.TrimSpace(form.Get("notes"))
	if notes == "" {
		errs = append(errs, widget.FieldError{Field: "notes", Message: "Enter notes explaining the decision."})
	} else if utf8.RuneCountInString(notes) > maxText {
		errs = append(errs, widget.FieldError{Field: "notes", Message: "Enter notes of at most 2000 characters."})
	}
	if len(errs) > 0 {
		return nil, errs, nil
	}
	doc.Decision = &Review{Outcome: outcome, Notes: notes, At: asOf.UTC()}
	raw, err := doc.Marshal()
	return raw, nil, err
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
