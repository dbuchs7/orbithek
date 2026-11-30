package item

import (
	"errors"
	"reflect"
	"slices"
	"testing"
)

// retypeFixture has a bug type beside the built-in ones: a workflow that
// shares "open" and "done" with a task's, a priority of other values and a
// required severity.
func retypeFixture(t *testing.T) *Store {
	t.Helper()
	s := permFixture(t)
	noErr(t, s.DefineType("admin", TypeDef{Name: "bug", Body: true,
		Fields: []FieldDef{
			{Name: "assignee", Kind: KindUser}, {Name: "due", Kind: KindText},
			{Name: "priority", Kind: KindEnum, Values: []string{"low", "urgent"}},
			{Name: "severity", Kind: KindEnum, Values: []string{"minor", "major"}, Required: true},
		},
		Workflow: &Workflow{Initial: "new", States: []string{"new", "open", "done"}, Transitions: []Transition{
			{Name: "confirm", From: []string{"new"}, To: "open"}, {Name: "fix", From: []string{"open"}, To: "done"}}}}))
	noErr(t, s.DefineType("admin", TypeDef{Name: "note"}))
	return s
}

func TestRetypeKeepsWhatTheNewTypeTakes(t *testing.T) {
	s := retypeFixture(t)
	anna := s.As("anna")
	task := mustItem(t)(anna.Create(NewItem{Space: "PLAT", Type: "task", Title: "Crash on save",
		Properties: Props{"priority": "low", "assignee": "anna", "estimate": 3.0}}))
	noErr(t, anna.CommitBody(task.ID, Doc{Blocks: []Block{{Kind: Paragraph, Text: "It crashes."}}}))
	noErr(t, anna.SetLabels(task.ID, []string{"editor"}))
	noErr(t, anna.Transition(task.ID, "start"))

	// The bug's workflow has no "in progress": the item must first be in
	// a state both have (ADR-0273).
	plan, err := anna.PlanRetype(task.ID, "bug", nil)
	noErr(t, err)
	if plan.StateMissing != "in progress" || plan.State != "" || plan.StateKept {
		t.Fatalf("plan with a state the new type lacks = %+v", plan)
	}
	if err := anna.Retype(task.ID, "bug", Props{"severity": "major"}); !errors.Is(err, ErrValidation) {
		t.Fatalf("a state the new type lacks: err = %v", err)
	}
	if got := mustItem(t)(anna.Get(task.ID)); got.Type != "task" || got.State != "in progress" {
		t.Fatalf("the refused change changed the item: %+v", got)
	}
	noErr(t, anna.Transition(task.ID, "finish"))
	noErr(t, anna.Transition(task.ID, "reopen"))
	plan, err = anna.PlanRetype(task.ID, "bug", nil)
	noErr(t, err)
	if !slices.Equal(plan.Kept, []string{"assignee", "priority"}) || !slices.Equal(plan.Dropped, []string{"estimate"}) ||
		!slices.Equal(plan.Missing, []string{"severity"}) || plan.State != "open" || !plan.StateKept || plan.StateMissing != "" {
		t.Fatalf("plan = %+v", plan)
	}
	if err := anna.Retype(task.ID, "bug", nil); !errors.Is(err, ErrValidation) {
		t.Fatalf("a required field left empty: err = %v", err)
	}
	if err := anna.Retype(task.ID, "bug", Props{"severity": "huge"}); !errors.Is(err, ErrValidation) {
		t.Fatalf("a value the field does not list: err = %v", err)
	}
	if err := anna.Retype(task.ID, "bug", Props{"severity": "major", "estimate": 1.0}); !errors.Is(err, ErrValidation) {
		t.Fatalf("a field the new type lacks: err = %v", err)
	}
	noErr(t, anna.Retype(task.ID, "bug", Props{"severity": "major"}))

	got := mustItem(t)(anna.Get(task.ID))
	want := Props{"priority": "low", "assignee": "anna", "severity": "major"}
	if got.Type != "bug" || got.TypeVersion != 1 || !reflect.DeepEqual(got.Properties, want) || got.State != "open" {
		t.Fatalf("after the change: type %s v%d, state %q, properties %v", got.Type, got.TypeVersion, got.State, got.Properties)
	}
	if got.ID != task.ID || got.Key != task.Key || got.Title != "Crash on save" || len(got.Body.Blocks) != 1 || !slices.Equal(got.Labels, []string{"editor"}) {
		t.Fatalf("the item is no longer itself: %+v", got)
	}
	// The new type's rules hold from now on.
	noErr(t, anna.Transition(task.ID, "fix"))
	if err := anna.SetProperty(task.ID, "estimate", 1.0); !errors.Is(err, ErrValidation) {
		t.Fatalf("a field of the old type: err = %v", err)
	}
	h := mustEvents(t)(anna.History(task.ID))
	last := h[len(h)-2]
	if last.Kind != ItemRetyped || last.FromType != "task" || last.TypeName != "bug" || last.Actor != "anna" {
		t.Fatalf("history entry = %+v", last)
	}

	re, err := Replay(s.Log())
	noErr(t, err)
	again := mustItem(t)(re.Get(task.ID))
	if !reflect.DeepEqual(again, mustItem(t)(s.Get(task.ID))) {
		t.Fatalf("replay differs:\n%+v\n%+v", again, got)
	}
}

