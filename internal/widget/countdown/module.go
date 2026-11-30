package countdown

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

// ID, Name, and Description identify Countdown in the type selector.
// Implements: CD-001, WIDGET-001
// Spec: docs/specs/0003-more-widgets.md
func (module) ID() string          { return TypeID }
func (module) Name() string        { return typeName }
func (module) Description() string { return typeDesc }

func (module) Validate(form url.Values, existing json.RawMessage, asOf time.Time) (string, json.RawMessage, []widget.FieldError) {
	return Validate(form, existing, asOf)
}

func (module) Card(item widget.Instance, asOf time.Time) templ.Component { return Card(item, asOf) }
func (module) Detail(token string, item widget.Instance, asOf time.Time) templ.Component {
	return Detail(token, item, asOf)
}
func (module) Form(view widget.FormView) templ.Component { return Form(view) }

func message(errs []widget.FieldError, field string) string {
	for _, err := range errs {
		if err.Field == field {
			return err.Message
		}
	}
	return ""
}

func accent(id string) string {
	names := []string{"cyan", "violet", "pink", "green"}
	sum := 0
	for _, r := range id {
		sum += int(r)
	}
	return names[sum%len(names)]
}

func invalid(err string) string {
	if err != "" {
		return "true"
	}
	return "false"
}
