# AGENTS.md

Operational guide for AI coding agents working on Orbithek.
This file follows the [agents.md](https://agents.md) convention;
[`CLAUDE.md`](CLAUDE.md) points here.
It is the single source of truth for how agents work in this repository — do not duplicate its guidance elsewhere.

> **Read this whole file before writing anything.** The decisions recorded in the ADRs shape every line of code; what is built on them is described below.

---

## What this project is

Orbithek (called wikiwikibangbang until ADR-0153) is an open-source application written in **Go** that unifies **knowledge** (wiki pages, page tree, versions, comments) and **work** (issues, fields, workflows, boards, queries) in **one data model**.

The core idea is recorded in [ADR-0001](docs/adr/0001-unified-item-data-model.md): every piece of user-generated content is a typed **item** with properties, an optional document body, an optional workflow and typed relations.
Pages and issues are item *types*, not separate systems.

**Current state:** beta — usable and in use, released as 0.x versions; interfaces and formats may still change between releases.
The core of the module is `internal/item`, the item model with lifecycle and permissions (ADR-0001, ADR-0020 to ADR-0022); `internal/migrate` is the import engine (ADR-0023); the project's self-checks (ADR consistency, DCO rule) live beside them.
The item store persists to an event log on disk (`internal/wal`, `internal/storage`; ADR-0008, ADR-0025): every command is fsynced before it takes effect, and startup replays the log.
Item content is encrypted with a key per item; purge and redaction destroy the key (ADR-0026).
Authentication exists (`internal/auth`; ADR-0013, ADR-0027): local accounts, sessions and API tokens;
the first start creates an administrator; security events go to a persisted audit trail (ADR-0029), a hash chain whose newest link the log lines witness (ADR-0123);
OpenID Connect single sign-on is optional (ADR-0030);
administrators decide whether a first sign-in creates an account or only identities linked to an account sign in (`site.SignIn`), and a person links their existing account to an identity at a configured provider after giving the password again, which administrators may remove (`IdentityLinked`, `IdentityUnlinked`, `/api/me/identities`, `assets/identities.js`); a linked Google account offers its calendars, connected with Google proposing that account (`login_hint`, `linked=1`; ADR-0229).
The single binary `cmd/orbithek` opens the data directory and serves the web UI, a liveness probe, the authentication API and the item API (ADR-0028, described at `/api/openapi.json`);
a route that names the Go types of its request and response (`Route.Request`, `Route.Response`) has their schemas in that description, derived from the types (`internal/server/schema.go`, ADR-0011) — name them when adding or changing a route, so the description grows with the code: the tests of `internal/server` hold every exchange they make against these types, and fail a route that takes or answers JSON without naming them (ADR-0282);
it is released for every common platform and as a container image (ADR-0024).
A buildless web UI (`internal/web`, ADR-0031) runs on top of the API;
bodies are edited with ProseMirror, vendored as one pre-built bundle (ADR-0032);
a list holds lists: a list item or a task stands `Block.Indent` levels below the first level of its list, 0 to `MaxListIndent`, an item belonging to the nearest item before it of a lower level (codec version 76, `indent` in the API and MCP); Tab and Shift+Tab move the chosen items a level (`indentList`, `indentedBy` in `assets/editor.js`), numbered items count by level with CSS counters, and Markdown in the browser and on the server, imported pages, and the PDF, Markdown and Word exports keep the levels (proposed, ADR-0271);
Markdown pasted or inserted through a dialog becomes blocks of the body in the browser, a table's cells keeping their formats (ADR-0214), never stored as Markdown (`assets/markdown.js`, proposed, ADR-0133);
a table is copied as an HTML table carrying its block in `data-pm-table`, taken back whole when its cells show the same text, and a table pasted from elsewhere is read from its cells with their formats and column widths (`tableDOM`, `tableFromDOM` in `assets/tableparts.js`, proposed, ADR-0236);
chosen cells — dragged across, or whole rows, columns or all — are formatted and coloured together, copied, cut and emptied, and cells pasted into a chosen or edited cell fill the table from there, growing it (`subTable`, `pasteCells`, `gridFromText`, ADR-0236);
the text of a cell and of every block of text but code takes a colour in one of the eight tones and a named size, marks `color` and `size` whose `Mark.Value` holds the tone or size (codec version 68 for paragraphs, 69 for headings, list items, tasks, quotes and panels; `item.TextSizes`, codec version 64, Word and PDF keep them, Markdown not; ADR-0238);
drawings are made with Excalidraw on a page of its own with a looser content security policy and stored as PNG attachments that carry their scene (ADR-0053).
The album lists the pictures of every readable item; inserting one copies it into the edited item (ADR-0054);
copies carry their source and learn of a changed original (ADR-0055).
The album is also a photo library (ADR-0177): an upload records what a picture tells about itself — capture time, place, camera, exposure, read from EXIF by `internal/photo` — as `Attachment.Photo`, sealed (codec version 45);
thumbnails are made on demand and kept in memory only (`ThumbnailPixels`, `ThumbnailWorkers`, `ThumbnailCacheBytes`);
the album shows pictures in folders, on a timeline (`order=taken`, `/api/album/months`), as one's own favourites (`PictureFavouriteSet` in the accounts journal), as memories of the same day in earlier years and on a map drawn by the UI (`/api/album/places`) over tiles the server fetches from `OT_MAP_TILES`;
pictures are chosen many at once and labelled, moved, deleted or downloaded as one ZIP archive (`/api/album/zip`);
a person hides pictures from their own timeline, memories, map and people, in the viewer or for chosen pictures, and finds them in the view *Hidden*: `PictureHiddenSet` in the accounts journal, kept as favourites are, `PUT /api/album/hidden`, the album's `hidden=off` and `hidden=only`, folders, collections and favourites showing them marked, nobody else's album changed (`PicturesHidden`, not offered over MCP; ADR-0292);
a whole folder is hidden the same way, with what lies below it: `FolderHiddenSet` in the accounts journal, `Session.InFolders` walking the containment tree when the album is listed, `PUT /api/album/folders/hidden`, `GET /api/album/hidden/folders`, a listed picture's `hiddenFolder`; **Hide** also stands on every card, and the view *Hidden* lists the hidden folders (`FoldersHidden`, not offered over MCP; proposed, ADR-0297);
with `OT_ALBUM_LINKS=on` a link shows a folder or collection to people without an account (ADR-0295): links live in the accounts journal as tokens and feeds do (`internal/auth/albumlinks.go`: secret `otalb_…` kept as a hash, optional password, an end, `AlbumLinkCreated`/`Revoked`/`Opened`, budgets `AlbumLinks` and `AlbumLinksTotal`); the public routes (`internal/server/api_albumlinks.go`, `/s/{secret}` serving `linkpage.html`, `/api/public/album/…`, each in `publicAPI`) read through `Store.As(maker)` at every request and narrow it further (`linkPictures`: newest versions, never a protected file, `Session.FileProtected`), give thumbnails made anew and originals only bared (`photo.StripMetadata`, time and turn written back, refused when a place or camera is left), never a video's file; a link ends on its day, by its maker or an administrator, with its folder's trash (`endLinksTo`) and its account; never an MCP tool;
the view *Places* groups the pictures by the town they were taken in, by country: `internal/gazetteer` names the town of a photo's place as the caller sees it, from a list of GeoNames the binary carries (CC BY 4.0, credited beside the names), so no place leaves the server and a place kept to its uploader names no town for anyone else; derived on each request, never recorded (`GET /api/album/towns`, the album's `town` and its search by town and region, `town` on a listed picture; ADR-0293);
the list (format 4) also names larger towns and every region in German, English, French and Italian (`gen -alternate`, `Town.In`, `Town.AllNames`), the album's `lang` naming them as the reader reads and its search finding every name; towns carry `regionKey` and the album narrows by `region`; a collection's rule may name towns (`CollectionRule.Towns`, a field `towns` the type gains when first used, `item` asking `internal/gazetteer`); `GET /api/album/towns` answers the list's `date` (proposed, ADR-0300);
in the folders view a picture, and every chosen one with it when it is chosen, is dragged onto a folder below the open one or above it in the trail and moved there as *Move* does (`dragged` in `assets/photoparts.js`, ADR-0184);
a move keeps the file's identity: every version, deleted ones included, goes to the folder with its ID, labels, notes, rule, photo data and author in one batch (`AttachmentMovedIn` sealed for the new item, `AttachmentMovedOut`, codec version 49, `POST /api/items/{ref}/attachments/{id}/move`), its content sealed again with the new item's key first (`storage.MoveAttachmentContent`), favourites kept by the file's first version and copies finding their original where it went;
a file a text shows, a protected file and a drawing with comments stay where they are, and the album says why;
not offered over MCP (`Session.PlanMove`, `Session.MoveFile`, ADR-0188);
files and ZIP archives exported from photo apps are unpacked in the browser (`assets/zipread.js`), and with `OT_PHOTOS_GOOGLE=on` and `OT_PHOTOS_ICLOUD=on` photos come in from Google Photos through its picker, without a grant kept beyond the import, and from shared iCloud albums through Apple's undocumented interface (`internal/photosource`);
an import may leave the place behind, emptied from the file's EXIF and its XMP dropped before it is stored (`photo.StripPlace`, `place=strip`), or keep it to the one who adds it, also later per picture: every other session reads the photo data without it and gets the file without it, downloads, archives, exports and copies alike (`PlacePrivate`, `AttachmentPlaceSet`, codec version 46, ADR-0178);
the map draws OpenStreetMap's tiles with its credit unless `OT_MAP_TILES` names another service or `off` (ADR-0179);
a photo's place is set or removed by hand by its item's editors, in the viewer, for chosen pictures or on a map, with suggestions from a Photon place search the server asks (`OT_GEOCODER`, by default photon.komoot.io, `off`; administrators turn it off under the album's settings, `site.Places`);
after that everyone but the uploader gets the file without the file's own place (`PlaceName`, `PlaceManual`, codec version 48, ADR-0181);
when a photo was taken is set by hand by its item's editors, in the viewer or for chosen pictures, to one time or shifted by a span (`assets/phototime.js`), or goes back to the file's own (`PUT`/`DELETE /api/items/{ref}/attachments/{id}/taken`, `TakenManual`, `AttachmentTakenSet`, codec version 54);
a picture or drawing is turned by quarter turns by its item's editors, in the viewer or for chosen pictures, its faces with it, and turned back to its file's orientation it is no longer turned by hand; its thumbnails are made turned and every JPEG, PNG and WebP given out carries the orientation in IFD0 of its EXIF, the stored file unchanged (`POST /api/items/{ref}/attachments/{id}/turn`, `photo.SetOrientation`, `OrientationManual`, `AttachmentTurned`, codec version 62, ADR-0231);
whoever may edit a JPEG, PNG or WebP picture edits it in the viewer — a cut, free or in proportions, quarter turns, mirrors, brightness, contrast and saturation, drawn in the browser (`assets/photoedit.js`, its parts in `assets/photoeditparts.js`, colours by its own pixel code since not every browser's canvas filters) — and uploads it as a new version with `edit=1`: the server checks it is a picture of the item's own (`checkEdit`) and `Attachment.Edited`, never persisted, makes `AddAttachment` take the photo data of the version edited as the editor sees it (`editedPhoto`: its time and place kept as set by hand, the new file's size, no turn, no faces), so a private place stays private for its uploader alone; at most 16 megapixels are saved, the most phones draw (ADR-0294);
the editor also straightens by up to 45 degrees within the largest box the turned picture covers (`straightenMatrix`, `straightenBounds`, `editMatrix`), offers looks and warmth (`LOOKS`, `adjust`), carries the faces of the version edited into the new one with their names (`moveFaces`, then `PUT …/faces`), and saves above 16 megapixels whole where the browser draws such a canvas (`canDraw`) (proposed, ADR-0299);
the stored file never changes, and every picture given out through `openFor` carries that time in its EXIF, written by `photo.SetTaken` without moving what the file holds;
a copy uploaded as given is accepted (`Attachment.AsGiven`), and a video keeps its own (proposed, ADR-0198);
HEIC is not taken.
Videos (MP4, WebM, QuickTime) are taken into the album and handled as its pictures, up to the budget `VideoBytes` with `VideoTransferSeconds` to upload or download (`video=1`): `photo.VideoType` tells them by their bytes, `photo.ReadVideo` reads time, place, duration (`Photo.Duration`, codec version 50), size and camera from the movie header by seeking, the browser takes a poster when it uploads one, sealed beside the video as `<id>.poster` (`PUT …/poster`, `storage.StorePoster`), moved, backed up and removed with it and served as its thumbnail, and a place is removed or kept private by reading its texts as zeros (`photo.VideoWithoutPlace`), streamed;
videos are not exported as pictures (ADR-0189).
Whoever may edit an item records sound into its files from the file list (`assets/recorder.js`, `assets/recorderparts.js`: `MediaRecorder`, Opus in WebM or Ogg, AAC in MP4, at most 30 minutes, nothing kept in the browser);
a file of sound alone is told by its tracks (`photo.AudioType`: WebM tracks, MP4 handlers, Ogg's first packet), so it is no video and not in the album, and files of `item.AudioTypes` are sent inline in parts and played in the file list;
nothing is transcribed (proposed, ADR-0219).
A sound plays in a text as a block of the kind `audio` (a sound file of the item with a plain caption, `item.AudioTypes` only, codec version 61);
the editor's *Insert…* offers a sound file and, where the browser can record, a dialog that records at once (`audioView`, `recorderControl` with `prefix` and `autostart`), so the daily view records into today's note too;
removing the last block that plays a file asks whether to delete the file too, a removal kept out of the undo history (`playsElsewhere`, `files.remove`);
Word names it, PDF plays it, Markdown links it (proposed, ADR-0224).
A video is a slide that plays from the presentation's state (`playing`), with sound in the presentation window only and neither zoom nor laser;
Google Photos (`=dv`, poster `=w1600-h1600`) and shared iCloud albums (largest video derivative, poster frame as poster) bring videos within `VideoBytes` (ADR-0192).
A person puts their spaces in an order of their own, kept with the account (`SpaceOrderSet` in the accounts journal, `Accounts.SetSpaceOrder`, `PUT /api/me/spaces/order`, keys of spaces one holds no role in left out); `GET /api/spaces` lists the spaces in it, the others after them, so every choice of a space follows; favourites stay first (ADR-0145), and a tile or row of the overview is dragged, or moved with Ctrl+Shift and an arrow key, among those of its kind (`orderedSpaces` in `assets/spaceorder.js`; not offered over MCP; proposed, ADR-0268).
Anyone signed in asks for a room while administrators allow it (`site.Access.SpaceRequests`): a request is a system object of the item journal, never an item — `SpaceRequested`, `SpaceRequestApproved`, `SpaceRequestRejected`, `SpaceRequestWithdrawn` with the field `request` (codec version 77) — whose key is checked for its form only (D10); approving records the approval, `SpaceCreated` and `RoleGranted` in one batch (`Store.ApproveSpaceRequest`), waiting requests are bounded per account and in all (`SpaceRequestsPerAccount`, `SpaceRequests`), and `RevokeAll` withdraws a deleted account's waiting requests (`internal/item/spacerequests.go`, `/api/space-requests`, MCP `request_space` and `list_space_requests`, `spaceRequestsCard` and `spaceRequestsBox` in `assets/app.js`; ADR-0286).
Direct messages are items in a room set apart, whose purpose is `conversations` (`SpaceCreated` with `purpose`, codec version 78), in nobody's list of rooms: everyone signed in is an editor there and nobody a room administrator, the installation's administrators included, no generic command changes an item there, and the guards of ADR-0040 and ADR-0058 do not act there (`Store.isConversationRoom`); a conversation is restricted to its two to 20 people and its messages are comments on a child item per day (`Session.OpenConversation`, `Session.Say`); the system role `inspection` reads one only with a reason, recorded as `ConversationInspected` and in the audit trail, and holds it (`ConversationHeld`, `ConversationReleased`), none of which reaches the feed or the history; `site.ConversationRetention` removes days and orphaned conversations by trashing and purging them every night at 05:00 (`Store.ExpireConversations`, `server.ExpireConversations`); one edits or deletes one's own message and reacts to any (`Session.EditMessage`, `Session.DeleteMessage`, `Session.React`, `MessageReactionAdded`, `MessageReactionRemoved`), and `server.ConversationHub` tells each participant's stream which conversation changed, never what; routes under `/api/conversations`, not offered over MCP; the web UI is `conversations.js` (`#/conversations`), `conversationadmin.js` (`#/inspection` and the administration's retention card) and `conversationparts.js` (proposed, ADR-0302).
Read and unread are per person: `ConversationRead` in the accounts journal keeps the item event up to which each person has read each conversation, moving either way (`Accounts.SetConversationRead`), and a message by someone else after it is unread, while one where nobody else wrote is kept unread by hand (`unread` on the record, `markedUnread` in the API) (`Session.ReadConversations`, `Session.ConversationReadMark`, `PUT` and `DELETE /api/conversations/{id}/read`, `GET /api/conversations/unread`); in the bell only messages of the room are told, each naming its conversation (`Notification.Conversation`) and seen once its conversation is read (`Session.IsSeen`), and each page keeps one stream of `/api/conversations/live`, passed on as the window event `orbithek:conversation`, that counts the bell and the badges again (proposed, ADR-0303).
The search finds a message for the people of its conversation as it finds any comment, and a hit in the room of direct messages names its conversation, the other people and the day (`hitConversation` in `internal/server`, `conversation` on a hit of `GET /api/search`), so the suggestions, the results and the palette lead to `#/conversations/{id}?day=…&message=…`, which marks the message (`hitConversation` in `assets/conversationparts.js`; proposed, ADR-0305).
The requester is told of the decision: `SpaceRequestApproved` and `SpaceRequestRejected` become a notification of the request's requester, with no item and no actor, derived in `Session.scan` before events without an item are left out (`spaceRequestAlert`), so the bell, the unread count and the digest carry it (`notificationRow` in `assets/app.js`; ADR-0289).
A new request tells the installation's administrators the same way: `SpaceRequested` becomes a notification of whoever holds the system role `admin`, but the requester and accounts made after it, naming the requester as actor and linking the administration (`spaceRequestAlert`; ADR-0290).
A collection is deleted from the album alone, into the trash (ADR-0193).
The mouse resting on a picture of the album for `PREVIEW_DELAY` shows it larger beside its card, from the thumbnail of 1600 pixels, placed by `placePreview`; for a mouse only, and gone when the pointer leaves, a key is typed or the page scrolls (`assets/hoverpreview.js`).
A folder is moved from the album with what it holds, into a folder or to the top of a room, by the item's move: *Move folder* offers the places (`folderTargets`), and a folder is dragged onto a folder or the trail (`folderDrop` in `assets/photoparts.js`);
into another room after a warning (ADR-0200).
A folder or collection keeps an order of its slides set by hand, the first versions of its stacks (`Item.PictureOrder`, `PicturesOrdered` in the field `order`, not sealed, codec version 52): whoever may edit it moves pictures before another or to the end (`PUT /api/album/order/{ref}`, cleared with `DELETE`, `Session.PlacePictures`), stacks a caller does not read keeping their places;
`GET /api/album?order=slides` lists pictures in that order, the rest by name (`item.ComparePictureNames`), with `ordered` and `orderable`;
the album shows it on choosing *Order of the slides* and the presentation always, and pictures are dragged into it in the album and in the presenter's strip (`orderDrop`, `moveWithin` in `assets/photoparts.js`);
not offered over MCP (ADR-0195).
Faces (ADR-0194) are found in the browser with the vendored face-api (`assets/faces.js`, `assets/faceparts.js`, `vendor/face-api.js`, `vendor/face-models/`);
their boxes and names are `item.Face` on a picture version (`AttachmentFacesSet`, `SetPictureFaces`, `People`, the album's `person=`), and, only while administrators turn recognition on (`site.Faces`), their 128-number vectors are kept in `<id>.faces` companion files (`storage.StoreFaceVectors`), never backed up and forgotten as a whole when it is turned off;
the server compares them for suggestions (`api_faces.go`).
Duplicates (ADR-0196, proposed) are found by the file's SHA-256 and by how a picture looks: a 64-bit difference hash of the picture turned upright (`photo.Fingerprint`, `assets/fingerprint.js`, held together by `internal/web/jstest/fingerprint-vector.json`), made by the server when it stores a picture and kept sealed as `Attachment.Fingerprint` (codec version 53), made for older pictures as they are compared, at most `FingerprintReads` per request, and kept in memory by SHA-256;
pictures look the same within `photo.SimilarBits` bits and 2 % of proportions;
before files are added to a folder or a collection the browser asks `POST /api/album/duplicates` (at most `DuplicateChecks` files) and lets the person skip duplicates, ticked by default (`assets/duplicates.js`);
the view deletes them all at once after a warning, one picture of every set of the same file staying (one a text shows or the reader may not delete, else the largest, else the oldest) and pictures that only look the same only when ticked (`assets/duplicateparts.js`);
the view *Duplicates* shows the groups `GET /api/album/duplicates` finds among the readable stacks, a copy and its original never one group;
not offered over MCP.
Every picture of the album exports as PNG or JPEG — the stored file when it is in that format, else converted in the browser from the download its reader makes anyway — and a drawing also as SVG, drawn from its scene by the drawing page in a hidden frame with its fonts embedded;
whoever sees a picture may export it, and nothing is added to the server (`assets/picexport.js`, ADR-0173).
The pictures the album shows — a folder, narrowed by its filters — are presented as slides ordered by name: the click opens a presentation window for the projector and turns the album's window into the presenter's, with the next slide, the speaker's notes, the time and every slide;
the two windows of one browser talk over a `BroadcastChannel`, step forward and back, zoom about a point of the picture and share a laser pointer and a black screen, nothing of it on the server;
a picture's notes are plain text kept on its stack's first version, so every version of a drawing shows them, written by whoever may edit its item (`PUT /api/items/{ref}/attachments/{id}/notes`, `AttachmentNotesSet`, codec version 44), sealed and scanned like every text (`assets/present.js`, `assets/present-parts.js`, ADR-0176).
A text shows a slide deck as a block of the kind `slides` (codec version 71, `Files` codec version 72) that keeps its slides as it was saved: copies of the pictures of an album folder or collection, made in the browser with their speaker's notes and kept as files of the item in `Files`, in their order, with the folder as its source in `Ref`, which is no reference, so the folder may go; the slides are shown files (`Block.shownFiles`), protected with their block and spared by clean-up, kept out of the album once a version showed them (`slideFiles`, `Session.PicturesWithSlides` for the item's own listing), a deck says when its folder's slides differ and is updated from it while editing, its presentation reads the slides it keeps (`deck`, `n`) and returns to the text (`back`), and exports name the deck (`assets/slidesblock.js`, `assets/slidesparts.js`, `export.SlidesName`, ADR-0260).
Whoever may edit a picture renames it from its card's menu: every live version takes the name in one event (`AttachmentRenamed`, codec version 47, `PUT /api/items/{ref}/attachments/{id}/name`), the extension and a drawing's marker are kept, copies in other items keep theirs, and the drawing editor names a new version after the drawing's current name, read from the download's `Content-Disposition` (`assets/filename.js`), instead of the caption (ADR-0180).
Every file of an item is renamed the same way from the item's file list, with *Rename* beside *Delete* for whoever may edit it;
the album and the list share `assets/rename.js` (`Session.RenameFile`, ADR-0182).
A PowerPoint presentation (`.pptx`, `.ppsx`) chosen under the album's *Upload* or dropped onto a folder becomes a folder of its own: the browser reads the slides' order, hidden slides, titles and notes from the file (`assets/pptx.js`, its own small XML reader over `assets/zipread.js`), draws each shown slide itself — `assets/pptxscene.js` resolves theme, master, layout, placeholders, text styles, shapes, pictures, tables and SmartArt into a scene, `assets/pptxdraw.js` lays out its text and draws it onto a canvas, charts from the values the presentation keeps for them (`assets/pptxchart.js`: columns, bars, lines, areas, pies, doughnuts, scatter and radar charts, and waterfall charts from the newer chartex parts), other chart kinds and undecodable pictures as grey boxes the import counts — or, chosen together with the slides exported as pictures, pairs those with the slides by the numbers in their names;
it uploads each slide named by its place and title and sets its notes as the picture's speaker's notes;
the presentation file never reaches the server, and nothing on the server is new (ADR-0186).
Pictures are added where one is: files chosen, dropped or pasted go into the open folder, or, in a collection or at the top, into a folder chosen each time (the folder listing says which are `editable`), each with the collection's labels;
**Add from the album…** copies or moves pictures into a folder, as its dialog's choice says (remembered in the browser, copy by default; ADR-0222); pictures dropped onto a folder are moved or copied as a menu where they land asks, Ctrl or Alt copying and Shift moving without it (ADR-0226), or gives them a collection's labels;
a change shows the album again as far as it was shown (`assets/album.js`, ADR-0187).
The album stands beside a column that lists its views (**Library**) and a tree of folders read as far as it is opened (`treeRows`, `treePath` in `assets/photoparts.js`); what is done stands in one row above the pictures — present, the menu **Add**, choosing several, the menu of the open folder — in one menu per card and, for chosen pictures, under **More**; the album opened to choose a picture keeps one column (ADR-0301). A collection keeps the folder its new pictures go into, for everyone who adds to it: an optional `folder` item field its type gains as its next version when first set (`PUT /api/album/collections/{ref}/folder`, ADR-0221).
Administrators set the corporate design (logo, colours, background, fonts, own stylesheet), kept in `site.wal` (`internal/site`, ADR-0052).
Full-text search scans the in-memory state through the permission check (ADR-0033).
An item changes its type and stays the item: one event names the new type, the properties it holds from then on — the values the new type's fields of the same name and kind take, and those given — and its state, which is kept: a state the new workflow lacks refuses the change (`RetypePlan.StateMissing`, ADR-0273), and an item without a state begins the new workflow at its first; the types the server gives a meaning (`keptTypes`) and managed, linked and access-request items keep theirs (`ItemRetyped`, codec version 75, `Session.PlanRetype`, `Session.Retype`, `POST /api/items/{ref}/type/plan`, `PUT /api/items/{ref}/type`, MCP `plan_type_change` and `change_type`, `retypeForm` in `assets/app.js`; proposed, ADR-0267).
Its comparison folds case, `ß` as `ss` and, for the Latin letters, a diacritic to its base letter (`appendFold`), as the browser's filter does; lists' filters and the query language's comparisons follow (proposed, ADR-0265).
A search also finds an item by its creator's username, derived from the log, never by a mail address or the display name (`Query.Names`, `itemHandlers.usernames`); the search at the top suggests the people who made readable items, and choosing one opens the query `creator = "…"` (`GET /api/people`, `Session.Creators`, ADR-0263).
Since ADR-0291 it finds an item by the username of anyone who made or changed it, as the query field `contributor` counts them (`Store.eachContributor`, `Store.peopleWords`); the people suggested are counted by what they made or changed (`Session.Contributors`) and lead to `contributor = "…"`, and a starmap node also carries the others who changed it (`StarNode.Contributors`).
A search field is placed in a text as a block of the kind `search` (codec version 73) that keeps what it searches — a room (`Space`, none for the item's own) or, by `Scope` `page`, `tree` or `below`, a page alone, the page with every page below it or the pages below it only (`Ref`, none for the item itself, mentioned so it stays) — and no item; `GET /api/search` narrows to a page with `within` and `scope` (`Query.Within`, `Query.Scope`), every reader's browser shows the hits below the field, the reader may choose another scope that is not kept, and exports name the field (`assets/searchblock.js`, `assets/searchparts.js`, `export.SearchName`, ADR-0264).
A search field also keeps a label and a type its hits carry (`Label`, `ItemType`, codec version 74), chosen in its dialog, narrowing every scope and not changed by readers; the search reads them as `label` and `type` (ADR-0264).
Every item carries comments, held as events on the item and erased with it (ADR-0035).
A board shows the items of one type in a space as columns of workflow states and moves them by transitions;
it is a view, not a stored object (ADR-0036).
Behind a reverse proxy, forwarded headers count only from the addresses in `OT_TRUSTED_PROXIES` (ADR-0037).
Without a reverse proxy the server terminates TLS itself: `serve -tls-cert` and `-tls-key`, or `OT_TLS_CERT` and `OT_TLS_KEY`, name pairs of PEM files;
the name a client asks for (SNI) chooses the certificate, the first pair answers every other name, a changed pair is read again without a restart, and `healthcheck` trusts exactly those certificates on the loopback address (`internal/certs`, ADR-0242).
On request the server sends readers of plain HTTP to HTTPS and keeps them there: `serve -redirect-addr` (`OT_REDIRECT_ADDR`) answers GET and HEAD on a second listener with a temporary redirect to the host asked for and refuses every other method, and `OT_HSTS_MAX_AGE`, a number of seconds, sends `Strict-Transport-Security` with every answer to a request that arrived over HTTPS, never with subdomains or preload (`RedirectToHTTPS`, `WithHSTS` in `internal/server/transport.go`, ADR-0243).
The server's calls to process engines trust an organisation's own certificate authority on request: `OT_ENGINE_TLS_CA` names a PEM file added to the host's authorities for the reader of engines and the broker of people's connections, and for no other call the server makes; a file that cannot be used stops the server (`engine.TLSCAVar`, `engine.NewClientTrusting`, ADR-0245).
The commands that call a server, `mcp` and `healthcheck`, trust an organisation's own certificate authority on request: `-tls-ca` or `OT_TLS_CA` names a PEM file added to the host's authorities, never replacing them, a file that cannot be used stops the command, and nothing skips verification; `serve` does not read it (`certs.Roots`, ADR-0244).
The container image starts as root only to hand the data directory to `OT_RUN_AS` and gives root up before it opens anything (`internal/privdrop`, ADR-0038).
Space administrators may check a space's web links on demand when `OT_LINKCHECK=on`;
the checker never calls a non-public address (`internal/linkcheck`, ADR-0039).
Content that brings in sensitive data (passwords, keys, account numbers) restricts its item to the person who saved it, in the same batch;
a governance report per space lists sensitive, stale and implausible items (`internal/governance`, ADR-0040).
Indicators of data protection regulations (DSG, GDPR templates; kept in `site.wal`) hold an item open to its space as a draft that only editors read, until a second person releases it (ADR-0058).
Nine dots at the left of the top bar open the module switcher, as in the atlas console: Spaces, Tasks (open work across spaces) and Governance (every space's check).
Several people edit a body at once in a live session with block locks (`internal/collab`, ADR-0010).
Readers who follow the session are named in its presence as reading and show as faces after the editors (`Participant.Reading`); the browser compares a block with the server's in the form the editor gives it back (`serverForm` in `assets/live.js`), and a `set` of a block as it stands takes no lock (proposed, ADR-0311).
Administrators download encrypted backups of a running server;
`restore` brings one back (`internal/backup`, ADR-0034); `import -from backup` brings single spaces back into a data directory in use, skipping what it has and never bringing back what it deleted for good (`internal/restore`, ADR-0124).
The server also backs up on a schedule to a destination — a directory, WebDAV, S3-compatible storage, FTPS or SFTP — a full backup every 14 days, incremental ones that hold only appended bytes and new files in between — and keeps the newest versions;
the passphrase comes from the environment (`internal/autobackup`, ADR-0073).
Operational metrics are at `/metrics` for administrators and metrics-scoped tokens (ADR-0016).
AI agents reach the API through an MCP adapter, at `POST /mcp` or as the stdio command `mcp`, with exactly their caller's rights (`internal/mcp`, ADR-0012).
Hosted assistants such as Claude connect with OAuth: the MCP endpoint is a resource server and the server its own authorization server;
an administrator registers the assistant on the *AI access* page, each person approves it and may withdraw the approval, and its tokens count on `/mcp` only (ADR-0068).
Agents move an item with its subtree, below another item or to the top of a space, with exactly the browser's rights (MCP `move_item`, `POST /api/items/{ref}/move`, whose `parent` is an ID or a key and whose `space` follows from it when left out; proposed, ADR-draft-agents-move-items).
Administrators delete a space in two steps: into the trash, where it is out of everyone's sight and can be restored, then for good, which leaves tombstones and keeps the key taken (ADR-0069).
A room's trash lists the readable items the trash started from, newest first, with who trashed each and when, and restores or purges them (`Session.TrashOf`, `GET /api/spaces/{space}/trash`, `#/trash/{space}`; not offered over MCP; ADR-0021).
The trash keeps items for a period administrators set, off until they do (`site.TrashRetention`, `TrashRetentionSet` in `site.wal`, 7 to 3650 days): while it is automatic the server purges every day at 04:00, as the actor `trash`, the trash roots older than the period with what was trashed with them, at most 500 a run, items of a room in the trash left alone (`Store.Overdue`, `Store.EmptyTrash`, `server.EmptyTrash`, `GET`/`PUT /api/trash/retention`, `…/preview`, `…/run`, audit `trash.retention.change` and `trash.empty`); a room's trash says until when each entry is kept; not offered over MCP (proposed, ADR-0270).
Pages export as Word documents (`internal/export`, pure Go) and print as PDF;
tables of pages and lists of items export as CSV (ADR-0071); pages also export as Markdown, with their pictures in a ZIP archive, and agents read a page as Markdown over MCP (proposed, ADR-0131).
A type can carry catalog rules — url fields, unique and recommended fields, a periodic review with an owner — so a catalog kept in step with another system by agents or a synchronisation stays free of duplicates and has someone who answers for each entry;
items are found by a property's value (`where`, also in MCP) (ADR-0074).
A catalog space mirrors the interfaces of opendata.swiss on a schedule, with a dry run, keeping what was added here and withdrawing what the source dropped (ADR-0075);
it is the first of the connectors that keep catalog spaces in step with their sources, set up under Administration, each run on its own schedule, credentials from the environment (`internal/connector`, ADR-0077).
A connector reads CKAN or any JSON source by paths into its answer, writes its entries as items of a type it names and fills the type's fields from the source's values;
it reaches only public addresses unless `OT_CONNECTOR_ALLOW_PRIVATE=on` (ADR-0127).
The Atlassian import runs as a connector too, with the import's engine and origins, its items managed by the connector until an administrator cuts over (ADR-0128).
An OpenAPI or Swagger description, in JSON or YAML, offers its lists;
the one picked fills a JSON source's settings (ADR-0130).
A JSON source reads a long list by the next page's address, a page number or an offset (ADR-0135), and may read only what changed since its last run, withdrawing nothing then, with a full run after a restart, a change of settings, on request and every few days (ADR-0140).
A connector of the kind `git` mirrors a folder of a Git repository as a tree of pages: goldmark parses the Markdown and `internal/markdown` makes the blocks;
`internal/gitrepo` reads GitHub, GitLab, Bitbucket, Gitea and Forgejo;
a page is written only when its file changed, the Markdown kept in its origin;
with `OT_GIT_FILES=on` an editor inserts one Markdown file into a text as a page below the item, shown whole, following its branch every hour or pinned to a commit (`internal/connector/files.go`, `Session.Mirror`; proposed, ADR-0138).
Each data set with interfaces is one catalog page, written from everything the source says and replaced by every run;
notes are comments (ADR-0080).
Reads of the store run side by side; what they remember for later reads (the sensitive data scan per item, each person's findings for the bell) is guarded on its own and holds no content;
listings copy only their page; `go test -tags scale -run TestScale ./internal/server/` measures a catalog of 10 690 entries (ADR-0081).
Whoever may edit an item protects it from its page for people and groups, for reading and editing or for editing only (ADR-0078);
the task list shows each task's labels, links those of kanbans, and filters by labels at the right.
A kanban (ADR-0060) keeps columns of its own besides its workflow states, the fields its cards show and the order of cards per column;
a move to a state column is the workflow's transition, and an administrator may add a missing one to the type (ADR-0076).
Words or paragraphs of a body can be protected for people and groups: others read a placeholder that names who decides and may ask to read it;
the passage's text is sealed in the log with a key of its own, and only those who read every passage of an item change its text (ADR-0088).
Whole blocks — a heading with its section, a picture, a table, an embed, a diagram — are protected the same way, one protection per range (`Block.Secret`);
others read one placeholder block per range, and the files such blocks show, every version included, are given to the protection's readers only, nowhere else (album, starmap, impact, exports, copies);
the blocks are sealed with the protection's key, and erasing it deletes their files (codec version 38, `assets/protect.js`, ADR-0160).
A click on any veiled passage or block, an embedded item's too, explains it and asks for access in a dialog (ADR-0161).
The request becomes a task in the page's room, below the page, made by the server in the request's batch for one who may only read (actor `access-request:<requester>`): of a type with a workflow and a user field `assignee`, the ready-made task type defined if none can (`item.TypeTemplates`, `GET /api/types/templates`), assigned to the item's `owner` if they read it, else to the one who protected it, labelled `access-request`, restricted to those it concerns;
`SecretRequested` carries the task (codec version 39).
The owner answers requests too; deciding anywhere comments on the task and finishes it by its workflow, and finishing it while it waits declines;
the page's card links the task, and requests without one keep Grant and Decline there;
the list of ADR-0161 is gone (`assets/app.js`, `internal/item/accesstasks.go`, ADR-0162).
A system that copies items follows the change feed (`GET /api/changes`): every event on what it watches, in log order from a cursor, naming only items it may read now;
it checks its own grants at `GET /api/me/roles`, and a read token may watch (proposed, ADR-0121).
A text shows BPMN diagrams with bpmn-js, vendored as a viewer and a modeler bundle under the UI's own policy: a `.bpmn` file of the item (block kind `bpmn`), or the newest version of a process of a process engine such as atlas (block kind `process`), which the server reads with a credential from the environment;
administrators name the engines and may allow an operations view of counts per element (`internal/engine`, proposed, ADR-0129).
A drawing holds such processes too, as pictures in its scene;
a process of an engine is listed with its place in a text chunk of the saved PNG, and a page lays the live view over it (`assets/drawprocesses.js`, proposed, ADR-0142).
Such a block shows its diagram, its diagram and the description of its tasks and decisions, or the description only (block field `View`);
the description is read from the model in the browser (`assets/bpmndoc.js`, proposed, ADR-0143).
A text also shows forms and decisions of such engines: a form as it is saved, drawn by form-js as a preview that sends nothing (block kind `form`), and the newest deployed version of a decision, drawn by dmn-js at its table, with its model's other decisions and requirements graph (block kind `decision`);
form-js and dmn-js are vendored as bpmn-js is (`assets/engineviews.js`, proposed, ADR-0144).
A text shows the architecture sketch of a release of such an engine's application (block kind `architecture`): the newest release with a sketch, followed on every read, or a fixed one, with the layers chosen;
the server reads the SVG picture in the view the engine answers every caller alike and serves it as an image of its own address, refusing one that holds a script or reaches outside itself;
on atlas, the token's reach decides which applications are offered (`assets/architecture.js`, proposed, ADR-0146).
A form is chosen among those the steps of a process name and may show the list of its fields;
a start form (block kind `startform`) shows the form of a public start link, filled in beforehand where the editor chose with the reader's username or mail address or the page's title or address, and the server sends it to the engine's public route without the credential (proposed, ADR-0148).
The user tasks of an engine become linked tasks by rules an administrator sets on the engine's page under Administration and may try without changing anything (`assets/tasklinks.js`) — a filter by process, task and group, a space and a type, labels, the due date's field and the states an ended task goes to: every minute `internal/tasklink` reads the open tasks with `OT_ENGINE_<ID>_TASKLIST_TOKEN`, makes the item of a new one restricted to the synchronisation, in the same batch, and ends the item of one that is gone by its transition;
an item carries `Linked` and `LinkedFields`, the engine owns its title and those fields, and people may not finish it, restrict it, move it to another space or remove it while it is open;
each person connects their account to an engine by OAuth under *Account* (`internal/engineauth`), the connection and its sealed refresh token kept in `connections.wal`, which is not backed up (`internal/engineconn`);
each open linked item is read and edited by the connected people whose own task list at the engine holds its task, read with their grant every two minutes;
its page and the task dialog (`assets/taskdialog.js`) take it on, give it back and complete it at the engine with its form, and a card moved to a finished state opens the dialog;
with `OT_ENGINE_<ID>_EVENTS_TOKEN` the rounds follow the engine's feed of task facts, so a cancelled task is told from a completed one, its cursor in `taskcursors.json`, not backed up;
boards and pages say when an engine was last read; a task list in a text selects its tasks by a label or by a query (block field `Query`, codec version 37);
a rule may put who holds a task into a user field of its item, the account connected to the engine under the assignee's username there (`TaskRule.HolderField`, `Runner.holders`) (proposed, partial, ADR-0151).
An engine that offers connected systems is connected from its page with one approval at the engine: the server names itself by its client metadata document (`GET /api/engines/client-metadata`) and an Ed25519 key kept sealed in `connections.wal`, authenticates with signed assertions, and keeps the engine's system grant there under a subject no account has;
`engine.Reader` takes every credential the environment does not set from that grant, people connect through the document — silently, on the first page of a session, where the engine approved them beforehand and they have not ended a connection themselves —, a task that leaves a list read with the grant is ended only on the engine's word, and an item whose task can no longer be followed is detached: its import event recorded again without the link, its origin kept (`Store.DetachTask`, `assets/engineconn.js`, ADR-0152).
A query language selects items by their fields — conditions joined with AND, OR and NOT, and ORDER BY — in the view *Query*, at `GET /api/items?query=…`, in the CSV export and with the MCP tool `query_items`;
`internal/query` parses it, `Session.Select` evaluates it over the live state as the caller reads it (proposed, ADR-0136);
the field `contributor` names everyone who created or changed an item, as `updated` counts changes, and the start page's list of what was created or changed last narrows to one's own work by it (ADR-0261).
The starmap draws one space's readable items, their pictures and the labels they share, with the tree, relations, mentions, embeds and the origins of copied pictures as edges and related items of other spaces at its edge, derived per request within the budget `StarmapNodes` and laid out in the browser by a seeded simulation;
nothing on it names an item the reader may not read, not even as a count (`Session.Starmap`, `assets/starmap.js`, ADR-0157).
The starmap of all rooms (`#/starmap/*`, `GET /api/starmap`, `Session.StarmapAll`) holds every readable item of every room within the same budget, and beyond it a bubble per room and type as big as its items with edges counting the links between them;
a label (`?label=`) narrows it to the items that carry it (ADR-0191).
Within the budget the pictures and drawings of its items fill what the items leave, each joined to its item and a copy to its original when that item is on the map: first those a text shows, each copy's original after it, then the shared labels, then the other pictures;
in bubbles there are none (`allStarPictures`, ADR-0215).
A picture's own labels (ADR-0090), those of any version it holds that the reader reads, count on both maps as an item's: a label star joins the pictures that carry it, a star with fewer than two carriers left on the map is dropped (`dropThinLabels`), and on the map of all rooms a label also brings in the pictures that carry it with the items that hold them, and the UI suggests the labels of items and pictures (`mergeLabelCounts`, ADR-0225).
The map moves under a live force simulation that cools to rest (Barnes–Hut above a few dozen nodes, settled at once for reduced motion);
a dragged node pulls its neighbours, pointing lights a neighbourhood, captions fade with the zoom, and a double-click separates a node with its neighbourhood at a depth of one to three, with a drill path in the address that Escape steps back (`assets/starmap-sim.js`, ADR-0158).
A starmap is placed in a text as a block of the kind `starmap` (codec version 70) that keeps how it is narrowed at first — its room (none for the item's own, `*` for every room), a label, a search text, the types and kinds of node it leaves out (`HideTypes`, `HideKinds`) and the reach of the item's neighbourhood (`Depth`, 1 to 3) — and no item; every reader's browser draws the map the server derives for them, the filters stay the reader's and are not kept, a click opens what a node stands for, and exports name the map (`assets/starmapblock.js`, `embeddedStarmap` in `assets/starmap.js`, `export.StarmapName`, ADR-0252).
A node dropped on the starmap stays pinned where it was put until it is released, from its panel or all at once by **Release** beside **Fit** on the canvas; the filters, the panel and the impact list stand in a column at the right; an item's node carries its creator's username, which the map's search finds (`StarNode.Creator`, ADR-0263).
From a node's panel, an impact view shows what depends on an item or picture, or what it depends on — children on their parent, a relation's source on its target, mentions and embeds, pictures on their item, copies on their original, never shared labels — walked by the server across rooms, breadth first to a depth of one to five or all, within the budget `ImpactNodes`, never through an unreadable item;
nodes are graded by distance, and the view lists them nearest first and keeps direction and depth in the address (`Session.Impact`, `GET /api/items/{ref}/impact`, MCP `get_impact`, ADR-0159).
The server measures the free space of the data directory's file system, shows it to administrators and warns them (ADR-0150);
from the critical level on nothing new is created — no item, space or kanban, through the UI, the API, MCP, copies, connectors or linked tasks alike, an access request with its task refused as a whole — while reading, editing, comments, the trash and purging go on: the store refuses every batch that creates (`Store.SetNothingNew`, `storage.ErrNothingNew`, HTTP 507), and every signed-in person sees a banner from `GET /api/status`, which tells the level and no sizes;
at full the wiki only reads (ADR-0163).
Items with date fields stand on a time axis at `#/roadmap`: as a roadmap in lanes by label, packed into rows, or as a Gantt chart with a row per item, by a start and an end field guessed from their names or chosen;
computed in the browser from the item listing, its state in the address, nothing stored (`assets/timeline.js`, `assets/roadmap.js`, proposed, ADR-0164).
The labels of the items one may read stand as stars on a map of their own at `#/labelmap`, beside the room's map: a star as big as the number of items carrying its label, lines between labels carried together from `GET /api/labels?pairs=on` (`Session.LabelPairs`, pairs of the listed labels only, at most `PageItems`), a canvas whose height grows with the number of stars shown;
filtered by chosen labels with or without their connected labels, a word and a least count, its state in the address, nothing stored (`assets/labelmap-graph.js`, `assets/labelmap.js`, proposed, ADR-0165).
A calendar at `#/calendar` shows items with date fields on the days of a month, a week or an agenda, each type by its own date fields guessed from their names or by a chosen start and end, a span across its days;
it reads only the period shown with one query of the query language, its state in the address, nothing stored;
what is shown is chosen in words (room, type, assigned to me or nobody, not finished or finished, words of the text, labels), a sentence says what that shows, and the query language is offered only under Advanced with the query sent;
the tasks page hands its tabs to it as such choices; the week has an axis of hours;
where one may edit, an entry is dragged to another day or moved with Shift and an arrow key, each move a validated change of its date fields;
on the axis of hours a meeting dropped at another hour goes there, keeping its length.
Where one may edit a room, a double-click on a day of the month or the week's row of days, or on an hour of the week's axis, or *New entry*, opens a dialog that makes a new item there: a type the calendar places, a room, a title, its date fields filled in from the place (a day at nine, an hour as clicked, an end with a time an hour later) and the fields its type requires (`slotValues`).
A field of the kind `datetime` holds a point in time, kept in UTC to the second and written with its offset;
the calendar shows it where the reader is (codec version 40, `item.KindDateTime`, `assets/calendar.js`, `assets/calendarview.js`, ADR-0166).
A type may name a Word template and a start text (`TypeDef.Template`, `TypeDef.Start`, given as Markdown in `startMarkdown`): administrators upload `.dotx` files under *Administration → Word templates*, checked and cleaned by `internal/wordtemplate` — macros, controls, embedded objects and references outside the package refused, the attached template's reference removed — and kept versioned in `site.wal` (budget `WordTemplateBytes`);
a new page begins with the start text and records the template version it is made with (`ItemCreated.template`, `TemplateSet`, codec version 41; the store learns the newest version through `Store.SetTemplateVersions`);
its Word export is the template's package with the text at the control tagged `orbithek:body` and the controls `orbithek:<field>` filled, styles matched by name;
the reading view frames it as the template's document with sheets, header, footer and cover from `GET /api/items/{ref}/document` and a stylesheet per version, drawn by `assets/wordtemplates.js`;
an editor moves a page to a newer version; a template is removed only when nothing uses it (ADR-0167).
A person chooses a display name on their account, kept in the accounts journal (`DisplayNameSet`, `PUT /api/me/display-name`), by which the start page greets them, the username standing in when it is empty (ADR-0246).
A sign-in through single sign-on takes the provider's `name` claim as the display name of an account that never had one set (`Accounts.SetFirstDisplayName`; ADR-0248).
Administrators suspend an account, which ends its sessions and refuses every way in until it is reactivated, and delete one for good: its roles, memberships and system roles are taken back in one batch (`Store.RevokeAll`), its engine connections and calendars of other services end, and the accounts forget it but for its ID, kept as deleted and named *Deleted account* (`AccountSuspended`, `AccountReactivated`, `AccountDeleted`, `PUT /api/users/{id}/suspended`, `DELETE /api/users/{id}`; ADR-0262).
A person saves calendar views under names, kept in the accounts journal (`CalendarViewsSet`);
a saved view may have a feed at `/calendar/{secret}.ics`, a secret starting `otcal_` kept as its hash, which a calendar program subscribes to: iCalendar with the key, title, time and a link of each entry its owner may read, each occurrence an entry of its own (`internal/calendar`);
feeds are off unless `OT_CALENDAR_FEEDS=on`; off, none is made and every feed address opens nothing.
A field of the kind `recurrence` holds the rule by which an item repeats with its cancelled (`EXDATE`) and moved (`MOVE`) occurrences, read alike by the server (`item.Recurrence`) and the browser (`assets/recurrence.js`) from shared test cases;
the calendar asks whether a move takes one occurrence or the series, and Delete cancels one (codec version 42, ADR-0168).
Once an administrator turns it on (`site.Calendars`, off by default), a person shows their calendars of other services beside the wiki's: iCalendar addresses, Google accounts (OAuth through the client of single sign-on, the Calendar API) and CalDAV accounts such as Apple iCloud, read by the server for that person only, to public addresses unless `OT_CALENDAR_ALLOW_PRIVATE=on`, kept 15 minutes, shown read only and never in a feed;
`internal/extcal` reads iCalendar with its repetitions and keeps people's calendars and accounts in `calendars.wal`, their addresses and credentials sealed with keys of their own and left out of backups (ADR-0174).
A drawing opens as a live whiteboard at `#/whiteboard/{item}/{file}`, for up to `WhiteboardClients` (20) people and agents at once: `internal/whiteboard` holds one session per drawing, each element as Excalidraw wrote it with a lock per element and its version, the others' cursors sent ten times a second, events as server-sent events and operations as POSTs (`/api/items/{ref}/whiteboards/{file}/live`);
the keeper's browser draws a checkpoint when the server asks and the server writes its own copy of the scene into the picture, a new version of the drawing to which the body's image blocks are pointed;
without a browser the server writes the scene into the newest picture and marks it stale (chunk `wkSt`);
agents read and change a whiteboard in plain terms (`get_whiteboard`, `change_whiteboard`, `create_whiteboard`), and the module *Whiteboards* lists them (`assets/whiteboard.js`, `assets/whiteboard-parts.js`, a process is placed on one through the dialogs of the UI around it, and `/metrics` counts the open whiteboards and who takes part; partial: a measurement with thousands of elements is open, ADR-0169).
A whiteboard has notes, a vote whose result the ender's browser writes as a comment, a timer and a presentation that others follow frame by frame, all but the notes state of the session (ADR-0170).
A comment may be on an element of a drawing: its anchor names the drawing's first version and the element's ID (codec version 43, `Anchor.Drawing`, `Anchor.Element`, ADR-0171).
Every drawing of a text offers both ways in, *Open as whiteboard* and *Edit alone as a drawing* (`#/item/{key}?edit&draw={file}`), and while people are on its whiteboard with a browser the page offers to join instead;
the server refuses a version from the drawing editor with 409 while they are, or while the session holds what is not yet saved, since the session's next save would write over it, and closes a session only agents are in (`Hub.Yield`, ADR-0172).
A table's cells carry formats — marks over the table's text, each inside one cell, mentions and protected passages excepted — and a table may carry column widths and least row heights in CSS pixels and coloured cells, each with a fill and a border of the eight named tones (`Block.Widths`, `Block.Heights`, `Block.Cells`, `item.TableTones`, `item.TableCells`, codec version 59);
text wraps within a cell; the editor edits one cell at a time in a ProseMirror editor of its own, chooses cells with Shift and a click, colours and formats them, sizes a column or a row by dragging a cell's edge and adds and removes rows and columns at the chosen cell (`assets/tableparts.js`);
Word, PDF and Markdown exports keep the formats, Word and PDF also sizes and colours, PDF as attributes and classes of its stylesheet (ADR-0214).
An embed shows its item whole or its text alone, without heading, fields and frame (`View` `text`, *Embed an item's content…*), and a table of contents lists the headings down to its `Level`, asked for when it is inserted and changed on the block;
for reading, such text looks exactly as if written in the page, and a table of contents and the lists of figures and tables count its headings, pictures and tables as the page's own (`wovenBlocks`, `woven`);
editor, reading view, live session and every export follow both (codec version 63, `tocHeadings`, `embedLoader`'s `alone`, ADR-0237).
A body may number its headings by their levels — 1, 1.1, 1.1.1 — switched for the whole text with **Number headings** in the editor's toolbar (`Doc.Numbered`, sealed with the body, codec version 66);
the numbers are computed when shown, never stored, by `item.HeadingNumbers` and `assets/numbering.js`, held together by `internal/web/jstest/heading-numbers-vector.json`, over the blocks as the reader reads them, the text of embeds of their text alone woven in as for the table of contents, and shown before each heading, in its tables of contents and in the Word, PDF and Markdown exports;
a live session switches it with the operation `number`, which takes no lock and stores the body at once, and the event `numbered`; `PUT /api/items/{ref}/body` and MCP `commit_body` take an optional `numbered`, kept when left out;
a type may have its new items begin numbered (`numbered` on the type, kept as `TypeDef.Start.Numbered`, no codec version of its own), which `POST /api/items` and MCP `create_item` follow unless the request says otherwise (proposed, ADR-0241).
A user manual in every UI language — Markdown in `internal/web/static/assets/manual/`, embedded with the UI — is shown read-only at `#/manual` through the Markdown conversion, with a table of contents, and linked as *Manual* from the account menu (`assets/manual.js`, ADR-0183);
a test holds the labels it names to the catalogue, and a pull request check asks changes to what people see to update it (ADR-0185).
A type may belong to one room (`TypeDef.Space`): its items live only there, and that room's administrators define, redefine and remove it through their session (`Session.DefineType`, `Session.RemoveType`);
names stay unique across the installation, and types are edited in a form, the JSON folded away, under Administration and in a room's settings (`assets/typeeditor.js`, `assets/typeparts.js`, ADR-0201).
A field may also be of the kinds `item` (a reference by ID, derived as a relation named by the field, so it counts in relations, starmap, impact and deletion protection), `multi`, `rating` (1–5) and `file` (a file of the same item);
a reference the reader may not read is left out; `assets/fields.js` draws and edits them for every view (codec version 55, ADR-0202).
The items one may read stand as a table, a gallery or a list at `#/view`, of a type in a room or all rooms, narrowed by a query, grouped by the state, the labels or a field under folding headers, sorted by a column, cells changed in place by validated commands;
a text holds such a view as a block of the kind `view`, computed for each reader (`assets/itemviews.js`, `assets/itemview.js`, codec version 56, ADR-0203).
A list of child pages in a text shows the levels its editor chooses, one to five or all (`Block.Depth`, codec version 65): `Session.ChildPages` walks the readable pages level by level within the budget `ChildPages`, the page tree's API answers them with `depth` (`children`, `more`, `truncated`), and exports (in Word on the levels of the bullet list), the import of the children macro and a type's start text (`[children:2 without task]`, and `[toc:2]` for a table of contents) keep the depth (`assets/childpages.js`, ADR-0239).
Such a list may leave out the items of some types (`Block.HideTypes`, codec version 67, `hide` on the page tree's API), passed through in the walk so the items below them take their place and level, naming the nearest left-out item (`ChildPage.Under`, `under`), and they take nothing of the budget; exports read each list as it shows them (`export.ChildListKey`) (ADR-0240).
A label may have a page, an item of the ready-made type `topic` whose field `label` names it (`GET`/`POST /api/labels/{label}/page`, MCP `get_label_page`);
the page shows the label's items as a view, ordered by hand and kept as item IDs in `ItemsOrdered`, not sealed (codec version 56, ADR-0204).
Each person keeps a daily note per day: an item of the ready-made type `daily-note`, labelled `daily-note`, made in the room they chose once (`DailyRoomSet` in the accounts journal) and restricted to them in the same batch, one per day under concurrent requests (`Session.OpenDailyNote`, `Session.AppendToDailyNote`, `/api/daily…`, MCP `open_daily_note`);
**Today**, Alt+Shift+D and the palette open `#/journal/<date>` (`assets/daily.js`, ADR-0205); `#/daily…` sends on to it (ADR-0249).
A title that matches nothing after "@" or in the link dialog is offered to be created with a type and room (`assets/mentioncreate.js`, ADR-0206).
A view reached by a link starts at the top of the page, Back and Forward return to where an entry was left, and a view drawn again at its own path — after a change, with `?edit` or `?beside=` — keeps its place (`arrival` in `assets/scrollplace.js`, `route` in `assets/app.js`, ADR-0288).
A command palette (Ctrl+K outside a text, Ctrl+Shift+P) finds items, recent items and commands (`assets/palette.js`);
Shift+click or *Beside* opens an item in a pane kept as `?beside=` (`assets/beside.js`);
the side column shows an item's context — what refers to it with the sentence it stands in, items sharing its labels, daily notes naming it — within the budget `ContextEntries` (`Session.Context`, `GET /api/items/{ref}/context`, MCP `get_context`, ADR-0207).
A web link is an item of the ready-made type `weblink`, defined with its first item (`Session.CreateFromTemplate`, `POST /api/weblinks`);
with `OT_LINK_PREVIEWS=on` the server reads what a page says about itself and on request its main text as blocks, public addresses only unless `OT_LINK_PREVIEWS_ALLOW_PRIVATE=on`, within the budgets `LinkPreview*`, its picture kept as the file `preview.*`;
a web link shows as a card, the embed of its item (`internal/linkpreview`, `assets/weblink.js`, ADR-0208).
The UI installs as a web app (`/manifest.webmanifest`, public) whose share target `/capture` (public) passes a share in the address's fragment to `#/capture`, which saves it as a web link, into today's daily note, as a new item or at the end of an item (`POST /api/items/{ref}/body/blocks`);
the account page offers a bookmarklet (`assets/capture.js`, `assets/captureview.js`, ADR-0209).
A PDF file of an item opens in a reader at `#/pdf/{item}/{file}` (pdf.js, vendored, run without evaluated code or WebAssembly);
whoever may comment highlights text in five colours with or without a note: a comment whose anchor names the PDF's first version, the version, a page, the quote and rectangles (`Anchor.File`, `Version`, `Page`, `Rects`, `Color`, sealed, codec version 58, budget `HighlightRects`);
comments on a file the reader may not have are left out with their replies (`assets/pdfview.js`, `assets/pdfparts.js`, ADR-0210).
A room administrator imports a ZIP archive of notes — a folder of Markdown files or a workspace export of Markdown and CSV — into the room: folders become a page tree, links between notes mentions (D2), pictures attachments, front matter and tags fields and labels;
a dry run first, a re-run updates what it made and never deletes (origin `import:notes`, `Session.Import`, budgets `NoteImportBytes`, `NoteImportFiles`, `NoteUnpackedBytes`, `internal/noteimport`, ADR-0211).
A connector of the kind `highlights` reads one's highlights from a reading service's export API, each book an item with its highlights as quotes above a line below which people's own notes stay (`Entry.Labels`, `Entry.Update`, `Entry.Below`, ADR-0212).
The ready-made theme Capacity is a quiet look for notes in light and dark (`internal/site/themes/capacity.css`, ADR-0213).

**The persisted event format is a contract with every existing data directory** (ADR-0025).
Never change what `item.EncodeBatch` writes — a field name, a value encoding, a role name — without raising `item.CodecVersion` and teaching the decoder the old version.
`TestPersistedFormatIsStable` fails on any change; regenerating its golden files (`go test ./internal/item -run PersistedFormat -update`) is the last step of such a change, never the fix for a failing test.
The golden files of the current format are `internal/item/testdata/events.current.*` and carry no version: their events read `"v":"current"`, so raising `CodecVersion` changes none of them (ADR-0217).
`apply` must produce the same state from a decoded event as from the live one: every test in `internal/item` checks that.

**Content never reaches disk in plaintext** (ADR-0026).
Anything a user can type into an item is content: if you add such a field to an event, it belongs in `item.Event.erase` and in the sealed part of the codec (`wireContent`), and `internal/storage` must show it does not appear in the event file.
`keys.wal` is as precious as `events.wal`: without it all content is lost.
A master key protects `keys.wal` at rest: with `OT_MASTER_KEY` or `OT_MASTER_KEY_FILE` (32 bytes in base64 or hexadecimal) each item's key is stored wrapped under it (AES-256-GCM, bound to the item's ID; `keyRecord.Wrapped`, `Master` naming the key by a hash), the first start writes every key again under it, a data directory protected so does not open without it (`storage.ErrMasterKey`), and `OT_MASTER_KEY_PREVIOUS` replaces the key or, alone, takes it off; `orbithek master-key` makes one; nothing of it is in the data directory or a backup, and a backup takes the keys along as they are inside its own encryption, so it is read with its passphrase alone and a start with a master key wraps the restored keys again (`keyring.plain`, ADR-0274; `internal/storage/masterkey.go`, `Options.Master`; proposed, ADR-0272).

**Every resource budget lives in `internal/budget`** (ADR-0015).
A new bound on what a caller can make the server hold — a size, a count, a number of sessions — is a field of `budget.Budgets`, read with `budget.Get()`, never a constant in the package that uses it.
A bound that is not a budget (a security policy, a file-format limit) is classified with its reason in `internal/budget/registry_test.go`;
the test fails on any `max…` constant or reading ceiling that is neither.

**Every route is authenticated unless it says otherwise** (ADR-0011, ADR-0027).
Declare `Access: Public` only for what an anonymous caller may see, and add it to `publicAPI` in the server tests, and add the route to the table in `internal/server`, never to a mux directly.
Handlers reach the item store only through `storage.DB.Read`/`Write`.
Never log or audit a password, session or token secret — the generated first-administrator password is the one deliberate exception.
A security-relevant action records an `audit.Entry` after it succeeded.

**The MCP adapter only calls the public API** (ADR-0012).
A tool is one HTTP request with the caller's credential, never an internal call;
the adapter holds no credential of its own.
Offering a new route as a tool is a decision: destructive, permission-changing and credential routes are deliberately not offered, and `internal/mcp/tools.go` says so.

**Every user-visible UI string comes from the catalogue** (ADR-0017).
Write `t("area.key", { name })` and add the key to `internal/web/static/assets/locales/en.js`, the source;
add the German text to `de.js` in the same change, in Swiss spelling (ss, never ß).
Keys are literals so the tests can find them.
One action has one name wherever it appears, and a test holds the catalogue to it:
*Sign in* and *Sign out* (never "log in"); *Assign to me* for taking an item on; *Move to trash* for what can be restored, *Delete* only for what is gone for good; one *Cancel*, `common.cancel`.
Content (titles, type, field and state names) is not translated.
A change to what people see or can do updates the user manual, `internal/web/static/assets/manual/en.md` and `de.md`, in the same change;
both keep the same outline of headings (ADR-0183).
Two checks hold changes to this (ADR-0185).
A test fails when a manual names in bold a label its catalogue does not have: rename the label in the manual as the UI now calls it, or list bold text that is no label (a key, a symbol, a concept) in `internal/web/manual_terms.txt` with a reason.
A test fails when a help link of the UI (`helpLink`, `helpHref`, or an address `#/manual?section=…` written out) names a section that is no anchor `{#section}` of a heading in every manual: add the anchor, or link a section that exists; a section held by a name is read from that name's `const` or `let` in the same module, and an address put together is refused (`internal/web/help_links_test.go`, ADR-0253).
On pull requests, the job `Manual (user-visible changes)` fails, and so blocks the merge, when catalogue values, routes, views or UI modules are added or changed and not every manual is: update the manuals, or write a line of its own `Manual: not needed — <reason>` into the pull request description.
The same job fails when a pull request changes what a picture of the manual shows, as `internal/web/static/assets/manual/img/sources.txt` names it (a file, a function `app.js#homeView` or a key prefix `key:calendar.`), and not the picture in every language: take the pictures again with the two commands below or the workflow *Manual pictures* on GitHub, or write a line of its own `Pictures: not needed — <reason>`; a new picture gets a line in `sources.txt`, and a test fails when a line names what has gone (ADR-0254).

**UI code never turns a string into markup or code** (ADR-0014, ADR-0031).
Create elements with `h()` from `internal/web/static/assets/dom.js`;
`TestNoMarkupFromStrings` forbids `innerHTML` and its relatives.
The UI asks a question, has a line typed and says what needs no answer through `assets/dialogs.js` (`askConfirm`, `askText`, `tell`), one dialog of one look and behaviour; `TestTheUIAsksInItsOwnDialogs` forbids the browser's `confirm`, `prompt` and `alert`.
A UI change that adds a flow extends `e2e/smoke.cjs`.

**The product ships as one binary** (ADR-0009, ADR-0024): pure Go, no CGO, web assets embedded with `go:embed`, cross-compiled for every release platform.
Never add anything that breaks this — a runtime file the binary needs next to it, a C dependency, a CDN asset, a second executable.

## Project language: English

English is the project language.
This is binding for everything committed to the repository:

- code: identifiers, comments, log and error messages, test names;
- documentation: ADRs, README files, architecture docs, this file;
- commit messages, branch names, pull request titles and descriptions, issues and review comments;
- the default locale and source strings of the user interface (translations are added through i18n, never hard-coded).

**Agents write in English regardless of the language of the request.** A contributor may ask in German or any other language;
the conversation with that person may follow their language, but every artifact that lands in the repository is English.
If you find non-English content in the repository, translate it in a separate commit rather than mixing languages in one file.

## Other products are named only for import

Confluence and Jira are named only where the subject is importing from them: the import and sync engine ([ADR-0023](docs/adr/0023-import-and-sync-from-jira-and-confluence.md)), its readers and mappings, the connector that runs it ([ADR-0128](docs/adr/0128-the-atlassian-import-as-a-connector.md)), and their documentation and tests.
Everywhere else — code, documentation, ADRs, the UI, commit messages, pull requests, release notes — describe the product in its own terms (wiki pages, issues, comments, workflows, boards), never by comparison with another product.
The import of notes ([ADR-0211](docs/adr/0211-importing-a-folder-of-markdown-notes-and-exported-note-workspaces.md)) and the connector of highlights ([ADR-0212](docs/adr/0212-highlights-from-a-reading-service-as-a-connector.md)) name their sources in the same way.
This is the maintainer's decision of 2026-10-19; ADRs accepted before it keep their wording as recorded.
`TestOtherProductsAreNamedOnlyForImport` in `internal/repoconfig` enforces it on every text file;
a line about import passes when it refers to ADR-0023.

## The invariants (do not break these)

These follow from ADR-0001, accepted on 2026-10-17, and are settled.
[`docs/architecture/invariants.md`](docs/architecture/invariants.md) lists them with the checks that hold them.
If a task seems to require breaking one, **stop and flag it** — it needs a new or superseding ADR, not a workaround.

1. **D1 – One model for content.** User-generated content is exclusively items.
   Never introduce a parallel domain object (`Page`, `Issue`, …) for a single content type.
   System objects (users, groups, spaces, type definitions) are exempt.
2. **D2 – Stable identity.** Internal references (relations, document references, events) always use the immutable `id`, never the human-readable `key`.
3. **D3 – Validated changes.** Properties are written only through schema-validated change commands;
   `state` changes only through workflow transitions.
   The one exception is an import (ADR-0023), which sets the source's current state directly — still validated against the type's states — because imported history is data, not a replay of transitions.
4. **D4 – No shadow data in the document.** Anything queryable is a property.
   Relations derived from a document body are a deterministic function of the document version.
5. **D5 – One containment parent.** Every item has at most one `parent`.
   Permission inheritance follows containment only; every other hierarchy is a typed relation.
6. **D6 – Type-agnostic cross-cutting capabilities.** No type-specific code in search, permissions, history, comments or notifications.
7. **D7 – Identities are permanent.** An item's ID is never reused and always resolves — to the item, to the item in the trash, or to its tombstone.
   Deletion removes content, never identity. ([ADR-0021](docs/adr/0021-deletion-only-when-unreferenced.md))
8. **D8 – No deletion while referenced.** An item is trashed only when no live item outside its subtree references it;
   deleting never leaves live content pointing at it.
   The one exception is redaction by the erasure role, which is logged with a reason. ([ADR-0021](docs/adr/0021-deletion-only-when-unreferenced.md), [ADR-0022](docs/adr/0022-permission-model.md))
9. **D9 – Access only narrows below the space.** An item is readable (editable) only if the space role allows it and no restriction on it or its ancestors excludes the principal;
   restrictions never grant. ([ADR-0022](docs/adr/0022-permission-model.md))
10. **D10 – Unreadable is non-existent, and only sessions face callers.** Nothing a caller receives — errors, embeds, relations, search results, history — reveals an item the caller may not read.
    API and MCP code act through `Store.As(principal)` sessions, never through the trusted `Store` commands. ([ADR-0022](docs/adr/0022-permission-model.md))

## Commands

A change is not done until the whole sequence is green.
CI ([`.github/workflows/ci.yml`](.github/workflows/ci.yml)) runs the same commands on every push and pull request:

```bash
gofmt -l .                 # must print nothing
go vet ./...
go test -race ./...        # includes the ADR checks in docs/adr
go test -coverprofile=cover.out ./... && go tool cover -func=cover.out | tail -1   # floor 90% (ADR-0005)
node --test "internal/web/jstest/*.test.mjs"   # UI modules that run without a browser (Node 22, no dependencies; ADR-0133)
```

Run and package the binary:

```bash
go run ./cmd/orbithek serve -addr :8080      # http://localhost:8080, data in ./data
go run ./cmd/orbithek check -data-dir data   # verify a data directory, read-only
cd e2e && npm ci && BASE_URL=http://127.0.0.1:8080 ADMIN_PASSWORD=… node smoke.cjs   # UI in Chromium, against a fresh server
                                                     # ENGINE_TOKEN=x, with OT_ENGINE_ATLAS_TOKEN=x, OT_ENGINE_ATLAS_TASKLIST_TOKEN=x and OT_ENGINE_ALLOW_PRIVATE=on on the server, adds the process engine steps
OT_TOKEN=… go run ./cmd/orbithek mcp -url http://localhost:8080   # MCP tools on stdin/stdout for a local agent
cd e2e && BASE_URL=http://127.0.0.1:8080 ADMIN_PASSWORD=… node manual-shots.cjs   # the manual's pictures, against a fresh server started with OT_PUBLIC_URL (ADR-0253)
python3 -I e2e/shrink-pictures.py internal/web/static/assets/manual/img   # then shrink them (Pillow); commit the pictures
# or on GitHub: Actions → Manual pictures → Run workflow on the branch: takes, shrinks and commits them (ADR-0254)
go run ./cmd/orbithek version
GOOS=windows GOARCH=arm64 CGO_ENABLED=0 go build ./cmd/orbithek   # any release platform
docker build -t orbithek:dev .               # container image
```

CI builds every release platform on every push (`cross-build`);
the list must equal the matrix in [`.github/workflows/release.yml`](.github/workflows/release.yml), which `internal/repoconfig` checks.
A release is cut by a `v*` tag — pushed, or created on GitHub's release page, after which the workflow attaches the archives to that release — and that is the maintainer's decision, never an agent's.
A release whose archives are missing is completed by running the `Release` workflow by hand with its tag.
Every release first checks how old the list of places the binary embeds is (`internal/gazetteer/places.gz`, ADR-0293): it names the list's date, warns when it is older than 90 days and stops the release when it is older than 365 (job *check the list of places*).
The list is renewed by the workflow *Gazetteer* on GitHub, run on a branch made from `main`: it fetches GeoNames' files, converts them, writes their date into `THIRD_PARTY_NOTICES.md` and commits both to the branch, from which a pull request is opened; the release itself never renews it, so a release holds exactly what its tag holds (ADR-0296).
*Gazetteer* also runs by itself on the first day of every quarter: it renews the list on a branch `gazetteer/<day>` of its own and opens the pull request itself, unless the list is as it was or another pull request is open, then it only pushes the branch and warns; `GAZETTEER_PUSH_TOKEN` lets its push and pull request start the checks (proposed, ADR-0298).

On pull requests CI also runs the DCO check over the proposed commits, and the manual check over what they change (ADR-0185).
Run them locally before asking for review:

```bash
go run ./cmd/dcocheck origin/main HEAD
go run ./cmd/manualcheck origin/main HEAD
```

A decision record is written as a draft without a number and numbered by the pull request's last commit (see *How to approach a task*; ADR-0007, ADR-0216):

```bash
go run ./docs/adr/cmd/adrnum   # numbers every docs/adr/draft-<slug>.md, rewrites its citations, appends its index row
```

How old the list of places is, as every release checks it, and how it is converted from GeoNames' files (the workflow *Gazetteer* fetches them):

```bash
go run ./internal/gazetteer/gen -check internal/gazetteer/places.gz   # names its date; warns past -warn days (90), fails past -fail days (365)
go run ./internal/gazetteer/gen -cities cities1000.txt -admin1 admin1CodesASCII.txt -alternate alternateNamesV2.txt -out internal/gazetteer/places.gz   # dated today (-date); refuses a list much smaller than the one it replaces
```

CI also compares the numbers of the decision records a pull request adds with those on `main` and in every other open pull request, and warns on the record when one is taken, naming which pull request was opened first and the next free number.
Records are numbered without gaps, so two pull requests numbered at the same time clash;
the job only tells it early, is advisory and never blocks a merge.
Run it locally with:

```bash
GITHUB_TOKEN=… go run ./cmd/adrnumbers -repo dbuchs7/orbithek -pr 123   # exit 1 on a clash; -advisory warns and exits 0
```

The repository settings on GitHub are compared with `.github/repository-settings.json` and `.github/rulesets/*.json` once a day by the `Settings drift` workflow ([ADR-0003](docs/adr/0003-repository-governance-settings.md)).
A change to a setting goes into those files by pull request first and is applied on GitHub after the merge.
Run the comparison locally with:

```bash
GITHUB_TOKEN=… go run ./cmd/settingscheck -repo dbuchs7/orbithek   # exit 1 on drift
```

The default token cannot read the merge settings or the ruleset's bypass list.
The workflow therefore uses the secret `SETTINGS_READ_TOKEN` (read-only, this repository, *Administration: read*) when it exists, and then runs with `-strict`, which also fails on a value it cannot read.
Creating and renewing that token is the maintainer's task, never an agent's.

The ADR tests in `docs/adr` enforce file names, headings, front matter, the status rules (`Landed` requires `Accepted`; an `Open question` needs a `Question checked` month no older than a year) and that the index in `docs/adr/README.md` matches the records.
A failing ADR test is fixed in the record or the index, never by loosening the test.

When a command is added (linters, end-to-end tests, a `Makefile` target), add it here and to CI in the same pull request.

`main` is protected by the ruleset in [`.github/rulesets/protect-main.json`](.github/rulesets/protect-main.json) ([ADR-0003](docs/adr/0003-repository-governance-settings.md)): every change goes through a pull request with green required checks;
direct pushes and force pushes to `main` are rejected.
**Never rename a CI job without updating the ruleset in the same pull request** — required checks are matched by job name, and a renamed job blocks every merge.
`internal/repoconfig` tests this.

## Repository layout

```text
AGENTS.md          this guide (canonical)
CLAUDE.md          pointer to this guide for Claude agents
LICENSE            AGPL-3.0-only (ADR-0002)
THIRD_PARTY_NOTICES.md licenses of the modules in the binary; shipped with every release
CHANGELOG.md      what changes from release to release, for those who use and run it (ADR-0269)
README.md          what the project is and how to run it
SECURITY.md        how to report a vulnerability privately
go.mod             module github.com/dbuchs7/orbithek
.github/workflows/ CI (fmt, vet, race tests, cross-build, DCO, manual), container image, release, settings drift, the manual's pictures on demand
.github/rulesets/  ruleset protecting main, source of truth for GitHub settings (ADR-0003)
.github/repository-settings.json  general GitHub settings (merge methods, default branch), checked daily for drift (ADR-0003)
Dockerfile         container image: distroless, nonroot, multi-arch (ADR-0024)
cmd/orbithek/ the product's single binary: serve, check, healthcheck, version (ADR-0024)
cmd/dcocheck/      CLI that checks DCO sign-offs over a git range
cmd/manualcheck/   CLI that checks a git range changes the user manuals with what people see (ADR-0185), and takes again the pictures whose view it changes
cmd/adrnumbers/    CLI that warns when a decision record number a pull request adds is taken on main or by another open pull request
cmd/settingscheck/ CLI that compares the GitHub settings with the recorded files (ADR-0003)
internal/audit/    security audit trail, persisted in audit.wal (ADR-0029)
internal/auth/     accounts, password hashing, sessions, API tokens, login throttle (ADR-0027)
internal/budget/   every resource budget in one struct, set from OT_BUDGET_* (ADR-0015)
internal/buildinfo/ version stamped at build time
internal/storage/  data directory: recovers the item store, journals every command, per-item keys (ADR-0025, ADR-0026)
internal/wal/      append-only log file: checksummed records, fsync, crash recovery, directory lock
internal/governance/ finds sensitive data in text; used on every save and by the governance report (ADR-0040)
internal/linkcheck/ checks web links, refusing every non-public address (ADR-0039)
internal/linkpreview/ reads what a web page says about itself and its main text, public addresses only, within budgets (ADR-0208)
internal/privdrop/  hands the data directory over and drops root in the container (ADR-0038)
internal/certs/     certificates the server terminates TLS with: pairs of files chosen by the name asked for, read again when they change, and the liveness probe's trust in them (ADR-0242), and the authorities a command verifies a server against (ADR-0244); certs/certstest makes certificates and a certificate authority for tests
internal/sso/       OpenID Connect relying party (ADR-0030); sso/ssotest is a fake provider for tests
internal/mcp/      MCP adapter over the HTTP API: JSON-RPC, tool table, stdio transport (ADR-0012)
internal/metrics/  Prometheus metrics on a registry of its own, labelled by route pattern (ADR-0016)
internal/backup/   encrypted backups, full and incremental, and restore of a data directory or a chain (ADR-0016, ADR-0034, ADR-0073); backup/dest stores them at a destination: a directory, WebDAV, S3, FTPS or SFTP
internal/s3sig/    signs requests to S3-compatible stores (signature version 4) and sends them path-style; shared by backups and file shares
internal/autobackup/ takes backups on the schedule set under Administration and keeps the newest versions (ADR-0073)
internal/connector/ connectors that keep catalog spaces in step with sources such as opendata.swiss or any JSON source, on schedules (ADR-0075, ADR-0077, ADR-0127)
internal/noteimport/ imports ZIP archives of notes into a room: folders of Markdown notes and workspace exports of Markdown and CSV, through the room administrator's session (ADR-0211)
internal/engine/   reads processes from process engines (atlas): newest versions, BPMN models, operations as counts (ADR-0129); forms with their schemas and decisions with their DMN models (ADR-0144); the architecture sketches of releases as SVG pictures (ADR-0146); the forms of a process's steps, public start links and starts through them without the credential (ADR-0148); the open user tasks, with a credential of their own (ADR-0151)
internal/tasklink/ keeps linked tasks in step with the engines' open user tasks, by the rules set per engine (ADR-0151)
internal/markdown/  converts Markdown into the block document: goldmark parses, its own walker makes every block and mark (ADR-0138)
internal/wordtemplate/ reads Word templates, checks and cleans them, writes documents into them and frames pages as them for the reading view (ADR-0167)
internal/gitrepo/   reads files and folders of Git repositories through the public APIs of GitHub, GitLab, Bitbucket, Gitea and Forgejo (ADR-0138)
internal/collab/   live editing sessions: block locks, commit on release (ADR-0010)
internal/whiteboard/ live whiteboards: a drawing edited by several people and agents at once, element locks, checkpoints, the scene in the PNG, workshop tools (ADR-0169, ADR-0170)
internal/photo/    reads what a picture tells about itself (EXIF in JPEG, PNG and WebP) and makes thumbnails and fingerprints, standard library only (ADR-0177, ADR-0196)
internal/photosource/ brings photos in from Google Photos (Picker API) and from shared iCloud albums, every address checked (ADR-0177)
internal/gazetteer/ names the town, region and country nearest to a point from a list of GeoNames embedded as places.gz, asking no service; gazetteer/gen converts GeoNames' files into it (ADR-0293)
internal/share/    lists and reads the files of a file share an album folder shows: a mounted directory through os.Root, or an S3 bucket, public addresses only unless allowed (ADR-0197)
internal/query/    the query language: parses a query into conditions and an order, and reads points in time (ADR-0136)
internal/server/   HTTP route table with access classes, principal resolution, JSON API, graceful shutdown
internal/web/      embedded web UI (plain HTML, CSS, ES modules; ADR-0009, ADR-0031)
internal/web/jstest/  unit tests of UI modules that run without a browser, such as the Markdown conversion, the processes in a drawing, the description of a model, the forms and decisions of an engine, the architecture sketches of releases and the fields of a form and what a start form fills in, and the starmap's filters, layout, live simulation, drill path and impact view, what a selection may protect, the bars, lanes and axis of the roadmap and Gantt chart, the query that reads their items and their picture in pixels, the page tree's symbols for pages and tasks, the labels' starmap's filters, sizes and layout, what a Word template's frame admits of runs, pictures and lengths, the parts of a live whiteboard, the formats and file names of a picture's export, the album's map, timeline, choosing, what a dragged picture takes with it, where a folder may be moved, the rows of its tree of folders, the times set by hand and ZIP archives, the order, zoom, laser pointer, keys and messages of a presentation of pictures, the filter, keys and pictures of a slide deck in a text and where its presentation returns to, where pictures dropped among others go in the order of slides, reading a presentation's slides and notes, the scenes, text layout and charts its slides are drawn from, and pairing them with their exported pictures, the file name a download names, the user manual's outline in every language, the fingerprint by which the album finds pictures that look the same, which duplicates are deleted at once, the cells, sizes and colours of a table and how it is copied and pasted, the numbers of numbered headings, and that the UI's symbols in `docs/brand/icons` match the code (node --test; ADR-0133, ADR-0142, ADR-0143, ADR-0144, ADR-0146, ADR-0148, ADR-0157, ADR-0158, ADR-0159, ADR-0160, ADR-0164, ADR-0165, ADR-0167, ADR-0169, ADR-0173, ADR-0176, ADR-0177, ADR-0180, ADR-0183, ADR-0184, ADR-0186, ADR-0195, ADR-0196, ADR-0198, ADR-0200, ADR-0214, ADR-0218, ADR-0241)
internal/web/vendor/  pinned npm packages and build.sh for static/vendor/prosemirror.js (ADR-0032), excalidraw.js (ADR-0053) and bpmn-viewer.js and bpmn-modeler.js (ADR-0129), form-viewer.js and dmn-viewer.js (ADR-0144), and palettes.mjs for the drawing palettes (ADR-0117), and pdf.js and pdf.worker.js with their fonts, character maps and image decoders in pdfjs/ (ADR-0210); only needed to update them
internal/dco/      DCO sign-off rules (humans only), with tests
internal/manualcheck/ rules of the manual check: what changes what people see, and what answers it (ADR-0185); which pictures of the manual a change makes stale (pictures.go)
internal/item/     the unified item model (ADR-0001), event-sourced, versioned event codec
internal/migrate/  the Jira/Confluence import engine (ADR-0023)
internal/repoconfig/ tests keeping ruleset, CI workflow and release matrix consistent
internal/settingsdrift/ comparison of recorded and live GitHub settings (ADR-0003)
e2e/               browser smoke test of the UI (Playwright; test tool only, not part of the build)
                   and manual-shots.cjs with shrink-pictures.py, which take the user manual's pictures (ADR-0253)
docs/architecture/ the invariants with their checks
docs/brand/        the logo in every format and its generator; the web UI embeds copies
docs/testing/      the guide for people testing a release; .github/ISSUE_TEMPLATE/ holds the matching report form
docs/adr/          architecture decision records, index in README.md, consistency tests, and number.go with cmd/adrnum, which numbers the drafts (ADR-0007)
```

Update this section whenever a top-level directory is added.

## How to approach a task

1. **Read the relevant ADRs** in [`docs/adr/`](docs/adr/) before designing anything.
   They explain *why*.
2. **Check the invariants** above against your plan *before* writing code.
3. **Work test-first.** Write a failing test that states the intended behaviour, make it pass with the minimum code, then refactor.
   A bug fix starts with a failing regression test.
4. **Run the full check sequence** (see Commands) until green, including `-race`.
5. **Record architectural decisions.** If your change makes or alters an architectural decision, write an ADR instead of silently diverging:
   - copy [`docs/adr/template.md`](docs/adr/template.md) to `docs/adr/draft-<slug>.md`, head it `# ADR-DRAFT: Title` and cite it as `ADR-draft-<slug>`;
     a draft has no number and no row in the index, so parallel pull requests cannot clash on either (ADR-0007);
   - when the pull request is ready and up to date with `main`, its last commit numbers the drafts: `go run ./docs/adr/cmd/adrnum`, then `go test ./docs/adr`;
     should `main` receive another record before the merge, drop that commit, merge `main` and number again;
   - new records are `Proposed` / `Not started`; `Implementation: Landed` requires `Status: Accepted`;
   - an accepted decision is never edited in substance — supersede it with a new ADR.
   - Present the strongest form of every rejected option before rejecting it, and list what the decision could not settle under *Open questions*.
6. **Keep changes small and focused.** One concern per pull request;
   no drive-by refactoring.
7. **Say what changes in [`CHANGELOG.md`](CHANGELOG.md).** A pull request that changes what people or operators see or rely on adds one line under *Unreleased*, beneath `Security`, `Added`, `Changed`, `Fixed` or `Removed`: what changes for them, in the product's own terms, with the decision record if there is one, and a change of an interface marked in bold (`**API:**`).
   Refactoring, tests and records without an effect need none.
   The job `Manual (user-visible changes)` holds a pull request to it: one that changes what ships — a Go file under `cmd/orbithek/` or `internal/` that is no test, a file under `internal/web/static/`, `Dockerfile` or `compose.yaml` — changes `CHANGELOG.md`, or its description holds a line of its own `Changelog: not needed — <reason>` (ADR-0275).
   Heading *Unreleased* with a version is part of cutting a release and the maintainer's (ADR-0269).

## Parallel pull requests and merge conflicts

Several agents work on this repository, and pull requests that run side by side conflict in the files they share: the catalogues, the manuals, the ADR index, `style.css` and `e2e/smoke.cjs`.
Pull requests are therefore opened one at a time.
This is the maintainer's decision of 2026-11-12.

- **Open a pull request only when no other is open.** Before opening one, list the repository's open pull requests; every open pull request counts, whoever opened it.
  While any is open, keep the work on its branch, committed and pushed, and open the pull request once the others are merged or closed, after merging the then current `main` into the branch.
  A session asked to open a pull request does not ask the person again for this: it waits for the others, as *From a request to a merged pull request* below says.
  Two exceptions: a pull request that repairs a broken `main`, and one the person asking for the work explicitly wants opened alongside another.
  A pull request opened under an exception follows the rules below.

Where pull requests overlap all the same, these rules keep conflicts small and keep two sessions from resolving the same one:

- **One session owns a pull request.** The session that opened it brings it up to date with `main` and resolves its conflicts.
  Another session pushes to its branch only when the person who asked for the work hands it over;
  it fetches the branch first and stops when the branch has moved since.
- **Merge `main` in, do not rebase.** A pull request's branch is shared with its reviewers, and history pushed there is not rewritten.
- **Bring the branch up to date early and often**, not only when the merge is due: a small conflict resolved today is cheaper than a large one tomorrow.
  `main` requires an up-to-date branch before a merge (ADR-0003), which also catches conflicts no text merge shows, such as two pull requests giving one field two meanings.
- **Resolve generated files by generating them.** Golden files are regenerated with `-update` after the code is merged (`events.current.*` change only where a log's shape changed);
  decision records stay drafts until the last commit.
- **Write prose with one sentence per line**, and break a long sentence after a semicolon.
  Two changes to the same paragraph then touch different lines; Markdown renders the paragraph unchanged.
- **Add lines to shared files, do not move them.** In this guide, the README, the manuals, the catalogues and `e2e/smoke.cjs`, put what is new on lines of its own beside what it belongs to, and leave the lines around it as they are: no reflowing, reordering or rewording in passing.
  Rows of the ADR index are added by `adrnum` alone.

### From a request to a merged pull request

A person asks a session to open a pull request, or to open it and merge it once the checks are green, and expects no conflict to be left for them on GitHub.
The session that did the work then carries it through in this order.
Every conflict is met and resolved on the branch, where the checks run; GitHub is only ever shown a branch that already contains `main`.
This is the maintainer's decision of 2026-11-18.

1. **Work on a branch that starts from the current `main`.** A branch whose pull request was merged is finished: a squash merge leaves its commits out of `main`'s history, so commits added to it afterwards conflict with their own earlier form.
   For new work, start the branch again from `origin/main`, under the same name where the session is bound to one, and never continue on a merged branch.
   Should the merged branch still exist on GitHub, it holds only merged history, and replacing it there (`git push --force-with-lease`) loses nothing; this is the one case in which pushed history is replaced.
   What comes after a merge for the same subject, such as accepting its decision record, is a new pull request from the current `main`.
2. **Wait for other pull requests instead of asking again.** If another pull request is open and neither exception above applies, do not open one and do not ask the person a second time: tell them once which pull request is waited for, look again at intervals where the session can schedule that, and go on with step 3 once none is open.
   A session that cannot wait says so and stops.
3. **Merge `main` in right before opening.** `git fetch origin main`, then `git merge origin/main` on the branch; resolve what conflicts there, generated files by generating them.
   Only then number the drafts (`go run ./docs/adr/cmd/adrnum`), run the checks for what the merge and the numbering touched, the whole sequence if code conflicted, and push.
4. **Open only a branch that contains `main`.** `git merge-base --is-ancestor origin/main HEAD` must succeed for the commit that is pushed; then open the pull request.
5. **Change an open pull request by further commits on its branch**, such as accepting its record at the person's request; each push starts the checks again, and only the checks of the newest commit count.
6. **Merge only when the person asked for it**, by squash, and only when all of this holds: every check of the pull request's current head has finished and is green, where a result reported for an earlier commit says nothing; the head still contains `main`'s head; nobody asked for changes.
   Merge naming the head that was checked, so that a commit pushed in between stops the merge instead of being merged unseen.
   An agent's merge is no sign-off: the rules of *DCO sign-off* below stand, and once sign-offs are enforced an agent does not merge a pull request that lacks a human's.
7. **If `main` moved before the merge**, GitHub refuses it (ADR-0003): merge `main` into the branch again as in step 3, push, and wait for the checks of that commit.
   Do not resolve a conflict in GitHub's editor: what is resolved there was never built or tested.
8. **After the merge, look at `main`:** it holds the change, and the branch is finished as step 1 says.

## Style

- Go code follows `gofmt` and the conventions of [Effective Go](https://go.dev/doc/effective_go).
- Prefer the standard library; every new dependency needs a reason in the pull request (and an ADR if it is architectural, e.g. storage, CRDT library, search engine).
- Documentation is precise and neutral: no marketing language, no unverified claims.
  Mark assumptions as assumptions.

## License and dependencies

The project is licensed under **AGPL-3.0-only** ([`LICENSE`](LICENSE), [ADR-0002](docs/adr/0002-license-agpl-3.0-only.md)).
Contributions are accepted under the same license; commits are signed off to certify the [Developer Certificate of Origin](https://developercertificate.org/).

### DCO sign-off: only humans sign

> **Current mode: advisory ([ADR-0019](docs/adr/0019-dco-enforcement-suspended.md)).** The DCO check reports missing sign-offs as a warning and does not fail. The rules below still apply — above all, agents never sign. Switching to enforcement is the maintainer's decision; agents do not change `DCO_MODE` on their own.

The DCO is a statement by a natural person that they have the right to submit the contribution under the project license.
An AI agent cannot make that statement.
Therefore:

- **Agents never write a `Signed-off-by` line anywhere** — not in commits, not in pull request descriptions, not in comments — neither with their own identity nor on behalf of a person.
  Do not run `git commit -s` as an agent.
  When an agent drafts a pull request description, it leaves the sign-off out;
  the human adds it.
- **Agents credit themselves only with a `Co-Authored-By` trailer** (e.g. `Co-Authored-By: Claude <noreply@anthropic.com>`).
- **The responsible human signs off** — the person who directed the agent and submits the pull request — after reviewing the diff, in one of two ways ([ADR-0018](docs/adr/0018-pull-request-level-dco-sign-off.md)):
  1. **In the pull request description (default):** edit the description and add a line of its own, outside any code block:
     `Signed-off-by: Full Name <email>`
     The DCO check re-runs on the edit and accepts every commit of the pull request that has no sign-off of its own.
     On squash merge, GitHub copies the description into the commit message, so the sign-off lands in the history of `main`.
  2. **On the commits:** `git rebase --signoff origin/main` on the pull request branch, then `git push --force-with-lease`.
- **By signing off, the human takes responsibility** for every commit of the pull request, including agent-written code: in particular that it does not contain code copied from sources with incompatible or unknown licenses.
- A sign-off that names an AI agent or a bot fails the check wherever it appears, and a human sign-off elsewhere does not cure it.
- Pull requests are merged by **squash** only, after the checks have finished.
  Once enforcement is on, a pull request without a human sign-off is not merged.
- Agents act on GitHub under the maintainer's account, so GitHub cannot tell an agent's edit from the maintainer's.
  The check enforces the *form* of the rule; that only a human writes the line is enforced by this guide.

Before adding a dependency, check that its license is compatible with AGPL-3.0, name the license in the pull request, and add the module with its version, license and any NOTICE to `THIRD_PARTY_NOTICES.md` (a test in `internal/repoconfig` checks the list against `go.mod`).
Current dependencies: go-oidc, go-jose (Apache-2.0) and x/oauth2 (BSD-3-Clause), for OIDC only (ADR-0030);
x/crypto (BSD-3-Clause), for its SSH client, used by backups to SFTP only (ADR-0073);
go.yaml.in/yaml/v3 (MIT and Apache-2.0), to read API descriptions in YAML (ADR-0130). goldmark (MIT), as the Markdown parser only, never its renderer (ADR-0138). golang.org/x/net (BSD-3-Clause), for its HTML parser only, to read web pages (ADR-0208).
golang.org/x/image (BSD-3-Clause), for its WebP decoder only, to scale WebP pictures (ADR-0223).
Never copy code from sources whose license is incompatible or unknown.

## Pointers

- [ADR index](docs/adr/README.md)
- [ADR-0001: Unified item data model](docs/adr/0001-unified-item-data-model.md)
- Reference project for working method (ADRs, invariants, test discipline): [pblumer/atlas](https://github.com/pblumer/atlas)
