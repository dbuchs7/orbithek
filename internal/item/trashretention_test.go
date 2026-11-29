package item

import (
	"slices"
	"testing"
	"time"
)

// The trash's retention period removes what was trashed long enough ago,
// with what was trashed with it, and nothing else
// (ADR-0270).
func TestEmptyTrashPurgesWhatIsOverdue(t *testing.T) {
	at := func(t time.Time) func(string) (time.Time, bool) {
		return func(string) (time.Time, bool) { return t, true }
	}
	s := setup(t)
	old := mustItem(t)(s.Create("anna", NewItem{Space: "PLAT", Type: "page", Title: "old"}))
	child := mustItem(t)(s.Create("anna", NewItem{Space: "PLAT", Type: "page", Title: "child", Parent: old.ID}))
	alone := mustItem(t)(s.Create("anna", NewItem{Space: "PLAT", Type: "page", Title: "trashed alone", Parent: old.ID}))
	fresh := mustItem(t)(s.Create("anna", NewItem{Space: "PLAT", Type: "page", Title: "fresh"}))
	live := mustItem(t)(s.Create("anna", NewItem{Space: "PLAT", Type: "page", Title: "live"}))
	noErr(t, s.Trash("anna", alone.ID))
	noErr(t, s.Trash("anna", old.ID))
	oldAt := s.Log()[len(s.Log())-1].At
	noErr(t, s.Trash("anna", fresh.ID))

	if got := s.Overdue(oldAt.Add(-time.Hour)); len(got) != 0 {
		t.Fatalf("before anything was trashed: %v", got)
	}
	if got := s.Overdue(oldAt); !slices.Equal(got, []ID{alone.ID, old.ID}) {
		t.Fatalf("overdue = %v, want the two roots trashed by then, oldest first", got)
	}
	roots, items, err := s.EmptyTrash(at(oldAt), 1)
	noErr(t, err)
	if roots != 1 || items != 1 {
		t.Fatalf("with a limit of one: %d roots, %d items", roots, items)
	}
	roots, items, err = s.EmptyTrash(at(oldAt), 10)
	noErr(t, err)
	if roots != 1 || items != 2 {
		t.Fatalf("the rest: %d roots, %d items", roots, items)
	}
	for _, c := range []struct {
		id   ID
		want Presence
	}{{old.ID, Purged}, {child.ID, Purged}, {alone.ID, Purged}, {fresh.ID, Trashed}, {live.ID, Live}} {
		if got := mustItem(t)(s.Get(c.id)).Presence; got != c.want {
			t.Errorf("%s is %s, want %s", c.id, got, c.want)
		}
	}
	last := s.Log()[len(s.Log())-1]
	if last.Kind != ItemPurged || last.Actor != TrashActor {
		t.Fatalf("the purge is recorded as %+v", last)
	}
	// A space in the trash keeps its items until it is decided upon.
	noErr(t, s.TrashSpace("root", "PLAT"))
	if got := s.Overdue(oldAt.Add(24 * time.Hour)); len(got) != 0 {
		t.Fatalf("items of a space in the trash are overdue: %v", got)
	}
}
