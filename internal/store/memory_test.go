package store

import (
	"context"
	"testing"
	"time"

	"personal-dashboard/internal/widget"
)

// Verifies: CORE-008
func TestMemoryOrdersByUpdate(t *testing.T) {
	mem := NewMemory()
	first := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	second := first.Add(time.Minute)
	third := second.Add(time.Minute)
	times := []time.Time{first, second, third}
	call := 0
	mem.now = func() time.Time {
		tm := times[call]
		call++
		return tm
	}

	older, err := mem.Create(context.Background(), widget.Instance{
		Type: "burndown", Title: "Older", Data: []byte(`{"body":"a"}`),
	})
	if err != nil {
		t.Fatal(err)
	}
	newer, err := mem.Create(context.Background(), widget.Instance{
		Type: "burndown", Title: "Newer", Data: []byte(`{"body":"b"}`),
	})
	if err != nil {
		t.Fatal(err)
	}
	items, err := mem.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if items[0].ID != newer.ID || items[1].ID != older.ID {
		t.Fatalf("order = %s, %s", items[0].Title, items[1].Title)
	}

	updated, err := mem.Update(context.Background(), widget.Instance{
		ID: older.ID, Type: older.Type, Title: "Older edited", Data: []byte(`{"body":"c"}`),
	})
	if err != nil {
		t.Fatal(err)
	}
	if !updated.CreatedAt.Equal(older.CreatedAt) {
		t.Fatal("created_at changed")
	}
	if !updated.UpdatedAt.Equal(third) {
		t.Fatalf("updated_at = %s", updated.UpdatedAt)
	}
	items, err = mem.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if items[0].ID != older.ID || items[0].Title != "Older edited" || items[1].Title != "Newer" {
		t.Fatalf("after update = %+v", items)
	}
}

func TestMemoryCopiesData(t *testing.T) {
	mem := NewMemory()
	data := []byte(`{"body":"a"}`)
	created, err := mem.Create(context.Background(), widget.Instance{
		Type: "burndown", Title: "A", Data: data,
	})
	if err != nil {
		t.Fatal(err)
	}
	data[2] = 'X'
	got, err := mem.Get(context.Background(), created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if string(got.Data) != `{"body":"a"}` {
		t.Fatalf("data = %s", got.Data)
	}
}
