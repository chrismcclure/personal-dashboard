# 0002 Burndown widget

Specification for the Burndown type. The dashboard shell, runtime, and safety rules remain in `docs/specs/0001-dashboard-foundation.md`. The calculation choices are recorded in `docs/decisions/0002-widget-modules-and-burndown.md`.

## Outcome

A person can add one or more Burndown widgets, see a projected summary, open the detail page, edit the setup, record actual reductions and balance observations, and delete the widget after confirmation. Projections are labeled as forecasts and exclude interest and other increases.

## Type identity

The registered id is `burndown`. The selector name is "Burndown". The description is "Track a remaining amount and estimate when it reaches a target."

## Stored document

`widgets.data` is a JSON object:

| Field | Meaning |
| --- | --- |
| `unit` | Display label, such as a currency code or "items" |
| `scale` | Minor-unit decimal places, fixed after creation |
| `start_amount` | Starting quantity in minor units, as a decimal string |
| `start_date` | Civil start date, `YYYY-MM-DD` |
| `target_amount` | Target quantity in minor units, as a decimal string |
| `schedules` | Recurring forecast reductions |
| `actuals` | Recorded reductions |
| `observations` | Recorded remaining balances |

A schedule has `id`, `amount`, `cadence` (`weekly`, `biweekly`, or `monthly`), and `first_date`. An actual has `id`, `date`, `amount`, and optional `schedule_id` plus `occurrence_date`. An observation has `id`, `date`, and `amount`. Unknown JSON fields are rejected. Amount strings are base-10 integers with no fraction and no exponent.

## Input rules

Title: required after trimming, 1 to 120 Unicode characters, valid UTF-8, no control characters.

Unit: required after trimming, 1 to 16 characters, valid UTF-8. Letters, digits, spaces, and `._-%` are allowed. It is a label. It does not select a currency or a scale.

Scale: integer 0 through 4. The create form defaults it to 2. Editing cannot change it.

Amounts entered by a person are decimal text. The module converts them to minor units using the scale. "10.5" at scale 2 is 1050. Extra fractional digits are rejected. Stored amounts use `int64` range and must be below 1e15 minor units.

Starting amount and target are zero or positive. The target must be less than or equal to the starting amount. The target field defaults to 0.

Dates are civil dates. A schedule's first date, every actual date, and every observation date must be on or after the start date. Actuals and observations cannot be dated after the server's current civil date at the time they are saved.

A schedule amount must be positive. Zero and negative amounts are rejected. At most 12 schedules are accepted. The create form may contain none. Weekly means every 7 days from `first_date`. Biweekly means every 14 days. Monthly uses the day-of-month of `first_date`; a month that lacks that day uses its last day, and the following month uses the original day again. February 29 exists only in Gregorian leap years.

An actual amount must be positive. If `schedule_id` or `occurrence_date` is set, both are required, the date must be a real occurrence of that schedule, and no other actual may link to that same occurrence. The engine does not invent this link.

An observation amount is zero or positive. At most one observation exists per date.

Validation failures return `422`, name the field, and leave stored data unchanged. The messages are:

- Missing title: "Enter a title."
- Long title: "Use 120 characters or fewer for the title."
- Title control characters or invalid UTF-8: "Enter the title as plain text."
- Missing unit: "Enter a unit."
- Invalid unit: "Use letters, numbers, and spaces for the unit."
- Invalid scale: "Choose a scale from 0 to 4."
- Missing or invalid amount: "Enter an amount."
- Too many decimal places: "Use at most the selected decimal places."
- Negative amount: "Enter zero or a positive amount."
- Non-positive reduction: "Enter a reduction greater than zero."
- Target above the start: "Enter a target at or below the starting amount."
- Invalid date: "Enter a date as YYYY-MM-DD."
- Date before the start: "Enter a date on or after the start date."
- Future actual or observation: "Enter a date that is not in the future."
- Unknown or duplicate schedule link: "Choose a scheduled reduction that has not already been recorded."
- Duplicate observation date: "Record one balance for that date."
- Scale change after creation: "Scale cannot change after the widget is created."
- Start date after a recorded event: "Enter a start date on or before recorded events."

## Projection

The calculation package accepts the document and an as-of civil date. It does not read the current time.

Today's projected remaining:

