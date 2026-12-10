// Package item is the in-memory prototype of the unified item model of
// ADR-0001. Every piece of user content is an Item with a type, properties,
// an optional document body, an optional workflow and typed relations.
//
// Every change is an Event appended to a log, and the state is a fold of
// that log (ADR-0008), so the prototype can show that the model replays
// deterministically. Persistence, permissions and collaboration are out of
// scope.
package item

import (
	"errors"
	"maps"
	"slices"
	"time"
)

// Errors returned by commands. Use errors.Is.
var (
	ErrValidation = errors.New("validation failed")
	ErrNotFound   = errors.New("not found")
	// ErrReferenced refuses a deletion while live items outside the deleted
	// subtree still point into it (ADR-0021). It also matches ErrValidation.
	ErrReferenced = errors.New("still referenced")
	// ErrForbidden refuses a command the principal may see but not perform.
	// Where the principal may not even read the item, ErrNotFound is
	// returned instead, so that existence does not leak (ADR-0022).
	ErrForbidden = errors.New("forbidden")
)

// ID is the immutable identity of an item or relation (D2).
type ID string

// Props holds property values by field name.
type Props map[string]any

// BlockKind is the kind of a body block.
type BlockKind string

// The supported block kinds.
const (
	Paragraph BlockKind = "paragraph"
	Heading   BlockKind = "heading"
	// Embed shows another item inline, e.g. a task inside a page.
	Embed BlockKind = "embed"
	// Unsupported keeps content an importer could not convert; Text holds
	// the original markup, which renders as visible text, never as markup
	// (ADR-0014, ADR-0023).
	Unsupported BlockKind = "unsupported"
	// Rich-text block kinds (ADR-0032). List items are flat blocks, not
	// nested lists; consecutive items render as one list.
	BulletItem  BlockKind = "bullet"
	OrderedItem BlockKind = "ordered"
	Quote       BlockKind = "quote"
	CodeBlock   BlockKind = "code"
	// Block kinds of ADR-0042. A task is a checklist item (Checked); a
	// panel is a highlighted note with a Tone; consecutive tasks and panels
	// of one tone render as one list or box. A table holds its cells in
	// Text, rows separated by newlines and cells by tabs, the first row
	// being the header, so search and governance read it like any text. A
	// table of contents and a list of child pages hold nothing: they are
	// computed when shown.
	TaskItem BlockKind = "task"
	Panel    BlockKind = "panel"
	Table    BlockKind = "table"
	TOC      BlockKind = "toc"
	Children BlockKind = "children"
	// Divider is a horizontal rule between blocks; it holds nothing
	// (ADR-0059).
	Divider BlockKind = "divider"
	// Image shows an image attachment of the item; Ref names the
	// attachment and Text is its caption (ADR-0045).
	Image BlockKind = "image"
	// Video plays a video attachment of the item, like an image shows a
	// picture: Ref names it and Text is its caption (ADR-0097).
	Video BlockKind = "video"
	// Audio plays a sound file of the item, such as a recording made in
	// the browser (ADR-0219): Ref names it and Text is its caption
	// (ADR-0224).
	Audio BlockKind = "audio"
	// TaskList lists the tasks that carry a label, in every space the
	// reader may read; Text is the label (ADR-0114). Or it lists the tasks
	// a query selects, and Query is the query (ADR-0136, ADR-0151). Like a
	// table of contents it is computed when shown.
	TaskList BlockKind = "tasklist"
	// Figures lists the item's pictures and Tables its tables, numbered in
	// the order of the body, as a table of contents lists its headings
	// (ADR-0119). They hold nothing: they are computed when shown.
	Figures BlockKind = "figures"
	Tables  BlockKind = "tables"
	// BPMN shows a BPMN 2.0 model kept as an attachment of the item: Ref
	// names the file and Text is its caption (ADR-0129).
	BPMN BlockKind = "bpmn"
	// Process shows the newest version of a process deployed to a process
	// engine: Engine names the engine among the installation's, Process is
	// the process's BPMN ID and Text the caption. The body holds no copy of
	// the model (ADR-0129).
	Process BlockKind = "process"
	// Form shows a form a process engine keeps, as it is saved there:
	// Engine names the engine, Form is the form's ID there and Text the
	// caption. Decision shows the newest deployed version of a decision of
	// a process engine: Engine names the engine, Decision is the decision's
	// ID there and Text the caption. The body holds no copy of either
	// (ADR-0144).
	Form     BlockKind = "form"
	Decision BlockKind = "decision"
	// Architecture shows the architecture sketch of a release of an
	// application a process engine keeps: Engine names the engine,
	// Application is the application's ID there, Release the release's
	// version (0 for the newest release with a sketch, followed on every
	// read), Layers the layers shown (none for the engine's default) and
	// Text the caption. The body holds no copy of the sketch (ADR-0146).
	Architecture BlockKind = "architecture"
	// StartForm shows the form of a public start link of a process engine
	// and starts the link's process with what a reader fills in, through
	// the engine's public route, as anyone with the link does: Engine
	// names the engine, Link is the link's token there, Process the BPMN
	// ID of the process it starts when known, Prefill the fields filled in
	// beforehand with what this site knows of the reader, and Text the
	// caption. The body holds no copy of the form (ADR-0148).
	StartForm BlockKind = "startform"
	// ItemsView shows the items of a type the reader may read as a table,
	// a gallery or a list, grouped by a field (ADR-0203): Layout, ItemType,
	// Space, Query, Group, Columns and Sort name what it shows. Like a
	// task list it is computed when shown and holds no item.
	ItemsView BlockKind = "view"
	// StarmapBlock shows a starmap in a text (ADR-0252):
	// the room's, every room's or a room's map, narrowed at first by
	// Space, Label, Search, HideTypes, HideKinds and Depth. Like a view it
	// is computed when shown and holds no item.
	StarmapBlock BlockKind = "starmap"
	// Slides shows a slide deck in a text, kept as it was when it was
	// saved (ADR-0260): Files names, in the order of the slides, copies of
	// the pictures of an album folder or collection kept as files of the
	// item, Ref names that folder or collection as the source it is
	// updated from, and Text is the caption.
	Slides BlockKind = "slides"
	// SearchBlock is a search field in a text
	// (ADR-0264): Scope narrows what it
	// searches to a room or to a page, the page with the pages below it,
	// or the pages below it only; Space names the room and Ref the page,
	// none for the item the text is on; Label and ItemType narrow it to
	// the items that carry a label and are of a type. Like a view it is
	// computed when shown and holds no item.
	SearchBlock BlockKind = "search"
)

