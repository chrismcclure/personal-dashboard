package ui

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/a-h/templ"

	"personal-dashboard/internal/widget"
)

func formatTime(value time.Time) string {
	return value.UTC().Format("2 Jan 2006, 15:04 UTC")
}

func rfc3339(value time.Time) string {
	return value.UTC().Format(time.RFC3339)
}

func csrfHeader(token string) string {
	encoded, err := json.Marshal(map[string]string{"X-CSRF-Token": token})
	if err != nil {
		return "{}"
	}
	return string(encoded)
}

func hasField(errs []widget.FieldError, field string) bool {
	return fieldText(errs, field) != ""
}

func fieldText(errs []widget.FieldError, field string) string {
	var parts []string
	for _, err := range errs {
		if err.Field == field {
			parts = append(parts, err.Message)
		}
	}
	return strings.Join(parts, " ")
}

func boolAttr(value bool) string {
	if value {
		return "true"
	}
	return "false"
}

func inputClass(invalid bool) string {
	if invalid {
		return "input input-error w-full"
	}
	return "input w-full"
}

func textareaClass(invalid bool) string {
	if invalid {
		return "textarea textarea-error min-h-40 w-full"
	}
	return "textarea min-h-40 w-full"
}

// widgetCard renders the registered summary, or the unavailable-type card.
// Implements: WIDGET-003, WIDGET-004
// Spec: docs/specs/architecture.md
func widgetCard(item widget.Instance, asOf time.Time) templ.Component {
	if presenter, ok := widget.Lookup(item.Type); ok {
		return presenter.Card(item, asOf)
	}
	return unsupportedCard(item)
}
