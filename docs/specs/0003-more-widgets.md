# 0003 More widgets

Burndown remains specified in `docs/specs/0002-burndown.md`. This document adds Streak, Countdown, Decision Countdown, and Tally. Each type is one registered module. The dashboard does not switch on type ids.

Calculations take the as-of time supplied by the caller. The civil date is that time's year, month, and day in its location. Day counts are differences between civil dates. They are not elapsed seconds divided by 24 hours. A count of 1 uses "day". Any other count uses "days".

## Streak

A Streak counts consecutive calendar days since a start date. It does not record daily check-ins. The card says "Since start · no check-ins". The detail page says the count is calendar days since the start and is not a daily check-in.

The document stores a title, an optional commitment description, the current run's start date, and archived runs. An archived run stores its start date, the reset date, and an optional note. The reset date belongs to the new run, so an archived duration is the civil days from its start up to but not including its reset date. A reset on the current run's start date archives a zero-day run.

The current streak includes the start date. A start of today displays "1 day". The next civil day displays "2 days". A future start date is rejected. When a stored start is after the supplied civil date, the card does not show a positive count.

"Reset streak" opens a confirmation page. The reset is stored only when the submission confirms it. The optional note is stored on the archived run. The new run starts on the supplied civil date. Editing the title or description does not change the runs. A start-date edit is rejected when the date is after the supplied civil date, before the latest reset date, or inside an archived run.

The card shows the current streak, the start date, and the personal best. The personal best is the longest of the current run and the archived runs. The detail shows the commitment, both lengths, the earlier runs and notes, and the reset action. No earlier runs says "No earlier runs."

## Countdown

A Countdown counts calendar days until a target date. The document stores a title, the target date, and an optional description.

A future target displays "N days to go". The target date displays "Today". A past target displays "N days ago". The widget stays on the dashboard after the date passes.

The card shows the title, that state, and the target date. The detail shows the description, the target date, and the edit action.

## Decision Countdown

A Decision Countdown commits to one experiment until a review date, then records one decision. The document stores a title, the commitment, the success criteria, the start date, and the review date. The review date cannot precede the start date.

Before the start date, the state is "Starts in N days". From the start date until the day before the review date, the state is "N days to go". The review date displays "Ready to review". After the review date, with no decision, the state is "Review overdue by N days". The widget is never marked successful or complete automatically.

The review form appears on and after the review date, until a decision is saved. The outcome is Continue, Adjust, or Stop. Notes explaining the decision are required. The saved record stores the outcome, the notes, and the supplied timestamp. After that, the card and detail show "Reviewed" and the outcome instead of a countdown. Continue and Adjust do not create another cycle. A later edit may change the title. It may not change the commitment, criteria, start date, or review date.

The card shows the title, the state, the review date, and a short commitment preview. The detail shows the full commitment, the criteria, both dates, the review form when it is due, and the recorded outcome and notes after review.

## Tally

A Tally counts discrete events. The document stores a title, a unit label, an optional positive goal, and a history of signed adjustments. The initial count is a nonnegative integer and defaults to zero. It is stored as one opening entry. The displayed total is the sum of the history.

The card and detail provide +1 and -1. A signed adjustment may include a note. The result cannot be negative. Each saved adjustment stores its delta, optional note, timestamp, and operation id. Submitting the same operation id again does not add another entry. A new page render uses new operation ids, so a later intentional click still counts. Concurrent updates lock the widget row, so two different increments both survive and a negative result is still rejected.

Changing the title, unit, or goal does not change the history. The count may exceed the goal. The progress bar stops at 100 percent, and the card still shows the actual total.

The card shows the count, the unit, the goal and progress when a goal exists, and the +1 and -1 controls. Those controls are outside the card link. The detail shows the adjustment form, the history, and the goal settings.

## Requirement records

### STK-001

- Status: active
- Verification: automated test
- Scope: delivered

Streak is a registered widget type named Streak. Add widget lists it and opens its create form.

### STK-002

- Status: active
- Verification: automated test
- Scope: delivered

A Streak requires a title and a start date and accepts an optional commitment. A future start date is rejected. Unknown JSON fields are rejected. The card says "Since start · no check-ins". The detail page explains that the count is elapsed calendar days, not a daily check-in.

### STK-003

- Status: active
- Verification: automated test
- Scope: delivered

The current streak includes the start date, so today displays 1 day and the next civil day displays 2 days. Counts use civil dates in the supplied time's location, including leap days.

