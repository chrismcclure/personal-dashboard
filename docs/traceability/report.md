# Traceability report

Generated from requirement records and `Implements` / `Verifies` annotations. A link means the reference exists. It does not mean the check passed, and a complete mapping does not prove the requirement is satisfied.

Execution evidence stays in `docs/plans/`. This report does not record pass or fail results.

Requirements: 92 active, 0 proposed, 4 retired.

## Delivered

### BD-001

The registered id is burndown. The selector name is Burndown. The description is "Track a remaining amount and estimate when it reaches a target."

- Status: active
- Scope: delivered
- Verification method: automated test
- Specification: [docs/specs/0002-burndown.md:127](../specs/0002-burndown.md)
- Implementation: [internal/widget/burndown/module.go:20](../../internal/widget/burndown/module.go)
- Verification: [internal/web/handlers_test.go:452](../../internal/web/handlers_test.go)

### BD-002

widgets.data is a JSON object with unit, scale, start_amount, start_date, target_amount, schedules, actuals, and observations, using the fields in Stored document. Unknown fields are rejected. Amount strings are base-10 integers with no fraction and no exponent.

- Status: active
- Scope: delivered
- Verification method: automated test
- Specification: [docs/specs/0002-burndown.md:135](../specs/0002-burndown.md)
- Implementation: [internal/widget/burndown/document.go:88](../../internal/widget/burndown/document.go)
- Verification: [internal/widget/burndown/project_test.go:218](../../internal/widget/burndown/project_test.go)

### BD-003

Validation enforces the input rules in this document, returns 422 with the specified field message, and leaves stored data unchanged. Scale cannot change after creation. Editing settings preserves recorded actuals and observations.

- Status: active
- Scope: delivered
- Verification method: automated test
- Specification: [docs/specs/0002-burndown.md:143](../specs/0002-burndown.md)
- Implementation: [internal/widget/burndown/validate.go:19](../../internal/widget/burndown/validate.go)
- Verification: [internal/web/handlers_test.go:149](../../internal/web/handlers_test.go), [internal/widget/burndown/project_test.go:165](../../internal/widget/burndown/project_test.go)

### BD-004

A scheduled occurrence with no linked actual does not change today's projected remaining, including an occurrence on or before the as-of date. A missed forecast stays unconfirmed.

- Status: active
- Scope: delivered
- Verification method: automated test
- Specification: [docs/specs/0002-burndown.md:151](../specs/0002-burndown.md)
- Implementation: [internal/widget/burndown/project.go:38](../../internal/widget/burndown/project.go)
- Verification: [internal/demo/demo_test.go:10](../../internal/demo/demo_test.go), [internal/widget/burndown/project_test.go:44](../../internal/widget/burndown/project_test.go)

### BD-005

A linked actual counts once. Its scheduled occurrence is not also subtracted. An unlinked actual reduces the remaining amount and does not confirm a schedule by date or amount.

- Status: active
- Scope: delivered
- Verification method: automated test
- Specification: [docs/specs/0002-burndown.md:159](../specs/0002-burndown.md)
- Implementation: [internal/widget/burndown/project.go:38](../../internal/widget/burndown/project.go)
- Verification: [internal/widget/burndown/project_test.go:44](../../internal/widget/burndown/project_test.go)

### BD-006

If an observation exists on or before the as-of date, the latest one is the baseline at the end of its date. Events on or before that date are not applied again. The recorded balance is shown separately from today's projected remaining.

- Status: active
- Scope: delivered
- Verification method: automated test
- Specification: [docs/specs/0002-burndown.md:167](../specs/0002-burndown.md)
- Implementation: [internal/widget/burndown/project.go:38](../../internal/widget/burndown/project.go)
- Verification: [internal/demo/demo_test.go:10](../../internal/demo/demo_test.go), [internal/widget/burndown/project_test.go:44](../../internal/widget/burndown/project_test.go)

### BD-007

The projected remaining is not reduced below the target. The stored actual amount is kept even when it is larger than what remained.

- Status: active
- Scope: delivered
- Verification method: automated test
- Specification: [docs/specs/0002-burndown.md:175](../specs/0002-burndown.md)
- Implementation: [internal/widget/burndown/project.go:38](../../internal/widget/burndown/project.go)
- Verification: [internal/demo/demo_test.go:10](../../internal/demo/demo_test.go), [internal/widget/burndown/project_test.go:44](../../internal/widget/burndown/project_test.go)

### BD-008

Estimated completion walks future unconfirmed occurrences after the as-of date in date order, then schedule id order. Days remaining are the civil-day difference. If the target is already reached, days remaining are 0. If no occurrence can reach the target within 100 years, completion is unknown. Progress is the specified integer percentage, clamped from 0 to 100.

- Status: active
- Scope: delivered
- Verification method: automated test
- Specification: [docs/specs/0002-burndown.md:183](../specs/0002-burndown.md)
- Implementation: [internal/widget/burndown/project.go:38](../../internal/widget/burndown/project.go)
- Verification: [internal/demo/demo_test.go:10](../../internal/demo/demo_test.go), [internal/web/handlers_test.go:628](../../internal/web/handlers_test.go), [internal/widget/burndown/project_test.go:44](../../internal/widget/burndown/project_test.go)

### BD-009

The engine uses the supplied as-of date and does not read the clock. Weekly steps are 7 days, biweekly steps are 14 days, and monthly dates clamp to the last day of a short month, including Gregorian leap years, then return to the original day.

- Status: active
- Scope: delivered
- Verification method: automated test
- Specification: [docs/specs/0002-burndown.md:191](../specs/0002-burndown.md)
- Implementation: [internal/widget/burndown/date.go:69](../../internal/widget/burndown/date.go), [internal/widget/burndown/project.go:38](../../internal/widget/burndown/project.go)
- Verification: [internal/demo/demo_test.go:10](../../internal/demo/demo_test.go), [internal/widget/burndown/project_test.go:32](../../internal/widget/burndown/project_test.go), [internal/widget/burndown/project_test.go:44](../../internal/widget/burndown/project_test.go), [internal/widget/burndown/project_test.go:9](../../internal/widget/burndown/project_test.go)

### BD-010

The engine returns an error for a negative reduction, a negative amount, or a target above the start, and that document is not drawn as a normal projection.

- Status: active
- Scope: delivered
- Verification method: automated test
- Specification: [docs/specs/0002-burndown.md:199](../specs/0002-burndown.md)
- Implementation: [internal/widget/burndown/project.go:38](../../internal/widget/burndown/project.go)
- Verification: [internal/widget/burndown/project_test.go:44](../../internal/widget/burndown/project_test.go)

### BD-011

Projected figures are labeled Projected. Unknown completion uses "No estimate". The card and detail show "Projections include principal reductions only and exclude interest, escrow, fees, and other balance changes." The projection does not add interest, escrow, fees, or other balance changes.

- Status: active
- Scope: delivered
- Verification method: automated test
- Specification: [docs/specs/0002-burndown.md:207](../specs/0002-burndown.md)
- Implementation: [internal/widget/burndown/present.go:60](../../internal/widget/burndown/present.go), [internal/widget/burndown/project.go:38](../../internal/widget/burndown/project.go), [internal/widget/burndown/view.templ:89](../../internal/widget/burndown/view.templ)
- Verification: [internal/integration/demo_seed_test.go:31](../../internal/integration/demo_seed_test.go), [internal/web/handlers_test.go:57](../../internal/web/handlers_test.go), [internal/web/handlers_test.go:628](../../internal/web/handlers_test.go)

### BD-012

The detail page shows the full configuration. Settings can be edited without deleting actuals or observations. A start date that would put an existing event before the start is rejected.

- Status: active
- Scope: delivered
- Verification method: automated test
- Specification: [docs/specs/0002-burndown.md:215](../specs/0002-burndown.md)
- Implementation: [internal/web/handlers.go:122](../../internal/web/handlers.go), [internal/web/handlers.go:90](../../internal/web/handlers.go), [internal/widget/burndown/validate.go:19](../../internal/widget/burndown/validate.go), [internal/widget/burndown/view.templ:89](../../internal/widget/burndown/view.templ)
- Verification: [internal/web/handlers_test.go:57](../../internal/web/handlers_test.go), [internal/widget/burndown/project_test.go:165](../../internal/widget/burndown/project_test.go)

