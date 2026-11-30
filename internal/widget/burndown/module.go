package burndown

import (
	"encoding/json"
	"net/url"
	"time"

	"github.com/a-h/templ"

	"personal-dashboard/internal/widget"
)

func init() {
	widget.Register(module{})
}

type module struct{}

// ID, Name, and Description identify Burndown in the type selector.
// Implements: BD-001, WIDGET-001
// Spec: docs/specs/0002-burndown.md
func (module) ID() string          { return TypeID }
func (module) Name() string        { return typeName }
func (module) Description() string { return typeDesc }

func (module) Validate(form url.Values, existing json.RawMessage, asOf time.Time) (string, json.RawMessage, []widget.FieldError) {
	title, data, errs := Validate(form, existing, asOf)
	return title, data, errs
}

func (module) Card(item widget.Instance, asOf time.Time) templ.Component {
	return Card(item, asOf)
}

func (module) Detail(token string, item widget.Instance, asOf time.Time) templ.Component {
	return Detail(token, item, asOf)
}

func (module) Form(view widget.FormView) templ.Component {
	return Form(view)
}

func message(errs []widget.FieldError, field string) string {
	var parts []string
	for _, err := range errs {
		if err.Field == field && err.Message != "" {
			parts = append(parts, err.Message)
		}
	}
	if len(parts) == 0 {
		return ""
	}
	return parts[0]
}
