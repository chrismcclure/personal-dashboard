# Eventually™

Eventually™ is a personal dashboard built to explore **spec-driven development with AI coding agents**. The tagline is “Tracking things until they actually happen.”

The application provides a practical setting for the experiment: reusable widgets, persistent data, and a Go backend. The central question is how to make AI-assisted development intentional, reviewable, and maintainable as a project grows.

![Eventually homepage showing the approved demo widgets](docs/images/dashboard.png)

The homepage above is a fresh dashboard. The widgets are the approved fictional examples, and their dates are calculated from the day the database was first initialized.

## Quick start

Docker Engine and Docker Compose are the only prerequisites. The Docker engine must be running. Go, Node, and PostgreSQL are not required on the host.

On Windows, install Docker Desktop with the WSL2 backend and run the commands below inside a WSL2 shell. The scripts are Bash. They are not run from Command Prompt or PowerShell.

1. Clone the repository and enter its directory.
2. Run `./start.sh`.
3. Open the URL printed by the script.

`./start.sh` creates `.env` from `.env.example` on the first run, builds the application, starts PostgreSQL, and waits until the application is healthy. It leaves the stack running in the background. `./stop.sh` stops it and keeps the database volume. While the stack is running, view logs from the repository directory:

```bash
docker compose logs app
```

If the published port is already in use, the script stops and tells you how to set `DASHBOARD_PORT` in `.env`. It does not stop other processes.

## Specifications drive the implementation

This project starts with product decisions, architecture documents, and independently testable requirements. Those specifications direct the coding agent's implementation.

The development loop is:

1. Define the intended behavior and constraints.
2. Document requirements and acceptance criteria.
3. Have the agent implement against those specifications.
4. Review the application and verify the results.
5. Update the specifications as requirements evolve, then have the agent update the affected code and tests.

"Regenerate" does not mean rebuilding the entire application for every change. It means bringing the implementation back into alignment with the revised specification while preserving unrelated behavior.

Specifications are version-controlled engineering artifacts. They capture what we intend to build, why we made significant decisions, and how we expect to verify the result.

| Document | What it holds |
| --- | --- |
| [Product](docs/specs/product.md) | Scope, language, and personal-data boundaries |
| [Architecture](docs/specs/architecture.md) | Structure, data, and runtime |
| [Dashboard foundation](docs/specs/0001-dashboard-foundation.md) | Shell, persistence, and HTTP behavior |
| [Burndown](docs/specs/0002-burndown.md) | Calculation and Burndown screens |
| [Dashboard design](docs/specs/dashboard-design.md) | Midnight Spectrum layout and the Cyan Anchor mark |
| [Initial stack](docs/decisions/0001-initial-stack.md) | Why this stack, with pinned versions |
| [Widget modules](docs/decisions/0002-widget-modules-and-burndown.md) | Why types are modules, and why the forecast excludes interest |
| [Burndown increments](docs/plans/0002-burndown-increments.md) | Increment plan and the recorded verification evidence |

## Requirement traceability

The project uses **requirements traceability** to connect intended behavior with implementation and verification.

Each independently testable requirement receives a stable ID. Relevant code and tests reference those IDs, making it possible to follow a requirement through the repository. The conventions are in [docs/traceability.md](docs/traceability.md). The generated link list is [docs/traceability/report.md](docs/traceability/report.md). A row in that report means a link exists. It does not mean a test passed.

For example, [BD-004](docs/specs/0002-burndown.md) states:

> A scheduled occurrence with no linked actual does not change today's projected remaining, including an occurrence on or before the as-of date. A missed forecast stays unconfirmed.

`Project` in `internal/widget/burndown/project.go` names BD-004, and `TestProjectionCases` in `internal/widget/burndown/project_test.go` names the same ID:

```go
// Implements: BD-004, BD-005, BD-006, BD-007, BD-008, BD-009, BD-010, BD-011
func Project(doc Document, asOf Date) (Projection, error)

// Verifies: BD-004, BD-005, BD-006, BD-007, BD-008, BD-009, BD-010, UI-011
func TestProjectionCases(t *testing.T)
```

This supports questions such as:

- Why does this behavior exist?
- Which specification directs this code?
- Where is a requirement implemented?
- What verifies it?
- What might need to change when the requirement changes?

