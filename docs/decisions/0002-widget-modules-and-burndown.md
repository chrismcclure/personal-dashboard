# 0002 Widget modules and the Burndown model

## Context

The first implementation stored a Note in a shared `internal/widget` package and rendered it from shared page code. The product now needs types that each own their behavior, and the first type is a Burndown tracker rather than a note. Personal amounts must not be hardcoded. The first personal use may be a mortgage, but the model must not pretend to amortize a loan.

## Decisions

### Modules, one process

Each widget type is a Go package under `internal/widget/<id>` and registers itself through a small interface. Shared code owns the database, layout, HTTP middleware, and registry. One application container remains.

Rejected alternatives:

- A type switch spread through the dashboard, store, and pages. That scatters one type and gets worse with the next type.
- A runtime plugin system. Types are compiled into this module. A loader would add discovery and versioning without a current need.
- A separate service per widget. The types share one database, one session, and one layout. Process isolation does not solve a problem this product has.

### One JSON document per instance

Burndown configuration, actual reductions, and observations stay in `widgets.data`. Amounts are strings of minor units.

Rejected alternatives:

- Child tables for events now. They would make date queries easier and are unnecessary while one module loads one document to render one page. A later type that needs relational queries should get an explicit migration.
- `float64` or PostgreSQL `numeric` inside the calculation engine. JSON numbers become floats if decoded carelessly, and float arithmetic is the wrong tool for currency. Integer minor units keep tests exact.

### No interest in this increment

Scheduled reductions are flat amounts. The projection never adds interest, fees, or other increases. A balance observation can still set the remaining amount higher than the previous projection, because that is recorded reality, not a calculated increase.

This is a product limitation, not an approximation of a mortgage. The interface says that projections exclude interest and other increases.

An interest model would need a rate, a compounding rule, a day-count convention, and a definition of what happens when a payment is late. None of those are specified. They stay out until a later specification adds them.

### Calendar and cadence

Dates are civil dates. The engine receives an as-of date and does not call the clock. The server derives that date from `DASHBOARD_TIMEZONE`, default `UTC`.

The first cadences are weekly (7 days), biweekly (14 days), and monthly. Monthly events use the day-of-month of the first occurrence and clamp to the last day of a shorter month, then return to the original day in later months. Leap days follow the Gregorian calendar.

Semi-monthly, quarterly, and custom intervals are omitted until needed.

### Actuals do not happen by default

A scheduled occurrence stays a forecast until the user records an actual that names that occurrence. The engine never matches a forecast to an actual by amount or by date alone. A linked actual replaces that occurrence. An unlinked actual is an extra reduction. Past forecasts that were never recorded do not reduce today's projected remaining.

### Observations reset the baseline

The latest observation on or before the as-of date is the remaining amount at the end of that date. Earlier reductions are not applied again. Later actuals are applied. Forecasts after the as-of date are applied only when estimating completion.

## Consequences

- Existing Note rows become an unknown type when Note is removed. They can be viewed by title and deleted. They cannot be edited.
- Completion can be unknown when nothing scheduled will reach the target. The interface must say so.
- Changing the timezone changes "today" for every widget. It does not rewrite stored dates.
- Adding interest later is a specification change to this model, not a display tweak.
