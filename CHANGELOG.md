# Changelog

What changed in Orbithek from release to release, for the people who use it and the people who run it.
The newest release is first. Each entry names its pull request; the decision records ([`docs/adr/`](docs/adr/README.md)) say why.
How this file is kept is recorded in ADR-0269.

Releases before 0.21.7 are described on the project's [release pages](https://github.com/dbuchs7/orbithek/releases).

## Unreleased

### Added

- AI assistants move items: the MCP tool `move_item` puts an item with everything below it below another item, for example a task into the day's note, or at the top of a space, with exactly the rights its caller has in the browser; who reads the item can change with its new place (ADR-0312). **API:** `POST /api/items/{ref}/move` takes the new `parent` by key too, and without `space` moves within the new parent's space, or the item's own.
- The album shows which pictures are being discussed: a card shows a speech bubble with the number of open comments on its picture, and the comment boxes beside a picture suggest people while "@name" is typed; whoever is named is told under *Notifications*, as for every comment (ADR-0308, ADR-draft-what-a-comment-on-a-picture-tells). **API:** a picture listed by `GET /api/album` carries `openComments`, the number of its open threads the caller reads.

## 0.24.0 — 2026-12-11

### Added

- Shortcuts for creating: in a text, a slash at the start of a line lists the block kinds and everything **Insert…** offers, narrowed by what is typed; the command palette offers a command per type and creates an item at once from `type: title`; Alt+Shift+N opens the palette for creating anywhere (ADR-0309).
- An import reads the Confluence spaces of a Data Center or Server site too, below the path it is served at and with a personal access token: `import -from atlassian-datacenter` with `OT_IMPORT_TOKEN`, or a connector of the kind Atlassian with **Edition** *Data Center or Server*, whose token is `OT_CONNECTOR_<ID>_TOKEN`; accounts are mapped by username, and projects are not read (ADR-0023, ADR-0307). **API:** a connector's `atlassian` settings take `edition`, `cloud` or `datacenter`.
- Old links of a page the Atlassian import brought keep working (ADR-0023): a web server on the old host name sends `/pages/viewpage.action?pageId=…` and `/spaces/…/pages/…` to `/go/{system}/{host}/{pageId}`, which leads to the imported page as the person reads it, through signing in when needed, and otherwise says the link leads to nothing here; the connectors guide gives the nginx rules. **API:** `GET /api/origins/{system}/{instance}/{id}` names the imported item of an origin, 404 alike for an origin nobody imported and an item one may not read (ADR-0310).
- The search at the top finds the messages of one's own direct messages: the suggestions list them under *Conversations*, the results as *Conversation with …* with the day, and choosing one opens the conversation on that day with the message found marked; nobody else finds them, administrators included (ADR-0305). **API:** a hit of `GET /api/search` in a conversation carries `conversation` with its `id`, the other `people` and the `day`.
- Pictures and slides take comments: beside a picture opened in the album, and beside the slide in the presenter's window, a comment is written on the whole picture or, in the album, on an area marked by dragging over it, and is answered, resolved and deleted like every comment; the item's comments show it with a small picture. **API:** `POST /api/items/{ref}/comments` takes an anchor `{file, rects}` on a picture, and the MCP tool `add_comment` names a picture the same way (ADR-0306).

### Changed

- People reading a text show as faces too, beside those editing it: after them, ringed in grey, and named on hovering ("… is reading"). **API:** `participants` of `GET /api/items/{ref}/live` name readers too, with `reading: true` (ADR-0311).

### Fixed

- Several people edit a text with indented list items, such as a pasted process description, at the same time: an edit anywhere locked every indented item, protected block, task list, item view, slide deck, search field and starmap for everyone else, so that only one person could edit at a time (ADR-0311).
- A conversation in which nobody else wrote can be marked unread: it is shown bold and counted among the conversations with unread messages until it is opened or marked read; before, **Unread** answered with an error (ADR-0303). **API:** `DELETE /api/conversations/{id}/read` no longer answers 400 for a conversation with messages; conversations and the answers of `PUT` and `DELETE /api/conversations/{id}/read` carry `markedUnread`.

## 0.23.3 — 2026-12-10

### Added

