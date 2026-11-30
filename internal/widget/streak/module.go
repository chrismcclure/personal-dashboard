package streak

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

// ID, Name, and Description identify Streak in the type selector.
// Implements: STK-001, WIDGET-001
// Spec: docs/specs/0003-more-widgets.md
func (module) ID() string          { return TypeID }
func (module) Name() string        { return typeName }
func (module) Description() string { return typeDesc }

func (module) Validate(form url.Values, existing json.RawMessage, asOf time.Time) (string, json.RawMessage, []widget.FieldError) {
	return Validate(form, existing, asOf)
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

func (module) Confirm(token string, item widget.Instance, asOf time.Time, errs []widget.FieldError) templ.Component {
	return Confirm(token, item, asOf, errs)
}

func (module) Act(item widget.Instance, form url.Values, asOf time.Time) (json.RawMessage, []widget.FieldError, error) {
	return Act(item, form, asOf)
}

func message(errs []widget.FieldError, field string) string {
	for _, err := range errs {
		if err.Field == field {
			return err.Message
		}
	}
	return ""
}

func accent(id string) string {
	names := []string{"green", "cyan", "violet", "pink"}
	sum := 0
	for _, r := range id {
		sum += int(r)
	}
	return names[sum%len(names)]
}
