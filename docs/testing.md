# Testing

`scripts/test.sh` is the one test command. It uses Docker and Compose only. By the end of increment 4 it runs the Go suite, the coverage report, the browser flow, and the container-recreation check. Increment 1 adds the command with the Go suite and coverage. Increment 4 adds the browser and recreation stages to that same command. A stage that exists must not skip.

The Go suite runs:

```
go test -race -count=1 -timeout 180s -coverprofile=coverage.out ./...
go tool cover -func=coverage.out
```

The function report is printed and copied to `coverage.txt`, which is gitignored. PostgreSQL tests use `dashboard_test` and refuse a database name that does not end in `_test`.

Browser tests live in `internal/browser` and use `github.com/chromedp/chromedp` v0.24.1 against the Compose app. They select Burndown, create it, open it, edit it, and delete it. `scripts/test.sh` sets `BROWSER_URL`. A skip while that variable is set is a failure.

The recreation stage writes a synthetic widget, recreates the app container without removing the named volume, reads the widget back, and deletes the synthetic widget.

Generated `*_templ.go` files and third-party modules are outside the function map. A test that only asserts `true` or ignores the return value does not count as coverage.

`internal/testmap` fails when a handwritten function in a non-test Go file is absent from the mapping below, or when its named test does not exist. Exceptions appear in the table with a rationale. They are review items, not silent omissions.

## Current gaps

The Note implementation does not meet the mapping rule yet. These production functions lack a test that asserts their behavior:

| Function | Gap |
| --- | --- |
| `cmd/dashboard.connect` | Retry and failure are untested. Increment 1 tests them. |
| `cmd/dashboard.main` | Proposed exception: process entry that wires signals and calls tested functions. |
| `internal/migrate.apply` | Reached only through integration `Up`. Increment 1 adds a failure rollback test that inspects the unrecorded version. |
| `internal/migrate.statements` | No direct case for blank statements or comments. Increment 1 adds one. |
| `internal/migrate.IsDuplicateDatabase` | Untested. Increment 1 adds a true and false case. |
| `internal/store.ParseID` | Used by handlers, without a direct invalid-id assertion. Increment 1 adds one. |
| `internal/store.newID` | Untested except through create. Increment 1 asserts a canonical UUID. |
| `ui.formatTime`, `rfc3339`, `csrfHeader`, `hasField`, `fieldText`, `boolAttr`, `inputClass`, `textareaClass` | Rendering may call them, and no test asserts the result. Increment 2 keeps only the helpers the shell still needs and tests those. |

Note functions and Note page components are removed in increment 2 rather than brought up to the new map. Their current tests are `TestValidateNote`, `TestValidateNoteErrors`, `TestNoteLifecycle`, and the other Note handler tests.

## Mapping

The map starts empty on purpose. Increment 1 fills it for the functions that remain, including the gaps above. A function added after that and left out of this table fails `internal/testmap`.

## Requirement records

### TEST-001

- Status: active
- Verification: automated test
- Scope: delivered

PostgreSQL tests use a database whose name ends in `_test` and refuse any other name.

### TEST-002

- Status: active
- Verification: automated test
- Scope: deferred

`scripts/test.sh` is the one test command. It uses Docker and Compose only. It runs the Go suite with race detection, prints `go tool cover -func`, writes `coverage.txt`, runs the browser flow, and recreates the app container to confirm a synthetic widget survives. A stage that exists must not skip.

### TEST-003

- Status: active
- Verification: automated test
- Scope: deferred

`docs/testing.md` maps every handwritten function to a test or a reviewed exception. `internal/testmap` fails when a handwritten function in a non-test Go file is absent from that document or its named test does not exist. Generated templ files and third-party code are excluded. A test that only asserts true or ignores the return value does not count.

### TEST-004

- Status: active
- Verification: automated test
- Scope: deferred

Browser tests use chromedp v0.24.1 against the Compose application. They select Burndown, create it, open it, edit it, and delete it. A skip while `BROWSER_URL` is set is a failure.
