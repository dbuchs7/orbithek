package server

import (
	"slices"
	"strings"
	"time"

	"github.com/dbuchs7/orbithek/internal/connector"
	"github.com/dbuchs7/orbithek/internal/item"
)

// The JSON shapes of the item API (ADR-0028). They are separate from the
// model's Go types, so a field rename in the model is a compile error here,
// not a silent API change.

type fieldJSON struct {
	Name     string         `json:"name"`
	Kind     item.FieldKind `json:"kind"`
	Required bool           `json:"required,omitempty"`
	Values   []string       `json:"values,omitempty"`
	// Unique and Recommended are rules of the catalog (ADR-0074).
	Unique      bool `json:"unique,omitempty"`
	Recommended bool `json:"recommended,omitempty"`
	// Targets are the types an item field refers to (ADR-0202).
	Targets []string `json:"targets,omitempty"`
}

// reviewJSON is a type's rule for checking its items again (ADR-0074).
type reviewJSON struct {
	EveryDays int    `json:"everyDays"`
	Field     string `json:"field"`
	Owner     string `json:"owner,omitempty"`
}

type transitionJSON struct {
	Name     string   `json:"name"`
	From     []string `json:"from"`
	To       string   `json:"to"`
	Requires []string `json:"requires,omitempty"`
}

type workflowJSON struct {
	Initial     string           `json:"initial"`
	States      []string         `json:"states"`
	Transitions []transitionJSON `json:"transitions"`
}

type typeJSON struct {
	Name     string        `json:"name"`
	Version  int           `json:"version,omitempty"`
	Fields   []fieldJSON   `json:"fields"`
	Workflow *workflowJSON `json:"workflow,omitempty"`
	Body     bool          `json:"body"`
	Review   *reviewJSON   `json:"review,omitempty"`
	// Template names the type's Word template; Start is the text its new
	// pages begin with, also given and shown as StartMarkdown, which a
	// request may send in its place (ADR-0167).
	Template      string      `json:"template,omitempty"`
	Start         []blockJSON `json:"start,omitempty"`
	StartMarkdown string      `json:"startMarkdown,omitempty"`
	// Numbered says that the type's new items begin with their headings
	// numbered, kept as the start text's numbering (ADR-0241).
	Numbered bool `json:"numbered,omitempty"`
	// Space is the room a room type belongs to, empty for a type of the
	// whole installation (ADR-0201).
	Space string `json:"space,omitempty"`
	// Editable says, in answers, that the caller may redefine and remove
	// the type; it is ignored in requests.
	Editable bool `json:"editable,omitempty"`
}

func toTypeJSON(td item.TypeDef) typeJSON {
	t := typeJSON{Name: td.Name, Version: td.Version, Body: td.Body, Fields: []fieldJSON{}, Template: td.Template, Space: td.Space}
	if td.Start != nil {
		t.Start = []blockJSON{}
		for _, b := range td.Start.Blocks {
			t.Start = append(t.Start, toBlockJSON(b))
		}
		t.StartMarkdown = startMarkdown(td.Start.Blocks)
		t.Numbered = td.Start.Numbered
	}
	for _, f := range td.Fields {
		t.Fields = append(t.Fields, fieldJSON{Name: f.Name, Kind: f.Kind, Required: f.Required, Values: f.Values, Unique: f.Unique, Recommended: f.Recommended, Targets: f.Targets})
	}
	if r := td.Review; r != nil {
		t.Review = &reviewJSON{EveryDays: r.EveryDays, Field: r.Field, Owner: r.Owner}
	}
	if wf := td.Workflow; wf != nil {
		t.Workflow = &workflowJSON{Initial: wf.Initial, States: wf.States, Transitions: []transitionJSON{}}
		for _, tr := range wf.Transitions {
			t.Workflow.Transitions = append(t.Workflow.Transitions, transitionJSON{Name: tr.Name, From: tr.From, To: tr.To, Requires: tr.Requires})
		}
	}
	return t
}