// PrefillSources are what a start form's field may be filled in with
// beforehand (ADR-0148): the reader's username, the reader's own mail
// address, and the title and the address of the item the block is on.
var PrefillSources = []string{"username", "email", "page", "url"}

// MaxPrefill bounds the fields a start form fills in beforehand.
const MaxPrefill = 20

// Prefill fills in the field of a start form whose key is Field with the
// value of From, one of PrefillSources, before the reader sees it; the
// reader may change it.
type Prefill struct {
	Field string
	From  string
}

// ArchitectureLayers are the layers an architecture sketch may show, in
// the order the engine draws them from top to bottom (ADR-0146). A block
// names them in this order.
var ArchitectureLayers = []string{"strategy", "business", "application", "data", "technology"}

// BPMNTypes are the types a BPMN model's file has, as read from its bytes:
// XML with its declaration, or text without one (ADR-0129).
var BPMNTypes = []string{"text/xml; charset=utf-8", "text/plain; charset=utf-8"}

// VideoTypes are the formats of a video a body plays, as read from the
// file's bytes; browsers play them without a plug-in (ADR-0097). A
// QuickTime file plays where the browser knows its codec, Safari always
// (ADR-0189).
var VideoTypes = []string{"video/mp4", "video/webm", "video/quicktime"}

// AudioTypes are the formats of sound a browser plays without a plug-in,
// as read from the file's bytes: what its recorder makes (WebM and Ogg
// with Opus, MP4 with AAC), MP3 and WAV
// (ADR-0219).
var AudioTypes = []string{"audio/webm", "audio/ogg", "audio/mp4", "audio/mpeg", "audio/wave"}

// PanelTones are the tones of a panel block.
var PanelTones = []string{"info", "note", "warning", "tip", "error"}

// MarkType is an inline format over a range of a block's text (ADR-0032).
type MarkType string

const (
	MarkBold    MarkType = "bold"
	MarkItalic  MarkType = "italic"
	MarkCode    MarkType = "code"
	MarkLink    MarkType = "link"    // Href holds the target
	MarkMention MarkType = "mention" // Ref names the mentioned item
	// Underline, strike-through and highlight (ADR-0059).
	MarkUnderline MarkType = "underline"
	MarkStrike    MarkType = "strike"
	MarkHighlight MarkType = "highlight"
	// MarkSecret protects its text (ADR-0088): Ref names the item's Secret
	// that says who reads it in clear; others read a placeholder.
	MarkSecret MarkType = "secret"
	// MarkColor colours the text of a paragraph, a heading, a list item, a
	// task, a quote, a panel or a table's cell in one of TableTones,
	// MarkSize sets its size to one of TextSizes; Value holds the tone or
	// the size (ADR-0238).
	MarkColor MarkType = "color"
	MarkSize  MarkType = "size"
)

// TextSizes are the sizes such text may take besides the
// text's own: named, as tones are, so that a page reads alike on every
// screen and in every export (ADR-0238).
var TextSizes = []string{"small", "large", "larger"}

// TextAligns are the alignments of a block of text, ImageAligns those of
// an image: left and right float it with the text flowing beside it
// (ADR-0059). Empty is the default: left for text, centred for images.
var (
	TextAligns  = []string{"center", "right", "justify"}
	ImageAligns = []string{"left", "center", "right"}
)

// Mark formats the text between Start and End, counted in Unicode code
// points of the block's Text. The text itself stays plain, so search and
// derived relations need no markup (D4).
type Mark struct {
	Type  MarkType
	Start int
	End   int
	Href  string `json:",omitempty"`
	Ref   ID     `json:",omitempty"`
	// Value is the tone of a color mark or the size of a size mark.
	Value string `json:",omitempty"`
}

