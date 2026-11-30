# 0003 Homepage visual adjustment

Branch `adjust-ui`. The approved reference is the Midnight Spectrum panel. The product name, tagline, and Cyan Anchor mark stay.

## Before

Summary cards are at least 280px tall and use a lightened gradient surface. Burndown cards repeat the full principal-only paragraph, the full chart sentence, and the full recorded-balance sentence. Streak cards repeat the full check-in explanation. Several types have no icon. A whole-dollar USD amount is shown as `102,000.00 USD`. The forecast can read as a small isolated dash inside a tall card.

## After

Cards grow from their content on a flat navy surface. The homepage keeps a short label for each disclosure. Detail pages keep the full sentences. Each type has a local SVG icon. A whole-dollar USD card amount uses a dollar sign and grouped dollars. The forecast chart has a baseline, a restrained fill, and visible endpoints. Calculations and stored values do not change.

## Requirements

| ID | Change |
| --- | --- |
| UI-004 | Clarify card geometry: padding and radius, no stretching minimum height |
| UI-006 | The summary link has no nested controls; quick actions stay outside it |
| UI-011 | Compact series legend, with the longer distinction in the accessible name |
| UI-014 | Logo size within 36–44px |
| UI-016 | Compact homepage copy and whole-dollar USD card format; full text stays on the detail page |
| UI-017 | A local SVG icon for each widget type |
| BD-011 | Card says “Principal-only estimate”; detail keeps the full sentence |
| STK-002, STK-006 | Card says “Since start · no check-ins”; detail keeps the full explanation |

## Implementation

Shared rules live in `assets/app.css`. Burndown formatting and the chart stay in `internal/widget/burndown`. Each other widget draws its own icon and summary in its module.

## Verification

On 2026-11-29, `DASHBOARD_PORT=8095 docker compose --profile test run --rm --build test` exited 0. The image build reported `traceability check ok (98 requirements)`. The race suite passed, including the fresh six-widget seed. Deferred gaps remain BD-013, BD-014, TEST-002, TEST-003, TEST-004, and SEC-007.

The existing database was not reset. At 1440px the ordinary cards were about 273px tall and the Burndown cards about 299px, with no horizontal scroll. At 1024px the grid was two columns. At 390px it was one column, the Add control wrapped below the title, and the page did not scroll sideways. Keyboard activation opened a Burndown detail page, which showed `102,000.00 USD`, the latest recorded balance, and the full principal-only sentence. The homepage showed `$102,000` and `Principal-only estimate`. A throwaway Tally was created, incremented from its card without leaving the homepage, and deleted. The demo widgets were unchanged.

Screenshots: `docs/images/homepage-before.png`, `docs/images/homepage-1440.png`, `docs/images/homepage-1024.png`, and `docs/images/homepage-390.png`.
