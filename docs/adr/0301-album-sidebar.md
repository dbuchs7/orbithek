# ADR-0301: The album shows its views and a tree of folders in a column, and what is done in one place each

- **Status:** Accepted
- **Implementation:** Landed
- **Date:** 2026-12-10
- **Deciders:** Requested on 2026-12-10 by a contributor who found the album hard to survey, asked for a structure of folders in a column on the left so that folders of photos and of slides are found, and for the buttons to be put in order; shown a mock-up, they chose the views in that column too. Drafted for the maintainer's decision; it landed with dbuchs7/orbithek#509. Accepted on 2026-12-10 at their request, as recorded. The open questions below were not settled with the acceptance.
- **Open question:** whether a folder of slides should be told from a folder of photos in the tree, and by what (an imported presentation, an order set by hand, speaker's notes); whether the tree should count the pictures of a folder and know without asking which folders hold folders; whether the album opened to choose a picture for a text should show the column too.
- **Question checked:** 2026-12

## Context and problem statement

The album grew by one record after another: folders (ADR-0090), collections (ADR-0175), presentations (ADR-0176, ADR-0186), a photo library with its views (ADR-0177), and what is done with folders and pictures (ADR-0187, ADR-0190, ADR-0200, ADR-0297).
Each added its buttons where there was room.
An open folder then showed a row of views, the filters, the trail with five buttons beside it, a row of buttons that add pictures, a row with the order, choosing and presenting, and on every card three buttons below a menu.
Folders were found only by walking down the tiles from the top, one level at a time, and nothing showed where a folder lies among the others.

## Decision drivers

- A folder, whether it holds photos or the slides of a presentation, is found without walking the tiles.
- What is done has one place for each thing it is done to: the place one is in, a picture, the chosen pictures.
- No new route and no change of the data: the folders are read as they are today.
- The flows of the earlier records stay: adding where one is (ADR-0187), dragging pictures and folders onto a folder (ADR-0184, ADR-0200), hiding for every reader (ADR-0292, ADR-0297).
- The album stays usable on a narrow screen and with the keyboard.

## Considered options

1. A column on the left with the views and a tree of folders; what is done stands in one row above the pictures and in one menu per card.
2. The views stay a row above; the column holds only the tree of folders.
3. The layout stays; the buttons alone are grouped.

## Decision outcome

Chosen option: **1, a column with the views and the tree, and one place for what is done to each thing**, because it answers both wishes and the person asking chose it over option 2 after seeing both described.

- **The column.** Beside the pictures stands a column with two parts.
  **Library** lists the views, the first of them **All pictures**, the top of the folders; the others are the views of ADR-0177 and later records, unchanged.
  **Folders** is a tree: every room that holds a folder or collection, below it its folders and collections, a folder opened to show what lies right below it.
  The open folder is marked and open, and the folders above it are open.
  The folders and collections below the open folder are **not shown again as tiles** above the pictures: the tree holds them, so the column is the one place folders are reached from (asked for on 2026-12-10 by the same contributor, after seeing both).
  A field above the tree finds folders and collections by name and shows each with the folders above it.
- **How the tree is read.** With `GET /api/album/folders`, one request for the top and one for each folder opened, as the tiles are read; what the tiles of the open folder read is what the tree shows there.
  A search reads the folders not read yet, level by level, at most 500 of them.
  Only folders the caller reads are answered, so the tree tells of nothing else (D10).
  A folder not opened yet may or may not hold folders; it offers to be opened until it was read.
- **The tree takes what the tiles take.** Pictures dragged onto a folder of the tree are moved or copied there (ADR-0184, ADR-0226), a folder dragged onto it is moved into it (ADR-0200), and a folder of the tree is dragged as its tile is.
- **Above the pictures, one row.** At its start the trail, or the name of the view, with the number of pictures; at its end what is done where one is: **Present**, the menu **Add** (upload, add from the album, the imports of ADR-0177, and what an import does with a photo's place), **Choose several**, and the menu of the open folder or collection (new folder, new collection, move, hide, move to trash; for a collection its rule and its deletion).
  The forms these menus open stand below the row, as before.
  The filters follow in one row, with the order of the pictures beside them; inside a folder the room filter is not shown, since the folder's room is given.
- **A card has one menu.** Copy, Export or Download, Hide, Open original, Rename, the clean-up of versions, the place among the slides and Delete stand in the menu beside the picture's name, for every reader what every reader may do.
  The row of buttons at a card's foot is gone; labels and notes stay on the card.
  This changes where ADR-0173 put Export and ADR-0297 put Hide, not what they do.
- **The chosen pictures.** Favourite, labels, moving, the ZIP archive and Delete stay in the bar; hiding, showing again, place, time and turning stand in its menu **More**.
  While pictures are chosen the row above shows only the button that ends choosing.
- **Narrow screens.** Below 900 pixels the column is closed and a button **Library and folders** opens it above the pictures; choosing a view or folder closes it. There, too, the folders below the open one are reached through the column, not through tiles.
- **Choosing a picture for a text.** The album opened from a text's editor (ADR-0054) and from **Add from the album…** keeps its one column, with trail and tiles, since it has no tree.
- **The introduction above the album is removed**; the manual, behind the question mark beside the title, says what it said.

### Consequences

- **Positive:** a folder is two clicks away from anywhere in the album, and a search finds it by name; every action has one place; cards are shorter, so more pictures fit a screen; pictures are moved by dragging them onto any folder of the tree or the trail; the folders are not listed twice.
- **Negative / trade-offs accepted:** Copy, Export and Hide take one click more; the column takes 264 pixels of width from the pictures; the tree asks once more per folder opened, and a search of the tree in a large album asks up to 500 times; the tree offers to open folders that turn out to hold none; on a narrow screen the folders below the open one take one click more, the column's button.
- **Follow-ups / risks to watch:** if the requests of a search prove heavy, the folders route can answer a whole room's tree at once; the open questions above.

## Pros and cons of the options

### Option 1: a column with views and tree

Strongest form: one place to go anywhere in the album, as photo libraries and file managers have it, and the row above the pictures is free for what is done there.

- Good: views and folders in one list; the row of views is gone; the most room for order above the pictures.
- Bad: the tree stays visible in views it does not narrow, such as the timeline and the map; the largest change to what people know.

### Option 2: the views stay above, the column holds the tree

Strongest form: the smallest change that still shows the structure of folders; the column means one thing only, folders, and is not shown beside views it does not narrow.

- Good: less to relearn; the tree always relates to what is shown.
- Bad: two rows of navigation remain above the pictures; the column comes and goes with the view, or stands empty of meaning beside the timeline.

### Option 3: group the buttons only

Strongest form: no layout changes and no new requests; the disorder was the buttons, and grouping them cures it at the least cost and risk.

- Good: smallest change; nothing new to read.
- Bad: folders are still found only by walking the tiles, which was the first of the two wishes.

## Links

- relates to ADR-0090, ADR-0175, ADR-0176, ADR-0177, ADR-0184, ADR-0187, ADR-0200
- changes where ADR-0173 and ADR-0297 put Export and Hide on a card
