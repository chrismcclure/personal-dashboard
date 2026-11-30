# Dashboard design

Visual direction for the shared dashboard shell. Widget calculations and stored fields stay in the widget specification. This document owns color, layout, and the shared card structure. A widget module owns the content inside that structure.

The approved direction is the dark “Midnight Spectrum” homepage: deep navy surfaces, vivid accents, rounded cards, and readable type. The comparison labels and the settings gear from the reference image are not part of the product.

## Tokens

Tokens are CSS variables on `:root`. Templates use those variables or classes that reference them. They do not repeat the hex values.

| Token | Value | Use |
| --- | --- | --- |
| `--pd-bg` | `#0B1026` | Page background |
| `--pd-card` | `#171E36` | Widget card surface |
| `--pd-elevated` | `#202944` | Raised panels and inputs |
| `--pd-border` | `#34405F` | Borders |
| `--pd-text` | `#F5F7FF` | Primary text |
| `--pd-muted` | `#B8C2DE` | Secondary text |
| `--pd-pink` | `#FF3DCE` | Accent |
| `--pd-violet` | `#A855F7` | Accent |
| `--pd-blue` | `#3264FF` | Accent. This is the blue already used in the Cyan Anchor mark. |
| `--pd-cyan` | `#22D3EE` | Accent |
| `--pd-yellow` | `#FACC15` | Accent |
| `--pd-green` | `#34D399` | Accent |

Primary text on the page, card, and elevated surfaces meets WCAG AA. Secondary text meets AA on those same surfaces.

`#F5F7FF` on `#FF3DCE` does not meet AA. The Add widget control therefore uses a darker gradient of the same hues: `#BE185D`, `#6D28D9`, and `#0E7490`. The label stays `#F5F7FF`. Hover and focus brighten the shadow, not the text background.

The typeface is the system sans stack: `ui-sans-serif, system-ui, -apple-system, "Segoe UI", sans-serif`. Headings are bold. Metrics use tabular numerals. No font is loaded from the network.

## Homepage

The page is the dashboard, not a comparison of concepts.

- Content is centered and at most 1440px wide, with outer padding.
- The header shows the product name “Eventually™” and the tagline “Tracking things until they actually happen.” The name uses a static rainbow. The Cyan Anchor mark sits beside the heading. See UI-014 and UI-015.
- “+ Add widget” sits at the header’s end on a wide screen and stacks full-width on a narrow screen. It opens `/widgets/new`.
- There is no settings control.
- A soft spectrum glow sits behind the content at one edge. It does not animate.
- The widget grid uses a 24px gap. One column below 768px, two columns from 768px, three columns from 1200px.
- Cards use about 20px of padding and a 20px radius. They grow with their content. A typical summary is compact. There is no minimum height that stretches empty space, and essential text is not clipped.

With no widgets, the header remains and a welcome panel explains that widgets track things the person cares about. The action is “Add your first widget”. When widgets exist, including the demos from DATA-007, this empty state is not shown. An empty page does not by itself create widgets.

With widgets, a dashed “Add a widget” tile follows the cards. It matches the card radius and minimum height, and it opens the same `/widgets/new` flow. The type list comes from the registry.

## Shared card

Every card has a 20px radius, a subtle border, a shadow, and a flat dark surface. A light gray gradient does not cover the card. Inside it: a type badge, a colored local SVG icon, the user-entered title, an arrow, a large metric, concise secondary text, and a widget-specific visualization or control.

The summary navigation is one link to the detail page. That link contains no nested links or buttons. A quick action sits outside the link. Focus and hover brighten the border and add a restrained glow. Hover may lift the card by a few pixels. `prefers-reduced-motion: reduce` disables that lift. Essential text and controls are visible without hover.

Accent palettes are violet, cyan, pink, and green. The palette is chosen from the widget id, so a reload does not change it.

## Burndown card

The badge reads “BURNDOWN” beside a trend icon. The summary shows the label “Projected remaining”, the projected remaining amount, estimated days remaining, and the estimated completion date. A sparkline, a compact series legend, and a progress bar with a textual percentage sit with those figures. When an observation exists, the card gives a short recorded-as-of date. Otherwise the card says “No balance recorded”. The full recorded amount and date stay on the detail page.

A USD amount with no fractional part is shown on the card with a dollar sign and grouped dollars, such as “$102,000”. Any other amount keeps its scale, and the detail page always shows the scaled amount with its unit. See UI-016.

The metric and sparkline sit side by side when the card is at least 260px wide, and stack below that.

The sparkline is drawn from the calculation engine:

- A solid line is recorded history: the start, balance observations, and balances after recorded reductions. One recorded point is a point, not an invented line.
- A dashed line is the projection, with a visible start, a visible end, a baseline, and a restrained fill.
- With no observations and no actual reductions, only the dashed projection is drawn.
- The visible legend names the series that are drawn. The accessible name still says which line is recorded history and which is projected.

The progress track is muted. The fill uses a pink-to-violet-to-cyan gradient. The percentage is text outside the bar. The card says “Principal-only estimate”. The detail page keeps the full sentence about interest, escrow, fees, and other balance changes.

Unavailable values use words, not a fake zero:

- No completion date: “No estimate” and “No completion estimate”.
- Target already reached: “Target reached”.
- No observation: “No balance recorded”.
- Data that cannot be read: “This widget could not be displayed.”
- A dashboard list failure uses the shared application error page.

Long titles wrap. Large amounts stay in tabular numerals and wrap inside the card. The card does not replace the detail-page disclosure.

## Other pages

