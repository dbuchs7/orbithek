# ADR-0304: References to content in direct messages

- **Status:** Accepted
- **Implementation:** Landed
- **Date:** 2026-12-10
- **Deciders:** Project initiators (the requester asked to refer to pages, tasks, albums, whiteboards and pictures in conversations by searching the installation from a paperclip beside the field, without copying a link, 2026-12-10); it landed with dbuchs7/orbithek#519. Accepted on 2026-12-10 at their request, as recorded. The open questions below were not settled with the acceptance; the requester decides them later.
- **Open question:** Should a reference in a message count as a reference for deletion protection (D8), the context column and the starmap, as a mention in a body does? Should search results and the inspection show a reference by what it names instead of its text?
- **Question checked:** 2026-12

## Context and problem statement

Direct messages (ADR-0302) are plain text.
People talk about pages, tasks, album folders, pictures and whiteboards, and today they copy an address out of another tab and paste it into the message.
An address names an item by its key, which changes when the item moves to another room, and names nothing of a picture but the file's download address.
The people of a conversation do not all read the same items: what the writer may read, another participant may not.

How does a message refer to content of the installation, how is the reference chosen, and what does each reader see of it?

## Decision drivers

- Internal references name IDs, never keys (D2).
- Nothing a reader receives reveals an item that reader may not read, not even its title (D10).
- Messages stay plain text, shown as text (ADR-0014); the persisted format does not change.
- Choosing what to refer to needs no address and no knowledge of keys.
- No new route where the routes every view uses already answer.

## Considered options

1. **A reference of IDs in the text, resolved by each reader's browser**, chosen by a search behind a paperclip.
2. **A link with the title as the writer saw it**, such as `[Plan](#/item/DOC-1)`.
3. **References as a structured part of a message**, a list of references beside the text in the comment event.

## Decision outcome

Chosen option: **1**, because it keeps the message plain text and the event format unchanged, names only IDs, and lets the server decide for every reader what that reader sees of what is named.

### The reference

- `[[item:<id>]]` refers to an item: a page, a task or any other item, an album's folder included.
- `[[file:<item>/<file>]]` refers to a file of an item: a picture, or a drawing, which opens as a whiteboard (ADR-0169).
  A drawing is named by its first version, as its whiteboard is; a picture by the version chosen.
- An ID is 1 to 64 letters, digits, `-` or `_`; anything else, an item reference naming a file, or a file reference naming none, stays text.
- The reference is part of the message's text: sealed with it (ADR-0026), counted in its 4000 characters, changed and deleted with it.

### What a reader sees

- Each reader's browser reads every item a message names through `GET /api/items/{ref}`, and for a file the item's list of files through `GET /api/items/{ref}/attachments`, once while the conversation is open.
- An item shows as its type and title and opens its page; an album's folder (type `folder`) opens in the album; a picture shows its thumbnail and opens the file; a drawing opens its whiteboard.
- What the reader may not read, a protected file included (ADR-0160), and what is gone show alike as *not available*, without a name (D10).
- The server learns nothing new: it answers these routes as it answers them for every view.

### Choosing a reference

- A paperclip beside the field to write in, and beside the field that changes one's own message, opens **Refer to content**, which searches as one types:
  pages and tasks through `GET /api/search` (conversations and their days left out), albums through the same search narrowed to the type `folder`, pictures and whiteboards through `GET /api/album` with `kind=image` and `kind=drawing`.
- What is chosen is written where the caret stands, set apart by spaces; the references of a draft stand below the field by what they name, each to take out again.

### Consequences

- **Positive:** no server change, no new route, no codec version; a reference survives a move of its item to another room; a participant who may not read what is named learns neither its title nor that it exists; the text stays readable as text, where it is shown raw.
- **Negative / trade-offs accepted:**
  - A message names IDs that a participant without access sees as *not available* only; the writer is not warned that someone cannot read it.
  - A reference is not a relation: it does not keep its item from being trashed (D8), and does not appear in the context column, the starmap or the impact view. A message is no document body (D4), and a conversation is read by its participants alone, so counting it would let a private message decide what others may delete.
  - Search snippets and the inspection (ADR-0302) show the reference's text, not what it names.
  - Each reader's browser makes one or two requests per item named, once per open conversation; a conversation day with many references costs as many requests.
  - Videos are not offered; a reference to one written by hand shows as a file without a thumbnail.
- **Follow-ups / risks to watch:** a route that resolves several references at once, should days with many references show slowly; references in comments of items outside conversations, which share the comment model (ADR-0035).

## Pros and cons of the options

### Option 1: a reference of IDs in the text, resolved by each reader

Strongest form: the permission check already runs on every read; making every reader read what is named puts it exactly where it belongs, at no cost to the model.

- Good: D2 and D10 hold without new code on the server.
- Good: nothing in the persisted format changes.
- Bad: the raw text shows where the UI does not resolve it (search snippets, inspection).

### Option 2: a link with the title as the writer saw it

Strongest form: it reads well everywhere, also where nothing resolves it, and is what people already do by hand.

- Good: no resolving in the browser; readable in every view and export.
- Bad: the title is the writer's view, shown to participants who may not read the item, against the spirit of D10, and it goes stale when the title changes.
- Bad: it names the key, which changes with a move (D2).

### Option 3: references as a structured part of a message

Strongest form: a list of IDs beside the text is unambiguous, cannot be forged by typing, and lets the server derive relations from it later.

- Good: precise; the server could check that the writer may read what is named.
- Bad: a new field in the comment event, a codec version and a migration of the comment model for every item, for a gain the text form gives at once.
- Bad: the place of the reference within the sentence is lost, or needs offsets kept in step with every edit.

## Links

- relates to ADR-0302 (direct messages)
- relates to ADR-0014 (no markup from strings), ADR-0035 (comments)
- relates to ADR-0022 (permission model), ADR-0160 (protected blocks and their files)
- relates to ADR-0053 (drawings), ADR-0169 (whiteboards), ADR-0054 (the album)