### BD-015

Amounts are stored and calculated as integer minor units. A fractional input beyond the scale is rejected. "10.5" at scale 2 is 1050.

- Status: active
- Scope: delivered
- Verification method: automated test
- Specification: [docs/specs/0002-burndown.md:239](../specs/0002-burndown.md)
- Implementation: [internal/widget/burndown/money.go:23](../../internal/widget/burndown/money.go), [internal/widget/burndown/validate.go:19](../../internal/widget/burndown/validate.go)
- Verification: [internal/demo/demo_test.go:10](../../internal/demo/demo_test.go), [internal/widget/burndown/project_test.go:138](../../internal/widget/burndown/project_test.go), [internal/widget/burndown/project_test.go:165](../../internal/widget/burndown/project_test.go)

### CD-001

Countdown is a registered widget type named Countdown. Add widget lists it and opens its create form.

- Status: active
- Scope: delivered
- Verification method: automated test
- Specification: [docs/specs/0003-more-widgets.md:97](../specs/0003-more-widgets.md)
- Implementation: [internal/widget/countdown/module.go:20](../../internal/widget/countdown/module.go)
- Verification: [internal/web/widgets_test.go:12](../../internal/web/widgets_test.go)

### CD-002

A Countdown requires a title and a target date and accepts an optional description. Unknown JSON fields are rejected.

- Status: active
- Scope: delivered
- Verification method: automated test
- Specification: [docs/specs/0003-more-widgets.md:105](../specs/0003-more-widgets.md)
- Implementation: [internal/widget/countdown/document.go:36](../../internal/widget/countdown/document.go), [internal/widget/countdown/document.go:75](../../internal/widget/countdown/document.go)
- Verification: [internal/widget/countdown/document_test.go:9](../../internal/widget/countdown/document_test.go)

### CD-003

A future target displays the civil-day count to go, the target date displays Today, and a past target displays the civil-day count ago. The widget remains visible after the target date. Counts use civil dates, including leap days, in the supplied time's location.

- Status: active
- Scope: delivered
- Verification method: automated test
- Specification: [docs/specs/0003-more-widgets.md:113](../specs/0003-more-widgets.md)
- Implementation: [internal/widget/civil/date.go:17](../../internal/widget/civil/date.go), [internal/widget/countdown/document.go:60](../../internal/widget/countdown/document.go), [internal/widget/countdown/view.templ:11](../../internal/widget/countdown/view.templ)
- Verification: [internal/demo/more_test.go:14](../../internal/demo/more_test.go), [internal/web/widgets_test.go:12](../../internal/web/widgets_test.go), [internal/widget/civil/date_test.go:8](../../internal/widget/civil/date_test.go), [internal/widget/countdown/document_test.go:9](../../internal/widget/countdown/document_test.go)

### CD-004

The Countdown card shows the title, the day state, and the target date. The detail shows the description, the target date, and can be edited.

- Status: active
- Scope: delivered
- Verification method: automated test
- Specification: [docs/specs/0003-more-widgets.md:121](../specs/0003-more-widgets.md)
- Implementation: [internal/widget/countdown/view.templ:11](../../internal/widget/countdown/view.templ), [internal/widget/countdown/view.templ:31](../../internal/widget/countdown/view.templ)
- Verification: [internal/web/widgets_test.go:12](../../internal/web/widgets_test.go)

### CORE-001

A fresh checkout starts with `docker compose up --build`. Only Docker and Compose are required on the host.

- Status: active
- Scope: delivered
- Verification method: manual review
- Specification: [docs/specs/0001-dashboard-foundation.md:97](../specs/0001-dashboard-foundation.md)
- Implementation: [Dockerfile:2](../../Dockerfile), [compose.yaml:1](../../compose.yaml)
- Verification: [docs/verification/manual.md:9](../verification/manual.md)

### CORE-002

Database migrations run successfully against an empty database. Applying the same files again does nothing when the checksums still match.

- Status: active
- Scope: delivered
- Verification method: automated test
- Specification: [docs/specs/0001-dashboard-foundation.md:105](../specs/0001-dashboard-foundation.md)
- Implementation: [internal/migrate/migrate.go:87](../../internal/migrate/migrate.go)
- Verification: [internal/integration/integration_test.go:29](../../internal/integration/integration_test.go)

### CORE-003

A migration that fails rolls back and is not recorded. Editing a file that was already applied fails the next run. Add a new file instead.

- Status: active
- Scope: delivered
- Verification method: automated test
- Specification: [docs/specs/0001-dashboard-foundation.md:113](../specs/0001-dashboard-foundation.md)
- Implementation: [internal/migrate/migrate.go:87](../../internal/migrate/migrate.go)
- Verification: [internal/integration/integration_test.go:61](../../internal/integration/integration_test.go)

### CORE-004

GET /healthz returns 200 and ok only when the database ping succeeds, and 503 and unavailable when it does not.

- Status: active
- Scope: delivered
- Verification method: automated test
- Specification: [docs/specs/0001-dashboard-foundation.md:121](../specs/0001-dashboard-foundation.md)
- Implementation: [internal/web/handlers.go:24](../../internal/web/handlers.go)
- Verification: [internal/web/handlers_test.go:286](../../internal/web/handlers_test.go)

### CORE-005

Successful create and update redirect to the detail page. A validation failure responds with 422 and leaves stored data unchanged.

- Status: active
- Scope: delivered
- Verification method: automated test
- Specification: [docs/specs/0001-dashboard-foundation.md:129](../specs/0001-dashboard-foundation.md)
- Implementation: [internal/web/handlers.go:122](../../internal/web/handlers.go), [internal/web/handlers.go:67](../../internal/web/handlers.go), [internal/web/server.go:85](../../internal/web/server.go)
- Verification: [internal/web/handlers_test.go:149](../../internal/web/handlers_test.go), [internal/web/handlers_test.go:57](../../internal/web/handlers_test.go)

### CORE-006

An unknown or malformed widget id returns 404 and "Widget not found." An unknown page returns 404 and "Page not found." An unknown create type returns 404 and "That widget type was not found."

- Status: active
- Scope: delivered
- Verification method: automated test
- Specification: [docs/specs/0001-dashboard-foundation.md:137](../specs/0001-dashboard-foundation.md)
- Implementation: [internal/web/handlers.go:55](../../internal/web/handlers.go), [internal/web/server.go:105](../../internal/web/server.go), [internal/web/server.go:112](../../internal/web/server.go)
- Verification: [internal/web/handlers_test.go:183](../../internal/web/handlers_test.go), [internal/web/handlers_test.go:452](../../internal/web/handlers_test.go)

### CORE-007

The delete page names the widget and does not delete it. The widget is removed only by submitting confirm=yes. Any other submission returns "Confirm deletion to remove this widget." and leaves the row in place.

- Status: active
- Scope: delivered
- Verification method: automated test
- Specification: [docs/specs/0001-dashboard-foundation.md:145](../specs/0001-dashboard-foundation.md)
- Implementation: [internal/web/handlers.go:158](../../internal/web/handlers.go), [internal/web/handlers.go:169](../../internal/web/handlers.go)
- Verification: [internal/web/handlers_test.go:57](../../internal/web/handlers_test.go)

### CORE-008

Instances are listed by updated_at descending, then id ascending. Editing one instance does not change another.

- Status: active
- Scope: delivered
- Verification method: automated test
- Specification: [docs/specs/0001-dashboard-foundation.md:153](../specs/0001-dashboard-foundation.md)
- Implementation: [internal/store/memory.go:28](../../internal/store/memory.go), [internal/store/postgres.go:24](../../internal/store/postgres.go)
- Verification: [internal/store/memory_test.go:11](../../internal/store/memory_test.go), [internal/web/handlers_test.go:131](../../internal/web/handlers_test.go)

### CORE-009