// Block is one block of a document body. Mentions and Ref point at items by
// ID; the body never holds another item's data (D4).
type Block struct {
	Kind     BlockKind
	Text     string
	Mentions []ID
	Ref      ID
	// Level is a heading's level, 1 to 3; 0 reads as 1 (ADR-0032). On a
	// table of contents it is the deepest level of the headings it lists,
	// 1 to 3; 0 lists every level (ADR-0237).
	Level int    `json:",omitempty"`
	Marks []Mark `json:",omitempty"`
	// Indent is how many levels a list item or a task stands below the
	// first level of its list, 0 to MaxListIndent: an item belongs to the
	// nearest item before it of a lower level, as an outline does
	// (ADR-0271). Other blocks have none.
	Indent int `json:",omitempty"`
	// Checked is whether a task is done; Tone is a panel's tone (ADR-0042).
	Checked bool   `json:",omitempty"`
	Tone    string `json:",omitempty"`
	// Width is an image's width in percent of the text column, 10 to 100;
	// 0 shows it at its own size, at most the column (ADR-0056).
	Width int `json:",omitempty"`
	// Align is the alignment of a paragraph, heading, quote or panel (one of
	// TextAligns) or of an image (one of ImageAligns); empty is the default
	// (ADR-0059).
	Align string `json:",omitempty"`
	// Engine and Process name the process a process block shows: the
	// engine's ID among the installation's engines and the process's BPMN
	// ID (ADR-0129).
	Engine  string `json:",omitempty"`
	Process string `json:",omitempty"`
	// View is what a bpmn or a process block shows: its diagram (empty),
	// its diagram and its description (ViewBoth), or its description only
	// (ViewText) (ADR-0143). A form block shows its form, its form and the
	// list of its fields, or the list alone, alike (ADR-0148); there,
	// Process names the process whose steps name the form, or is empty.
	// An embed shows its item whole (empty) or its text alone, without
	// the heading, kind, state and fields (ViewText)
	// (ADR-0237).
	View string `json:",omitempty"`
	// Form and Decision name what a form or a decision block shows: the
	// form's or the decision's ID at the engine (ADR-0144).
	Form     string `json:",omitempty"`
	Decision string `json:",omitempty"`
	// Application, Release and Layers name what an architecture block
	// shows: the application's ID at the engine, the release's version, 0
	// for the newest release with a sketch, and the layers shown, in the
	// order of ArchitectureLayers, none for the engine's default
	// (ADR-0146).
	Application string   `json:",omitempty"`
	Release     int      `json:",omitempty"`
	Layers      []string `json:",omitempty"`
	// Link and Prefill name what a start form block shows and fills in:
	// the token of the public start link at the engine and the fields
	// filled in beforehand, in the editor's order (ADR-0148).
	Link    string    `json:",omitempty"`
	Prefill []Prefill `json:",omitempty"`
	// Query is the query of the query language a task list selects its
	// tasks by, in place of a label (ADR-0136, ADR-0151).
	Query string `json:",omitempty"`
	// Layout, ItemType, Space, Group, Columns and Sort name what a view
	// shows (ADR-0203): a table, a gallery or a list; the items of a type
	// (none for every type) in a room (none for every room the reader
	// reads), narrowed by Query; grouped by the state, the labels or a
	// field; the columns shown, in their order (none for the default);
	// and the column it is sorted by, - before it for the other way.
	// On a search field in a text ItemType is the type its hits are of,
	// none for every type (ADR-0264).
	Layout   string   `json:",omitempty"`
	ItemType string   `json:",omitempty"`
	Space    string   `json:",omitempty"`
	Group    string   `json:",omitempty"`
	Columns  []string `json:",omitempty"`
	Sort     string   `json:",omitempty"`
	// Secret names the item's Secret that protects the whole block
	// (ADR-0160): its readers read it, everyone else reads a placeholder
	// block in its place. The blocks of one Secret may be several, a
	// section; a file the block shows is protected with it.
	Secret ID `json:",omitempty"`
	// Widths and Heights are a table's column widths and row heights in
	// CSS pixels, one per column and row, 0 for the width or height its
	// text takes; none when every one is 0. A height is the least a row
	// takes: text that does not fit wraps and makes the row taller. Cells
	// are the table's coloured cells (ADR-0214).
	Widths  []int  `json:",omitempty"`
	Heights []int  `json:",omitempty"`
	Cells   []Cell `json:",omitempty"`
	// Depth is how many levels of child pages a list of child pages shows
	// (ADR-0239): 0 shows one level, as
	// every such list did before, 2 to MaxChildrenDepth that many, and
	// ChildrenAll every level. One level is written as 0 only, so a body
	// says it one way.
	// On a starmap in a text it is the reach of the neighbourhood of the
	// item the text is on, 1 to MaxStarmapDepth; 0 shows the whole map
	// (ADR-0252).
	Depth int `json:",omitempty"`
	// HideTypes are the types a list of child pages leaves out, the
	// pages below such an item shown in its place; none shows every type
	// (ADR-0240). They are named once each, in sorted order, so a body
	// says them one way.
	HideTypes []string `json:",omitempty"`
	// Label, Search and HideKinds name how a starmap in a text is narrowed
	// when it is shown (ADR-0252): to the items and
	// pictures that carry a label, to the nodes a search text matches,
	// and without the kinds of node among StarmapKinds it names, sorted.
	// Its Space names the room, its HideTypes the types it leaves out and
	// its Depth the neighbourhood of the item it is on.
	// On a search field in a text Label is the label its hits carry, none
	// for every label (ADR-0264).
	Label     string   `json:",omitempty"`
	Search    string   `json:",omitempty"`
	HideKinds []string `json:",omitempty"`
	// Files are, on a slide deck, its slides in their order: files of the
	// item, each named once (ADR-0260).
	Files []ID `json:",omitempty"`
	// Scope is what a search field in a text searches, one of
	// SearchScopes; none searches a room
	// (ADR-0264).
	Scope string `json:",omitempty"`
}