func (t typeJSON) toTypeDef() (item.TypeDef, error) {
	td := item.TypeDef{Name: t.Name, Body: t.Body, Template: t.Template, Space: t.Space}
	switch {
	case t.Start != nil:
		d, err := toDoc(t.Start, nil)
		if err != nil {
			return td, err
		}
		td.Start = &d
	case strings.TrimSpace(t.StartMarkdown) != "":
		td.Start = &item.Doc{Blocks: startFromMarkdown(t.StartMarkdown)}
	}
	if t.Numbered {
		if td.Start == nil {
			td.Start = &item.Doc{}
		}
		td.Start.Numbered = true
	}
	for _, f := range t.Fields {
		fd := item.FieldDef{Name: f.Name, Kind: f.Kind, Required: f.Required, Values: f.Values, Unique: f.Unique, Recommended: f.Recommended}
		if len(f.Targets) > 0 {
			// None and an empty list both allow every type.
			fd.Targets = f.Targets
		}
		td.Fields = append(td.Fields, fd)
	}
	if r := t.Review; r != nil {
		td.Review = &item.Review{EveryDays: r.EveryDays, Field: r.Field, Owner: r.Owner}
	}
	if wf := t.Workflow; wf != nil {
		td.Workflow = &item.Workflow{Initial: wf.Initial, States: wf.States}
		for _, tr := range wf.Transitions {
			td.Workflow.Transitions = append(td.Workflow.Transitions, item.Transition{Name: tr.Name, From: tr.From, To: tr.To, Requires: tr.Requires})
		}
	}
	return td, nil
}

type spaceJSON struct {
	Key  string `json:"key"`
	Name string `json:"name"`
	// Role is the caller's role in the space (viewer, editor or
	// space-admin), so the UI offers only what the caller may do.
	Role string `json:"role,omitempty"`
	// Icon names the content of the space's icon, or is empty when it has
	// none (ADR-0062).
	Icon string `json:"icon,omitempty"`
	// Favourite says the caller marked the space as a favourite
	// (ADR-0145).
	Favourite bool `json:"favourite,omitempty"`
}

type markJSON struct {
	Type  item.MarkType `json:"type"`
	Start int           `json:"start"`
	End   int           `json:"end"`
	Href  string        `json:"href,omitempty"`
	Ref   item.ID       `json:"ref,omitempty"`
	// Value is the tone of a color mark or the size of a size mark.
	Value string `json:"value,omitempty"`
}

