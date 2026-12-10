# ADR-0284: Every view works by touch, on a phone and on a tablet

- **Status:** Accepted
- **Implementation:** Partial
- **Date:** 2026-11-29
- **Deciders:** Project initiators. Asked on 2026-11-29, the maintainer wanted every view to work well on mobile devices and tablets. Accepted on 2026-12-10 at the requester's request, together with every other record still proposed then. The open questions below were not settled with the acceptance.
- **Open question:** whether the calendar should open in its agenda on a narrow screen when the address names no view; whether a month's entries and the starmap's stars, which stay smaller than 44 pixels, need a view of their own for a finger; and whether a real device shows what an emulated one does not.
- **Question checked:** 2026-11

## Context and problem statement

The interface was laid out for narrow screens early (ADR-0116), and a test holds that no view is wider than a phone. Measured on 2026-11-29 at 390, 820 and 1024 pixels with a touch screen, three things were still wrong. The form that puts an item on a kanban was wider than a phone, and the album's export menu left a tablet's screen. Every field had text smaller than 16 pixels, at which a phone's browser zooms into the page when the field takes the focus and does not zoom back. And much of what is pressed was small: 40 pixels for a button, 30 in the editor's bar, 24 for a segment, 20 for the toggle of the page tree.

The question: what makes every view usable with a finger, without changing it for a mouse?

## Decision drivers

- Nothing changes for a pointer on a wide screen: the dense layout is wanted there.
- One rule that new views inherit, not a patch per view.
- A test holds it, so it does not wear off.

## Considered options

1. Larger targets and text for everyone.
2. Rules for a coarse pointer (`@media (pointer: coarse)`) and for a narrow screen, in the one stylesheet.
3. A layout of its own for phones, chosen by the server or by script.

## Decision outcome

Chosen option: **2, rules for a coarse pointer and a narrow screen**, because the kind of pointer, not the width of the screen, says whether a finger presses, and a tablet on its side is as wide as a small laptop.

- With a coarse pointer, a button, a field, a tab, a segment, a link of the second bar and a row of the page tree are at least 44 pixels high (WCAG 2.5.5). Small round buttons keep their look and take presses from an area widened around them.
- With a coarse pointer, a field's text is 16 pixels.
- On a narrow screen, the form above a kanban wraps, a kanban's columns stop at their edge when swiped, and a menu is never wider than the screen. On a tablet the album's export menu opens to the left.
- Where the browser tells the visible height (`dvh`), dialogs are measured by it, so they fit between a phone browser's bars.
- A comment's actions stand close below its text; an empty list of replies takes no room.
- The end-to-end test measures the main views on a phone and on a tablet, upright and on its side: none is wider than the screen, nothing pressed is lower than 44 pixels, and no field has text below 16 pixels.

ADR-0116 stays as it is; this record adds to it.

### Consequences

- Good: a phone no longer zooms into a form, and controls are hit at the first try.
- Good: the rule is general, so a new button is large enough without anyone thinking of it.
- Bad: with a finger, views are longer; fewer rows fit on a screen.
- Bad: a laptop with a touch screen whose first pointer is a mouse is treated as a mouse; a tablet with a mouse attached may be too. The browser decides which pointer is the first.
- Neutral: checked in an emulated browser, not on a device.

## Pros and cons of the options

### 1. Larger for everyone

Its strongest form: one layout, no difference to test, and a mouse profits from larger targets too.

- Good: simple.
- Bad: it gives up the density that tables, boards and the editor's bar need on a desk.

### 2. Rules by pointer and width

- Good: each device gets what it needs from the same pages.
- Bad: two appearances to keep in view; rules that name an element closely must be raised one by one.

### 3. A layout of its own

Its strongest form: a phone could get views made for it, an agenda instead of a month, cards instead of tables.

- Good: the best result per view.
- Bad: every view twice, in a buildless interface with no components to share; it is the largest change for a gain most views do not need.
