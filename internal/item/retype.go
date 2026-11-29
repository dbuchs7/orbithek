package item

import (
	"maps"
	"slices"
	"strings"
	"time"
)

// An item changes its type (ADR-0267): a page
// becomes a decision, a task a bug. The item stays the item — its ID, key,
// place, text, files, comments, labels, relations and history are kept —
// and one event records the type it is of from then on, the properties it
// holds under that type and the state it is in.

// keptTypes are the types whose items do not change their type and that no
// item changes to: the server gives their items a meaning beyond their
// fields — the album's folders and collections, web links, daily notes,
// labels' pages and the shop's catalogues and products.
var keptTypes = []string{FolderType, CollectionType, WebLinkType, DailyType, TopicType, "shop-catalogue", "shop-product"}

// keepsType reports whether items of a type keep it for good.
func keepsType(name string) bool {
	return slices.ContainsFunc(keptTypes, func(n string) bool { return strings.EqualFold(n, name) })
}

// RetypePlan is what a change of an item's type does to it, told before it
// is done.
type RetypePlan struct {
	// Type and TypeVersion are the type the item would be of.
	Type        string
	TypeVersion int
	// Kept are the fields whose values the item keeps: the new type has a
	// field of the same name and kind that takes the value. Dropped are
	// the fields whose values are lost. Both sorted.
	Kept, Dropped []string
	// Missing are the fields the new type requires that would be empty;
	// the change is refused until values are given for them.
	Missing []string
	// State is the state the item would be in, empty for a type without a
	// workflow. StateKept says that it is the state the item is in now.
	State     string
	StateKept bool
	// StateMissing is the item's state when the new type's workflow lacks
	// it: the change is refused until the item is in a state both
	// workflows have (ADR-draft-a-change-of-type-keeps-the-state). A state
	// changes only through a transition (D3).
	StateMissing string
}

// retyped works out the change of a live item to the type named: its plan,
// and the properties the item holds afterwards. given are values for fields
// of the new type; they win over values carried over, and nil clears one.
func (s *Store) retyped(it *Item, name string, given Props) (RetypePlan, Props, error) {
	if keepsType(it.Type) {
		return RetypePlan{}, nil, invalid("an item of the type %s keeps its type", it.Type)
	}
	if keepsType(name) {
		return RetypePlan{}, nil, invalid("no item becomes one of the type %s; its items are made where they are used", name)
	}
	if it.Managed != "" {
		return RetypePlan{}, nil, invalid("%s is kept in step with another system, which decides its type", it.Key)
	}
	if it.Linked != "" {
		return RetypePlan{}, nil, invalid("%s is a task of the engine %s and keeps its type", it.Key, it.Linked)
	}
	if slices.Contains(it.Labels, AccessLabel) {
		return RetypePlan{}, nil, invalid("%s is a request to read protected content and keeps its type", it.Key)
	}
	td, err := s.usable(name, it.Space)
	if err != nil {
		return RetypePlan{}, nil, err
	}
	if td.Name == it.Type {
		return RetypePlan{}, nil, invalid("%s is of the type %s already", it.Key, it.Type)
	}
	if !td.Body && len(it.Body.Blocks) > 0 {
		return RetypePlan{}, nil, invalid("items of the type %s have no text, and %s has one", td.Name, it.Key)
	}
	// A field of another item that takes only items of certain types keeps
	// pointing at this one, so it must take the new type too. The other
	// item is not named: the caller may not read it (D10).
	for _, r := range s.rels {
		if r.To != it.ID || r.field == "" {
			continue
		}
		from := s.items[r.From]
		if from == nil || from.Presence == Purged {
			continue
		}
		ftd, _ := s.latest(from.Type)
		if f, ok := ftd.field(r.field); ok && len(f.Targets) > 0 && !slices.Contains(f.Targets, td.Name) {
			return RetypePlan{}, nil, referenced("a field of another item refers to %s and takes no item of the type %s", it.Key, td.Name)
		}
	}

	plan := RetypePlan{Type: td.Name, TypeVersion: td.Version}
	props := Props{}
	for _, field := range slices.Sorted(maps.Keys(it.Properties)) {
		v := it.Properties[field]
		if v == nil {
			continue
		}
		if s.carries(it, td, field, v) {
			props[field] = v
			plan.Kept = append(plan.Kept, field)
		} else {
			plan.Dropped = append(plan.Dropped, field)
		}
	}
	given = normalProps(td, given)
	if err := checkProps(td, withoutNil(given)); err != nil {
		return RetypePlan{}, nil, err
	}
	for field, v := range given {
		if _, ok := td.field(field); !ok {
			return RetypePlan{}, nil, invalid("type %q has no field %q", td.Name, field)
		}
		if v == nil {
			delete(props, field)
		} else {
			props[field] = v
		}
	}
	if err := s.checkRefs(td, it, withoutNil(given)); err != nil {
		return RetypePlan{}, nil, err
	}
	for _, f := range td.Fields {
		if f.Required && props[f.Name] == nil {
			plan.Missing = append(plan.Missing, f.Name)
		}
	}
	if err := s.duplicate(it.Space, td, it.ID, props); err != nil {
		return RetypePlan{}, nil, err
	}
	if td.Workflow != nil {
		// An item that had no state begins the workflow, as a new item
		// of the type does; one that has a state keeps it or stays as it
		// is.
		plan.State = td.Workflow.Initial
		switch {
		case it.State == "":
		case slices.Contains(td.Workflow.States, it.State):
			plan.State, plan.StateKept = it.State, true
		default:
			plan.State, plan.StateMissing = "", it.State
		}
	}
	return plan, props, nil
}

