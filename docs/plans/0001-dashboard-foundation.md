# 0001 Dashboard foundation plan

The product scope in this plan is superseded by `docs/plans/0002-burndown-increments.md`.

The repository currently implements a Note widget on the Compose runtime. That Note behavior is withdrawn by `docs/specs/0001-dashboard-foundation.md` and `docs/specs/0002-burndown.md`. Existing runtime, migration, CSRF, and persistence code should be preserved where the new specifications still require them. Note-specific validation, pages, and tests are removed when the Burndown module replaces them.

## Historical Note checks

These checks were exercised against the Note implementation before this revision. They are not acceptance evidence for Burndown.

| Check | Result |
| --- | --- |
| Image build unit tests | Passed during the Note image build. Integration tests skipped in that build because `DATABASE_URL` was unset. |
| `DASHBOARD_PORT=8095 docker compose --profile test run --rm test` | Passed, including `internal/integration` against Postgres. |
| Compose app on `127.0.0.1:8095` | Health, empty state, create, invalid title, edit, and recreate-with-volume were exercised over HTTP. Port 8080 was already taken on the host, so the published port was 8095. |
| Browser create, edit, and confirmed delete | Exercised for synthetic notes. Those notes were deleted. |
| Desktop width 1280 and phone width 390 | Two columns at 1280. One column and no horizontal overflow at 390. |
| Shutdown log | `docker compose stop app` logged `shutting down` and `shutdown complete`. The app was started again. |
| Secret scan of logs | Request logs did not include the synthetic title, body, or database URL. |

Acceptance criteria in the current specifications are not met by the rows above.
