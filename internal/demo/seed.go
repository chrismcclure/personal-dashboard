package demo

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"personal-dashboard/internal/widget"
	"personal-dashboard/internal/widget/burndown"
)

const (
	advisoryLockKey int64 = 81420002
	batchBurndown         = "burndown"
	batchWidgets          = "widgets"
)

type faultKey struct{}

// ErrIncomplete is returned when a test fault stops initialization before commit.
var ErrIncomplete = errors.New("demo initialization stopped before completion")

// WithInsertFault makes Ensure fail after the first widget insert.
// Tests use it to prove the transaction rolls back. Production startup does not.
func WithInsertFault(ctx context.Context) context.Context {
	return context.WithValue(ctx, faultKey{}, struct{}{})
}

// Ensure inserts the approved demos at most once per batch.
// The first initialization records whether widgets were inserted.
// A later batch can be added only when that first pass inserted demos and seeding is still enabled.
// Implements: DATA-007, DATA-008, DATA-009
// Spec: docs/specs/architecture.md
func Ensure(ctx context.Context, pool *pgxpool.Pool, enabled bool, start burndown.Date) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock($1)`, advisoryLockKey); err != nil {
		return err
	}
	var seeded bool
	err = tx.QueryRow(ctx, `SELECT seeded FROM demo_initialization WHERE singleton`).Scan(&seeded)
	if errors.Is(err, pgx.ErrNoRows) {
		return firstInitialization(ctx, tx, enabled, start)
	}
	if err != nil {
		return err
	}
	if !seeded {
		if err := ensureBatch(ctx, tx, batchBurndown, false); err != nil {
			return err
		}
		if err := ensureBatch(ctx, tx, batchWidgets, false); err != nil {
			return err
		}
		return tx.Commit(ctx)
	}
	return widgetBatch(ctx, tx, enabled, start)
}

func firstInitialization(ctx context.Context, tx pgx.Tx, enabled bool, start burndown.Date) error {
	var count int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM widgets`).Scan(&count); err != nil {
		return err
	}
	insert := enabled && count == 0
	if insert {
		if _, ok := burndown.ParseDate(start.String()); !ok {
			return errors.New("demo seed date is invalid")
		}
		items, err := Instances(start)
		if err != nil {
			return err
		}
		if err := insertItems(ctx, tx, items); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO demo_initialization (singleton, seeded)
		VALUES (true, $1)`, insert); err != nil {
		return err
	}
	if err := ensureBatch(ctx, tx, batchBurndown, insert); err != nil {
		return err
	}
	if err := ensureBatch(ctx, tx, batchWidgets, insert); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func widgetBatch(ctx context.Context, tx pgx.Tx, enabled bool, start burndown.Date) error {
	present, _, err := batchState(ctx, tx, batchWidgets)
	if err != nil {
		return err
	}
	if present {
		return tx.Commit(ctx)
	}
	if !enabled {
		if err := ensureBatch(ctx, tx, batchWidgets, false); err != nil {
			return err
		}
		return tx.Commit(ctx)
	}
	if _, ok := burndown.ParseDate(start.String()); !ok {
		return errors.New("demo seed date is invalid")
	}
	items, err := MoreInstances(start)
	if err != nil {
		return err
	}
	if err := insertItems(ctx, tx, items); err != nil {
		return err
	}
	if err := ensureBatch(ctx, tx, batchWidgets, true); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func insertItems(ctx context.Context, tx pgx.Tx, items []widget.Instance) error {
	inserted := 0
	stamp := time.Now().UTC()
	for i := len(items) - 1; i >= 0; i-- {
		if ctx.Value(faultKey{}) != nil && inserted > 0 {
			return ErrIncomplete
		}
		if err := insertWidget(ctx, tx, items[i], stamp.Add(time.Duration(inserted)*time.Millisecond)); err != nil {
			return err
		}
		inserted++
	}
	return nil
}

func batchState(ctx context.Context, tx pgx.Tx, name string) (bool, bool, error) {
	var seeded bool
	err := tx.QueryRow(ctx, `SELECT seeded FROM demo_batches WHERE name = $1`, name).Scan(&seeded)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, false, nil
	}
	if err != nil {
		return false, false, err
	}
	return true, seeded, nil
}

func ensureBatch(ctx context.Context, tx pgx.Tx, name string, seeded bool) error {
	present, _, err := batchState(ctx, tx, name)
	if err != nil || present {
		return err
	}
	_, err = tx.Exec(ctx, `INSERT INTO demo_batches (name, seeded) VALUES ($1, $2)`, name, seeded)
	return err
}

func insertWidget(ctx context.Context, tx pgx.Tx, item widget.Instance, stamp time.Time) error {
	id, err := newID()
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO widgets (id, type, title, data, created_at, updated_at)
		VALUES ($1::uuid, $2, $3, $4::jsonb, $5, $5)`,
		id, item.Type, item.Title, item.Data, stamp)
	return err
}

func newID() (string, error) {
	var buf [16]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return "", err
	}
	buf[6] = (buf[6] & 0x0f) | 0x40
	buf[8] = (buf[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", buf[0:4], buf[4:6], buf[6:8], buf[8:10], buf[10:16]), nil
}
