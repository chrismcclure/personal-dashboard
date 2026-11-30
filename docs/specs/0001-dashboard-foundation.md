# 0001 Dashboard foundation

## Outcome

A local dashboard. A fresh installation can open with the two approved demo widgets in DATA-007. The user can open a type selector, create a registered widget, view it, edit it, and delete it after confirmation. Data remains in PostgreSQL across container recreation when the named volume is kept.

The registered types are Burndown, specified in `docs/specs/0002-burndown.md`, and Streak, Countdown, Decision Countdown, and Tally, specified in `docs/specs/0003-more-widgets.md`. The earlier Note type is withdrawn. A stored Note row is treated as an unavailable type: it can be opened and deleted, and it cannot be edited.

## Routes

| Method | Path | Behavior |
| --- | --- | --- |
| GET | `/` | Dashboard, or the empty state when there are no instances |
| GET | `/widgets/new` | Registered widget types |
| GET | `/new/{type}` | Create form for a known type. Unknown type is 404 |
| POST | `/widgets` | Create an instance from the submitted type and fields |
| GET | `/widgets/{id}` | Detail page. Unknown or malformed id is 404 |
| GET | `/widgets/{id}/edit` | Edit form. An unavailable type cannot be edited |
| POST | `/widgets/{id}` | Update the instance |
| GET | `/widgets/{id}/delete` | Confirmation page. Does not delete |
| POST | `/widgets/{id}/delete` | Delete only when `confirm=yes` |
| GET | `/healthz` | Database health check |
| GET | `/static/app.css` | Compiled stylesheet |
| GET | `/static/htmx.min.js` | HTMX |

The create form lives at `/new/{type}` rather than under `/widgets/{id}`. Those two patterns overlap in `net/http`'s multiplexer. Any other path returns a 404 page. Successful create and update redirect to the detail page. Successful delete redirects to `/`. A validation failure responds with `422` and leaves stored data unchanged.

## Shell behavior

Homepage layout, color, and empty-state copy are specified in `docs/specs/dashboard-design.md`. The header action and the empty-state action both open the type selector.

The selector lists every registered type by its name and description and links to that type's form. The dashboard card and detail page are rendered by the type module. Each card links to its detail page. Detail pages link back to the dashboard.

Instances are listed by `updated_at` descending, then `id` ascending. Editing one instance does not change another.

The delete page names the widget by its title and asks for confirmation. The widget is removed only by submitting `confirm=yes`.

## Validation and errors

Type-specific messages are specified with that type. These shell messages are shared:

- Unknown create type: "That widget type was not found."
- Delete without confirmation: "Confirm deletion to remove this widget."
- Oversized submission: "The submission is too large."
- Unreadable form: "The form could not be read."
- CSRF failure: 403 and "The form expired. Reload the page and try again."
- Missing widget: 404 and "Widget not found."
- Unknown page: 404 and "Page not found."
- Unexpected failure: 500 and "Something went wrong. Try again in a moment." Internal details are not shown.

## Interface

The layout uses Tailwind CSS, daisyUI, and the tokens in `docs/specs/dashboard-design.md`. It stays readable on a narrow phone width and on a desktop width, and keeps a visible focus style. Inputs have labels. User content is escaped text.

Create and edit forms post as normal HTML. With HTMX, a 422 response replaces the form. Success uses a redirect. The delete confirmation is a full page so it works without JavaScript.

## Runtime

`./start.sh` is the documented startup command. It requires Docker Engine and Docker Compose, works from any working directory, and runs `docker compose up --build -d`. The web port is published on `127.0.0.1:8080` unless `DASHBOARD_PORT` is set. Migrations run inside the application before it serves database-backed pages. Demo initialization runs after those migrations and before the server listens. DATA-007 and DATA-008 define the two approved widgets, the one-time marker, and `DASHBOARD_DEMO_SEED`. There is no separate migration service. `./start.sh` prints the localhost URL only after `GET /healthz` returns 200. `./stop.sh` runs `docker compose down` and keeps the named volume. `docker compose up --build` remains the same runtime underneath the scripts.

