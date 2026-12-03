# ADR-0271: List items are indented: a list holds lists

- **Status:** Accepted
- **Implementation:** Partial
- **Date:** 2026-11-29
- **Deciders:** Project initiators. Request of 2026-11-29, from the review of release v0.21.6, which listed nested lists among the larger gaps; ADR-0032 names them as a follow-up that needs a change of the model. Accepted by the maintainer on 2026-11-29.
- **Open question:** whether a paragraph, a picture or a table should stand inside a list item — a further block of an item is a block of the first level today; whether a numbered list should begin at a number other than 1 (ADR-0133); and whether the reading view should fold the items below one.
- **Question checked:** 2026-11

## Context and problem statement

A body is a row of blocks (ADR-0001, ADR-0032). A list is the blocks of the kinds `bullet`, `ordered` and `task` that follow one another; there is no list object, and an item has no place in a hierarchy. A list inside a list cannot be written. Markdown that is pasted or imported, and pages imported from another wiki, lose the levels of their lists: every item lands on one level (ADR-0133, ADR-0138, ADR-0211).

An outline — steps with sub-steps, an agenda with points — is among the most common shapes of a text in a wiki. ADR-0032 and ADR-0138 both note that it needs a change of the model, not only of the editor.

The question: how does the model hold a list inside a list, so that the editor, live sessions with block locks (ADR-0010), the history, the protection of passages, and every import and export keep working on a row of blocks?

## Decision drivers

- The body stays a row of blocks: block locks, block IDs, the diff of versions, protected blocks and every reader of bodies work on it (ADR-0010, ADR-0043, ADR-0160).
- D4: nothing queryable hides in the structure; a level is a plain attribute of a block.
- Old bodies read unchanged; a body without levels is written as before.
- Imports must keep the levels they find; exports must write lists inside lists as each format knows them.
- The keyboard is how an outline is written: Tab and Shift+Tab.

## Considered options

1. A level on each list item: the block field `Indent`.
2. A list block that holds blocks: the body becomes a tree.
3. A level kept as leading whitespace in the item's text.

## Decision outcome

Chosen option: **1, a level on each list item**, because the body stays a row of blocks and every part of the system that walks it goes on working, while an outline needs no more than "how far in does this item stand".

- **The model.** `Block.Indent`, 0 to `MaxListIndent` (5), on the kinds `bullet`, `ordered` and `task` only; other blocks have none. An item belongs to the nearest item before it of a lower level, as an outline does. The server checks the bound and the kind, not the shape: an item may stand two levels below the one before it. Codec version 76; `indent` in the API and for agents (MCP).
- **Numbering.** A numbered item counts on with the numbered item before it on its level while only deeper items stand between them. An item of a higher level, an item of the same level that is not numbered, or a block that is no list item begins the count anew. The editor and the reading view count with CSS counters by level; the exports follow the same rule.
- **The editor.** Tab moves the items the selection touches a level down, Shift+Tab a level up, and so do two buttons beside the list buttons. An item moves at most one level below the block before the items moved, so what is written by hand always has an item to belong to. In a list, Tab never leaves the text. Enter keeps the level; Enter on an empty item moves it up a level and, on the first level, ends the list. Changing an item's kind keeps its level. Bullets change their sign by level.
- **In.** Markdown pasted or inserted in the browser, Markdown read from Git repositories and from folders of notes, and pages imported from another wiki keep the levels of their lists, as deep as the model holds; deeper items stay on the deepest level. Inside a quote or a panel an item stays text with its marker, as before. A list pasted as HTML takes the levels it had.
- **Out.** The printed page (PDF) writes lists inside lists; Markdown indents four spaces a level, which stands below a bullet and below a number; Word uses the levels of its numbering, one numbering for each numbered list. A level with no item of its own is written as an item without a sign.
- **The diff** of two versions shows an item's level, so moving it is seen as a change.

### Consequences

- **Positive:** outlines can be written and survive import and export; nothing that walks a body had to learn a tree; old bodies and old clients' bodies are valid as they are.
- **Negative / trade-offs accepted:** an item holds one line of text; a paragraph or a picture "inside" an item is not expressed. The shape is not enforced by the server, so an agent may write an item with no parent on the level above; it renders, with a skipped level. Six levels are the limit.
- **Follow-ups / risks to watch:** moving a whole item with the items below it (drag, or a key) is not offered; the items are chosen and moved together. The count of numbered items is computed in four places (CSS, HTML, Markdown, Word) by the same rule; a test in each holds it.

## Pros and cons of the options

### Option 1: a level on each item

Strongest form: what an outline needs is depth, and depth is one small number; every existing mechanism that addresses blocks by their place in a row stays as it is.

- Good: smallest change that carries the meaning; backwards compatible; block locks and protections untouched.
- Bad: containment is implied, not stated; only text lives in an item.

### Option 2: a list block that holds blocks

Strongest form: it is how HTML, Markdown's syntax tree and most editors model lists; an item can hold paragraphs, pictures and tables, and the structure can never be malformed.

- Good: richest; no implied structure.
- Bad: the body becomes a tree. Block locks, block IDs, the positions of marks and comments, the diff, protected blocks, the codec and every import and export address a block by its place in a row; all of them would change, and old bodies would need a migration. Far more than the request asks for.

### Option 3: leading whitespace in the text

Strongest form: no change of the model or the codec at all; Markdown does exactly this.

- Good: nothing to migrate.
- Bad: it is shadow structure inside text, which D4 excludes: search, marks' offsets and every reader of the text would see the spaces, and nothing could validate them.

## Links

- follows up ADR-0032; changes what ADR-0133, ADR-0138 and ADR-0211 say of nested lists (they flatten them): the levels are now kept
- relates to ADR-0001, ADR-0010, ADR-0025, ADR-0043