An unexpected failure returns 500 and "Something went wrong. Try again in a moment." Internal details are not shown.

- Status: active
- Scope: delivered
- Verification method: automated test
- Specification: [docs/specs/0001-dashboard-foundation.md:161](../specs/0001-dashboard-foundation.md)
- Implementation: [internal/web/server.go:97](../../internal/web/server.go)
- Verification: [internal/web/handlers_test.go:400](../../internal/web/handlers_test.go)

### CORE-010

Create and edit forms post as normal HTML. With HTMX, a 422 response replaces the form and does not return the full document. Success uses a redirect.

- Status: active
- Scope: delivered
- Verification method: automated test
- Specification: [docs/specs/0001-dashboard-foundation.md:169](../specs/0001-dashboard-foundation.md)
- Implementation: [internal/web/handlers.go:192](../../internal/web/handlers.go), [internal/web/server.go:85](../../internal/web/server.go)
- Verification: [internal/web/handlers_test.go:254](../../internal/web/handlers_test.go)

### CORE-011

Widget rows survive stopping and recreating containers while the named volume is kept. `docker compose down` keeps `postgres_data`. `docker compose down -v` deletes it. Startup and shutdown do not delete data.

- Status: active
- Scope: delivered
- Verification method: automated test
- Specification: [docs/specs/0001-dashboard-foundation.md:177](../specs/0001-dashboard-foundation.md)
- Implementation: [compose.yaml:1](../../compose.yaml), [scripts/runtime.sh:2](../../scripts/runtime.sh), [stop.sh:2](../../stop.sh)
- Verification: [scripts/start_test.sh:2](../../scripts/start_test.sh)

### CORE-012

Startup fails when configuration is missing or invalid. HTTP_ADDR defaults to 127.0.0.1:8080 when unset. DASHBOARD_TIMEZONE defaults to UTC. An invalid zone fails startup.

- Status: active
- Scope: delivered
- Verification method: automated test
- Specification: [docs/specs/0001-dashboard-foundation.md:185](../specs/0001-dashboard-foundation.md)
- Implementation: [internal/config/config.go:26](../../internal/config/config.go)
- Verification: [internal/config/config_test.go:19](../../internal/config/config_test.go), [internal/config/config_test.go:44](../../internal/config/config_test.go), [internal/config/config_test.go:8](../../internal/config/config_test.go)

### CORE-013

The server starts only after migrations succeed. On SIGINT or SIGTERM it stops accepting connections, finishes in-flight requests, and closes the database pool. Startup failures are logged without database credentials or widget content.

- Status: active
- Scope: delivered
- Verification method: manual review
- Specification: [docs/specs/0001-dashboard-foundation.md:193](../specs/0001-dashboard-foundation.md)
- Implementation: [cmd/dashboard/main.go:25](../../cmd/dashboard/main.go)
- Verification: [docs/verification/manual.md:20](../verification/manual.md)

### CORE-015

GET /static/app.css and GET /static/htmx.min.js serve the compiled stylesheet and HTMX. GET /favicon.ico returns the brand icon file with an image content type and does not redirect to a page.

- Status: active
- Scope: delivered
- Verification method: automated test
- Specification: [docs/specs/0001-dashboard-foundation.md:210](../specs/0001-dashboard-foundation.md)
- Implementation: [internal/web/handlers.go:17](../../internal/web/handlers.go), [internal/web/static.go:29](../../internal/web/static.go), [internal/web/static.go:36](../../internal/web/static.go), [internal/web/static.go:43](../../internal/web/static.go)
- Verification: [internal/web/handlers_test.go:286](../../internal/web/handlers_test.go), [internal/web/handlers_test.go:329](../../internal/web/handlers_test.go)

### CORE-016

`./start.sh` resolves the repository from its own path and therefore works from any working directory. The host needs Docker Engine and Docker Compose, with the engine running, and does not need Go, Node, or PostgreSQL. When `.env` is absent the script copies `.env.example` to `.env` and sets mode 0600. An existing `.env` is left byte for byte, including the database credential. The script does not generate a database password. Windows runs this Bash script inside WSL2.

- Status: active
- Scope: delivered
- Verification method: automated test
- Specification: [docs/specs/0001-dashboard-foundation.md:218](../specs/0001-dashboard-foundation.md)
- Implementation: [scripts/runtime.sh:2](../../scripts/runtime.sh), [start.sh:2](../../start.sh)
- Verification: [scripts/start_test.sh:2](../../scripts/start_test.sh)

### CORE-017

`./start.sh` builds and starts the Compose application and PostgreSQL in the background. It polls GET /healthz until `DASHBOARD_START_TIMEOUT` seconds have passed, default 180, and prints the localhost URL only after a 200 response. Exit 0 is that success. Exit 1 means Docker, Compose, or the engine is unavailable. Exit 2 means the build or Compose start failed, or the application container exited for another reason. Exit 3 means migrations failed. Exit 4 means the health deadline passed. Exit 5 means the published port is occupied by something other than this Compose application. The script does not kill other processes, delete volumes, print secrets, or remove containers after a failure.

- Status: active
- Scope: delivered
- Verification method: automated test
- Specification: [docs/specs/0001-dashboard-foundation.md:226](../specs/0001-dashboard-foundation.md)
- Implementation: [scripts/runtime.sh:2](../../scripts/runtime.sh), [start.sh:2](../../start.sh)
- Verification: [scripts/start_test.sh:2](../../scripts/start_test.sh)

### CORE-018

`./stop.sh` runs `docker compose down` without removing named volumes. A later `./start.sh` uses the same volume. While the stack is running, `docker compose logs app` shows the application log.

- Status: active
- Scope: delivered
- Verification method: automated test
- Specification: [docs/specs/0001-dashboard-foundation.md:234](../specs/0001-dashboard-foundation.md)
- Implementation: [scripts/runtime.sh:2](../../scripts/runtime.sh), [stop.sh:2](../../stop.sh)
- Verification: [scripts/start_test.sh:2](../../scripts/start_test.sh)

### DATA-001

A widget instance is stored in PostgreSQL with id, type, title, data, created_at, and updated_at. Burndown amounts in data are decimal strings of integer minor units, never JSON floats.

- Status: active
- Scope: delivered
- Verification method: automated test
- Specification: [docs/specs/architecture.md:138](../specs/architecture.md)
- Implementation: [internal/store/postgres.go:24](../../internal/store/postgres.go), [internal/store/postgres.go:66](../../internal/store/postgres.go), [internal/widget/burndown/money.go:23](../../internal/widget/burndown/money.go)
- Verification: [internal/integration/integration_test.go:106](../../internal/integration/integration_test.go), [internal/widget/burndown/project_test.go:138](../../internal/widget/burndown/project_test.go), [internal/widget/burndown/project_test.go:165](../../internal/widget/burndown/project_test.go)

### DATA-002

User-entered titles, amounts, units, dates, schedules, actuals, observations, and other personal data are not committed in source, templates, fixtures, migrations, documentation, or tracked configuration. Tests use synthetic data only. DATA-007 and DATA-009 name the only synthetic dashboard fixtures allowed in source. They are not personal data, and they stay separate from generic widget logic.

- Status: active
- Scope: delivered
- Verification method: manual review
- Specification: [docs/specs/product.md:76](../specs/product.md)
- Implementation: not applicable. The rule forbids personal dashboard content in source-controlled files. There is no function that stores that content in the repository.
- Verification: [docs/verification/manual.md:32](../verification/manual.md)

### DATA-004

Request logs include the method, path, status, and duration. They omit query strings, form bodies, titles, amounts, dates, schedules, CSRF tokens, and connection URLs. Database errors shown to operators are redacted.

- Status: active
- Scope: delivered
- Verification method: automated test
- Specification: [docs/specs/architecture.md:155](../specs/architecture.md)
- Implementation: [internal/config/config.go:98](../../internal/config/config.go), [internal/web/server.go:160](../../internal/web/server.go)
- Verification: [internal/config/config_test.go:99](../../internal/config/config_test.go), [internal/web/handlers_test.go:400](../../internal/web/handlers_test.go), [internal/web/handlers_test.go:57](../../internal/web/handlers_test.go)

