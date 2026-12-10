package item

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"maps"
	"math"
	"net/url"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/dbuchs7/orbithek/internal/query"
)

// Store holds items, relations and the event log in memory. Commands
// validate, record one event and apply it; apply is the only code that
// changes state, and it runs both live and on Replay.
type Store struct {
	now   func() time.Time
	newID func() ID
	// assess finds the indicators of data protection regulations in
	// content, for live commands only (ADR-0058); nil turns it off.
	assess Assessor
	// templateVersions tells the newest version of each Word template
	// (ADR-0167); nil makes items without one.
	templateVersions TemplateVersions

	log   []Event
	types map[string][]TypeDef // all versions, oldest first
	// removed names the types taken out of use (ADR-0094); their versions
	// stay, for the items purged earlier and their history.
	removed map[string]bool
	spaces  map[string]*space
	// kanbans are the kanbans of each space, in the order made (ADR-0060).
	kanbans map[string][]Kanban
	// placed holds where cards were put on each kanban (ADR-0076):
	// kanban → item → placement, and kanban → column → order.
	placed   map[ID]map[ID]placement
	orders   map[ID]map[ID][]ID
	items    map[ID]*Item
	keys     map[string]ID // current and former keys (D2)
	rels     map[ID]*Relation
	touching map[ID][]int // item -> indexes into log, for History
	// moved tells where a file went that was moved out of its item
	// (ADR-0188): file -> the item it was moved to last.
	moved map[ID]ID

	groups     map[string]map[string]bool // group -> members
	spaceRoles map[string]map[string]Role // space -> principal or "@group" -> role
	sysRoles   map[string]map[string]bool // principal -> system roles

	bySource map[string]ID // Origin.key() -> imported item

	// order is the sibling order a placement set (ADR-0041): space and
	// parent -> children; children it does not list follow, oldest first.
	order map[string][]ID

	// watches are what each principal watches (ADR-0046): principal ->
	// watchKey -> the sequence number of the event that started it.
	watches map[string]map[string]int
	// watchLog indexes each principal's Watched and Unwatched events in
	// log, oldest first, for the change feed.
	watchLog map[string][]int

	journal Journal

	// sensitive remembers what the scan for sensitive data found in each
	// item, until the item changes (ADR-0081). It is derived from the
	// state, never part of it, and is guarded on its own, as reads run in
	// parallel.
	sensitive *sensitiveMemo
	// findings keeps what the bell last found for each principal, until
	// the store changes (ADR-0081).
	findings *findingsMemo

	// accessTasks are the requests to read a protection that tasks were
	// made for, by task (ADR-0162), from the SecretRequested events.
	accessTasks map[ID]accessRef
	// accessTexts word those tasks; commands only, never replay.
	accessTexts AccessTexts

	// nothingNew refuses commands that make something new while it says
	// so (ADR-0163); commands only, never replay.
	nothingNew NothingNew

	// spaceRequests are the requests for a room by ID, spaceRequestOrder
	// their IDs in the order they were made (ADR-0286).
	spaceRequests     map[ID]*SpaceRequest
	spaceRequestOrder []ID

	// conversationHolds are the conversations kept from the retention
	// rules, with the reason (ADR-draft-direct-messages).
	conversationHolds map[ID]string
	// messageReactions are the reactions to direct messages: by the item
	// of a day, the message, the reaction, the people who gave it in the
	// order given (ADR-draft-direct-messages).
	messageReactions map[ID]map[ID]map[string][]string
}

// Journal makes batches of events durable. Append returns only after the
// batch survives a crash; an error means it was not recorded, and the store
// does not apply it.
type Journal interface {
	Append(batch []Event) error
}

type space struct {
	name    string
	nextKey int
	// state is empty for a live space, else spaceTrashed or spacePurged
	// (ADR-0069).
	state string
	// purpose is SpaceForConversations for the room of direct messages,
	// empty for an ordinary room (ADR-draft-direct-messages).
	purpose string
}

// Option configures a Store.
type Option func(*Store)

// WithClock sets the clock used to timestamp events.
func WithClock(now func() time.Time) Option { return func(s *Store) { s.now = now } }

// WithIDs sets the ID generator.
func WithIDs(gen func() ID) Option { return func(s *Store) { s.newID = gen } }

// WithJournal makes every command durable through j before it takes effect.
func WithJournal(j Journal) Option { return func(s *Store) { s.journal = j } }

// NewStore returns an empty store.
func NewStore(opts ...Option) *Store {
	s := &Store{
		now:      time.Now,
		newID:    randomID,
		types:    map[string][]TypeDef{},
		spaces:   map[string]*space{},
		items:    map[ID]*Item{},
		keys:     map[string]ID{},
		rels:     map[ID]*Relation{},
		touching: map[ID][]int{},

		sensitive:  &sensitiveMemo{m: map[ID]sensitiveSeen{}},
		findings:   &findingsMemo{m: map[string]findingsSeen{}},
		groups:     map[string]map[string]bool{},
		order:      map[string][]ID{},
		watches:    map[string]map[string]int{},
		watchLog:   map[string][]int{},
		spaceRoles: map[string]map[string]Role{},
		sysRoles:   map[string]map[string]bool{},

		bySource:    map[string]ID{},
		accessTasks: map[ID]accessRef{},
	}
	for _, o := range opts {
		o(s)
	}
	return s
}

func randomID() ID {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(err) // crypto/rand does not fail on supported platforms
	}
	return ID(hex.EncodeToString(b[:]))
}

// Replay rebuilds a store from a log. The log must be complete: sequence
// numbers start at 1 without gaps. Options configure the returned store, e.g. the journal to continue with.
func Replay(log []Event, opts ...Option) (*Store, error) {
	s := NewStore(opts...)
	for i, e := range log {
		if e.Seq != i+1 {
			return nil, fmt.Errorf("event %d has sequence number %d", i+1, e.Seq)
		}
		s.apply(e)
	}
	return s, nil
}

// Log returns a copy of the event log.
func (s *Store) Log() []Event { return slices.Clone(s.log) }

func (s *Store) record(actor string, e Event) error { return s.recordBatch(actor, e) }

// recordBatch records the events of one command. Commands validate
// everything before calling it, so a batch is never applied in part. With a
// journal, the batch is made durable first and applied only if that
// succeeds: a change is never visible before it is on disk (ADR-0008).
func (s *Store) recordBatch(actor string, events ...Event) error {
	// Sensitive data restricts its item in the same batch (ADR-0040).
	events = append(events, s.guard(actor, events)...)
	// Data protection indicators hold an item open to its space (ADR-0058).
	events = append(events, s.holds(actor, events)...)
	// Nothing new is made while the storage is almost full (ADR-0163):
	// the whole batch is refused, so a request never stands without the
	// task it brings.
	if s.creates(events) {
		if err := s.refusesNew(); err != nil {
			return err
		}
	}
	first := len(s.log) + 1
	// UTC without a monotonic reading: the value that survives the journal.
	at := s.now().UTC()
	batch := make([]Event, len(events))
	for i, e := range events {
		e.Seq = first + i
		e.At = at
		if e.Actor == "" {
			e.Actor = actor
		}
		if len(events) > 1 {
			e.Batch = first
		}
		e.normalize()
		batch[i] = e
	}
	if s.journal != nil {
		if err := s.journal.Append(batch); err != nil {
			return fmt.Errorf("item: change not persisted: %w", err)
		}
	}
	for _, e := range batch {
		s.apply(e)
	}
	return nil
}

// --- commands ---------------------------------------------------------------

// DefineType defines a new type or a new version of an existing one.
func (s *Store) DefineType(actor string, td TypeDef) error {
	if err := td.validate(); err != nil {
		return err
	}
	if err := s.checkTypeDef(td); err != nil {
		return err
	}
	if err := s.duplicatesAmong(td); err != nil {
		return err
	}
	td.Version = len(s.types[td.Name]) + 1
	return s.record(actor, Event{Kind: TypeDefined, TypeDef: &td})
}

// RemoveType takes a type out of use (ADR-0094): it is no longer listed
// and no item can be made of it. Its versions stay, so items purged
// earlier keep their history. A type is removed only when nothing uses it:
// no live or trashed item and no kanban. Defining it again starts its
// next version.
func (s *Store) RemoveType(actor, name string) error {
	if _, ok := s.latest(name); !ok {
		return notFound("type %q", name)
	}
	n := 0
	for _, it := range s.items {
		if it.Type == name && it.Presence != Purged {
			n++
		}
	}
	if n > 0 {
		return referenced("%d items are of the type %s; delete them first", n, name)
	}
	for _, sp := range slices.Sorted(maps.Keys(s.kanbans)) {
		for _, k := range s.kanbans[sp] {
			if k.Type == name {
				return referenced("the kanban %q of %s shows items of the type %s; remove it first", k.Name, sp, name)
			}
		}
	}
	return s.record(actor, Event{Kind: TypeRemoved, TypeName: name})
}

