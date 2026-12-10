# ADR-DRAFT: Shortcuts for creating items and blocks

- **Status:** Proposed
- **Implementation:** Not started
- **Date:** 2026-12-10
- **Deciders:** Project initiators (request of 2026-12-10 for shortcuts that create content without choosing from a drop-down list each time)
- **Open question:** whether one's own keys per type (for example Alt+Shift+T for a task) should be configurable, and whether the slash commands should also offer the formats of text (bold, colour) and the editor's other buttons; this record decides neither
- **Question checked:** 2026-12

## Context and problem statement

Creating something takes several steps that each need the mouse:

- **An item.** **New** in the top bar opens a menu, *New item* opens the view `#/new`, and there a drop-down list chooses the type before the title is typed.
  The command palette (ADR-0207) reaches the view, but not a type.
- **A block of a text.** The toolbar's two drop-down lists, the block kind and **Insert…**, hold more than forty entries; they are reached with the mouse, and the cursor leaves the text.

People who write much want to create by typing: a type and a title, or a kind of block, without leaving the keyboard.
How is this offered without new stored objects, without a second way of creating with rules of its own, and without keys that collide with the browser's or the editor's?

## Decision drivers

- D3: an item is created only through the validated command of the item API; a shortcut is one more way to call it, never a path around it.
- One action has one name wherever it appears (ADR-0017): a shortcut offers what the toolbar and the creation view already name.
- ADR-0096 and ADR-0207: Ctrl+K is the editor's link; Ctrl+Shift+P and Ctrl+K open the palette; Alt+Shift+D opens today's note. New keys must not collide with these or with the browser's own (Ctrl+N, Ctrl+Shift+N).
- An item created by name goes where an item created from a mention goes (ADR-0206), so the two ways do not disagree about the place.
- Keyboard only, and accessible: a combobox and a listbox as in the palette and the "@" list.

## Considered options

1. Keys of one's own per type (Alt+Shift+T for a task, Alt+Shift+P for a page).
2. A dialog of its own for creating, opened by a key.
3. The command palette as the one place to create from the keyboard: a command per type, `type: title` creating at once, and Alt+Shift+N opening it for creating; in a text, a slash listing the toolbar's entries.

## Decision outcome

Chosen option: **3, the palette and the slash**, because it adds no new dialog, reuses the matching people know from the palette and the toolbar's own entries, and creates through the same API call as the creation view.

- **A command per type.** The palette offers *New &lt;type&gt;* for every type usable in the room where one is (ADR-0201), the daily note excepted (ADR-0205); it opens `#/new` with that type, the room and the item shown as parent.
- **`type: title`.** Typed into the palette, the name of a type, a colon and a title offer under **Create** to make the item at once.
  The type is the one of that name, letter case and accents aside, else the only one whose name begins with what is typed; a colon in the title stays.
  The room is the one shown where one may create there, else the first room one may create in, favourites first (ADR-0145).
  The item goes below the item shown where its type has a text and it is made in that item's room, never below a daily note (`placeOf`, ADR-0206), with the start dates its type fills in (`startDefaults`).
  A type that requires a field opens its form with the title filled in (`#/new?type=…&title=…`) instead.
  An item with a text opens for writing (ADR-0051).
- **Alt+Shift+N** opens the palette for creating anywhere, also in a text: the commands per type, no items found and no recent items, and a title typed alone creates an item of the room's page type (`pageType`).
  The key is read by its place (`KeyboardEvent.code`), as Alt+Shift+D is, so a Mac's Option key, which types a character, opens it too.
- **Slash commands.** In a text being edited, a slash at the start of a text block or after a space lists the block kinds and the entries of **Insert…** as the toolbar offers them at that moment, under the toolbar's own headings.
  The letters typed after it narrow the list by the palette's matching, by the entry's label and by the editor's name for it (`table`, `toc`, `h2`), so the short forms work in every language.
  Enter or Tab takes the entry: the slash and its letters are removed, and the toolbar's own action runs; an inserted block takes the place of the empty paragraph the slash was typed into.
  Escape leaves the slash as typed; a slash inside a word, in a code block, or followed by letters no entry matches lists nothing, so prose stays prose.

Nothing is stored, no route is added, and the server decides as for every new item: the room's role, the restrictions of the place, the budgets and the storage level (ADR-0163); what it refuses is told.

### Consequences

- **Positive:** an item of any type is made from the keyboard in one line; a block is chosen without leaving the text; the toolbar, the creation view and the shortcuts cannot drift apart, as the shortcuts read the toolbar's entries and call the same code.
- **Negative / trade-offs accepted:** a type whose name contains a colon cannot be named before one; two types that begin alike need more letters; a slash typed at the start of a line followed by a word that matches an entry opens the list, which Escape closes.
- **Follow-ups / risks to watch:** whether people want keys per type (option 1) once types multiply.

## Pros and cons of the options

### Option 1: keys of one's own per type

Strongest form: the fastest way for the two or three types one creates daily, one chord each, as desktop applications do.

- Good: one key press to the form of a type.
- Bad: types are defined by administrators and rooms (ADR-0201), so the keys would be configuration of their own, per person or per installation, with collisions to resolve; the browser and the editor already hold most Alt and Ctrl chords.
- Bad: keys nobody sees are not discoverable; the palette lists its commands.

### Option 2: a dialog of its own for creating

Strongest form: a form shaped for creating, with fields for type, room and title side by side, that can show more than a palette's line.

- Good: room and parent can be changed before creating.
- Bad: a second creation form beside `#/new` and the mention's dialog (ADR-0206), with its own rules for room and place to keep in step.
- Bad: one more dialog of a look and behaviour of its own, where the palette is already known.

### Option 3: the palette and the slash (chosen)

- Good: no new dialog, no stored object, no route; the same API call and the same place as an item made from a mention.
- Good: discoverable: the commands and the slash list show what exists, with the toolbar's labels.
- Bad: the room is not chosen on the line; who needs another room opens the form with *New &lt;type&gt;*.

## Links

- relates to ADR-0207 (command palette), ADR-0206 (creating from a mention), ADR-0205 (daily notes), ADR-0201 (types of a room), ADR-0096 (writing aids and keys), ADR-0051 (a new item opens for writing)
