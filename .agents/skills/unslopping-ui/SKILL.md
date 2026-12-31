---
name: unslopping-ui
description: "Removes the tells of AI-generated UI (gradients, eyebrow pills, sparkles, emoji icons, badge clutter, marketing copy, nested modals, misalignment) using 40 concrete rules. Use when building, restyling, or reviewing a screen, page, component, or its copy, or when a UI looks generic, cluttered, or AI-made, e.g. \"unslop this\", \"clean up this page\", \"make it look professional\". Not for backend work or non-UI prose."
---

# Unslopping UI

Forty rules from the four-part series "How to unslop your UI" by @gkurttech. Most of them delete something. When unsure whether an element earns its place, remove it and check whether the screen still does its job.

## How to apply

1. Look at the rendered screen in its real states: loaded, loading, empty, error, and hover. Open its sibling screens too, because consistency problems do not show on one screen.
2. Go through every group below and fix what breaks a rule. When building something new, follow the rules from the start.
3. Critique the result, then delete more. Do this as a separate pass after the screen already looks finished. In the source example, a bookings page loses its greeting, stat cards, filter tabs, and "Booked 3 days ago" lines, and keeps names, cabins, dates, and "Add booking".
4. Render it again and compare with the first capture.

Limits:

- The product's design system and explicit user requests win over these rules. Name the conflict instead of silently overriding either.
- On an existing product, delete decoration and redundant text freely. Ask before removing something people can use, such as a filter, a setting, or a metric.
- When asked only for a review, report each finding as location, rule, and fix, and change nothing.

## Delete decoration

- **No glows or gradients.** Use flat fills and solid text on cards, headings, and buttons.
- **No colored left borders** on cards or list rows.
- **No grid backgrounds** behind content. Leave the background plain.
- **No eyebrow labels.** Remove the small pill or uppercase line above a heading, such as "POTTERY, REIMAGINED".
- **No sparkles icon**, including on AI features. "Summarize" needs no icon.
- **No emoji as icons.** Use one icon set with one stroke weight and color.
- **No arrows on buttons.** "Book now", not "Book now →". Two marks stay: the chevron on a row that opens something, and ↗ on a link that leaves the site. Style that external link as a link, not a button.
- **No fake live dots.** Show a dot only on something live right now, such as the one call in progress, never on scheduled items or as a page ornament.
- **Fewer borders.** Do not box a value inside a row inside a section inside a card. Group with spacing and headings.
- **Color only for meaning.** Keep icons, metadata, and ordinary statuses neutral, and spend color on what needs attention, such as "Water today" in red.
- **Badges are for exceptions.** Badge "Delayed"; leave "On time" and "Delivered" without a badge.
- **Number only real steps.** Number "Pick a date, pack your boxes, we carry them". Do not put 01, 02, 03 on a list of benefits.
- **Do not fade everything in.** Content is already visible when the user scrolls to it, with no scroll-triggered or staggered reveal.
- **Do not draw photos.** Use real photographs where a photo belongs, not CSS or SVG landscapes. If you have none, ask for them or leave a plain neutral placeholder, and say so.

## Write plain copy

- **Name the thing.** "Storage", not "Room to breathe". "Files", not "Your files, finally free".
- **Delete extra text.** Remove descriptions that repeat the label, the control, or the button, such as "Choose the account you would like to export from" under "Account".
- **Delete AI words.** Cut seamlessly, effortless, unlock, supercharge, elevate, game-changing, cutting-edge, and their relatives. "Supercharge your time off" becomes "Time off".
- **Use words customers know.** "Charger: Unplugged", not "Umbilical cable: DISCONNECTED". "Send home", not "Initiate retrieval". Turn internal IDs into names and raw values into meaning: "5 minutes left", not "04:58".
- **Buttons name the action.** "Send invite", "Create term", "Archive class", not "Submit", "OK", "Confirm".
- **Say what went wrong.** State the cause, mark the field responsible, and make the button the fix: "Your card expired in November. Pay with another card." with "Change card", not "Oops! Something went wrong" with "Try again".
- **Avoid unusual characters.** Remove ¶ and §, and rewrite sentences that use em dashes, ellipses, or quotation marks around UI names. "We do, both ways", not "We do — both ways".
- **Do not invent numbers.** Remove "10,000+ happy customers", "99.9% uptime", and "10x faster" unless the user supplied the figure. Show the product instead, such as sample rows of what it displays.

## Make everything consistent

- **Make it feel like one app.** Titles, row spacing, dividers, time format, capitalization, and button position, size, and radius match across screens.
- **Reuse components.** One kind of choice gets one control. Four on/off settings are four switches, not a switch, a checkbox, a Yes/No dropdown, and a segmented control.
- **Write dates and numbers one way.** Pick one format, such as "Jan 5, 2027" and "$1,400.00", and put it in one shared formatter.
- **Use fewer font sizes.** The source example goes from seven sizes to three: title, primary text, secondary text. Use weight and color for the rest of the hierarchy.
- **Keep every page the same width.** Switching tabs or pages must not move the content's left and right edges.
- **Align everything exactly.** Titles, labels, inputs, and buttons share one left edge, and fields share one width and height. Measure bounding boxes when an edge looks off.
- **Line up numbers.** Right-align numeric columns, use `font-variant-numeric: tabular-nums`, and keep the same number of decimals.
- **Match nested corners.** Inner radius equals outer radius minus the gap between them, and siblings such as two adjacent buttons share one radius.

## Get the behavior right

- **One primary button** per view. Give the main action the solid style and more width, and make the others secondary: "Send invoice" is solid; "Download", "Duplicate", and "Edit" are quiet.
- **Make the full row clickable** instead of a small "View" link at its end. Use a real link or button so the keyboard works too.
- **Highlight rows on hover** when they are clickable, with a subtle background across the whole row.
- **Never nest modals.** Do the second task inside the first dialog. To add guests, use an inline autocomplete with chips instead of opening "Add guests", then "Create group", then "Discard?".
- **No toast for the obvious.** A switch that moved already confirms the change. Keep messages for failures and for results the user cannot see.
- **No layout shift.** Reserve the space of images and async content before they load, so a button never moves under the pointer.
- **Use one skeleton.** Show one loading state from start to finish, shaped like the final content: for a message list, an avatar circle, two lines, and a time. Never show the empty state, such as "No messages yet", before loading has finished.
- **Fix the scrollbar.** Replace a chunky default scrollbar inside the UI with a thin one on a transparent track, and make sure content does not shift sideways when it appears.
- **Study real apps.** Before laying out a common screen, such as checkout, settings, or an inbox, check how several established products arrange it and follow what they share. Checkouts, for example, put the total directly above "Place order".
