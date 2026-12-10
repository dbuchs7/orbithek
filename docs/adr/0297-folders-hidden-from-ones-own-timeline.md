# ADR-0297: Whole folders are hidden from one's own timeline, and every card hides its picture

- **Status:** Accepted
- **Implementation:** Partial
- **Date:** 2026-12-10
- **Deciders:** Requested on 2026-12-10 by a contributor who asked that the open questions of the album's records be settled; of the ways offered for ADR-0292, they chose to hide whole folders and to offer hiding on every card. Drafted for the maintainer's decision. Accepted on 2026-12-10 at the requester's request, together with every other record still proposed then.
## Context and problem statement

ADR-0292 lets a person hide single pictures from their own timeline, memories, map, places and people, in the viewer or for chosen pictures.
It left three questions open: whether the album's search should leave hidden pictures out too; whether a person should hide whole folders or rooms at once; whether hidden pictures should be left out of the duplicates view.
A check of the feature on 2026-12-04 found a fourth: hiding is offered only in the viewer and among the chosen pictures, so a reader who looks at a card finds no way to hide its picture.

Folders of receipts, scans or screenshots hold hundreds of pictures; hiding them one by one is the work ADR-0292 meant to spare.

## Decision drivers

- Hiding stays a person's own and needs no right to edit (ADR-0292).
- A folder's pictures and those of its subfolders belong together (D5): hiding a folder must hide what lies below it, including what is added later.
- D10: nothing may tell of a folder one can no longer read.
- The decisions of ADR-0292 stand; this record adds to them.

## Considered options

1. A folder mark per person in the accounts journal, applied to the folder's subtree when the album is listed.
2. Hiding a folder marks each of its pictures at the moment it is hidden.
3. Rooms hidden as a whole, besides or instead of folders.

## Decision outcome

Chosen option: **1, a folder mark per person, applied to the subtree**, because it covers pictures added later, is one record however large the folder, and is shown again as one.

- **Kept where.** `FolderHiddenSet` in the accounts journal names the folder by its ID, one record per change (`Accounts.SetFolderHidden`, `Accounts.FoldersHidden`), at most the budget `FoldersHidden` (1000) per person.
- **What it hides.** A picture is hidden when it is marked itself (ADR-0292) or when its item is a hidden folder or lies below one (`Session.InFolders`, walking the containment tree; it answers only about folders the caller names). `hidden=off` leaves both out, `hidden=only` shows both; a listed picture hidden with its folder carries `hiddenFolder`, and is shown again with the folder, not by itself.
- **Routes.** `PUT /api/album/folders/hidden` (`folder`, `hidden`) for a folder the caller reads, refused for anything that is no folder; `GET /api/album/folders` says of each folder whether the caller hid it (`hidden`); `GET /api/album/hidden/folders` lists the folders the caller hid and still reads, so a folder they lost is not told of (D10). Not offered over MCP, as ADR-0292's route is not.
- **In the UI.** In an open folder, every reader finds **Hide folder** and **Show folder again**; a hidden folder's tile and its pictures show the chip *Hidden*; the view **Hidden** lists **Hidden folders** above the pictures, each with **Show folder again**. **Hide** and **Show again** also stand on every picture's card, for every reader; a picture hidden with its folder says so there and in the viewer.
- **The open questions of ADR-0292, settled:**
  - *Search:* the views that leave hidden pictures out leave them out of their search too, as they already do; folders, collections and favourites, where one looks on purpose, find them. Nothing changes.
  - *Rooms:* not hidden as a whole. A room's pictures lie in its folders, which can be hidden; the album's room filter already narrows to a room, and hiding a room would hide pages' pictures one may still want on the timeline.
  - *Duplicates:* hidden pictures stay in the view *Duplicates*. Finding duplicates is about files, not about what one wants to see, and a duplicate hidden from the timeline still takes space.

### Consequences

- **Positive:** a folder of receipts is out of the timeline with one click, including what is added to it later; hiding is found where people look, on the card; the open questions of ADR-0292 are settled.
- **Negative / trade-offs accepted:** listing the album walks the containment tree once per item for a caller with hidden folders; marks of deleted folders stay in the journal until shown again, hiding nothing. A picture of a hidden folder cannot be shown alone; its folder is shown again or the picture is moved.
- **Follow-ups / risks to watch:** should walking the tree cost too much in large installations, the album can keep the set of hidden subtrees per request.

## Pros and cons of the options

### Option 1: a folder mark applied to the subtree

Strongest form: one mark expresses exactly what the person means, "not this folder", and stays true as the folder changes.

- Good: one record; covers later pictures and subfolders; shown again at once.
- Bad: a walk of the tree when listing; a picture cannot be shown alone from a hidden folder.

### Option 2: mark each picture when the folder is hidden

Strongest form: no new kind of mark and no walk of the tree; ADR-0292's machinery does everything.

- Good: nothing new to apply.
- Bad: pictures added later are not hidden; a folder of 2,000 pictures writes 2,000 records and may run into the budget `PicturesHidden`; showing the folder again cannot tell which pictures were hidden on their own before.

### Option 3: rooms as a whole

Strongest form: a room one reads but does not care about is the largest source of unwanted pictures; one mark would cover it.

- Good: the largest effect for one click.
- Bad: a room's pages hold pictures that belong to texts one reads, which a room-wide mark would take from the timeline too; the room filter and hidden folders already cover the case.

## Links

- adds to ADR-0292
- relates to ADR-0177, ADR-0196
