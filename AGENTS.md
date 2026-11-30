# Agent instructions

This repository builds a local personal dashboard. The specifications are the source of truth for intended behavior. Code, migrations, and tests implement and verify those specifications.

## Before changing code

- Read the relevant documents in `docs/specs/` and `docs/decisions/` before changing code.
- Read `docs/plans/` for the feature you are touching and update that plan's implementation status and verification results as you go.
- Update the specifications before implementing an intentional change in behavior.
- Identify conflicts between the requested work and the existing specifications. Stop and describe the conflict before changing the conflicting behavior.
- Ask about material product ambiguities. Resolve routine implementation choices independently and record them in the plan when they affect later work.
- Avoid unrelated scope expansion. Do not add widget types, interest calculations, authentication, integrations, layout editors, or deployment infrastructure unless a specification asks for them.
- Verify work against the numbered acceptance criteria and their requirement IDs. Keep the results in the plan.
- Do not rewrite acceptance criteria or requirement records to match an implementation that fell short of them. Change the implementation, or change the specification first when the intended behavior itself should change.
- Never change a requirement solely to make existing code appear compliant.

## Traceability

Before changing behavior, identify the requirement IDs in `docs/specs/`, `docs/testing.md`, and `docs/security.md`. Conventions and commands are in `docs/traceability.md`.

1. Update the specification first when the intended behavior changes. Add a new ID for a materially new requirement. Retire a replaced requirement and set `Replaced-by`. Do not renumber IDs or reuse a retired ID.
2. Add or update `Implements` comments on the code that carries the requirement, and `Verifies` comments on the tests or manual procedures that check it.
3. Run `docker compose --profile trace run --rm trace check` and the applicable tests.
4. At handoff, name the affected IDs and the verification evidence. A reference comment is not evidence that a check passed.

## Personal data and secrets

This application is generic software. Personal dashboard content is data, not source code.

- Never put personal information or secrets in source-controlled files.
- Store user-entered widget titles, content, configuration, and other personal data in PostgreSQL only.
- Keep widget types, rendering logic, validation, and generic UI labels in code.
- Do not put personal data in source code, templates, fixtures, migrations, documentation, or tracked configuration files.
- Do not log widget content or database credentials.
- Keep `.env` files, database dumps, and local data out of Git.
- Test data must be synthetic.

## Where to look

| Topic | Document |
| --- | --- |
| Product scope and language | `docs/specs/product.md` |
| Structure, data, and runtime | `docs/specs/architecture.md` |
| Dashboard shell | `docs/specs/0001-dashboard-foundation.md` |
| Homepage visual design | `docs/specs/dashboard-design.md` |
| Burndown behavior | `docs/specs/0002-burndown.md` |
| Streak, Countdown, Decision Countdown, and Tally | `docs/specs/0003-more-widgets.md` |
| Homepage visual adjustment | `docs/plans/0003-adjust-ui.md` |
| Why this stack | `docs/decisions/0001-initial-stack.md` |
| Widget modules and the Burndown model | `docs/decisions/0002-widget-modules-and-burndown.md` |
| Increment plan and verification evidence | `docs/plans/0002-burndown-increments.md` |
| Function-to-test mapping | `docs/testing.md` |
| Scanners, thresholds, and the security checklist | `docs/security.md` |
| Build and startup | `README.md` |
| Requirement IDs and traceability | `docs/traceability.md` |
