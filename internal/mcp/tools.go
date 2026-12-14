package mcp

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"sort"
	"strings"
)

// kind is the JSON type an argument must have.
type kind string

const (
	str     kind = "string"
	integer kind = "integer" // a positive whole number
	boolean kind = "boolean"
	object  kind = "object"
	array   kind = "array"
	anyJSON kind = "" // any JSON value, null included
)

// place says where an argument goes in the request.
type place int

const (
	inPath place = iota
	inQuery
	inBody
)

type param struct {
	Name     string
	Kind     kind
	In       place
	Required bool
	Doc      string
}

// tool is one API request offered to agents.
type tool struct {
	Name, Description string
	Method, Path      string // Path names its path arguments as {name}
	Params            []param
}

// blockFormat describes the body format to agents, so they can write a
// page without reading one first.
const blockFormat = "A body is a list of blocks, each an object with kind and text. Kinds: paragraph, " +
	"heading (level 1-3), bullet and ordered (one block per list item), task (checked true or false; a list item or a task may have indent 1-5, the levels it stands below the first level of its list, an item belonging to the nearest item before it of a lower level), quote, code, " +
	"panel (tone info, note, warning, tip or error), table (text holds rows separated by \\n and cells by \\t; the first row " +
	"is the header; marks format text inside one cell each, and there also {\"type\": \"color\", \"value\": a tone} and {\"type\": \"size\", \"value\": small, large or larger}; widths: a width in pixels per column, 24-2000 or 0 for what its text takes; heights: a least height in pixels per row, 16-1000 or 0; " +
	"cells: a list of {\"row\": 0, \"col\": 1, \"fill\": a tone, \"border\": a tone} in the order of rows and columns, counted from 0 with the header row, " +
	"each tone one of blue, green, yellow, orange, red, purple, teal, gray; text that does not fit wraps), toc, children and divider (no text: a table of contents, a list of child pages, a horizontal rule; a toc may have level 1-3, the deepest level of the headings it lists, or none for every level; children may carry depth, 2 to 5 levels or -1 for every level, none for one, and hideTypes, the type names it leaves out, the pages below such an item shown in its place), embed (ref: an item ID; view text shows the item's text alone, without its title, kind, state and fields, or none for the item whole), " +
	"image (ref: an attachment ID of the item, text the caption, width 10-100 percent of the column or absent for its own size, align left or right to let text flow beside it, or center), " +
	"audio (ref: an attachment ID of the item holding sound a browser plays, such as a recording: WebM, Ogg, MP4, MP3 or WAV; text the caption), " +
	"bpmn (ref: an attachment ID of the item holding a BPMN 2.0 model, text the caption), process (engine: a process engine's ID, process: a BPMN process ID, text the caption; shows the process's newest version), " +
	"form (engine: a process engine's ID, form: the form's ID there, process: the BPMN ID of the process whose steps name it, or absent, text the caption; shows the form as the engine keeps it), " +
	"decision (engine: a process engine's ID, decision: the decision's ID there, text the caption; shows the decision's newest deployed version), " +
	"architecture (engine: a process engine's ID, application: the application's ID there, release: a version, or absent for the newest release with a sketch, " +
	"layers: some of strategy, business, application, data, technology in this order, or absent for the engine's default, text the caption; shows the release's architecture sketch), " +
	"startform (engine: a process engine's ID, link: the token of a public start link there, 32-128 lower-case hexadecimal digits, process: the BPMN ID of the process it starts, or absent, " +
	"prefill: a list of {\"field\": a field's key, \"from\": username, email, page or url} filled in beforehand with what this site knows of the reader, or absent, text the caption; " +
	"shows the link's form, which a reader fills in and sends to start the process); " +
	"view (layout table, gallery or list; itemType: a type name, or absent for every type; space: a space key, or absent for every space the reader reads; query: a query, or absent; " +
	"group: state, labels or field:<name>, or absent; columns: a list of key, title, state, labels, space, type, updated and field:<name>, or absent for the default; sort: a column, - before it for descending, or absent; " +
	"shows the items the reader may read, computed when shown); " +
	"starmap (space: a space key, * for every space the reader reads, or absent for the space of the item; label: a label, or absent; search: a search text, or absent; " +
	"hideTypes: the type names it leaves out, or absent; hideKinds: some of done, label, outside, picture, or absent; depth: 1-3 for the neighbourhood of the item, or absent for the whole map; " +
	"shows the starmap the reader may read, narrowed so when shown; a click on an item opens it); " +
	"slides (files: the slides in their order, IDs of files of the item, each once, at most 500 — copies of the pictures of an album folder, uploaded to the item with sourceItem and sourceAttachment, with their speaker's notes; " +
	"ref: the ID of the album folder or collection they were copied from, to update the deck from later; text: a plain caption, or empty; " +
	"shows the slides as they were kept, to step through and present; a version of the text keeps its slides); " +
	"search (scope: absent to search a space, page for a page alone, tree for a page and every page below it, below for the pages below it only; " +
	"space: with no scope, a space key, or absent for the space of the item; ref: with a scope, the ID of the page, or absent for the item itself; " +
	"label: a label every hit carries, lower case as stored, or absent; itemType: a type name every hit is of, or absent; " +
	"shows a search field whose hits, the items the reader may read, appear below it; the reader may choose another scope while reading, not the label or type), " +
	"a bpmn or process block may have view both (the diagram and below it the description of its tasks and decisions) or text (the description only), or none for the diagram alone; " +
	"a form block alike, with the list of its fields as its description. " +
	"Paragraphs, headings, quotes and panels may have align center, right or justify. " +
	"Inline formats are marks over the text, counted in Unicode code points: " +
	"{\"type\": \"bold\"|\"italic\"|\"underline\"|\"strike\"|\"highlight\"|\"code\"|\"link\" (with href)|\"mention\" (with ref, an item ID), \"start\": 0, \"end\": 5}; " +
	"in every block of text but code, and in a table's cell, also {\"type\": \"color\", \"value\": a tone} and {\"type\": \"size\", \"value\": small, large or larger}. " +
	"Example: [{\"kind\":\"heading\",\"level\":1,\"text\":\"Runbook\"},{\"kind\":\"paragraph\",\"text\":\"Stop the writers first.\"," +
	"\"marks\":[{\"type\":\"bold\",\"start\":0,\"end\":4}]},{\"kind\":\"bullet\",\"text\":\"db1\"},{\"kind\":\"bullet\",\"text\":\"db2\"}]."