- A direct message refers to a page, a task, an album, a picture or a whiteboard: the paperclip beside the field to write in searches what one may read and writes a reference into the message, which every person in the conversation sees as what they may read of it, or as *not available* (ADR-0304). **API:** a message's text may hold `[[item:<id>]]` and `[[file:<item>/<file>]]`.

### Fixed

- Every reaction to a direct message is taken, whatever a keyboard, a browser or a proxy does to its emoji: the page sends a reaction by its ASCII name, and the server also takes an emoji that arrives encoded twice or read as Latin-1. **API:** `PUT` and `DELETE /api/conversations/{id}/messages/{message}/reactions/{reaction}` take a name such as `heart`; `GET /api/conversations/reactions` lists the names as `names` (ADR-0302).

## 0.23.2 — 2026-12-10

### Added

- Conversations are read and unread per person and survive a reload: the list of conversations counts each one's unread messages and marks it read or unread, the tile *Conversations* says how many messages are new and the module behind the nine dots how many conversations hold unread ones, and an open conversation is read while it is in view. A new message reaches the bell live, names who wrote and leads to its conversation; once read there it no longer counts as unread in the bell or the digest, and opening a conversation or a day is no longer told (ADR-0303). **API:** `PUT` and `DELETE /api/conversations/{id}/read`, `GET /api/conversations/unread`; conversations carry `unread`, a notification of a message carries `conversation`; `GET /api/me/watches` leaves out conversations.

## 0.23.1 — 2026-12-10

### Added

- The user manual has a chapter **Connectors**: setting one up, syncs, dry runs and their reports, the mapping of fields, and a section for each kind — CKAN, JSON, OpenAPI, Git, the highlights of a reading service and Atlassian Cloud. The connectors' card under Administration and each connector's heading link to it, to the section of its kind, and the settings explain the room, the interval and the dry run.

### Fixed

- A reaction to a direct message is taken with or without the emoji's variation selector, so the heart is no longer refused when a browser, keyboard or proxy drops it; it is kept in the form `GET /api/conversations/reactions` lists (ADR-0302).

## 0.23.0 — 2026-12-10

### Added

- People write to each other directly, outside every room: `POST /api/conversations` opens the conversation of a set of people, `POST /api/conversations/{id}/messages` writes into it, and only its participants read it, the installation's administrators included. A holder of the new system role `inspection` reads a conversation only with a reason, which the event log and the audit trail keep, and keeps one from the retention rules; administrators set how long messages and the conversations of people without an account are kept, removed for good every night (ADR-0302). **API:** `/api/conversations`, `/api/conversations/retention`; `/api/me` carries `inspection`. **Operators:** the event log's format is version 78. People change and delete their own messages and react to any, and an open conversation receives new messages as they are written. In the web UI, the tile *Conversations* behind the nine dots and on the start page lists one's conversations and opens new ones; holders of `inspection` find a page *Inspection*, and the administration has a section *Direct messages* for the retention rules. **API:** `PUT` and `DELETE /api/conversations/{id}/messages/{message}`, reactions under `.../reactions/{reaction}`, `GET /api/conversations/live` (server-sent events), `GET /api/conversations/people`.

## 0.22.4 — 2026-12-10

### Added

- A reader hides a whole album folder, with every folder and picture below it, from their own timeline, On this day, the map, Places and People: **Hide folder** in the folder, **Show folder again** there or under **Hidden folders** in the view **Hidden**; **Hide** also stands on every picture's card. **API:** `PUT /api/album/folders/hidden`, `GET /api/album/hidden/folders`; `GET /api/album/folders` carries `hidden` and a listed picture `hiddenFolder`. **Operators:** `OT_BUDGET_FOLDERS_HIDDEN` (1000) bounds the folders one person hides (ADR-0297).
- The picture editor straightens a picture by up to 45 degrees without empty corners, offers looks (warm, cool, vivid, faded, black and white, sepia) and warmth, carries the faces found on the picture and their names into the new version, and saves a picture larger than 16 megapixels whole where the browser can draw it (ADR-0299).
- The album's places are named in German, English, French or Italian as the reader reads, for larger towns and every region, and found by their names in all four; the view **Places** lists the towns by region, a region shows all its towns' pictures, the credit names the list's date, and a collection's rule may name towns. **API:** `lang` and `region` on `GET /api/album` and `/api/album/towns`, whose towns carry `regionKey` and which answers `date`; a collection's rule takes `towns` (ADR-0300).
- With `OT_ALBUM_LINKS=on`, whoever may edit a folder or collection of the album shows its pictures to people without an account by a link (**Links…**): the page at `/s/{secret}` shows the pictures as the link's maker reads them, made anew, without names, places, labels or people and never a protected picture; a link ends by itself after 30 days unless said otherwise (at most 365), may ask a password and may offer the files without what they tell about themselves; administrators list and end every link. **API:** `GET`/`POST /api/album/links`, `DELETE /api/album/links/{id}`, public `GET /api/public/album/{secret}` with `/unlock`, `/{file}/thumbnail` and `/{file}/original`. **Operators:** off by default; a proxy in front must let `/s/` and `/api/public/album/` through; `OT_BUDGET_ALBUM_LINKS` (50) and `OT_BUDGET_ALBUM_LINKS_TOTAL` (2000) (ADR-0295).