var spaceKeyRE = regexp.MustCompile(`^[A-Z][A-Z0-9]*$`)

// CreateSpace creates a space. Its key prefixes the keys of its items.
func (s *Store) CreateSpace(actor, key, name string) error {
	if !spaceKeyRE.MatchString(key) {
		return invalid("space key %q must be upper-case letters and digits", key)
	}
	if sp, ok := s.spaces[key]; ok {
		if sp.state != "" {
			// Its items keep their keys as tombstones or in the trash (D7).
			return invalid("space key %q belonged to a deleted space and is not used again", key)
		}
		return invalid("space %q exists", key)
	}
	return s.record(actor, Event{Kind: SpaceCreated, Space: key, SpaceName: name})
}

// NewItem describes an item to create.
type NewItem struct {
	Space      string
	Type       string
	Parent     ID
	Title      string
	Properties Props
	// Watch makes the creator watch the new item (ADR-0046), recorded in
	// the same batch as its creation.
	Watch bool
	// Body, if given, is the new item's first body, committed in the same
	// batch: an item is never left empty because its body was refused.
	// It cannot show images yet, for the item has no files.
	Body *Doc
	// Template, if given, is the version of the type's Word template the
	// item is made with, as a copy keeps its original's (ADR-0167); else
	// the newest version, if the type has a template.
	Template *TemplateRef
}

// firstBody validates the body given with a new item and returns its
// commit, as CommitBody would for an item without a body.
func (s *Store) firstBody(created Event, d Doc) (Event, error) {
	td, _ := s.latest(created.TypeName)
	return s.firstBodyOf(td, created, d)
}

// firstBodyOf is firstBody for an item of the type td, which a batch may
// define together with the item (ADR-0205, ADR-0208).
func (s *Store) firstBodyOf(td TypeDef, created Event, d Doc) (Event, error) {
	if !td.Body {
		return Event{}, invalid("type %q has no body", td.Name)
	}
	for i, b := range d.Blocks {
		if b.Kind == Image || b.Kind == Video || b.Kind == Audio || b.Kind == BPMN || b.Kind == Slides {
			return Event{}, wrapf(invalid("an image, a video, a sound, a BPMN diagram or a slide deck shows files of the item; add it after creating the item"), "block %d", i+1)
		}
		if err := checkBlock(b, created.Item); err != nil {
			return Event{}, wrapf(err, "block %d", i+1)
		}
	}
	// A new item has no protected passages yet (ADR-0088).
	if err := checkSecrets(&Item{}, d); err != nil {
		return Event{}, err
	}
	for _, r := range d.refs() {
		target, ok := s.items[r.To]
		if !ok {
			return Event{}, notFound("referenced item %s", r.To)
		}
		if target.Presence != Live {
			return Event{}, invalid("item %s is %s and cannot be newly referenced", target.Key, target.Presence)
		}
	}
	body := d.clone()
	return Event{Kind: BodyCommitted, Item: created.Item, Body: &body}, nil
}

// watchOnCreate is the event of a creator's watch of a new item, if asked.
func watchOnCreate(actor string, n NewItem, created Event) []Event {
	if !n.Watch || strings.TrimSpace(actor) == "" {
		return nil
	}
	return []Event{{Kind: Watched, Item: created.Item, Principal: actor}}
}

// Create creates an item and returns it.
func (s *Store) Create(actor string, n NewItem) (Item, error) {
	e, err := s.prepareCreate(n)
	if err != nil {
		return Item{}, err
	}
	events := []Event{e}
	if n.Body != nil {
		body, err := s.firstBody(e, *n.Body)
		if err != nil {
			return Item{}, err
		}
		events = append(events, body)
	}
	if err := s.recordBatch(actor, append(events, watchOnCreate(actor, n, e)...)...); err != nil {
		return Item{}, err
	}
	return s.items[e.Item].clone(), nil
}

func (s *Store) prepareCreate(n NewItem) (Event, error) {
	if !s.HasSpace(n.Space) {
		return Event{}, notFound("space %q", n.Space)
	}
	td, err := s.usable(n.Type, n.Space)
	if err != nil {
		return Event{}, err
	}
	return s.prepareCreateOf(n, td)
}

// prepareCreateOf is prepareCreate for an item of td, a type that may be
// defined in the same batch (ADR-0208).
func (s *Store) prepareCreateOf(n NewItem, td TypeDef) (Event, error) {
	if !s.HasSpace(n.Space) {
		return Event{}, notFound("space %q", n.Space)
	}
	if strings.TrimSpace(n.Title) == "" {
		return Event{}, invalid("title is empty")
	}
	n.Properties = normalProps(td, n.Properties)
	if n.Parent != "" {
		p, err := s.live(n.Parent)
		if err != nil {
			return Event{}, err
		}
		if p.Space != n.Space {
			return Event{}, invalid("parent %s is in space %s, not %s", p.Key, p.Space, n.Space)
		}
	}
	if err := checkProps(td, n.Properties); err != nil {
		return Event{}, err
	}
	for _, f := range td.Fields {
		if f.Required && n.Properties[f.Name] == nil {
			return Event{}, invalid("field %q is required", f.Name)
		}
	}
	if err := s.checkRefs(td, nil, n.Properties); err != nil {
		return Event{}, err
	}
	if err := s.duplicate(n.Space, td, "", n.Properties); err != nil {
		return Event{}, err
	}
	return Event{
		Kind: ItemCreated, Item: s.newID(), Space: n.Space, TypeName: td.Name, TypeVersion: td.Version,
		Parent: n.Parent, Title: n.Title, Props: maps.Clone(n.Properties), Template: s.templateOf(td, n.Template),
	}, nil
}

// TemplateVersions tells the newest version of a Word template, 0 when
// there is none (ADR-0167). The templates are kept with the site's
// settings; the store only records which version an item was made with.
type TemplateVersions func(id string) int

// SetTemplateVersions gives the store the newest versions of the Word
// templates. Without it, items are made without a template's version and
// export with the newest.
func (s *Store) SetTemplateVersions(f TemplateVersions) { s.templateVersions = f }

// templateOf is the template version a new item of the type is made with:
// the one asked for when it is a version of the type's template, else the
// newest one. It is decided when the command runs and recorded in the
// event, so replaying gives the same item.
func (s *Store) templateOf(td TypeDef, asked *TemplateRef) *TemplateRef {
	if td.Template == "" {
		return nil
	}
	if asked != nil && asked.ID == td.Template && asked.Version > 0 {
		return asked.clone()
	}
	if s.templateVersions == nil {
		return nil
	}
	if v := s.templateVersions(td.Template); v > 0 {
		return &TemplateRef{ID: td.Template, Version: v}
	}
	return nil
}

// TemplateUses names the types that name a Word template and counts the
// items, live or in the trash, made with one of its versions (ADR-0167):
// a template is removed only when nothing uses it.
func (s *Store) TemplateUses(id string) (types []string, items int) {
	for _, td := range s.Types() {
		if td.Template == id {
			types = append(types, td.Name)
		}
	}
	for _, it := range s.items {
		if it.Presence != Purged && it.Template != nil && it.Template.ID == id {
			items++
		}
	}
	return types, items
}

// SetTemplate moves an item to a version of its type's Word template
// (ADR-0167).
func (s *Store) SetTemplate(actor string, id ID, ref TemplateRef) error {
	it, err := s.live(id)
	if err != nil {
		return err
	}
	td, _ := s.latest(it.Type)
	if td.Template == "" || ref.ID != td.Template || ref.Version < 1 {
		return invalid("the type %s has no Word template %q to move the item to", it.Type, ref.ID)
	}
	if it.Template != nil && *it.Template == ref {
		return nil
	}
	return s.record(actor, Event{Kind: TemplateSet, Item: id, Template: &ref})
}

// CreateEmbedded creates an item inside a host and appends an embed of it to
// the host's body, as one batch (ADR-0020: "turn this line into a task").
// The new item lives in the host: its space and parent are the host's, so
// n.Space must be empty or the host's space, and n.Parent must be empty.
func (s *Store) CreateEmbedded(actor string, host ID, n NewItem) (Item, error) {
	h, err := s.live(host)
	if err != nil {
		return Item{}, err
	}
	if td, _ := s.latest(h.Type); !td.Body {
		return Item{}, invalid("type %q has no body", td.Name)
	}
	if n.Space != "" && n.Space != h.Space {
		return Item{}, invalid("an inline item lives in its host's space %s", h.Space)
	}
	if n.Parent != "" {
		return Item{}, invalid("an inline item's parent is its host")
	}
	if n.Body != nil {
		return Item{}, invalid("an inline item gets its body after it is created")
	}
	n.Space, n.Parent = h.Space, host
	created, err := s.prepareCreate(n)
	if err != nil {
		return Item{}, err
	}
	body := h.Body.clone()
	body.Blocks = append(body.Blocks, Block{Kind: Embed, Ref: created.Item})
	events := append([]Event{created, {Kind: BodyCommitted, Item: host, Body: &body}}, watchOnCreate(actor, n, created)...)
	if err := s.recordBatch(actor, events...); err != nil {
		return Item{}, err
	}
	return s.items[created.Item].clone(), nil
}