// fieldValues describes the values of the field kinds to agents (ADR-0166,
// ADR-0202).
const fieldValues = "By kind: text, url, enum and user (a user ID) as strings; number as a number; bool as true or false; date as 2026-10-01; " +
	"datetime as RFC 3339 with an offset; item as the ID or key of a readable item, of the field's targets if it names any; " +
	"multi as a list of the field's values, e.g. [\"web\", \"ios\"]; rating as a whole number from 1 to 5; " +
	"file as the attachment ID of one of the item's own files, as the links of get_item_markdown name them."

// queryLanguage describes the query language (ADR-0136) to agents.
const queryLanguage = "A query is conditions joined with AND, OR, NOT and parentheses, then optionally ORDER BY field [ASC|DESC], further fields after commas. " +
	"A condition is field = value, !=, <, <=, >, >=, ~ (every word of the value occurs), !~, field IN (a, b), field NOT IN (...), field IS EMPTY, field IS NOT EMPTY. " +
	"Fields: id, key, title, type, space, state, parent and ancestor (an item's key or ID), label, text (title, key, body, text properties, labels, comments; ~ only), " +
	"body and comment (~ and IS EMPTY), created, updated, creator, contributor (every user who created or changed the item), finished (true when the workflow is done), " +
	"and any property by its name, as list_types names them; " +
	"quote a name with spaces, or a property whose name is also a built-in field's, e.g. \"due date\". Values with spaces or commas are quoted. " +
	"Dates are 2026-10-01, a time is RFC 3339, -7d, 2w, +12h and -1y count from now; functions: now(), startOfDay(), endOfDay(), startOfWeek(), endOfWeek(), " +
	"startOfMonth(), endOfMonth(), startOfYear(), endOfYear(), each with an optional offset such as -1, and currentUser(), your caller. " +
	"A user field takes a username or a user ID; an item field an item's key or ID; a multi field = value holds when the item has that value among others; " +
	"a rating compares as a number. != and NOT IN also hold for items without the field. A mistake is answered with the character where it is."

var (
	refParam = param{"ref", str, inPath, true, "The item's ID or key, e.g. PLAT-12."}
	paging   = []param{
		{"limit", integer, inQuery, false, "Items per page, 1 to the server's page budget; 100 if absent."},
		{"after", str, inQuery, false, "The 'next' cursor of the previous page."},
	}
)