type blockJSON struct {
	Kind     item.BlockKind `json:"kind"`
	Text     string         `json:"text,omitempty"`
	Level    int            `json:"level,omitempty"`
	Marks    []markJSON     `json:"marks,omitempty"`
	Mentions []item.ID      `json:"mentions,omitempty"`
	Ref      item.ID        `json:"ref,omitempty"`
	Checked  bool           `json:"checked,omitempty"`
	Tone     string         `json:"tone,omitempty"`
	Width    int            `json:"width,omitempty"`
	Align    string         `json:"align,omitempty"`
	Engine   string         `json:"engine,omitempty"`
	Process  string         `json:"process,omitempty"`
	View     string         `json:"view,omitempty"`
	Form     string         `json:"form,omitempty"`
	Decision string         `json:"decision,omitempty"`
	// Application, Release and Layers name an architecture sketch
	// (ADR-0146).
	Application string   `json:"application,omitempty"`
	Release     int      `json:"release,omitempty"`
	Layers      []string `json:"layers,omitempty"`
	// Link and Prefill name a start form and what it fills in beforehand
	// (ADR-0148).
	Link    string        `json:"link,omitempty"`
	Prefill []prefillJSON `json:"prefill,omitempty"`
	// Query is what a task list selects its tasks by, in place of a label
	// (ADR-0151).
	Query string `json:"query,omitempty"`
	// Layout, ItemType, Space, Group, Columns and Sort name what a view
	// shows (ADR-0203).
	Layout   string   `json:"layout,omitempty"`
	ItemType string   `json:"itemType,omitempty"`
	Space    string   `json:"space,omitempty"`
	Group    string   `json:"group,omitempty"`
	Columns  []string `json:"columns,omitempty"`
	Sort     string   `json:"sort,omitempty"`
	// Secret names the protection of the whole block (ADR-0160).
	Secret item.ID `json:"secret,omitempty"`
	// Widths, Heights and Cells are a table's column widths, row heights
	// and coloured cells (ADR-0214).
	Widths  []int      `json:"widths,omitempty"`
	Heights []int      `json:"heights,omitempty"`
	Cells   []cellJSON `json:"cells,omitempty"`
	// Depth is how many levels of child pages a list of child pages
	// shows: none for one, 2 to 5, or -1 for every level
	// (ADR-0239).
	Depth int `json:"depth,omitempty"`
	// Indent is the level of a list item or a task below the first level
	// of its list, 1 to 5 (ADR-draft-list-items-are-indented).
	Indent int `json:"indent,omitempty"`
	// HideTypes are the types a list of child pages leaves out
	// (ADR-0240).
	HideTypes []string `json:"hideTypes,omitempty"`
	// Label, Search and HideKinds narrow a starmap in a text when it is
	// shown: to a label, to a search text, and without the kinds of node
	// it names (ADR-0252).
	Label     string   `json:"label,omitempty"`
	Search    string   `json:"search,omitempty"`
	HideKinds []string `json:"hideKinds,omitempty"`
	// Files are a slide deck's slides, files of the item in their order
	// (ADR-0260).
	Files []item.ID `json:"files,omitempty"`
	// Scope is what a search field in a text searches: none for a room,
	// page, tree or below for a page
	// (ADR-0264).
	Scope string `json:"scope,omitempty"`
}

type cellJSON struct {
	Row    int    `json:"row"`
	Col    int    `json:"col"`
	Fill   string `json:"fill,omitempty"`
	Border string `json:"border,omitempty"`
}

// sizes is a table's column widths or row heights as the model holds
// them: none when every one is 0 (ADR-0214).
func sizes(v []int) []int {
	if !slices.ContainsFunc(v, func(n int) bool { return n != 0 }) {
		return nil
	}
	return v
}

type prefillJSON struct {
	Field string `json:"field"`
	From  string `json:"from"`
}

func toBlockJSON(b item.Block) blockJSON {
	j := blockJSON{Kind: b.Kind, Text: b.Text, Level: b.Level, Mentions: b.Mentions, Ref: b.Ref, Checked: b.Checked, Tone: b.Tone, Width: b.Width, Align: b.Align, Engine: b.Engine, Process: b.Process, View: b.View,
		Form: b.Form, Decision: b.Decision, Application: b.Application, Release: b.Release, Layers: b.Layers, Link: b.Link, Query: b.Query, Secret: b.Secret,
		Layout: b.Layout, ItemType: b.ItemType, Space: b.Space, Group: b.Group, Columns: b.Columns, Sort: b.Sort, Depth: b.Depth, Indent: b.Indent, HideTypes: b.HideTypes,
		Label: b.Label, Search: b.Search, HideKinds: b.HideKinds, Files: b.Files, Scope: b.Scope}
	for _, m := range b.Marks {
		j.Marks = append(j.Marks, markJSON{Type: m.Type, Start: m.Start, End: m.End, Href: m.Href, Ref: m.Ref, Value: m.Value})
	}
	for _, p := range b.Prefill {
		j.Prefill = append(j.Prefill, prefillJSON{Field: p.Field, From: p.From})
	}
	j.Widths, j.Heights = b.Widths, b.Heights
	for _, c := range b.Cells {
		j.Cells = append(j.Cells, cellJSON{Row: c.Row, Col: c.Col, Fill: c.Fill, Border: c.Border})
	}
	return j
}

