# Traceability

Requirement records in `docs/specs/`, `docs/testing.md`, and `docs/security.md` are authoritative. A record is a heading whose text is the ID, then the fields below, then one statement paragraph.

```markdown
### CORE-001

- Status: active
- Verification: automated test
- Scope: delivered

A fresh checkout starts with `docker compose up --build`. Only Docker and Compose are required on the host.
```

- Status is `proposed`, `active`, or `retired`.
- Verification is `automated test`, `automated check`, or `manual review`.
- Scope is `delivered` or `deferred`. Delivered means the requirement is in the current completion gate. Deferred requirements stay visible and do not fail the integrity check for a missing link.
- A retired requirement includes `Replaced-by:` and its ID is never reused.
- `Implementation: not-applicable` and `Verification-link: not-applicable` each require a rationale on the following field. Use them for a specific requirement, not as a blanket exemption.

Define each requirement once. Other documents cite the ID.

## References

Put a reference immediately above the function, handler, query, or template it describes. Several IDs on one line are allowed when that boundary genuinely covers each of them.

```go
// Project calculates the forecast as of the supplied date.
// Implements: BD-004, BD-005
// Spec: docs/specs/0002-burndown.md
```

```go
// Verifies: BD-004
func TestScheduledReductionRemainsProjected(t *testing.T) {}
```

Manual procedures live in `docs/verification/manual.md`. Each procedure has an HTML comment that names the requirement IDs it checks, plus steps and expected results. Record the outcome of a run in `docs/plans/`, not in the requirement.

`Spec:` is optional and must point at an existing file under `docs/specs/`, or at `docs/testing.md` or `docs/security.md`.

Supported annotation files are Go, templ, CSS, SQL, YAML, shell, Markdown, the Dockerfile, and `.gitignore`. The checker skips generated `*_templ.go` files, `vendor/`, `node_modules/`, `testdata/`, `examples/`, `internal/web/staticfiles/`, and `docs/traceability/report.md`. Text inside fenced code blocks is an example, not a reference.

A reference means a link exists. It does not mean a test passed, and a complete mapping does not prove the wording is satisfied.

## Commands

The host needs Docker and Compose.

```bash
docker compose --profile trace run --rm trace check
docker compose --profile trace run --rm trace report -o docs/traceability/report.md
```

`docker compose --profile test run --rm test` runs the same check before the Go suite. The image build runs the check as well.

The check fails for duplicate IDs, unknown references, malformed records or annotations, invalid specification paths, live references to retired requirements, and missing implementation or verification links on active delivered requirements. Proposed and deferred gaps are listed and do not fail the check. There is no CI workflow in this repository.