### Changed

- The album shows its views and a tree of folders in a column on the left: **Library** lists the views, **Folders** every room with its folders and collections, found by name and opened from any view; pictures and folders are dragged onto a folder of the tree, and the folders below the open one are shown there, no longer again as tiles above the pictures. What is done stands in one place each: above the pictures **Present**, the menu **Add**, **Choose several** and the menu of the open folder; on a card one menu with Copy, Export, Hide, Rename and Delete; for chosen pictures the less frequent actions under **More**. The first view, **All pictures**, leads to the top of the folders, and the introduction above the album is gone (ADR-0301).

## 0.22.3 — 2026-12-04

### Added

- One hides pictures from one's own timeline, On this day, the map and People, in the viewer or for chosen pictures, and finds them under the album's view **Hidden**; they stay in their folders, collections and favourites, and nobody else's album changes. **API:** `PUT /api/album/hidden`; `GET /api/album`, `/api/album/months` and `/api/album/places` take `hidden=off` or `hidden=only`, and a picture listed carries `hidden`. **Operators:** `OT_BUDGET_PICTURES_HIDDEN` (50000) bounds the pictures one person hides (ADR-0292).
- The album's view **Places** groups the pictures by the town they were taken in, under their countries, with how many each holds; the search finds pictures by their town and region, and the viewer names the town. The names come from a list of the world's towns the server carries (GeoNames, CC BY 4.0), so no photo's place is sent anywhere. **API:** `GET /api/album/towns`; `GET /api/album` takes `town`, and a picture listed carries `town` (ADR-0293).
- Whoever may edit a JPEG, PNG or WebP picture edits it in the viewer with **Edit…**: cut it, freely or in proportions, turn and mirror it, and change its brightness, contrast and saturation; it is saved as a new version of the picture, which keeps its time, place and camera. **API:** `POST /api/items/{ref}/attachments` takes `edit=1` with `sourceItem` and `sourceAttachment` of the version edited (ADR-0294).

### Changed

- A word of a username finds the items that person created or changed, not only those they created, in the search, among the suggested people and on the starmap, whose panel also names who changed an item; choosing a suggested person opens `contributor = "…"`. **API:** `GET /api/people` counts the items a person made or changed; a starmap node carries `contributors` (ADR-0291).

## 0.22.2 — 2026-11-30

### Added

- People who may not create rooms ask an administrator for one: **Ask for a room** on the overview of rooms, with a proposed key, a name and a purpose; administrators approve under Administration → Rooms, which creates the room and makes the requester its room administrator, or reject with a reason, and allow requests beside the account requests (ADR-0286). Deleting an account withdraws its waiting requests. **API:** `/api/space-requests` asks, lists, approves, rejects and withdraws; `PUT /api/settings/access` keeps a field left out; `/api/me` carries `spaceRequests` and `spaceRequestsOpen`; MCP `request_space` and `list_space_requests`. **Operators:** `OT_BUDGET_SPACE_REQUESTS` (100) and `OT_BUDGET_SPACE_REQUESTS_PER_ACCOUNT` (3) bound the waiting requests; the event log's format is version 77.
- **Share** on an item's page shows its link to pass on by chat or e-mail: copied with one press, sent in a new mail, or handed to the device's sharing. The link opens the item only for those who may read it, and an item's link now survives signing in with single sign-on (ADR-0287).
- The requester of a room is told of the decision: an approval or a rejection appears among their notifications, linking the room or their requests, and reaches their channels through the digest; who decided is not named (ADR-0286, ADR-0289).
- The administrators are told of a new request for a room: it appears among their notifications with the requester, the key and the name, linking the administration, and reaches their channels through the digest (ADR-0286, ADR-0290).

