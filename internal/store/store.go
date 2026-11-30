package store

import (
	"context"
	"encoding/json"
	"errors"

	"personal-dashboard/internal/widget"
)

// ErrNotFound is returned when an id does not match a widget.
var ErrNotFound = errors.New("widget not found")

// Store persists widget instances.
type Store interface {
	List(ctx context.Context) ([]widget.Instance, error)
	Get(ctx context.Context, id string) (widget.Instance, error)
	Create(ctx context.Context, in widget.Instance) (widget.Instance, error)
	Update(ctx context.Context, in widget.Instance) (widget.Instance, error)
	Delete(ctx context.Context, id string) error
	// Amend locks one widget, applies change, and writes when change reports a write.
	// Implements: TLY-004
	// Spec: docs/specs/0003-more-widgets.md
	Amend(ctx context.Context, id string, change func(widget.Instance) (widget.Instance, bool, error)) (widget.Instance, error)
}

func validData(data json.RawMessage) bool {
	trimmed := bytesTrim(data)
	return len(trimmed) > 0 && trimmed[0] == '{' && json.Valid(trimmed)
}

func bytesTrim(data []byte) []byte {
	start, end := 0, len(data)
	for start < end && (data[start] == ' ' || data[start] == '\n' || data[start] == '\t' || data[start] == '\r') {
		start++
	}
	for end > start && (data[end-1] == ' ' || data[end-1] == '\n' || data[end-1] == '\t' || data[end-1] == '\r') {
		end--
	}
	return data[start:end]
}

func validateStored(in widget.Instance) error {
	if in.Type == "" || in.Title == "" || !validData(in.Data) {
		return errors.New("invalid widget")
	}
	return nil
}

func copyInstance(in widget.Instance) widget.Instance {
	in.Data = append(json.RawMessage(nil), in.Data...)
	return in
}