// SetTitle renames an item.
func (s *Store) SetTitle(actor string, id ID, title string) error {
	if _, err := s.live(id); err != nil {
		return err
	}
	if strings.TrimSpace(title) == "" {
		return invalid("title is empty")
	}
	return s.record(actor, Event{Kind: TitleSet, Item: id, Title: title})
}

// labelRE is what a label may be (ADR-0044): lower-case letters and
// digits, joined by "-", "_" or ".", up to 64 characters.
var labelRE = regexp.MustCompile(`^[\p{Ll}\p{Lo}\p{N}](?:[\p{Ll}\p{Lo}\p{N}._-]{0,62}[\p{Ll}\p{Lo}\p{N}])?$`)

// NormalLabel is the label a person typed, as stored: trimmed and lower
// case, inner spaces as "-". ok is false when it is still not a label.
func NormalLabel(s string) (string, bool) {
	l := strings.Join(strings.Fields(strings.ToLower(s)), "-")
	return l, labelRE.MatchString(l)
}

// SetLabels replaces an item's labels; they are normalised, sorted and
// made unique (ADR-0044).
func (s *Store) SetLabels(actor string, id ID, labels []string) error {
	it, err := s.live(id)
	if err != nil {
		return err
	}
	var out []string
	for _, l := range labels {
		n, ok := NormalLabel(l)
		if !ok {
			return invalid("label %q: use letters and digits, joined by -, _ or ., up to 64 characters", l)
		}
		out = append(out, n)
	}
	slices.Sort(out)
	out = slices.Compact(out)
	if slices.Equal(out, it.Labels) {
		return nil
	}
	return s.record(actor, Event{Kind: LabelsSet, Item: id, Labels: out})
}

// SetProperty sets or (with nil) clears one property.
func (s *Store) SetProperty(actor string, id ID, field string, value any) error {
	it, err := s.live(id)
	if err != nil {
		return err
	}
	td, _ := s.latest(it.Type)
	// An empty choice of a multi field unsets it.
	value = normalProps(td, Props{field: value})[field]
	props := Props{field: value}
	if err := checkProps(td, props); err != nil {
		return err
	}
	if err := s.checkRefs(td, it, props); err != nil {
		return err
	}
	if err := s.duplicate(it.Space, td, id, props); err != nil {
		return err
	}
	return s.record(actor, Event{Kind: PropertySet, Item: id, Field: field, Value: value})
}

// Transition moves an item along its type's workflow (D3).
func (s *Store) Transition(actor string, id ID, name string) error {
	e, err := s.transitionEvent(id, name)
	if err != nil {
		return err
	}
	return s.record(actor, e)
}

// transitionEvent validates a transition of a live item and returns its
// event.
func (s *Store) transitionEvent(id ID, name string) (Event, error) {
	it, err := s.live(id)
	if err != nil {
		return Event{}, err
	}
	td, _ := s.latest(it.Type)
	if td.Workflow == nil {
		return Event{}, invalid("type %q has no workflow", td.Name)
	}
	tr, ok := td.Workflow.transition(name)
	if !ok {
		return Event{}, invalid("type %q has no transition %q", td.Name, name)
	}
	if !slices.Contains(tr.From, it.State) {
		return Event{}, invalid("transition %q is not allowed from state %q", name, it.State)
	}
	for _, req := range tr.Requires {
		if it.Properties[req] == nil {
			return Event{}, invalid("transition %q requires field %q", name, req)
		}
	}
	return Event{Kind: Transitioned, Item: id, Transition: name, From: it.State, To: tr.To}, nil
}

// Move changes an item's space and parent. Moving to another space moves the
// whole subtree, because a parent and its children share a space; the moved
// items get new keys and their old keys keep resolving (D2, D5).
func (s *Store) Move(actor string, id ID, toSpace string, newParent ID) error {
	if err := s.checkMove(id, toSpace, newParent); err != nil {
		return err
	}
	return s.record(actor, Event{Kind: ItemMoved, Item: id, Space: toSpace, Parent: newParent})
}

// Place moves an item and its subtree like Move and puts it among the
// children of its new parent (or the top of the space): before the sibling
// before, or last when before is empty (ADR-0041).
func (s *Store) Place(actor string, id ID, toSpace string, newParent, before ID) error {
	if err := s.checkMove(id, toSpace, newParent); err != nil {
		return err
	}
	var order []ID
	for _, c := range s.Children(toSpace, newParent) {
		if c.ID == before {
			order = append(order, id)
		}
		if c.ID != id {
			order = append(order, c.ID)
		}
	}
	if before == "" {
		order = append(order, id)
	} else if before == id || !slices.Contains(order, id) {
		return invalid("%s is not another child of the target", before)
	}
	return s.record(actor, Event{Kind: ItemMoved, Item: id, Space: toSpace, Parent: newParent, Order: order})
}

func orderKey(space string, parent ID) string { return space + "\x00" + string(parent) }

// Children returns the live children of an item, or the live items at the
// top of a space when parent is empty, in their sibling order (ADR-0041),
// as summaries without their content.
func (s *Store) Children(space string, parent ID) []Item {
	var out []Item
	for _, it := range s.items {
		if it.Presence == Live && it.Space == space && it.Parent == parent {
			out = append(out, it.summary())
		}
	}
	s.sortSiblings(space, parent, out)
	return out
}

// summary is an item without its content (properties, body, comments,
// attachments): what a list of children names it by. A space with
// thousands of items lists them without copying their text (ADR-0081).
func (it *Item) summary() Item {
	return Item{ID: it.ID, Key: it.Key, Type: it.Type, TypeVersion: it.TypeVersion, Space: it.Space, Parent: it.Parent,
		Title: it.Title, State: it.State, Version: it.Version, Presence: it.Presence, created: it.created, trashedBy: it.trashedBy}
}

// sortSiblings orders items by the placed order, unplaced ones after it,
// oldest first.
func (s *Store) sortSiblings(space string, parent ID, items []Item) {
	pos := map[ID]int{}
	for i, id := range s.order[orderKey(space, parent)] {
		pos[id] = i
	}
	rank := func(it Item) (int, int) {
		if p, ok := pos[it.ID]; ok {
			return 0, p
		}
		return 1, it.created
	}
	slices.SortFunc(items, func(a, b Item) int {
		ga, ra := rank(a)
		gb, rb := rank(b)
		if ga != gb {
			return ga - gb
		}
		return ra - rb
	})
}

// checkMove validates a move of id to the given space and parent.
func (s *Store) checkMove(id ID, toSpace string, newParent ID) error {
	if _, err := s.live(id); err != nil {
		return err
	}
	if !s.HasSpace(toSpace) {
		return notFound("space %q", toSpace)
	}
	if newParent != "" {
		p, err := s.live(newParent)
		if err != nil {
			return err
		}
		if p.Space != toSpace {
			return invalid("parent %s is not in space %s", p.Key, toSpace)
		}
		if slices.Contains(s.subtree(id), newParent) {
			return invalid("cannot move an item below itself")
		}
	}
	// An item of a room type stays in its room (ADR-0201).
	for _, m := range s.subtree(id) {
		it := s.items[m]
		if td, ok := s.latest(it.Type); ok && it.Presence == Live && !td.UsableIn(toSpace) {
			return invalid("%s is of the type %s, which belongs to the space %s; it cannot move to %s", it.Key, td.Name, td.Space, toSpace)
		}
	}
	return s.duplicatesMoving(id, toSpace)
}

