# ADR-0288: A view reached by a link starts at its top; Back and Forward return to where it was left

- **Status:** Accepted
- **Implementation:** Landed
- **Date:** 2026-11-30
- **Deciders:** Requested on 2026-11-30 by a contributor, after a picture of the manual showed an item 191 px down, without its title and the buttons above its text, because the picture taken before it had scrolled the start page. Accepted on 2026-11-30 at their request, with option 4 as recorded; it landed with dbuchs7/orbithek#491. The open questions below were not settled with the acceptance.
- **Open question:** whether a parameter of an address should ever start its view at the top (none is known to need it); whether the places of scrolling areas inside a view — the page tree, a board's columns — should be kept as well; whether browsers without the Navigation API should keep the place of an entry whose address a view replaces.
- **Question checked:** 2026-11

## Context and problem statement

The web UI is one document that draws a view for each address and routes by the address's fragment (`#/item/KEY`, `#/space/…`, `#/planning`; ADR-0009, ADR-0031).
A change of the fragment within one document does not reset the window's scroll position in a browser, and `route()` in `assets/app.js` never touched it.
So a view reached from a scrolled one started as far down as the other was left: a person who scrolls down the start page or a list and opens an item sees the item without its title and its buttons, and the manual's pictures showed the same (ADR-0253).

The opposite has to hold for a view drawn again in place.
`route()` draws the same address again after a change on the page — a label added, a comment sent — and several views keep their own state as parameters of their address: `?edit`, the item beside (`?beside=`), the layout and grouping of a label's items, the filters of the planning.
A person who scrolled to a comment and adds a label, or opens an item beside the one they read, must not be thrown to the top.

And Back and Forward should return a person to where they were, as they do between pages of a site.

The question is which draws go to the top, which go back to an earlier place, and which leave the place alone — and how the UI tells them apart.

## Decision drivers

- A view a person goes to shows its beginning: its heading and the buttons beside it.
- A view drawn again in place stays where the person is.
- Back and Forward return to where the person was, as far as the view's content allows.
- No rule per view to maintain: a new view behaves correctly without code of its own.
- No setting, no server change, no dependency (ADR-0031).

## Considered options

1. **Leave the place alone**, as before
2. **The top on every draw**
3. **The browser's own restoring**, with the top on a new address
4. **The top on a new path, the place back on Back and Forward, the place kept at the same path**, the history entry named by the Navigation API's key or a mark in the entry's state

## Decision outcome

Chosen option: **4, "the top on a new path, the place back on Back and Forward, the place kept at the same path"**, because it is the only option that satisfies all three cases and needs nothing of the views.

- The **path** of an address is its fragment without parameters: `#/item/TEAM-1?edit` has the path `/item/TEAM-1`.
- A view is drawn in one of three ways (`arrival` in `assets/scrollplace.js`):
  - **keep** — the same address drawn again, an address replaced in the same history entry, or a new entry at the same path (a parameter changed): the place is left alone;
  - **restore** — a history entry left before, reached with Back or Forward or after a reload: the window goes back to where the entry was left, once the view is drawn;
  - **top** — a new entry at another path: the window goes to the top before the view is drawn, so that a view which scrolls to something of its own (a comment, a section of the manual) still does so.
- A history entry is named by `navigation.currentEntry.key` where the browser offers the Navigation API; the key stays when a view replaces its address (`history.replaceState`).
  Elsewhere the UI writes a mark of its own into the entry's state.
- Where an entry was left is noted when the next view is drawn, kept for the newest 100 entries, and written to the tab's session storage when the page is hidden, so that a reload and a return from another site find it.
- The browser's own restoring is switched off (`history.scrollRestoration = "manual"`): it would scroll at the moment of Back, before the view is drawn.
- A view whose content arrives after it is drawn is shorter than it was; the place is tried again for up to a second, and given up when the person scrolls or another view is drawn.

### Consequences

- **Positive:** an item opened from a long list shows its title and buttons; Back returns to the row it was opened from; editing, the item beside and live updates leave the page where it is. The manual's pictures need no scrolling of their own between views.
- **Negative / trade-offs accepted:** a parameter that should open a view anew keeps the place instead; no such parameter is known. Scrolling areas inside a view are not kept. In a browser without the Navigation API, an entry whose address a view replaced with a state of its own (calendar, label map, PDF reader, connection to an engine) loses its mark and starts at the top on Back. The browser no longer restores the place of a page reloaded before this tab noted it.
- **Follow-ups / risks to watch:** the open questions above. A view that must start at the top when its parameters change changes its path instead, or this record is revisited.

### Implementation

`assets/scrollplace.js`: `pathOf`, `arrival` and `places`, tested without a browser in `internal/web/jstest/scrollplace.test.mjs`.
`assets/app.js`: `route()` decides before it draws and restores after; `entryKey` names the entry; `returnTo` tries the place again while the view grows; the places are kept in session storage under `ot-places`.
The browser smoke test scrolls the start page down in a low window, opens an item and holds it to start at the top, holds Back to return to the place and Forward to the item's top, and holds opening and closing the item beside to keep the place.

## Pros and cons of the options

### Leave the place alone

Strongest form: nothing to build or maintain; a view drawn again in place, the most frequent draw, already behaves correctly; the browser's behaviour for fragments is what it is everywhere.

- Good: no code; no risk of a jump where none is wanted.
- Bad: a view reached by a link starts somewhere in its middle, which is the complaint; Back returns to the offset of whatever was shown last.

### The top on every draw

Strongest form: one line in `route()`; every view shows its beginning, and the manual's pictures are always taken from the top.

- Good: simple and predictable.
- Bad: every change on a page — a label, a comment, a field — and every live update throws the person to the top; `?edit` and the item beside do too; Back loses the place.

### The browser's own restoring, with the top on a new address

Strongest form: the browser already notes the place of every history entry and puts it back on Back and Forward; only the case of a new address needs code, and that code could tell a new address by the `popstate` event.

- Good: little code; the browser's bookkeeping, including across reloads.
- Bad: the browser restores at the moment of Back, while the previous view is still shown and before the new one is drawn, so the place is cut to the old view's length or applied to the wrong content. A fragment navigation fires `popstate` and then `hashchange`, as Back does — tested in Chromium; other browsers were not tested — so the events do not tell them apart. And a new entry at the same path (`?edit`) would still need a rule of its own.

### The top on a new path, the place back on Back and Forward, the place kept at the same path

Strongest form: each of the three cases gets its own rule, decided from what the UI knows — the address drawn before, the history entry and whether it was left before — and applied when the view is drawn, not before.

- Good: all three cases behave as people expect; no view needs code of its own; works with the views that replace their address.
- Bad: about sixty lines in the shell and a module; a heuristic — the path — decides what a new view is; browsers without the Navigation API depend on the entry's state, which some views overwrite.

## Links

- relates to ADR-0009 and ADR-0031 (the web UI and its routing by fragment)
- relates to ADR-0253 (the manual's pictures, which showed the defect)
- relates to ADR-0249 (addresses sent on without a step in the history)
