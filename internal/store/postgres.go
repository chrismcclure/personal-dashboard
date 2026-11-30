package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"personal-dashboard/internal/widget"
)

// Postgres stores widgets in PostgreSQL.
type Postgres struct {
	pool *pgxpool.Pool
}

// NewPostgres returns a store backed by pool.
func NewPostgres(pool *pgxpool.Pool) *Postgres {
	return &Postgres{pool: pool}
}

// List returns widgets newest-first, then by id. Values from the caller are parameters.
// Implements: CORE-008, DATA-001, SEC-005
// Spec: docs/specs/architecture.md
func (s *Postgres) List(ctx context.Context) ([]widget.Instance, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id::text, type, title, data, created_at, updated_at
		FROM widgets
		ORDER BY updated_at DESC, id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []widget.Instance
	for rows.Next() {
		item, err := scanWidget(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	if items == nil {
		items = []widget.Instance{}
	}
	return items, rows.Err()
}

func (s *Postgres) Get(ctx context.Context, id string) (widget.Instance, error) {
	id, ok := ParseID(id)
	if !ok {
		return widget.Instance{}, ErrNotFound
	}
	row := s.pool.QueryRow(ctx, `
		SELECT id::text, type, title, data, created_at, updated_at
		FROM widgets
		WHERE id = $1::uuid`, id)
	item, err := scanWidget(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return widget.Instance{}, ErrNotFound
	}
	return item, err
}

// Create inserts one widget row.
// Implements: DATA-001
// Spec: docs/specs/architecture.md
func (s *Postgres) Create(ctx context.Context, in widget.Instance) (widget.Instance, error) {
	if err := validateStored(in); err != nil {
		return widget.Instance{}, err
	}
	id, err := newID()
	if err != nil {
		return widget.Instance{}, err
	}
	row := s.pool.QueryRow(ctx, `
		INSERT INTO widgets (id, type, title, data, created_at, updated_at)
		VALUES ($1::uuid, $2, $3, $4::jsonb, now(), now())
		RETURNING id::text, type, title, data, created_at, updated_at`,
		id, in.Type, in.Title, string(in.Data))
	return scanWidget(row)
}

func (s *Postgres) Update(ctx context.Context, in widget.Instance) (widget.Instance, error) {
	id, ok := ParseID(in.ID)
	if !ok {
		return widget.Instance{}, ErrNotFound
	}
	if err := validateStored(in); err != nil {
		return widget.Instance{}, err
	}
	row := s.pool.QueryRow(ctx, `
		UPDATE widgets
		SET title = $2, data = $3::jsonb, updated_at = now()
		WHERE id = $1::uuid
		RETURNING id::text, type, title, data, created_at, updated_at`,
		id, in.Title, string(in.Data))
	item, err := scanWidget(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return widget.Instance{}, ErrNotFound
	}
	return item, err
}

// Amend locks the widget row, applies change, and commits the write.
// Implements: TLY-004, SEC-005
// Spec: docs/specs/0003-more-widgets.md
func (s *Postgres) Amend(ctx context.Context, id string, change func(widget.Instance) (widget.Instance, bool, error)) (widget.Instance, error) {
	id, ok := ParseID(id)
	if !ok {
		return widget.Instance{}, ErrNotFound
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return widget.Instance{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	row := tx.QueryRow(ctx, `
		SELECT id::text, type, title, data, created_at, updated_at
		FROM widgets
		WHERE id = $1::uuid
		FOR UPDATE`, id)
	current, err := scanWidget(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return widget.Instance{}, ErrNotFound
	}
	if err != nil {
		return widget.Instance{}, err
	}
	next, write, err := change(current)
	if err != nil || !write {
		if err != nil {
			return widget.Instance{}, err
		}
		if err := tx.Commit(ctx); err != nil {
			return widget.Instance{}, err
		}
		return current, nil
	}
	if next.Title == "" {
		next.Title = current.Title
	}
	if err := validateStored(widget.Instance{Type: current.Type, Title: next.Title, Data: next.Data}); err != nil {
		return widget.Instance{}, err
	}
	updated := tx.QueryRow(ctx, `
		UPDATE widgets
		SET title = $2, data = $3::jsonb, updated_at = now()
		WHERE id = $1::uuid
		RETURNING id::text, type, title, data, created_at, updated_at`,
		id, next.Title, string(next.Data))
	item, err := scanWidget(updated)
	if err != nil {
		return widget.Instance{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return widget.Instance{}, err
	}
	return item, nil
}

func (s *Postgres) Delete(ctx context.Context, id string) error {
	id, ok := ParseID(id)
	if !ok {
		return ErrNotFound
	}
	tag, err := s.pool.Exec(ctx, `DELETE FROM widgets WHERE id = $1::uuid`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

type scanner interface {
	Scan(dest ...any) error
}

func scanWidget(row scanner) (widget.Instance, error) {
	var item widget.Instance
	var data []byte
	if err := row.Scan(&item.ID, &item.Type, &item.Title, &data, &item.CreatedAt, &item.UpdatedAt); err != nil {
		return widget.Instance{}, err
	}
	item.Data = data
	return item, nil
}