// CommitBody commits a new version of an item's body.
func (s *Store) CommitBody(actor string, id ID, d Doc) error {
	it, err := s.live(id)
	if err != nil {
		return err
	}
	if td, _ := s.latest(it.Type); !td.Body {
		return invalid("type %q has no body", td.Name)
	}
	for i, b := range d.Blocks {
		if err := checkBlock(b, id); err != nil {
			return wrapf(err, "block %d", i+1)
		}
		// An image shows an attachment of this item; one deleted since
		// may stay if the current body still shows it (ADR-0045).
		if b.Kind == Image || b.Kind == Video || b.Kind == Audio || b.Kind == BPMN {
			a, ok := it.attachment(b.Ref)
			kept := slices.ContainsFunc(it.Body.Blocks, func(o Block) bool { return o.Kind == b.Kind && o.Ref == b.Ref })
			if !ok || (a.Deleted && !kept) {
				return wrapf(notFound("attachment %s of item %s", b.Ref, id), "block %d", i+1)
			}
			if b.Kind == Video && !slices.Contains(VideoTypes, a.Type) {
				return wrapf(invalid("%s is no video a browser plays (%s)", a.Name, strings.Join(VideoTypes, ", ")), "block %d", i+1)
			}
			if b.Kind == Audio && !slices.Contains(AudioTypes, a.Type) {
				return wrapf(invalid("%s is no sound a browser plays (%s)", a.Name, strings.Join(AudioTypes, ", ")), "block %d", i+1)
			}
			if b.Kind == BPMN && !slices.Contains(BPMNTypes, a.Type) {
				return wrapf(invalid("%s is no BPMN model: its bytes do not read as text (%s)", a.Name, a.Type), "block %d", i+1)
			}
		}
	}
	// A body may keep references to items that were deleted since its last
	// version, so that the page stays editable; it may not add new ones.
	kept := map[ID]bool{}
	for _, r := range it.Body.refs() {
		kept[r.To] = true
	}
	for _, r := range d.refs() {
		target, ok := s.items[r.To]
		if !ok {
			return notFound("referenced item %s", r.To)
		}
		if target.Presence != Live && !kept[r.To] {
			return invalid("item %s is %s and cannot be newly referenced", target.Key, target.Presence)
		}
	}
	if err := s.checkSlideDecks(it, d); err != nil {
		return err
	}
	if err := checkSecrets(it, d); err != nil {
		return err
	}
	body := d.clone()
	return s.record(actor, Event{Kind: BodyCommitted, Item: id, Body: &body})
}

// AddRelation adds a typed relation by hand.
func (s *Store) AddRelation(actor, typ string, from, to ID) error {
	switch {
	case strings.TrimSpace(typ) == "":
		return invalid("relation type is empty")
	case typ == RelMentions || typ == RelEmbeds:
		return invalid("relation type %q is derived from bodies", typ)
	case from == to:
		return invalid("an item cannot relate to itself")
	}
	for _, id := range []ID{from, to} {
		if _, err := s.live(id); err != nil {
			return err
		}
	}
	for _, r := range s.rels {
		if !r.Derived && r.Type == typ && r.From == from && r.To == to {
			return invalid("relation exists")
		}
	}
	return s.record(actor, Event{Kind: RelationAdded, Relation: &Relation{ID: s.newID(), Type: typ, From: from, To: to}})
}

// RemoveRelation removes a relation added by hand.
func (s *Store) RemoveRelation(actor string, id ID) error {
	r, ok := s.rels[id]
	if !ok {
		return notFound("relation %s", id)
	}
	if r.Derived {
		return invalid("relation %s is derived from a body; change the body instead", id)
	}
	for _, end := range []ID{r.From, r.To} {
		if _, err := s.live(end); err != nil {
			return err
		}
	}
	rc := *r
	rc.created = 0 // not persisted; the event must read the same after a restart
	return s.record(actor, Event{Kind: RelationRemoved, Relation: &rc})
}

// Trash moves an item and its live descendants to the trash, as one event
// (ADR-0021). It is refused while a live item outside that subtree still
// references it — by embed, mention or hand-made relation. References from
// inside the subtree, the subtree's own outgoing references and references
// from trashed items do not block. Descendants trashed earlier on their own
// stay in their batch.
func (s *Store) Trash(actor string, id ID) error {
	if _, err := s.live(id); err != nil {
		return err
	}
	var members []ID
	for _, m := range s.subtree(id) {
		if s.items[m].Presence == Live {
			members = append(members, m)
		}
	}
	if refs := s.referrers(id); len(refs) > 0 {
		keys := make([]string, len(refs))
		for i, r := range refs {
			keys[i] = r.Key
		}
		return fmt.Errorf("%w: %w: %s is referenced by %s; remove those references first",
			ErrValidation, ErrReferenced, s.items[id].Key, strings.Join(keys, ", "))
	}
	return s.record(actor, Event{Kind: ItemTrashed, Item: id, Members: members})
}

// referrers are the live items outside a subtree that reference into it,
// by key.
func (s *Store) referrers(id ID) []*Item {
	inSubtree := map[ID]bool{}
	for _, m := range s.subtree(id) {
		inSubtree[m] = true
	}
	var out []*Item
	seen := map[ID]bool{}
	for _, r := range s.rels {
		from := s.items[r.From]
		if inSubtree[r.To] && !inSubtree[r.From] && from.Presence == Live && !seen[from.ID] {
			seen[from.ID] = true
			out = append(out, from)
		}
	}
	slices.SortFunc(out, func(a, b *Item) int { return strings.Compare(a.Key, b.Key) })
	return out
}

// Restore brings back exactly the items trashed together with id. It must be
// called on the item the trash started from, and its parent must be live.
func (s *Store) Restore(actor string, id ID) error {
	members, err := s.trashBatch(id)
	if err != nil {
		return err
	}
	if p := s.items[id].Parent; p != "" && s.items[p].Presence != Live {
		return invalid("restore the parent %s first", s.items[p].Key)
	}
	for _, m := range members {
		it := s.items[m]
		td, _ := s.latest(it.Type)
		if err := s.duplicate(it.Space, td, m, it.Properties); err != nil {
			return err
		}
	}
	return s.record(actor, Event{Kind: ItemRestored, Item: id, Members: members})
}

// Purge irreversibly removes the content of the items trashed together with
// id and leaves tombstones (ADR-0021, D7).
func (s *Store) Purge(actor string, id ID) error {
	members, err := s.trashBatch(id)
	if err != nil {
		return err
	}
	return s.record(actor, Event{Kind: ItemPurged, Item: id, Members: members})
}

// trashBatch returns the items trashed together with id, which must be the
// root of that trash event.
func (s *Store) trashBatch(id ID) ([]ID, error) {
	it, err := s.item(id)
	if err != nil {
		return nil, err
	}
	if it.Presence != Trashed {
		return nil, invalid("item %s is %s, not in the trash", it.Key, it.Presence)
	}
	if root := s.log[it.trashedBy-1].Item; root != id {
		return nil, invalid("item %s was trashed with %s; act on %s", it.Key, s.items[root].Key, s.items[root].Key)
	}
	var members []ID
	for _, other := range s.items {
		if other.trashedBy == it.trashedBy {
			members = append(members, other.ID)
		}
	}
	slices.SortFunc(members, func(a, b ID) int { return s.items[a].created - s.items[b].created })
	return members, nil
}

// --- apply ------------------------------------------------------------------