### STK-004

- Status: active
- Verification: automated test
- Scope: delivered

Reset streak requires confirmation, archives the previous run, and starts a new run on the supplied civil date. The reset date belongs to the new run, so a same-day reset archives zero days. An optional note is kept on the archived run. The personal best is the longest current or archived run.

### STK-005

- Status: active
- Verification: automated test
- Scope: delivered

Editing the title or commitment does not change the runs. A start-date edit is rejected when it is after the supplied civil date, before the latest reset date, or inside an archived run.

### STK-006

- Status: active
- Verification: automated test
- Scope: delivered

The Streak card shows the current streak, the start date, the personal best, and "Since start · no check-ins". The detail shows the commitment, both lengths, the full elapsed-day explanation, earlier runs and notes, and the reset action. No earlier runs says "No earlier runs."

### CD-001

- Status: active
- Verification: automated test
- Scope: delivered

Countdown is a registered widget type named Countdown. Add widget lists it and opens its create form.

### CD-002

- Status: active
- Verification: automated test
- Scope: delivered

A Countdown requires a title and a target date and accepts an optional description. Unknown JSON fields are rejected.

### CD-003

- Status: active
- Verification: automated test
- Scope: delivered

A future target displays the civil-day count to go, the target date displays Today, and a past target displays the civil-day count ago. The widget remains visible after the target date. Counts use civil dates, including leap days, in the supplied time's location.

### CD-004

- Status: active
- Verification: automated test
- Scope: delivered

The Countdown card shows the title, the day state, and the target date. The detail shows the description, the target date, and can be edited.

### DC-001

- Status: active
- Verification: automated test
- Scope: delivered

Decision Countdown is a registered widget type. Add widget lists it and opens its create form.

### DC-002

- Status: active
- Verification: automated test
- Scope: delivered

A Decision Countdown requires a title, commitment, success criteria, start date, and review date. The review date cannot precede the start date. Unknown JSON fields are rejected.

### DC-003

- Status: active
- Verification: automated test
- Scope: delivered

Before the start date the state is Starts in N days. From the start date until the review date the state counts down. The review date displays Ready to review. After that date, with no decision, the state is Review overdue by N days. Nothing marks the experiment successful or complete automatically.

### DC-004

- Status: active
- Verification: automated test
- Scope: delivered

On and after the review date, an explicit review saves Continue, Adjust, or Stop with required notes and the supplied timestamp. One widget keeps one experiment and one review. Continue and Adjust do not start another cycle.

### DC-005

- Status: active
- Verification: automated test
- Scope: delivered

After review, the card and detail show Reviewed and the outcome instead of an overdue countdown. A later edit may change the title and may not change the commitment, criteria, start date, or review date.

### DC-006

- Status: active
- Verification: automated test
- Scope: delivered

The Decision Countdown card shows the title, the state, the review date, and a short commitment preview. The detail shows the full commitment, the criteria, both dates, the review form when it is due, and the recorded outcome and notes after review.

### TLY-001

- Status: active
- Verification: automated test
- Scope: delivered

Tally is a registered widget type named Tally. Add widget lists it and opens its create form.

### TLY-002

- Status: active
- Verification: automated test
- Scope: delivered

A Tally requires a title and a unit label. The initial count is a nonnegative integer and defaults to zero. The goal is optional and, when present, is a positive integer. Unknown JSON fields are rejected. The initial count is stored as one opening history entry.

### TLY-003

- Status: active
- Verification: automated test
- Scope: delivered

The displayed total is the sum of the history. +1, -1, and a signed adjustment append a timestamped entry. An optional note may be stored with an adjustment. The total cannot be negative.

### TLY-004

- Status: active
- Verification: automated test
- Scope: delivered

Each adjustment has an operation id. Submitting that id again does not add another entry. A later render uses a new id, so an intentional repeated click still counts. Concurrent adjustments lock the widget row, so increments are not lost and the nonnegative rule still holds.

### TLY-005

- Status: active
- Verification: automated test
- Scope: delivered

Changing the title, unit, or goal does not change the history. The count may exceed the goal. The progress bar stops at 100 percent and the card shows the actual total.

### TLY-006

- Status: active
- Verification: automated test
- Scope: delivered

The Tally card shows the count, unit, and any goal progress, plus +1 and -1 controls outside the card link. The detail shows the adjustment form, the history, and the goal settings. Activating +1 or -1 does not open the detail page.