### Fixed

- A view opened by a link starts at the top of the page; before, an item opened from a scrolled start page or list started as far down, without its title and buttons. Back and Forward return to where one was, and editing, the item beside and changes on a page leave it where it is (ADR-0288).
- Back and Forward also return to where one was in planning, on boards, in the calendar, the label map and the PDF reader, and after connecting an engine or an identity, in browsers without the Navigation API: these views no longer drop the mark of their history entry when they rewrite their address (ADR-0288).
- The manual's pictures of a page and of the planning view show them from their top: the page with its title, its key, type and state and the buttons above its text, the planning view with its heading; before, they started further down. The picture of a process engine's settings shows them whole, no longer covered at their top by the top bar.

### Removed

- The shop is gone from Orbithek: the module **Shop** and its tile on the start page, ordering, orders and approvals of a process engine, maintaining a catalogue as `shop-catalogue` and `shop-product` items and publishing it, the field of an order form that searches a directory, and **Set up the types** on an engine's page (ADR-0285). The shop is Atlas's again, and Atlas reads the texts of its products from Orbithek's pages, as before. Items of the two types and their types stay as they are and may change their type now; a connection made for an engine's shop goes on working for its tasks. **API:** the routes under `/api/engines/{id}/shop/`, `/api/items/{ref}/shop/document`, `/api/items/{ref}/shop/publish` and `/api/shop/types` and the parameter `shop=1` of `/api/engines/{id}/connect` are gone.

## 0.22.1 — 2026-11-30

### Security

- An import from Jira leaves out a comment the source shows only to a role or a group, and an internal note of a service project, and names it in its report; before, such a comment arrived as one every reader of the item reads (ADR-0023, ADR-0280).
- An import from Jira leaves out an issue under a security level of the source and names it in its report; before, it arrived as an item everyone who reads the space reads (ADR-0023, ADR-0280).
- An import takes for a comment of the source only one it wrote itself, so a comment a person wrote cannot be overwritten by a later run; and the history file of an issue tells the values of status, assignee and the like, of other fields only that they changed (ADR-0023, ADR-0280).

## 0.22.0 — 2026-11-30

### Security

- Asking for an account is answered the same whether the username is free or in use, so the sign-in page tells nobody who has an account; a request for a username in use is not kept and is noted in the audit trail. **API:** `POST /api/signup` no longer answers 409 (ADR-0278).
- An SVG uploaded as a logo, a start picture or a room's icon must be a drawing: one with a script, an event handler, foreign content, a document type, a reference to something outside itself, a root outside the SVG namespace or an element of HTML is refused. Pictures already stored are served in a sandbox as before.

### Added