// tools are the API routes offered to agents (ADR-0012). Not offered, on
// purpose: trashing, restoring, purging and redacting items, item
// restrictions, removing relations, editing or deleting comments and
// resolving comment threads (they
// change who sees what, or destroy content, and are a person's decision;
// ADR-0035); administration of types — of the installation and of a
// space alike (ADR-0201): defining a type shapes what every person of a
// space works with, and is a person's decision —,
// spaces, roles, groups, users and backups; whether a sign-in creates
// accounts and linking an account to a sign-in elsewhere (ADR-0229); and
// everything about credentials. An agent with an administrator's token still cannot reach
// them through this adapter.
// Suspending, reactivating and deleting accounts are not offered either
// (ADR-0262): they decide who may sign
// in at all, and deleting cannot be undone.
//
// Moving an item with its subtree, to another parent or space, is offered
// (ADR-draft-agents-move-items): it destroys nothing and is undone by
// moving back, and the API holds an agent to exactly what its caller may
// do in the browser — editing the whole subtree and creating where it
// goes. A move may change who reads the item, as the restrictions of its
// new ancestors and the roles of its new space apply to it; the tool
// says so, and an agent moves only what it was asked to. Copying, placing
// among siblings by hand (before), and moving files between items
// (ADR-0188) stay a person's.
//
// A page as Markdown (ADR-0131) is offered as a read: it gives an agent the
// text as a person reads it, protected passages veiled, with exactly the
// caller's rights; the ZIP archive with pictures is for people.
//
// A request to read a protection is a task (ADR-0162): an agent finds the
// tasks of requests as any task, with query_items or find_items by the
// label access-request, and the list of ADR-0161 is gone with its route.
// Granting and declining are not offered, as they change who reads
// (ADR-0088).
//
// Of the change feed and the own-roles query (ADR-0121), the reads are
// offered: list_changes without its wait, as a tool call answers at once,
// and get_own_roles. Watching and unwatching are not offered: they are
// the caller's own subscription, which an agent does not take out or end
// on a person's behalf.
//
// The process engines' routes (ADR-0129), their forms and decisions
// (ADR-0144), the architecture sketches of their applications (ADR-0146)
// and their public start links (ADR-0148) included, are not offered:
// whether agents read an engine's processes, forms, decisions, sketches
// and operations through this server, with the engine's credential rather
// than their own, or start its processes, is a decision of its own.
// Nor are a person's connections to engines and the work on a linked
// task (ADR-0151): completing a task is deciding, and an agent works tasks
// at the engine with a grant of its own.
//
// The Word templates of types (ADR-0167) are not offered: keeping them is
// the administration of the corporate design, and a page's frame as its
// template's document is drawn for people. An agent creating a page of
// such a type gets its start text as any caller does, and reads the page
// as Markdown. Moving a page to a newer template version is not offered
// either: it changes how a document others answer for looks.
//
// Of the live whiteboards (ADR-0169), agents make one, read one and
// change it with plain changes; the live stream, the raw operations and
// the checkpoints are a browser's, and starting or ending a vote, the
// timer and a presentation are a person's (ADR-0170).
//
// Of a label's page (ADR-0204), reading it is offered: it tells an agent
// what a label is about and the order its items were put in by hand.
// Describing a label is creating an item, which create_item does with the
// type topic; ordering the items by hand is a person's arrangement and
// is not offered, nor is forgetting it. The views of ADR-0203 are the
// browser's: an agent reads the same items with query_items, and a view
// placed in a text is a block that commit_body writes.
//
// The album (ADR-0054) is not offered, and with it neither the speaker's
// notes of its pictures (ADR-0176): an agent that cannot list the
// pictures would write notes for slides it never saw; whether agents
// read and annotate the album is a decision of its own. Renaming its pictures
// (ADR-0180) is not offered for the same reason, nor moving files to
// another item (ADR-0188): a move takes a file out of an item and changes
// who may read it. Nor is the order of the slides of a folder or
// collection set by hand (ADR-0195): it orders pictures an agent cannot
// list.
//
// The album's photo management (ADR-0177) is not offered: thumbnails, map
// tiles and ZIP archives are for browsers, favourites are a person's own,
// and the imports from Google Photos and shared iCloud albums act with a
// person's sign-in at another service. An agent finds pictures, their
// photo data included, in the files of the items it reads. Nor are the
// album's duplicates (ADR-0196): they serve its upload and its view of
// duplicates in the browser, and an agent compares files by their SHA-256. Setting when a
// photo was taken by hand (ADR-0198) is not offered either: it changes
// every file of the picture given out, and an agent that cannot list the
// album would date pictures it never saw. Nor is turning a picture by hand
// (ADR-0231), for the same reasons: it changes
// every file of the picture given out, and an agent would turn pictures it
// never saw.
//
// The import of notes (ADR-0211) is not offered: its body is a ZIP
// archive a person uploads, which no tool argument carries, and it
// writes a whole tree of pages into a room as a room administrator's
// decision. An agent writes pages one at a time with create_item and
// commit_body, converting the Markdown itself. Connectors, the one to a
// reading service (ADR-0212) included, are administration.
// Highlights in a PDF (ADR-0210) are comments: agents read them with
// list_comments and make them with add_comment, naming the PDF, a page
// and the quote, which the reader finds on the page. The reader's own
// route, the versions of a PDF for drawing it, is not offered: it serves
// a browser that draws the pages. No tool lists an item's files, so an
// agent names a PDF whose file it was given or read in a highlight; a
// tool for the files is an open question of ADR-0210.
// Comments on pictures and slides
// (ADR-0306) are made the same way,
// naming the picture's file and, if they like, one area of it.
// Web links (ADR-0208) are offered as items: saving a page as a web link
// item and reading its page again, which act on items an agent may
// change. What a page says about itself without keeping it
// (/api/linkpreview) is not offered: an agent reads the web itself, and
// would only borrow the server's address to read it.
// A person's daily notes (ADR-0205) are offered as opening one's note of
// a day, which makes it when it is missing and is never destructive; the
// text is then changed with commit_body, as any item's. Choosing the room
// the notes go to is a person's own setting, like watching, and is not
// offered; nor are the days listed or a paragraph appended, which
// get_item, query_items by the label daily-note and commit_body cover. The
// context of an item (ADR-0207) is offered as a read.
var tools = []tool{
	{Name: "list_spaces", Description: "List the spaces the caller holds a role in.", Method: "GET", Path: "/api/spaces"},
	{Name: "request_space", Description: "Ask an administrator for a space (a room): a proposed key of upper-case letters and digits, a name and what it is for. " +
		"Refused unless administrators allow requests; at most a few of the caller's requests wait at once. An administrator decides and may choose another key; " +
		"an approved request makes the caller the space's administrator.",
		Method: "POST", Path: "/api/space-requests", Params: []param{
			{"key", str, inBody, true, "The proposed space key, e.g. DOCS."},
			{"name", str, inBody, true, "The space's name."},
			{"purpose", str, inBody, true, "What the space is for, at most 500 characters."},
		}},
	{Name: "list_space_requests", Description: "The caller's own requests for a space, the newest first, with what became of them: waiting, approved (with the space created), rejected (with the reason) or withdrawn; open says whether one may ask.",
		Method: "GET", Path: "/api/space-requests"},
	{Name: "get_own_roles", Description: "The caller's own roles: the system roles held, and every space role granted to the caller, directly or through a group (via), one entry per grant.",
		Method: "GET", Path: "/api/me/roles"},
	{Name: "list_changes", Description: "The change feed: what happened, oldest first, to the items the caller watches (and their ancestors and watched spaces) after the event after, " +
		"and to the caller's own roles. An entry's item is empty when the caller may not read the item now. Continue from last; without after, the answer is the newest event to start from.",
		Method: "GET", Path: "/api/changes", Params: []param{
			{"after", integer, inQuery, false, "The last of the previous answer; absent to start from now."},
			{"limit", integer, inQuery, false, "Entries per page, 1 to the server's budget; 100 if absent."},
		}},
	{Name: "list_types", Description: "List the item types with their fields and workflows; read it before creating an item or setting a property. " +
		"A type with a space belongs to that space: its items live only there. With space, only the types an item of that space may have.",
		Method: "GET", Path: "/api/types", Params: []param{{"space", str, inQuery, false, "A space key, e.g. PLAT, to list only the types its items may have."}}},
	{Name: "find_items", Description: "Find readable items by space, type, state, parent, label or a property's value, paged. The answer's total says whether it is exact. " +
		"To keep a catalog in step with another system, find an item by the identifier it has there with where, before creating it.",
		Method: "GET", Path: "/api/items", Params: append([]param{
			{"space", str, inQuery, false, "A space key, e.g. PLAT."},
			{"type", str, inQuery, false, "A type name, e.g. task."},
			{"state", str, inQuery, false, "A workflow state, e.g. open."},
			{"parent", str, inQuery, false, "The ID of the containing item."},
			{"label", str, inQuery, false, "A label the items carry, e.g. runbook."},
			{"where", str, inQuery, false, "A property's value, as <field>=<value>, e.g. source-id=4f2a; a date as YYYY-MM-DD, a point in time (datetime) as RFC 3339 in UTC, e.g. 2026-11-09T13:30:00Z."},
		}, paging...)},
	{Name: "query_items", Description: "Select readable items with the query language, in its order, paged. " + queryLanguage,
		Method: "GET", Path: "/api/items", Params: append([]param{
			{"query", str, inQuery, true, "The query, e.g. type = task AND assignee = currentUser() AND state != done ORDER BY due."},
		}, paging...)},
	{Name: "get_label_page", Description: "The page of a label: the first item of the type topic your caller reads that describes it, with the items carrying the label in the order set by hand on it (order, IDs of items your caller reads; the others come after, in the order they were made). " +
		"page is null when the label has no page; find the items carrying it with find_items by label.",
		Method: "GET", Path: "/api/labels/{label}/page", Params: []param{
			{"label", str, inPath, true, "The label, e.g. onboarding."},
		}},
	{Name: "get_governance", Description: "The governance check of a space: sensitive data, stale items, implausible values and empty recommended fields, and items due for review, " +
		"each with the person responsible. Fix what can be fixed, e.g. a missing contact; a review is a person's decision.",
		Method: "GET", Path: "/api/spaces/{space}/governance", Params: []param{
			{"space", str, inPath, true, "The space key."},
		}},
	{Name: "search_items", Description: "Full-text search over readable items, best match first, paged. An item holding any of the words is a hit; each hit names the words it holds (matched) and those it does not (missing), and rates itself with 1 to 5 stars.",
		Method: "GET", Path: "/api/search", Params: append([]param{
			{"q", str, inQuery, true, "Words to find; every word must occur."},
			{"space", str, inQuery, false, "Limit to a space key."},
			{"type", str, inQuery, false, "Limit to a type name."},
			{"state", str, inQuery, false, "Limit to a workflow state."},
			{"label", str, inQuery, false, "Limit to items that carry this label."},
			{"within", str, inQuery, false, "Limit to a page, by ID or key; needs scope."},
			{"scope", str, inQuery, false, "With within: page (the page alone), tree (the page and every page below it) or below (the pages below it only)."},
		}, paging...)},
	{Name: "get_item", Description: "Get one item: title, type, state, properties and body. A protected passage your caller may not read shows as ▒▒▒▒▒▒▒▒ under a mark of type secret; protected blocks they may not read show as one paragraph ▒▒▒▒▒▒▒▒ whose secret names the protection; secrets says who protected it.", Method: "GET", Path: "/api/items/{ref}",
		Params: []param{refParam}},
	{Name: "get_item_markdown", Description: "Get one item as Markdown to read: title, properties and body, the items it embeds as quotes, pictures linked to their attachments. " +
		"A protected passage your caller may not read shows as ▒▒▒▒▒▒▒▒. To change a body, use commit_body with blocks, not Markdown.",
		Method: "GET", Path: "/api/items/{ref}/export/md", Params: []param{refParam,
			{"children", boolean, inQuery, false, "true adds every readable page below the item, as a handbook."}}},
	{Name: "get_history", Description: "The item's history: who changed what, and when.", Method: "GET", Path: "/api/items/{ref}/history",
		Params: []param{refParam}},
	{Name: "get_relations", Description: "Typed relations at one end of the item.", Method: "GET", Path: "/api/items/{ref}/relations",
		Params: []param{refParam, {"direction", str, inQuery, false, "outgoing (default) or incoming."}}},
	{Name: "get_embeds", Description: "How the items embedded in the body render; unreadable ones show as restricted.",
		Method: "GET", Path: "/api/items/{ref}/embeds", Params: []param{refParam}},
	{Name: "create_item", Description: "Create an item, e.g. a page, with its body in the same step. Required fields of its type " +
		"must be given in properties. Read list_types first for the types and list_spaces for where you may write. " + blockFormat,
		Method: "POST", Path: "/api/items", Params: []param{
			{"space", str, inBody, true, "The space key."},
			{"type", str, inBody, true, "The type name, e.g. page."},
			{"title", str, inBody, true, "The title."},
			{"parent", str, inBody, false, "The ID of the item to place it under, e.g. a parent page."},
			{"properties", object, inBody, false, "Field values by field name. " + fieldValues},
			{"body", array, inBody, false, "The item's first body, as blocks; only for types with a body."},
			{"numbered", boolean, inBody, false, "true numbers its headings by their levels (1, 1.1, 1.1.1), false does not; left out, the item does as its type says (list_types: numbered)."},
		}},
	{Name: "get_tree", Description: "The pages of a space in their order, one level at a time: the top of the space, or the children of parent. " +
		"Each entry says whether it has children. With depth, each entry holds its children to that many levels, unpaged; truncated says the list was cut at the server's budget, the upper levels kept whole, and more marks an entry whose children are left out; under names the left-out item an entry stands in place of.",
		Method: "GET", Path: "/api/spaces/{space}/tree", Params: append([]param{
			{"space", str, inPath, true, "The space key."},
			{"parent", str, inQuery, false, "The ID of the page whose children to list; absent for the top of the space."},
			{"depth", str, inQuery, false, "How many levels to list, 1 to 5 or all; absent for one level, paged."},
			{"hide", str, inQuery, false, "With depth: type names separated by commas whose items are left out; the items below one take its place and level."},
		}, paging...)},
	{Name: "get_starmap", Description: "The starmap of a space (ADR-0157): its readable items, their pictures and the labels at least two of them share, as nodes, " +
		"with containment (parent), relations, mentions, embeds, pictures and their originals (copy) and labels as edges; readable items of other spaces " +
		"related to the space are nodes marked outside. truncated says the map was cut at the server's budget, the space's items kept first.",
		Method: "GET", Path: "/api/spaces/{space}/starmap", Params: []param{
			{"space", str, inPath, true, "The space key."},
		}},
	{Name: "get_impact", Description: "The impact of an item (ADR-0159): what depends on it (direction affected: its children, the items whose relations, mentions or embeds point at it, " +
		"its pictures and their copies) or what it depends on (direction dependson), across rooms, breadth first to a depth. Each node carries its distance in hops " +
		"and the edges that reached it (via); nodes of another room than the item's are marked outside. Labels are no dependency. Only items your caller may read " +
		"are walked, never through one they may not. truncated says the walk was cut at the server's budget, the nearest kept; complete that nothing further is reachable.",
		Method: "GET", Path: "/api/items/{ref}/impact", Params: []param{refParam,
			{"direction", str, inQuery, false, "affected (default) or dependson."},
			{"depth", str, inQuery, false, "1 (default) to 5 hops, or all."},
			{"picture", str, inQuery, false, "An attachment ID of the item's picture, to start at that picture instead."}}},
	{Name: "get_context", Description: "The context of an item (ADR-0207): the items that refer to it (references: relations made by hand, mentions, embeds and links in their texts, " +
		"each with kind, count and the sentence it stands in where it stands in a text), the items that share its labels (shared, the most labels in common first), " +
		"and the daily notes that mention or link it (daily, newest day first). Only items your caller may read; more says a list was cut at the server's budget.",
		Method: "GET", Path: "/api/items/{ref}/context", Params: []param{refParam}},
	{Name: "open_daily_note", Description: "Open your caller's daily note of a day (ADR-0205): the note when there is one, else it is made in the room they chose for their daily notes, " +
		"readable and editable by them alone, and created is true. Opening twice gives the same note. Without a chosen room a note is not made (409, needsRoom); " +
		"add to it with commit_body.",
		Method: "POST", Path: "/api/daily/{date}", Params: []param{
			{"date", str, inPath, true, "The day, YYYY-MM-DD, in your caller's calendar."},
			{"title", str, inBody, false, "The title of a new note; its day, as 2026-11-12, if absent."}}},
	{Name: "set_labels", Description: "Replace an item's labels, e.g. [\"runbook\", \"ops\"]: lower case words, digits and dashes.",
		Method: "PUT", Path: "/api/items/{ref}/labels", Params: []param{refParam, {"labels", array, inBody, true, "All labels the item carries afterwards."}}},
	{Name: "set_title", Description: "Change an item's title.", Method: "PUT", Path: "/api/items/{ref}/title",
		Params: []param{refParam, {"title", str, inBody, true, "The new title."}}},
	{Name: "set_property", Description: "Set one property of an item; null unsets it. State changes go through transition.",
		Method: "PUT", Path: "/api/items/{ref}/properties/{field}", Params: []param{
			refParam,
			{"field", str, inPath, true, "The field name."},
			{"value", anyJSON, inBody, true, "The new value, of the field's kind, or null. " + fieldValues},
		}},
	{Name: "transition", Description: "Perform a workflow transition, e.g. finish.", Method: "POST", Path: "/api/items/{ref}/transitions",
		Params: []param{refParam, {"name", str, inBody, true, "The transition's name."}}},
	{Name: "move_item", Description: "Move an item with every item below it: below another item (parent), e.g. a task into a daily note, or to the top of a space. " +
		"Needs the right to edit the item and everything below it, and to create where it goes (to edit the new parent, or to be an editor of the space for its top), as in the browser. " +
		"Moving to another space gives the moved items keys of that space; their old keys keep leading to them. " +
		"Who may read the item can change: the restrictions of its new parent and the pages above it, and the roles of its new space, apply to it from then on, and those of its old place no longer do; " +
		"move only what your caller asked you to. Undone by moving it back. Answers the item as it is after the move.",
		Method: "POST", Path: "/api/items/{ref}/move", Params: []param{
			refParam,
			{"parent", str, inBody, false, "The new parent's ID or key, e.g. the key of a daily note from open_daily_note; absent or empty for the top of the space."},
			{"space", str, inBody, false, "The key of the space to move to; absent, the new parent's space, or the item's own space when it goes to the top."},
		}},
	{Name: "plan_type_change", Description: "Tell what changing an item to another type would do, without changing it: the fields whose values are kept and dropped, " +
		"the required fields of the new type still empty, and the state the item would be in, or stateMissing, the state the new type lacks, which refuses the change.",
		Method: "POST", Path: "/api/items/{ref}/type/plan", Params: []param{
			refParam,
			{"type", str, inBody, true, "The type the item would change to, e.g. decision."},
			{"properties", object, inBody, false, "Values for fields of the new type, by field name. " + fieldValues},
		}},
	{Name: "change_type", Description: "Change an item to another type, e.g. a task into a decision. The item stays the item: its ID, key, place, text, files, comments, labels and history are kept. " +
		"Values that the new type's fields of the same name and kind take are kept, the others are lost; the state is kept; when the new type's workflow lacks it the change is refused (move the item to a state both have first), and an item without a state begins at that workflow's first state. " +
		"Read plan_type_change first. Refused for web links, daily notes, labels' pages, the album's folders and collections and items another system manages.",
		Method: "PUT", Path: "/api/items/{ref}/type", Params: []param{
			refParam,
			{"type", str, inBody, true, "The type the item changes to."},
			{"properties", object, inBody, false, "Values for fields of the new type, by field name; every field it requires that would be empty must be given. " + fieldValues},
		}},
	{Name: "commit_body", Description: "Replace the item's body with a new version; the earlier one stays in the history. " +
		"Refused while people edit it in a live session, and when it holds protected passages your caller may not read. To add to the end of a body, use append_to_body. " + blockFormat,
		Method: "PUT", Path: "/api/items/{ref}/body", Params: []param{refParam, {"blocks", array, inBody, true, "The body's blocks."},
			{"numbered", boolean, inBody, false, "true numbers the headings by their levels (1, 1.1, 1.1.1) in the text, its table of contents and its exports, false stops it; left out, the body keeps what it had."}}},
	{Name: "append_to_body", Description: "Add blocks at the end of an item's body in one step, without sending the body back; the earlier version stays in the history. " +
		"Refused while people edit it in a live session, and when it holds protected passages your caller may not read. " + blockFormat,
		Method: "POST", Path: "/api/items/{ref}/body/blocks", Params: []param{refParam, {"blocks", array, inBody, true, "The blocks to add."}}},
	{Name: "save_web_link", Description: "Save a web page as a web link item (type weblink, defined when there is none): its address in the field url, " +
		"and, where the server reads web pages, the page's title, site, description, author, day of publication and picture. The answer names a problem when the page could not be read; the link is saved all the same.",
		Method: "POST", Path: "/api/weblinks", Params: []param{
			{"url", str, inBody, true, "The page's address, http or https."},
			{"space", str, inBody, true, "The space's key."},
			{"parent", str, inBody, false, "The ID of the item it goes below."},
			{"title", str, inBody, false, "Its title; the page's own when absent."},
			{"quote", str, inBody, false, "Text kept from the page, plain; each paragraph becomes a quote of the body."},
			{"text", boolean, inBody, false, "true takes the page's main text into the body."},
		}},
	{Name: "read_web_link_again", Description: "Read the page of an item's url field again, where the server reads web pages: its fields site, description, author and published, where its type has them, " +
		"and its picture, a new version when it changed; text true also takes the page's main text below the body.",
		Method: "POST", Path: "/api/items/{ref}/weblink", Params: []param{refParam, {"text", boolean, inBody, false, "true takes the page's main text below the body."}}},
	{Name: "add_relation", Description: "Relate two items with a typed relation, e.g. blocks or implements.",
		Method: "POST", Path: "/api/relations", Params: []param{
			{"type", str, inBody, true, "The relation type."},
			{"from", str, inBody, true, "The source item's ID."},
			{"to", str, inBody, true, "The target item's ID."},
		}},
	{Name: "list_comments", Description: "The item's comments, oldest first, paged. A deleted comment is listed without text.",
		Method: "GET", Path: "/api/items/{ref}/comments", Params: append([]param{refParam}, paging...)},
	{Name: "add_comment", Description: "Comment on an item, in plain text: on the whole item, on a passage of its body (anchor), or in answer to a comment (reply). Needs the right to edit the item.",
		Method: "POST", Path: "/api/items/{ref}/comments", Params: []param{refParam,
			{"text", str, inBody, true, "The comment, plain text."},
			{"anchor", object, inBody, false, "The passage commented on: {\"quote\": text of one body block, \"prefix\" and \"suffix\": up to 32 characters before and after it, to tell apart passages of the same text}; " +
				"or an element of a whiteboard: {\"drawing\": the whiteboard's file, \"element\": the element's ID as get_whiteboard lists it, \"quote\": its text}; " +
				"or a highlight in a PDF file of the item: {\"file\": the PDF's file (any version), \"page\": the page number from 1, \"quote\": text on that page, " +
				"\"color\": yellow, green, blue, pink or purple, or absent for yellow}; " +
				"or a picture or slide of the item: {\"file\": the picture's file (any version), \"rects\": absent for the whole picture, or one area [{\"x\", \"y\", \"w\", \"h\"}] in fractions of the picture from its top left corner}."},
			{"reply", str, inBody, false, "The ID of the comment answered; the answer joins its thread."},
		}},
	{Name: "create_whiteboard", Description: "Make a whiteboard in an item the caller may edit: an empty drawing at the end of its body, which people and agents edit live. Answers its file, which names it in the other whiteboard tools.",
		Method: "POST", Path: "/api/items/{ref}/whiteboards", Params: []param{refParam,
			{"title", str, inBody, false, "The whiteboard's title, its caption in the body."},
		}},
	{Name: "get_whiteboard", Description: "Read a whiteboard: its elements in plain terms (id, kind: note, rectangle, ellipse, diamond, text, arrow, line, freedraw, image or frame; text, " +
		"position and size in pixels, colour, the frame it lies in, the ends of an arrow, who is working on it, its votes once a vote is closed), " +
		"who takes part, and the timer, vote and presentation of a live workshop. live says whether people are in it now.",
		Method: "GET", Path: "/api/items/{ref}/whiteboards/{file}", Params: []param{refParam,
			{"file", str, inPath, true, "The whiteboard's file: an attachment ID of the drawing, any of its versions."},
		}},
	{Name: "change_whiteboard", Description: "Change a whiteboard while people may be working on it, all changes or none. Each change is an object with op: " +
		"note (text, colour: yellow, green, blue, pink, orange, violet or #rrggbb, frame: a frame's id, x and y or placed below the scene or inside the frame, width, height), " +
		"shape (shape: rectangle, ellipse or diamond, text, colour, frame, x, y, width, height), text (text, colour, frame, x, y), frame (text: its name, x, y, width, height), " +
		"connect (from and to: element ids, text: the arrow's label, colour), edit (id, text), move (id, x, y: its new top left corner), colour (id, colour), delete (id), " +
		"vote and unvote (id: a note or shape, while a vote is open). An element someone is working on is refused with their name. Answers the element each change made or changed.",
		Method: "POST", Path: "/api/items/{ref}/whiteboards/{file}/changes", Params: []param{refParam,
			{"file", str, inPath, true, "The whiteboard's file: an attachment ID of the drawing, any of its versions."},
			{"changes", array, inBody, true, "The changes, in order."},
		}},
}