### DATA-005

Unknown JSON fields in a Burndown document are rejected. The database does not encode per-type rules beyond storing the JSON object.

- Status: active
- Scope: delivered
- Verification method: automated test
- Specification: [docs/specs/architecture.md:163](../specs/architecture.md)
- Implementation: [internal/widget/burndown/document.go:88](../../internal/widget/burndown/document.go)
- Verification: [internal/widget/burndown/project_test.go:218](../../internal/widget/burndown/project_test.go)

### DATA-006

`.env` files, database dumps, and local data stay out of Git.

- Status: active
- Scope: delivered
- Verification method: manual review
- Specification: [docs/specs/product.md:86](../specs/product.md)
- Implementation: [.gitignore:1](../../.gitignore)
- Verification: [docs/verification/manual.md:43](../verification/manual.md)

### DATA-007

The burndown demo batch is exactly two approved synthetic Burndown widgets: "Demo Mortgage — Standard" and "Demo Mortgage — Accelerated". Each uses USD at scale 2, a starting balance of 10200000 minor units ($102,000.00), a target of 0, and one monthly principal reduction. The standard reduction is 100000 minor units ($1,000.00). The accelerated reduction is 500000 minor units ($5,000.00). The seed date is the civil date in DASHBOARD_TIMEZONE at initialization. The first reduction is one calendar month after that date, using the monthly date rule. One balance observation is stored on the seed date for the starting balance. Actuals are empty. There is no fictional payment history. Completion, progress, days remaining, and projected balances come from the calculation engine and are not stored. The card and detail show the projected remaining balance, the estimated completion date, and the days remaining, and they label recorded and projected information differently. A fresh database with seeding enabled receives this batch and the DATA-009 batch in one transaction. A later startup does not insert this batch again. The fixtures live in internal/demo, separate from generic Burndown logic. Personal data stays out of source control. Logs do not include the demo titles or amounts.

- Status: active
- Scope: delivered
- Verification method: automated test
- Specification: [docs/specs/architecture.md:171](../specs/architecture.md)
- Implementation: [cmd/dashboard/main.go:25](../../cmd/dashboard/main.go), [internal/demo/demo.go:30](../../internal/demo/demo.go), [internal/demo/seed.go:37](../../internal/demo/seed.go), [internal/migrate/sql/002_demo_initialization.sql:1](../../internal/migrate/sql/002_demo_initialization.sql)
- Verification: [internal/demo/demo_test.go:10](../../internal/demo/demo_test.go), [internal/integration/demo_seed_test.go:31](../../internal/integration/demo_seed_test.go), [internal/integration/integration_test.go:29](../../internal/integration/integration_test.go)

### DATA-008

Each demo batch is initialized once. demo_initialization records whether the first initialization inserted widgets. demo_batches records each named batch. A recorded batch is not inserted again. Repeated or concurrent startup cannot duplicate a batch. A deleted demo is not recreated. An edited demo is not overwritten. If any widget already exists before the first initialization, startup records that choice and inserts nothing, including later batches. An empty dashboard is not by itself a reason to insert widgets. DASHBOARD_DEMO_SEED=false on first initialization records that choice and inserts nothing; a later restart does not insert demos even if seeding is later enabled. That skipped or disabled choice also blocks DATA-009. Unset, true, and 1 enable seeding. An invalid value fails startup before any insert. A failed initialization commits neither the widgets nor the batch rows. An empty dashboard whose first initialization was skipped or disabled stays empty.

- Status: active
- Scope: delivered
- Verification method: automated test
- Specification: [docs/specs/architecture.md:179](../specs/architecture.md)
- Implementation: [cmd/dashboard/main.go:25](../../cmd/dashboard/main.go), [internal/config/config.go:26](../../internal/config/config.go), [internal/demo/seed.go:37](../../internal/demo/seed.go), [internal/migrate/sql/002_demo_initialization.sql:1](../../internal/migrate/sql/002_demo_initialization.sql), [internal/migrate/sql/003_demo_batches.sql:1](../../internal/migrate/sql/003_demo_batches.sql)
- Verification: [internal/config/config_test.go:81](../../internal/config/config_test.go), [internal/integration/demo_seed_test.go:126](../../internal/integration/demo_seed_test.go), [internal/integration/demo_seed_test.go:168](../../internal/integration/demo_seed_test.go), [internal/integration/demo_seed_test.go:212](../../internal/integration/demo_seed_test.go), [internal/integration/demo_seed_test.go:234](../../internal/integration/demo_seed_test.go), [internal/integration/demo_seed_test.go:31](../../internal/integration/demo_seed_test.go), [internal/integration/demo_seed_test.go:92](../../internal/integration/demo_seed_test.go)

### DATA-009

The widget demo batch is four approved synthetic widgets. "Demo — Daily Reading" is a Streak whose commitment is "Read for at least 15 minutes each day." and whose start date is 11 calendar days before the seed date, so the seed date displays 12 days. It has no earlier runs. "Demo — Mountain Getaway" is a Countdown whose target is 45 calendar days after the seed date and whose description is "A fictional trip to demonstrate the countdown." "Demo — Morning Focus Experiment" is a Decision Countdown that starts 7 calendar days before the seed date, reviews 14 calendar days after the seed date, commits to "Spend the first 30 minutes of each weekday on one important task before opening messages.", and evaluates "Review whether the routine helped me finish important work and whether I want to continue." It has no recorded review. "Demo — Focus Sessions" is a Tally whose unit is "sessions", whose goal is 30, and whose history is one opening entry of 12 labeled "Demo opening count". Dates are calculated once from the seed civil date and stored. A fresh enabled installation inserts this batch with the burndown batch. An installation whose first initialization inserted demos receives this batch once while seeding remains enabled, without recreating the burndown demos. If seeding is disabled when this batch is first considered, that skip is recorded and a later restart does not insert it. The batch row and its widget rows commit together. Personal data stays out of source control.

- Status: active
- Scope: delivered
- Verification method: automated test
- Specification: [docs/specs/architecture.md:187](../specs/architecture.md)
- Implementation: [internal/demo/more.go:32](../../internal/demo/more.go), [internal/demo/seed.go:37](../../internal/demo/seed.go), [internal/migrate/sql/003_demo_batches.sql:1](../../internal/migrate/sql/003_demo_batches.sql)
- Verification: [internal/demo/more_test.go:14](../../internal/demo/more_test.go), [internal/integration/demo_seed_test.go:234](../../internal/integration/demo_seed_test.go)

### DC-001

Decision Countdown is a registered widget type. Add widget lists it and opens its create form.

- Status: active
- Scope: delivered
- Verification method: automated test
- Specification: [docs/specs/0003-more-widgets.md:129](../specs/0003-more-widgets.md)
- Implementation: [internal/widget/decision/module.go:20](../../internal/widget/decision/module.go)
- Verification: [internal/web/widgets_test.go:12](../../internal/web/widgets_test.go)

### DC-002

A Decision Countdown requires a title, commitment, success criteria, start date, and review date. The review date cannot precede the start date. Unknown JSON fields are rejected.

- Status: active
- Scope: delivered
- Verification method: automated test
- Specification: [docs/specs/0003-more-widgets.md:137](../specs/0003-more-widgets.md)
- Implementation: [internal/widget/decision/document.go:151](../../internal/widget/decision/document.go), [internal/widget/decision/document.go:55](../../internal/widget/decision/document.go)
- Verification: [internal/widget/decision/document_test.go:11](../../internal/widget/decision/document_test.go)

### DC-003

Before the start date the state is Starts in N days. From the start date until the review date the state counts down. The review date displays Ready to review. After that date, with no decision, the state is Review overdue by N days. Nothing marks the experiment successful or complete automatically.

