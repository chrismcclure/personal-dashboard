# 0002 Burndown increments

Specifications: `docs/specs/0001-dashboard-foundation.md`, `docs/specs/0002-burndown.md`, `docs/specs/architecture.md`, and `docs/decisions/0002-widget-modules-and-burndown.md`.

Acceptance criteria stay in the specifications. This plan records the increments, the decisions that need review, and the verification evidence below.

The homepage, registry, Burndown calculation, create form, card, and settings detail are implemented. Recording actuals and observations in the UI, the full detail chart, `scripts/test.sh`, and `scripts/security-check.sh` are not. Do not delete the named volume as part of any increment.

## Increment 1 — Runtime, database, tests, and security checks

What you will be able to do: start the existing application with `docker compose up --build`, run `scripts/test.sh` for the suite and coverage report, and run `scripts/security-check.sh`. Dashboard behavior stays as it is now.

Decisions for review:

- Scanner versions and failure thresholds in `docs/security.md`.
- The proposed exception for `cmd/dashboard.main`, with `connect` still tested.
- Coverage is reported with `go tool cover -func`. A percentage gate is not a pass rule. The function map is the pass rule.

Verification: both scripts exit 0 in containers; the coverage report lists packages; integration tests use `dashboard_test`; a failed scanner database update is shown to fail the security script. Browser tests and the recreation stage are added to `scripts/test.sh` in increment 4, not in this one. Criteria 1, 2, 13, 16, and 17. Criterion 15 is complete at increment 4.

## Increment 2 — Registry, type selector, and dashboard shell

What you will be able to do: open Add widget, see Burndown as the only type, and open its form. The shared pages no longer contain Note conditionals. A previously stored Note appears as an unavailable type and can be deleted.

Decisions for review:

- The module methods listed in `docs/specs/architecture.md`.
- One registration line in shared code, with the type living in `internal/widget/burndown`.

Verification: HTTP tests show the selector and an unknown type 404; a stored unknown type can be deleted and cannot be edited; `docs/testing.md` maps the new registry functions. Criteria 3, 4, and 12.

## Increment 3 — Calculation engine

What you will be able to do: nothing new in the browser. The engine and its tests exist, and the form does not save a Burndown yet.

Decisions for review: the projection rules in `docs/specs/0002-burndown.md`, especially no interest, the three cadences, explicit schedule links, and observation baselines. These need a yes before this increment starts.

Verification: table tests for every case named in criteria 10, 11, 12, and 13 of the Burndown spec. Tests pass a fixed as-of date and do not call the clock.

## Increment 4 — Create, persist, summary, and detail

What you will be able to do: create a Burndown, see its projected card, open the detail page, edit settings, and delete it after confirmation. Actuals and observations are visible as empty recorded sections. The chart is not drawn yet.

Decisions for review: create-form fields and the validation messages. Scale cannot change after creation.

Verification: browser test for select, create, open, edit, and delete; PostgreSQL round trip; container recreation of a synthetic widget; invalid input leaves the row unchanged. Criteria 5 through 9 and 14 of the foundation spec, and Burndown criteria 1 through 5, 12, 13, 15, 16, and 17.

## Increment 5 — Actuals, reconciliation, and chart

What you will be able to do: record, edit, and delete actual reductions and balance observations, confirm a scheduled occurrence without double-counting it, and read the SVG chart.

Decisions for review: deleting one actual or observation uses its own confirmation page. The chart window is 36 months.

Verification: browser and engine tests for criteria 6 through 9 and 14. A linked actual and a same-day observation are asserted against stored JSON, not only against the page text.

## Verification record

| Increment | Evidence | Result |
| --- | --- | --- |
| 1 | `docker compose up --build` serves `/healthz`. `docker compose --profile test run --rm test` exited 0 on 2026-11-30, including `internal/integration` against `dashboard_test`. Image builds also run `go test ./...`, which skips integration without `DATABASE_URL`. | Partial. `scripts/test.sh`, coverage output, and `scripts/security-check.sh` are not implemented, so criteria 15 and 17 are not met. |
| 2 | Handler tests and a browser session: the selector lists Burndown only, both Add actions open `/widgets/new`, and the card is one link. The function map in `docs/testing.md` is still empty. | Partial. |
| 3 | `internal/widget/burndown/project_test.go` passed in the image build and in the Compose test run. Cases use a fixed as-of date. | Passed for the engine cases covered by that file. |
| 4 | Browser session created “Synthetic runway”, opened its detail page, and deleted it from the confirmation page. Handler tests cover validation, missing estimates, long titles, and large amounts. No automated browser suite and no container-recreation check. | Partial. |
| 5 | Not started. The card can render a stored observation, and the detail page does not yet record one. | Not run. |