On the first run, when `.env` is absent, `./start.sh` copies `.env.example` to `.env` and sets mode 0600. It does not overwrite an existing `.env` and does not generate a new database password. The generic Compose password is the local credential. A generated password would not match a volume already initialized with that credential, and the default local setup needs no other secret. `.env` stays untracked.

Widget rows survive `docker compose down` and a later `docker compose up` because they live in the `postgres_data` volume. `docker compose down -v` deletes that volume and the data. Routine startup and shutdown do not delete data.

Authentication is not implemented. The host binding is localhost. Do not publish this application on a network until authentication and exposure are specified.

`scripts/test.sh` runs the automated suite and writes a coverage report. `scripts/security-check.sh` runs the checks in `docs/security.md`. Both use containers and do not require Go, Node, or PostgreSQL on the host.

## Acceptance criteria

These criteria keep their numbers. The requirement record is the testable statement. This list is the index.

1. CORE-001. A fresh checkout can be started using the documented Docker Compose workflow, with only Docker and Compose required on the host.
2. CORE-002. Database migrations run successfully against an empty database.
3. UI-002, DATA-007, DATA-008, and DATA-009. With no widgets, the dashboard displays an empty state. A fresh database may instead show the approved demos. Startup does not add widgets merely because the dashboard is empty.
4. WIDGET-001. Add widget lists each registered type and opens that type's create form.
5. UI-006. A created widget appears as a clickable dashboard card.
6. CORE-005. Opening the card shows its detail page.
7. CORE-005. A user can edit the widget and see the updated information.
8. CORE-007. A user can delete a widget after confirmation.
9. CORE-008. Multiple widget instances work independently.
10. CORE-011. Widget data survives stopping and recreating containers while retaining the named volume.
11. BD-003. Invalid input produces useful errors without corrupting data.
12. SEC-003 and CORE-006. User content is escaped, and unknown widget IDs return an appropriate not-found response.
13. DATA-002. No personal content or secrets are committed.
14. UI-004. The interface is usable on desktop and mobile-sized screens.
15. TEST-002 and TEST-003. `scripts/test.sh` covers validation, persistence, HTTP handlers, and browser create, view, edit, and delete. It writes a coverage report. Handwritten functions are mapped in `docs/testing.md`.
16. CORE-004. `GET /healthz` reports success only when the database accepts a ping, and reports failure when it does not.
17. SEC-007. `scripts/security-check.sh` runs the pinned scanners and fails on the thresholds in `docs/security.md`. An unavailable scanner or a failed database update is a failed check.
18. CORE-016, CORE-017, and CORE-018. `./start.sh` starts the local stack and `./stop.sh` stops it without deleting data.
19. STK-001 through STK-006, CD-001 through CD-004, DC-001 through DC-006, and TLY-001 through TLY-006. Streak, Countdown, Decision Countdown, and Tally can be selected, created, viewed, edited, and deleted. Their calculations use the supplied civil date.

## Requirement records

Records in this document are the shell, runtime, and selection requirements. Visual rules are UI records in `docs/specs/dashboard-design.md`. Burndown calculation is in `docs/specs/0002-burndown.md`.

### CORE-001

- Status: active
- Verification: manual review
- Scope: delivered

A fresh checkout starts with `docker compose up --build`. Only Docker and Compose are required on the host.

### CORE-002

- Status: active
- Verification: automated test
- Scope: delivered

Database migrations run successfully against an empty database. Applying the same files again does nothing when the checksums still match.

### CORE-003

- Status: active
- Verification: automated test
- Scope: delivered

A migration that fails rolls back and is not recorded. Editing a file that was already applied fails the next run. Add a new file instead.

### CORE-004

- Status: active
- Verification: automated test
- Scope: delivered

GET /healthz returns 200 and ok only when the database ping succeeds, and 503 and unavailable when it does not.

### CORE-005

- Status: active
- Verification: automated test
- Scope: delivered

Successful create and update redirect to the detail page. A validation failure responds with 422 and leaves stored data unchanged.

### CORE-006

- Status: active
- Verification: automated test
- Scope: delivered

An unknown or malformed widget id returns 404 and "Widget not found." An unknown page returns 404 and "Page not found." An unknown create type returns 404 and "That widget type was not found."