// apply changes state for one event. It must be deterministic and free of
// side effects: it runs live and on Replay.
func (s *Store) apply(e Event) {
	s.log = append(s.log, e)
	idx := len(s.log) - 1
	touch := func(ids ...ID) {
		for _, id := range ids {
			if l := s.touching[id]; len(l) == 0 || l[len(l)-1] != idx {
				s.touching[id] = append(l, idx)
			}
		}
	}

	switch e.Kind {
	case TypeDefined:
		s.types[e.TypeDef.Name] = append(s.types[e.TypeDef.Name], *e.TypeDef)
		delete(s.removed, e.TypeDef.Name)
	case TypeRemoved:
		if s.removed == nil {
			s.removed = map[string]bool{}
		}
		s.removed[e.TypeName] = true
	case SpaceCreated:
		s.spaces[e.Space] = &space{name: e.SpaceName, purpose: e.Purpose}
	case ItemCreated:
		it := &Item{
			ID: e.Item, Type: e.TypeName, TypeVersion: e.TypeVersion, Space: e.Space,
			Parent: e.Parent, Title: e.Title, Properties: maps.Clone(e.Props), Version: 1,
			Presence: Live, created: e.Seq, Template: e.Template.clone(),
		}
		if it.Properties == nil {
			it.Properties = Props{}
		}
		if td := s.types[e.TypeName][e.TypeVersion-1]; td.Workflow != nil {
			it.State, it.StateSince = td.Workflow.Initial, e.At
		}
		s.items[it.ID] = it
		s.assignKey(it)
		touch(it.ID)
		s.relateFields(it, nil, e.Seq, touch)
	case TitleSet:
		it := s.items[e.Item]
		it.Title = e.Title
		it.Version++
		touch(it.ID)
	case ItemRetyped:
		s.applyRetyped(e, touch)
	case TemplateSet:
		it := s.items[e.Item]
		it.Template = e.Template.clone()
		it.Version++
		touch(it.ID)
	case LabelsSet:
		it := s.items[e.Item]
		it.Labels = slices.Clone(e.Labels)
		it.Version++
		touch(it.ID)
	case PropertySet:
		it := s.items[e.Item]
		touch(it.ID)
		s.unrelateField(it, e.Field, it.Properties[e.Field], touch)
		if e.Value == nil {
			delete(it.Properties, e.Field)
		} else {
			it.Properties[e.Field] = e.Value
		}
		it.Version++
		s.relateField(it, e.Field, e.Value, e.Seq, touch)
	case Transitioned:
		it := s.items[e.Item]
		it.State, it.StateSince = e.To, e.At
		it.Version++
		touch(it.ID)
	case ItemMoved:
		root := s.items[e.Item]
		root.Parent = e.Parent
		root.Version++
		moved := s.subtree(root.ID)
		if root.Space != e.Space {
			slices.SortFunc(moved, func(a, b ID) int { return s.items[a].created - s.items[b].created })
			for _, id := range moved {
				it := s.items[id]
				it.Space = e.Space
				s.assignKey(it)
			}
		}
		touch(moved...)
		if e.Order != nil {
			s.order[orderKey(e.Space, e.Parent)] = slices.Clone(e.Order)
		}
	case BodyCommitted:
		it := s.items[e.Item]
		touch(it.ID)
		for id, r := range s.rels {
			// The relations of item fields follow the properties, not the
			// body (ADR-0202).
			if r.Derived && r.From == it.ID && r.field == "" {
				touch(r.To)
				delete(s.rels, id)
			}
		}
		it.Body = e.Body.clone()
		it.Version++
		it.noteSecretFiles(it.Body)
		it.noteSlideFiles(it.Body)
		protectedBy := refSecrets(it.Body)
		for _, ref := range it.Body.refs() {
			id := ID(fmt.Sprintf("%s/%s/%s", it.ID, ref.Type, ref.To))
			s.rels[id] = &Relation{ID: id, Type: ref.Type, From: it.ID, To: ref.To, Derived: true, created: e.Seq, secrets: protectedBy[ref.Type+"/"+string(ref.To)]}
			touch(ref.To)
		}
	case RelationAdded:
		r := *e.Relation
		r.created = e.Seq
		s.rels[r.ID] = &r
		touch(r.From, r.To)
	case RelationRemoved:
		delete(s.rels, e.Relation.ID)
		touch(e.Relation.From, e.Relation.To)
	case ItemTrashed:
		for _, id := range e.Members {
			it := s.items[id]
			it.Presence, it.trashedBy = Trashed, e.Seq
			it.Version++
		}
		touch(e.Members...)
	case ItemRestored:
		for _, id := range e.Members {
			it := s.items[id]
			it.Presence, it.trashedBy = Live, 0
			it.Version++
		}
		touch(e.Members...)
	case ItemPurged:
		touch(s.purgeItems(e.Members...)...)
	case ItemImported, ItemReleased:
		s.applyImport(e, touch)
	case CommentAdded, CommentEdited, CommentDeleted, CommentResolved, CommentReopened:
		s.applyComment(e, touch)
	case AttachmentAdded, AttachmentDeleted, AttachmentLabelled, AttachmentRetentionSet, AttachmentNotesSet, AttachmentPlaceSet, AttachmentTakenSet, AttachmentTurned, AttachmentRenamed,
		AttachmentMovedIn, AttachmentMovedOut, AttachmentFacesSet, AttachmentLinked, AttachmentRelinked, AttachmentWithdrawn, AttachmentRestored:
		s.applyAttachment(e, touch)
	case HoldSet, HoldReleased:
		s.applyHold(e, touch)
	case KanbanSet, KanbanRemoved, KanbanCardPlaced:
		s.applyKanban(e)
	case PicturesOrdered:
		s.applyPictureOrder(e, touch)
	case ItemsOrdered:
		s.applyItemOrder(e, touch)
	case SpaceTrashed, SpaceRestored, SpacePurged, SpaceRenamed:
		s.applySpace(e, touch)
	case SpaceRequested, SpaceRequestApproved, SpaceRequestRejected, SpaceRequestWithdrawn:
		s.applySpaceRequest(e)
	case ConversationInspected, ConversationHeld, ConversationReleased, MessageReactionAdded, MessageReactionRemoved:
		s.applyConversation(e)
	case SecretSet, SecretRemoved, SecretRequested, SecretGranted, SecretDeclined, SecretErased:
		s.applySecret(e)
		touch(e.Item)
	case Watched, Unwatched:
		s.applyWatch(e)
	case RoleRevoked, GroupMemberRemoved, SystemRoleRevoked:
		s.applyRevocation(e)
	default:
		s.applyAccess(e, touch)
	}
}

// purgeItems turns items into tombstones and returns every item whose
// relations changed. Hand-made relations touching a purged item go; derived
// ones go with the purged body. Derived relations from live bodies stay: they
// are a function of those bodies (D4).
func (s *Store) purgeItems(ids ...ID) []ID {
	purged := map[ID]bool{}
	touched := slices.Clone(ids)
	for _, id := range ids {
		purged[id] = true
		// Reactions to a day's messages go with the day
		// (ADR-draft-direct-messages).
		delete(s.messageReactions, id)
		// The content leaves the history too, not only the item: what is
		// purged must not be readable through History (ADR-0026).
		for _, i := range s.touching[id] {
			if s.log[i].Item == id {
				s.log[i].erase()
			}
		}
		it := s.items[id]
		it.Presence, it.trashedBy = Purged, 0
		it.Title, it.Properties, it.Body, it.Comments, it.Labels, it.Attachments, it.Secrets = "", Props{}, Doc{}, nil, nil, nil, nil
		if it.Origin != nil {
			o := *it.Origin
			o.Raw = ""
			it.Origin = &o
		}
		it.Version++
	}
	for id, r := range s.rels {
		if (!r.Derived && (purged[r.From] || purged[r.To])) || (r.Derived && purged[r.From]) {
			touched = append(touched, r.From, r.To)
			delete(s.rels, id)
		}
	}
	return touched
}

func (s *Store) assignKey(it *Item) {
	sp := s.spaces[it.Space]
	sp.nextKey++
	it.Key = fmt.Sprintf("%s-%d", it.Space, sp.nextKey)
	s.keys[it.Key] = it.ID
}

// --- queries ----------------------------------------------------------------

// Query selects items. Zero fields do not filter.
type Query struct {
	Type   string
	Space  string
	State  string
	Parent ID
	// Where requires each named property to equal the given value.
	Where Props
	// IncludeDeleted also returns trashed items and tombstones.
	IncludeDeleted bool
	// Label requires the item to carry this label (ADR-0044).
	Label string
	// WhereText requires each named property to read as the given text
	// (FormatField), as the API's where filter gives it (ADR-0074).
	WhereText map[string]string
	// Text requires every word in the item's key, title, type, state or
	// labels, as the filter of a list asks (ADR-0098).
	Text string
	// Names returns the words a user is found by in a search: their
	// username. A search finds an item by a word of the names of whoever
	// made or changed it (ADR-0263,
	// ADR-0291); nil
	// finds no item by who made or changed it. Only Search reads it.
	Names func(user string) string
	// Within and Scope narrow to a page (ScopePage), the page and the
	// pages below it (ScopeTree) or the pages below it only (ScopeBelow),
	// as a search field in a text asks
	// (ADR-0264). Within names the page by its
	// ID; Scope is read only with it.
	Within ID
	Scope  string
}

// Find returns copies of the matching items in creation order.
func (s *Store) Find(q Query) []Item {
	var out []Item
	for _, it := range s.matching(q, nil) {
		out = append(out, it.clone())
	}
	return out
}

// matching lists the items a query matches that keep accepts (all when
// nil), in the order they were made, without copying them.
func (s *Store) matching(q Query, keep func(*Item) bool) []*Item {
	var out []*Item
	for _, it := range s.items {
		if (!q.IncludeDeleted && it.Presence != Live) ||
			(q.Type != "" && it.Type != q.Type) ||
			(q.Space != "" && it.Space != q.Space) ||
			(q.State != "" && it.State != q.State) ||
			(q.Parent != "" && it.Parent != q.Parent) ||
			(q.Label != "" && !slices.Contains(it.Labels, q.Label)) ||
			!s.within(it, q.Within, q.Scope) ||
			!s.whereMatches(it, q.WhereText) ||
			(q.Text != "" && !HasWords(it.Key+" "+it.Title+" "+it.Type+" "+it.State+" "+strings.Join(it.Labels, " "), q.Text)) {
			continue
		}
		match := true
		for k, v := range q.Where {
			if !reflect.DeepEqual(it.Properties[k], v) {
				match = false
			}
		}
		if match && (keep == nil || keep(it)) {
			out = append(out, it)
		}
	}
	slices.SortFunc(out, func(a, b *Item) int { return a.created - b.created })
	return out
}

// Counts reports how many items are in each presence state, for
// operational metrics (ADR-0016).
func (s *Store) Counts() map[Presence]int {
	out := map[Presence]int{}
	for _, it := range s.items {
		out[it.Presence]++
	}
	return out
}

// Get returns a copy of one item.
func (s *Store) Get(id ID) (Item, error) {
	it, err := s.item(id)
	if err != nil {
		return Item{}, err
	}
	return it.clone(), nil
}

// ByKey resolves a current or former key.
func (s *Store) ByKey(key string) (Item, error) {
	id, ok := s.keys[key]
	if !ok {
		return Item{}, notFound("key %q", key)
	}
	return s.Get(id)
}