Requirement IDs identify the agreements. Architecture decision records explain the reasoning and tradeoffs behind significant choices.

Traceability checks help identify missing connections and invalid references. A complete mapping does not prove correctness. Tests, code review, and hands-on verification remain necessary. Deferred requirements stay visible and do not fail the check for a missing link.

```bash
docker compose --profile trace run --rm trace check
docker compose --profile trace run --rm trace report -o docs/traceability/report.md
```

The image build and the test profile run the same check before the Go suite. There is no CI workflow in this repository.

## Human decisions, agent implementation

The human role is to define goals, evaluate tradeoffs, approve intended behavior, and assess whether the result solves the problem.

The agent helps translate those decisions into specifications, code, tests, and supporting documentation.

Agent-generated specifications and tests also require scrutiny. An agent can misunderstand a requirement and produce both code and tests that agree with that misunderstanding. Small increments and concrete acceptance criteria make those mistakes easier to detect.

## The application

The dashboard is organized around reusable widget types. Each instance stores its user-entered configuration and content in PostgreSQL.

Widgets provide a concise summary on the homepage and link to a dedicated detail view. The registered types are Burndown, Streak, Countdown, Decision Countdown, and Tally.

You can create a Burndown, see its projected card, open the detail page, edit settings, and delete it after confirmation. The calculation engine treats an unconfirmed schedule as a forecast, counts a linked actual once, and resets the baseline from a stored balance observation. Amounts are integer minor units. The projection excludes interest and other increases.

These specified behaviors are not built yet:

- Recording, editing, and deleting actuals and observations in the interface ([BD-014](docs/specs/0002-burndown.md)).
- The detail chart ([BD-013](docs/specs/0002-burndown.md)).

Widget types own their domain logic, validation, presentation, and tests behind a small shared contract. They run within one application, with clear module boundaries. How to add a type is at the end of this file.

Personal information belongs in the database, not in source code, fixtures, specifications, or committed configuration.

Authentication is not implemented. The published web port binds to localhost. Do not expose the application on a network until that decision is revisited.

## Technology choices

- **Go:** server-side application logic.
- **templ:** server-rendered HTML components.
- **HTMX:** targeted browser interactions.
- **Tailwind CSS and daisyUI:** styling and shared UI components.
- **PostgreSQL:** persistent application data.
- **Docker Compose:** local application and database runtime.

Pinned versions are in [docs/decisions/0001-initial-stack.md](docs/decisions/0001-initial-stack.md). The visual direction is **Midnight Spectrum**: dark navy surfaces, spectrum accents, and the Cyan Anchor mark.

## Quality and verification

The engineering requirements include:

- Meaningful automated coverage of handwritten functions and methods.
- Integration checks for persistence and migrations.
- Browser-level verification of important user workflows.
- Repeatable security scans and documented manual security checks.
- Traceability between requirements, implementation, and verification.
- Explicit reporting of gaps, failures, and checks that could not run.

These are project expectations, not a claim that every check is currently implemented or passing. Recorded results for each increment live in [docs/plans/0002-burndown-increments.md](docs/plans/0002-burndown-increments.md). This README does not restate those results as a current pass.

| Expectation | Where it stands |
| --- | --- |
| Go tests for handlers, the Burndown engine, CSRF, migrations, and the traceability tool | Present. The image build runs `go test -count=1 ./...` after the traceability check. That build has no `DATABASE_URL`, so PostgreSQL integration tests skip there. |
| PostgreSQL integration tests | Present. They run under the test profile below, and they refuse a database name that does not end in `_test` ([TEST-001](docs/testing.md)). |
| One command for race tests, coverage, the browser flow, and container recreation | Specified as [TEST-002](docs/testing.md). `scripts/test.sh` is not in the repository. |
| A function-to-test map that fails when a handwritten function is unlisted | Specified as [TEST-003](docs/testing.md). The map in that document is empty, and `internal/testmap` is not in the repository. |
| chromedp browser tests | Specified as [TEST-004](docs/testing.md). `internal/browser` is not in the repository. |
| govulncheck, gosec, gitleaks, and Trivy | Specified as [SEC-007](docs/security.md). `scripts/security-check.sh` is not in the repository. |
| Local binding, CSRF, escaping, parameterized SQL, and redacted logs | Specified and implemented. See [docs/security.md](docs/security.md) and [docs/verification/manual.md](docs/verification/manual.md). A written procedure is not a recorded pass. |
| Widget rows survive recreating the app container | Specified as [CORE-011](docs/specs/0001-dashboard-foundation.md). `scripts/start_test.sh` checks an isolated Compose project. Recorded results live in the increment plan. |