Detail, edit, delete, type selection, and error pages use the same background, text, borders, and focus style so navigation stays coherent. This document does not add fields or actions to those pages.

## Requirement records

### UI-001

- Status: retired
- Verification: automated test
- Scope: delivered
- Replaced-by: UI-015

The homepage header shows "My dashboard" and the subtitle "A little progress, every day."

### UI-002

- Status: active
- Verification: automated test
- Scope: delivered

"+ Add widget" opens /widgets/new. With no widgets, the page explains that widgets track things the person cares about and the action is "Add your first widget". With widgets, a dashed "Add a widget" tile follows the cards and opens the same flow. Demo widgets, when present, are ordinary stored widgets. Seeding is DATA-007 and DATA-008, and an empty page does not by itself create widgets.

### UI-003

- Status: active
- Verification: manual review
- Scope: delivered

Color tokens are the CSS variables in Tokens. Templates use those variables or classes and do not repeat the hex values. Primary and secondary text meet WCAG AA on the page, card, and elevated surfaces. The Add control uses #BE185D, #6D28D9, and #0E7490, and its label stays #F5F7FF.

### UI-004

- Status: active
- Verification: manual review
- Scope: delivered

Content is centered and at most 1440px wide. The grid gap is 24px. There is one column below 768px, two from 768px, and three from 1200px. Cards use about 20px of padding and a 20px radius, grow with their content, and do not stretch from a minimum height or clip essential text. The page has no horizontal scroll at a phone width.

### UI-005

- Status: active
- Verification: manual review
- Scope: delivered

There is no settings control. A soft spectrum glow sits behind the content and does not animate. Hover may lift a card. prefers-reduced-motion: reduce disables that lift. Essential text is visible without hover.

### UI-006

- Status: active
- Verification: automated test
- Scope: delivered

The summary navigation is one link to its detail page and contains no nested links or buttons. A quick action sits outside that link.

### UI-007

- Status: active
- Verification: automated test
- Scope: delivered

A Burndown card shows the BURNDOWN badge, the title, the projected remaining amount and unit, the label "Projected remaining", estimated days remaining, the estimated completion date, a sparkline, and a progress percentage outside the bar.

### UI-008

- Status: active
- Verification: automated test
- Scope: delivered

Unavailable values use words. No completion date shows "No estimate" and "No completion estimate". A reached target shows "Target reached". No observation shows "No balance recorded". Data that cannot be read shows "This widget could not be displayed."

### UI-009

- Status: active
- Verification: automated test
- Scope: delivered

The card accent is violet, cyan, pink, or green, chosen from the widget id, so a reload does not change it.

### UI-010

- Status: active
- Verification: manual review
- Scope: delivered

The typeface is the system sans stack. Headings are bold. Metrics use tabular numerals. No font is loaded from the network.

### UI-011

- Status: active
- Verification: automated test
- Scope: delivered

The sparkline uses a solid line for recorded history and a dashed line for the projection. One recorded point stays one point. The projection shows its start and end. With no observations and no actual reductions, only the dashed projection is drawn. The visible legend names Recorded, Projected, or both. The accessible name still distinguishes the solid history from the dashed projection. The metric and sparkline sit side by side when the card is at least 260px wide, and stack below that.

### UI-012

- Status: active
- Verification: automated test
- Scope: delivered

Long titles wrap. Large amounts stay in tabular numerals and wrap inside the card. The card does not replace a missing value with a fake zero.

### UI-013

- Status: active
- Verification: manual review
- Scope: delivered

Detail, edit, delete, type selection, and error pages use the same background, text, borders, and focus style. This design does not add fields or actions to those pages.

### UI-014

- Status: active
- Verification: automated test
- Scope: delivered

The homepage header shows the supplied Cyan Anchor mark, the solid cyan block and two rainbow blocks, at about 40px and within 36–44px beside the product name. The image keeps its aspect ratio and uses empty alt text because the heading names the product. The shared document head links favicon.svg, favicon.ico, the 16px and 32px PNG fallbacks, apple-touch-icon.png, and site.webmanifest. theme-color is #0B1026, the one literal color in the head because that meta attribute does not use a CSS variable. Brand files are same-origin static assets. The manifest does not make the application available offline.

### UI-015

- Status: active
- Verification: automated test
- Scope: delivered

The product name is Eventually™. The homepage heading shows Eventually in a static gradient of the pink, violet, blue, cyan, green, and yellow tokens, and uses the primary text color when gradient text is unavailable. The heading is about 36–44px on a wide screen. The trademark mark is smaller, raised, and muted. The tagline "Tracking things until they actually happen." is below the name in the secondary text color. On a narrow screen the heading and Add widget wrap onto separate rows and do not overlap. The homepage document title is Eventually™. Every other document title is the page name, then " | Eventually™". The manifest name is Eventually™ and its short name is Eventually. The startup script's ready line uses the product name.

### UI-016

- Status: active
- Verification: automated test
- Scope: delivered

Homepage summaries stay short, and detail pages keep the full explanation. A Burndown card shows "Principal-only estimate". Its detail page shows "Projections include principal reductions only and exclude interest, escrow, fees, and other balance changes." A whole-dollar USD card amount uses a dollar sign and grouped dollars. The detail page shows the scaled amount and the unit. A Streak card shows "Since start · no check-ins". Its detail page says the count is calendar days since the start and is not a daily check-in.

### UI-017

- Status: active
- Verification: automated test
- Scope: delivered

Each summary card shows a same-origin SVG icon for its widget type beside the type badge. The icon is decorative because the badge names the type. The page does not request an icon from another origin.