- Status: active
- Scope: delivered
- Verification method: automated test
- Specification: [docs/specs/0003-more-widgets.md:145](../specs/0003-more-widgets.md)
- Implementation: [internal/widget/civil/date.go:17](../../internal/widget/civil/date.go), [internal/widget/decision/document.go:117](../../internal/widget/decision/document.go), [internal/widget/decision/view.templ:11](../../internal/widget/decision/view.templ)
- Verification: [internal/demo/more_test.go:14](../../internal/demo/more_test.go), [internal/widget/decision/document_test.go:11](../../internal/widget/decision/document_test.go)

### DC-004

On and after the review date, an explicit review saves Continue, Adjust, or Stop with required notes and the supplied timestamp. One widget keeps one experiment and one review. Continue and Adjust do not start another cycle.

- Status: active
- Scope: delivered
- Verification method: automated test
- Specification: [docs/specs/0003-more-widgets.md:153](../specs/0003-more-widgets.md)
- Implementation: [internal/web/handlers.go:242](../../internal/web/handlers.go), [internal/widget/decision/document.go:208](../../internal/widget/decision/document.go), [internal/widget/decision/view.templ:35](../../internal/widget/decision/view.templ)
- Verification: [internal/web/widgets_test.go:12](../../internal/web/widgets_test.go), [internal/widget/decision/document_test.go:11](../../internal/widget/decision/document_test.go)

### DC-005

After review, the card and detail show Reviewed and the outcome instead of an overdue countdown. A later edit may change the title and may not change the commitment, criteria, start date, or review date.

- Status: active
- Scope: delivered
- Verification method: automated test
- Specification: [docs/specs/0003-more-widgets.md:161](../specs/0003-more-widgets.md)
- Implementation: [internal/widget/decision/document.go:117](../../internal/widget/decision/document.go), [internal/widget/decision/document.go:151](../../internal/widget/decision/document.go), [internal/widget/decision/view.templ:11](../../internal/widget/decision/view.templ)
- Verification: [internal/widget/decision/document_test.go:11](../../internal/widget/decision/document_test.go)

### DC-006

The Decision Countdown card shows the title, the state, the review date, and a short commitment preview. The detail shows the full commitment, the criteria, both dates, the review form when it is due, and the recorded outcome and notes after review.

- Status: active
- Scope: delivered
- Verification method: automated test
- Specification: [docs/specs/0003-more-widgets.md:169](../specs/0003-more-widgets.md)
- Implementation: [internal/widget/decision/view.templ:11](../../internal/widget/decision/view.templ), [internal/widget/decision/view.templ:35](../../internal/widget/decision/view.templ)
- Verification: [internal/web/widgets_test.go:12](../../internal/web/widgets_test.go)

### SEC-001

The host port is published on 127.0.0.1 only. PostgreSQL has no published host port. A binary started without HTTP_ADDR listens on 127.0.0.1:8080.

- Status: active
- Scope: delivered
- Verification method: manual review
- Specification: [docs/security.md:56](../security.md)
- Implementation: [compose.yaml:1](../../compose.yaml), [internal/config/config.go:26](../../internal/config/config.go)
- Verification: [docs/verification/manual.md:113](../verification/manual.md), [internal/config/config_test.go:19](../../internal/config/config_test.go)

### SEC-002

The application does not implement authentication. That is acceptable only for local use. Exposing the application beyond the local machine requires a new decision that adds authentication and revisits network binding.

- Status: active
- Scope: delivered
- Verification method: manual review
- Specification: [docs/security.md:64](../security.md)
- Implementation: not applicable. Authentication is omitted on purpose. There is no authentication module to reference. Local binding is SEC-001.
- Verification: [docs/verification/manual.md:124](../verification/manual.md)

### SEC-003

User content is rendered as escaped text. Components do not mark user content as safe HTML.

- Status: active
- Scope: delivered
- Verification method: automated test
- Specification: [docs/specs/architecture.md:195](../specs/architecture.md)
- Implementation: [internal/web/server.go:74](../../internal/web/server.go)
- Verification: [internal/web/handlers_test.go:183](../../internal/web/handlers_test.go)

### SEC-004

State-changing browser requests require a CSRF token that matches the dashboard_csrf cookie. The token is accepted from the _csrf field or the X-CSRF-Token header. A mismatch returns 403 and "The form expired. Reload the page and try again." and does not write. The cookie is HttpOnly and SameSite=Lax. COOKIE_SECURE=true sets the Secure flag. The local default is false. Health and static requests do not require a token.

- Status: active
- Scope: delivered
- Verification method: automated test
- Specification: [docs/specs/architecture.md:203](../specs/architecture.md)
- Implementation: [internal/csrf/csrf.go:36](../../internal/csrf/csrf.go), [internal/web/server.go:184](../../internal/web/server.go)
- Verification: [internal/web/handlers_test.go:211](../../internal/web/handlers_test.go)

### SEC-005

SQL is parameterized. Identifiers are not taken from requests.

- Status: active
- Scope: delivered
- Verification method: manual review
- Specification: [docs/specs/architecture.md:211](../specs/architecture.md)
- Implementation: [internal/store/postgres.go:106](../../internal/store/postgres.go), [internal/store/postgres.go:24](../../internal/store/postgres.go)
- Verification: [docs/verification/manual.md:134](../verification/manual.md)

### SEC-006

An oversized submission returns "The submission is too large." An unreadable form returns "The form could not be read." Neither one writes a widget.

- Status: active
- Scope: delivered
- Verification method: automated test
- Specification: [docs/specs/architecture.md:219](../specs/architecture.md)
- Implementation: [internal/web/server.go:222](../../internal/web/server.go)
- Verification: [internal/web/handlers_test.go:211](../../internal/web/handlers_test.go)

### SEC-008

Each increment records a yes or a finding for every review-checklist row. A high finding blocks the increment. A medium or low finding is fixed in that increment or listed with a rationale before the increment is called complete. An accepted scanner exception needs an id, a scanner, and a rationale.

- Status: active
- Scope: delivered
- Verification method: manual review
- Specification: [docs/security.md:82](../security.md)
- Implementation: not applicable. This is the review rule for findings. The controls it reviews are SEC-003, SEC-004, SEC-005, and SEC-006.
- Verification: [docs/verification/manual.md:145](../verification/manual.md)

### STK-001

Streak is a registered widget type named Streak. Add widget lists it and opens its create form.

- Status: active
- Scope: delivered
- Verification method: automated test
- Specification: [docs/specs/0003-more-widgets.md:49](../specs/0003-more-widgets.md)
- Implementation: [internal/widget/streak/module.go:20](../../internal/widget/streak/module.go)
- Verification: [internal/web/widgets_test.go:12](../../internal/web/widgets_test.go)

### STK-002

A Streak requires a title and a start date and accepts an optional commitment. A future start date is rejected. Unknown JSON fields are rejected. The card and detail explain that the count is elapsed calendar days, not a daily check-in.

- Status: active
- Scope: delivered
- Verification method: automated test
- Specification: [docs/specs/0003-more-widgets.md:57](../specs/0003-more-widgets.md)
- Implementation: [internal/widget/streak/document.go:149](../../internal/widget/streak/document.go), [internal/widget/streak/document.go:54](../../internal/widget/streak/document.go), [internal/widget/streak/view.templ:11](../../internal/widget/streak/view.templ), [internal/widget/streak/view.templ:34](../../internal/widget/streak/view.templ)
- Verification: [internal/widget/streak/document_test.go:11](../../internal/widget/streak/document_test.go)

### STK-003

The current streak includes the start date, so today displays 1 day and the next civil day displays 2 days. Counts use civil dates in the supplied time's location, including leap days.

- Status: active
- Scope: delivered
- Verification method: automated test
- Specification: [docs/specs/0003-more-widgets.md:65](../specs/0003-more-widgets.md)
- Implementation: [internal/widget/civil/date.go:17](../../internal/widget/civil/date.go), [internal/widget/streak/document.go:104](../../internal/widget/streak/document.go)
- Verification: [internal/demo/more_test.go:14](../../internal/demo/more_test.go), [internal/widget/civil/date_test.go:8](../../internal/widget/civil/date_test.go), [internal/widget/streak/document_test.go:11](../../internal/widget/streak/document_test.go)

### STK-004