- An item changes its type and stays the item: **Change type…** on its page, `PUT /api/items/{ref}/type` and the MCP tools `plan_type_change` and `change_type` (ADR-0267, #454). A change is refused when the new type's workflow lacks the item's state (ADR-0273).
- The album shows a picture larger while the mouse rests on it (#455).
- A person puts their rooms in an order of their own, by dragging a tile or with Ctrl+Shift and an arrow key; it is kept with the account (ADR-0268, #456). **Arrange** shows arrows that move a room on a touch screen, and **Reset order** goes back to the order the rooms come in (ADR-0277).
- The trash keeps items for a period administrators set, off until they do: overdue items are removed for good every night; a room's trash says until when each entry is kept (ADR-0270).
- A room's administrators set how long its own trash keeps items — as the site does, for a period of its own, or until someone deletes them — and an entry is marked in its last days, with a notice on the room's page. **API:** `GET` and `PUT /api/spaces/{space}/trash/retention`; entries of `GET /api/spaces/{space}/trash` carry `until` and `soon` (ADR-0276).
- A list holds lists: Tab and Shift+Tab move a list item or a task a level, up to six; Markdown, imported pages and the PDF, Word and Markdown exports keep the levels. **API:** a list item or a task may carry `indent` (ADR-0271).
- A master key protects the keys at rest: with `OT_MASTER_KEY` or `OT_MASTER_KEY_FILE` every item's key is stored encrypted, and the data directory does not open without it; `orbithek master-key` makes one (ADR-0272). A backup made by the server is read with its passphrase alone, also under a master key (ADR-0274).
- An import from Jira or Confluence brings what was said and attached: comments become comments that name their author and time in the source, attachments become files of the item, and the source's history — an issue's changelog, a page's versions — a text file beside them. A run again brings only what is new (ADR-0023, ADR-0280).
- **API:** the description at `/api/openapi.json` says what nearly every route takes and answers — 260 routes name their answer and 116 their request, where 15 did (ADR-0282). No route answers differently.

### Changed

- The history names each change in the reader's language, in the list and in its filter.
- **+ New** is offered to administrators and to whoever edits some room; a person who may create nowhere is no longer led to a form that cannot be sent.
- README, the security policy and the agents' guide say what the project is now: in beta — usable, while interfaces and formats may still change between releases; fixes go out with the next release.
- Closing a dialog returns the focus to where it was, in every dialog of the app (ADR-0281).
- The server starts faster with a long history: the log is decoded on every core — in a measurement with 100,000 events about a third less on four cores (ADR-0283).
- On a phone and a tablet, what is pressed is at least 44 pixels high, a field no longer makes the browser zoom in, the form above a kanban and the album's export menu stay on the screen, and dialogs fit between the browser's bars (ADR-0284).

### Fixed

- An import run again no longer writes an unchanged issue with a date and time field a second time.

## 0.21.7 — 2026-11-28

### Security

- A sign-in attempt is counted before its password is checked, so parallel attempts no longer pass the limit; wrong current passwords count too (#442).
- A suspended account's calendar feed and live streams end (#443).
- Connectors, Git files and process engines connect only to the addresses that were checked (#444).
- What one may not read answers as what is not there, in keys, trees and queries (#445).
- A change made with a session is taken only from the server's own pages (#446).
- Making a token and changing the mail address ask for the password again. **API:** `POST /api/tokens` needs a session and the password; a token no longer makes a token (#447).
- A room's own types cannot take the names the server defines types under (#448).
- Reading a calendar with recurring events and converting deeply nested Markdown are bounded (#449).
- A connector's credential goes only to its saved source; what an administrator has the server try is in the audit trail (#450).
- Smaller hardenings of address checks, MCP path arguments and sign-ins in progress (#451).

### Added

- A room's trash lists what was moved there, so it is found again (ADR-0021, #426).
- Search compares a letter with a diacritic as the letter without it (ADR-0265, #430).
- A process is placed on a live whiteboard; `/metrics` counts live whiteboards (#437).
- An item is shown where it is made, and a signing key is replaced, from the UI (#438).
- Who holds a process engine's task is a user field of its item (#439).
- The API's description holds request and response schemas, derived from the handlers' types (#440).
- The shop shows what an order's position waits for, withdraws one position and shows a catalogue's logo (#441).
- The browser's tab is named by the view and the instance (ADR-0266, #452).

### Changed

- A failed request is worded for the reader: the kind of failure in their language, people by name (ADR-0017, #427).
- Taking back a system role, a group membership or an assistant's approval asks first (#428).
- What the caller may not do is not offered: copying, commenting on a passage, a new task, importing notes (#429).
- Questions are asked in the app's own dialogs; their buttons say what they do and mark what cannot be undone (#432, #433).
- What is typed is kept when a page is drawn again; a status message comes into sight (#434).
- One action has one name: sign in, assign to me, move to trash, one Cancel (#435).
- Dates, loading and saving are written the same way in every view (#436).

### Fixed

- A password change for an account deleted meanwhile no longer stops the server from starting (#420).
- Copying or restoring an item leaves behind slides no text shows; a kept slide is told from its folder's picture by its file (ADR-0260, #421, #422).
- A far offset in the album, a reset link for a suspended account, and a reset link that vanished (#423).
- The editor sends what was typed last when it is left; Back after Done does not open it again (#424).
- A username taken again inherits no mentions; a role granted during a deletion is taken back (#425).
- A committed binary and seven unused catalogue texts are removed; the Markdown guide is corrected on table cells (#431).
