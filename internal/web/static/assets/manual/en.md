# Orbithek user manual

This manual explains how to work with Orbithek: reading and writing pages, keeping track of tasks, working together, and finding what you need. It describes the functions as the user interface shows them. Some functions are available only when your administrator has switched them on; this is said where it applies.

> [!NOTE]
> You open this manual at any time from the menu of your profile picture at the top right: **Manual**. The language links above the text switch between English and German.

## Basic concepts

### Rooms, items and types

Everything people write in Orbithek is an **item**: a wiki page, a task, a decision, a meeting note. What an item consists of is set by its **type**. A type defines the item's fields (for example *assignee*, *due* or *priority*), whether it has a text, and whether it moves through a **workflow** of states such as *open* and *done*. Pages and tasks are therefore not separate systems, but items of different types. A type belongs to the whole installation or to one room: a room's own types are used only for items in that room.

Items live in **rooms**. A room holds the work of a team, a project or a topic. Every room has a short **key** in capitals, such as `PLAT`; every item in it has a key made of the room's key and a number, such as `PLAT-12`. Pages form a tree: every item has at most one parent page.

### Roles and access

What you may do in a room depends on your **role** there:

| Role | What it allows |
| --- | --- |
| Viewer | Read the room's items, comment, take personal notes. |
| Editor | Additionally create, edit, move and delete items. |
| Room administrator | Additionally grant roles in the room and change its settings. |

Administrators of the installation act as room administrators everywhere and also manage types, users and the server settings. Access can be narrowed further for single pages (see *Protecting content*); it is never widened beyond the room role. Whatever you may not read does not appear anywhere for you, neither in search results nor in lists or counts.

## Getting started

### Signing in

Sign in with your username and password, or with single sign-on if your organisation has set it up. If self-service accounts are enabled, **Request an account** on the sign-in page sends a request that an administrator approves. The page answers the same whether the username is free or already in use, so that it tells nobody who has an account; a request for a username in use is not kept, so ask the administration if you hear nothing. If a single sign-on is refused because it is linked to no account here, sign in with your password instead.

To sign in with an account at a provider your organisation has set up, link it once: open **Account**, find **Sign-in with other accounts**, give your password and choose **Link**; the provider asks you to sign in there and brings you back. From then on that account signs you in to your existing account. Where calendars of other services are allowed, a linked Google account offers **Show the calendars of this account**: Google proposes the same account and asks you to allow reading its calendars, and you choose which calendars the wiki's calendar shows. Apple's calendars are connected under **Other calendars** in the calendar, with an app-specific password. **Unlink** ends the link; an account without a password keeps its only way to sign in. An account at the provider is linked to one account here only; if it already holds an account of its own, an administrator removes that link first, in the user list under **Administration**. If you forgot your password, ask for a reset link by mail; the link lets you choose a new password and ends your other sessions.

### The top bar {#top-bar}

The bar at the top of every page holds, from left to right:

![The modules behind the nine dots](img/en/modules.png "35 right")

- **Nine dots** (Modules): opens the module switcher with Rooms, Create, Planning, My journal, Comments, Album, Whiteboards, Starmap, AI access, Governance, Account and, for administrators, Administration.
- **Start page**, **Back** and **Forward**.
  A page opened by a link starts at its top; **Back** and **Forward** return to where you were on the page before, and a page drawn again after a change on it, or with an item beside it, stays where you are.
- The **logo**, which also leads to the start page.
- The **search** field.
- **+ New**: creates a page or item where you are.
- **Today**: your daily note of today (Alt+Shift+D); see *Daily notes*. On a narrow screen it is in the module switcher as **My journal**.
- The **bell**: your notifications, with the number of unread ones.
- **DE** and **EN**: the language of the interface.
  When something cannot be done, the interface says in your language what kind of failure it is — not accepted, not allowed, not found — and adds the server's detail after it, which is in English and names people by their usernames.
  A question the interface asks — before deleting, before taking a right back, for a line to type — opens as a small window of its own: its button is named by what it does — **Delete**, **Suspend**, **Rename** — and is red where that cannot be undone; the button or **Enter** goes on, **Cancel** or the Escape key leaves everything as it was.
  What you have typed and not yet sent — a comment half written — stays when the page is drawn again after another change on it, such as a label added.
- The **light and dark mode** switch.
- **Reading mode** (Ctrl+Shift+F, F11): the page fills the screen; Esc leaves it.
- Your **profile picture** or initials: opens the account menu with *Account and password*, *AI access*, *Manual*, *Administration* (administrators only) and *Sign out*.

The browser's tab names what it shows and then the instance, for example *Runbook – ACME*, so that several tabs of one instance are told apart.

### The start page {#start-page}

The start page greets you by your display name (see *Your account*), shows counts of pages, tasks and pictures, and offers quick access to the starmap, the **Rooms** (the overview of your rooms, also reached from the module switcher), your tasks under **Planning**, notifications, the album, the whiteboards, AI access and, at the end, **My journal** (today's daily note, with today's date) and right beside it **My notes** (your personal notes).
Point at a tile with the mouse to see what it offers.
Below the tiles, **Recently created or changed** lists the items of your rooms that were created or changed last, newest first: ten rows with title, type, room and the time of the change, and ten more with each **Show more**. Content, fields, state, labels, moving, comments and files count as changes; only what you may read is listed. The switch **All** | **By me** narrows the list to the items you created or changed at some point; the browser remembers the choice.
The overview of rooms lists your rooms, as tiles or as a list; a star marks a room as a favourite. Drag a tile or a row before or after another to put your rooms in an order of your own, or move the focused room with Ctrl+Shift and an arrow key; on a touch screen, **Arrange** shows two arrows on every room that move it one place, and **Reset order** goes back to the order the rooms come in; the order is kept with your account, on every device, and every choice of a room follows it. Favourites stay first, so a room moves among the favourites or among the others. If there are no rooms yet, administrators find the first steps on the start page: create a room, add types from the ready-made templates (page, task, decision, daily note), and give people a role.

Where administrators allow it, anyone who may not create rooms asks for one with **Ask for a room** on the overview of rooms: a proposed key of capital letters and digits, a name and what the room is for, then **Send request**. An administrator decides about each request and may choose another key; an approved request creates the room and makes you its room administrator, so you give your team its roles yourself. Below the form, your requests are listed with what became of them: waiting (**Withdraw** takes a request back), approved with a link to the room, rejected with the administrator's reason, or withdrawn. By default, at most three of your requests wait at once.
When an administrator approves or rejects your request, your notifications tell you, linking the room or your requests; if you set a channel for messages, the digest brings it there too.

![The tiles of the start page](img/en/home.png)

Each tile wears the symbol of its module, the same as behind the nine dots:

![](img/icons/starmap.png "5 left")

**Starmap**: your rooms as a map of connections.

![](img/icons/spaces.png "5 left")

**Rooms**: the overview of your rooms.

![](img/icons/tasks.png "5 left")

**Planning**: open work across your rooms.

![](img/icons/notes.png "5 left")

**Notifications**: what changed in what you watch.

![](img/icons/conversations.png "5 left")

**Conversations**: your direct messages.

![](img/icons/album.png "5 left")

**Album**: pictures, drawings and videos.

![](img/icons/whiteboards.png "5 left")

**Whiteboards**: drawing together, live.

![](img/icons/mcp.png "5 left")

**AI access**: connecting an AI assistant.

![](img/icons/today.png "5 left")

**My journal**: today's daily note.

![](img/icons/my-notes.png "5 left")

**My notes**: your personal notes.

## Pages and items

### Creating a page or item

Choose **+ New** in the top bar or **New page** in a room. The creation view asks for the room, the type and the title, and places the new item below the page you came from. Where that page has a text, **and shown in its text, at the end** also shows the new item there, in the same step. On a page, **New child page** creates a page below it. If a type has a start text, a new item begins with it; if the type numbers headings, the new item begins with its headings numbered. In a start text, a line `[toc]` stands for a table of contents and `[toc:2]` for one down to headings of level 2; a line `[children]` stands for a list of child pages; `[children:3]` or `[children:all]` sets its depth, and `[children:all without task, decision]` also leaves types out. A room's own types are offered only when that room is chosen.

### Reading an item

An item shows its title, its key, type and state, and its text. The panel **About this item** at the side holds its details:

![A page with its text, its details and its comments](img/en/page.png)

- **Owner and details**: the item's fields, editable by those who may edit.
- **Status**: the current state and the available transitions (**Change the status**).
- **Labels**, **Relations** and **Files**.
- **Access**: who may read and edit.
- **History**: every change of the item.

Above the text, **Export** and **Watch** are available; the comments follow below the text.

**Share** shows the item's link, to pass on by chat or e-mail: **Copy link** copies it, **Send by e-mail** opens a new mail with the title as subject and the link in the text, and **Share…**, where the device offers it, hands the link to an app such as a messenger. Where the browser cannot copy, the link stays selected to copy with Ctrl+C. The link opens the item only for people who may read it; whoever is not signed in signs in first, single sign-on included, and then sees the item. It keeps working when the item moves to another room.

The section **Context** at the side lists what belongs to the item without being in it: under **Referred to by** the items that mention it, embed it, link to it or relate to it, each with the sentence the mention or link stands in; under **Sharing labels** the items that carry its labels, most labels in common first; and under **In daily notes** your daily notes that name it. Only items you may read are listed, and each list shows its first entries.

Shift+click on a link to another item, or **Beside** next to an entry of the context, opens that item in a pane beside the current one: you read it there, and edit its text with **Edit** if you may. The address keeps the item beside, so the pair can be shared and comes back with **Back**. **Open on its own** shows it as a page; Esc or the × closes the pane. On a phone, the pane follows below the page.

### Editing a text

Choose **Edit** to edit the text and **Done** to finish. Changes are saved continuously; the status line shows *Saving…* and then *All changes saved.* The toolbar offers:

- the block kind: paragraph, heading 1 to 3, bulleted, numbered and task items, quote, code block, and info, note, warning, tip and error panels;
- **Indent the list item (Tab)** and **Move the list item up a level (Shift+Tab)**: a list holds lists. Tab moves a bulleted item, a numbered item or a task a level below the item before it, Shift+Tab a level up, up to six levels; several chosen items move together. Numbered items count on each level by themselves. Enter keeps the level, and Enter on an empty item moves it up a level. In a list, Tab does not leave the text. Lists keep their levels when Markdown is pasted or imported, and in the PDF, Word and Markdown exports;
- bold, italic, underline, strike-through, highlight, inline code and alignment;
- **Text colour** and **Size** for the text of a paragraph, a heading, a list item, a task, a quote or a panel: the selected text, or what you type next at the cursor; a code block keeps the text's own colour and size;
- **Link** (Ctrl+K): a web address, or a page or task found by its title;
- **Mention** (@): a person or an item;
- slash commands (/): a slash at the start of a line or after a space lists the block kinds and everything **Insert…** offers; the letters typed after it narrow the list, also by the editor's own names such as `/table`, `/toc` or `/h2`. Arrow keys choose, Enter or Tab takes the entry, Esc leaves the slash as typed. What is inserted takes the place of the empty line the slash was typed into. When nothing matches, the slash stays text;
- **Number headings** (1.1): numbers the headings of the whole text by their level (see below);
- **Undo** and **Redo**.