func find(name string) *tool {
	for i := range tools {
		if tools[i].Name == name {
			return &tools[i]
		}
	}
	return nil
}

func (t tool) describe() map[string]any {
	props := map[string]any{}
	required := []string{}
	for _, p := range t.Params {
		schema := map[string]any{"description": p.Doc}
		if p.Kind != anyJSON {
			schema["type"] = string(p.Kind)
		}
		if p.Kind == integer {
			schema["minimum"] = 1
		}
		props[p.Name] = schema
		if p.Required {
			required = append(required, p.Name)
		}
	}
	return map[string]any{
		"name":        t.Name,
		"description": t.Description,
		"inputSchema": map[string]any{"type": "object", "properties": props, "required": required, "additionalProperties": false},
	}
}

// request turns a tool's arguments into the API request. Arguments are
// checked here only for shape; what they mean is the API's to judge.
func (t tool) request(raw json.RawMessage) (method, path string, body []byte, err error) {
	args := map[string]any{}
	if len(bytes.TrimSpace(raw)) > 0 && string(raw) != "null" {
		dec := json.NewDecoder(bytes.NewReader(raw))
		dec.UseNumber()
		if err := dec.Decode(&args); err != nil {
			return "", "", nil, errors.New("arguments must be a JSON object")
		}
	}
	known := map[string]bool{}
	for _, p := range t.Params {
		known[p.Name] = true
	}
	var unknown []string
	for name := range args {
		if !known[name] {
			unknown = append(unknown, name)
		}
	}
	if len(unknown) > 0 {
		sort.Strings(unknown)
		return "", "", nil, fmt.Errorf("unknown arguments %s", strings.Join(unknown, ", "))
	}
	path = t.Path
	query := url.Values{}
	fields := map[string]any{}
	for _, p := range t.Params {
		v, present := args[p.Name]
		if !present {
			if p.Required {
				return "", "", nil, fmt.Errorf("%s is required", p.Name)
			}
			continue
		}
		if err := check(p, v); err != nil {
			return "", "", nil, err
		}
		switch p.In {
		case inPath:
			// A part of the path names one thing. "." and ".." are not
			// names: the server would read them as steps in the path and
			// answer for another route than the tool's.
			part := v.(string)
			if strings.Trim(part, ".") == "" {
				return "", "", nil, fmt.Errorf("%s: %q names nothing", p.Name, part)
			}
			path = strings.Replace(path, "{"+p.Name+"}", url.PathEscape(part), 1)
		case inQuery:
			query.Set(p.Name, fmt.Sprint(v))
		case inBody:
			fields[p.Name] = v
		}
	}
	if len(query) > 0 {
		path += "?" + query.Encode()
	}
	if t.Method != "GET" {
		if body, err = json.Marshal(fields); err != nil {
			return "", "", nil, err
		}
	}
	return t.Method, path, body, nil
}

func check(p param, v any) error {
	switch p.Kind {
	case str:
		s, ok := v.(string)
		if !ok {
			return fmt.Errorf("%s must be a string", p.Name)
		}
		if s == "" && (p.Required || p.In == inPath) {
			return fmt.Errorf("%s must not be empty", p.Name)
		}
	case boolean:
		if _, ok := v.(bool); !ok {
			return fmt.Errorf("%s must be true or false", p.Name)
		}
	case integer:
		n, ok := v.(json.Number)
		if !ok {
			return fmt.Errorf("%s must be a number", p.Name)
		}
		if i, err := n.Int64(); err != nil || i < 1 {
			return fmt.Errorf("%s must be a positive whole number", p.Name)
		}
	case object:
		if _, ok := v.(map[string]any); !ok {
			return fmt.Errorf("%s must be an object", p.Name)
		}
	case array:
		if _, ok := v.([]any); !ok {
			return fmt.Errorf("%s must be an array", p.Name)
		}
	}
	return nil
}
