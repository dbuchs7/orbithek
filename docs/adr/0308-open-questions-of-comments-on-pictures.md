# ADR-0308: Areas of comments on pictures follow a turn by hand, show in the presenter's window and are counted on the album's cards; copies leave comments behind

- **Status:** Proposed
- **Implementation:** Partial
- **Date:** 2026-12-10
- **Deciders:** Project initiators. Request of 2026-12-10 to record a decision on the open questions of ADR-0306; the choices below are proposals and open to the requester's decision, question by question.
- **Open question:** what counting the open comments of every picture in `GET /api/album` costs on a large album, which was not measured; whether a picture turned by hand before this record lands, with comments whose areas were marked in the turned frame, needs those areas converted once.
- **Question checked:** 2026-12

## Context and problem statement

ADR-0306 lets people comment on a picture of the album, on the whole picture or on one area of it.
The anchor names the picture's first version, the version the comment was made on and at most one area, in fractions of the picture as shown.
ADR-0306 left four questions open:

1. A picture turned by hand (ADR-0231) records an orientation and makes no new version.
   An area marked before the turn is drawn in the turned frame unchanged, so in the wrong place.
   Should the area follow the turn?
2. The presenter's window (ADR-0176) shows the comments on a slide but draws no areas, since a drag there points and pans.
   Should it show areas, and should areas be marked there?
3. The album's cards show no sign of comments.
   Should a card count the open comments of its picture?
4. Inserting a picture into another item copies it (ADR-0054), without its comments.
   Should a copy take its comments along?

## Decision drivers

- A comment is the words of the person who wrote it, addressed to the readers of its item (ADR-0035); a change of the picture does not rewrite them.
- `applyToState` is deterministic: a turn records the photo data as they are afterwards (`AttachmentTurned`) and must not depend on the comments of the item.
- The persisted format changes only where it must (ADR-0025).
- Comments on a file of a protected block stay with the block's readers (ADR-0160, ADR-0210); every count or copy has to honour that.
- The presenter's window serves the person presenting: pointer, zoom and pan come first.
- The album lists pictures of every readable item in pages; what each card shows must not make a page noticeably slower.

## Considered options

### 1. An area and a turn by hand

1. **Keep the area in the frame of the file's own orientation:** the browser converts an area drawn on the picture as shown into the frame the picture had before any turn by hand, and back when it draws it, using the quarter turns between the orientation the file tells and the one set by hand (`Orientation`, `OrientationManual`).
2. **Rewrite the anchors when the picture is turned**, in the same batch, as the faces found on it are (`AttachmentFacesSet`, ADR-0231).
3. **Record the orientation an area was marked in** with the anchor, in a new field.
4. **Leave it as it is**, as ADR-0306 accepted.

### 2. Areas in the presenter's window

1. **Show the areas of the open threads on request, without marking:** a key and a button lay them over the slide and take them away again; new areas are still marked in the album's viewer.
2. **Show and mark areas there as in the viewer.**
3. **Leave it as it is.**

### 3. A count on the album's cards

1. **Count the open comments of each picture in `GET /api/album`** and show the number on its card, as a small badge, when it is not zero.
2. **Count them in the browser** by asking for the comments of every item a page of the album shows.
3. **Leave it as it is.**

### 4. A copy and its comments

1. **A copy leaves the comments behind**, as a copied drawing or PDF does; the copy's item starts without them.
2. **A copy takes the comments along** as new comments of the target item, written by the person copying in the name of their authors.
3. **A copy takes a link** to the comments of its original.

## Decision outcome

Chosen options, as proposals: **1.1, 2.1, 3.1 and 4.1**.

### An area follows a turn by hand (1.1)

- An area is kept in the frame of the picture as its file tells its orientation, before any turn by hand.
  The browser converts it when it is drawn or marked, by the quarter turns between the two orientations; a mirrored orientation stays mirrored, as `photo.Turned` composes it.
- A picture never turned by hand is unchanged: both frames are the same, so every area of ADR-0306 on such a picture keeps its place.
- No field is added and no event is written on a turn, so the codec does not change and the turn stays independent of the comments.
- Option 2 was rejected, because a turn would rewrite comments of other people, and the turn would depend on the item's comments.
  Option 3 was rejected, because it changes the persisted format for what the photo data already tell.
- A thumbnail on the item's page and a thread's small picture draw the area the same way.

### Areas on request in the presenter's window (2.1)

- The presenter's window gains *Show areas*, a button and the key `A`, which lays the numbered areas of the slide's open threads over the slide, on the version they were made on, as the viewer does.
  Pointing at a thread marks its area; a click on an area shows its thread.