// toDoc accepts the block kinds a person writes. "unsupported" blocks come
// only from importers (ADR-0023): a person may keep one that the current
// body already has (kept reports it), never add one. A block mentions every
// item a mention mark points to, so derived relations follow the marks
// (ADR-0032).
func toDoc(blocks []blockJSON, kept func(text string) bool) (item.Doc, error) {
	var d item.Doc
	for i, b := range blocks {
		switch b.Kind {
		case item.Paragraph, item.Heading, item.Embed, item.BulletItem, item.OrderedItem, item.Quote, item.CodeBlock,
			item.TaskItem, item.Panel, item.Table, item.TOC, item.Children, item.Image, item.Video, item.Audio, item.Divider, item.TaskList, item.Figures, item.Tables, item.BPMN, item.Process, item.Form, item.Decision,
			item.Architecture, item.StartForm, item.ItemsView, item.StarmapBlock, item.Slides, item.SearchBlock:
		case item.Unsupported:
			if kept == nil || !kept(b.Text) {
				return d, badInput("block %d: unsupported blocks come only from imports", i+1)
			}
		default:
			return d, badInput("block %d: kind must be paragraph, heading, bullet, ordered, quote, code, task, panel, table, toc, figures, tables, children, divider, image, video, bpmn, process, form, decision, architecture, startform, tasklist, view, starmap, slides, search or embed", i+1)
		}
		blk := item.Block{Kind: b.Kind, Text: b.Text, Level: b.Level, Mentions: b.Mentions, Ref: b.Ref, Checked: b.Checked, Tone: b.Tone, Width: b.Width, Align: b.Align, Engine: b.Engine, Process: b.Process, View: b.View,
			Form: b.Form, Decision: b.Decision, Application: b.Application, Release: b.Release, Link: b.Link, Query: b.Query, Secret: b.Secret,
			Layout: b.Layout, ItemType: b.ItemType, Space: b.Space, Group: b.Group, Sort: b.Sort, Depth: b.Depth, Indent: b.Indent,
			Label: b.Label, Search: b.Search, Files: b.Files, Scope: b.Scope}
		if len(b.HideKinds) > 0 {
			// Named once each, in their order; an empty list hides
			// nothing, as none does (ADR-0252).
			blk.HideKinds = slices.Compact(slices.Sorted(slices.Values(b.HideKinds)))
		}
		if b.Kind == item.Children && b.Depth == 1 {
			// One level is written as none, so a body says it one way
			// (ADR-0239).
			blk.Depth = 0
		}
		if len(b.HideTypes) > 0 {
			// Named once each, in sorted order; an empty list hides
			// nothing, as none does (ADR-0240).
			blk.HideTypes = slices.Compact(slices.Sorted(slices.Values(b.HideTypes)))
		}
		if len(b.Columns) > 0 {
			// An empty list is the view's default, as none is (ADR-0203).
			blk.Columns = b.Columns
		}
		if len(b.Layers) > 0 {
			// An empty list is the engine's default, as none is.
			blk.Layers = b.Layers
		}
		for _, p := range b.Prefill {
			// An empty list fills in nothing, as none does.
			blk.Prefill = append(blk.Prefill, item.Prefill{Field: p.Field, From: p.From})
		}
		blk.Widths, blk.Heights = sizes(b.Widths), sizes(b.Heights)
		for _, c := range b.Cells {
			// An empty list colours nothing, as none does.
			blk.Cells = append(blk.Cells, item.Cell{Row: c.Row, Col: c.Col, Fill: c.Fill, Border: c.Border})
		}
		for _, m := range b.Marks {
			blk.Marks = append(blk.Marks, item.Mark{Type: m.Type, Start: m.Start, End: m.End, Href: m.Href, Ref: m.Ref, Value: m.Value})
			if m.Type == item.MarkMention && m.Ref != "" && !slices.Contains(blk.Mentions, m.Ref) {
				blk.Mentions = append(blk.Mentions, m.Ref)
			}
		}
		d.Blocks = append(d.Blocks, blk)
	}
	return d, nil
}

type restrictionJSON struct {
	Read []string `json:"read"`
	Edit []string `json:"edit"`
}

