# 0001 Initial stack

## Context

The dashboard needs server-rendered pages, a small amount of partial update behavior, durable local storage, and a setup that runs from a fresh checkout with Docker Compose only.

## Decision

| Piece | Choice | Pinned version |
| --- | --- | --- |
| Language | Go | 1.27.4 |
| HTTP | `net/http` | Go standard library |
| HTML | templ | v0.3.1118 |
| Partial updates | htmx | 2.0.11 |
| CSS | Tailwind CSS and daisyUI | 4.3.5 and 5.8.3 |
| CSS build CLI | `@tailwindcss/cli` | 4.3.5 |
| Asset image | Node.js, build time only | 26.13.1 |
| Database | PostgreSQL | 19.0 |
| SQL access | pgx | v5.13.0 |
| Migrations | Embedded SQL files and a small in-repo runner | — |
| Runtime | Multi-stage container image and Compose | — |

Versions are pinned in `go.mod`, `package.json`, `package-lock.json`, the `Dockerfile`, and `compose.yaml`.

## Alternatives considered

- A third-party HTTP router. The standard library multiplexer is enough for this fixed route list.
- `html/template` alone. templ is the chosen component format and still escapes text by default.
- A JavaScript application. The pages are server-rendered. HTMX covers the one partial update that helps: showing validation errors on the form.
- `database/sql` with `lib/pq`. pgx is the maintained PostgreSQL driver and includes a connection pool. Queries stay as parameterized SQL.
- goose or golang-migrate. Either is a reasonable runner. A short in-repo runner avoids another dependency while keeping numbered SQL files, transactions, and checksums. The tradeoff is no down-migration command and no migration CLI beyond application startup.
- A table per widget type. One `widgets` table with a JSON `data` column fits a title-plus-body note and later types that are also self-contained documents. A type that needs relational queries should get an explicit schema change at that time.
- A plugin loader for widget types. Types are compiled into this repository. Decision 0002 replaces the shared render switch with one registered module per type.
- Seeding example widgets. An empty dashboard is the specified first experience, and sample content would risk committing personal data.
- Publishing PostgreSQL to the host. The application is the only intended client. Publishing the port would widen access without a benefit in this release.
- Authentication in this release. The application is specified for localhost. Adding a login form without a real account model would suggest protection the product does not have.

## Consequences

- Frontend assets and templ output are produced inside the image build. A checkout does not contain generated Go or CSS.
- Host builds of the Go binary need the documented generate step first, because the binary embeds the CSS and HTMX files.
- Changing an applied migration file breaks startup on databases that already recorded its checksum. New changes get a new file.
- CSRF cookies are not marked Secure in local HTTP. Set `COOKIE_SECURE=true` only behind HTTPS.
- The generic Compose password is a local default, not a production secret. Moving off localhost requires a new decision.
- DATA-007 later approves two synthetic Burndown widgets for a fresh database. The rejected seeding alternative above records the original choice. Personal data remains out of source control.