### Tests

Docker and Compose are enough. Go, Node, and PostgreSQL are not required on the host.

```bash
docker compose --profile test run --rm test
```

That command runs the traceability check, then:

```bash
go test -race -count=1 -timeout 180s ./...
```

`DATABASE_URL` for that command points at `dashboard_test`. The suite creates that database if it is missing. It does not use the dashboard database that holds the widgets you created.

The startup scripts are checked with Docker, on an isolated Compose project:

```bash
./scripts/start_test.sh
```

### Security

The application controls that exist today are localhost publication, CSRF on state-changing browser requests, parameterized SQL, escaped widget text, and logs that omit widget content, form bodies, and database credentials. There is no authentication.

The scanner command specified in [docs/security.md](docs/security.md) is `scripts/security-check.sh`. That script is not in the repository, so there is no scanner command to run yet. A scanner run with no findings would still not prove the application is secure.

## Start

The primary command is `./start.sh`, described in Quick start. It runs `docker compose up --build -d` from the repository directory, waits for `GET /healthz`, and prints `http://127.0.0.1:8080/` unless `DASHBOARD_PORT` is set. The first start downloads images and compiles templates and frontend assets inside the image build. A new database then receives the demo widgets described below unless seeding is disabled.

`./stop.sh` runs `docker compose down` and keeps the named volume. A later `./start.sh` uses that same data.

The process inside the container listens on 8080. Compose publishes the chosen host port on `127.0.0.1` only. PostgreSQL is not published on the host. A new database receives the two demo widgets below unless `DASHBOARD_DEMO_SEED=false`. After initialization, the dashboard shows the widgets stored in PostgreSQL.

`docker compose up --build` still starts the same services. The scripts are the supported entry points.

## Configuration

Compose supplies local defaults. Copy `.env.example` to `.env` only to override them. The example values are generic local-development settings, not production secrets.

| Variable | Compose default | Binary default when unset |
| --- | --- | --- |
| `DATABASE_URL` | `postgres://dashboard:dashboard@postgres:5432/dashboard?sslmode=disable` | required |
| `HTTP_ADDR` | `0.0.0.0:8080` | `127.0.0.1:8080` |
| `COOKIE_SECURE` | `false` | `false` |
| `DASHBOARD_TIMEZONE` | `UTC` | `UTC` |
| `DASHBOARD_DEMO_SEED` | `true` | `true` when unset; `false` or `0` disables |

The process inside the container listens on all interfaces so Docker can forward traffic. PostgreSQL is not published to the host.

Set `COOKIE_SECURE=true` only when the site is served over HTTPS. Leave it false for local HTTP, or the browser will not store the CSRF cookie.

An invalid `DASHBOARD_DEMO_SEED` value stops startup before any widget is inserted.

## Demo data

A fresh database, with seeding left on and no widgets yet, opens with two fictional Burndown widgets and one fictional example of each other widget type:

| Widget | Starting balance | Target | Monthly principal reduction |
| --- | --- | --- | --- |
| Demo Mortgage — Standard | $102,000 | $0 | $1,000 |
| Demo Mortgage — Accelerated | $102,000 | $0 | $5,000 |

Both mortgages use USD. The starting date is the civil date in `DASHBOARD_TIMEZONE` when initialization runs, and the first reduction is one calendar month later. Each widget stores that opening balance as an observation. Neither stores a payment history. The cards and detail pages calculate the projected remaining balance, estimated completion, and days remaining. Projections include principal reductions only and exclude interest, escrow, fees, and other balance changes.

The other examples, calculated once from that same seed date, are:

| Widget | Type | What it shows |
| --- | --- | --- |
| Demo — Daily Reading | Streak | A commitment to read for 15 minutes, started 11 days earlier, so the seed date shows 12 days. No earlier runs. |
| Demo — Mountain Getaway | Countdown | A fictional trip 45 days after the seed date. |
| Demo — Morning Focus Experiment | Decision Countdown | A weekday focus experiment that started 7 days earlier and reviews 14 days later. No decision is recorded yet. |
| Demo — Focus Sessions | Tally | 12 sessions toward a goal of 30, stored as one labeled opening entry. |

The widgets are ordinary rows in PostgreSQL. Edit or delete them in the same way as a widget you created. Each demo batch is recorded and is not repeated: a restart does not recreate a deleted demo, overwrite an edit, or fill a dashboard that you emptied. An installation that already had widgets before the first initialization is left as it is. An installation that already received the mortgage demos receives the four newer examples once, and does not receive a second pair of mortgages.

Set `DASHBOARD_DEMO_SEED=false` before the first startup to skip the demos. That decision is stored, so a later restart does not insert them. These examples are the only dashboard content in the repository. Personal titles, amounts, and other personal data stay out of source control. The fixtures live in `internal/demo`, separate from generic widget logic.

## Migrations

SQL files live in `internal/migrate/sql/` and are named `NNN_description.sql`. The server applies them before it accepts requests. Each file is stored with its SHA-256 checksum.

- Run `docker compose up --build` against an empty database and the migrations run automatically.
- Applying the same files again does nothing when the checksums still match.
- Do not edit a file that has already been applied. Add a new numbered file instead. A checksum mismatch stops startup.
- Files are split on semicolons. Do not put a semicolon inside a string literal.
- There are no down migrations.

## Add a widget type

Widget types are registered Go modules. There is no plugin loader. The contract is in [docs/specs/architecture.md](docs/specs/architecture.md).

1. Add a module under `internal/widget/<type>` with its validation, domain logic, and templ views.
2. Register it and import the package from `internal/web`.
3. Add tests that use synthetic data and cite the new requirement IDs.
4. Add a SQL migration only if the shared `widgets` columns are not enough. Type-specific fields belong in the `data` JSON object.

Common columns are `id`, `type`, `title`, `created_at`, `updated_at`, and `data`. Burndown stores minor-unit amounts as decimal strings and rejects unknown JSON fields.

## Data lifecycle

PostgreSQL data is stored in the named volume `postgres_data`.

- `./stop.sh` and `docker compose down` stop containers and keep the volume. Widget data is still there on the next `./start.sh`.
- `docker compose down -v` deletes the volume and every widget in it. The startup scripts never run that command.
- Startup and shutdown never delete data.

[CORE-011](docs/specs/0001-dashboard-foundation.md) is checked by `scripts/start_test.sh` on an isolated Compose project. That script removes only its own test volume at the end.

## Generated files

These outputs are not committed. The image build creates them.

```bash
templ generate
npx @tailwindcss/cli -i assets/app.css -o internal/web/staticfiles/app.css --minify
cp node_modules/htmx.org/dist/htmx.min.js internal/web/staticfiles/htmx.min.js
```

`templ` is `github.com/a-h/templ/cmd/templ` at the version in [docs/decisions/0001-initial-stack.md](docs/decisions/0001-initial-stack.md). Tailwind also needs the dependencies in `package.json`. A normal `docker compose build` runs all three commands.

## Troubleshooting

- **Port 8080 is in use.** `./start.sh` exits with a message and does not stop the other process. Set `DASHBOARD_PORT` in `.env`, for example `DASHBOARD_PORT=8081`, and run `./start.sh` again.
- **The app exits during startup.** Run `docker compose logs app`. A configuration or migration error is printed without the database password.
- **PostgreSQL stays unhealthy.** Run `docker compose logs postgres`.
- **A migration checksum error.** Leave the applied file unchanged and add a new file.
- **You want an empty database.** `docker compose down -v` removes the volume. The next start creates a new empty database. This deletes saved widgets.

## What this project demonstrates

This repository is an experiment in directing AI-assisted engineering through explicit, version-controlled intent.

It explores how specifications, modular design, requirement traceability, and verification can support a development process where agents perform substantial implementation work while humans retain responsibility for product decisions and engineering judgment.

The approach will evolve as the project grows. Part of the experiment is learning which documentation improves implementation quality and which creates unnecessary maintenance.
