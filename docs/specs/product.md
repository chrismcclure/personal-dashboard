# Product

## Vision

The product is a personal dashboard made of reusable widgets, similar in concept to a GCP dashboard. Each widget shows a short summary. Selecting a widget opens a detail page that can later hold richer information.

Widget types are added one at a time. The first type is Burndown: a tracker for a remaining quantity and an estimate of when that quantity reaches a target. A mortgage is one way to use it. The software does not know about mortgages, interest, lenders, or any personal amounts. The demo widgets in DATA-007 use a mortgage as a fictional label. The calculation still does not model interest, escrow, fees, or a lender.

## Terminology

| Term | Meaning |
| --- | --- |
| Widget type | A kind of widget defined by one Go module. It owns its metadata, validation, domain logic, and rendering. |
| Widget instance | One widget on the dashboard, created by the user and stored in PostgreSQL. |
| Dashboard | The page at `/` that lists instances. |
| Detail page | The page for a single instance. |
| Burndown | A widget type that projects a remaining amount from a start, a target, scheduled reductions, actual reductions, and balance observations. |
| Streak | A widget type that counts calendar days since a start date and can archive that run with an explicit reset. |
| Countdown | A widget type that counts calendar days until or after a target date. |
| Decision Countdown | A widget type that counts down to a review date and then records one explicit decision. |
| Tally | A widget type that counts discrete events from a stored history. |
| Projected value | A calculated amount or date produced by the schedule. It is not a recorded event. |
| Actual reduction | A reduction the user explicitly recorded. |
| Balance observation | A remaining amount the user recorded on a date, used to reset the projection baseline. |

A user can create many instances of the same type. Instances are independent of each other.

## Personal data

The software is generic. Personal content is never hardcoded or committed.

- User-entered titles, amounts, units, dates, schedules, actuals, observations, and other personal data live in PostgreSQL.
- Widget types, rendering, validation, calculation, and generic UI labels live in code.
- Personal data does not belong in source, templates, fixtures, migrations, docs, or tracked configuration.
- Logs must not include widget titles, amounts, schedules, observations, or database credentials.
- `.env` files, database dumps, and local data stay out of Git.
- The application does not seed personal data. DATA-007 and DATA-009 name the only approved sample content.
- Tests use synthetic data only.

## Constraints

- Local use through Docker Compose. The host needs Docker and Compose, not Go, Node, or PostgreSQL.
- The published web port binds to localhost.
- PostgreSQL is reachable only on the Compose network unless an operator deliberately publishes it.
- Authentication is omitted. This is acceptable only for local use. Exposing the application beyond the local machine requires a new decision that adds authentication and revisits network binding.
- User content is rendered as text, never as trusted HTML.
- State-changing browser requests require CSRF protection.
- SQL is parameterized.
- Money and other quantities use integer minor units, not floating-point arithmetic.
- The Burndown projection includes principal reductions only and excludes interest, escrow, fees, and other balance changes. It is not a mortgage payoff calculator.

## In scope

- One dashboard and the Burndown, Streak, Countdown, Decision Countdown, and Tally widget types.
- Selecting a type and creating, viewing, editing, and deleting instances.
- Recording actual reductions and balance observations.
- A summary card and a detail page with a burndown chart.
- A confirmation step before deleting a widget.
- Empty, validation, not-found, and application error states.
- Versioned migrations, a health endpoint, and graceful shutdown.
- Automated tests, a coverage report, browser tests, and a local security check.

## Out of scope until a later specification

- Interest, fees, rate changes, and any increase to the remaining amount other than a higher balance observation.
- Authentication and accounts.
- External integrations and AI features.
- Drag-and-drop layout, multiple dashboards, and sharing.
- A background scheduler. Projections refresh when a page is requested.
- Deployment infrastructure beyond local Compose.

## Requirement records

Personal-data boundaries owned by this document are below. Persistence, demo initialization, and logging are DATA-001, DATA-007, DATA-008, and DATA-004 in `docs/specs/architecture.md`. Local binding is SEC-001. CSRF, escaping, and parameterized SQL are SEC-003, SEC-004, and SEC-005. Minor units are BD-015. The interest exclusion is BD-011.

### DATA-002

- Status: active
- Verification: manual review
- Scope: delivered
- Implementation: not-applicable
- Implementation-rationale: The rule forbids personal dashboard content in source-controlled files. There is no function that stores that content in the repository.

User-entered titles, amounts, units, dates, schedules, actuals, observations, and other personal data are not committed in source, templates, fixtures, migrations, documentation, or tracked configuration. Tests use synthetic data only. DATA-007 and DATA-009 name the only synthetic dashboard fixtures allowed in source. They are not personal data, and they stay separate from generic widget logic.

### DATA-006

- Status: active
- Verification: manual review
- Scope: delivered

`.env` files, database dumps, and local data stay out of Git.