Requirement IDs and the traceability check are recorded in `docs/traceability.md` and `docs/traceability/report.md`. That check does not replace the evidence in this table.

## Startup scripts

`./start.sh` and `./stop.sh` implement CORE-016, CORE-017, and CORE-018. `scripts/start_test.sh` also checks CORE-011 on an isolated Compose project named `personal-dashboard-scripttest`.

On 2026-11-30, `./scripts/start_test.sh` exited 0. It created a temporary `.env` with mode 0600 and left a modified copy unchanged, rejected missing Docker, Compose, and an engine that is not running, timed out a health check with exit 4, started from `/tmp` on port 18095, refused that occupied port with exit 5 while leaving the stack running, started again, inserted the synthetic title `script-test-synthetic`, stopped, started, and read that row back from PostgreSQL and the homepage. A checksum change then made `./start.sh` exit 3 and report a migration failure. The test deleted only `personal-dashboard-scripttest_postgres_data`. The repository `.env`, when it already existed, was unchanged.

The default `./start.sh` path was not pointed at the existing dashboard project. Port 8080 was already published by another local stack, so the isolated check used `DASHBOARD_PORT`.

## Product name

UI-001 is retired and replaced by UI-015. The product name is Eventually™ and the tagline is “Tracking things until they actually happen.” On 2026-11-30, `go test ./internal/web` passed and the image build’s traceability check reported 71 requirements. The homepage at `http://127.0.0.1:8095/` showed the Cyan Anchor mark, a static pink-to-yellow wordmark, a smaller muted trademark mark, and the tagline. At 1280px the Add widget control sat to the right of the name. At 390px the tagline wrapped and Add widget moved to the next row, with no horizontal scroll. The add-widget document title was `Add widget | Eventually™`.

## Demo widgets

DATA-003 is retired and replaced by DATA-007. DATA-008 covers one-time initialization. On 2026-11-29, `docker compose --profile test run --rm --build test` exited 0. The image build reported `traceability check ok (73 requirements)` and `go test ./...` skipped `internal/integration` because `DATABASE_URL` was unset. The test container then ran `go test -race` with `DATABASE_URL` pointing at `dashboard_test`. `internal/demo` and `internal/integration` passed, including the fresh pair, a repeated startup, eight concurrent initializations, an edit, deletion of both demos, an existing widget, a disabled seed, and a forced rollback. The fixed start date in those tests is 2026-01-31. The $1,000 schedule completes on 2034-07-28, the 102nd payment. The $5,000 schedule completes on 2027-10-28, the 21st payment, and the forecast point before zero is $2,000.00. The existing database had no widgets, so the rebuilt app on `http://127.0.0.1:8095/` inserted the two demos with a UTC seed date of 2026-11-30. Both cards and both detail pages showed the projected balance, completion date, days remaining, the recorded opening balance, and the principal-only footnote. A restart left exactly two widgets and one initialization row. Deferred gaps remain BD-013, BD-014, TEST-002, TEST-003, TEST-004, and SEC-007.

## More widgets

STK-001 through STK-006, CD-001 through CD-004, DC-001 through DC-006, TLY-001 through TLY-006, and DATA-009 are active. On 2026-11-29, `docker compose --profile test run --rm --build test` exited 0. The image build reported `traceability check ok (96 requirements)`. `go test -race` against `dashboard_test` passed, including the six-widget fresh seed, the upgrade from an installation that already had the two Burndown demos, and twenty concurrent tally increments plus a duplicate operation id. Deferred gaps remain BD-013, BD-014, TEST-002, TEST-003, TEST-004, and SEC-007. The existing database on port 8095 already had the two Burndown demos, so the rebuilt app added the four new demos once and left the mortgages in place. The homepage, streak detail, countdown detail, and decision detail were opened in the browser. A throwaway tally was created, incremented from its detail page and from the card without leaving the homepage, and then deleted. At 390px the homepage did not scroll sideways.

## Branding

UI-014 and CORE-015 replace the empty favicon response. The supplied Cyan Anchor files are served from `/static/brand/`. `go test ./internal/web` covers the header markup, content types, manifest icon paths, and `/favicon.ico`. The image build on 2026-11-30 ran `go run ./cmd/traceability check` and `go test ./...`; integration tests skipped because `DATABASE_URL` was unset in that build. The homepage at `http://127.0.0.1:8095/` shows the 36px mark beside “My dashboard”, and the favicon SVG shows the cyan block with two rainbow blocks. No service worker was added.