// MaxListIndent is the deepest a list item or a task is indented below
// the first level of its list (ADR-0271): six
// levels in all, as far as a text is read as a list and not as a tree.
const MaxListIndent = 5

// MaxChildrenDepth is the most levels a list of child pages names by
// number, and ChildrenAll is the depth that shows every level
// (ADR-0239). Both are a format of the
// block, not a budget: how many pages one list shows at most is the
// budget ChildPages.
const (
	MaxChildrenDepth = 5
	ChildrenAll      = -1
)

// MaxHiddenTypes bounds the types a list of child pages leaves out
// (ADR-0240): a list a person chooses, like
// the columns of a view.
const MaxHiddenTypes = 24

// TableTones are the tones a table's cell is filled or bordered with
// (ADR-0214): named, so a page reads alike in a light and a dark theme and
// in an export whose policy refuses styles of its own.
var TableTones = []string{"blue", "green", "yellow", "orange", "red", "purple", "teal", "gray"}

// Cell colours one cell of a table, counted from 0 with the header row:
// Fill fills it and Border draws its border, each one of TableTones or
// empty (ADR-0214).
type Cell struct {
	Row    int
	Col    int
	Fill   string `json:",omitempty"`
	Border string `json:",omitempty"`
}

// The views of a bpmn or a process block besides its diagram alone
// (ADR-0143): the description lists the process's tasks and decisions,
// read from its model. A form block's description lists the form's fields
// (ADR-0148).
const (
	ViewBoth = "both"
	ViewText = "text"
)

// DiagramViews are the views a bpmn, a process or a form block may carry.
var DiagramViews = []string{ViewBoth, ViewText}

// EmbedViews are the views an embed block may carry besides the item
// whole: its text alone
// (ADR-0237).
var EmbedViews = []string{ViewText}

// Doc is a structured document body (ADR-0001: a block document, not HTML
// or Markdown as storage format).
type Doc struct {
	Blocks []Block
	// Numbered numbers the body's headings by their levels — 1, 1.1,
	// 1.1.1 — in the text, in its tables of contents and in its exports
	// (ADR-0241). The numbers are computed when shown,
	// never stored; HeadingNumbers computes them.
	Numbered bool `json:",omitempty"`
}

// Presence is an item's lifecycle position, separate from its workflow
// state (ADR-0021).
type Presence string

// The presences. A trashed item can be restored; a purged item is a
// tombstone that keeps only its identity (D7).
const (
	Live    Presence = "live"
	Trashed Presence = "trashed"
	Purged  Presence = "purged"
)

// Item is one piece of user content.
type Item struct {
	ID          ID
	Key         string
	Type        string
	TypeVersion int
	Space       string
	Parent      ID
	Title       string
	Properties  Props
	State       string
	// StateSince is when the item reached its state: when it was made, by
	// its last transition, or when an import changed the state (ADR-0134).
	// It is derived from the log, not stored apart; without a workflow it
	// is zero.
	StateSince time.Time
	Body       Doc
	// Version counts the changes to the item itself.
	Version  int
	Presence Presence
	// Restriction narrows who may read or edit the item and everything
	// below it (ADR-0022). It is access data, not content: purge keeps it.
	Restriction Restriction
	// Origin is set on imported items (ADR-0023).
	Origin *Origin
	// Managed is the tag of the one-way sync that owns the item, or empty.
	Managed string
	// Linked names the process engine whose user task the item is, or is
	// empty (ADR-0151). The engine owns the item's title and LinkedFields;
	// who reads it, and whether it is finished, the engine decides.
	Linked       string
	LinkedFields []string
	// Comments are the item's comments in the order written (ADR-0035).
	Comments []Comment
	// Labels are the item's labels, sorted and unique (ADR-0044).
	Labels []string
	// Attachments are the item's files in the order added, deleted ones
	// without their description (ADR-0045).
	Attachments []Attachment
	// Hold is set while the item waits for a data protection review; only
	// those who may edit it read it then (ADR-0058).
	Hold *Hold
	// Cleared are the findings a review judged false alarms; they do not
	// hold the item again.
	Cleared []string
	// Secrets are the protected passages of the body, in the order they
	// were protected (ADR-0088).
	Secrets []Secret
	// ErasedSecrets are the passages erased for good, whose keys are
	// destroyed (ADR-0089); the text of earlier versions shows them veiled.
	ErasedSecrets []ID
	// Template is the version of its type's Word template the item was
	// made with or last moved to (ADR-0167); nil for items of types without
	// one and for items made before the type had one.
	Template *TemplateRef
	// PictureOrder is the order of the slides of a folder or collection
	// of the album set by hand: the first versions of its stacks
	// (ADR-0195). It may name files that are gone or that a reader does
	// not read; it only sorts what a reader reads.
	PictureOrder []ID
	// ItemOrder is the order of the items that carry the label of a
	// label's page, set by hand (ADR-0204). It may name items that no
	// longer carry the label or that a reader does not read; it only
	// sorts what a reader reads.
	ItemOrder []ID

	created int // sequence number of the creating event; orders items
	// erasedBefore withholds the versions of the body before it: they may
	// hold an erased passage's text from before it was protected
	// (ADR-0089).
	erasedBefore int
	trashedBy    int // sequence number of the event that trashed it, or 0
	// secretFiles maps each file a protected block showed to the Secret
	// that protects it (ADR-0160), until that Secret is taken off or
	// erased. It follows from the log.
	secretFiles map[ID]ID
	// slideFiles are the files a slide deck of a committed body showed as
	// its slides, in any version (ADR-0260); the album leaves them out. It
	// follows from the log.
	slideFiles map[ID]bool
}

