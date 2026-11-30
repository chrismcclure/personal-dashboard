# Security checks

`scripts/security-check.sh` runs the scanners below through containers. The host needs Docker and Compose. The script needs network access so vulnerability databases can update. If a tool cannot start, or its database update fails, the script exits non-zero and prints `incomplete`. That result is not a pass.

A run with no findings only means these scanners did not report a finding. It does not prove the application is secure.

## Tools

| Tool | Pin | What it checks |
| --- | --- | --- |
| govulncheck | `golang.org/x/vuln/cmd/govulncheck@v1.10.0` | Known vulnerabilities in Go modules that the program can reach, using the Go vulnerability database |
| gosec | `github.com/securego/gosec/v2/cmd/gosec@v2.30.0` | Go AST patterns such as SQL concatenation, weak random use, and hardcoded credentials |
| gitleaks | `ghcr.io/gitleaks/gitleaks:v8.30.1` | Secret-shaped strings in Git history and the working tree |
| Trivy | `aquasec/trivy:0.76.2` | Vulnerabilities in the runtime image, Go modules, and the npm lockfile |

## Failure thresholds

| Scanner | Fails the command |
| --- | --- |
| govulncheck | Any called vulnerability, any tool error, or a database update failure |
| gosec | Any issue at severity `HIGH`, any tool error |
| gitleaks | Any finding that is not in the accepted list below, any tool error |
| Trivy | Any `HIGH` or `CRITICAL` finding in the runtime image, Go modules, or npm lockfile, whether or not a fix is published. A database update failure fails the command |

gosec `MEDIUM` and `LOW`, and Trivy `MEDIUM` and below, are printed and do not fail the command. They are still recorded in the plan for that run. Suppressing a finding requires a row in the accepted-exceptions table with the id, the scanner, and a rationale. An empty suppression comment is not an acceptance.

## Accepted exceptions

| Id | Scanner | Rationale |
| --- | --- | --- |
| Local database password `dashboard` in `compose.yaml` and `.env.example` | gitleaks | Generic Compose-network credential for local development. It is not a production secret. The allowlist is those two files and that value only. |

No vulnerability finding is accepted yet.

## Review checklist

Scanners do not replace this review. Each increment records a yes or a finding for every row.

| Concern | What a review looks for |
| --- | --- |
| SQL injection | Queries use parameters. Identifiers are not taken from requests. |
| HTML and XSS | User content, including chart labels, is escaped. No template marks user input safe. |
| CSRF | State-changing browser routes reject a missing or mismatched token and do not write. |
| Input limits | Forms are size-limited. Amounts, dates, and text are validated before storage. |
| Logs | Titles, amounts, schedules, tokens, and database credentials are absent from logs and error pages. |
| Database credentials | The application connects with the configured URL. Errors redact the user and password. The database is not published on the host. |
| Exposure | Compose publishes the web port on `127.0.0.1` only. Authentication is absent and documented as a localhost limitation. |
| Error responses | 404, 422, and 500 pages use the specified messages and omit driver errors and stack traces. |

Findings are reported with severity `high`, `medium`, or `low`, the location, and the change that would remove them. A `high` finding blocks the increment. A `medium` or `low` finding is fixed in that increment or listed here with a rationale before the increment is called complete.

## Requirement records

Network binding and request safety that are implemented in the application are SEC-001, SEC-003, SEC-004, SEC-005, and SEC-006. SEC-003 through SEC-006 are recorded in `docs/specs/architecture.md`.

### SEC-001

- Status: active
- Verification: manual review
- Scope: delivered

The host port is published on 127.0.0.1 only. PostgreSQL has no published host port. A binary started without HTTP_ADDR listens on 127.0.0.1:8080.

### SEC-002

- Status: active
- Verification: manual review
- Scope: delivered
- Implementation: not-applicable
- Implementation-rationale: Authentication is omitted on purpose. There is no authentication module to reference. Local binding is SEC-001.

The application does not implement authentication. That is acceptable only for local use. Exposing the application beyond the local machine requires a new decision that adds authentication and revisits network binding.

### SEC-007

- Status: active
- Verification: automated check
- Scope: deferred

scripts/security-check.sh runs the pinned govulncheck, gosec, gitleaks, and Trivy scanners and fails on the thresholds in this document. If a tool cannot start, or its database update fails, the script exits non-zero and prints incomplete. A run with no findings does not prove the application is secure.

### SEC-008

- Status: active
- Verification: manual review
- Scope: delivered
- Implementation: not-applicable
- Implementation-rationale: This is the review rule for findings. The controls it reviews are SEC-003, SEC-004, SEC-005, and SEC-006.

Each increment records a yes or a finding for every review-checklist row. A high finding blocks the increment. A medium or low finding is fixed in that increment or listed with a rationale before the increment is called complete. An accepted scanner exception needs an id, a scanner, and a rationale.