1. If an observation exists on or before the as-of date, start from the latest one. That amount is the remaining at the end of its date. Events on or before that date are not applied again.
2. Otherwise start from `start_amount`. Before the start date, no reduction applies.
3. Apply actual reductions whose dates are after the baseline and on or before the as-of date. A linked actual counts once. Its scheduled occurrence is not also subtracted.
4. Do not apply a scheduled occurrence that has no linked actual, including one dated on or before the as-of date. A missed forecast stays unconfirmed.
5. Never reduce the projected remaining below `target_amount`. The stored actual amount is kept even when it is larger than what remained.

The latest recorded balance is the latest observation on or before the as-of date, shown with that date. It is omitted, with the label "No balance recorded", when no observation exists. The starting amount remains visible as configuration and is not labeled as a recorded balance.

Estimated completion walks future unconfirmed occurrences after the as-of date, in date order. Series on the same date apply in schedule id order. Each occurrence subtracts its scheduled amount, clamped at the target. The completion date is the date the projected remaining reaches the target. Days remaining are the civil-day difference from the as-of date to that date. If the remaining amount is already at or below the target, days remaining are 0 and the completion date is the baseline date that made it so. If no future occurrence can reach the target within 100 years of the as-of date, completion is unknown.

Progress is an integer percentage, `(start_amount - projected) * 100 / (start_amount - target_amount)`, clamped from 0 to 100. If the start equals the target, progress is 100. Integer division happens after multiplying by 100.

The engine returns an error for a negative reduction, a negative amount, or a target above the start, so corrupt documents are not drawn as normal projections.

## What the person sees

The dashboard card shows the title, the projected remaining amount, progress, the estimated completion date, and the estimated days remaining. Projected figures are labeled "Projected". Unknown completion uses "No estimate". The card says "Principal-only estimate". A whole-dollar USD amount on the card uses a dollar sign and grouped dollars. The detail page shows the scaled amount, the unit, and "Projections include principal reductions only and exclude interest, escrow, fees, and other balance changes."

The detail page shows the full configuration, recorded actuals, recorded observations, unconfirmed past occurrences, and the future schedule. Recorded events and forecasts are visually distinct. The same footnote is shown. Settings can be edited without deleting actuals or observations. A start-date change that would put an existing event before the start is rejected.

The chart is server-rendered SVG. Solid points are the start, each observation, and the balance after recorded actuals. A dashed line continues from the as-of projection through future occurrences, stopping at completion or 36 months, whichever comes first. The legend identifies recorded history and projected values. The chart does not use a third-party script.

Deleting the widget uses the shared confirmation page and removes the whole document. Individual actuals and observations can be deleted from the detail page after their own confirmation. Deleting an actual does not recreate a forecast as an actual. The occurrence becomes unconfirmed again.

## Acceptance criteria

The numbered criteria remain. Their testable statements are the requirement records below: 1 BD-001, 2 BD-011, 3 BD-012, 4 BD-003, 5 CORE-008, 6 BD-005, 7 BD-005, 8 BD-004, 9 BD-006, 10 BD-009, 11 BD-008, 12 BD-003, 13 BD-015, 14 BD-013, 15 TEST-004, 16 CORE-011, 17 SEC-003 and CORE-006.

1. The type selector offers Burndown and opens its create form.
2. A valid submission creates an instance, and the dashboard card shows the projected remaining amount, progress, completion estimate, and days remaining, each identified as projected.
3. The detail page shows the configuration, separates recorded events from the future schedule, and includes the interest exclusion.
4. Editing settings changes later projections and preserves recorded actuals and observations.
5. Two instances with different inputs produce different projections.
6. A linked actual replaces its scheduled occurrence and is not added to it.
7. An unlinked actual reduces the remaining amount and does not confirm a schedule by date or amount.
8. A past unconfirmed occurrence does not change today's projected remaining.
9. The latest observation resets the baseline, and today's projection is shown separately from that recorded balance.
10. The engine uses the supplied as-of date. Monthly schedules cover short months and leap years. Weekly and biweekly schedules step by 7 and 14 days.
11. Target already reached, no future reductions, a reduction larger than the remainder, a future start date, and an unreachable target each produce the specified result.
12. Zero, negative, and otherwise invalid reductions are rejected and do not change stored data.
13. Amounts are stored and calculated as minor units. A fractional input beyond the scale is rejected.
14. The chart draws recorded history and projected values as distinct series.
15. Browser tests select, create, open, edit, and delete a Burndown widget against the Compose application.
16. Widget data survives recreating the app container while the named volume remains.
17. SEC-003 and CORE-006. User-entered values are escaped, and an unknown widget id returns 404.