// EmbedView is how one embed block of a body renders (ADR-0020). Child is
// derived, not stored: the target lives in the host when its parent is the
// host. Title is empty for a purged target.
type EmbedView struct {
	Ref      ID
	Key      string
	Title    string
	Child    bool
	Presence Presence
	// Restricted is set when the viewer may not read the target; Ref, Key
	// and Title are then empty (ADR-0022).
	Restricted bool
}

// Relation is a typed, directed edge between two items. Derived relations
// are computed from a body (D4) and change only with it.
type Relation struct {
	ID      ID
	Type    string
	From    ID
	To      ID
	Derived bool

	created int
	// secrets are, for a derived relation, the protections of the blocks
	// it is derived from when every such block is protected (ADR-0160):
	// only those who read one of them learn of the relation. Empty when a
	// block anyone reads implies it. It follows from the body (D4).
	secrets []ID
	// field names the item field a derived relation follows from; empty
	// for one derived from a body (ADR-0202). It follows from the
	// property (D4) and is never persisted.
	field string
}

// Direction selects relations by end.
type Direction int

// Relation directions.
const (
	Outgoing Direction = iota
	Incoming
)

// Relation types derived from bodies. They cannot be added or removed by hand.
const (
	RelMentions = "mentions"
	RelEmbeds   = "embeds"
)

// EventKind names a change.
type EventKind string