func TestRetypeKeepsAStateBothWorkflowsHave(t *testing.T) {
	s := retypeFixture(t)
	anna := s.As("anna")
	task := mustItem(t)(anna.Create(NewItem{Space: "PLAT", Type: "task", Title: "t", Properties: Props{"priority": "low"}}))
	noErr(t, anna.Transition(task.ID, "finish"))
	before := mustItem(t)(anna.Get(task.ID))
	noErr(t, anna.Retype(task.ID, "bug", Props{"severity": "minor"}))
	got := mustItem(t)(anna.Get(task.ID))
	if got.State != "done" || !got.StateSince.Equal(before.StateSince) {
		t.Fatalf("state %q since %v, want done since %v", got.State, got.StateSince, before.StateSince)
	}
	// An item without a state begins the new type's workflow at its first
	// state, as a new item of the type does.
	plain := mustItem(t)(anna.Create(NewItem{Space: "PLAT", Type: "page", Title: "plain"}))
	noErr(t, anna.Retype(plain.ID, "bug", Props{"severity": "minor"}))
	if got := mustItem(t)(anna.Get(plain.ID)); got.State != "new" {
		t.Fatalf("a page made a bug is in state %q, want new", got.State)
	}
	// To a type without a workflow the state goes.
	noErr(t, anna.CommitBody(task.ID, Doc{}))
	noErr(t, anna.Retype(task.ID, "page", nil))
	if got := mustItem(t)(anna.Get(task.ID)); got.State != "" || !got.StateSince.IsZero() || got.Type != "page" {
		t.Fatalf("as a page: %+v", got)
	}
}

func TestRetypeRefusals(t *testing.T) {
	s := retypeFixture(t)
	anna := s.As("anna")
	page := mustItem(t)(anna.Create(NewItem{Space: "PLAT", Type: "page", Title: "p"}))
	noErr(t, anna.CommitBody(page.ID, Doc{Blocks: []Block{{Kind: Paragraph, Text: "text"}}}))

	if err := anna.Retype(page.ID, "page", nil); !errors.Is(err, ErrValidation) {
		t.Errorf("to its own type: err = %v", err)
	}
	if err := anna.Retype(page.ID, "missing", nil); !errors.Is(err, ErrNotFound) {
		t.Errorf("to an unknown type: err = %v", err)
	}
	if err := anna.Retype(page.ID, "note", nil); !errors.Is(err, ErrValidation) {
		t.Errorf("a text into a type without one: err = %v", err)
	}
	for _, kept := range keptTypes {
		if _, ok := s.latest(kept); !ok {
			noErr(t, s.DefineType("admin", TypeDef{Name: kept, Body: true}))
		}
		if err := anna.Retype(page.ID, kept, nil); !errors.Is(err, ErrValidation) {
			t.Errorf("to %s: err = %v", kept, err)
		}
		special := mustItem(t)(s.Create("anna", NewItem{Space: "PLAT", Type: kept, Title: kept}))
		if err := anna.Retype(special.ID, "page", nil); !errors.Is(err, ErrValidation) {
			t.Errorf("from %s: err = %v", kept, err)
		}
	}
	// Rights: an outsider learns nothing, a viewer may not.
	if err := s.As("carl").Retype(page.ID, "decision", nil); !errors.Is(err, ErrNotFound) {
		t.Errorf("outsider: err = %v", err)
	}
	if err := s.As("ben").Retype(page.ID, "decision", nil); !errors.Is(err, ErrForbidden) {
		t.Errorf("viewer: err = %v", err)
	}
	if _, err := s.As("ben").PlanRetype(page.ID, "decision", nil); !errors.Is(err, ErrForbidden) {
		t.Errorf("viewer's plan: err = %v", err)
	}
	// A type of another room does not exist here.
	noErr(t, s.DefineType("admin", TypeDef{Name: "opsnote", Body: true, Space: "OPS"}))
	if err := anna.Retype(page.ID, "opsnote", nil); !errors.Is(err, ErrNotFound) {
		t.Errorf("a type of another room: err = %v", err)
	}
	// In the trash nothing changes.
	noErr(t, anna.Trash(page.ID))
	if err := anna.Retype(page.ID, "decision", nil); err == nil {
		t.Error("an item in the trash changed its type")
	}
}