## Requirement records

Shell behavior is cited from `docs/specs/0001-dashboard-foundation.md`. These records are the Burndown rules.

### BD-001

- Status: active
- Verification: automated test
- Scope: delivered

The registered id is burndown. The selector name is Burndown. The description is "Track a remaining amount and estimate when it reaches a target."

### BD-002

- Status: active
- Verification: automated test
- Scope: delivered

widgets.data is a JSON object with unit, scale, start_amount, start_date, target_amount, schedules, actuals, and observations, using the fields in Stored document. Unknown fields are rejected. Amount strings are base-10 integers with no fraction and no exponent.

### BD-003

- Status: active
- Verification: automated test
- Scope: delivered

Validation enforces the input rules in this document, returns 422 with the specified field message, and leaves stored data unchanged. Scale cannot change after creation. Editing settings preserves recorded actuals and observations.

### BD-004

- Status: active
- Verification: automated test
- Scope: delivered

A scheduled occurrence with no linked actual does not change today's projected remaining, including an occurrence on or before the as-of date. A missed forecast stays unconfirmed.

### BD-005

- Status: active
- Verification: automated test
- Scope: delivered

A linked actual counts once. Its scheduled occurrence is not also subtracted. An unlinked actual reduces the remaining amount and does not confirm a schedule by date or amount.

### BD-006

- Status: active
- Verification: automated test
- Scope: delivered

If an observation exists on or before the as-of date, the latest one is the baseline at the end of its date. Events on or before that date are not applied again. The recorded balance is shown separately from today's projected remaining.

### BD-007

- Status: active
- Verification: automated test
- Scope: delivered

The projected remaining is not reduced below the target. The stored actual amount is kept even when it is larger than what remained.

### BD-008

- Status: active
- Verification: automated test
- Scope: delivered

Estimated completion walks future unconfirmed occurrences after the as-of date in date order, then schedule id order. Days remaining are the civil-day difference. If the target is already reached, days remaining are 0. If no occurrence can reach the target within 100 years, completion is unknown. Progress is the specified integer percentage, clamped from 0 to 100.

### BD-009

- Status: active
- Verification: automated test
- Scope: delivered

The engine uses the supplied as-of date and does not read the clock. Weekly steps are 7 days, biweekly steps are 14 days, and monthly dates clamp to the last day of a short month, including Gregorian leap years, then return to the original day.

### BD-010

- Status: active
- Verification: automated test
- Scope: delivered

The engine returns an error for a negative reduction, a negative amount, or a target above the start, and that document is not drawn as a normal projection.

### BD-011

- Status: active
- Verification: automated test
- Scope: delivered

Projected figures are labeled Projected. Unknown completion uses "No estimate". The card says "Principal-only estimate". The detail page shows "Projections include principal reductions only and exclude interest, escrow, fees, and other balance changes." The projection does not add interest, escrow, fees, or other balance changes.

### BD-012

- Status: active
- Verification: automated test
- Scope: delivered

The detail page shows the full configuration. Settings can be edited without deleting actuals or observations. A start date that would put an existing event before the start is rejected.

### BD-013

- Status: active
- Verification: automated test
- Scope: deferred

The detail chart is server-rendered SVG. Solid points are recorded history. A dashed line continues from the as-of projection through future occurrences, stopping at completion or 36 months, whichever comes first. The chart does not use a third-party script.

### BD-014

- Status: active
- Verification: automated test
- Scope: deferred

The detail page lists recorded actuals, recorded observations, unconfirmed past occurrences, and the future schedule. Individual actuals and observations can be deleted after their own confirmation. Deleting an actual leaves that occurrence unconfirmed.

### BD-015

- Status: active
- Verification: automated test
- Scope: delivered

Amounts are stored and calculated as integer minor units. A fractional input beyond the scale is rejected. "10.5" at scale 2 is 1050.