// The event kinds.
const (
	TypeDefined EventKind = "TypeDefined"
	// TypeRemoved takes the type TypeName out of use (ADR-0094).
	TypeRemoved       EventKind = "TypeRemoved"
	SpaceCreated      EventKind = "SpaceCreated"
	ItemCreated       EventKind = "ItemCreated"
	TitleSet          EventKind = "TitleSet"
	PropertySet       EventKind = "PropertySet"
	Transitioned      EventKind = "Transitioned"
	ItemMoved         EventKind = "ItemMoved"
	BodyCommitted     EventKind = "BodyCommitted"
	RelationAdded     EventKind = "RelationAdded"
	RelationRemoved   EventKind = "RelationRemoved"
	ItemTrashed       EventKind = "ItemTrashed"
	ItemRestored      EventKind = "ItemRestored"
	ItemPurged        EventKind = "ItemPurged"
	ItemRedacted      EventKind = "ItemRedacted"
	GroupMemberAdded  EventKind = "GroupMemberAdded"
	RoleGranted       EventKind = "RoleGranted"
	SystemRoleGranted EventKind = "SystemRoleGranted"
	RestrictionSet    EventKind = "RestrictionSet"
	ItemImported      EventKind = "ItemImported"
	ItemReleased      EventKind = "ItemReleased"
	CommentAdded      EventKind = "CommentAdded"
	CommentEdited     EventKind = "CommentEdited"
	LabelsSet         EventKind = "LabelsSet"
	AttachmentAdded   EventKind = "AttachmentAdded"
	AttachmentDeleted EventKind = "AttachmentDeleted"
	// AttachmentLabelled sets the labels of a picture (ADR-0090).
	AttachmentLabelled EventKind = "AttachmentLabelled"
	// AttachmentRetentionSet sets or clears how many older versions of a
	// file are kept, on the file's first version (ADR-0104).
	AttachmentRetentionSet EventKind = "AttachmentRetentionSet"
	// AttachmentNotesSet sets or clears the speaker's notes of a picture,
	// on the file's first version (ADR-0176).
	AttachmentNotesSet EventKind = "AttachmentNotesSet"
	// AttachmentPlaceSet keeps where a photo was taken to the one who
	// added it, or shows it to every reader again (ADR-0178), or sets or
	// removes the place by hand (ADR-0181): it carries the photo data as
	// they are afterwards.
	AttachmentPlaceSet EventKind = "AttachmentPlaceSet"
	// AttachmentTakenSet sets when a photo was taken by hand, or goes back
	// to the time its file tells (ADR-0198): it carries the photo data as
	// they are afterwards.
	AttachmentTakenSet EventKind = "AttachmentTakenSet"
	// AttachmentTurned turns a picture by hand, or back to the orientation
	// its file tells (ADR-0231): it carries the
	// photo data as they are afterwards.
	AttachmentTurned EventKind = "AttachmentTurned"
	// AttachmentLinked records a file of a file share as an entry of an
	// album folder, with no content of its own but a preview (ADR-0197);
	// AttachmentRelinked records what a run read of it again: new content
	// or a new path. AttachmentWithdrawn hides an entry whose file is gone
	// from the share; AttachmentRestored shows it again at the path it
	// came back to.
	AttachmentLinked    EventKind = "AttachmentLinked"
	AttachmentRelinked  EventKind = "AttachmentRelinked"
	AttachmentWithdrawn EventKind = "AttachmentWithdrawn"
	AttachmentRestored  EventKind = "AttachmentRestored"
	// AttachmentRenamed renames every version of a file: Attachment names
	// the file's first version and carries the new name (ADR-0180).
	AttachmentRenamed EventKind = "AttachmentRenamed"
	// AttachmentFacesSet sets the faces found on one version of a picture
	// and the persons named on them (ADR-0194).
	AttachmentFacesSet EventKind = "AttachmentFacesSet"
	// AttachmentMovedIn and AttachmentMovedOut move a file with all its
	// versions to another item, keeping its identity (ADR-0188): each
	// version arrives in its new item with what it holds and leaves its
	// former one, in one batch.
	AttachmentMovedIn  EventKind = "AttachmentMovedIn"
	AttachmentMovedOut EventKind = "AttachmentMovedOut"
	Watched            EventKind = "Watched"
	Unwatched          EventKind = "Unwatched"
	CommentDeleted     EventKind = "CommentDeleted"
	CommentResolved    EventKind = "CommentResolved"
	CommentReopened    EventKind = "CommentReopened"
	// Taking access back (ADR-0048).
	RoleRevoked        EventKind = "RoleRevoked"
	GroupMemberRemoved EventKind = "GroupMemberRemoved"
	SystemRoleRevoked  EventKind = "SystemRoleRevoked"
	// HoldSet puts an item on hold for a data protection review, HoldReleased
	// takes it off (ADR-0058).
	HoldSet      EventKind = "HoldSet"
	HoldReleased EventKind = "HoldReleased"
	// KanbanSet makes or renames a kanban of a space, KanbanRemoved removes
	// it (ADR-0060).
	KanbanSet     EventKind = "KanbanSet"
	KanbanRemoved EventKind = "KanbanRemoved"
	// KanbanCardPlaced puts a card in a column of a kanban, at a place
	// among the column's cards (ADR-0076): Kanban names the kanban, Field
	// the column, To the card's state then, Order the column's cards.
	KanbanCardPlaced EventKind = "KanbanCardPlaced"
	// SpaceTrashed puts a space with everything in it out of sight,
	// SpaceRestored brings it back, SpacePurged turns its items into
	// tombstones and keeps only its key (ADR-0069).
	SpaceTrashed  EventKind = "SpaceTrashed"
	SpaceRestored EventKind = "SpaceRestored"
	// SpaceRenamed changes a space's display name; its key stays.
	SpaceRenamed EventKind = "SpaceRenamed"
	SpacePurged  EventKind = "SpacePurged"
	// Protected passages of a body (ADR-0088). SecretSet protects a
	// passage or changes who reads it; SecretRemoved takes the protection
	// off; SecretRequested asks to read it (Principal), SecretGranted lets
	// the one who asked read it, SecretDeclined says no. SecretErased
	// erases a passage for good by destroying its key (ADR-0089).
	SecretSet       EventKind = "SecretSet"
	SecretRemoved   EventKind = "SecretRemoved"
	SecretRequested EventKind = "SecretRequested"
	SecretGranted   EventKind = "SecretGranted"
	SecretDeclined  EventKind = "SecretDeclined"
	SecretErased    EventKind = "SecretErased"
	// TemplateSet moves an item to another version of its type's Word
	// template (ADR-0167).
	TemplateSet EventKind = "TemplateSet"
	// PicturesOrdered sets the order of the slides of a folder or a
	// collection of the album by hand, or clears it: Order names the first
	// versions of the stacks in their order (ADR-0195).
	PicturesOrdered EventKind = "PicturesOrdered"
	// ItemsOrdered sets the order of the items of a label's page by hand,
	// or clears it: Order names the items in their order (ADR-0204).
	ItemsOrdered EventKind = "ItemsOrdered"
	// ItemRetyped changes the type an item is of
	// (ADR-0267): TypeName and TypeVersion are
	// the new type, FromType the one it was of, Props every property it
	// holds from then on and To its state, empty without a workflow.
	ItemRetyped EventKind = "ItemRetyped"
	// Requests for a room (ADR-0286). SpaceRequested asks for one: Request
	// is its ID, Space and SpaceName the proposed key and name, Text its
	// purpose, Actor the requester. SpaceRequestApproved records the
	// decision with the key and name chosen, the requester in Principal and
	// the role they receive, in one batch with SpaceCreated and
	// RoleGranted. SpaceRequestRejected carries the reason in Reason;
	// SpaceRequestWithdrawn ends a waiting request without a decision.
	SpaceRequested        EventKind = "SpaceRequested"
	SpaceRequestApproved  EventKind = "SpaceRequestApproved"
	SpaceRequestRejected  EventKind = "SpaceRequestRejected"
	SpaceRequestWithdrawn EventKind = "SpaceRequestWithdrawn"
	// Direct messages (ADR-draft-direct-messages). ConversationInspected
	// records that a holder of the system role inspection read a
	// conversation, Item, for the reason in Reason; it changes no state.
	// ConversationHeld keeps a conversation from the retention rules for
	// the reason in Reason; ConversationReleased lifts that.
	ConversationInspected EventKind = "ConversationInspected"
	ConversationHeld      EventKind = "ConversationHeld"
	ConversationReleased  EventKind = "ConversationReleased"
	// MessageReactionAdded and MessageReactionRemoved give and take back
	// the actor's reaction Reaction, one of Reactions, to the message
	// Comment on the item of a day Item.
	MessageReactionAdded   EventKind = "MessageReactionAdded"
	MessageReactionRemoved EventKind = "MessageReactionRemoved"
)