Reset streak requires confirmation, archives the previous run, and starts a new run on the supplied civil date. The reset date belongs to the new run, so a same-day reset archives zero days. An optional note is kept on the archived run. The personal best is the longest current or archived run.

- Status: active
- Scope: delivered
- Verification method: automated test
- Specification: [docs/specs/0003-more-widgets.md:73](../specs/0003-more-widgets.md)
- Implementation: [internal/web/handlers.go:249](../../internal/web/handlers.go), [internal/widget/streak/document.go:115](../../internal/widget/streak/document.go), [internal/widget/streak/document.go:122](../../internal/widget/streak/document.go), [internal/widget/streak/document.go:135](../../internal/widget/streak/document.go), [internal/widget/streak/document.go:215](../../internal/widget/streak/document.go), [internal/widget/streak/view.templ:87](../../internal/widget/streak/view.templ)
- Verification: [internal/web/widgets_test.go:12](../../internal/web/widgets_test.go), [internal/widget/streak/document_test.go:11](../../internal/widget/streak/document_test.go)

### STK-005

Editing the title or commitment does not change the runs. A start-date edit is rejected when it is after the supplied civil date, before the latest reset date, or inside an archived run.

- Status: active
- Scope: delivered
- Verification method: automated test
- Specification: [docs/specs/0003-more-widgets.md:81](../specs/0003-more-widgets.md)
- Implementation: [internal/widget/streak/document.go:149](../../internal/widget/streak/document.go)
- Verification: [internal/widget/streak/document_test.go:11](../../internal/widget/streak/document_test.go)

### STK-006

The Streak card shows the current streak, the start date, and the personal best. The detail shows the commitment, both lengths, earlier runs and notes, and the reset action. No earlier runs says "No earlier runs."

- Status: active
- Scope: delivered
- Verification method: automated test
- Specification: [docs/specs/0003-more-widgets.md:89](../specs/0003-more-widgets.md)
- Implementation: [internal/widget/streak/view.templ:11](../../internal/widget/streak/view.templ), [internal/widget/streak/view.templ:34](../../internal/widget/streak/view.templ)
- Verification: [internal/web/widgets_test.go:12](../../internal/web/widgets_test.go)

### TEST-001

PostgreSQL tests use a database whose name ends in `_test` and refuse any other name.

- Status: active
- Scope: delivered
- Verification method: automated test
- Specification: [docs/testing.md:45](../testing.md)
- Implementation: [internal/integration/integration_test.go:303](../../internal/integration/integration_test.go)
- Verification: [internal/integration/integration_test.go:249](../../internal/integration/integration_test.go)

### TLY-001

Tally is a registered widget type named Tally. Add widget lists it and opens its create form.

- Status: active
- Scope: delivered
- Verification method: automated test
- Specification: [docs/specs/0003-more-widgets.md:177](../specs/0003-more-widgets.md)
- Implementation: [internal/widget/tally/module.go:21](../../internal/widget/tally/module.go)
- Verification: [internal/web/widgets_test.go:12](../../internal/web/widgets_test.go)

### TLY-002

A Tally requires a title and a unit label. The initial count is a nonnegative integer and defaults to zero. The goal is optional and, when present, is a positive integer. Unknown JSON fields are rejected. The initial count is stored as one opening history entry.

- Status: active
- Scope: delivered
- Verification method: automated test
- Specification: [docs/specs/0003-more-widgets.md:185](../specs/0003-more-widgets.md)
- Implementation: [internal/widget/tally/document.go:171](../../internal/widget/tally/document.go), [internal/widget/tally/document.go:61](../../internal/widget/tally/document.go)
- Verification: [internal/demo/more_test.go:14](../../internal/demo/more_test.go), [internal/widget/tally/document_test.go:11](../../internal/widget/tally/document_test.go)

### TLY-003

The displayed total is the sum of the history. +1, -1, and a signed adjustment append a timestamped entry. An optional note may be stored with an adjustment. The total cannot be negative.

- Status: active
- Scope: delivered
- Verification method: automated test
- Specification: [docs/specs/0003-more-widgets.md:193](../specs/0003-more-widgets.md)
- Implementation: [internal/widget/tally/document.go:101](../../internal/widget/tally/document.go), [internal/widget/tally/document.go:143](../../internal/widget/tally/document.go), [internal/widget/tally/document.go:224](../../internal/widget/tally/document.go), [internal/widget/tally/view.templ:63](../../internal/widget/tally/view.templ)
- Verification: [internal/widget/tally/document_test.go:11](../../internal/widget/tally/document_test.go)

### TLY-004

Each adjustment has an operation id. Submitting that id again does not add another entry. A later render uses a new id, so an intentional repeated click still counts. Concurrent adjustments lock the widget row, so increments are not lost and the nonnegative rule still holds.

- Status: active
- Scope: delivered
- Verification method: automated test
- Specification: [docs/specs/0003-more-widgets.md:201](../specs/0003-more-widgets.md)
- Implementation: [internal/store/memory.go:101](../../internal/store/memory.go), [internal/store/postgres.go:106](../../internal/store/postgres.go), [internal/store/store.go:22](../../internal/store/store.go), [internal/web/handlers.go:242](../../internal/web/handlers.go), [internal/widget/tally/document.go:143](../../internal/widget/tally/document.go), [internal/widget/tally/document.go:224](../../internal/widget/tally/document.go)
- Verification: [internal/integration/demo_seed_test.go:301](../../internal/integration/demo_seed_test.go), [internal/web/widgets_test.go:12](../../internal/web/widgets_test.go), [internal/widget/tally/document_test.go:11](../../internal/widget/tally/document_test.go)

### TLY-005

Changing the title, unit, or goal does not change the history. The count may exceed the goal. The progress bar stops at 100 percent and the card shows the actual total.

- Status: active
- Scope: delivered
- Verification method: automated test
- Specification: [docs/specs/0003-more-widgets.md:209](../specs/0003-more-widgets.md)
- Implementation: [internal/widget/tally/document.go:112](../../internal/widget/tally/document.go), [internal/widget/tally/document.go:171](../../internal/widget/tally/document.go), [internal/widget/tally/view.templ:12](../../internal/widget/tally/view.templ)
- Verification: [internal/widget/tally/document_test.go:11](../../internal/widget/tally/document_test.go)

### TLY-006

The Tally card shows the count, unit, and any goal progress, plus +1 and -1 controls outside the card link. The detail shows the adjustment form, the history, and the goal settings. Activating +1 or -1 does not open the detail page.

- Status: active
- Scope: delivered
- Verification method: automated test
- Specification: [docs/specs/0003-more-widgets.md:217](../specs/0003-more-widgets.md)
- Implementation: [internal/web/handlers.go:242](../../internal/web/handlers.go), [internal/widget/tally/document.go:224](../../internal/widget/tally/document.go), [internal/widget/tally/view.templ:12](../../internal/widget/tally/view.templ), [internal/widget/tally/view.templ:63](../../internal/widget/tally/view.templ)
- Verification: [internal/web/widgets_test.go:12](../../internal/web/widgets_test.go)

### UI-002

"+ Add widget" opens /widgets/new. With no widgets, the page explains that widgets track things the person cares about and the action is "Add your first widget". With widgets, a dashed "Add a widget" tile follows the cards and opens the same flow. Demo widgets, when present, are ordinary stored widgets. Seeding is DATA-007 and DATA-008, and an empty page does not by itself create widgets.

- Status: active
- Scope: delivered
- Verification method: automated test
- Specification: [docs/specs/dashboard-design.md:96](../specs/dashboard-design.md)
- Implementation: [ui/pages.templ:10](../../ui/pages.templ)
- Verification: [internal/web/handlers_test.go:23](../../internal/web/handlers_test.go), [internal/web/handlers_test.go:57](../../internal/web/handlers_test.go)

### UI-003

Color tokens are the CSS variables in Tokens. Templates use those variables or classes and do not repeat the hex values. Primary and secondary text meet WCAG AA on the page, card, and elevated surfaces. The Add control uses #BE185D, #6D28D9, and #0E7490, and its label stays #F5F7FF.