### CORE-007

- Status: active
- Verification: automated test
- Scope: delivered

The delete page names the widget and does not delete it. The widget is removed only by submitting confirm=yes. Any other submission returns "Confirm deletion to remove this widget." and leaves the row in place.

### CORE-008

- Status: active
- Verification: automated test
- Scope: delivered

Instances are listed by updated_at descending, then id ascending. Editing one instance does not change another.

### CORE-009

- Status: active
- Verification: automated test
- Scope: delivered

An unexpected failure returns 500 and "Something went wrong. Try again in a moment." Internal details are not shown.

### CORE-010

- Status: active
- Verification: automated test
- Scope: delivered

Create and edit forms post as normal HTML. With HTMX, a 422 response replaces the form and does not return the full document. Success uses a redirect.

### CORE-011

- Status: active
- Verification: automated test
- Scope: delivered

Widget rows survive stopping and recreating containers while the named volume is kept. `docker compose down` keeps `postgres_data`. `docker compose down -v` deletes it. Startup and shutdown do not delete data.

### CORE-012

- Status: active
- Verification: automated test
- Scope: delivered

Startup fails when configuration is missing or invalid. HTTP_ADDR defaults to 127.0.0.1:8080 when unset. DASHBOARD_TIMEZONE defaults to UTC. An invalid zone fails startup.

### CORE-013

- Status: active
- Verification: manual review
- Scope: delivered

The server starts only after migrations succeed. On SIGINT or SIGTERM it stops accepting connections, finishes in-flight requests, and closes the database pool. Startup failures are logged without database credentials or widget content.

### CORE-014

- Status: retired
- Verification: automated test
- Scope: delivered
- Replaced-by: CORE-015

GET /favicon.ico returns 204. GET /static/app.css and GET /static/htmx.min.js serve the compiled stylesheet and HTMX.

### CORE-015

- Status: active
- Verification: automated test
- Scope: delivered

GET /static/app.css and GET /static/htmx.min.js serve the compiled stylesheet and HTMX. GET /favicon.ico returns the brand icon file with an image content type and does not redirect to a page.

### CORE-016

- Status: active
- Verification: automated test
- Scope: delivered

`./start.sh` resolves the repository from its own path and therefore works from any working directory. The host needs Docker Engine and Docker Compose, with the engine running, and does not need Go, Node, or PostgreSQL. When `.env` is absent the script copies `.env.example` to `.env` and sets mode 0600. An existing `.env` is left byte for byte, including the database credential. The script does not generate a database password. Windows runs this Bash script inside WSL2.

### CORE-017

- Status: active
- Verification: automated test
- Scope: delivered

`./start.sh` builds and starts the Compose application and PostgreSQL in the background. It polls GET /healthz until `DASHBOARD_START_TIMEOUT` seconds have passed, default 180, and prints the localhost URL only after a 200 response. Exit 0 is that success. Exit 1 means Docker, Compose, or the engine is unavailable. Exit 2 means the build or Compose start failed, or the application container exited for another reason. Exit 3 means migrations failed. Exit 4 means the health deadline passed. Exit 5 means the published port is occupied by something other than this Compose application. The script does not kill other processes, delete volumes, print secrets, or remove containers after a failure.

### CORE-018

- Status: active
- Verification: automated test
- Scope: delivered

`./stop.sh` runs `docker compose down` without removing named volumes. A later `./start.sh` uses the same volume. While the stack is running, `docker compose logs app` shows the application log.

### WIDGET-001

- Status: active
- Verification: automated test
- Scope: delivered

Add widget lists each registered type by name and description and opens that type's create form. The registered types are Burndown, Streak, Countdown, Decision Countdown, and Tally.

### WIDGET-003

- Status: active
- Verification: automated test
- Scope: delivered

A stored type that is not registered can be opened and deleted, and cannot be edited. It shows "This widget type is not available in this version." Raw JSON is not shown.

### WIDGET-009

- Status: retired
- Verification: manual review
- Scope: delivered
- Replaced-by: WIDGET-001

The first widget type is a Note with a title and a plain-text body.
