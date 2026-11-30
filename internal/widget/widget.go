package widget

import (
	"encoding/json"
	"net/url"
	"time"

	"github.com/a-h/templ"
)

// FieldError is one validation message for a submitted field.
type FieldError struct {
	Field   string
	Message string
}

// Type is the selector metadata for a widget type.
type Type struct {
	ID          string
	Name        string
	Description string
}

// Instance is one dashboard widget stored in the database.
type Instance struct {
	ID        string
	Type      string
	Title     string
	Data      json.RawMessage
	CreatedAt time.Time
	UpdatedAt time.Time
}

// FormView is the data a type needs to render its create or edit form.
type FormView struct {
	Token       string
	Heading     string
	Action      string
	Cancel      string
	IncludeType bool
	Title       string
	Submitted   url.Values
	Existing    json.RawMessage
	Errors      []FieldError
}

// Actor applies one confirmed widget action to the stored document.
type Actor interface {
	Act(item Instance, form url.Values, asOf time.Time) (data json.RawMessage, errs []FieldError, err error)
}

// Confirmer renders a confirmation page for a widget action.
type Confirmer interface {
	Confirm(token string, item Instance, asOf time.Time, errs []FieldError) templ.Component
}

// DetailErrors renders the detail page with action-field messages.
type DetailErrors interface {
	DetailErrors(token string, item Instance, asOf time.Time, errs []FieldError) templ.Component
}

// Presenter is the contract a widget module registers.
type Presenter interface {
	ID() string
	Name() string
	Description() string
	Validate(form url.Values, existing json.RawMessage, asOf time.Time) (title string, data json.RawMessage, errs []FieldError)
	Card(item Instance, asOf time.Time) templ.Component
	Detail(token string, item Instance, asOf time.Time) templ.Component
	Form(view FormView) templ.Component
}

var registry []Presenter

// Register adds a widget type. The application imports each module once.
// Implements: WIDGET-002
// Spec: docs/specs/architecture.md
func Register(presenter Presenter) {
	if presenter == nil || presenter.ID() == "" {
		panic("widget registration requires an id")
	}
	for _, existing := range registry {
		if existing.ID() == presenter.ID() {
			return
		}
	}
	registry = append(registry, presenter)
}

// Types returns the registered types in registration order.
func Types() []Type {
	out := make([]Type, 0, len(registry))
	for _, presenter := range registry {
		out = append(out, Type{ID: presenter.ID(), Name: presenter.Name(), Description: presenter.Description()})
	}
	return out
}

// Lookup returns a registered presenter.
func Lookup(id string) (Presenter, bool) {
	for _, presenter := range registry {
		if presenter.ID() == id {
			return presenter, true
		}
	}
	return nil, false
}
