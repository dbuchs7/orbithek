# Architecture Decision Records

Every load-bearing architectural decision is recorded as an ADR: context, decision drivers, considered options, decision and consequences.

- **Status** says whether the decision holds (`Proposed`, `Accepted`, `Superseded by ADR-XXXX`, `Deprecated`).
- **Implementation** says whether it is built (`Not started`, `Partial`, `Landed`, `Superseded`). `Landed` requires `Accepted`.

New records start from [`template.md`](template.md) as drafts (ADR-0007): `draft-<slug>.md`, headed `# ADR-DRAFT: Title`, without a row in the index, cited as `ADR-draft-<slug>`. When the pull request is ready and up to date with `main`, its last commit numbers them: `go run ./docs/adr/cmd/adrnum` renames each draft to the next free number, rewrites its heading and every citation, and appends its row below. An accepted decision is not overwritten; it is superseded by a new ADR.

ADR-0004 to ADR-0017 were adopted from the reference project [pblumer/atlas](https://github.com/pblumer/atlas) and adapted to this product; each names its atlas sources under *Context* and *Links*.

## Index

| No. | Title | Status | Implementation |
|---|---|---|---|
| [0001](0001-unified-item-data-model.md) | Unified item data model for knowledge and work | Accepted | Partial |
| [0002](0002-license-agpl-3.0-only.md) | License the project under AGPL-3.0-only | Accepted | Landed |
| [0003](0003-repository-governance-settings.md) | Repository governance settings for main | Accepted | Landed |
| [0004](0004-go-without-cgo.md) | Go as implementation language, without CGO | Accepted | Landed |
| [0005](0005-test-driven-development.md) | Test-driven development as the default workflow | Accepted | Landed |
| [0006](0006-decision-record-states-and-open-questions.md) | A decision record has two states, and its open questions expire | Accepted | Landed |
| [0007](0007-adr-numbers-assigned-at-merge.md) | ADR numbers are assigned at merge, not on a branch | Accepted | Landed |
| [0008](0008-event-sourced-persistence.md) | Event-sourced persistence in an embedded store, with a single writer | Accepted | Partial |
| [0009](0009-single-binary-with-embedded-web-ui.md) | A single binary with an embedded web UI | Accepted | Landed |
| [0010](0010-real-time-collaboration-with-block-locks.md) | Real-time collaboration starts with block-level locks, not a CRDT | Accepted | Partial |
| [0011](0011-http-api-route-table-and-access-classes.md) | The HTTP API is one route table, described by OpenAPI, and every route declares its access class | Accepted | Partial |
| [0012](0012-mcp-adapter-over-http-api.md) | An MCP server as an adapter over the HTTP API, acting as its caller | Accepted | Partial |
| [0013](0013-authentication-and-security-boundary.md) | Authentication is required by default, behind one principal boundary | Accepted | Partial |
| [0014](0014-closed-renderer-for-user-content.md) | User content is rendered by one closed renderer, never as raw HTML | Accepted | Partial |
| [0015](0015-resource-budgets-and-paged-listings.md) | One place names every resource budget, and a capped listing answers with a page | Accepted | Landed |
| [0016](0016-metrics-and-backup.md) | Operational metrics behind authentication, and an allowlisted backup | Accepted | Landed |
| [0017](0017-internationalisation-via-message-catalogue.md) | The UI is translated through a message catalogue, with English as source | Accepted | Partial |
| [0018](0018-pull-request-level-dco-sign-off.md) | The DCO sign-off may be given once per pull request | Accepted | Partial |
| [0019](0019-dco-enforcement-suspended.md) | DCO enforcement is suspended until the maintainer switches it on | Accepted | Landed |
| [0020](0020-embedding-and-containment-are-independent.md) | Embedding shows an item, containment places it — the two stay independent | Accepted | Partial |
| [0021](0021-deletion-only-when-unreferenced.md) | Deletion only when unreferenced, then trash, then purge | Accepted | Partial |
| [0022](0022-permission-model.md) | Space roles, narrowing restrictions, and a logged erasure role | Accepted | Partial |
| [0023](0023-import-and-sync-from-jira-and-confluence.md) | Import from Jira and Confluence through one engine — snapshot import and one-way sync, never two masters | Accepted | Partial |
| [0024](0024-release-targets-and-container-image.md) | One binary for every common platform, and a distroless container image | Accepted | Partial |
| [0025](0025-event-log-file-and-in-memory-state.md) | The event log is one file of checksummed batch records; state is folded in memory until it outgrows it | Accepted | Partial |
| [0026](0026-crypto-shredding-of-item-content.md) | Item content is encrypted with a key per item; purge and redaction destroy the key | Accepted | Partial |
| [0027](0027-local-accounts-sessions-and-api-tokens.md) | Local accounts with PBKDF2, in-memory sessions and scoped API tokens | Accepted | Partial |
| [0028](0028-item-api.md) | The item API exposes one command per request, through the permission model and one writer | Accepted | Partial |
| [0029](0029-persisted-security-audit-trail.md) | The security audit trail is its own append-only journal | Accepted | Landed |
| [0030](0030-openid-connect-single-sign-on.md) | Single sign-on through OpenID Connect, with go-oidc and just-in-time accounts without roles | Accepted | Partial |
| [0031](0031-web-ui-shell.md) | The first web UI is a buildless shell over the item API, tested in a real browser | Accepted | Partial |
| [0032](0032-prosemirror-rich-text-editor.md) | The rich-text editor is ProseMirror, vendored as one pre-built bundle | Accepted | Partial |
| [0033](0033-full-text-search-by-scanning-the-live-state.md) | Full-text search scans the live state; there is no search index yet | Accepted | Partial |
| [0034](0034-encrypted-backups-from-log-prefixes.md) | Backups are encrypted with a passphrase and cut from the logs while the server runs | Accepted | Landed |
| [0035](0035-comments-are-part-of-their-item.md) | Comments are part of their item: events on the item, sealed with its key | Accepted | Landed |
| [0036](0036-a-board-is-a-view-of-a-query.md) | A board is a view of a query, not a stored object | Accepted | Partial |
| [0037](0037-trusted-reverse-proxies.md) | Forwarded headers count only from trusted reverse proxies | Accepted | Landed |
| [0038](0038-container-starts-as-root-and-drops.md) | The container starts as root only to hand over the data directory, then drops to an unprivileged account | Accepted | Landed |
| [0039](0039-link-check-on-demand-public-addresses-only.md) | Web links are checked on demand, from public addresses only | Accepted | Landed |
| [0040](0040-governance-checks-and-automatic-restriction.md) | Content governance: sensitive data restricts its item on save; staleness and plausibility are checked on demand | Accepted | Landed |
| [0041](0041-page-tree-and-sibling-order.md) | The page tree: one level at a time, siblings in an order the move event carries | Accepted | Landed |
| [0042](0042-tasks-panels-tables-and-computed-blocks.md) | Tasks, panels, tables, tables of contents and lists of child pages as flat blocks | Accepted | Landed |
| [0043](0043-comparing-and-restoring-body-versions.md) | Earlier bodies are read from the log, compared in the browser and restored as a new commit | Accepted | Landed |
| [0044](0044-labels.md) | Labels are part of their item's content, set as a whole, counted per space | Accepted | Landed |
| [0045](0045-attachments-encrypted-files-beside-the-log.md) | Attachments are encrypted files beside the event log, described by events of their item | Accepted | Landed |
| [0046](0046-watching-and-notifications-from-the-log.md) | Watching items and spaces; notifications are read from the event log | Accepted | Partial |
| [0047](0047-inline-comments-anchored-by-quoted-text.md) | Inline comments are anchored by the text they quote; threads take replies and are resolved | Accepted | Landed |
| [0048](0048-roles-are-listed-and-taken-back.md) | Roles, group memberships and system roles are listed and taken back | Accepted | Landed |
| [0049](0049-a-task-inbox-after-atlas.md) | A task inbox built on the item model, after atlas's task list; no atlas code taken over | Accepted | Partial |
| [0050](0050-profile-pictures-in-the-accounts-journal.md) | Profile pictures are kept in the accounts journal; the header has an account menu | Accepted | Landed |
| [0051](0051-pages-open-for-reading-and-are-edited-in-place.md) | Pages open for reading and are edited in place; what belongs to a page sits in a column beside it | Accepted | Landed |
| [0052](0052-corporate-design-in-a-journal-of-its-own.md) | The corporate design is kept in a journal of its own and applied as a stylesheet over the product's | Accepted | Landed |
| [0053](0053-drawings-with-excalidraw-on-a-page-of-their-own.md) | Drawings are made with Excalidraw on a page of their own and stored as PNG attachments that carry their scene | Accepted | Landed |
| [0054](0054-an-album-of-readable-pictures-inserted-by-copy.md) | The album lists the pictures of every readable item; inserting one copies it into the target item | Accepted | Landed |
| [0055](0055-copied-files-carry-their-source.md) | Copied files and new versions of drawings carry their source; a copy learns of a changed original | Accepted | Landed |
| [0056](0056-images-have-a-width-in-percent-of-the-column.md) | Images have a width in percent of the text column | Accepted | Landed |
| [0057](0057-governance-findings-in-the-bell.md) | Governance findings reach the bell: restrictions as notifications, open findings as a reminder | Accepted | Landed |
| [0058](0058-data-protection-review-holds-open-items-as-drafts.md) | A data protection review holds open items as drafts until a second person releases them | Accepted | Landed |
| [0059](0059-alignment-dividers-and-more-marks.md) | Text and pictures are aligned, bodies get dividers and three more marks, and the toolbar shows what applies | Accepted | Landed |
| [0060](0060-kanbans-are-topics-whose-cards-carry-their-label.md) | Kanbans are named topics of a space whose cards carry the kanban's label | Accepted | Landed |
| [0061](0061-account-requests-and-message-channels-on-accounts.md) | Account requests at the sign-in page and message channels on accounts | Accepted | Landed |
| [0062](0062-spaces-carry-an-icon-and-show-as-tiles-or-a-list.md) | Spaces carry an icon and show as tiles or a list | Accepted | Landed |
| [0063](0063-a-comment-overview-across-items.md) | A comment overview across items | Accepted | Landed |
| [0064](0064-message-delivery-and-password-reset.md) | Message delivery over the account's channels, and the password reset by mail | Accepted | Landed |
| [0065](0065-a-uniform-airy-ui-system.md) | A uniform, airy UI system | Accepted | Landed |
| [0066](0066-several-identity-providers-entra-id-and-google.md) | Several identity providers side by side: Microsoft Entra ID and Google | Accepted | Landed |
| [0067](0067-copying-pages-with-their-child-pages.md) | Copying pages with their child pages, and moving them by a form | Accepted | Landed |
| [0068](0068-oauth-for-ai-assistants.md) | OAuth for AI assistants on the MCP endpoint | Accepted | Landed |
| [0069](0069-deleting-a-space-in-two-steps.md) | Deleting a space in two steps | Accepted | Landed |
| [0070](0070-an-own-stylesheet-without-a-dark-look-turns-the-dark-scheme-off.md) | An own stylesheet without a dark look turns the dark scheme off | Accepted | Landed |
| [0071](0071-exporting-pages-and-lists.md) | Exporting pages as PDF and Word, tables and lists as CSV | Accepted | Landed |
| [0072](0072-search-hits-rated-with-stars.md) | Search hits rated with up to five stars | Accepted | Landed |
| [0073](0073-automatic-full-and-incremental-backups.md) | Automatic full and incremental backups to a destination | Accepted | Landed |
| [0074](0074-catalogs-kept-in-step-with-other-systems.md) | Catalogs kept in step with other systems | Accepted | Landed |
| [0075](0075-mirroring-the-interfaces-of-opendata-swiss.md) | Mirroring the interfaces of opendata.swiss into a catalog | Accepted | Landed |
| [0076](0076-kanban-columns-card-fields-and-free-moves.md) | A kanban keeps its own columns, card fields and card order; moves stay workflow transitions | Accepted | Landed |
| [0077](0077-connectors-keep-catalogs-in-step-with-their-sources.md) | Connectors keep catalog spaces in step with their sources | Accepted | Landed |
| [0078](0078-protecting-items-for-people-and-groups.md) | Protecting an item for people and groups from its page | Accepted | Landed |
| [0079](0079-owner-and-details-lead-the-main-column.md) | Owner and details lead the main column of an item's page | Superseded by ADR-0102 | Superseded |
| [0080](0080-one-page-per-data-set-written-from-the-source.md) | One catalog page per data set, written from everything the source says | Accepted | Landed |
| [0081](0081-the-server-stays-fast-with-tens-of-thousands-of-items.md) | The server stays fast with tens of thousands of items | Accepted | Landed |
| [0082](0082-a-state-no-transition-leaves-is-finished.md) | A state no transition leaves is finished | Accepted | Landed |
| [0083](0083-search-finds-any-word-and-names-the-words-of-each-hit.md) | Search finds any word and names the words of each hit | Accepted | Landed |
| [0084](0084-a-mention-in-a-comment-is-a-notification.md) | A mention in a comment is a notification | Accepted | Landed |
| [0085](0085-ready-made-themes-under-the-corporate-design.md) | Ready-made themes under the corporate design | Accepted | Landed |
| [0086](0086-a-space-is-renamed-its-key-stays.md) | A space is renamed; its key stays | Accepted | Landed |
| [0087](0087-kanban-pictures-and-boards-by-label.md) | Kanban pictures, and a board for every label | Accepted | Landed |
| [0088](0088-protected-passages-of-a-body.md) | Protected passages of a body | Accepted | Landed |
| [0089](0089-a-protected-passage-is-erased-by-its-key.md) | A protected passage is erased by destroying its key | Accepted | Landed |
| [0090](0090-album-folders-uploads-and-picture-labels.md) | Album folders, uploads and labels of pictures | Accepted | Landed |
| [0091](0091-rules-every-view-follows.md) | Rules every view follows | Accepted | Landed |
| [0092](0092-labels-in-search-and-task-counts-on-label-boards.md) | Labels in search, and task counts on the boards by label | Accepted | Landed |
| [0093](0093-the-interface-catalog-is-ordinary-pages.md) | The interface catalog is ordinary pages | Accepted | Landed |
| [0094](0094-a-type-nothing-uses-can-be-removed.md) | A type nothing uses can be removed | Accepted | Landed |
| [0095](0095-language-and-look-in-the-header-and-an-own-start-picture.md) | Language and look in the header, an own start picture, an empty sheet to write on | Accepted | Landed |
| [0096](0096-links-mentions-and-embeds-as-in-a-word-processor.md) | Links, mentions and embeds as in a word processor | Accepted | Landed |
| [0097](0097-videos-in-the-text-the-instance-in-the-tab-done-beside-the-text.md) | Videos in the text, the instance's name in the tab, Done beside the text | Accepted | Landed |
| [0098](0098-every-list-can-be-filtered.md) | Every list can be filtered | Accepted | Landed |
| [0099](0099-the-layout-is-left-aligned.md) | The layout is left-aligned | Accepted | Landed |
| [0100](0100-a-tidy-top-bar-and-columns-that-fold-away.md) | A tidy top bar on every width, and columns that fold away | Accepted | Landed |
| [0101](0101-a-reading-mode.md) | A reading mode | Accepted | Landed |
| [0102](0102-owner-and-details-beside-the-text-sign-in-centred.md) | Owner and details beside the text; the sign-in card centred | Accepted | Landed |
| [0103](0103-the-versions-of-a-file-form-one-stack-in-the-album.md) | The versions of a file form one stack in the album | Accepted | Landed |
| [0104](0104-rules-for-the-older-versions-of-pictures.md) | Rules for the older versions of pictures | Accepted | Landed |
| [0105](0105-the-automatic-clean-up-runs-at-a-fixed-hour.md) | The automatic clean-up of the album runs at a fixed hour | Accepted | Landed |
| [0106](0106-an-embedded-item-is-shown-whole.md) | An embedded item is shown whole | Accepted | Landed |
| [0107](0107-personal-notes-seen-by-their-maker-alone.md) | Personal notes, seen by their maker alone | Accepted | Landed |
| [0108](0108-a-picture-is-copied-in-the-album-and-pasted-into-a-text.md) | A picture is copied in the album and pasted into a text | Accepted | Landed |
| [0109](0109-a-design-logo-and-start-picture-for-the-dark-look-and-the-product-icon-in-the-tab.md) | A design logo and start picture for the dark look, and the product's icon in the browser tab | Accepted | Landed |
| [0110](0110-the-kanbans-page-in-three-columns.md) | The kanbans page in three columns | Accepted | Landed |
| [0111](0111-protecting-removing-and-copying-respect-the-whole-tree.md) | Protecting, removing and copying respect the whole page tree | Accepted | Landed |
| [0112](0112-the-bell-is-the-last-of-a-heads-buttons.md) | The bell is the last of a head's buttons, and the tree makes no pages | Accepted | Landed |
| [0113](0113-ones-notes-from-the-start-page.md) | One's notes from the start page | Accepted | Landed |
| [0114](0114-tasks-in-a-text.md) | Tasks in a text: made below the page, shown as a link or whole, listed by label | Accepted | Landed |
| [0115](0115-who-edits-shows-as-faces-and-readers-follow-the-text.md) | Who edits shows as faces, and readers follow the text | Accepted | Landed |
| [0116](0116-every-view-fits-a-phone.md) | Every view fits a phone | Accepted | Landed |
| [0117](0117-palettes-for-the-drawing-editor.md) | Palettes for the drawing editor from the Excalidraw library collection | Accepted | Landed |
| [0118](0118-spaces-are-called-rooms.md) | Spaces are called rooms | Accepted | Landed |
| [0119](0119-lists-of-figures-and-tables.md) | Lists of figures and tables, and the table of contents by its name | Accepted | Landed |
| [0120](0120-the-swiss-theme-follows-the-confederations-design-system.md) | The Swiss theme follows the Confederation's design system | Accepted | Landed |
| [0121](0121-a-change-feed-own-roles-and-watching-with-read-tokens.md) | A change feed, one's own roles, and watching with read tokens | Proposed | Partial |
| [0122](0122-the-audit-listing-reaches-the-whole-journal.md) | The audit listing reaches the whole journal | Accepted | Landed |
| [0123](0123-the-audit-trail-is-a-hash-chain.md) | The audit trail is a hash chain | Accepted | Landed |
| [0124](0124-restoring-spaces-from-a-backup.md) | Restoring spaces from a backup | Accepted | Landed |
| [0125](0125-archimate-relationships-and-a-microsoft-palette.md) | ArchiMate relationships and a Microsoft palette for the drawing editor | Accepted | Landed |
| [0126](0126-excalidraw-0-18.md) | The drawing editor runs on Excalidraw 0.18 | Accepted | Landed |
| [0127](0127-connectors-read-any-json-source-into-a-type-of-ones-own.md) | Connectors read any JSON source into a type of one's own | Accepted | Landed |
| [0128](0128-the-atlassian-import-as-a-connector.md) | The Atlassian import as a connector | Accepted | Landed |
| [0129](0129-bpmn-diagrams-and-processes-from-a-process-engine.md) | BPMN diagrams in the text, and processes from a process engine with their operations | Proposed | Partial |
| [0130](0130-an-api-description-fills-a-json-source.md) | An API description fills a JSON source | Accepted | Landed |
| [0131](0131-pages-export-as-markdown-and-agents-read-them-so.md) | Pages export as Markdown, and agents read them so | Proposed | Partial |
| [0132](0132-kanban-cards-columns-and-the-status-at-a-glance.md) | Kanban cards, columns and the status, readable at a glance | Accepted | Landed |
| [0133](0133-markdown-is-pasted-into-the-editor-and-converted-in-the-browser.md) | Markdown is pasted into the editor and converted in the browser | Proposed | Partial |
| [0134](0134-kanban-filter-limits-colours-and-finished-cards-by-day.md) | A kanban filters its cards, limits its columns, colours cards by a task's field and lists finished cards by day | Accepted | Landed |
| [0135](0135-a-json-source-is-read-by-page-numbers-or-offsets.md) | A JSON source is read by page numbers or offsets | Accepted | Landed |
| [0136](0136-a-query-language-selects-items-by-their-fields.md) | A query language selects items by their fields | Proposed | Partial |
| [0137](0137-kanban-swimlanes-by-a-task-field-and-relations-on-cards.md) | Kanban swimlanes by a field of the task, and relations on the cards | Accepted | Landed |
| [0138](0138-markdown-from-git-repositories.md) | Markdown from Git repositories: folders as page trees, files in a text | Proposed | Partial |
| [0139](0139-the-boards-of-a-type-and-a-label-show-the-cards-of-a-kanban.md) | The boards of a type and of a label show the cards of a kanban | Accepted | Landed |
| [0140](0140-a-json-source-is-read-for-what-changed.md) | A JSON source is read for what changed | Accepted | Landed |
| [0141](0141-a-board-remembers-its-view-in-the-browser.md) | A board remembers its view in the browser | Accepted | Landed |
| [0142](0142-processes-in-a-drawing.md) | Processes in a drawing, live over its picture where they come from an engine | Proposed | Partial |
| [0143](0143-a-diagram-describes-its-tasks-and-decisions.md) | A diagram describes its tasks and decisions below it, or in its place | Proposed | Partial |
| [0144](0144-forms-and-decisions-from-a-process-engine.md) | Forms and decisions from a process engine in the text | Proposed | Partial |
| [0145](0145-favourite-spaces-come-first-on-the-start-page.md) | Favourite spaces come first on the start page | Accepted | Landed |
| [0146](0146-architecture-sketches-of-releases-from-an-engine.md) | Architecture sketches of releases from an engine in the text | Proposed | Partial |
| [0147](0147-favourite-spaces-come-first-in-every-choice-of-a-space.md) | Favourite spaces come first in every choice of a space | Accepted | Landed |
| [0148](0148-start-forms-and-the-forms-of-a-process.md) | The forms of a process's steps, and start forms that start a process from a page | Proposed | Partial |
| [0149](0149-the-editors-toolbar-follows-the-cursor-and-stays-in-view.md) | The editor's toolbar follows the cursor and stays in view | Accepted | Landed |
| [0150](0150-the-wiki-watches-its-storage.md) | The wiki watches its storage | Accepted | Landed |
| [0151](0151-user-tasks-of-an-engine-become-linked-tasks.md) | User tasks of a process engine become linked tasks, and the engine decides who completes them | Proposed | Partial |
| [0152](0152-a-process-engine-is-connected-with-one-approval.md) | A process engine is connected with one approval, and its people follow without a step of their own | Accepted | Landed |
| [0153](0153-the-product-is-renamed-orbithek.md) | The product is renamed Orbithek | Accepted | Landed |
| [0154](0154-the-mark-is-a-library-in-orbit.md) | The mark is a library in orbit | Accepted | Landed |
| [0155](0155-sealed-data-keeps-its-former-binding.md) | Sealed data keeps its binding to the former name | Accepted | Landed |
| [0156](0156-a-personal-cockpit-look.md) | A personal cockpit look | Accepted | Landed |
| [0157](0157-a-starmap-of-a-space.md) | A starmap of a space | Accepted | Landed |
| [0158](0158-the-starmap-moves-live-physics-and-separating-a-neighbourhood.md) | The starmap moves: live physics and separating a neighbourhood | Accepted | Landed |
| [0159](0159-impact-of-an-item-across-rooms-to-a-chosen-depth.md) | Impact of an item across rooms, to a chosen depth | Accepted | Landed |
| [0160](0160-protected-blocks-and-pictures-of-a-page.md) | Protected blocks and pictures of a page | Accepted | Landed |
| [0161](0161-access-requests-are-answered-from-the-task-list.md) | Access requests are answered from the task list | Superseded by ADR-0162 | Superseded |
| [0162](0162-an-access-request-becomes-a-task-for-the-pages-owner.md) | An access request becomes a task for the page's owner | Accepted | Landed |
| [0163](0163-at-critical-storage-nothing-new-is-created.md) | At critical storage nothing new is created | Accepted | Landed |
| [0164](0164-a-roadmap-by-label-and-a-gantt-chart.md) | A roadmap by label and a Gantt chart | Proposed | Partial |
| [0165](0165-a-starmap-of-the-labels.md) | A starmap of the labels | Proposed | Partial |
| [0166](0166-a-calendar-of-the-items-dates-and-a-field-kind-for-a-point-in-time.md) | A calendar of the items' dates, and a field kind for a point in time | Accepted | Landed |
| [0167](0167-word-templates-give-a-type-its-document.md) | Word templates give a type its document | Accepted | Landed |
| [0168](0168-saved-calendar-views-repeating-dates-and-a-calendar-feed.md) | Saved calendar views, repeating dates with exceptions, and a calendar feed | Accepted | Landed |
| [0169](0169-live-whiteboards-on-drawings.md) | Live whiteboards: a drawing edited by up to twenty people at once, with a lock per element | Accepted | Partial |
| [0170](0170-workshop-tools-on-a-whiteboard.md) | Workshop tools on a whiteboard: notes, voting, a timer and a presentation | Accepted | Landed |
| [0171](0171-comments-on-the-elements-of-a-drawing.md) | Comments on the elements of a drawing | Accepted | Landed |
| [0172](0172-a-drawing-opens-as-a-whiteboard-or-alone.md) | A drawing opens as a whiteboard or alone, and is not saved alone while it is live | Accepted | Landed |
| [0173](0173-pictures-of-the-album-export-as-png-and-jpeg-drawings-also-as-svg.md) | Pictures of the album export as PNG and JPEG, drawings also as SVG | Accepted | Landed |
| [0174](0174-calendars-of-other-services-in-the-calendar.md) | Calendars of other services in the calendar | Accepted | Landed |
| [0175](0175-a-collection-in-the-album-gathers-labelled-pictures-of-every-room.md) | A collection in the album gathers the labelled pictures of every room | Accepted | Landed |
| [0176](0176-pictures-of-the-album-are-presented-as-slides-with-speakers-notes.md) | Pictures of the album are presented as slides, with speaker's notes, in two windows | Accepted | Landed |
| [0177](0177-photo-management-in-the-album.md) | Photo management in the album, with imports from Google Photos and Apple | Accepted | Landed |
| [0178](0178-the-place-of-a-photo-for-its-uploader-alone.md) | The place of a photo for its uploader alone | Accepted | Landed |
| [0179](0179-the-albums-map-has-a-background-by-default.md) | The album's map has a background by default, OpenStreetMap's | Accepted | Landed |
| [0180](0180-pictures-of-the-album-are-renamed-with-all-their-versions.md) | Pictures of the album are renamed, with all their versions, keeping their file type | Accepted | Landed |
| [0181](0181-a-photos-place-set-by-hand-with-suggestions.md) | A photo's place set by hand, with suggestions from a place search | Accepted | Landed |
| [0182](0182-every-file-of-an-item-is-renamed-from-its-file-list.md) | Every file of an item is renamed from its file list | Accepted | Landed |
| [0183](0183-a-user-manual-in-every-ui-language-behind-the-account-menu.md) | A user manual in every UI language, behind the account menu | Accepted | Landed |
| [0184](0184-pictures-are-moved-by-dragging-them-onto-a-folder.md) | Pictures of the album are moved by dragging them onto a folder | Accepted | Landed |
| [0185](0185-the-user-manual-is-kept-current-by-checks.md) | The user manual is kept current by checks, not by memory alone | Accepted | Landed |
| [0186](0186-a-presentation-is-imported-into-the-album-as-slides-with-their-notes.md) | A presentation is imported into the album as slides with their notes | Accepted | Landed |
| [0187](0187-pictures-are-added-where-one-is-in-the-album.md) | Pictures are added where one is in the album, a collection's by its labels | Accepted | Landed |
| [0188](0188-a-moved-file-keeps-its-identity.md) | A file moved to another item keeps its identity | Accepted | Landed |
| [0189](0189-videos-in-the-album.md) | Videos in the album, handled as its pictures are | Accepted | Landed |
| [0190](0190-a-folder-is-deleted-from-the-album.md) | A folder is deleted from the album, into the trash with what it holds | Accepted | Landed |
| [0191](0191-a-starmap-of-all-rooms.md) | A starmap of all rooms, in bubbles per room and type when it is too large | Accepted | Landed |
| [0192](0192-videos-as-slides-and-from-google-photos-and-icloud.md) | Videos as slides, and from Google Photos and shared iCloud albums | Accepted | Landed |
| [0193](0193-a-collection-is-deleted-from-the-album.md) | A collection is deleted from the album, its pictures staying where they are | Accepted | Landed |
| [0194](0194-faces-and-person-albums.md) | Faces found in the browser, named by people, and recognised only where administrators allow it | Accepted | Landed |
| [0195](0195-the-slides-of-a-folder-or-collection-are-ordered-by-hand.md) | The slides of a folder or collection are ordered by hand, by dragging | Accepted | Landed |
| [0196](0196-duplicates-in-the-album.md) | Duplicates in the album, found by the file and by how a picture looks | Proposed | Partial |
| [0197](0197-album-folders-that-show-a-file-share.md) | Album folders that show a file share, as previews, with the share as master | Accepted | Landed |
| [0198](0198-a-photos-time-set-by-hand-and-written-into-the-files-given-out.md) | A photo's time set by hand, and written into the files given out | Proposed | Partial |
| [0199](0199-faces-searched-again-and-suggested-for-a-person.md) | Faces searched again until they can be recognised, and suggested for a person across the album | Proposed | Partial |
| [0200](0200-a-folder-is-moved-from-the-album.md) | A folder is moved from the album, with what it holds | Accepted | Landed |
| [0201](0201-types-of-a-room-defined-by-its-administrators-in-a-type-editor.md) | Types of a room, defined by its administrators in a type editor | Accepted | Landed |
| [0202](0202-field-kinds-for-an-item-several-values-a-rating-and-a-file.md) | Field kinds for an item, several values, a rating and a file | Accepted | Landed |
| [0203](0203-views-of-the-items-of-a-type-as-a-table-a-gallery-or-a-list.md) | Views of the items of a type as a table, a gallery or a list, grouped by a field, also placed in a text | Accepted | Landed |
| [0204](0204-a-labels-page-and-collections-ordered-by-hand.md) | A label's page, and collections ordered by hand | Accepted | Landed |
| [0205](0205-a-daily-note-per-person-and-day.md) | A daily note per person and day | Accepted | Landed |
| [0206](0206-an-item-is-created-where-it-is-mentioned.md) | An item is created where it is mentioned | Accepted | Landed |
| [0207](0207-a-command-palette-an-item-beside-another-and-the-context-of-an-item.md) | A command palette, an item beside another, and the context of an item | Accepted | Landed |
| [0208](0208-a-web-link-becomes-an-item-with-what-its-page-says-about-itself.md) | A web link becomes an item with what its page says about itself | Accepted | Landed |
| [0209](0209-capturing-into-the-wiki-from-anywhere.md) | Capturing into the wiki from anywhere | Accepted | Landed |
| [0210](0210-a-pdf-reader-with-highlights-anchored-as-comments.md) | A PDF reader with highlights anchored as comments | Accepted | Landed |
| [0211](0211-importing-a-folder-of-markdown-notes-and-exported-note-workspaces.md) | Importing a folder of Markdown notes and exported note workspaces | Accepted | Landed |
| [0212](0212-highlights-from-a-reading-service-as-a-connector.md) | Highlights from a reading service as a connector | Accepted | Landed |
| [0213](0213-the-capacity-theme-a-quiet-look-for-notes.md) | The Capacity theme, a quiet look for notes in light and dark | Accepted | Landed |
| [0214](0214-tables-with-formatted-cells-sizes-and-colours.md) | Tables with formatted cells, sized columns and rows, and coloured cells | Accepted | Landed |
| [0215](0215-pictures-on-the-starmap-of-all-rooms.md) | Pictures and drawings on the starmap of all rooms, joined to the items that use them | Accepted | Landed |
| [0216](0216-adr-numbers-assigned-by-the-pull-requests-last-commit.md) | ADR numbers are assigned by the pull request's last commit | Proposed | Partial |
| [0217](0217-golden-files-of-the-current-format-carry-no-version-number.md) | Golden files of the current format carry no version number | Proposed | Partial |
| [0218](0218-roadmap-one-listing-and-pictures.md) | The roadmap and the Gantt chart read their items in one listing and export as PNG and JPEG | Accepted | Landed |
| [0219](0219-recording-sound-into-an-items-files.md) | Recording sound into an item's files | Proposed | Partial |
| [0220](0220-voice-recordings-become-text-in-the-browser.md) | Voice recordings become text in the browser, the recording kept only on request | Proposed | Not started |
| [0221](0221-a-collection-keeps-the-folder-of-its-new-pictures.md) | A collection keeps the folder of its new pictures, for everyone | Accepted | Landed |
| [0222](0222-pictures-added-from-the-album-to-a-folder-are-copied-or-moved.md) | Pictures added from the album to a folder are copied or moved, as one chooses | Accepted | Landed |
| [0223](0223-signed-links-to-a-shares-originals-and-previews-of-raw-and-webp.md) | Signed links to an S3 share's originals, and previews of RAW and WebP | Accepted | Landed |
| [0224](0224-sound-in-the-text.md) | Sound in the text | Proposed | Partial |
| [0225](0225-album-labels-on-the-starmap.md) | A picture's own labels on the starmap | Accepted | Landed |
| [0226](0226-pictures-dropped-onto-a-folder-are-moved-or-copied-as-a-menu-asks.md) | Pictures dropped onto a folder are moved or copied, as a menu asks | Accepted | Landed |
| [0227](0227-radar-and-waterfall-charts-are-drawn-in-an-imported-presentation.md) | Radar and waterfall charts are drawn in an imported presentation | Proposed | Partial |
| [0228](0228-starmap-opens-on-every-room.md) | The starmap opens on every room, and a double-click opens a bubble's room | Accepted | Landed |
| [0229](0229-linking-an-account-to-a-sign-in-elsewhere-and-its-calendar.md) | Linking an existing account to a sign-in at Google or Microsoft, and showing that account's calendar | Accepted | Landed |
| [0230](0230-groups-are-drawn-as-clouds.md) | The groups of the starmap of all rooms are drawn as clouds | Accepted | Landed |
| [0231](0231-pictures-turned-by-hand.md) | Pictures and drawings turned by hand, and the orientation written into the files given out | Proposed | Partial |
| [0232](0232-clouds-take-the-tone-of-their-room.md) | The clouds of the starmap of all rooms take the tone of their room | Accepted | Landed |
| [0233](0233-the-clouds-of-a-room-are-outlined.md) | The clouds of a room lie together and are outlined | Accepted | Landed |
| [0234](0234-a-cloud-collides-by-its-size.md) | A cloud keeps other nodes off by its own size | Accepted | Landed |
| [0235](0235-rooms-keep-apart.md) | Rooms on the starmap of all rooms keep apart as wholes | Accepted | Landed |
| [0236](0236-a-table-is-copied-and-pasted-with-its-formats.md) | A table is copied and pasted with its formats | Proposed | Partial |
| [0237](0237-embedded-text-alone-and-toc-depth.md) | An embed may show its item's text alone, and a table of contents lists headings down to a chosen level | Accepted | Landed |
| [0238](0238-text-colour-and-size-in-table-cells.md) | Text colour and size in table cells | Accepted | Landed |
| [0239](0239-child-pages-to-a-chosen-depth.md) | A list of child pages shows the levels chosen | Accepted | Landed |
| [0240](0240-child-pages-leave-out-types.md) | A list of child pages leaves out the types chosen | Accepted | Landed |
| [0241](0241-numbered-headings.md) | Headings numbered by their level, switched per text | Proposed | Partial |
| [0242](0242-tls-in-the-binary.md) | TLS in the binary, with certificates from files chosen by the name asked for | Accepted | Landed |
| [0243](0243-hsts-and-redirect.md) | A transport policy on request and a redirect from plain HTTP | Accepted | Landed |
| [0244](0244-ca-bundle.md) | The commands that call a server trust an organisation's own certificate authority on request | Accepted | Landed |
| [0245](0245-engine-ca-bundle.md) | Calls to process engines trust an organisation's own certificate authority on request | Accepted | Landed |
| [0246](0246-a-display-name-each-person-chooses.md) | A display name each person chooses | Accepted | Landed |
| [0247](0247-a-page-tree-that-widens-by-dragging.md) | A page tree that widens by dragging | Accepted | Landed |
| [0248](0248-the-provider-names-a-first-display-name.md) | The sign-in provider names a first display name | Accepted | Landed |
| [0249](0249-module-addresses-follow-their-names.md) | Planning and My journal are reached at #/planning and #/journal; the old addresses send on | Accepted | Landed |
| [0250](0250-starmap-items-show-the-page-trees-symbols.md) | Items on the starmap show the page tree's symbols, finished tasks in green | Proposed | Partial |
| [0251](0251-a-shop-and-catalogues-from-an-engine.md) | A process engine's shop in the wiki, and its catalogues maintained as items | Superseded by ADR-0285 | Superseded |
| [0252](0252-a-starmap-in-a-text.md) | A starmap in a text, narrowed at first, a click opening the item | Proposed | Partial |
| [0253](0253-pictures-and-help-links-in-the-manual.md) | Pictures of the UI in the manual, and help links that open its chapters | Proposed | Partial |
| [0254](0254-the-manuals-pictures-kept-current.md) | The manual's pictures are kept current by a check, as its text is | Accepted | Landed |
| [0255](0255-a-role-goes-to-someone-who-exists.md) | A role goes to someone who exists, and a grant that reaches nobody is shown as such | Accepted | Landed |
| [0256](0256-readers-and-members-exist.md) | Readers of protected passages, members of groups and holders of system roles exist | Accepted | Landed |
| [0257](0257-the-administration-marks-principals-without-an-account.md) | The administration marks group members and system role holders without an account | Accepted | Landed |
| [0258](0258-the-start-repairs-only-what-the-operator-names.md) | The start warns when no administrator has an account, and repairs only for the account the operator names | Accepted | Landed |
| [0259](0259-a-folder-is-shown-in-the-order-of-its-slides.md) | A folder or collection is shown in the order of its slides by default | Accepted | Landed |
| [0260](0260-a-slide-deck-in-a-text.md) | A slide deck in a text, kept as it was saved and presented from the text | Proposed | Partial |
| [0261](0261-a-query-field-for-who-made-or-changed-an-item.md) | A query field for who made or changed an item | Accepted | Landed |
| [0262](0262-suspending-and-deleting-accounts.md) | Administrators suspend accounts and delete them, leaving the account's ID as deleted | Accepted | Landed |
| [0263](0263-search-and-starmap-find-items-by-their-creator.md) | Search and starmap find items by their creator; a dropped node stays until released | Accepted | Landed |
| [0264](0264-a-search-field-in-a-text.md) | A search field in a text, narrowed to a room or to a page and the pages below it | Accepted | Landed |
| [0265](0265-search-folds-diacritics.md) | Search compares a letter with a diacritic as the letter without it | Accepted | Partial |
| [0266](0266-the-tab-names-the-view.md) | The browser's tab names the view and the instance | Accepted | Partial |
| [0267](0267-an-item-changes-its-type.md) | An item changes its type and stays the item | Accepted | Partial |
| [0268](0268-a-person-orders-their-rooms.md) | A person puts their rooms in an order of their own | Accepted | Partial |
| [0269](0269-a-changelog-in-the-repository.md) | A changelog kept in the repository | Accepted | Partial |
| [0270](0270-the-trash-keeps-items-for-a-time.md) | The trash keeps items for a time administrators set | Accepted | Partial |
| [0271](0271-list-items-are-indented.md) | List items are indented: a list holds lists | Accepted | Partial |
| [0272](0272-a-master-key-protects-the-keys-file.md) | A master key protects the keys file at rest | Accepted | Partial |
| [0273](0273-a-change-of-type-keeps-the-state.md) | A change of type keeps the state, and is refused when it cannot | Proposed | Partial |
| [0274](0274-a-backup-is-read-with-its-passphrase.md) | A backup is read with its passphrase alone, also under a master key | Proposed | Partial |
| [0275](0275-a-pull-request-says-what-changes.md) | The manual check asks for a line in the changelog | Proposed | Partial |
| [0276](0276-a-rooms-trash-keeps-its-own-time.md) | A room's trash keeps its own time, and says what goes soon | Proposed | Partial |
| [0277](0277-rooms-are-arranged-by-touch-too.md) | Rooms are arranged by touch too, and the order can be dropped | Proposed | Partial |
| [0278](0278-an-svg-is-a-drawing-and-a-request-tells-nothing.md) | A request for an account tells nothing, and an SVG is a drawing | Proposed | Partial |
| [0279](0279-the-shop-shows-one-order-and-searches-directories.md) | The shop draws a directory search itself and gives an order an address | Superseded by ADR-0285 | Superseded |
| [0280](0280-an-import-brings-comments-files-and-history.md) | An import brings comments, files and the source's history | Proposed | Partial |
| [0281](0281-every-dialog-opens-and-closes-alike.md) | Every dialog opens and closes alike | Proposed | Partial |
| [0282](0282-the-description-is-held-against-the-answers.md) | The API's description is held against what the tests see | Proposed | Partial |
| [0283](0283-a-start-decodes-the-log-on-every-core.md) | A start decodes the log on every core; snapshots and compaction wait for a decision | Proposed | Partial |
| [0284](0284-every-view-works-by-touch.md) | Every view works by touch, on a phone and on a tablet | Proposed | Partial |
| [0285](0285-the-shop-is-removed.md) | The shop is removed, and Atlas reads its texts from the pages again | Proposed | Partial |
| [0286](0286-room-requests.md) | People ask an administrator for a room | Accepted | Landed |
| [0287](0287-a-direct-link-to-an-item.md) | A direct link to an item | Accepted | Landed |
| [0288](0288-a-view-starts-at-its-top.md) | A view reached by a link starts at its top; Back and Forward return to where it was left | Accepted | Landed |
| [0289](0289-the-requester-hears-of-the-decision.md) | The requester hears of the decision about a request for a room | Proposed | Partial |
| [0290](0290-administrators-hear-of-a-new-request.md) | Administrators hear of a new request for a room | Proposed | Partial |
| [0291](0291-search-and-starmap-find-items-by-their-contributors.md) | Search and starmap find items by everyone who made or changed them | Proposed | Partial |
| [0292](0292-hidden-pictures.md) | A person hides pictures from their own timeline | Accepted | Landed |
| [0293](0293-places-by-town.md) | The album groups pictures by the town they were taken in | Accepted | Landed |
| [0294](0294-pictures-edited-as-new-versions.md) | Pictures are edited in the browser and saved as new versions | Accepted | Landed |
| [0295](0295-public-links-to-an-album-folder.md) | A link shows an album folder or collection to people without an account | Accepted | Landed |
| [0296](0296-the-gazetteer-is-checked-at-every-release.md) | Every release checks the list of places, and a workflow renews it | Accepted | Landed |
| [0297](0297-folders-hidden-from-ones-own-timeline.md) | Whole folders are hidden from one's own timeline, and every card hides its picture | Proposed | Partial |
| [0298](0298-the-gazetteer-renews-itself-every-quarter.md) | The list of places renews itself every quarter | Proposed | Partial |
| [0299](0299-the-editor-straightens-and-keeps-faces.md) | The picture editor straightens, offers looks, keeps faces and saves large pictures whole | Proposed | Partial |
| [0300](0300-places-in-the-readers-language.md) | Places in the reader's language, by region, in collections, with the list's date | Proposed | Partial |
| [0301](0301-album-sidebar.md) | The album shows its views and a tree of folders in a column, and what is done in one place each | Accepted | Landed |
| [0302](0302-direct-messages.md) | Direct messages between people, read by their participants alone | Proposed | Not started |
| [0303](0303-conversations-read-and-unread.md) | Conversations are read and unread per person, and their messages reach the bell | Proposed | Not started |
| [0304](0304-references-in-direct-messages.md) | References to content in direct messages | Accepted | Landed |
| [0305](0305-messages-in-search.md) | Messages found by the search lead into their conversation | Accepted | Landed |
| [0306](0306-comments-on-pictures-and-slides.md) | Comments on pictures and slides, on the whole picture or on one area of it | Accepted | Landed |
| [0307](0307-data-center-sites-for-the-atlassian-import.md) | The Atlassian import reads Data Center sites, spaces only | Proposed | Partial |
| [0308](0308-open-questions-of-comments-on-pictures.md) | Areas of comments on pictures follow a turn by hand, show in the presenter's window and are counted on the album's cards; copies leave comments behind | Proposed | Partial |
| [0309](0309-shortcuts-for-creating.md) | Shortcuts for creating items and blocks | Proposed | Not started |
| [0310](0310-links-of-a-source-system-lead-to-its-imported-items.md) | Links of a source system lead to its imported items | Proposed | Partial |
| [0311](0311-readers-show-as-faces.md) | Readers show as faces too, and a block the editor did not change is no edit | Proposed | Partial |
| [0312](0312-agents-move-items.md) | Agents move items, with exactly their caller's rights | Proposed | Partial |
| [0313](0313-what-a-comment-on-a-picture-tells.md) | The album's cards count the open comments of a picture, and a comment on a picture tells whom every comment tells | Proposed | Partial |
