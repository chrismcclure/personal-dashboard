package store

import (
	"context"
	"sort"
	"sync"
	"time"

	"personal-dashboard/internal/widget"
)

// Memory is an in-memory Store for HTTP tests.
type Memory struct {
	mu    sync.Mutex
	items map[string]widget.Instance
	now   func() time.Time
}

// NewMemory returns an empty store.
func NewMemory() *Memory {
	return &Memory{
		items: map[string]widget.Instance{},
		now:   func() time.Time { return time.Now().UTC() },
	}
}

// List returns widgets newest-first, then by id.
// Implements: CORE-008
// Spec: docs/specs/0001-dashboard-foundation.md
func (m *Memory) List(context.Context) ([]widget.Instance, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]widget.Instance, 0, len(m.items))
	for _, item := range m.items {
		out = append(out, copyInstance(item))
	}
	sort.Slice(out, func(i, j int) bool {
		if !out[i].UpdatedAt.Equal(out[j].UpdatedAt) {
			return out[i].UpdatedAt.After(out[j].UpdatedAt)
		}
		return out[i].ID < out[j].ID
	})
	return out, nil
}

func (m *Memory) Get(_ context.Context, id string) (widget.Instance, error) {
	id, ok := ParseID(id)
	if !ok {
		return widget.Instance{}, ErrNotFound
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	item, ok := m.items[id]
	if !ok {
		return widget.Instance{}, ErrNotFound
	}
	return copyInstance(item), nil
}

func (m *Memory) Create(_ context.Context, in widget.Instance) (widget.Instance, error) {
	if err := validateStored(in); err != nil {
		return widget.Instance{}, err
	}
	id, err := newID()
	if err != nil {
		return widget.Instance{}, err
	}
	now := m.now()
	item := copyInstance(in)
	item.ID = id
	item.CreatedAt = now
	item.UpdatedAt = now
	m.mu.Lock()
	defer m.mu.Unlock()
	m.items[id] = item
	return copyInstance(item), nil
}

func (m *Memory) Update(_ context.Context, in widget.Instance) (widget.Instance, error) {
	id, ok := ParseID(in.ID)
	if !ok {
		return widget.Instance{}, ErrNotFound
	}
	if err := validateStored(in); err != nil {
		return widget.Instance{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	current, ok := m.items[id]
	if !ok {
		return widget.Instance{}, ErrNotFound
	}
	current.Title = in.Title
	current.Data = copyInstance(in).Data
	current.UpdatedAt = m.now()
	m.items[id] = current
	return copyInstance(current), nil
}

// Amend applies change while holding the store lock.
// Implements: TLY-004
// Spec: docs/specs/0003-more-widgets.md
func (m *Memory) Amend(_ context.Context, id string, change func(widget.Instance) (widget.Instance, bool, error)) (widget.Instance, error) {
	id, ok := ParseID(id)
	if !ok {
		return widget.Instance{}, ErrNotFound
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	current, ok := m.items[id]
	if !ok {
		return widget.Instance{}, ErrNotFound
	}
	next, write, err := change(copyInstance(current))
	if err != nil || !write {
		return copyInstance(current), err
	}
	if err := validateStored(next); err != nil {
		return widget.Instance{}, err
	}
	if next.Title != "" {
		current.Title = next.Title
	}
	current.Data = copyInstance(next).Data
	current.UpdatedAt = m.now()
	m.items[id] = current
	return copyInstance(current), nil
}

func (m *Memory) Delete(_ context.Context, id string) error {
	id, ok := ParseID(id)
	if !ok {
		return ErrNotFound
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.items[id]; !ok {
		return ErrNotFound
	}
	delete(m.items, id)
	return nil
}