// TemplateRef names a version of a Word template (ADR-0167).
type TemplateRef struct {
	ID      string `json:"id"`
	Version int    `json:"version"`
}

func (r *TemplateRef) clone() *TemplateRef {
	if r == nil {
		return nil
	}
	c := *r
	return &c
}

// Event is one immutable change. Values that are not deterministic (time,
// generated IDs) are frozen into the event, so replaying the log yields the
// same state.
type Event struct {
	Seq   int
	At    time.Time
	Actor string
	Kind  EventKind
	Item  ID
	// Batch is the sequence number of the first event of a multi-event
	// command, shared by all its events; 0 for a single-event command. A
	// batch is applied as a whole or not at all (ADR-0020, ADR-0008).
	Batch int

	TypeDef     *TypeDef // TypeDefined
	Space       string   // SpaceCreated, ItemCreated, ItemMoved, SpaceTrashed, SpaceRestored, SpacePurged, SpaceRequested, SpaceRequestApproved
	SpaceName   string   // SpaceCreated, SpaceRenamed, SpaceRequested, SpaceRequestApproved
	Reaction    string   // MessageReactionAdded, MessageReactionRemoved: one of Reactions (ADR-draft-direct-messages)
	Purpose     string   // SpaceCreated: what a room is for; SpaceForConversations, or empty for an ordinary room (ADR-draft-direct-messages)
	TypeName    string   // ItemCreated, TypeRemoved, ItemRetyped
	TypeVersion int      // ItemCreated, ItemRetyped
	FromType    string   // ItemRetyped: the type the item was of
	Parent      ID       // ItemCreated, ItemMoved
	// Order is the new order of the children of Parent (or the top of
	// Space) after an ItemMoved that placed the item (ADR-0041); nil keeps
	// the order. After KanbanCardPlaced it is the column's cards; after
	// PicturesOrdered the slides of a folder or collection (ADR-0195);
	// after ItemsOrdered the items of a label's page (ADR-0204).
	Order      []ID
	Title      string // ItemCreated, TitleSet
	Props      Props  // ItemCreated
	Field      string // PropertySet
	Value      any    // PropertySet
	Transition string // Transitioned
	From, To   string // Transitioned
	Body       *Doc   // BodyCommitted
	Relation   *Relation
	Members    []ID // ItemTrashed, ItemRestored, ItemPurged, SpacePurged: every item affected; SecretErased: the comments whose anchor quoted the passage

	Group        string       // GroupMemberAdded, GroupMemberRemoved
	Principal    string       // GroupMemberAdded, RoleGranted, SystemRoleGranted, and their revocations
	Role         Role         // RoleGranted
	SystemRole   string       // SystemRoleGranted
	Restriction  *Restriction // RestrictionSet
	Reason       string       // ItemRedacted
	Origin       *Origin      // ItemImported
	Key          string       // ItemImported: the source key to keep, if free
	Managed      string       // ItemImported, ItemReleased
	Linked       string       // ItemImported: the engine whose user task the item is (ADR-0151)
	LinkedFields []string     // ItemImported: the fields that engine owns
	Comment      ID           // CommentAdded, CommentEdited, CommentDeleted, CommentResolved, CommentReopened
	Text         string       // CommentAdded, CommentEdited
	Anchor       *Anchor      // CommentAdded: the text an inline comment is on (ADR-0047)
	Reply        ID           // CommentAdded: the comment a reply answers (ADR-0047)
	Labels       []string     // LabelsSet: the item's labels after the event
	Attachment   *Attachment  // AttachmentAdded, AttachmentMovedIn; AttachmentDeleted: only its ID; AttachmentMovedOut: its ID and Move
	Hold         *Hold        // HoldSet: the hold as it is after the event
	Outcome      string       // HoldReleased: HoldRestricted or HoldFalseAlarm; Text holds the reason
	Kanban       *Kanban      // KanbanSet; KanbanRemoved and KanbanCardPlaced: only its ID
	Secret       *Secret      // SecretSet; the other secret kinds: only its ID
	Task         ID           // SecretRequested: the task item made for the request, if any (ADR-0162)
	Template     *TemplateRef // ItemCreated, TemplateSet: the Word template's version (ADR-0167)
	Request      ID           // SpaceRequested, SpaceRequestApproved, SpaceRequestRejected, SpaceRequestWithdrawn: the request's ID (ADR-0286)

	// Erased is set on an event whose content (title, properties, body, raw
	// source) was removed because its item was purged or redacted. The
	// event stays in the history, so who changed what and when remains
	// visible; what the content was does not (ADR-0026).
	Erased bool
}