type originJSON struct {
	System      string `json:"system"`
	Instance    string `json:"instance"`
	ExternalID  string `json:"externalId"`
	ExternalKey string `json:"externalKey,omitempty"`
	URL         string `json:"url,omitempty"`
	// Version is the source's version the item was read at, e.g. a
	// commit; Pinned is set when a page made from a file shows it at a
	// fixed commit (ADR-0138).
	Version string `json:"version,omitempty"`
	Pinned  bool   `json:"pinned,omitempty"`
}

type itemJSON struct {
	ID          item.ID        `json:"id"`
	Key         string         `json:"key"`
	Type        string         `json:"type"`
	TypeVersion int            `json:"typeVersion"`
	Space       string         `json:"space"`
	Parent      item.ID        `json:"parent,omitempty"`
	Title       string         `json:"title"`
	Properties  map[string]any `json:"properties"`
	State       string         `json:"state,omitempty"`
	Body        []blockJSON    `json:"body"`
	// Numbered numbers the body's headings (ADR-0241).
	Numbered    bool             `json:"numbered,omitempty"`
	Version     int              `json:"version"`
	Presence    item.Presence    `json:"presence"`
	Restriction *restrictionJSON `json:"restriction,omitempty"`
	Origin      *originJSON      `json:"origin,omitempty"`
	Managed     string           `json:"managed,omitempty"`
	// Linked names the engine whose user task the item is, and
	// LinkedFields the fields that engine owns (ADR-0151).
	Linked       string   `json:"linked,omitempty"`
	LinkedFields []string `json:"linkedFields,omitempty"`
	// Detached names the engine whose task the item was, once the
	// synchronisation no longer follows it (ADR-0152).
	Detached string   `json:"detached,omitempty"`
	Labels   []string `json:"labels"`
	// Hold is the item's open data protection review (ADR-0058).
	Hold *holdJSON `json:"hold,omitempty"`
	// Secrets are the protected passages of the body as the caller sees
	// them, and ReadsAllSecrets whether the caller reads them all and so
	// may change the body (ADR-0088); set on answers about one item.
	Secrets         []secretJSON `json:"secrets,omitempty"`
	ReadsAllSecrets *bool        `json:"readsAllSecrets,omitempty"`
	// AccessRequest is the request to read a protection this task was
	// made for, when the caller reads the protected item (ADR-0162).
	AccessRequest *accessRequestJSON `json:"accessRequest,omitempty"`
	// StateSince is when the item reached its state; CommentCount and
	// FileCount count its comments and files, so a card tells them
	// without reading them (ADR-0134).
	StateSince   *time.Time `json:"stateSince,omitempty"`
	CommentCount int        `json:"commentCount,omitempty"`
	FileCount    int        `json:"fileCount,omitempty"`
	// RelationCount counts the item's relations made by hand to items the
	// caller may read, and WaitingOn the unfinished ones it depends on or
	// is blocked by; set in listings (ADR-0137).
	RelationCount int `json:"relationCount,omitempty"`
	WaitingOn     int `json:"waitingOn,omitempty"`
	// Updated is when the item last changed itself, as the query
	// language's field updated reads it; set in listings (ADR-0203).
	Updated *time.Time `json:"updated,omitempty"`
	// Template is the version of its type's Word template the item is
	// made with (ADR-0167).
	Template *item.TemplateRef `json:"template,omitempty"`
}

type secretJSON struct {
	ID        item.ID `json:"id"`
	By        string  `json:"by"`
	Readable  bool    `json:"readable"`
	Decides   bool    `json:"decides"`
	Requested bool    `json:"requested,omitempty"`
	// Blocks: it protects whole blocks of the body (ADR-0160).
	Blocks  bool     `json:"blocks,omitempty"`
	Readers []string `json:"readers,omitempty"`
	// UnknownReaders are the readers that reach nobody: no account has
	// the ID, or the group has no members (ADR-0256).
	UnknownReaders []string `json:"unknownReaders,omitempty"`
	Requests       []string `json:"requests,omitempty"`
	// RequestedAt: when the caller asked, while they wait (ADR-0161).
	RequestedAt *time.Time `json:"requestedAt,omitempty"`
	// Answers: the caller answers the requests of others, as one who
	// decides or as the item's owner; Asks are those requests, and Own
	// the caller's own, each with its task when the caller reads it
	// (ADR-0162).
	Answers bool      `json:"answers,omitempty"`
	Asks    []askJSON `json:"asks,omitempty"`
	Own     *askJSON  `json:"own,omitempty"`
}