On a phone the toolbar keeps to one row: swipe it sideways to reach its other buttons.

**Number headings** numbers every heading by its level: 1, 1.1, 1.1.1.
The numbers follow the headings as they are added, moved or removed; nothing has to be numbered by hand.
The shallowest heading level the text uses counts first, so a text that starts with heading 2 numbers its level 2 headings 1, 2, 3; a level skipped below another shows as 0, as in 1.0.1, and headings without text are not counted.
The table of contents shows the same numbers, and so do the Word file, the page printed as PDF and the Markdown export.
The headings of an item embedded with its content alone count as the text's own and take its numbers; an item embedded whole keeps its own.
Clicking the button again removes the numbers from the text and from the table of contents.
A type can have its new items begin numbered (see *Item types* under Administration); each item can still switch it off, and items made before keep their own choice.
The setting belongs to the text and is saved at once for everyone who reads it; the history records it as a version of the text.
Someone who may not read a protected section of the text does not see its headings, and the numbers they read leave them out.

Markdown that you paste becomes formatted text; a table keeps the formatting of its cells. Ctrl+Shift+V pastes plain text instead.

If no item has the title you type after @ or as the address of a link, the list offers *Create «title» as …*. The dialog **Create and mention** asks for the type (the room's page type unless you choose another) and the room (the room of the text you edit unless you choose another); a page made in the same room goes below the page you edit, and is protected as that page is; from a daily note, it goes to the top of the room. The new item is mentioned where you typed. Types that require fields are made with **+ New** instead. When you may not create in a room, or the storage is almost full, the dialog says so and nothing is created.

### Inserting content

The menu **Insert…** adds blocks after the cursor:

- **Table**, **Divider**, **Table of contents**, **List of figures**, **List of tables** and **Child pages**;
- **Image**, **Video**, **Drawing**, a picture **From the album** or a **Copied picture**;
- **Sound file** and **Record sound**: a sound that plays in the text (see below);
- **Embed an item…**: shows another item whole inside the text;
- **Embed an item's content…**: shows only the other item's text, without its title, type, state and fields, so that it reads as part of your text;
- **New task…** (created below the page and shown as a link or whole) and **Task list…** (every task with a label, or the result of a query);
- **View of items…**: the items of a type as a table, a gallery or a list, grouped by a field (see *Views of items*);
- **Slide deck…**: the pictures of an album folder as slides, stepped through in the text and presented from it (see *Slide deck in a text*);
- **Starmap…**: a starmap inside the text, narrowed as you choose (see *Starmap in a text*);
- **Search field…**: a search inside the text, narrowed to a room or to a page and the pages below it, and to a label and a type (see *Search field in a text*);
- **Paste Markdown…** and **Markdown file from a repository…** (if enabled);
- BPMN diagrams, and processes, forms, decisions, start forms and architecture sketches of a process engine (see *Process engines*).

Pictures can be placed left or right with text beside them, centred, and resized by dragging; a caption numbers them in the list of figures.

**Table of contents** first asks how deep it lists the headings: under **Depth**, **Heading 1 only**, **Headings 1 to 2** or **Headings 1 to 3 (all)**. While you edit, the same choice stands on the table of contents itself and changes it at any time. Word, PDF and Markdown exports list the same headings.

An embedded item shows either **The whole item** or **The content only**; while you edit, the choice **Shows** on the embed switches between them, and a slim line names the item whose content is shown. Readers then see the content exactly as if it were written in the page: no frame, no name, the same spacing and fonts, and a table of contents, a list of figures and a list of tables of the page count its headings, pictures and tables as the page's own. The content stays the other item's: it is always current, cannot be edited in place, and shows only what each reader may read. A reader who may not read the item sees that an item is hidden there, as with a whole embed. Exports write the content alone in the same way.

**Child pages** lists the pages below the page, each linked, in the order of the page tree, and only those you may read. It first asks how deep it lists them: under **Depth** **1 level** (the default), **2 levels** to **5 levels**, or **All levels**; under **Types shown** every type of the room is ticked, and a type left unticked is left out. While editing, the same choice stands beside its title and changes it at any time. Each deeper page stands indented below its parent. Beside it, **Types** shows *all* or which types the list leaves out; a click opens a box per type of the room, and unticking one leaves its items out, such as the tasks below a project page. The pages below a left-out item take its place and level, so a page below a task still shows; it names the item it stands below, such as *(under Meeting)*. A very long list shows only its first pages, the upper levels whole, and says there are more. Word, PDF and Markdown exports list the pages to the same depth.

A sound plays in the text with the browser's own player and a caption, such as a recording spoken into a page, a task or **Today**'s daily note. **Sound file** uploads one (WebM, Ogg, M4A, MP3 or WAV); **Record sound** opens a window that records at once, and **Stop and attach** puts the recording into the text where the cursor is, while **Cancel** throws it away. The recording is also a file of the item. **Remove** takes the sound out of the text. If no other place in the text plays it, the editor asks whether to delete its file too, so that no recording stays behind unseen: **Remove and delete the file** destroys it and cannot be undone, **Remove, keep the file** leaves it in the item's files, **Cancel** keeps the sound in the text. A Word file names the sound, a page printed as PDF plays it, and Markdown links it by its name. Nothing is transcribed.

### Tables

A table is edited in place. Click a cell to write in it; text that does not fit wraps within the cell. Tab and Shift+Tab move to the next and the previous cell, Enter to the cell below; Escape leaves the cell, which stays chosen, and a second Escape leaves the table.

- *Formatting:* the keys of the text work in a cell (Ctrl+B, Ctrl+I, Ctrl+U and the others), and so do the buttons above the table; **Link** (Ctrl+K) links the selected text to a web address. **Text colour** colours text in one of the eight tones, **Size** makes it **Small**, **Large** or **Larger**; both act on the selected text of the cell being edited, on all of it when nothing is selected, or on every chosen cell. Word and PDF exports keep colour and size; Markdown has neither.
- *Choosing cells:* drag the mouse across cells, or click a cell and then another with Shift held: the cells between them are chosen. Beside *Choose:*, **Row** and **Column** widen the choice to the whole rows or columns of the chosen cells, **All** chooses every cell; a click with Shift then keeps whole rows or columns. The buttons format all of each chosen cell, and the cells stay chosen, so a font, a fill and a border apply one after the other. Delete empties the chosen cells, Escape lets them go.
- *Choosing with the keyboard:* Shift and an arrow at the edge of a cell's text, or the arrows after Escape, choose cells: an arrow the cell beside, Shift and an arrow the rectangle up to it. Shift+Space chooses the whole rows of the chosen cells, Ctrl+Space their whole columns, Ctrl+A every cell. Enter or F2 edits the last chosen cell. A screen reader says which cells are chosen: one cell with its row, column and text, more cells by their number and corners, whole rows or columns by their numbers.
- *Colours:* **Fill** fills the chosen cells and **Border** colours their borders, each in one of eight tones; **None** takes the colour off. The tones read well in the light and the dark theme.
- *Sizes:* drag the right edge of a cell to make its column wider or narrower, and its lower edge to make its row taller. A table wider than the text scrolls sideways. **Reset sizes** lets the text decide again.
- *Rows and columns:* **+ Row** adds a row below the chosen cell, **+ Column** a column to its right; **− Row** and **− Column** remove the chosen cell's row or column.
- *Copying:* select a table, or a passage that holds tables, and copy it, while reading or while editing. Pasted into a text, it keeps its formatting, colours and sizes; a part of a table keeps the text and formatting of its cells. A table copied from a spreadsheet, a word processor or a web page becomes a table too, with its bold, italic, underlined and struck-through text, its links and its column widths; merged cells are split into cells of their own, and colours are left out. Pasted into another program, a copied table arrives as a table.
- *Copying cells:* Ctrl+C copies the chosen cells with their formatting, colours and sizes, Ctrl+X copies and empties them. Ctrl+V pastes cells from the chosen cell on, or from the cell being edited; the table grows by the rows and columns they need. Cells copied from a spreadsheet are pasted the same way. Pasted into the text, copied cells become a table of their own.

Formatting, colours and sizes are kept in Word and PDF exports; a Markdown export keeps the formatting.

### Labels, relations and files

**Labels** are short words that group items across rooms, such as `release-2` or `security`. Add them in the panel at the side; a click on a label lists every item carrying it and offers it **As a board**. A label may have a page that describes it (see *Label pages and collections*).

**Relations** link an item to another with a named type, for example *blocks* or *depends on*: enter the relation and the other item's key and choose **Relate**. Links and mentions in the text are shown as relations too.

**Files** are attached with **Upload files**. Whoever may edit the item renames a file in the list with **Rename**: every version takes the new name, and the file type stays. Pictures and drawings of every item also appear in the album.

Whoever may edit an item also records sound into its files with **Record sound**: the browser asks once for the microphone, the recording runs with its time shown, and **Stop and attach** adds it to the files as *Recording <date> <time>*, while **Discard** throws it away. A recording stops by itself after 30 minutes and is attached. Leaving the page while recording discards it. The button appears only where the browser can record, which needs the address to start with `https://` (or `localhost`). Sound files — recordings, MP3, WAV, M4A and Ogg — play in the file list; they do not appear in the album, and nothing is transcribed.

### Reading PDF files

A PDF file of an item opens in the reader with **Read** in the file list, or with a click on a link to it in the item's text. The reader shows the pages with their text, which can be selected and copied. The bar above them moves from page to page, zooms in and out or to **Fit width**, searches the document (Enter for the next match) and offers **Download**. At the side, *Pages* shows small pictures of the pages, *Contents* the document's table of contents when it has one, and *Highlights* the highlights made in it. The address names the page, so a link leads others to the same page.

Whoever may comment on the item highlights text: select it on one page, then choose a colour to highlight it at once, or **Highlight with a note**, choose a colour, write the note and **Save highlight**. A highlight is a comment on the item: it appears among the item's comments with its file, page and quote, and **Show in the PDF** leads to it. Highlights are answered, resolved and deleted in the reader's list as in the comments; **Open in the comments** leads to the item. When a newer version of the file is uploaded, the reader shows the newest version and finds each highlight again by its text; a highlight whose text is no longer in the file says so. **Export as Markdown** saves the highlights with their quote, page and note. A PDF with highlights stays in its item: it cannot be moved to another one.
### Fields of an item

The fields of an item stand in the panel at the side and are saved as soon as they change. Besides text, numbers, dates, people and lists, a field can be:

- **Item**: a reference to another item, chosen by typing a few letters of its key or title. It is shown by key and title and counts as a relation: the other item lists it among its relations, the starmap and the impact view show it, and the other item cannot be deleted while it is referred to. An item you may not read is not shown.
- **Several of a list**: any of the field's values, ticked.
- **Rating**: one to five stars.
- **File**: one of the item's own files, such as a cover picture, shown as a small picture. Upload the file first, then choose it.

### Moving, copying and deleting

- **Move…** puts a page with its child pages below another page or at the top of the room. Within a room, **Move up** and **Move down** change the order.
- **Change type…** turns an item into one of another type, such as a task into a decision. It stays the same item, with its key, place, text, files, comments, labels and history. Before the change it lists what is kept and what is lost: a value is kept when the new type has a field of the same name and kind that takes it. Fields the new type requires are asked for. The state stays. When the new type has no such state, the change is refused: move the item to a state both types have first. An item without a state begins at the new type's first state. Web links, daily notes, labels' pages, the album's folders and collections and tasks of a process engine keep their type.
- **Copy…** copies a page, optionally **With its child pages**.
  It is offered to whoever may create in some room; likewise commenting on a passage needs the right to edit the item, **New task** under Planning and **+ New** at the top a room to create in, and importing notes the room's administration. What one may not do is not offered.
- **Move to trash** removes an item from sight. It is possible only when no other item outside its subtree refers to it. From the trash it can be restored with **Restore**, or erased with **Delete for good**, which cannot be undone.
  What was moved to the trash is listed under **Trash** in its room, newest first, with who moved it and when and how many items went with it; **Restore** and **Delete for good** are offered there too. The trash also says how long it keeps items: until someone deletes them for good, or — when the administration set a period — until the day shown beside each entry, after which they are removed for good by themselves. In its last days an entry is marked **removed soon**, and the room's page says how many entries go within those days. A room's administrators set under **This room's trash** how long it keeps items: **as long as the site does**, **for a period of its own** of at least seven days, or **until someone deletes them for good**.

### History and versions

**History** lists every change of an item, who made it and when. Each change is named in your language, and the list can be narrowed by the kind of change and by who made it. A version of the text shows its **Changes**; **Restore this version** brings an earlier text back as a new version. Nothing is lost by restoring.

### Importing notes

Room administrators bring notes written elsewhere into their room with **Import notes** in the room's views; administrators find the same form under **Administration → Import**. You upload a ZIP archive of one of these:

- a folder of Markdown notes, such as an Obsidian vault zipped as it is, or the Markdown export of any notes application that writes Markdown files with front matter;
- a Notion workspace export in the format *Markdown & CSV*.

What the import makes of it:

- every folder that holds notes becomes a page, every note a page below its folder's page; a note named like its folder, `index.md` or `README.md` is the folder page's own text;
- the title is the front matter's `title`, else the first heading, else the file name; in a Notion export the ID at the end of each name is dropped and identifies the page;
- links between notes — `[[Note]]`, `[[Note|text]]`, `[[Note#Heading]]` and relative Markdown links — become mentions of the imported pages; a note embedded with `![[Note]]` becomes a mention too;
- pictures in the archive (`![[picture.png]]` or a relative picture link) are attached and shown; pictures on the web stay links;
- `tags` in the front matter and inline `#tags` become labels (a tag `a/b` becomes the label `a.b`); a front matter key named like a field of the **Type of the pages** fills that field, a `status` the type's workflow knows sets the state, and everything else is kept in a small table at the top of the page;
- each database of a Notion export (a CSV file) becomes a page that lists its rows, and each row an item of the **Type of the rows of databases**, its columns filling fields by name.

Always start with **Dry run**: it writes nothing and lists how many pages would be made or changed and everything that cannot be converted, such as a link to a note the archive does not hold or an embedded PDF. **Import** then writes the pages.

The **Name of the import** identifies it. Import a newer archive under the same name to bring changes over: nothing is made twice, a page whose note did not change keeps what was written in it here, a changed note replaces its page's text (the history keeps the old one), labels are only added, and a page whose note is no longer in the archive is kept, never deleted.

### Importing highlights

An administrator can set up a connector of the kind Readwise under **Administration → Connectors**. It reads your highlights from Readwise on its schedule, with a dry run first like every connector: each book or article becomes an item of the chosen type, with its title, author, source address and cover, labels from its tags, and its highlights as quotes with their notes and locations. A run reads only what changed since the last one. The highlights stand above a line in the item's text; what you write below that line stays when the highlights are brought up to date.
## Web links and capturing

### Saving a web link

A page of the web can be kept as an item of its own, a *web link*: its address, and what the page says about itself, such as its site, description, author and day of publication, in its fields; its picture as a file; and your own notes in its text, where comments and personal notes work as on any page.

While editing a text, paste an address on its own line. The bubble below the link offers **Save as web link item**: the item goes below the page you are writing, or into another room, and the line with the address becomes a card of the page, with its picture, title, site and description. A web link item shows the same card at its top, and so does every text that embeds it.

If your server reads web pages (an administrator decides), a web link's fields and picture are filled from the page. On the web link item, **Read the page again** brings them up to date, keeping an earlier picture as an earlier version; **Take over the page's text** adds the page's main text below the item's text, to comment on it and annotate it with personal notes. Without this, a web link keeps its address, and you fill in its fields yourself.

### Capturing from anywhere

**Capture** saves a page of the web, a quote or a thought from wherever you are. It opens:

- from **New**, with the card **Capture**;
- from any page of the web, with the bookmark offered under **Account and password** in the account menu: drag the button **Capture** to your browser's bookmarks, or use **Copy the bookmark**. On a page, it opens the capture view with the page's title, its address and the text you selected;
- on a phone, by sharing a page or a text to Orbithek once you installed it as an app from the browser's menu.

The capture view shows the title, the address and the text, which you may change, and asks where to save them: as **a web link** (when there is an address), into **today's daily note** (in the room you chose for your daily notes), as **a new item** of a type and in a room you choose, or as **an addition to an item** that you find by searching. The text becomes quotes, and the address follows as their source. Nothing is saved before you choose **Save**. Signing in first keeps what was shared.

## Working together

### Comments {#comments}

Every item has comments at its end. Write a comment, mention people with @name, and use **Reply** and **Resolve**; resolved threads stay visible under *Resolved* and can be reopened. To comment on a passage, select text within one block and choose **Comment**; the comment shows the passage, and **Show this text in the page** leads back to it.
Pictures and slides take comments too, on the whole picture or on an area of it (see *Working with pictures*); among the item's comments they show with a small picture.

The module **Comments** gathers comments on the items you watch, your own and those that mention you (*All*, *Watched*, *Mine*, *Mentioning me*).

### Watching and notifications

**Watch** on a page or a room tells you of what happens there: new child pages, edits, changes of state and fields, comments, labels and files. The bell in the top bar leads to your **Notifications**, filtered by *Mentions*, *Comments* and *Changes*, or *Unread only*. You are also told when someone mentions you, answers an access request or when a page you saved was restricted because of sensitive data. Under **Account and password** you set the channels through which messages reach you, such as a mail address.
You are told as well when an administrator decides about your request for a room (see *The start page*).

### Personal notes {#notes}

Select a passage while reading and choose **Note** to keep a note on it that only you see. **My notes** on the start page lists all your notes with the passages they belong to.

### Daily notes

A daily note is a page of your own for one day: only you read and edit it. **Today** in the top bar, **My journal** on the start page and in the module switcher, Alt+Shift+D or the command palette opens today's note; it is made the first time you open it, in the **Room for daily notes** you choose once, among the rooms where you may create pages. Until a room is chosen, the choice stands in the note's place; later you change the room in the column at the side, which its arrow folds away and shows again. Notes already made stay where they are.

The note's text is edited in place. **Previous day** and **Next day** move between days, and the month beside marks the days that have a note; a day without one offers **Start this day's note**. Beside the note, **Notifications** shows your newest notifications, the unread ones marked, without marking them read, and leads to all of them; **In the calendar this day** lists the items whose dates fall on that day, and **Created or changed this day** the items you may read that were created that day or last changed on it. **Open as a page** shows the note as an item, with its comments, history and fields. Daily notes carry the label `daily-note`, so a query by that label lists them all.

### Direct messages {#conversations}

**Conversations** in the module switcher and on the start page lists your conversations with other people, outside every room, the most recently active first; only the people in a conversation read it; administrators do not.
**New conversation** finds people by part of their username; **Open conversation** opens the conversation with exactly those people, or the one you already have with them.
A conversation shows one day at a time, the newest first, and the list above the messages chooses another day.
Write in the field below and press Enter or **Send**; Shift+Enter starts a new line.
The paperclip beside the field refers to a page, a task, an album, a picture or a whiteboard: **Refer to content** searches what you may read by part of its title, key or file name, and what you choose is written into the message where the cursor stands.
The references in a message not yet sent stand below the field, each with its × to take it out again.
In the conversation a reference shows what it names and opens it: a picture with its thumbnail, a whiteboard as a whiteboard, an album as its folder.
Each person sees only what they may read; what someone may not read, or what is gone, shows to them as *not available*, without its name.
Your own messages offer **Edit** and **Delete**; a deleted message keeps its place without its text.
The + under a message adds a reaction, and a reaction you gave is taken back by choosing it again.
While the page is open, new messages appear on their own.
Unread messages are counted for you alone and stay so after a reload and on other devices: the list names for each conversation how many messages you have not read, the tile **Conversations** on the start page how many messages are new, and the module switcher how many conversations hold unread messages.
An open conversation counts as read while the page is in view, also when new messages arrive; **Mark as unread** above the messages makes the newest message by someone else unread again and returns to the list; where only you wrote, the conversation stays unread without a count until you open it, and **Read** or **Unread** beside a conversation in the list marks it without opening it.
Every new message also appears in the bell at once, naming who wrote it, and leads to the conversation; once read there, it no longer counts as unread in the bell.
The search at the top finds the messages of your conversations as well, for you alone, and leads to the message found in its conversation, as described under *Search*.

Holders of the system role **inspection** find **Inspection** in the module switcher.
There they read a conversation they take no part in only with a reason, which is kept with every search and every reading in the event log and the audit trail; the people in the conversation are not told.
They find a person's conversations; **Read** shows one, **Hold** keeps it from the retention rules and **Release** lets them apply again.

### Editing at the same time

Several people can edit a text at once. Each block someone is working on is locked for the others; the line above the text names who is in the text right now and who is editing which block. If the connection is lost, the editor reconnects on its own.
Round symbols beside the bell, with a picture or initials, show who else is in the text right now: first, ringed in blue, those editing it, then, ringed in grey, those reading it. Resting the mouse on one shows the name.

## Finding information

### Search {#search}

Type words of a title, a text or a comment, or a key such as `PLAT-12`, into the search field. Suggestions appear while you type; **Enter** shows all results, ordered by relevance (one to five stars). The search finds only what you may read.
Upper and lower case and accents do not matter: `zurich` finds *Zürich*, `cafe` finds *Café*, and `strasse` finds *Straße*.
The search also finds the messages of your own direct messages, and only yours: in the suggestions they stand under **Conversations**, in the results as *Conversation with …* with the day; choosing one opens the conversation on that day with the message found marked.

A word of a username finds the items that person created or changed, too: usernames only, never mail addresses or display names.
Under **People**, the suggestions name the people who created or changed items you may read, with how many; choosing one lists what that person created or changed, the last changed first, as a query (`contributor = "…"`).

### Search field in a text {#searchblock}

While editing, **Insert…** → **Search field…** places a search in the text.
The dialog chooses where it searches (**Search in**):

- **The room**: every item of a **Room**, by default **This item's room**;
- **The page**: the page alone;
- **The page and the pages below it**: the page and every level of pages below it;
- **Only the pages below it**: every level below the page, without the page itself.

For the last three, **Page** names the page by its key or a word of its title; left empty, it is the page the field is on, so a moved or copied page takes its search along.
**Label** narrows the hits to the items that carry a label, suggested from the labels in use, and **Type** to the items of a type; **Any label** and **Every type** leave them out.
**Place the search field** places it, and **Change the search field…** changes it later.
A line above the field says what it searches.

Readers type words and press **Search** or Enter; the hits appear below the field, best first, and a click opens one.
Readers may choose another scope while reading; their choice is not kept, and the field starts again as chosen.
The label and the type narrow every scope a reader chooses, and readers do not change them.
The field finds only what the reader may read; a page the reader may not read is named as such.
Exports name the field instead of searching.

### Command palette

Ctrl+K (when you are not editing a text, where Ctrl+K inserts a link) or Ctrl+Shift+P opens the **Command palette**. Type part of a title, a key or a command: it finds items, offers your **Recently opened** items (remembered in this browser) and **Commands** such as a new item, today's daily note, a module or room, the query, the calendar, the light or dark look, reading mode and the manual. The letters you type need only appear in order, so `tdn` finds *Today's daily note*. Arrow keys choose, Enter opens, Esc closes.

The palette also offers a command to create an item of each type you may create where you are, such as *New task*, which opens the type's form.
Typed as `type: title`, for example `task: Order paper`, it offers under **Create** to make the item at once: in the room shown, or else your first room where you may create, below the item shown when the type has a text, as an item made from a mention.
The beginning of a type's name is enough when only one type begins so; a type that needs more than a title opens its form with the title filled in.

Alt+Shift+N opens the palette for creating anywhere, also while editing a text: it lists the types, and a title typed alone, without a type, creates a page.

### Queries {#queries}

A **query** selects items by their fields. Open it from the search results (**Query the fields of the items instead**). Conditions are joined with AND, OR and NOT; parentheses group them:

- Compare with `=`, `!=`, `<`, `<=`, `>`, `>=`; `~` finds every word of a value; `IN (a, b)` is one of a list.
- `IS EMPTY` and `IS NOT EMPTY` find items without or with a value.
- Dates are written `2026-10-01`; `-7d`, `2w`, `+12h` and `-1y` count from now; `now()`, `startOfWeek()` and similar functions are available.
- `currentUser()` stands for you; `creator` is who created an item, `contributor` everyone who created or changed it, such as `contributor = currentUser()`.
- An item field takes an item's key, such as `epic = PLAT-3`; `platforms = web` finds items that have *web* among several values; a rating compares as a number, such as `rating >= 4`.
- `ORDER BY` sorts, `ASC` or `DESC`.

Examples:

```
type = task AND assignee = currentUser() AND finished = false ORDER BY due
updated >= -7d ORDER BY updated DESC
text ~ "release" AND label IN (web, security)
```

Ctrl+Enter runs a query. The results can be exported as CSV.

### Views of a room

A room offers several views: its page tree, **All items**, a **Board** per type with a workflow, **Views** of its items, the **Calendar**, the **Roadmap** and, depending on your role, **Governance** and **Link check**. **Watch** on a room tells you of everything that happens in it.

The page tree stands to the left of the views. Drag its right edge with the mouse or a finger to make it wider or narrower; with the edge chosen, the arrow keys change it too, in larger steps with Shift, and Home and End make it as narrow or as wide as it goes. A double-click on the edge brings back the usual width. The width holds in this browser for every page, at most half the window.

### Views of items

**Views** in a room, or **View of a type…** beside it, shows the items you may read as a **Table**, a **Gallery** of cards or a **List** of compact rows. Choose the **Room** (or all rooms), the **Type** and, if you like, a **Query** in the query language, then **Apply**. **Group by** puts the items under headers with their counts: by state, by label, or by a field that holds a choice, a person or yes and no; a click on a header folds the group. **Sort** orders them by a column, as does a click on a column's heading, a second click the other way. **Columns** chooses what the table shows; the cards of a gallery show the first picture of the text, or a file field's file, with the title and the chosen fields.

Where you may edit an item, the pencil beside a cell changes it in place: the title, a field, or the state, by one of the workflow's transitions. The address keeps the whole view, so a link shows it to others as far as they may read the items.

In a text, **Insert…** → **View of items…** places such a view; **Change the view…** changes it while editing, and **Open as a view** shows it on a page of its own. Every reader sees only the items they may read.

### Label pages and collections

A label can have a page that says what it is about. On a label's list of items, **Describe this label** makes that page, of the type *topic*, in a room you choose; afterwards the label's list shows it on top with **Read the page**. If several rooms have a page for the same label, you see the oldest one you may read.

A label's page shows the items carrying its label as a view: **Table**, **Gallery** or **List**, grouped and sorted as you choose. With **Order set by hand**, whoever may edit the page drags an item before another or moves it with the arrows (Alt+↑ and Alt+↓); items added later come after the ordered ones, and items you may not read keep their places without being shown. **Forget the order set by hand** lists them in the order they were made again. Such a page with its order is a collection: **Add to collection…** on an item gives it the label of a page you choose.

## Tasks

### The task list {#tasks}

The module **Planning** lists open work across your rooms: items of the type *task* and of every type with a workflow and an *assignee* or *due* field. The tabs show **Assigned to me**, **Unassigned** and **All open**; filters narrow by room, state, person, due date and labels. **Assign to me** assigns a task to you, **Give back** releases it. Overdue tasks are marked. A due date is written as a date in your language; a point in time reads the same in every view, to the minute.

![The task list under Planning](img/en/tasks.png)

The ready-made type *task* has a *start* date beside its *due* date. A new task starts today: when it is created, its start date is filled with the current day, which can be changed or cleared in the form. The same holds for every date field named like a beginning (*start*, *begin*, *kickoff* and the like); a task created in the calendar takes the day chosen there. The calendar and the roadmap show a task with both dates as a bar from its start to its due date. A start date is not a deadline: on a kanban a past start date is not marked as overdue. Types created before gain the field when an administrator adds the ready-made types' new fields on the start page.

### Boards and kanbans {#boards}

A **board** shows the items of one type in a room as columns of their workflow states. Dragging a card to another column carries out the workflow's transition.

A **kanban** gathers the tasks of a topic: choose **New kanban** under *Planning → Kanbans*, give it a name, the type of its cards and optionally a label. Every card on it carries the label. In the **Board settings** you choose:

- the **Columns**: state columns move a card through the workflow; own columns keep its state;
- a **Limit** of cards per column, which marks an overfull column;
- the fields **Shown on the cards**, the **Colour of the cards** by a choice field, and **Swimlanes** by a person or choice field.

Cards are added with **New card**, opened for their details, and taken off with **Take off this kanban**. **Boards by label** shows every label's tasks as a board without creating a kanban.

### Roadmap and Gantt chart {#roadmap}

**Roadmap** shows items with date fields on a time axis: as a **Roadmap by label** in lanes, or as a **Gantt chart** with one row per item. Choose the room, the types, the **Start** and **End** fields, the labels and the **Scale** (weeks, months, quarters). Items that wait on unfinished items are marked.

**From month** and **To month** narrow the chart to a period, such as one year. The axis then begins or ends there, and items wholly outside it are left out and counted below the chart. A bar that goes on beyond the period, such as a task across the turn of the year, is cut at the edge and fades out there, so it does not seem to end; its tooltip still names its own dates. **Show the whole period** removes the period again.

**Export** saves the chart as a picture, as **PNG** or **JPEG**, with every row and the whole time axis, also what is scrolled out of sight. The picture shows what you see, in the current look, and is named after the view and the day, such as *Gantt chart PLAT 2026-11-12.png*. A chart too large for a picture the browser can draw is refused with a note; narrow it by labels, type or room, or choose a coarser scale.

### Calendar {#calendar}

The **Calendar** shows items with date fields as a **Month**, **Week** or **Agenda**. **Filter** chooses the room, the type, who is assigned, the status, words of the text and labels; a sentence above the calendar says what is shown. Under **Advanced** you choose the date fields and an additional query.

![The calendar](img/en/calendar.png)

- Where you may edit, drag an entry to another day, or move it with Shift and an arrow key. In the week view, a meeting dropped at another hour keeps its length.
- A repeating entry asks whether to move **Only this occurrence** or **The whole series**; Delete cancels one occurrence.
- Where you may edit a room, double-click a day, or an hour in the week view, to make a new entry there; **New entry** does the same for today. The dialog asks for the type, the room, a title and the fields the type requires, and fills in the date from the place clicked. **Create** keeps you in the calendar with the new entry in focus; **Create and open** opens it.
- **Save view…** keeps a view under a name. If calendar feeds are enabled, **Subscribe (iCal)** gives an address for a calendar program. Whoever knows this address sees the entries without signing in; **New address** and **End feed** withdraw it.
- If your administrator allows it, **Other calendars** shows your calendars of other services beside Orbithek's: iCalendar addresses, Google accounts and CalDAV accounts such as Apple iCloud. They are shown read-only and only to you.

## Album and pictures {#album}

### Views of the album

The **Album** shows the pictures and drawings of every page and task you may read. Resting the mouse on a picture for two to three seconds shows it larger beside its card; the preview goes when the pointer leaves, and a click opens the picture as before. Choose how it shows them in the column on the left, under **Library**:

- **All pictures**: the pictures of every folder, with the folders of each room at the top; a **collection** gathers labelled pictures of every room;
- **Timeline**: by the month they were taken;
- **Favourites**: the pictures you marked with the star;
- **On this day**: pictures taken on this day in earlier years;
- **Map**: the places where pictures were taken;
- **Places**: the towns where pictures were taken, by country;
- **Duplicates**: pictures that are the same file or look the same (see *Duplicates*);
- **Hidden**: the pictures you hid (see below).

A picture you hid stays out of your **Timeline**, **On this day**, the **Map**, **Places** and **People**, but stays in its folder, in collections and among your favourites, and nobody else's album changes. Hide a picture with **Hide** in the viewer, or several at once under **Choose several**; **Show again** brings it back. A hidden picture shows the chip *Hidden* on its card.
A whole folder is hidden the same way: in the folder, **Hide folder** keeps it, every folder below it and all their pictures out of these views; the folder and its pictures show the chip *Hidden*, a picture hidden with its folder says *Hidden with its folder*, and **Show folder again**, in the folder or in the list **Hidden folders** at the top of the view **Hidden**, brings them back. **Hide** also stands in the menu of every picture's card.

### Showing pictures to people without an account

Where your administrator has turned it on, whoever may edit a folder or a collection shows its pictures to people without an account: **Links…** in the folder lists its links and makes a new one. Give the page a heading, say after how many days the link ends (30, at most 365), whether its holders may download the pictures' files, and, if you like, a password of at least 6 characters, which you pass on another way than the link. The link's address is shown once, when it is made: copy it and pass it on.

Whoever opens the address sees the pictures as you read them, and nothing else: no names, places, labels, people or notes, never a protected picture, and of a video only its picture. The pictures are made anew, and downloaded files carry neither the place nor the camera. The page follows the folder as it changes. A link ends on its day, when you choose **End link**, when the folder goes to the trash and when your account is deleted; if you may no longer read the folder, the link shows nothing. Others who may edit the folder see its links; administrators list and end every link under Administration.

**Places** names the town each picture was taken in from its place, groups the towns by country and shows how many pictures each holds; click a town to see its pictures, and **All places** to go back. The names come from a list of the world's towns that Orbithek carries itself (GeoNames), so no place is sent anywhere to be named; a picture far from every town is counted but not named. A place its uploader keeps to themselves names no town for anyone else. The search also finds pictures by the name of their town or region, and the viewer names the town beside the place.
Larger towns and regions are named in German, English, French or Italian, as you read Orbithek, and the search finds them by their names in all four. Under each country the towns stand by region; the name of a region shows the pictures of all its towns. The credit below names the date of the list of places. A collection gathers pictures by town too: choose the **Towns** in its rule, with or without labels.

Search by name, label, key or title, and narrow by kind, room and label. The search also takes a date and finds the pictures taken then, or added then when a picture tells no time: a year (*2026*), a month (*11.2026*, *2026-11*, *November 2026*), a day (*10.11.2026*, *2026-11-10*, *10 November 2026*), or a day or month without a year (*10.11.*, *November*), which finds it in every year.

Below the library, the column shows the **Folders** as a tree: every room, and below it its folders and collections. A click on a folder opens it, from any view; the arrow before it shows the folders below it. The open folder is opened in the tree, which shows the folders and collections right below it; they are not shown again as tiles above the pictures. The field **Find a folder or collection** finds a folder by its name and shows it with the folders above it. On a narrow screen, **Library and folders** opens the column.

Above the pictures stands the path to the open folder with the number of pictures, and at the end of the same row what is done there: **Present N pictures**, **Add**, **Choose several** and the menu **Folder and collection** (⋯) with **New folder**, **New collection**, **Move folder**, **Hide folder** and **Move folder to trash**, or **Change rule** and **Move collection to trash** in a collection. Below follow the search and the filters with the order, then the pictures.

### Uploading and importing

Pictures are added where you are, in the **Folders** view:

- *In a folder*, choose **Add** and there **Upload pictures**, drop pictures and ZIP archives onto the album, or paste a picture with Ctrl+V, such as a screenshot. An empty folder shows a large area for this. **Add from the album…** brings pictures that are already in the album into the folder: choose **Copy**, and the original stays where it is, or **Move**, and the picture moves with its versions, unless you may not change it or a text shows it. The album remembers the choice.
- *In a collection*, the same ways work. A collection holds no files of its own, so the album asks which folder the new pictures are kept in, or makes a **New folder…**. The collection remembers the folder for everyone who adds to it and proposes it next time; only whoever may edit the collection changes it. Each picture gets the collection's labels and so shows in the collection. **Add from the album…** gives pictures already in the album the collection's labels, without copying them.
- *At the top* of the album, uploading, dropping or pasting asks for the folder as well, and that folder then opens.

A PowerPoint presentation becomes a folder of slides with their notes (see *Importing a PowerPoint presentation*). Pictures exported from photo apps are unpacked in the browser. If enabled, photos also come **From Google Photos** or **From a shared iCloud album**. HEIC photos are not accepted; export them as JPEG first. Videos from Google Photos and shared iCloud albums come in too, with the picture the service keeps of them as their poster.

A folder's **Place on import** decides what happens to the place where a photo was taken: **Keep for every reader**, **Keep to me only** or **Remove from the file**. Per picture, the place can later be kept to you or shown to every reader.

Where a picture tells no place, or a wrong one, whoever may edit it sets the **Place** by hand: in the viewer, or for several chosen pictures at once. Typing a name such as *Zermatt* suggests places, unless an administrator has turned the suggestions off; **Choose on the map** sets the place with a click on the map. **Remove the place** clears it.

Where a picture tells no time, or a wrong one, such as a scan or a photo from a camera whose clock was wrong, whoever may edit it sets the **Time taken** by hand. In the viewer, enter the date and time and, where known, the **Offset from UTC**, then choose **Set the time**; **Back to the file's time** returns to the time the file itself tells. For several chosen pictures, **Set the time…** offers **Set to**, which gives them all one time, and **Shift by**, which moves each by the same days, hours and minutes, later or earlier; pictures that tell no time are not shifted. The album, the timeline and *On this day* then use the time set by hand, and every download, ZIP archive and copy carries it in the picture's EXIF data, while the stored file stays as it was. A video keeps its own time in its file.

A picture or drawing that stands on its side or upside down is turned by whoever may edit it.
In the viewer, **Turn left** and **Turn right** turn it a quarter turn; for several chosen pictures, the same buttons turn them all, leaving videos and pictures of a file share as they are.
The album, its thumbnails and presentations then show the picture turned, the faces found on it turn with it, and every download, ZIP archive and copy of a JPEG, PNG or WebP carries the turn in the picture's EXIF data, while the stored file stays as it was; the facts say *turned by hand*.
Turned back to how its file stands, the picture is no longer turned by hand.
The drawing editor shows a drawing as it was drawn, and a new version saved from it stands as drawn.

Whoever may edit a JPEG, PNG or WebP picture edits it in the viewer with **Edit…**: drag the frame or its corners to cut the picture, freely or in the **Proportions** chosen (**Original**, 1:1, 4:3, 3:2, 16:9), turn it with **Turn left** and **Turn right**, mirror it with **Mirror across** and **Mirror up and down**, straighten it by up to 45 degrees either way with **Straighten**, which narrows the frame so no empty corner shows, choose a **Look** (**Warm**, **Cool**, **Vivid**, **Faded**, **Black and white**, **Sepia**) and change its **Brightness**, **Contrast**, **Saturation** and **Warmth**; **Reset** undoes it all. With the keyboard, the arrow keys move the frame and Shift with an arrow key changes its size.
**Save as new version** saves the picture as edited as a new version of the picture: the picture as it was stays as the older version, and the new one keeps its time taken, place and camera, as set by hand, since the browser writes none into the file. The faces found on the picture move with it, with their names; those the cut leaves out are left, and the moved faces are searched again where recognition is on. A place its uploader keeps to themselves stays private only when the uploader edits the picture; anyone else saves the new version without it. A picture larger than 16 megapixels is saved whole where the browser can draw it, and else at 16 megapixels, the most the browsers of phones draw; the editor says so. Drawings are edited in the drawing editor; videos, GIFs and pictures of a file share are not edited here.

### Videos

Videos come into the album the same ways as pictures: uploaded, dropped, pasted, in a ZIP archive or from Google Photos and shared iCloud albums, as MP4, WebM or MOV (iPhone), each up to 2 GB unless an administrator set another limit. The album then handles them like pictures: in folders and collections, on the timeline and the map, as favourites and memories, with labels, renaming, moving, deleting and the ZIP download.

- When a video is uploaded, the browser takes a picture from it, which the album shows on the card with the video's length. A video the browser cannot play keeps a symbol instead.
- When and where it was taken, how long it plays and the camera are read from the video itself; **Place on import** works as for photos.
- A click plays the video in the viewer. Whether a MOV video plays depends on the browser: Safari plays it, other browsers often only when it was recorded as H.264 rather than HEVC. Otherwise choose **Download**.
- The kind filter **Videos** shows only videos. Videos are not exported as PNG or JPEG.
- When presenting, a video is a slide: it shows its poster until the space bar or a click starts it, in the presentation window, with sound there only. The space bar pauses it again; the arrow keys go on. It cannot be zoomed or pointed at.

### Duplicates

Before pictures and videos are uploaded, dropped or pasted, the browser checks whether they are already in the album, in every folder you may read:

- **Same file**: a picture with exactly the same content;
- **Looks the same**: the same picture saved again, smaller, in another format or without its place. Its proportions must be the same; a picture cut differently is no duplicate.

Files chosen twice count too. If duplicates are found, a dialog lists each file with the pictures it matches and their folders. Ticked files are skipped: **Skip ticked files** adds the others, **Add all** adds everything, **Cancel** adds nothing. Videos are compared as files only. Copies made with **Add from the album…** are no duplicates of their original. The check needs a secure connection (HTTPS); without one, files are added unchecked.

The view **Duplicates** shows groups of pictures that are the same file or look the same, newest group first, as far as the room filter narrows it. Choose pictures there and delete them as in every view. **Delete duplicates…** deletes them all at once after a warning: of every set of the same file one picture stays, one a text shows or you may not change, else the largest, else the oldest. Tick the box to also delete pictures that only look the same, so that one picture of each group stays. Deleted pictures cannot be restored. Pictures added before this check existed are compared as the album gets to them: the view says how many still wait and compares more each time it opens.

### Faces and people

When you open a picture you may edit, the browser looks for faces on it; **Find faces** in the viewer looks again. Under **People in the picture** each face has a field for the name: type a name, or choose one of the names given before. **Remove** takes a face away. Everyone who may read the picture sees the names, and a frame on each face.

The view **People** lists everyone named, with their face and how many pictures show them; a click opens that person's album, which can be presented as slides. **Find faces in all pictures** looks for faces on every picture shown that you may edit and that was never searched or, while recognition is on, is not recognised yet. Faces are looked for on uploaded pictures too, after the upload.

Faces are found in your browser; nothing is sent elsewhere. If an administrator turned on **Recognise faces again**, the browser also computes numbers from each face that let the album suggest a name, such as *Ada?*, for a face that resembles faces already named. These numbers are biometric data: turn this on only if the people shown agree. Turning it off forgets them all; the names stay. Pictures searched before recognition was turned on are not recognised until they are searched again: after turning it on, administrators are pointed to **Find faces in all pictures**, and a picture opened in the viewer is searched again on its own.

With recognition on, a person's album also shows **Is this Ada?**: faces on other pictures you may edit that resemble Ada more than anyone else named, most alike first. Click the faces that show Ada, or **Choose all** and click away the wrong ones, then **Confirm chosen**. The faces not chosen stay unnamed and are suggested again later. Only pictures whose faces were searched while recognition was on can be suggested.

### Folders that show a file share

An administrator can bind an album folder to a file share: a directory of the server, such as a mounted Samba share, or an S3 bucket.
The folder then shows the pictures of the share, read again on a schedule.
Below it, a folder for each directory of the share holds that directory's pictures; these folders follow the share and are not made, moved or deleted by hand, and a title changed by hand is set back.
The share stays the master: the wiki keeps a preview of each picture, and the original stays where it lies.

Such a picture is marked **On a file share**.
**Open original** opens it where it lies, with your own access to the share; the share decides whether it opens.
You label it, name the people on it, set its place and time and mark it as a favourite as for any picture.
You do not rename, move or delete it, and you add no pictures to such a folder: change the files on the share, and the next reading follows.
A file moved on the share keeps what was set on it, as far as its content is unchanged.
A file gone from the share disappears from the album; if it comes back within 30 days, it returns with its labels and names.
Copying such a picture, or exporting it, takes its preview.
A camera's RAW shows the picture the camera embedded in it, and a WebP its picture, as previews.
A picture of a format the server shows no picture of, such as a phone's HEIC, has a symbol instead of a preview; it offers only **Open original**, and so does a video of a share.
If an administrator lets an S3 share sign links, **Open original** opens the original through a link the server signs for 15 minutes, whatever the share's own permissions say.

### Moving a folder

**Move folder** in an open folder moves it with its folders, pictures and videos into another folder or to the top level of a room. Choose the place under **Move to…** and click **Move**; the path then leads to the folder where it went. A folder can also be dragged onto a folder of the tree or onto a folder above it in the path; dragged onto **All pictures**, it goes to the top level of its room. Moved into another room, the folder is asked about first: afterwards that room decides who may see and change it. A folder is moved only by someone who may change it and everything in it and may create where it goes; it cannot go into itself or a folder below it.

### Moving a folder to the trash

**Move folder to trash** in an open folder moves it to the trash with its folders, pictures and videos, after saying how many go with it. Its page restores it with **Restore**. A folder is not moved while something outside it, such as a page, still uses what is in it; the album names it.

**Move collection to trash** in an open collection moves only the collection to the trash. Its pictures and videos stay where they are, with their labels; its page restores it with **Restore**.

### Importing a PowerPoint presentation

A presentation becomes a folder of slides, ready to present with its speaker's notes. In the album, open the folder the presentation belongs in and choose **Upload pictures**, then choose the *.pptx* file — or simply drop it onto the folder.

A folder named after the presentation is made in the open folder and opens. Each slide becomes a picture named by its place and title, such as *03 Our goals.png*, so the album keeps the order of the slides, and the slide's notes become the picture's speaker's notes. Hidden slides are left out, as a slide show leaves them out.

A presentation file holds no pictures of its slides, so the browser draws each slide itself: backgrounds, text with its bullets and numbering, shapes, pictures, tables, SmartArt and charts, in the presentation's colours and fonts. Charts are drawn from the values the presentation keeps for them: columns and bars, lines, areas, pies, doughnuts, scatter, radar and waterfall charts, with their titles, legends, axes and data labels. The result is close to the original, but not always the same: a font your computer lacks is replaced by a similar one, so lines may break differently, and effects such as shadows are left out. A waterfall chart is drawn without its legend, whose words come from PowerPoint, not from the presentation. Other kinds of chart (such as bubble, stock, treemap or funnel charts), embedded objects and pictures in formats the browser cannot show (such as EMF) appear as grey boxes; the album then says how many slides hold them.

For exact slides, export them from PowerPoint first: **File › Export › Change File Type › PNG** (or JPEG), **All Slides**. Choose the *.pptx* file together with all these pictures, or with a ZIP archive of them. The album then takes the pictures instead of drawing, matched to the slides by the numbers in their names, such as *Slide1.PNG* or *Folie1.PNG*. If they do not match, nothing is brought in and the album says how many slides and pictures it found.

Only the pictures and the notes reach the server, not the presentation file. Animations, transitions, videos and the presentation's own comments are not taken over; *.ppt* files of older versions must first be saved as *.pptx*.

### Working with pictures

A click opens a picture with its details: when and where it was taken, camera, exposure, labels and the item it belongs to. The menu (⋯) beside the name on a picture's card offers:

- **Rename**: gives the picture another name (see *Renaming pictures and files*);
- **Copy**: to paste it into a page with Ctrl+V; the copy remembers its original and tells when the original changed;
- **Export**: PNG, JPEG, or SVG for drawings;
- **Insert** into the page being edited, **Delete**, and older versions.

Beside an opened picture, **Comments** lists the comments on it with their replies.
Whoever may edit the picture's item writes a comment on the whole picture, or chooses **Mark an area** first and drags over the picture; Escape stops marking.
An area shows on the picture with the comment's number, and a click on it shows the comment.
**Reply**, **Resolve** and **Delete** work as for every comment (see *Comments*), and mentions with @name tell the person.
While you type @ and the start of a name, people are suggested; the person named is told under **Notifications**, whose link opens the item with the comment.
In the album, a speech bubble with a number at the foot of a picture shows how many comments on it are still open.
An area marked on an earlier version of the picture is not drawn on a newer one; the comment says so.

**Choose several** selects many pictures at once to add labels, mark favourites, move them to a folder, download them with **Download as ZIP** or delete them all at once with **Delete**; **Choose all shown** chooses every picture shown. **More** holds hiding, place, time and turning.

In the folders, a picture is moved or copied by dragging it onto a folder: onto a folder of the tree on the left, or onto a folder above it in the path at the top. Where you drop it, a menu offers **Move here** and **Copy here**; Escape keeps the picture where it is. Holding Ctrl or Alt while dropping copies without the menu, holding Shift moves without it. A chosen picture takes every chosen picture with it. A moved picture stays the same picture: all its versions, labels, speaker's notes, place and favourite marks go with it, and copies of it in pages still find their original. A picture that you may not change, that a text shows or that is protected, and a picture or drawing that comments are on, stay where they are; the album says which and why. Without a mouse, choose the pictures and use **Move to folder…**, which moves them the same way.

### Renaming pictures and files

Whoever may edit a picture renames it in the album: open the card's menu **…** and choose **Rename**. The name on the card becomes a field. **Enter**, or a click elsewhere, saves; **Escape** keeps the old name. In a page's list of files, **Rename** beside **Delete** does the same for every kind of file, documents and videos included.

- You type the name only: the file type stays. A drawing stays a drawing, and *IMG_0042.JPG* renamed to *Lake* becomes *Lake.JPG*.
- Every version of the file takes the new name, the older versions of a drawing included.
- Copies of the picture in other pages keep their names, and so do the captions of pictures in a text.
- When a drawing is drawn again, its new version keeps the name.

### Presenting pictures

The album presents the pictures it shows as slides: open a folder or a collection, narrow it with the search or a label if you like, and choose **Present N pictures**. The slides of a folder or collection follow its order of slides (see *Ordering slides by hand*); pictures not yet placed come after, by name, numbers by their value, so *2 Plan* comes before *10 Outlook*.

The click opens a second window, the **presentation window**, for the projector or a second screen. The album's window becomes the **presenter's window**. It shows the current and the next slide, the speaker's notes, the time since the start and the time of day, and a strip of all slides; a click on a slide in the strip goes there. If your browser blocked the second window, allow pop-ups for this site and choose **Presentation window**. In the presentation window, **Full screen** or **F** fills the screen.

Both windows obey the same keys and buttons:

| What | How |
|---|---|
| Next or previous slide | Arrow keys, Page Up/Down, Space, the buttons; a click in the presentation window moves on |
| First or last slide | Home, End |
| Zoom | + and −, the buttons, or the mouse wheel where it points; drag a zoomed slide to move it; **0** or a double click shows the whole slide |
| Laser pointer | **L** or **Laser**, then point with the mouse; the red dot shows in both windows |
| Black screen | **B** or **Black**, and again to show the slide |

Presentation remotes that send Page Up and Page Down work too. **End** closes the presentation window and returns to the album.

**Speaker's notes** belong to a picture: on its card in the album, **Add speaker's notes**, or in the presenter's window **Edit notes**. Whoever may edit the picture writes them; whoever sees the picture reads them. Notes stay with every version of a drawing.
Below the notes, the presenter's window lists the comments on the slide and takes new ones on the whole slide; areas are marked in the album (see *Working with pictures*).

Both windows must be in the same browser on the same computer. People elsewhere follow by screen sharing.

### Slide deck in a text

While editing, **Insert…** → **Slide deck…** places the pictures of an album folder or collection in the text as a slide deck. Under **Album folder or collection** the dialog offers the folders you may read, shows the first slides to check, and takes a **Caption**. **Insert the slide deck** copies the slides into the item, in the folder's order and with their speaker's notes; a line in the editor shows how far copying has come. A presentation file (.pptx) is first imported into a folder in the album (see *Importing a PowerPoint presentation*).

The deck keeps the slides as they were when it was saved: later changes in the album do not change it, and every earlier version of the text shows the slides it showed then. When the slides in the folder have changed, the deck says so; while editing, **Update from the folder** copies them anew. **Change the slide deck…** chooses another folder or changes only the caption. Whoever may edit the text edits the speaker's notes of the kept slides, for example in the presenter's window.

While reading, the deck shows the current slide with a strip of every slide below it. Step with **Previous slide** and **Next slide** (‹ and ›), a click in the strip, or, after clicking into the slide, the arrow keys, Page Up and Down, the space bar, Home and End. **Full screen** shows the slide alone. **Present** opens the presenter's window with the speaker's notes and the presentation window for the projector, as in the album (see *Presenting pictures*); **End** returns to the text.

The slides are files of the item: they follow the text's access, a protected deck protects its slides, and the folder in the album may be deleted without the text losing its slides. The copies do not show in the album, nor do older copies after an update; they are listed among the item's files. A deck inserted before this change shows the folder as it is now and keeps its slides on its next edit. Exports name the deck by its caption and the number of its slides instead of showing the slides.

### Ordering slides by hand

A folder or a collection keeps its own order of slides, the same for everyone who reads it. An open folder or collection shows its pictures under **Order of the slides**, in the order they are presented; this is the default view. **Newest first** shows them by date instead, and this browser keeps the choice. Whoever may edit the folder or collection drags a picture onto another one: dropped onto its left half it goes before it, onto its right half after it. Chosen pictures move together. Without a mouse, the menu of a picture offers **Move one place earlier** and **Move one place later**.

In the presenter's window, the slides of the strip are dragged the same way; the order is kept at once and the presentation window follows.

Pictures added later come after the placed ones, by name; a new version of a drawing keeps its place. **Order by name** forgets the order set by hand. To place a picture after the last one shown while more follow, choose **Show more** first.

## Drawings and whiteboards {#whiteboards}

### Drawings

**Insert… → Drawing** creates a drawing in the text. The drawing editor offers palettes for ArchiMate, BPMN, network and IT symbols. A drawing is saved as a picture of its page, with all its versions.

### Live whiteboards

Every drawing can be opened with **Open as whiteboard**: up to 20 people and AI agents draw on it at the same time, each element locked while someone works on it. A whiteboard offers coloured notes (**Note**), a **Vote** with a number of votes per person (the result is written as a comment), a **Timer** and **Present**, which others follow frame by frame. Comments can be placed on single elements. The module **Whiteboards** lists the whiteboards in use and the drawings you can open; **New whiteboard** creates one.

While people work on a whiteboard, the drawing cannot be edited alone; the page offers to join instead.

**Process** places a BPMN model or a process of a process engine on a whiteboard as on a drawing; everyone on the whiteboard sees it at once.

## Maps of connections {#starmap}

### Starmap of a room

The **Starmap** draws a room's items, pictures and shared labels as a map: items show the symbols of the page tree, a sheet for a page and a ticked box for a task, stacked when items below them are on the map and coloured by type; a finished task is filled green, and green is kept for it; squares for pictures, diamonds for labels, dashed outlines for items of other rooms. Lines show the page tree, relations, mentions, embeds and copies. Drag the map to move it and a node to pull it with its neighbours; turn the mouse wheel to zoom. Choose a node to see its panel. A double-click on a node (or Shift+Enter) shows only it with its neighbourhood at a chosen **Depth** (**Separate**); Escape steps back.

The filters, the panel of the chosen node and the impact list stand in a column at the right of the map, on a narrow screen above it.
A node you drag stays where you drop it, marked by a glow, until you release it: **Release this node** in its panel, or **Release** on the map for every one.
**Fit** frames what is shown, dropped nodes included; **Zoom in** and **Zoom out** (+ and −) zoom.
**Find on the map** also finds items by the username of whoever created or changed them, and an item's panel says who created it and who changed it.

Under **Show**, **Finished tasks** hides the finished tasks with their lines, so open work stands out; the switch is there while the map holds a finished task.

The starmap opens on **All rooms**: the items of every room you may read on one map, with their tree, relations and shared labels; choose a room in the room list to see its map alone. Their pictures and drawings are on it too, each joined to the page or task that holds it and a copy to its original; those a text shows come first, so a large album does not crowd them out. When they are more than one map shows, each cloud stands for the items of one type in one room, as big as their number and in the colour of its room (beyond six rooms the colours repeat); the clouds of a room lie together without covering each other, and a dashed outline in its colour gathers them; rooms keep apart, so their outlines do not overlap, and lines count the links between them; a cloud opens its room's map with **Open the room's map** or a double-click (or Shift+Enter), and the legend explains the clouds while the map shows any. **Show a label in every room** narrows the map to the items that carry a label, in every room, and to the pictures that carry it as an album label, each with the page or task that holds it; its suggestions are the labels of items and pictures in use. On both maps, a label's diamond also joins the pictures that carry it as an album label.

### Impact

From a node's panel, **Impact** shows what depends on an item or picture (**Affected**) or what it depends on (**Depends on**), up to a chosen depth. The list orders the reached items by distance. Use it before changing or deleting something central.

### Starmap in a text

While editing, **Insert…** → **Starmap…** places a starmap in the text. The dialog chooses how the map starts: the room (**This item's room**, **All rooms** or one room), what it **Shows** (the whole map, or the neighbourhood of this item to a depth of 1 to 3), **Only items and pictures with the label**, a search text, the types to show (**Show these types**, all ticked at first) and whether to **Show** finished tasks, labels, items of other rooms and pictures; what is ticked shows, as in the map's own filters; **Show the map** places it, and **Change the starmap…** changes it later.
A line above the map says how it is narrowed. Readers see only what they may read, and they may change the search, the **Filters** and the depth while reading; nothing of that is kept, and the text starts again as chosen. When the map shows the neighbourhood of this item, the item itself always shows, even when its type is not ticked. A click on an item opens it, a picture opens its item, a label its page and a cloud its room's map. The page scrolls past the map; Ctrl and the mouse wheel zoom it. The **Legend** folds below the map. Exports name the map instead of drawing it.

### Starmap of the labels

The tab **Labels** shows every label as a star: the bigger the star, the more items carry it; lines join labels carried together. Filter by labels, with or without their connected labels, and by a least count. **As a list** shows the same as a table.

## Protecting content

### Restricting an item

Under **Access**, those who may edit an item **Protect for people or groups**: for **Reading and editing**, or for **Editing only** (everyone in the room still reads). **Only I may read and edit** is the short way. A restriction applies to the child pages too and never grants more than the room role. **Lift the restriction** opens the item to the room again.

### Protecting passages and blocks

Single words, paragraphs or whole blocks (a heading with its section, a picture, a table) can be protected: select them while editing and choose **Protect**, then name the people and groups who may read them. Everyone else reads a placeholder that names who decides. A protected passage can be opened to more readers (**Change readers**), unprotected, or erased for good.

Readers are people with an account and groups with at least one member who has an account;
any other name is refused.
A reader that reaches nobody — named before this check, or a group whose last member has left — shows as *reaches nobody* in the list of readers and is marked *Reaches nobody* in **Change readers**;
take it out before saving.

### Asking for access

A click on a veiled passage or block explains it and offers **Ask for access**. The request becomes a task for the page's owner, or for the person who protected it; it appears in their task list. **Grant** or **Decline** answers it, and the requester is notified.

### Sensitive data and data protection

When someone saves a password, a key or an account number, Orbithek restricts the item at once to the person who saved it and tells them so. If your administrator has activated data protection regulations, content that points to personal data in need of protection is kept as a draft that only editors read, until a second person releases it.

## Exporting and printing

**Export** on a page offers:

- **PDF (print)** and **Word (.docx)**, each also **with subpages (handbook)**;
- **Markdown with pictures (.zip)**, also with subpages;
- each table of the text as **CSV**.

If the page's type has a Word template, the Word export uses it. Lists of items and query results export as CSV.

## Process engines {#process-engines}

If your administrator has connected a process engine, a text can show its processes as BPMN diagrams, with an operations view of counts, its forms, decisions and architecture sketches, and start forms that start a process when they are sent.

![The process engines under Administration](img/en/engines.png)

![An engine: its ID, name and address](img/en/engine-form.png)

![Connecting this server to the engine](img/en/engine-connect.png)

Administrators find **This server's signing key** on an engine's page: the document this server names itself by at engines, and **Replace the signing key**, for a key that may have come into other hands. The key is one for all engines; each engine must read the document again before it accepts this server's requests.

Tasks of an engine can appear as linked tasks in a room. Under **Account and password → Connected engines** you connect your account to an engine; then you take a task on, give it back and complete it with its form directly in Orbithek (**Take on**, **Give back**, **Complete…**). A linked task's title and fields belong to the engine; it ends when the engine ends it. Where an administrator's rule says so (**Who holds the task goes into**), a field of the task names who holds it: the account connected to the engine as that person.

## AI assistants {#ai}

**AI access** explains how an AI assistant reads, searches and writes pages over the Model Context Protocol (MCP), always with exactly your rights:

- For assistants on your own computer, create a token (**read and write** or **read only**) and copy the ready-made settings for your client.
- Hosted assistants such as Claude are registered once by an administrator; each person then approves the assistant the first time and may withdraw the approval later.

An assistant can move a page or task with what lies below it, for example into your daily note, wherever you could move it yourself; moving can change who reads it, as the restrictions and roles of its new place apply. Deleting, restrictions and administration are deliberately not available to assistants.

## Your account {#account}

**Account and password** in the account menu holds:

- your **Profile picture**, shown next to your name;
- your **Display name**, the name you are addressed by, as in the greeting on the start page; left empty, your username is used;
  signing in through single sign-on, the name your organisation's sign-in gives you becomes your display name once, as long as you never set one yourself;
- the **Language** of the interface;
- the **Look**: as the system, light, dark, or *Cockpit*;
- **Change password**;
- **API tokens** for scripts and tools, each with an expiry; a token is shown only once and can be revoked; making one asks for your password again;
- **Message channels**: a mail address and webhooks for notifications; another mail address asks for your password again, because a password reset is sent there;
- **Connected engines**.

## Governance

The module **Governance** shows, for each room you hold a role in, the findings that need attention:

- **Sensitive data**: items that seem to contain passwords, keys or account numbers;
- **Not changed** for a year (or a chosen number of days);
- **Implausible**: formal contradictions, such as an end before a start;
- **Personal data** in need of protection, where data protection regulations are active;
- **Review**: items whose type asks for a periodic review; **Mark as reviewed** confirms one.

The person who changed an item last is named responsible and sees their open findings in the notifications.

## Administration {#administration}

Administrators find under **Administration**:

- **Account requests**, **Users and system roles**, **Groups** and **Grant a room role**;
  Under **Account requests** administrators also decide whether a first sign-in with single sign-on creates an account without roles.
  Turned off, only people whose account at the provider is already linked to an account here sign in with it; turn it off before single sign-on is set up if only known people shall use it;
- **Rooms**: create rooms, open their settings, move a room to the trash and restore or delete it for good;
  Under **Rooms** administrators also decide the requests for a room that people made: **Approve** asks for the key, the name and the requester's role, then creates the room; **Reject** asks for a reason the requester reads. Whether requests for a room are accepted is set under **Account requests**, beside the account requests; the account button shows a dot while requests wait.
  A new request is also among the administrators' notifications, linking the administration, and reaches their channels through the digest.
- **Item types**: create and change types in a form — name, text, fields with their kind and options, workflow with states and transitions (or simply *open → done*), start text and **Number the headings of new items** — for the whole installation or for one room; the type as JSON stays under **Advanced**. Types are also made from the ready-made templates;
- **Backup** (also on a schedule to a directory, WebDAV, S3, FTPS or SFTP) and **Storage**;
- **Trash: how long it keeps items**: by default the trash keeps everything. With a period of at least seven days and **Remove overdue items for good every day at 04:00 (server time)** turned on, the server removes every night what has lain in a room's trash longer, with everything moved with it; this cannot be undone. The card says how many entries the trash holds and how many would go now, and **Remove overdue items now** starts a run at once. Rooms in the trash are not touched, and a room whose administrators set a period of its own, or none, keeps to that;
- **Direct messages**: how many days conversations keep their messages and how long a conversation is kept once none of its people has an account any more; 0 keeps them. Every night at 05:00 (server time) the server removes for good what is older, except conversations an inspection holds; the section tells what the saved rules would remove now, and **Remove now** removes it. The system role **inspection** is granted under **Users and system roles**, beside the others;
- **Calendars of other services**, **Album: older versions**, **File shares**, **Connectors** and **Process engines**.
  Under **File shares** an album folder is bound to a directory the operator allows or to an S3 bucket, read now (**Read now**, **Dry run**) or on its schedule.
  Whoever may read the folder sees every picture the server can read on the share; a run that would withdraw more than half of a share's pictures withdraws none until **Confirm withdrawals**.
  **Open the originals through signed links** lets the readers of an S3 share's folder open its originals through links the server signs for 15 minutes;
  Under **Connectors** an Atlassian import reads a Cloud site, or with **Edition** set to **Data Center or Server (spaces only)** the spaces of a site run by the organisation itself, signed in with a personal access token; the form names the variables of the server's environment that hold the credential;
- **Appearance (corporate design)**: logo, colours, background, fonts, and a ready-made theme, among them *Capacity*, a quiet look for notes in light and dark;
- **Word templates**, **Data protection regulations**, **Import** and the **Audit trail**.

Room administrators manage members and roles of their room under the room's **Settings**. There, under **Item types of this room**, they also define, change and remove the room's own types with the same form, or start from a ready-made template. A type is removed only when no item and no kanban uses it.

A role goes only to a person with an account or to a group with at least one member;
anything else is refused with a message.
A role that reaches nobody — granted before this check, or to a group whose last member has left — is marked **Unknown** or **No members** in the list;
it cannot be changed, only taken back.

Members of groups and holders of system roles are accounts;
a group counts as having members only when one of them has an account.

Under **Groups**, a member stored without an account is shown with its ID and marked **No account**, and a group of none but such members is marked **Reaches nobody**;
take them out with ×.
System roles held by IDs without an account are listed under **Users and system roles** as **System roles without an account**, with a button to take each back;
such a holder does not count as the last administrator.
Taking a system role back, taking a person out of a group and withdrawing an assistant's approval ask before they are done, as taking back a room's role does.

Under **Users and system roles**, **Suspend** ends an account's sessions at once and keeps it from signing in — by password, single sign-on, API tokens or connected assistants — until **Reactivate**;
the account keeps its roles, tokens and settings, and is marked **Suspended**.
**Delete** removes an account for good after its username is typed again:
its roles in rooms, group memberships, system roles, sign-ins, tokens, approvals of assistants, connections to process engines, calendars of other services and personal settings go, and its username is free for a new account.
Its content and history stay and name it as **Deleted account**.
Neither is offered for one's own account, nor for the last administrator who can sign in;
a suspended administrator does not count as one.
Earlier records of the accounts journal and backups still hold what they held until they are replaced.

## Connectors {#connectors}

Connectors keep rooms in step with external sources. Administrators set them up under **Administration → Connectors**; each source is a connector of its own, at most 20 per installation. The question mark beside a connector's heading opens the section of this chapter about its kind.

### Setting up a connector {#connectors-setup}

1. Start with **New connector** and the kind wanted (in brackets on the button). The kind's template fills in the settings.
2. Give an **ID**: lower-case letters, digits, dots and hyphens, at most 40 characters. It names the source in the origin of every entry and cannot be changed later.
3. Choose a **Name** under which the connector is listed.
4. Choose the **Room of the catalog** the connector writes into. Without a room it can neither run nor sync automatically (except for the Atlassian import, which names its rooms itself).
5. Set up the source as its kind needs (see the sections below).
6. Under **What the connector writes**, choose the **Type of the items** and map its fields to the source's values.
7. Optionally choose a person under **Watches new pages**, and set the interval under **Sync every … hours** (1 to 744 hours).
8. **Save**, then **Dry run**. Only once the dry run's report is right, use **Sync now** or switch on **Sync automatically**.

Credentials are never kept in the settings. Where a source needs a token, the operators set it in the server's environment, in a variable `OT_CONNECTOR_<ID>_TOKEN`; the ID is written in capitals, every character other than letters and digits as `_`. The connector `opendata.swiss` thus reads `OT_CONNECTOR_OPENDATA_SWISS_TOKEN`. The connector's page shows the variable's name and whether it is set, never its value.

A connector reaches only addresses on the public internet. For sources in the server's own network, the operators must set `OT_CONNECTOR_ALLOW_PRIVATE=on`.

### Syncs, dry runs and reports {#connectors-runs}

- Every ten minutes the server checks which connectors with **Sync automatically** are due and runs them. A connector never runs twice at once; different connectors run independently.
- A **Dry run** reads the source and reports what a sync would write, without changing anything. **Sync now** runs a sync at once, also when the schedule is switched off.
- Each run's report names the data sets and entries read, what is new, changed, unchanged and withdrawn, a few examples with links, and the **Problems of the run**, such as values that do not fit a field. The last ten runs stay visible until the server next restarts.
- An entry the source no longer lists gets the label “withdrawn”; it is not deleted. When the source delivers far fewer entries than the room holds, the run withdraws nothing, so that a disturbed source does not empty the room.
- A connector's pages are written anew from the source on every run. Remarks therefore belong in comments, which stay. Fields mapped to no value of the source keep what people set.
- **Remove connector** removes only the settings; its entries stay in the room. A running connector cannot be removed.

A run that writes nothing says why in its report, for instance when the source finds data sets but none of them has a format of the list, or when a publisher is unknown to the source. When a run fails, the source's message stands in the run's summary.

### Type and fields {#connectors-fields}

Each entry of the source becomes an item of the chosen type. The type needs a text, and every required field must be mapped to a value of the source. In the table under **What the connector writes**, choose a **Value of the source** for each field or leave it empty (—). A value that does not fit the field is reported and left out. Once the connector has written entries, the type can no longer be changed.

### Open data from a CKAN portal {#connectors-ckan}

The template *opendata.swiss* reads a CKAN portal. Each data set with at least one resource in a format that counts as an interface becomes a page, linked to the data set on the portal.

- **Formats that count as an interface**: separated by commas; the default is API, WMS, WFS, WCS, WMTS and SPARQL. Downloads such as CSV do not count. **Show the source's formats** asks the portal for its formats with the number of data sets; formats ticked are taken into the list.
- **Only these publishers (optional)**: the publishers' short names as in their address on the portal, such as `bundesamt-fur-statistik-bfs`, not their full names. Empty takes all.
- **Language of the pages**: the source's texts in this language, where it has them.
- Under **Source** stand the **CKAN API** and the **Address of the data sets on the portal**; for a CKAN portal other than opendata.swiss, both are changed.

### Any JSON source {#connectors-json}

The template *JSON* reads a list from an interface that answers with JSON.

- **Address of the list**: the address that delivers the list. If a token is set, it is sent as a bearer token.
- Paths name keys and list positions joined by dots, such as `result.items` or `data.0.rows`. An empty **Path to the list in the answer** means the answer itself is the list. **Path to an entry's ID** and **Path to an entry's title** are required; an entry's address and text are optional.
- **Reading a long list**: by the next page's address in the answer, by a page number or by an offset in the address. The connector always stops at a page that brings nothing new and after 500 pages; without the number of all entries, also at an empty page or one shorter than the ones before.
- **Reading only what changed (optional)**: with a parameter, each run asks only for what changed since the last run. Such a run withdraws nothing; a full run does, at least every so many days or with **Sync in full now**.
- **Further values, one per line as name = path**, such as `owner = contact.name`. They appear as a table on each page and can be chosen when mapping the fields.

### From an API description (OpenAPI) {#connectors-openapi}

The template *OpenAPI* is a JSON source whose settings are taken from an API description in OpenAPI 3 or Swagger 2.0 (JSON or YAML).

1. Enter the **Address of the description** and choose **Show the lists**.
2. Pick one of the lists offered. It fills in the address, paths, paging and further values; operations that do not fit are listed with the reason.
3. Check the settings taken over, change them where needed, and save.

The connector then reads the API itself, no longer the description. Everything else is as for a JSON source.

### A folder of a Git repository {#connectors-git}

The template *Git* mirrors a folder or a file of a repository as a tree of pages.

- **Address of the folder or file**: as the host shows it in the browser, with branch, tag or commit, such as `https://github.com/owner/repository/tree/main/docs`. A branch is followed, a commit stays fixed. GitHub, GitLab, Bitbucket, Gitea and Forgejo are read, also on servers of one's own.
- Each Markdown file becomes a page below its folder's page; `README.md`, `index.md` or `_index.md` is the text of the folder's page. Links between the files lead to their pages, pictures are attached.
- A page is written anew only when its file changes; when the commit has not changed since the last run, the run reads nothing further. Text edited here stays until the file next changes and is then in the version history.
- Without a token only public repositories are read; a token also raises the host's request limit. The template syncs every hour.

### Importing highlights from a reading service {#connectors-highlights}

The template *Readwise* reads one account's highlights through the service's export API; what readers see is described in the section *Importing highlights*.

- **Address of the service**: the address at which the export API answers; by default `https://readwise.io`.
- The operators set the account's token in the variable the connector's page names. Without a token the connector reads nothing.
- **Full run every … days**: an ordinary run reads only what changed and does not notice when a book was removed at the service; a full run marks it as withdrawn. **Sync in full now** starts one at once.

### Import from Atlassian Cloud {#connectors-atlassian}

The template *Atlassian Cloud* imports spaces and projects of an Atlassian Cloud site as the import does, and keeps them up to date. It has no room, type or field mapping of its own: each space and each project becomes a room with the same key.

- **Address of the site**, **Spaces to import (keys)** and **Projects to import (keys)**, separated by commas.
- Accounts are mapped by hand, one per line with account ID and local username, because the source hides e-mail addresses. An account left unmapped becomes a placeholder, so that a restriction never admits more people than in the source.
- Groups are mapped one per line to a local group (`@name`); roles in every imported room are granted one per line as `username=role` or `@group=role` (viewer, editor, space-admin). A run only adds roles; it never lowers or takes one away.
- Credentials: the operators set `OT_CONNECTOR_<ID>_EMAIL` to an account's e-mail address and `OT_CONNECTOR_<ID>_TOKEN` to its API token.
- While the connector syncs, the imported items are only read, since every run would overwrite changes. **Cut over** ends the sync: the items become ordinary items and the schedule is switched off. A later run would take them over again.
- Old links keep working while something answers on the old site's address: the operators point it at a web server that sends links naming a page ID to `/go/confluence/<host>/<page ID>` (the connectors guide has the rules). Whoever follows such a link arrives at the imported page, after signing in if needed, provided they may read it; otherwise a page **An old link** says it leads to nothing here and offers the search. It never says whether a page they may not read exists.

## Keyboard shortcuts

| Keys | Action |
| --- | --- |
| Ctrl+B, Ctrl+I, Ctrl+U | Bold, italic, underline |
| Ctrl+Shift+X, Ctrl+Shift+H | Strike through, highlight |
| Ctrl+Shift+L, E, R, J | Align left, centre, right, justify |
| Ctrl+K | Insert or edit a link; outside a text, open the command palette |
| Ctrl+Shift+P | Open the command palette |
| Alt+Shift+D | Open today's daily note |
| Shift+click | Open a linked item beside the current one; Esc closes it |
| @ | Mention a person or an item |
| / | In a text: block kinds and insertions (slash commands) |
| Alt+Shift+N | Create an item: the palette for creating; `type: title` creates at once |
| Ctrl+Z, Ctrl+Y | Undo, redo |
| Ctrl+Shift+V | Paste as plain text |
| Ctrl+Enter | Run a query |
| Ctrl+Shift+F, F11 | Reading mode; Esc leaves it |
| Shift+arrow | Move a calendar entry |

On a Mac, use Cmd instead of Ctrl.

## Getting help

If a function described here is missing, it may be switched off on your server or your role may not allow it; ask your room administrator or an administrator of the installation. The start page shows the version of Orbithek you are using.

A «?» beside a heading opens this manual at the chapter about that place.