// SpaceInfo describes a space.
type SpaceInfo struct {
	Key  string
	Name string
}

// Seq is the sequence number of the newest event, or 0 for none.
func (s *Store) Seq() int {
	if len(s.log) == 0 {
		return 0
	}
	return s.log[len(s.log)-1].Seq
}

// Spaces lists the live spaces, ordered by key.
func (s *Store) Spaces() []SpaceInfo {
	out := make([]SpaceInfo, 0, len(s.spaces))
	for k, sp := range s.spaces {
		if sp.state == "" {
			out = append(out, SpaceInfo{Key: k, Name: sp.name})
		}
	}
	slices.SortFunc(out, func(a, b SpaceInfo) int { return strings.Compare(a.Key, b.Key) })
	return out
}

// Types lists the latest version of every type, ordered by name.
func (s *Store) Types() []TypeDef {
	out := make([]TypeDef, 0, len(s.types))
	for name := range s.types {
		if td, ok := s.latest(name); ok {
			out = append(out, td)
		}
	}
	slices.SortFunc(out, func(a, b TypeDef) int { return strings.Compare(a.Name, b.Name) })
	return out
}

// TypeAt returns one version of a type.
func (s *Store) TypeAt(name string, version int) (TypeDef, bool) {
	v := s.types[name]
	if version < 1 || version > len(v) {
		return TypeDef{}, false
	}
	return v[version-1], true
}

// HasSpace reports whether a live space exists; a space in the trash or
// deleted does not (ADR-0069).
func (s *Store) HasSpace(key string) bool { sp, ok := s.spaces[key]; return ok && sp.state == "" }

// Type returns the latest version of a type, or the zero TypeDef.
func (s *Store) Type(name string) TypeDef {
	td, _ := s.latest(name)
	return td
}

// Relations returns the relations at one end of an item, in creation order.
// Relations whose ends are not both live are hidden, not removed (ADR-0021).
func (s *Store) Relations(id ID, dir Direction) []Relation {
	var out []Relation
	for _, r := range s.rels {
		if s.items[r.From].Presence != Live || s.items[r.To].Presence != Live {
			continue
		}
		if (dir == Outgoing && r.From == id) || (dir == Incoming && r.To == id) {
			out = append(out, *r)
		}
	}
	slices.SortFunc(out, func(a, b Relation) int {
		if a.created != b.created {
			return a.created - b.created
		}
		return strings.Compare(string(a.ID), string(b.ID))
	})
	return out
}

// History returns the events that changed an item or its relations, oldest
// first. It is the same for every type (D6).
func (s *Store) History(id ID) []Event {
	var out []Event
	for _, i := range s.touching[id] {
		out = append(out, s.log[i])
	}
	return out
}

// Embeds returns how the embed blocks of an item's body render (ADR-0020).
func (s *Store) Embeds(host ID) ([]EmbedView, error) {
	h, err := s.item(host)
	if err != nil {
		return nil, err
	}
	var out []EmbedView
	for _, b := range h.Body.Blocks {
		if b.Kind != Embed {
			continue
		}
		t := s.items[b.Ref]
		out = append(out, EmbedView{Ref: t.ID, Key: t.Key, Title: t.Title, Child: t.Parent == host, Presence: t.Presence})
	}
	return out, nil
}

// live returns an item that exists and is neither trashed nor purged.
func (s *Store) live(id ID) (*Item, error) {
	it, err := s.item(id)
	if err != nil {
		return nil, err
	}
	if it.Presence != Live {
		return nil, invalid("item %s is %s", it.Key, it.Presence)
	}
	return it, nil
}

func (s *Store) item(id ID) (*Item, error) {
	it, ok := s.items[id]
	if !ok {
		return nil, notFound("item %s", id)
	}
	return it, nil
}

func (s *Store) latest(name string) (TypeDef, bool) {
	v := s.types[name]
	if len(v) == 0 || s.removed[name] {
		return TypeDef{}, false
	}
	return v[len(v)-1], true
}

// within reports whether an item lies in the scope of a page: the page
// itself (ScopePage), the page or a page below it (ScopeTree), or a page
// below it (ScopeBelow). With no page every item lies within it
// (ADR-0264). An item is below the page when the
// page is among its ancestors, whatever the reader may read of the items
// between: a hit is still checked on its own (D9, D10).
func (s *Store) within(it *Item, page ID, scope string) bool {
	if page == "" {
		return true
	}
	if it.ID == page {
		return scope == ScopePage || scope == ScopeTree
	}
	if scope == ScopePage {
		return false
	}
	seen := map[ID]bool{}
	for p := it.Parent; p != "" && !seen[p]; {
		if p == page {
			return true
		}
		seen[p] = true
		up, ok := s.items[p]
		if !ok {
			return false
		}
		p = up.Parent
	}
	return false
}

// subtree returns an item and all its descendants.
func (s *Store) subtree(root ID) []ID {
	out := []ID{root}
	for i := 0; i < len(out); i++ {
		for _, it := range s.items {
			if it.Parent == out[i] {
				out = append(out, it.ID)
			}
		}
	}
	return out
}

// CheckBlock validates one block of the body of item self, as CommitBody
// does for every block. A live editing session (ADR-0010) uses it to refuse
// a bad block when it is typed, not only when it is committed.
func CheckBlock(b Block, self ID) error { return checkBlock(b, self) }

// engineID is the form of a process engine's ID (ADR-0129), that of a
// connector's (ADR-0077). validProcessID is a BPMN process ID: an XML name
// without a colon, as BPMN declares it, at most 255 characters.
var (
	engineID       = regexp.MustCompile(`^[a-z0-9][a-z0-9.-]{0,39}$`)
	validProcessID = regexp.MustCompile(`^[\p{L}_][\p{L}\p{N}_.-]{0,254}$`)
)

// ValidEngineID reports whether id is the form of a process engine's ID.
func ValidEngineID(id string) bool { return engineID.MatchString(id) }

// validIDAtEngine reports whether id can name a form or a decision of an
// engine (ADR-0144). An engine names them as it likes: atlas takes any
// text as a form's ID and lists a decision by its name, such as
// "Decision 1". So the rule only keeps out what no ID holds: no text, more
// than 255 characters, control characters and surrounding spaces.
func validIDAtEngine(id string) bool {
	if id == "" || utf8.RuneCountInString(id) > 255 || strings.TrimSpace(id) != id || !utf8.ValidString(id) {
		return false
	}
	return !strings.ContainsFunc(id, unicode.IsControl)
}

// startLink is the form of a public start link's token (ADR-0148): atlas
// makes it of 32 random bytes in lower-case hexadecimal; 32 to 128 digits
// leave room for an engine that makes it otherwise, and nothing else
// reaches the engine's path.
var startLink = regexp.MustCompile(`^[0-9a-f]{32,128}$`)

// ValidStartLink reports whether link is the form of a public start link's
// token.
func ValidStartLink(link string) bool { return startLink.MatchString(link) }

// validPrefill reports whether prefill can be what a start form fills in
// beforehand (ADR-0148): none, or at most MaxPrefill fields, each named by
// its key at the engine once and filled in from one of PrefillSources. An
// empty list that is not none is refused, as for layers.
func validPrefill(prefill []Prefill) bool {
	if prefill == nil {
		return true
	}
	if len(prefill) == 0 || len(prefill) > MaxPrefill {
		return false
	}
	seen := map[string]bool{}
	for _, p := range prefill {
		if !validIDAtEngine(p.Field) || seen[p.Field] || !slices.Contains(PrefillSources, p.From) {
			return false
		}
		seen[p.Field] = true
	}
	return true
}

// validLayers reports whether layers can be what an architecture block
// shows (ADR-0146): none, for the engine's default, or some of
// ArchitectureLayers, each once and in their order. An empty list that is
// not none is refused, so that a body decoded from the log, where it reads
// as none, holds what the live one held.
func validLayers(layers []string) bool {
	if layers == nil {
		return true
	}
	last := -1
	for _, l := range layers {
		i := slices.Index(ArchitectureLayers, l)
		if i <= last {
			return false
		}
		last = i
	}
	return len(layers) > 0
}