type askJSON struct {
	Principal string    `json:"principal"`
	At        time.Time `json:"at"`
	Task      item.ID   `json:"task,omitempty"`
	TaskKey   string    `json:"taskKey,omitempty"`
	Assignee  string    `json:"assignee,omitempty"`
}

func toAskJSON(a item.AskView) askJSON {
	return askJSON{Principal: a.Principal, At: a.At, Task: a.Task, TaskKey: a.TaskKey, Assignee: a.Assignee}
}

type accessRequestJSON struct {
	Item      item.ID   `json:"item"`
	Key       string    `json:"key"`
	Title     string    `json:"title"`
	Space     string    `json:"space"`
	Secret    item.ID   `json:"secret"`
	Number    int       `json:"number"`
	Blocks    bool      `json:"blocks,omitempty"`
	Principal string    `json:"principal"`
	At        time.Time `json:"at"`
	Waiting   bool      `json:"waiting"`
	Answers   bool      `json:"answers"`
}

// withSecrets adds what the caller sees of an item's protected passages.
func withSecrets(x *item.Session, j itemJSON) itemJSON {
	views, err := x.Secrets(j.ID)
	if err != nil {
		return j
	}
	for _, v := range views {
		sj := secretJSON{ID: v.ID, By: v.By, Readable: v.Readable, Decides: v.Decides, Requested: v.Requested, Blocks: v.Blocks, Readers: v.Readers, Requests: v.Requests,
			Answers: v.Answers}
		if v.Requested && !v.RequestedAt.IsZero() {
			at := v.RequestedAt
			sj.RequestedAt = &at
		}
		for _, a := range v.Asks {
			sj.Asks = append(sj.Asks, toAskJSON(a))
		}
		if v.Own != nil {
			own := toAskJSON(*v.Own)
			sj.Own = &own
		}
		j.Secrets = append(j.Secrets, sj)
	}
	all := x.ReadsAllSecrets(j.ID)
	j.ReadsAllSecrets = &all
	if a, ok := x.AccessRequestOf(j.ID); ok {
		j.AccessRequest = &accessRequestJSON{Item: a.Item, Key: a.Key, Title: a.Title, Space: a.Space, Secret: a.Secret, Number: a.Number,
			Blocks: a.Blocks, Principal: a.Principal, At: a.At, Waiting: a.Waiting, Answers: a.Answers}
	}
	return j
}

type holdJSON struct {
	Findings []dpFindingJSON `json:"findings"`
	Savers   []string        `json:"savers"`
}

type dpFindingJSON struct {
	Regulation string `json:"regulation"`
	Category   string `json:"category"`
	Indicator  string `json:"indicator"`
}

func toDPFindings(fs []item.DPFinding) []dpFindingJSON {
	out := []dpFindingJSON{}
	for _, f := range fs {
		out = append(out, dpFindingJSON(f))
	}
	return out
}