// TestAFormerShopItemChangesItsType: the shop was removed
// (ADR-draft-the-shop-is-removed), and the catalogues and products an
// installation kept are items of ordinary types now; they change their type
// like any other, so they can be turned into pages.
func TestAFormerShopItemChangesItsType(t *testing.T) {
	s := retypeFixture(t)
	anna := s.As("anna")
	for _, name := range []string{"shop-catalogue", "shop-product"} {
		noErr(t, s.DefineType("admin", TypeDef{Name: name, Body: true, Fields: []FieldDef{{Name: "engine", Kind: KindText}}}))
		old := mustItem(t)(s.Create("anna", NewItem{Space: "PLAT", Type: name, Title: name, Properties: map[string]any{"engine": "atlas"}}))
		noErr(t, anna.CommitBody(old.ID, Doc{Blocks: []Block{{Kind: Paragraph, Text: "text"}}}))
		if err := anna.Retype(old.ID, "page", nil); err != nil {
			t.Fatalf("a former %s into a page: %v", name, err)
		}
		if got, err := anna.Get(old.ID); err != nil || got.Type != "page" || len(got.Body.Blocks) != 1 {
			t.Fatalf("the former %s = %+v, %v", name, got, err)
		}
	}
}

func TestRetypeAndItemFields(t *testing.T) {
	s := retypeFixture(t)
	noErr(t, s.DefineType("admin", TypeDef{Name: "story", Body: true, Fields: []FieldDef{
		{Name: "page", Kind: KindItem, Targets: []string{"page"}}, {Name: "any", Kind: KindItem}}}))
	noErr(t, s.DefineType("admin", TypeDef{Name: "epic", Body: true, Fields: []FieldDef{
		{Name: "page", Kind: KindItem, Targets: []string{"decision"}}, {Name: "any", Kind: KindItem}}}))
	anna := s.As("anna")
	page := mustItem(t)(anna.Create(NewItem{Space: "PLAT", Type: "page", Title: "p"}))
	story := mustItem(t)(anna.Create(NewItem{Space: "PLAT", Type: "story", Title: "s", Properties: Props{"page": page.ID, "any": page.ID}}))

	// The page is pointed at by a field that takes pages only.
	if err := anna.Retype(page.ID, "decision", Props{"deciders": "anna"}); !errors.Is(err, ErrReferenced) {
		t.Fatalf("a target leaving the types its referrer takes: err = %v", err)
	}
	// The story becomes an epic: the field that takes decisions drops the
	// page, the open one keeps it, and the derived relations follow.
	plan, err := anna.PlanRetype(story.ID, "epic", nil)
	noErr(t, err)
	if !slices.Equal(plan.Kept, []string{"any"}) || !slices.Equal(plan.Dropped, []string{"page"}) {
		t.Fatalf("plan = %+v", plan)
	}
	noErr(t, anna.Retype(story.ID, "epic", nil))
	rels := mustRels(t)(anna.Relations(story.ID, Outgoing))
	if len(rels) != 1 || rels[0].Type != "any" || rels[0].To != page.ID {
		t.Fatalf("relations after the change = %+v", rels)
	}
	// Nothing limits the page any more.
	noErr(t, anna.Retype(page.ID, "decision", Props{"deciders": "anna"}))
}