- Status: active
- Scope: delivered
- Verification method: manual review
- Specification: [docs/specs/dashboard-design.md:104](../specs/dashboard-design.md)
- Implementation: [assets/app.css:6](../../assets/app.css)
- Verification: [docs/verification/manual.md:54](../verification/manual.md)

### UI-004

Content is centered and at most 1440px wide. The grid gap is 24px. There is one column below 768px, two from 768px, and three from 1200px. Cards are at least 280px tall, use an 18px radius, and grow with their content. The page has no horizontal scroll at a phone width.

- Status: active
- Scope: delivered
- Verification method: manual review
- Specification: [docs/specs/dashboard-design.md:112](../specs/dashboard-design.md)
- Implementation: [assets/app.css:6](../../assets/app.css)
- Verification: [docs/verification/manual.md:66](../verification/manual.md)

### UI-005

There is no settings control. A soft spectrum glow sits behind the content and does not animate. Hover may lift a card. prefers-reduced-motion: reduce disables that lift. Essential text is visible without hover.

- Status: active
- Scope: delivered
- Verification method: manual review
- Specification: [docs/specs/dashboard-design.md:120](../specs/dashboard-design.md)
- Implementation: [assets/app.css:6](../../assets/app.css), [ui/pages.templ:10](../../ui/pages.templ)
- Verification: [docs/verification/manual.md:79](../verification/manual.md)

### UI-006

The whole card is one link to its detail page and contains no nested links or buttons.

- Status: active
- Scope: delivered
- Verification method: automated test
- Specification: [docs/specs/dashboard-design.md:128](../specs/dashboard-design.md)
- Implementation: [internal/widget/burndown/view.templ:11](../../internal/widget/burndown/view.templ)
- Verification: [internal/web/handlers_test.go:57](../../internal/web/handlers_test.go)

### UI-007

A Burndown card shows the BURNDOWN badge, the title, the projected remaining amount and unit, the label "Projected remaining", estimated days remaining, the estimated completion date, a sparkline, and a progress percentage outside the bar.

- Status: active
- Scope: delivered
- Verification method: automated test
- Specification: [docs/specs/dashboard-design.md:136](../specs/dashboard-design.md)
- Implementation: [internal/widget/burndown/present.go:60](../../internal/widget/burndown/present.go), [internal/widget/burndown/view.templ:11](../../internal/widget/burndown/view.templ)
- Verification: [internal/web/handlers_test.go:57](../../internal/web/handlers_test.go), [internal/web/handlers_test.go:628](../../internal/web/handlers_test.go)

### UI-008

Unavailable values use words. No completion date shows "No estimate" and "No completion estimate". A reached target shows "Target reached". No observation shows "No balance recorded". Data that cannot be read shows "This widget could not be displayed."

- Status: active
- Scope: delivered
- Verification method: automated test
- Specification: [docs/specs/dashboard-design.md:144](../specs/dashboard-design.md)
- Implementation: [internal/widget/burndown/present.go:60](../../internal/widget/burndown/present.go), [internal/widget/burndown/view.templ:11](../../internal/widget/burndown/view.templ)
- Verification: [internal/web/handlers_test.go:628](../../internal/web/handlers_test.go)

### UI-009

The card accent is violet, cyan, pink, or green, chosen from the widget id, so a reload does not change it.

- Status: active
- Scope: delivered
- Verification method: automated test
- Specification: [docs/specs/dashboard-design.md:152](../specs/dashboard-design.md)
- Implementation: [internal/widget/burndown/present.go:131](../../internal/widget/burndown/present.go)
- Verification: [internal/widget/burndown/project_test.go:158](../../internal/widget/burndown/project_test.go)

### UI-010

The typeface is the system sans stack. Headings are bold. Metrics use tabular numerals. No font is loaded from the network.

- Status: active
- Scope: delivered
- Verification method: manual review
- Specification: [docs/specs/dashboard-design.md:160](../specs/dashboard-design.md)
- Implementation: [assets/app.css:6](../../assets/app.css)
- Verification: [docs/verification/manual.md:91](../verification/manual.md)

### UI-011

The sparkline uses a solid line for recorded history and a dashed line for the projection. With no observations and no actual reductions, only the dashed projection is drawn, and the caption says there is no recorded history. The metric and sparkline sit side by side when the card is at least 260px wide, and stack below that.

- Status: active
- Scope: delivered
- Verification method: automated test
- Specification: [docs/specs/dashboard-design.md:168](../specs/dashboard-design.md)
- Implementation: [internal/widget/burndown/present.go:143](../../internal/widget/burndown/present.go)
- Verification: [internal/web/handlers_test.go:628](../../internal/web/handlers_test.go), [internal/widget/burndown/project_test.go:44](../../internal/widget/burndown/project_test.go)

### UI-012

Long titles wrap. Large amounts stay in tabular numerals and wrap inside the card. The card does not replace a missing value with a fake zero.

- Status: active
- Scope: delivered
- Verification method: automated test
- Specification: [docs/specs/dashboard-design.md:176](../specs/dashboard-design.md)
- Implementation: [internal/widget/burndown/present.go:60](../../internal/widget/burndown/present.go)
- Verification: [internal/web/handlers_test.go:628](../../internal/web/handlers_test.go)

### UI-013

Detail, edit, delete, type selection, and error pages use the same background, text, borders, and focus style. This design does not add fields or actions to those pages.

- Status: active
- Scope: delivered
- Verification method: manual review
- Specification: [docs/specs/dashboard-design.md:184](../specs/dashboard-design.md)
- Implementation: [ui/layout.templ:4](../../ui/layout.templ)
- Verification: [docs/verification/manual.md:102](../verification/manual.md)

### UI-014

The homepage header shows the supplied Cyan Anchor mark, the solid cyan block and two rainbow blocks, at 36px beside the product name. The image keeps its aspect ratio and uses empty alt text because the heading names the product. The shared document head links favicon.svg, favicon.ico, the 16px and 32px PNG fallbacks, apple-touch-icon.png, and site.webmanifest. theme-color is #0B1026, the one literal color in the head because that meta attribute does not use a CSS variable. Brand files are same-origin static assets. The manifest does not make the application available offline.

- Status: active
- Scope: delivered
- Verification method: automated test
- Specification: [docs/specs/dashboard-design.md:192](../specs/dashboard-design.md)
- Implementation: [assets/app.css:103](../../assets/app.css), [internal/web/handlers.go:17](../../internal/web/handlers.go), [internal/web/static.go:43](../../internal/web/static.go), [ui/layout.templ:4](../../ui/layout.templ), [ui/pages.templ:10](../../ui/pages.templ)
- Verification: [internal/web/handlers_test.go:286](../../internal/web/handlers_test.go), [internal/web/handlers_test.go:329](../../internal/web/handlers_test.go)

### UI-015

The product name is Eventually™. The homepage heading shows Eventually in a static gradient of the pink, violet, blue, cyan, green, and yellow tokens, and uses the primary text color when gradient text is unavailable. The trademark mark is smaller, raised, and muted. The tagline "Tracking things until they actually happen." is below the name in the secondary text color. On a narrow screen the heading and Add widget wrap onto separate rows and do not overlap. The homepage document title is Eventually™. Every other document title is the page name, then " | Eventually™". The manifest name is Eventually™ and its short name is Eventually. The startup script's ready line uses the product name.

- Status: active
- Scope: delivered
- Verification method: automated test
- Specification: [docs/specs/dashboard-design.md:200](../specs/dashboard-design.md)
- Implementation: [assets/app.css:124](../../assets/app.css), [scripts/runtime.sh:2](../../scripts/runtime.sh), [ui/layout.templ:4](../../ui/layout.templ), [ui/pages.templ:10](../../ui/pages.templ), [ui/title.go:10](../../ui/title.go)
- Verification: [internal/web/handlers_test.go:23](../../internal/web/handlers_test.go), [internal/web/handlers_test.go:329](../../internal/web/handlers_test.go), [scripts/start_test.sh:2](../../scripts/start_test.sh)

### WIDGET-001