// toItemJSON omits the raw import source: it is large and is content kept
// for re-conversion, not for display.
func toItemJSON(it item.Item) itemJSON {
	j := itemJSON{ID: it.ID, Key: it.Key, Type: it.Type, TypeVersion: it.TypeVersion, Space: it.Space,
		Parent: it.Parent, Title: it.Title, Properties: map[string]any(it.Properties), State: it.State,
		Body: []blockJSON{}, Numbered: it.Body.Numbered, Version: it.Version, Presence: it.Presence, Managed: it.Managed, Linked: it.Linked, LinkedFields: it.LinkedFields, Detached: it.DetachedFrom(), Labels: it.Labels, Template: it.Template}
	if j.Labels == nil {
		j.Labels = []string{}
	}
	if !it.StateSince.IsZero() {
		at := it.StateSince
		j.StateSince = &at
	}
	for _, c := range it.Comments {
		if !c.Deleted {
			j.CommentCount++
		}
	}
	for _, a := range it.Attachments {
		if !a.Deleted {
			j.FileCount++
		}
	}
	if it.Hold != nil {
		j.Hold = &holdJSON{Findings: toDPFindings(it.Hold.Findings), Savers: it.Hold.Savers}
	}
	if j.Properties == nil {
		j.Properties = map[string]any{}
	}
	for _, b := range it.Body.Blocks {
		j.Body = append(j.Body, toBlockJSON(b))
	}
	if len(it.Restriction.Read)+len(it.Restriction.Edit) > 0 {
		j.Restriction = &restrictionJSON{Read: it.Restriction.Read, Edit: it.Restriction.Edit}
	}
	if o := it.Origin; o != nil {
		j.Origin = &originJSON{System: o.System, Instance: o.Instance, ExternalID: o.ExternalID, ExternalKey: o.ExternalKey, URL: o.URL, Version: o.Version}
		if o.System == connector.FileSystem {
			j.Origin.Pinned = connector.Pinned(*o) || o.ExternalKey == ""
		}
	}
	return j
}

type embedJSON struct {
	Ref        item.ID `json:"ref,omitempty"`
	Key        string  `json:"key,omitempty"`
	Title      string  `json:"title,omitempty"`
	Child      bool    `json:"child"`
	Presence   string  `json:"presence,omitempty"`
	Restricted bool    `json:"restricted,omitempty"`
}

type relationJSON struct {
	ID      item.ID `json:"id"`
	Type    string  `json:"type"`
	From    item.ID `json:"from"`
	To      item.ID `json:"to"`
	Derived bool    `json:"derived,omitempty"`
}

// eventJSON is one history entry: who did what, when. Bodies are not
// repeated in the history; the item shows the current one.
type eventJSON struct {
	Seq        int            `json:"seq"`
	At         time.Time      `json:"at"`
	Actor      string         `json:"actor"`
	Kind       item.EventKind `json:"kind"`
	Item       item.ID        `json:"item,omitempty"`
	Erased     bool           `json:"erased,omitempty"`
	Title      string         `json:"title,omitempty"`
	Field      string         `json:"field,omitempty"`
	Value      any            `json:"value,omitempty"`
	Transition string         `json:"transition,omitempty"`
	From       string         `json:"from,omitempty"`
	To         string         `json:"to,omitempty"`
	Space      string         `json:"space,omitempty"`
	Parent     item.ID        `json:"parent,omitempty"`
	Reason     string         `json:"reason,omitempty"`
	// Comment names the comment of a comment event; its text is never part
	// of the history, so a deleted comment stays hidden (ADR-0035).
	Comment item.ID `json:"comment,omitempty"`
	// Labels are the item's labels after a LabelsSet (ADR-0044).
	Labels []string `json:"labels,omitempty"`
	// Type and FromType are the type an item changed to and the one it
	// was of (ItemRetyped, ADR-0267).
	Type     string `json:"type,omitempty"`
	FromType string `json:"fromType,omitempty"`
}

func toEventJSON(e item.Event) eventJSON {
	if e.Kind == item.ItemRetyped {
		return eventJSON{Seq: e.Seq, At: e.At, Actor: e.Actor, Kind: e.Kind, Item: e.Item, Erased: e.Erased, Type: e.TypeName, FromType: e.FromType, To: e.To}
	}
	return eventJSON{Seq: e.Seq, At: e.At, Actor: e.Actor, Kind: e.Kind, Item: e.Item, Erased: e.Erased,
		Title: e.Title, Field: e.Field, Value: e.Value, Transition: e.Transition, From: e.From, To: e.To,
		Space: e.Space, Parent: e.Parent, Reason: e.Reason, Comment: e.Comment, Labels: e.Labels}
}