// HasContent reports whether the event carries user content of its item:
// the fields that purge and redaction must make unrecoverable (ADR-0026),
// comment text included (ADR-0035).
func (e Event) HasContent() bool {
	switch e.Kind {
	case ItemCreated, ItemRetyped, TitleSet, PropertySet, BodyCommitted, ItemImported, CommentAdded, CommentEdited, LabelsSet, AttachmentAdded,
		AttachmentLabelled, AttachmentRetentionSet, AttachmentNotesSet, AttachmentPlaceSet, AttachmentTakenSet, AttachmentTurned, AttachmentRenamed, AttachmentMovedIn, AttachmentFacesSet, HoldSet, HoldReleased,
		AttachmentLinked, AttachmentRelinked, AttachmentRestored:
		return true
	}
	return false
}

// erase removes an event's content. Applying an erased event yields an item
// without content; the purge that follows clears the item anyway, so the
// final state is the same as with the original event.
func (e *Event) erase() {
	if !e.HasContent() {
		return
	}
	e.Title, e.Props, e.Value, e.Text, e.Labels, e.Anchor = "", nil, nil, "", nil, nil
	if e.Kind == HoldSet && e.Hold != nil {
		e.Hold = &Hold{Savers: e.Hold.Savers}
	}
	if e.Kind == AttachmentAdded || e.Kind == AttachmentLabelled || e.Kind == AttachmentRetentionSet || e.Kind == AttachmentNotesSet || e.Kind == AttachmentPlaceSet ||
		e.Kind == AttachmentTakenSet || e.Kind == AttachmentTurned || e.Kind == AttachmentRenamed || e.Kind == AttachmentMovedIn || e.Kind == AttachmentFacesSet ||
		e.Kind == AttachmentLinked || e.Kind == AttachmentRelinked || e.Kind == AttachmentRestored {
		e.Attachment = nil
	}
	if e.Kind == BodyCommitted {
		e.Body = &Doc{}
	}
	if e.Origin != nil {
		o := *e.Origin
		o.Raw = ""
		e.Origin = &o
	}
	e.Erased = true
}

func (it *Item) clone() Item {
	c := *it
	c.Properties = maps.Clone(it.Properties)
	c.Body = it.Body.clone()
	c.Comments = slices.Clone(it.Comments)
	c.Labels = slices.Clone(it.Labels)
	c.LinkedFields = slices.Clone(it.LinkedFields)
	c.Attachments = slices.Clone(it.Attachments)
	c.PictureOrder = slices.Clone(it.PictureOrder)
	c.ItemOrder = slices.Clone(it.ItemOrder)
	c.ErasedSecrets = slices.Clone(it.ErasedSecrets)
	c.secretFiles = maps.Clone(it.secretFiles)
	c.slideFiles = maps.Clone(it.slideFiles)
	c.Secrets = make([]Secret, len(it.Secrets))
	for i, sec := range it.Secrets {
		c.Secrets[i] = sec.clone()
	}
	if it.Secrets == nil {
		c.Secrets = nil
	}
	if it.Origin != nil {
		o := *it.Origin
		c.Origin = &o
	}
	c.Template = it.Template.clone()
	return c
}

func (d Doc) clone() Doc {
	blocks := make([]Block, len(d.Blocks))
	for i, b := range d.Blocks {
		b.Mentions = slices.Clone(b.Mentions)
		b.Marks = slices.Clone(b.Marks)
		b.Layers = slices.Clone(b.Layers)
		b.Prefill = slices.Clone(b.Prefill)
		b.Widths = slices.Clone(b.Widths)
		b.Heights = slices.Clone(b.Heights)
		b.Cells = slices.Clone(b.Cells)
		blocks[i] = b
	}
	return Doc{Blocks: blocks, Numbered: d.Numbered}
}

// refs returns the derived relations a body implies, deduplicated, in
// document order. It is a pure function of the body (D4).
func (d Doc) refs() []struct {
	Type string
	To   ID
} {
	type ref = struct {
		Type string
		To   ID
	}
	var out []ref
	seen := map[ref]bool{}
	add := func(r ref) {
		if !seen[r] {
			seen[r] = true
			out = append(out, r)
		}
	}
	for _, b := range d.Blocks {
		if to, ok := b.Embedded(); ok {
			add(ref{RelEmbeds, to})
		}
		for _, m := range b.Mentions {
			add(ref{RelMentions, m})
		}
		// A search field mentions the page it searches within
		// (ADR-0264).
		if to, ok := b.Searched(); ok {
			add(ref{RelMentions, to})
		}
	}
	return out
}
