# Manual verification

These procedures are the verification references for requirements whose method is manual review. Run a procedure, then record the date and the observed result in the relevant file under `docs/plans/`. This file does not store execution evidence.

A procedure existing here does not mean it has been run.

## CORE-001

<!-- Verifies: CORE-001 -->

Steps:

1. On a machine with Docker and Compose, and without relying on a host Go, Node, or PostgreSQL install, run `docker compose up --build` from a fresh checkout.
2. Open the published localhost URL.

Expected: the application image builds and the dashboard responds. The host did not need its own Go, Node, or PostgreSQL.

## CORE-013

<!-- Verifies: CORE-013 -->

Steps:

1. Start the application with Compose and wait until the log says migrations are ready before using a page.
2. Send SIGINT or SIGTERM to the app process.
3. Read the shutdown log.

Expected: pages are not served before migrations succeed. After the signal, the process stops accepting connections, finishes work already in flight, and exits. The log does not contain a database password or widget content.

## DATA-002

<!-- Verifies: DATA-002 -->

Steps:

1. Search tracked files for real personal titles, amounts, schedules, and account identifiers.
2. Confirm tests and fixtures use synthetic values such as "Alpha" or "Synthetic runway".

Expected: personal dashboard content is absent from source, templates, fixtures, migrations, documentation, and tracked configuration. Test data is synthetic.

## DATA-006

<!-- Verifies: DATA-006 -->

Steps:

1. Read `.gitignore`.
2. Run `git check-ignore -v .env` when a local `.env` exists.

Expected: `.env`, database dumps, and local data files are ignored. They are not part of the commit set.

## UI-003

<!-- Verifies: UI-003 -->

Steps:

1. Read `assets/app.css` and confirm the Tokens table in `docs/specs/dashboard-design.md` is represented by `--pd-*` variables.
2. Search `ui/` and `internal/widget/burndown/*.templ` for the token hex values.
3. Confirm the Add control uses `#BE185D`, `#6D28D9`, and `#0E7490` with label color `#F5F7FF`.

Expected: templates do not repeat the surface and text hex values. Primary text `#F5F7FF` and secondary text `#B8C2DE` are the colors used on the navy surfaces. The Add label is the light text on the darker gradient.

## UI-004

<!-- Verifies: UI-004 -->

Steps:

1. Open the dashboard at about 1440px, 768px, and 390px wide.
2. Measure the content width, grid columns, gap, and card radius.

Expected: content is centered and no wider than 1440px. The gap is about 24px. Columns are one below 768px, two from 768px, and three from 1200px. Cards are at least 280px tall and use about an 18px radius. A 390px width does not scroll horizontally.

The Burndown metric and sparkline stack below 400px in the current stylesheet. The specification says 260px. Record that difference with the result. Do not treat this procedure as a pass for that breakpoint until the two numbers match.

## UI-005

<!-- Verifies: UI-005 -->

Steps:

1. Read the homepage header.
2. Confirm the glow is a static `body::before` rule with no animation.
3. Hover a card, then emulate `prefers-reduced-motion: reduce` and hover again.

Expected: there is no settings control. The glow does not animate. The card may lift a few pixels on hover, and that lift is disabled when reduced motion is requested. Labels, amounts, and the progress percentage are visible without hovering.

## UI-010

<!-- Verifies: UI-010 -->

Steps:

1. Read the font rules in `assets/app.css`.
2. Confirm the page does not request a font from another origin.

Expected: the stack is a system sans, headings are bold, and metric numerals are tabular. No web font is loaded.

## UI-013

<!-- Verifies: UI-013 -->

Steps:

1. Open the dashboard, the type selector, a detail page, an edit form, the delete confirmation, and a not-found URL.
2. Compare the background, text, border, and focus outline with the homepage.

Expected: those pages use the same Midnight surfaces, text, borders, and focus outline. None of them adds a feature that is not already in its own specification.

## SEC-001

<!-- Verifies: SEC-001 -->

Steps:

1. Read the `ports` entries in `compose.yaml`.
2. With `HTTP_ADDR` unset, read the default in `internal/config/config.go` or run `TestFromEnvDefaults`.

Expected: the web port is published on `127.0.0.1` only. PostgreSQL has no host port. The binary default is `127.0.0.1:8080`.

## SEC-002

<!-- Verifies: SEC-002 -->

Steps:

1. Search the application routes and module list for a login, session account, or user table.

Expected: there is no authentication flow. The localhost limitation in SEC-001 is still in place.

## SEC-005

<!-- Verifies: SEC-005 -->

Steps:

1. Read every SQL string in `internal/store` and `internal/migrate`.
2. Confirm values from the request are passed as parameters. Confirm a request cannot choose a table or column name.

Expected: queries use placeholders. The only identifier assembled in code is the test-database name, and that name is restricted to a safe pattern before it is quoted.

## SEC-008

<!-- Verifies: SEC-008 -->

Steps:

1. For the increment being closed, read `docs/security.md` and mark each checklist row yes or write a finding with severity, location, and the change that would remove it.
2. Record that review in the increment plan.

Expected: a high finding blocks the increment. A medium or low finding is fixed or listed with a rationale. Any scanner suppression names the scanner and the reason. This procedure does not replace SEC-007, which is the scanner command and is not delivered yet.

## WIDGET-002

<!-- Verifies: WIDGET-002 -->

Steps:

1. Read `internal/widget/widget.go` and the blank import in `internal/web/server.go`.
2. Search `internal/web` for a switch or condition on the type id `burndown`.

Expected: a type is added by registering one module. There is no plugin loader. HTTP handlers call the registry instead of branching on a type id.