// checkBlock validates one block of a body (ADR-0001, ADR-0032).
func checkBlock(b Block, self ID) error {
	switch b.Kind {
	case Paragraph, Heading, Unsupported, BulletItem, OrderedItem, Quote, CodeBlock, TaskItem, Panel:
	case Embed:
		if b.Ref == "" || b.Ref == self {
			return invalid("an embed needs a reference to another item")
		}
		if len(b.Marks) > 0 || b.Text != "" {
			return invalid("an embed has no text")
		}
	case Table:
		if err := checkTable(b); err != nil {
			return err
		}
	case TOC, Children, Divider, Figures, Tables:
		if b.Text != "" || len(b.Marks) > 0 || len(b.Mentions) > 0 {
			return invalid("a %s block has no text", b.Kind)
		}
	case TaskList:
		if b.Query != "" {
			if b.Text != "" || len(b.Marks) > 0 || len(b.Mentions) > 0 {
				return invalid("a task list names a label or a query, not both, and nothing else")
			}
			if _, err := query.Parse(b.Query); err != nil {
				return invalid("the task list's query: %v", err)
			}
			break
		}
		if l, ok := NormalLabel(b.Text); !ok || l != b.Text || len(b.Marks) > 0 || len(b.Mentions) > 0 {
			return invalid("a task list names one label, as stored (ADR-0044), or a query, and nothing else")
		}
	case Image, Video, Audio, BPMN:
		if !ValidAttachmentID(string(b.Ref)) || len(b.Marks) > 0 || len(b.Mentions) > 0 {
			return invalid("an image, a video, a sound or a BPMN diagram names an attachment and has a plain caption")
		}
	case Process:
		switch {
		case !ValidEngineID(b.Engine):
			return invalid("engine %q: a process names an engine by its ID, lower-case letters, digits, dots and hyphens, at most 40", b.Engine)
		case !validProcessID.MatchString(b.Process):
			return invalid("process %q: a process is named by its BPMN ID, a letter or _ followed by letters, digits, _, . and -, at most 255", b.Process)
		case len(b.Marks) > 0 || len(b.Mentions) > 0:
			return invalid("a process has a plain caption")
		}
	case Form, Decision:
		switch {
		case !ValidEngineID(b.Engine):
			return invalid("engine %q: a %s names an engine by its ID, lower-case letters, digits, dots and hyphens, at most 40", b.Engine, b.Kind)
		case b.Kind == Form && !validIDAtEngine(b.Form):
			return invalid("form %q: a form is named by its ID at the engine, 1 to 255 characters without control characters or surrounding spaces", b.Form)
		case b.Kind == Form && b.Process != "" && !validProcessID.MatchString(b.Process):
			return invalid("process %q: a form names the process whose steps name it by its BPMN ID, or none", b.Process)
		case b.Kind == Decision && !validIDAtEngine(b.Decision):
			return invalid("decision %q: a decision is named by its ID at the engine, 1 to 255 characters without control characters or surrounding spaces", b.Decision)
		case len(b.Marks) > 0 || len(b.Mentions) > 0:
			return invalid("a %s has a plain caption", b.Kind)
		}
	case StartForm:
		switch {
		case !ValidEngineID(b.Engine):
			return invalid("engine %q: a start form names an engine by its ID, lower-case letters, digits, dots and hyphens, at most 40", b.Engine)
		case !ValidStartLink(b.Link):
			return invalid("link %q: a start form names a public start link by its token at the engine, 32 to 128 lower-case hexadecimal digits", b.Link)
		case b.Process != "" && !validProcessID.MatchString(b.Process):
			return invalid("process %q: a start form names the process it starts by its BPMN ID, or none", b.Process)
		case !validPrefill(b.Prefill):
			return invalid("prefill: a start form fills in at most %d fields beforehand, each named by its key once and filled in from one of %s", MaxPrefill, strings.Join(PrefillSources, ", "))
		case len(b.Marks) > 0 || len(b.Mentions) > 0:
			return invalid("a start form has a plain caption")
		}
	case ItemsView:
		if err := checkViewBlock(b); err != nil {
			return err
		}
	case StarmapBlock:
		if err := checkStarmapBlock(b); err != nil {
			return err
		}
	case SearchBlock:
		if err := checkSearchBlock(b, self); err != nil {
			return err
		}
	case Slides:
		if err := checkSlidesBlock(b, self); err != nil {
			return err
		}
	case Architecture:
		switch {
		case !ValidEngineID(b.Engine):
			return invalid("engine %q: an architecture sketch names an engine by its ID, lower-case letters, digits, dots and hyphens, at most 40", b.Engine)
		case !validIDAtEngine(b.Application):
			return invalid("application %q: an application is named by its ID at the engine, 1 to 255 characters without control characters or surrounding spaces", b.Application)
		case b.Release < 0 || b.Release > math.MaxInt32:
			return invalid("release %d: a release is its version, a positive number, or 0 for the newest release with a sketch", b.Release)
		case !validLayers(b.Layers):
			return invalid("layers %q: an architecture sketch shows some of %s, each once and in this order, or none for the engine's default", b.Layers, strings.Join(ArchitectureLayers, ", "))
		case len(b.Marks) > 0 || len(b.Mentions) > 0:
			return invalid("an architecture sketch has a plain caption")
		}
	default:
		return invalid("unknown block kind %q", b.Kind)
	}
	if b.Kind != Embed && b.Kind != Slides && b.Kind != Image && b.Kind != Video && b.Kind != Audio && b.Kind != BPMN && b.Kind != SearchBlock && b.Ref != "" {
		return invalid("only an embed, a slide deck, an image, a video, a sound, a BPMN diagram or a search field has a reference")
	}
	if b.Kind != Process && b.Kind != Form && b.Kind != Decision && b.Kind != Architecture && b.Kind != StartForm && b.Engine != "" {
		return invalid("only a process, a form, a decision, an architecture sketch or a start form names an engine")
	}
	if b.Kind != Process && b.Kind != Form && b.Kind != StartForm && b.Process != "" || b.Kind != Form && b.Form != "" || b.Kind != Decision && b.Decision != "" {
		return invalid("only a process, a form or a start form names a process, only a form a form and only a decision a decision")
	}
	if b.Kind != StartForm && (b.Link != "" || b.Prefill != nil) {
		return invalid("only a start form names a start link and fills in fields")
	}
	if b.Kind != Architecture && (b.Application != "" || b.Release != 0 || b.Layers != nil) {
		return invalid("only an architecture sketch names an application, a release and layers")
	}
	if b.Kind != TaskList && b.Kind != ItemsView && b.Query != "" {
		return invalid("only a task list or a view has a query")
	}
	if b.Kind != ItemsView && (b.Layout != "" || b.Group != "" || b.Columns != nil || b.Sort != "") {
		return invalid("only a view names a layout, a grouping, columns and a sort")
	}
	if b.Kind != ItemsView && b.Kind != SearchBlock && b.ItemType != "" {
		return invalid("only a view or a search field names a type")
	}
	if b.Kind != ItemsView && b.Kind != StarmapBlock && b.Kind != SearchBlock && b.Space != "" {
		return invalid("only a view, a starmap or a search field names a room")
	}
	if b.Kind != SearchBlock && b.Scope != "" {
		return invalid("only a search field names a scope")
	}
	if b.Kind != Slides && b.Files != nil {
		return invalid("only a slide deck keeps files as its slides")
	}
	if b.Kind != StarmapBlock && (b.Search != "" || b.HideKinds != nil) {
		return invalid("only a starmap names a search text and kinds it leaves out")
	}
	if b.Kind != StarmapBlock && b.Kind != SearchBlock && b.Label != "" {
		return invalid("only a starmap or a search field names a label")
	}
	switch {
	case b.View == "":
	case b.Kind == Embed:
		if !slices.Contains(EmbedViews, b.View) {
			return invalid("view %q: an embed shows its item whole, or %s, its text alone", b.View, strings.Join(EmbedViews, ", "))
		}
	case b.Kind != BPMN && b.Kind != Process && b.Kind != Form || !slices.Contains(DiagramViews, b.View):
		return invalid("view %q: a BPMN diagram, a process or a form shows %s, or its diagram or form alone, and an embed its item whole or its text alone; other blocks have no view", b.View, strings.Join(DiagramViews, ", "))
	}
	if b.Checked && b.Kind != TaskItem {
		return invalid("only a task is checked")
	}
	if (b.Kind == Panel) != slices.Contains(PanelTones, b.Tone) {
		return invalid("tone %q: a panel has one of %s, other blocks none", b.Tone, strings.Join(PanelTones, ", "))
	}
	if b.Align != "" {
		switch b.Kind {
		case Paragraph, Heading, Quote, Panel:
			if !slices.Contains(TextAligns, b.Align) {
				return invalid("align %q: text is aligned %s", b.Align, strings.Join(TextAligns, ", "))
			}
		case Image, Video:
			if !slices.Contains(ImageAligns, b.Align) {
				return invalid("align %q: an image is aligned %s", b.Align, strings.Join(ImageAligns, ", "))
			}
		default:
			return invalid("a %s block has no alignment", b.Kind)
		}
	}
	if b.Width != 0 && ((b.Kind != Image && b.Kind != Video) || b.Width < 10 || b.Width > 100) {
		return invalid("width %d: only images and videos have a width, 10 to 100 percent", b.Width)
	}
	if b.Kind != Heading && b.Kind != TOC && b.Level != 0 || b.Level < 0 || b.Level > 3 {
		return invalid("level %d: only headings have a level, and a table of contents the deepest level it lists, 1 to 3", b.Level)
	}
	if b.Indent != 0 && (b.Kind != BulletItem && b.Kind != OrderedItem && b.Kind != TaskItem || b.Indent < 0 || b.Indent > MaxListIndent) {
		return invalid("indent %d: only a list item or a task is indented, 1 to %d levels below the first", b.Indent, MaxListIndent)
	}
	if b.Depth != 0 && b.Kind != StarmapBlock && (b.Kind != Children || b.Depth != ChildrenAll && (b.Depth < 2 || b.Depth > MaxChildrenDepth)) {
		return invalid("depth %d: only a list of child pages has a depth, 2 to %d levels or %d for every level; one level is 0, and a starmap the reach of its item's neighbourhood", b.Depth, MaxChildrenDepth, ChildrenAll)
	}
	if b.HideTypes != nil {
		if err := checkHideTypes(b); err != nil {
			return err
		}
	}
	if b.Kind != Table && (b.Widths != nil || b.Heights != nil || b.Cells != nil) {
		return invalid("only a table has column widths, row heights and coloured cells")
	}
	if len(b.Marks) > 0 && (b.Kind == CodeBlock || b.Kind == Unsupported) {
		return invalid("a %s block has no formatting", b.Kind)
	}
	if b.Kind == Table {
		if err := checkCellMarks(b); err != nil {
			return err
		}
	}
	n := utf8.RuneCountInString(b.Text)
	for _, m := range b.Marks {
		if m.Start < 0 || m.End <= m.Start || m.End > n {
			return invalid("mark %s %d-%d is outside the text of %d characters", m.Type, m.Start, m.End, n)
		}
		if m.Value != "" && m.Type != MarkColor && m.Type != MarkSize {
			return invalid("a %s mark has no value", m.Type)
		}
		switch m.Type {
		case MarkBold, MarkItalic, MarkCode, MarkUnderline, MarkStrike, MarkHighlight:
			if m.Href != "" || m.Ref != "" {
				return invalid("a %s mark has no target", m.Type)
			}
		case MarkColor, MarkSize:
			values := map[MarkType][]string{MarkColor: TableTones, MarkSize: TextSizes}[m.Type]
			switch {
			case !slices.Contains(styledKinds, b.Kind):
				return invalid("a %s block's text takes no %s", b.Kind, m.Type)
			case m.Href != "" || m.Ref != "":
				return invalid("a %s mark has no target", m.Type)
			case !slices.Contains(values, m.Value):
				return invalid("a %s mark is one of %s", m.Type, strings.Join(values, ", "))
			}
		case MarkLink:
			if !SafeHref(m.Href) || m.Ref != "" {
				return invalid("link target %q must be an http, https or mailto URL", m.Href)
			}
		case MarkMention:
			if m.Ref == "" || m.Href != "" || !slices.Contains(b.Mentions, m.Ref) {
				return invalid("a mention mark needs a reference that the block mentions")
			}
		case MarkSecret:
			if m.Ref == "" || m.Href != "" {
				return invalid("a protected passage names its protection")
			}
		default:
			return invalid("unknown mark %q", m.Type)
		}
	}
	return nil
}