- While areas are shown, pointer, zoom and pan work as before; an area takes no drag.
- Areas are not marked there: the viewer stays the place to mark one.
- Option 2 was rejected, because marking competes with the pointer and the pan, which the presenter needs while presenting.

### A count on the album's cards (3.1)

- `GET /api/album` answers, per picture, `openComments`: the number of its open threads that the caller may read, honouring comments on files of protected blocks (`Store.commentsOnHiddenFiles`).
- A card shows the number as a small badge when it is not zero; the viewer's *Comments* stay where the threads are read.
- Option 2 was rejected, because it asks for the comments of up to a page of items for every page of the album.
- What the count costs on a large album was not measured (open question); should it be noticeable, the count is left out of the listing instead of being made approximate.
- Implemented with ADR-draft-what-a-comment-on-a-picture-tells, which counts only the stacks of the page listed.

### A copy leaves comments behind (4.1)

- A copy of a picture into another item (ADR-0054) does not take its comments along; this is now decided, no longer a trade-off.
- Option 2 was rejected, because it shows the words of the comments' authors to the readers of another item, who may differ, and writes them in their names without them.
- Option 3 was rejected, because a link leads readers of the copy to comments of an item they may not read.

### Consequences

- **Positive:** an area stays on the detail it was marked on, whichever way the picture is turned.
- **Positive:** a presenter can show the audience what a comment is about without leaving the presentation.
- **Positive:** the album shows where discussion is open.
- **Negative / trade-offs accepted:** an area marked on a picture already turned by hand before this record lands was kept in the turned frame and is drawn wrongly afterwards (open question).
- **Negative / trade-offs accepted:** the album's listing does more work per page.
- **Negative / trade-offs accepted:** a copy loses the discussion of its original; its readers have to look at the original.
- **Follow-ups / risks to watch:** the cost of the count; the areas of pictures turned before this record lands.

## Pros and cons of the options

### 1.1 The frame of the file's own orientation

Strongest form: the photo data already hold everything needed, so the area follows every turn, now and later, without one new field or event.

- Good: no codec change, no event on a turn, comments untouched.
- Bad: the meaning of an area changes for pictures turned by hand before this record lands.

### 1.2 Rewriting the anchors on a turn

Strongest form: the faces found on a picture are already turned this way in the same batch, so there is a precedent, and every reader, the API included, sees the area in the frame shown.

- Good: an area always means the frame shown, for every client.
- Bad: a turn rewrites other people's comments and depends on the item's comments.

### 1.3 Recording the orientation with the anchor

Strongest form: every area says what frame it was drawn in, so no client has to know the picture's history.

- Good: explicit and robust.
- Bad: a codec change for what the photo data already tell.

### 1.4 Leaving it as it is

Strongest form: turns by hand are rare and mostly made right after an upload, before anyone comments.

- Good: no work.
- Bad: an area marked before a turn points at the wrong detail, with nothing to tell.

### 2.1 Areas on request in the presenter's window

Strongest form: the audience sees what a comment is about, while the presenter keeps pointer, zoom and pan.

- Good: no conflict with presenting.
- Bad: one more control in the presenter's window.

### 2.2 Marking in the presenter's window

Strongest form: a presenter reviewing a deck marks areas where they review it.

- Good: one place for reviewing.
- Bad: marking competes with the pointer and the pan.

### 2.3 Leaving the presenter's window as it is

Strongest form: the window serves presenting, and comments there are secondary.

- Good: the window stays simple.
- Bad: a comment on an area cannot be shown in the presentation.

### 3.1 Counting in the listing

Strongest form: one request answers what every card needs.

- Good: no extra requests.
- Bad: the listing does more work.

### 3.2 Counting in the browser

Strongest form: the listing stays as it is.

- Good: no change of the API.
- Bad: many requests per page of the album.

### 3.3 Leaving the cards as they are

Strongest form: the viewer already shows the comments.

- Good: no cost.
- Bad: open discussion is found only by opening each picture.

### 4.1 Leaving comments behind

Strongest form: a comment belongs to its item and its readers, and a copy is a new start.

- Good: no words shown to readers they were not written for.
- Bad: the copy loses its context.

### 4.2 Taking comments along

Strongest form: the discussion of a slide is part of its meaning.

- Good: the context travels with the picture.
- Bad: comments reach readers their authors did not write for, written in their names without them.

### 4.3 A link to the original's comments

Strongest form: nothing is copied, and the context is one click away.

- Good: no copy of anyone's words.
- Bad: the link leads readers to an item they may not read.

## Links

- settles the open questions of ADR-0306
- relates to ADR-0231 (pictures turned by hand), ADR-0176 (the presenter's window), ADR-0054 (the album, inserting by copy), ADR-0035 (comments are part of their item), ADR-0210 (highlights in PDFs)
