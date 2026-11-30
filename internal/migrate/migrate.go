package migrate

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// advisoryLockKey is an arbitrary lock id reserved for this application's migrations.
const advisoryLockKey int64 = 81420001

var fileName = regexp.MustCompile(`^(\d{3,})_([a-z0-9_]+)\.sql$`)

// File is one versioned migration.
type File struct {
	Version  int
	Name     string
	SQL      string
	Checksum string
}

// DB is the connection surface migrations need. *pgxpool.Pool implements it.
type DB interface {
	Acquire(ctx context.Context) (*pgxpool.Conn, error)
}

// Load reads and orders migration files from fsys. Paths are sql/*.sql.
func Load(fsys fs.FS) ([]File, error) {
	paths, err := fs.Glob(fsys, "sql/*.sql")
	if err != nil {
		return nil, err
	}
	if len(paths) == 0 {
		return nil, errors.New("no migration files found")
	}
	files := make([]File, 0, len(paths))
	seen := map[int]string{}
	for _, p := range paths {
		base := path.Base(p)
		match := fileName.FindStringSubmatch(base)
		if match == nil {
			return nil, fmt.Errorf("invalid migration filename %s", base)
		}
		version, err := strconv.Atoi(match[1])
		if err != nil || version < 1 {
			return nil, fmt.Errorf("invalid migration version %s", base)
		}
		if previous, ok := seen[version]; ok {
			return nil, fmt.Errorf("duplicate migration version %d in %s and %s", version, previous, base)
		}
		seen[version] = base
		body, err := fs.ReadFile(fsys, p)
		if err != nil {
			return nil, err
		}
		sql := strings.TrimSpace(string(body))
		if sql == "" || len(statements(sql)) == 0 {
			return nil, fmt.Errorf("migration %s has no statements", base)
		}
		sum := sha256.Sum256(body)
		files = append(files, File{
			Version:  version,
			Name:     match[2],
			SQL:      sql,
			Checksum: hex.EncodeToString(sum[:]),
		})
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Version < files[j].Version })
	return files, nil
}

// Up applies any migrations that are not yet recorded. It fails when an applied
// file's checksum no longer matches. Files are split on semicolons and must not
// contain a semicolon inside a string literal.
// Implements: CORE-002, CORE-003
// Spec: docs/specs/0001-dashboard-foundation.md
func Up(ctx context.Context, db DB, fsys fs.FS) error {
	files, err := Load(fsys)
	if err != nil {
		return err
	}
	conn, err := db.Acquire(ctx)
	if err != nil {
		return fmt.Errorf("acquire migration connection: %w", err)
	}
	defer conn.Release()

	if _, err := conn.Exec(ctx, `SELECT pg_advisory_lock($1)`, advisoryLockKey); err != nil {
		return fmt.Errorf("lock migrations: %w", err)
	}
	defer conn.Exec(context.Background(), `SELECT pg_advisory_unlock($1)`, advisoryLockKey)

	if _, err := conn.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version integer PRIMARY KEY,
			name text NOT NULL,
			checksum text NOT NULL,
			applied_at timestamptz NOT NULL DEFAULT now()
		)`); err != nil {
		return fmt.Errorf("create schema_migrations: %w", err)
	}

	for _, file := range files {
		var checksum string
		err := conn.QueryRow(ctx, `SELECT checksum FROM schema_migrations WHERE version = $1`, file.Version).Scan(&checksum)
		if err == nil {
			if checksum != file.Checksum {
				return fmt.Errorf("migration %03d_%s was already applied with a different checksum", file.Version, file.Name)
			}
			continue
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("read migration %03d: %w", file.Version, err)
		}
		if err := apply(ctx, conn.Conn(), file); err != nil {
			return err
		}
	}
	return nil
}

func apply(ctx context.Context, conn *pgx.Conn, file File) error {
	tx, err := conn.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	for _, stmt := range statements(file.SQL) {
		if _, err := tx.Exec(ctx, stmt); err != nil {
			return fmt.Errorf("migration %03d_%s: %w", file.Version, file.Name, err)
		}
	}
	if _, err := tx.Exec(ctx, `INSERT INTO schema_migrations (version, name, checksum) VALUES ($1, $2, $3)`, file.Version, file.Name, file.Checksum); err != nil {
		return fmt.Errorf("record migration %03d_%s: %w", file.Version, file.Name, err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit migration %03d_%s: %w", file.Version, file.Name, err)
	}
	return nil
}

func statements(sql string) []string {
	parts := strings.Split(sql, ";")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		if stmt := strings.TrimSpace(part); stmt != "" {
			out = append(out, stmt)
		}
	}
	return out
}

// IsDuplicateDatabase reports whether err is PostgreSQL's duplicate_database code.
func IsDuplicateDatabase(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "42P04"
}