Add widget lists each registered type by name and description and opens that type's create form. The registered types are Burndown, Streak, Countdown, Decision Countdown, and Tally.

- Status: active
- Scope: delivered
- Verification method: automated test
- Specification: [docs/specs/0001-dashboard-foundation.md:242](../specs/0001-dashboard-foundation.md)
- Implementation: [internal/web/handlers.go:48](../../internal/web/handlers.go), [internal/web/handlers.go:55](../../internal/web/handlers.go), [internal/web/server.go:20](../../internal/web/server.go), [internal/widget/burndown/module.go:20](../../internal/widget/burndown/module.go), [internal/widget/countdown/module.go:20](../../internal/widget/countdown/module.go), [internal/widget/decision/module.go:20](../../internal/widget/decision/module.go), [internal/widget/streak/module.go:20](../../internal/widget/streak/module.go), [internal/widget/tally/module.go:21](../../internal/widget/tally/module.go)
- Verification: [internal/web/handlers_test.go:452](../../internal/web/handlers_test.go)

### WIDGET-002

Widget types are modules registered in the one Go process. Register, Lookup, and Types are the registry. There is no plugin loader. Handlers depend on the registry and do not switch on widget type ids.

- Status: active
- Scope: delivered
- Verification method: manual review
- Specification: [docs/specs/architecture.md:122](../specs/architecture.md)
- Implementation: [internal/web/server.go:20](../../internal/web/server.go), [internal/widget/widget.go:76](../../internal/widget/widget.go)
- Verification: [docs/verification/manual.md:156](../verification/manual.md), [internal/web/handlers_test.go:452](../../internal/web/handlers_test.go)

### WIDGET-003

A stored type that is not registered can be opened and deleted, and cannot be edited. It shows "This widget type is not available in this version." Raw JSON is not shown.

- Status: active
- Scope: delivered
- Verification method: automated test
- Specification: [docs/specs/0001-dashboard-foundation.md:250](../specs/0001-dashboard-foundation.md)
- Implementation: [internal/web/handlers.go:106](../../internal/web/handlers.go), [ui/format.go:65](../../ui/format.go)
- Verification: [internal/web/handlers_test.go:422](../../internal/web/handlers_test.go)

### WIDGET-004

A widget module supplies its id, name, description, validation, summary rendering, detail rendering, and form. Handlers render that module's component inside the shared layout.

- Status: active
- Scope: delivered
- Verification method: automated test
- Specification: [docs/specs/architecture.md:130](../specs/architecture.md)
- Implementation: [internal/web/handlers.go:67](../../internal/web/handlers.go), [internal/web/handlers.go:90](../../internal/web/handlers.go), [ui/format.go:65](../../ui/format.go)
- Verification: [internal/web/handlers_test.go:452](../../internal/web/handlers_test.go), [internal/web/handlers_test.go:57](../../internal/web/handlers_test.go)

## Deferred

### BD-013

The detail chart is server-rendered SVG. Solid points are recorded history. A dashed line continues from the as-of projection through future occurrences, stopping at completion or 36 months, whichever comes first. The chart does not use a third-party script.

- Status: active
- Scope: deferred
- Verification method: automated test
- Specification: [docs/specs/0002-burndown.md:223](../specs/0002-burndown.md)
- Implementation: none
- Verification: none

### BD-014

The detail page lists recorded actuals, recorded observations, unconfirmed past occurrences, and the future schedule. Individual actuals and observations can be deleted after their own confirmation. Deleting an actual leaves that occurrence unconfirmed.

- Status: active
- Scope: deferred
- Verification method: automated test
- Specification: [docs/specs/0002-burndown.md:231](../specs/0002-burndown.md)
- Implementation: none
- Verification: none

### SEC-007

scripts/security-check.sh runs the pinned govulncheck, gosec, gitleaks, and Trivy scanners and fails on the thresholds in this document. If a tool cannot start, or its database update fails, the script exits non-zero and prints incomplete. A run with no findings does not prove the application is secure.

- Status: active
- Scope: deferred
- Verification method: automated check
- Specification: [docs/security.md:74](../security.md)
- Implementation: none
- Verification: none

### TEST-002

`scripts/test.sh` is the one test command. It uses Docker and Compose only. It runs the Go suite with race detection, prints `go tool cover -func`, writes `coverage.txt`, runs the browser flow, and recreates the app container to confirm a synthetic widget survives. A stage that exists must not skip.

- Status: active
- Scope: deferred
- Verification method: automated test
- Specification: [docs/testing.md:53](../testing.md)
- Implementation: none
- Verification: none

### TEST-003

`docs/testing.md` maps every handwritten function to a test or a reviewed exception. `internal/testmap` fails when a handwritten function in a non-test Go file is absent from that document or its named test does not exist. Generated templ files and third-party code are excluded. A test that only asserts true or ignores the return value does not count.

- Status: active
- Scope: deferred
- Verification method: automated test
- Specification: [docs/testing.md:61](../testing.md)
- Implementation: none
- Verification: none

### TEST-004

Browser tests use chromedp v0.24.1 against the Compose application. They select Burndown, create it, open it, edit it, and delete it. A skip while `BROWSER_URL` is set is a failure.

- Status: active
- Scope: deferred
- Verification method: automated test
- Specification: [docs/testing.md:69](../testing.md)
- Implementation: none
- Verification: none

## Proposed

These records are not accepted behavior. An ID or a reference does not mean the requirement is implemented.

None.

## Retired

### CORE-014

GET /favicon.ico returns 204. GET /static/app.css and GET /static/htmx.min.js serve the compiled stylesheet and HTMX.

- Status: retired
- Scope: delivered
- Verification method: automated test
- Specification: [docs/specs/0001-dashboard-foundation.md:201](../specs/0001-dashboard-foundation.md)
- Replaced by: CORE-015
- Implementation: none
- Verification: none

### DATA-003

The application does not seed personal or sample dashboard content. A fresh database has no widget rows.

- Status: retired
- Scope: delivered
- Verification method: automated test
- Specification: [docs/specs/architecture.md:146](../specs/architecture.md)
- Replaced by: DATA-007
- Implementation: none
- Verification: none

### UI-001

The homepage header shows "My dashboard" and the subtitle "A little progress, every day."

- Status: retired
- Scope: delivered
- Verification method: automated test
- Specification: [docs/specs/dashboard-design.md:87](../specs/dashboard-design.md)
- Replaced by: UI-015
- Implementation: none
- Verification: none

### WIDGET-009

The first widget type is a Note with a title and a plain-text body.

- Status: retired
- Scope: delivered
- Verification method: manual review
- Specification: [docs/specs/0001-dashboard-foundation.md:258](../specs/0001-dashboard-foundation.md)
- Replaced by: WIDGET-001
- Implementation: none
- Verification: none

## Issues

- report BD-013: no implementation reference for BD-013 ([docs/specs/0002-burndown.md:223](../specs/0002-burndown.md))
- report BD-013: no verification reference for BD-013 ([docs/specs/0002-burndown.md:223](../specs/0002-burndown.md))
- report BD-014: no implementation reference for BD-014 ([docs/specs/0002-burndown.md:231](../specs/0002-burndown.md))
- report BD-014: no verification reference for BD-014 ([docs/specs/0002-burndown.md:231](../specs/0002-burndown.md))
- report SEC-007: no implementation reference for SEC-007 ([docs/security.md:74](../security.md))
- report SEC-007: no verification reference for SEC-007 ([docs/security.md:74](../security.md))
- report TEST-002: no implementation reference for TEST-002 ([docs/testing.md:53](../testing.md))
- report TEST-002: no verification reference for TEST-002 ([docs/testing.md:53](../testing.md))
- report TEST-003: no implementation reference for TEST-003 ([docs/testing.md:61](../testing.md))
- report TEST-003: no verification reference for TEST-003 ([docs/testing.md:61](../testing.md))
- report TEST-004: no implementation reference for TEST-004 ([docs/testing.md:69](../testing.md))
- report TEST-004: no verification reference for TEST-004 ([docs/testing.md:69](../testing.md))