// carries reports whether the new type takes the value an item holds in a
// field: it has a field of that name and kind, the value is one it allows,
// and an item it refers to is of a type the field takes.
func (s *Store) carries(it *Item, td TypeDef, field string, v any) bool {
	f, ok := td.field(field)
	if !ok {
		return false
	}
	cur, _ := s.latest(it.Type)
	if old, known := cur.field(field); known && old.Kind != f.Kind {
		return false
	}
	if checkValue(f, v) != nil {
		return false
	}
	switch f.Kind {
	case KindItem:
		target := s.items[v.(ID)]
		return target != nil && (len(f.Targets) == 0 || slices.Contains(f.Targets, target.Type))
	case KindFile:
		name, _ := v.(string)
		a, ok := it.attachment(ID(name))
		return ok && !a.Deleted
	}
	return true
}

// withoutNil is props without the fields set to nil.
func withoutNil(props Props) Props {
	out := Props{}
	for k, v := range props {
		if v != nil {
			out[k] = v
		}
	}
	return out
}

// PlanRetype tells what changing a live item to the type named would do.
func (s *Store) PlanRetype(id ID, name string, given Props) (RetypePlan, error) {
	it, err := s.live(id)
	if err != nil {
		return RetypePlan{}, err
	}
	plan, _, err := s.retyped(it, name, given)
	return plan, err
}

// Retype changes a live item to the type named. Values the new type's
// fields of the same name and kind take are kept, the others dropped;
// given sets fields of the new type. The item keeps its state; when the
// new type's workflow lacks it, the change is refused, and an item
// without a state begins the new workflow at its first state.
func (s *Store) Retype(actor string, id ID, name string, given Props) error {
	it, err := s.live(id)
	if err != nil {
		return err
	}
	plan, props, err := s.retyped(it, name, given)
	if err != nil {
		return err
	}
	if plan.StateMissing != "" {
		return invalid("the type %s has no state %q; move %s to a state both types have first", plan.Type, plan.StateMissing, it.Key)
	}
	if len(plan.Missing) > 0 {
		return invalid("the type %s requires %s", plan.Type, strings.Join(plan.Missing, ", "))
	}
	td, _ := s.latest(name)
	if len(props) == 0 {
		props = nil // as the journal reads an event without properties
	}
	return s.record(actor, Event{
		Kind: ItemRetyped, Item: id, TypeName: plan.Type, TypeVersion: plan.TypeVersion, FromType: it.Type,
		Props: props, To: plan.State, Template: s.templateOf(td, nil),
	})
}

// applyRetyped is ItemRetyped in the fold.
func (s *Store) applyRetyped(e Event, touch func(...ID)) {
	it := s.items[e.Item]
	touch(it.ID)
	old := it.Properties
	it.Type, it.TypeVersion = e.TypeName, e.TypeVersion
	it.Properties = maps.Clone(e.Props)
	if it.Properties == nil {
		it.Properties = Props{}
	}
	if it.State != e.To {
		it.State, it.StateSince = e.To, e.At
		if e.To == "" {
			it.StateSince = time.Time{}
		}
	}
	it.Template = e.Template.clone()
	it.Version++
	s.relateFields(it, old, e.Seq, touch)
}

// --- sessions ---------------------------------------------------------------

// retypable is an item whose type the principal may change: one it may
// edit; with protected content, the owner's field is in the hands of
// those who read it all and the room's administrators (ADR-0162).
func (x *Session) retypable(id ID, name string, given Props) (*Item, error) {
	it, err := x.editable(id)
	if err != nil {
		return nil, err
	}
	if err := linkedRefusal(it, "it keeps its type"); err != nil {
		return nil, err
	}
	// A type of another room does not exist for one who is not there.
	if td, ok := x.s.latest(name); !ok || !td.UsableIn(it.Space) {
		return nil, notFound("type %q", name)
	}
	if err := x.readableRefs(it, withoutNil(given)); err != nil {
		return nil, err
	}
	return it, nil
}

// PlanRetype tells what changing an editable item to the type named would
// do.
func (x *Session) PlanRetype(id ID, name string, given Props) (RetypePlan, error) {
	if _, err := x.retypable(id, name, given); err != nil {
		return RetypePlan{}, err
	}
	return x.s.PlanRetype(id, name, given)
}

// Retype changes an editable item to the type named.
func (x *Session) Retype(id ID, name string, given Props) error {
	it, err := x.retypable(id, name, given)
	if err != nil {
		return err
	}
	_, props, err := x.s.retyped(it, name, given)
	if err != nil {
		return err
	}
	if len(it.Secrets) > 0 && it.Properties[OwnerField] != props[OwnerField] {
		if err := x.mayChangeOwner(it, OwnerField); err != nil {
			return err
		}
	}
	return x.s.Retype(x.who, id, name, given)
}
