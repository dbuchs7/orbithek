# ADR-0306: Comments on pictures and slides, on the whole picture or on one area of it

- **Status:** Accepted
- **Implementation:** Landed
- **Date:** 2026-12-10
- **Deciders:** Project initiators. Request of 2026-12-10 that slides and pictures can be commented on; the anchor, where the comments are shown and the defaults below were proposed with the implementation and are open to the maintainer's decision. It landed with dbuchs7/orbithek#523. Accepted on 2026-12-10 at the requester's request, as recorded. The open questions below were not settled with the acceptance; the requester decides them later.
- **Open question:** whether an area should follow a picture turned by hand (ADR-0231), which today shows it in the turned frame unchanged; whether the presenter's window should also draw areas and mark them, which there competes with the pointer, the zoom and the pan; whether the album's cards should count the open comments of a picture; whether a picture with comments should be copied with them (ADR-0054).
- **Question checked:** 2026-12

## Context and problem statement

Comments are part of their item (ADR-0035).
An inline comment names a passage of the body (ADR-0047), a comment on a whiteboard an element of its drawing (ADR-0171), and a highlight a place in a PDF (ADR-0210).
A picture of the album — a photo, a drawing, a slide of an imported presentation (ADR-0186) or of a slide deck in a text (ADR-0260) — takes no comment of its own.
People reviewing a presentation or a set of pictures want to say something about one slide, or about one detail of it, where the slide is shown, and have it answered and resolved like any comment.

How is a comment anchored to a picture, and where are such comments read and written?

## Decision drivers

- A comment is not an edit: commenting changes neither the picture nor the body, and needs the right to comment, not to change the picture.
- The anchor survives new versions of the picture: a picture edited (ADR-0294) or a drawing saved again (ADR-0055) becomes a new version of its stack (ADR-0103).
- Everything that names what a comment is on is content: sealed and erased with the item (ADR-0026).
- Comments stay type-agnostic (D6): the anchor names a file of an item, never what type the item is.
- Comments on a file of a protected block stay with the file's readers (ADR-0160), and a file with comments stays in its item (ADR-0188), as for PDFs and drawings.
- The persisted format changes only where it must (ADR-0025).

## Considered options

1. **The anchor of a highlight in a PDF, without a page:** `File` names the picture's first version, `Version` the version the comment was made on, and `Rects` at most one area, in fractions of the picture as shown.
2. **A point instead of an area:** the comment names one spot on the picture, drawn as a pin.
3. **An ordinary comment on the item** whose text names the picture.
4. **A comment as data of the picture**, kept with the file as its speaker's notes are (ADR-0176).

## Decision outcome

Chosen option: **1**, because the anchor ADR-0210 added already names a file by its first version and a place on it in fractions; a picture is a PDF of one page without text.
No field is added, so the codec does not change.

### The anchor

- A comment on a picture is a comment whose anchor names `File`, the first version of a picture of the item (JPEG, PNG, GIF or WebP, `item.IsPicture`), and `Version`, one of its versions that is not deleted; the API takes any version and answers the first, as for a PDF.
- `Rects` is empty for a comment on the whole picture, or holds one area, finite, not empty and on the picture.
- It has no page, no colour and no quote, prefix or suffix: the store refuses them, so that a reader tells a comment on a picture from a highlight in a PDF by its page alone.
- Unlike a highlight, a comment on a picture says something: empty text is refused.
- A video and a file of another kind take no such comment.
- Everything else holds as for every comment on a file: who may edit the item comments (ADR-0035); a comment on a picture of a protected block is seen by the block's readers only (`Store.commentsOnHiddenFiles`, ADR-0210); a picture with comments is not moved to another item; replies, resolving, deleting, the comment overview, mentions, notifications and erasure work without new code.

### Where comments are read and written

- **The album's viewer** shows **Comments** beside an opened picture: its threads, open ones first, each with its replies, *Reply*, *Resolve* or *Reopen*, and *Delete* for one's own.
  Whoever may edit the picture's item writes a comment on the whole picture, or chooses *Mark an area* and drags over the picture first.
  The areas of the open threads lie over the picture with their numbers; a click on an area shows its thread, and pointing at a thread marks its area.
  An area is drawn only on the version it was made on, since another version may show another picture; the thread then says that its area was marked on an earlier version.
  A picture of the map, which names no stack, and an entry of a file share take none.
- **The presenter's window** (ADR-0176) shows the comments on the slide below its speaker's notes and takes new ones on the whole slide.
  It draws no areas: a drag there points and pans.
  The slides of a deck in a text (ADR-0260) are files of the text and are commented on there, with the text's rights.
- **The item's page** shows a comment on a picture as *On the picture {name}* with a small picture of the version it was made on and its area; it is a thread like any other, never marked in the body.
  The comment overview shows it as *On a picture*.
- **MCP:** `add_comment` takes the anchor `{file, rects}`; `list_comments` reads such comments.

### Consequences

- **Positive:** slides and pictures are discussed where they are shown, with every capability comments already have, and no change of the persisted format.
- **Positive:** one anchor serves PDFs and pictures; the UI tells them apart by the page.
- **Negative / trade-offs accepted:** an area marked before a picture is turned by hand (ADR-0231), which records an orientation and makes no new version, is drawn in the turned frame unchanged and so in the wrong place.
- **Negative / trade-offs accepted:** an area on an earlier version is not carried over to a newer one; the comment stays and says so.
- **Negative / trade-offs accepted:** a copy of the picture into another item (ADR-0054) does not take its comments along, as a copied drawing or PDF does not.
- **Negative / trade-offs accepted:** a build before this one reads such a comment but its UI shows it as a highlight in a PDF; the data stay intact.
- **Follow-ups / risks to watch:** a count of open comments on the album's cards; areas in the presenter's window; the open questions above.

## Pros and cons of the options

### Option 2: a point

Strongest form: a pin is placed with one click, works on a touch screen without dragging, and is the form many review tools use for screenshots.

- Good: simpler to place; never too large or too small.
- Bad: a remark is often about a region (a chart, a paragraph of a slide), which a point names only roughly; the anchor of ADR-0210 already holds rectangles, and a point would need a new field and codec version.

### Option 3: an ordinary comment

Strongest form: no change at all; people can already write "slide 3" in a comment on the item.

- Bad: the viewer and the presenter's window cannot show the comment beside its picture, nor count or mark it; the reference is prose and breaks when the picture is renamed.

### Option 4: data of the picture

Strongest form: the comment travels with the file, like its speaker's notes, also when the picture is copied.

- Bad: a second store of discussion beside comments, without threads, resolving, mentions, notifications or the overview; the duplication ADR-0035 rejected.

## Links

- extends [ADR-0210](0210-a-pdf-reader-with-highlights-anchored-as-comments.md) (highlights in a PDF), [ADR-0171](0171-comments-on-the-elements-of-a-drawing.md) (comments on elements of a drawing), [ADR-0047](0047-inline-comments-anchored-by-quoted-text.md) and [ADR-0035](0035-comments-are-part-of-their-item.md) (comments)
- relates to [ADR-0054](0054-an-album-of-readable-pictures-inserted-by-copy.md) (album), [ADR-0176](0176-pictures-of-the-album-are-presented-as-slides-with-speakers-notes.md) (presenting), [ADR-0260](0260-a-slide-deck-in-a-text.md) (slide decks), [ADR-0231](0231-pictures-turned-by-hand.md) (turning), [ADR-0103](0103-the-versions-of-a-file-form-one-stack-in-the-album.md) (versions)
