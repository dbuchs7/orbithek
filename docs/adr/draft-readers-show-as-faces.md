# ADR-DRAFT: Readers show as faces too, and a block the editor did not change is no edit

- **Status:** Proposed
- **Implementation:** Partial
- **Date:** 2026-12-10
- **Deciders:** Project initiators (the maintainer asked that people reading a text show as faces with their initials beside those editing it, named on hovering, and reported that the whole text seemed locked so that only one person could edit, notably with inserted content such as a process description, 2026-12-10)

## Context and problem statement

A body is edited in a live session with block locks (ADR-0010).
Readers follow the session as watchers; the page shows the editors as faces beside the bell, and watchers are no participants, so nobody sees who reads (ADR-0115).

Two questions:

1. How does everyone see who reads a text, not only who edits it?
2. Why can only one person edit a text with indented list items — as a pasted process description holds them — while ADR-0010 promises that different blocks are edited in parallel?

The second has a cause found in the browser.
`live.js` decided which blocks to send by comparing each block of the editor, read by `blockFromNode`, with the server's block, put into the same form by a copy of that conversion of its own (`normal`).
The copy had fallen behind the editor: it dropped a list item's level (`indent`, ADR-0271) and a protected block's `secret` (ADR-0088), and read task lists, item views, slide decks, search fields, starmaps and child page lists with depth 1 wrongly — 11 of 24 kinds of block a test now lists.
Every such block therefore counted as changed.
With each edit anywhere, a client sent all of them as `set`, which locks them (ADR-0010): the others saw them held, and, as a batch applies wholly or not at all, a client's next edit was refused as a whole as soon as anyone else held one of them; it then reloaded and read the blocks wrongly again.
In effect one person at a time could edit such a text.

## Decision drivers

- People see who is in a text at a glance, as with editors (ADR-0115).
- Readers take no room from editors and edit nothing (ADR-0115).
- A block nobody changed never takes a lock.
- One conversion between blocks and the editor, so the two cannot drift apart again.

## Considered options

For readers:

1. Watchers are named in the presence, marked `reading`; the page shows them after the editors, ringed apart.
2. A separate count of readers ("3 reading"), without names.
3. Readers stay unseen (ADR-0115 as it stands).

For the comparison:

A. The browser puts the server's block through the editor's own conversion (`nodeFromBlock`, then `blockFromNode`) before comparing, and the server takes a `set` of a block as it already stands for no change: no lock, no refusal.
B. Fix the copy (`normal`) for the kinds it misreads.
C. Compare on the server only.

## Decision outcome

Chosen options: **1** and **A**.

### Readers

- `collab.Participant` gains `Reading`: a principal whose clients in the session all watch.
  A person who edits in one tab and reads in another is named once, as editing.
  `GET /api/items/{ref}/live` names them in `participants` with `reading: true`.
- The page shows those who edit first, ringed in the accent, then those who read, ringed in grey; hovering names them ("… is editing", "… is reading").
- Limits stay as ADR-0115 set them: watchers count apart from editors, and are no participants for locks or commits.
- Who may watch is unchanged: only those who read every protected passage (ADR-0088).
  A reader who does not is not shown either.

### Comparison

- `live.js` keeps for every block the server's block in the form the editor gives it back (`serverForm`), so a block the editor did not change compares equal, whatever its kind.
  The copy of the conversion is gone.
- `Hub.Apply` takes a `set` whose block equals the block's draft for no change: it takes no lock, is refused for none and is sent to nobody.
  This keeps a future difference in serialisation from locking blocks again.

### Consequences

- **Positive:** everyone sees who reads as well as who edits; texts with indented lists, protected blocks and the other kinds misread before are edited in parallel as ADR-0010 intended.
- **Negative / trade-offs accepted:**
  - Each reader's arrival and departure is sent to every client of the session as a presence event.
  - A reader is shown while their page is open, read or not.
- **Follow-ups / risks to watch:** a large table remains one block and one lock (ADR-0010).

## Pros and cons of the options

### Option 2: a count of readers

Strongest form: it shows that a text is read without naming anyone, which some people prefer.

- Good: less to show; no names.
- Bad: the maintainer asked for faces with names; readers already see the names of editors, and everyone in the session may read the same text.

### Option 3: readers stay unseen

Strongest form: ADR-0115 decided it, and reading leaves no trace in the product otherwise.

- Good: nothing changes.
- Bad: not what was asked; editors do not know who follows their changes.

### Option B: fix the copy

Strongest form: the smallest change, and `normal` was written to avoid building editor nodes for every block received.

- Good: a few lines.
- Bad: the copy fell behind once and would again with the next kind or attribute; building a node per received block costs little next to rendering it.

### Option C: compare on the server only

Strongest form: one place decides what is a change, for every client, agents included.

- Good: also covers clients other than the browser.
- Bad: the browser would still send every misread block and keep holding the ones it locked itself; kept as a second line behind A, not instead of it.

## Links

- amends [ADR-0115](0115-who-edits-shows-as-faces-and-readers-follow-the-text.md) (readers are no participants)
- relates to [ADR-0010](0010-real-time-collaboration-with-block-locks.md) (block locks), [ADR-0271](0271-list-items-are-indented.md) (list levels), [ADR-0088](0088-protected-passages-of-a-body.md) (protected passages)
