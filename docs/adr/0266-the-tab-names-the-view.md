# ADR-0266: The browser's tab names the view and the instance

- **Status:** Accepted
- **Implementation:** Partial
- **Date:** 2026-11-28
- **Deciders:** Project initiators. Request of 2026-11-28, from a review of release v0.21.6: several tabs of one instance all carry the same name. The maintainer chose the form "view – instance" on 2026-11-28. Accepted by the maintainer on 2026-11-29.
- **Open question:** whether a view without a heading of its own (the login, a full-screen presentation) should be named by a word of the catalogue rather than by the instance alone; and whether the title should follow a title that is being edited before it is saved.
- **Question checked:** 2026-11

## Context and problem statement

ADR-0097 decides that the browser's tab is named after the instance, with the name the administration gives the design, so that tabs of several instances are told apart. The title is that name and nothing else.

Someone who works in one instance has several of its tabs open: a page, the planning, a whiteboard. All of them read the same. The tab bar, the browser's history, a bookmark and the window list of the operating system name the instance and say nothing of what is in the tab.

ADR-0097 solved the case of several instances and did not consider several tabs of one. Its decision is accepted and is not edited; this record adds to it.

## Decision drivers

- Tabs of several instances stay told apart (ADR-0097).
- Tabs of one instance are told apart.
- No new setting, and no text of its own per view to maintain: a view already says what it is.
- The title holds nothing the page does not show: what a reader may not read is not there (D10).

## Considered options

1. **The instance alone**, as ADR-0097 has it
2. **"View – instance"**: the view's heading, then the instance's name
3. **"Instance · view"**: the instance's name first
4. **A title of its own per view**, from the catalogue

## Decision outcome

Chosen option: **"View – instance"**, because a tab is narrow and shows the beginning of its title: what differs between the tabs of one instance has to stand first, and the instance's name still ends every title, where the history and the window list show it.

- The title is the text of the view's first heading (`h1`), a dash, and the instance's name: `Runbook – ACME`, `Planning – ACME`.
- Only the heading's words count, not the help link, a button or an icon beside them; white space is folded and the heading is cut at 120 characters.
- A view without a heading, or one whose heading is the instance's name, is named by the instance alone — as before.
- The title is set after every view is drawn, and when the design is loaded again.
- The server still writes the instance's name alone into the page it serves (ADR-0097), so the tab shows it before the view is drawn.

### Consequences

- **Positive:** tabs, history entries and bookmarks of one instance say what they hold; several instances stay told apart.
- **Negative / trade-offs accepted:** an item's title stands in the browser's history and in the window list, where others who see the screen may read it — as it stands on the page itself. A heading that is long pushes the instance's name out of sight in a narrow tab.
- **Follow-ups / risks to watch:** the open question above.

### Implementation

`assets/app.js`: `retitle()` reads the heading and sets the title; `route()` calls it after each draw, `applyBranding` when the design is read. The browser smoke test holds the title of the administration to end with the instance's name and a page's title to begin with the page's.

## Pros and cons of the options

### The instance alone

Strongest form: the simplest rule, already decided and tested; nothing of the content ever reaches the browser's history.

- Good: nothing to maintain; no content outside the page.
- Bad: every tab of an instance reads the same, which is the complaint.

### "View – instance"

Strongest form: what tells tabs apart stands where a narrow tab shows it, and the instance is still named in every title.

- Good: solves the complaint without a setting or a text per view; follows what the view already says.
- Bad: content in the history and the window list; views without a heading stay as they were.

### "Instance · view"

Strongest form: closest to ADR-0097 — the instance stays the first word, as it was.

- Good: several instances are told apart at the first glance.
- Bad: a narrow tab shows the instance's name and cuts the view off, so tabs of one instance still read the same.

### A title of its own per view

Strongest form: every view, with or without a heading, gets a considered name.

- Good: covers the login and full-screen views.
- Bad: a text per view in every language to write and keep in step with the headings, for what the heading already says.

## Links

- adds to [ADR-0097](0097-videos-in-the-text-the-instance-in-the-tab-done-beside-the-text.md) (the tab's title); relates to ADR-0052 (the design's name), ADR-0017 (the headings come from the catalogue).
