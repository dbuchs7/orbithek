# ADR-0292: A person hides pictures from their own timeline

- **Status:** Accepted
- **Implementation:** Landed
- **Date:** 2026-12-03
- **Deciders:** Requested on 2026-12-03 by a contributor who asked that pictures one does not want to see in the timeline can be put aside without deleting them; accepted on 2026-12-03 at their request, as recorded; it landed with dbuchs7/orbithek#498. The open questions below were not settled with the acceptance.
- **Open question:** whether the album's search across all views should leave hidden pictures out too; whether a person should also hide whole folders or rooms from the timeline at once; whether hidden pictures should be left out of the duplicates view.
- **Question checked:** 2026-12

## Context and problem statement

The album shows every readable picture on the timeline, among the memories of the same day, on the map and under people (ADR-0177, ADR-0194).
Many of them are pictures one keeps but does not want to see there: screenshots, scans of receipts and documents, the twentieth picture of a series, pictures of a room one reads but did not take.
Today they can only be deleted, which needs the right to edit and takes them from everyone, or moved into a folder, which does not take them off the timeline at all.

The question: how does a person put a picture aside so that their timeline, memories, map and people no longer show it, while it stays where it is and nobody else's album changes?

## Decision drivers

- A room is shared: putting a picture aside must not change what others see, and must not need the right to edit.
- What one put aside must be found again and brought back.
- A picture stays the same picture through later versions and a move (ADR-0103, ADR-0188).
- D10: a mark must not tell of a picture one may no longer read.
- No new store: the accounts journal already keeps a person's own marks on pictures, the favourites (ADR-0177).

## Considered options

1. A mark per person in the accounts journal, as favourites are, read by the views that show pictures by time and place.
2. A mark on the picture, recorded as an event of its item, that hides it for every reader.
3. An archive folder: putting a picture aside moves it there, and the timeline leaves that folder out.

## Decision outcome

Chosen option: **1, a mark per person**, because it changes nothing for anyone else, needs no right to edit and is kept the same way favourites are.

- **Kept where.** `PictureHiddenSet` in the accounts journal names the picture by its item and the first version of its file (`auth.PictureRef`), one record per change, as `PictureFavouriteSet` does (`Accounts.SetPictureHidden`, `Accounts.PicturesHidden`). A file moved to another item stays hidden by its ID. At most the budget `PicturesHidden` per person; showing a picture again is always possible.
- **Set how.** `PUT /api/album/hidden` takes `item`, `file` and `hidden`. Whoever reads a picture may hide it for themselves; a picture one may not read is answered as not found (D10). Not offered over MCP: an agent has no timeline.
- **Where it counts.** `GET /api/album`, `/api/album/months` and `/api/album/places` take `hidden=off`, which leaves out the pictures the caller hid, and `hidden=only`, which shows them alone; without it, hidden pictures are listed with the others and carry `hidden`. The UI asks with `hidden=off` on the timeline, the memories, the map and people, and with `hidden=only` in a new view **Hidden**. Folders, collections and favourites, where one looks on purpose, show hidden pictures, marked by a chip.
- **In the UI.** **Hide** and **Show again** stand in the viewer, for every reader, and among the actions for chosen pictures.
- **Not changed.** The picture, its versions, labels, place and favourite mark stay as they are; a picture both hidden and a favourite shows among the favourites. Duplicates (ADR-0196), the starmap, search beyond the album, exports and presentations are not touched.

### Consequences

- **Positive:** the timeline, memories, map and people show what a person wants to see, without deleting anything and without touching anyone else's album; one more kind of event in an existing journal.
- **Negative / trade-offs accepted:** marks of pictures that were deleted stay in the journal until shown again; they hide nothing. A person who hides many pictures one by one writes one record each. Hiding is per picture; a whole folder is not hidden at once.
- **Follow-ups / risks to watch:** a backup holds the marks with the account; restoring single rooms (ADR-0124) does not touch them.

## Pros and cons of the options

### Option 1: a mark per person

Strongest form: hiding is a matter of what one wants to see, like a favourite; the accounts journal already keeps exactly this kind of mark, and every view that filters by favourites can filter by it too.

- Good: no right to edit needed; nobody else's album changes; follows the person to every device; small.
- Bad: one more event kind; marks of deleted pictures stay until removed.

### Option 2: a mark on the picture for every reader

Strongest form: a picture that is a scan or a screenshot is one for everyone; marking it once spares every reader the same work, and it is a property of the picture, queryable (D4) and moved with it.

- Good: one mark serves all readers; travels with the picture by construction.
- Bad: it needs the right to edit, so readers of a room cannot use it at all; one editor's taste decides what everyone sees on their timeline; it changes the item's history and needs a new codec version for what is a matter of viewing.

### Option 3: an archive folder

Strongest form: no new concept: a folder named *Archive* already exists in many photo collections, moving into it is built (ADR-0188), and the timeline would only need to leave one folder out.

- Good: uses what exists; what is archived is visible as a place.
- Bad: moving needs the right to edit and changes where the picture is for everyone; a picture a text shows cannot be moved (ADR-0188); one folder per room would be needed, or a folder that gathers pictures of other rooms, which the model does not allow (D5).

## Links

- adds to ADR-0177
- relates to ADR-0103, ADR-0188, ADR-0194