// The sizes a table's column and row may be given (ADR-0214), in CSS
// pixels. Smaller than the least, a column or row could no longer be
// grasped to make it larger again.
const (
	minColumnWidth = 24
	maxColumnWidth = 2000
	minRowHeight   = 16
	maxRowHeight   = 1000
)

// checkTable validates a table: at least one row, every row with the same
// number of cells (ADR-0042); a width per column and a height per row, or
// none, and coloured cells inside the table, each once, in the order of
// rows and columns, each with a tone (ADR-0214).
func checkTable(b Block) error {
	if b.Text == "" {
		return invalid("a table has at least one row")
	}
	rows := strings.Split(b.Text, "\n")
	cols := strings.Count(rows[0], "\t") + 1
	for i, r := range rows {
		if n := strings.Count(r, "\t") + 1; n != cols {
			return invalid("table row %d has %d cells, the first has %d", i+1, n, cols)
		}
	}
	if err := checkSizes("column widths", b.Widths, cols, minColumnWidth, maxColumnWidth); err != nil {
		return err
	}
	if err := checkSizes("row heights", b.Heights, len(rows), minRowHeight, maxRowHeight); err != nil {
		return err
	}
	for i, c := range b.Cells {
		switch {
		case c.Row < 0 || c.Row >= len(rows) || c.Col < 0 || c.Col >= cols:
			return invalid("coloured cell %d,%d is outside the table of %d rows and %d columns", c.Row, c.Col, len(rows), cols)
		case i > 0 && (c.Row < b.Cells[i-1].Row || c.Row == b.Cells[i-1].Row && c.Col <= b.Cells[i-1].Col):
			return invalid("coloured cells come once each, in the order of rows and columns")
		case c.Fill == "" && c.Border == "":
			return invalid("coloured cell %d,%d has neither a fill nor a border", c.Row, c.Col)
		case c.Fill != "" && !slices.Contains(TableTones, c.Fill), c.Border != "" && !slices.Contains(TableTones, c.Border):
			return invalid("coloured cell %d,%d: a cell is filled and bordered with one of %s", c.Row, c.Col, strings.Join(TableTones, ", "))
		}
	}
	if b.Cells != nil && len(b.Cells) == 0 {
		return invalid("a table without coloured cells has none, not an empty list")
	}
	return nil
}

// checkSizes checks a table's column widths or row heights: none, or one
// per column or row, each 0 or between least and most, not all of them 0.
func checkSizes(what string, sizes []int, n, least, most int) error {
	if sizes == nil {
		return nil
	}
	if len(sizes) != n {
		return invalid("a table of %d has %d %s; it has one each or none", n, len(sizes), what)
	}
	set := false
	for _, v := range sizes {
		if v != 0 && (v < least || v > most) {
			return invalid("%s: %d is outside %d to %d pixels, or 0 for what the text takes", what, v, least, most)
		}
		set = set || v != 0
	}
	if !set {
		return invalid("%s: a table whose every size is 0 has none", what)
	}
	return nil
}

// styledKinds are the blocks whose text takes a colour and a size
// (ADR-0238): paragraphs, headings, list items, tasks, quotes, panels and
// table cells.
var styledKinds = []BlockKind{Paragraph, Heading, BulletItem, OrderedItem, TaskItem, Quote, Panel, Table}

// tableMarks are the formats a table's cell may carry (ADR-0214). A
// mention and a protected passage are not among them: a table is one
// block of cells, and a cell is no place for an embed or a placeholder.
var tableMarks = []MarkType{MarkBold, MarkItalic, MarkCode, MarkLink, MarkUnderline, MarkStrike, MarkHighlight, MarkColor, MarkSize}

// checkCellMarks checks that a table's marks format text inside one cell
// each: none spans the tab or line break between two cells.
func checkCellMarks(b Block) error {
	if len(b.Marks) == 0 {
		return nil
	}
	runes := []rune(b.Text)
	for _, m := range b.Marks {
		if !slices.Contains(tableMarks, m.Type) {
			return invalid("a table's cell has no %s mark", m.Type)
		}
		if m.Start < 0 || m.End > len(runes) || m.Start >= m.End {
			continue // the general check below names it
		}
		if slices.ContainsFunc(runes[m.Start:m.End], func(r rune) bool { return r == '\t' || r == '\n' }) {
			return invalid("mark %s %d-%d spans two cells of the table", m.Type, m.Start, m.End)
		}
	}
	return nil
}

// TableCell is the text of one cell of a table with its marks, counted in
// code points of the cell's text (ADR-0214).
type TableCell struct {
	Text  string
	Marks []Mark
}

// TableCells splits a table block into its rows of cells, each with the
// marks that format it, so that what writes a table out writes each cell
// as it writes a paragraph.
func TableCells(b Block) [][]TableCell {
	var out [][]TableCell
	at := 0
	for _, line := range strings.Split(b.Text, "\n") {
		var row []TableCell
		for _, text := range strings.Split(line, "\t") {
			n := utf8.RuneCountInString(text)
			c := TableCell{Text: text}
			for _, m := range b.Marks {
				if m.Start >= at && m.End <= at+n {
					m.Start, m.End = m.Start-at, m.End-at
					c.Marks = append(c.Marks, m)
				}
			}
			row = append(row, c)
			at += n + 1
		}
		out = append(out, row)
	}
	return out
}

// SafeHref reports whether a link target is allowed in content: http,
// https and mailto URLs only (ADR-0014). javascript:, data: and relative
// targets are refused.
func SafeHref(href string) bool {
	u, err := url.Parse(href)
	if err != nil {
		return false
	}
	switch strings.ToLower(u.Scheme) {
	case "http", "https":
		return u.Host != ""
	case "mailto":
		return u.Opaque != ""
	}
	return false
}
