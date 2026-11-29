package server

import (
	"net/http"
	"testing"
	"time"

	"github.com/dbuchs7/orbithek/internal/item"
)

// The trash keeps items for a period administrators set; a run removes
// what is overdue for good and leaves the rest
// (ADR-0270).
func TestTheTrashKeepsItemsForATime(t *testing.T) {
	w := newWorld(t)
	b := w.bert
	mk := func(title string) string {
		made := b.expect("POST", "/api/items", `{"space":"PLAT","type":"task","title":"`+title+`","properties":{"priority":"low"}}`, http.StatusCreated)
		return field(made, "item", "id").(string)
	}
	gone, kept := mk("gone"), mk("kept")
	b.expect("POST", "/api/items/"+gone+"/trash", "", http.StatusOK)

	// Everyone signed in reads the period; only administrators set it.
	got := b.expect("GET", "/api/trash/retention", "", http.StatusOK)
	if field(got, "settings", "automatic") != false || got["minDays"] != 7.0 {
		t.Fatalf("by default: %v", got)
	}
	b.expect("PUT", "/api/trash/retention", `{"automatic":true,"days":30}`, http.StatusForbidden)
	b.expect("GET", "/api/trash/retention/preview", "", http.StatusForbidden)
	b.expect("POST", "/api/trash/retention/run", "", http.StatusForbidden)
	w.admin.expect("POST", "/api/trash/retention/run", "", http.StatusConflict) // no period yet
	w.admin.expect("PUT", "/api/trash/retention", `{"automatic":true,"days":3}`, http.StatusBadRequest)
	w.admin.expect("PUT", "/api/trash/retention", `{"automatic":true,"days":30}`, http.StatusOK)

	pre := w.admin.expect("GET", "/api/trash/retention/preview", "", http.StatusOK)
	if pre["entries"] != 1.0 || pre["overdue"] != 0.0 || pre["days"] != 30.0 {
		t.Fatalf("preview: %v", pre)
	}
	w.admin.expect("GET", "/api/trash/retention/preview?days=1", "", http.StatusBadRequest)
	// Today nothing is overdue.
	if ran := w.admin.expect("POST", "/api/trash/retention/run", "", http.StatusOK); ran["entries"] != 0.0 {
		t.Fatalf("a run today removed %v", ran)
	}
	// Thirty-one days on, the trashed item goes for good; the live one stays.
	entries, items, err := EmptyTrash(w.db, item.TrashActor, time.Now().AddDate(0, 0, 31), false)
	if err != nil || entries != 1 || items != 1 {
		t.Fatalf("a run in 31 days: %d entries, %d items, %v", entries, items, err)
	}
	after := b.expect("GET", "/api/items/"+gone, "", http.StatusOK)
	if field(after, "item", "presence") != "purged" || field(after, "item", "title") != "" {
		t.Fatalf("the overdue item: %v", after)
	}
	if got := b.expect("GET", "/api/items/"+kept, "", http.StatusOK); field(got, "item", "presence") != "live" {
		t.Fatalf("the live item: %v", got)
	}
	// Without a period, a run removes nothing.
	b.expect("POST", "/api/items/"+kept+"/trash", "", http.StatusOK)
	w.admin.expect("PUT", "/api/trash/retention", `{"automatic":false,"days":0}`, http.StatusOK)
	if entries, _, err := EmptyTrash(w.db, item.TrashActor, time.Now().AddDate(1, 0, 0), false); err != nil || entries != 0 {
		t.Fatalf("without a period: %d entries, %v", entries, err)
	}
}

// A room's trash keeps its own time: its administrators set a period of
// its own or keep everything, whatever the site does, and its entries say
// when they go (ADR-0276).
func TestARoomsTrashKeepsItsOwnTime(t *testing.T) {
	w := newWorld(t)
	b := w.bert
	mk := func(title string) string {
		made := b.expect("POST", "/api/items", `{"space":"PLAT","type":"task","title":"`+title+`","properties":{"priority":"low"}}`, http.StatusCreated)
		id := field(made, "item", "id").(string)
		b.expect("POST", "/api/items/"+id+"/trash", "", http.StatusOK)
		return id
	}
	one := mk("one")
	path := "/api/spaces/PLAT/trash/retention"

	// By default the room follows the site, which keeps everything.
	got := b.expect("GET", path, "", http.StatusOK)
	if got["mode"] != "site" || got["effective"] != 0.0 || got["dueSoon"] != 0.0 {
		t.Fatalf("by default: %v", got)
	}
	list := b.expect("GET", "/api/spaces/PLAT/trash", "", http.StatusOK)
	if e := list["items"].([]any)[0].(map[string]any); e["until"] != nil || e["soon"] != nil {
		t.Fatalf("an entry without a period: %v", e)
	}
	// One who is not in the room finds none; one who is not its
	// administrator does not set it.
	w.carla.expect("GET", path, "", http.StatusNotFound)
	w.carla.expect("PUT", path, `{"mode":"keep"}`, http.StatusNotFound)
	if got["may"].(map[string]any)["set"] != false {
		t.Fatalf("may set: %v", got["may"])
	}
	b.expect("PUT", path, `{"mode":"keep"}`, http.StatusForbidden)
	a := w.admin
	a.expect("PUT", path, `{"mode":"days","days":3}`, http.StatusBadRequest)
	a.expect("PUT", path, `{"mode":"keep","days":30}`, http.StatusBadRequest)
	a.expect("PUT", path, `{"mode":"sometimes"}`, http.StatusBadRequest)

	// A period of its own, while the site has none.
	set := a.expect("PUT", path, `{"mode":"days","days":10}`, http.StatusOK)
	if set["mode"] != "days" || set["effective"] != 10.0 || set["warnDays"] != 5.0 || set["dueSoon"] != 0.0 {
		t.Fatalf("a period of its own: %v", set)
	}
	list = b.expect("GET", "/api/spaces/PLAT/trash", "", http.StatusOK)
	if e := list["items"].([]any)[0].(map[string]any); e["until"] == nil || e["soon"] != nil {
		t.Fatalf("an entry under a period: %v", e)
	}
	// Six days on it is due soon, eleven days on it is gone, by the
	// nightly run alone.
	if entries, _, err := EmptyTrash(w.db, item.TrashActor, time.Now().AddDate(0, 0, 6), false); err != nil || entries != 0 {
		t.Fatalf("after six days: %d, %v", entries, err)
	}
	if entries, _, err := EmptyTrash(w.db, item.TrashActor, time.Now().AddDate(0, 0, 11), false); err != nil || entries != 1 {
		t.Fatalf("after eleven days: %d, %v", entries, err)
	}
	if after := b.expect("GET", "/api/items/"+one, "", http.StatusOK); field(after, "item", "presence") != "purged" {
		t.Fatalf("the overdue item: %v", after)
	}

	// A room that keeps everything is left alone by the site's period.
	two := mk("two")
	a.expect("PUT", path, `{"mode":"keep"}`, http.StatusOK)
	a.expect("PUT", "/api/trash/retention", `{"automatic":true,"days":30}`, http.StatusOK)
	if pre := a.expect("GET", "/api/trash/retention/preview?days=7", "", http.StatusOK); pre["entries"] != 1.0 || pre["overdue"] != 0.0 {
		t.Fatalf("preview with a room that keeps: %v", pre)
	}
	if entries, _, err := EmptyTrash(w.db, item.TrashActor, time.Now().AddDate(1, 0, 0), true); err != nil || entries != 0 {
		t.Fatalf("a room that keeps: %d, %v", entries, err)
	}
	// Back with the site, its period counts.
	if set := a.expect("PUT", path, `{"mode":"site"}`, http.StatusOK); set["mode"] != "site" || set["effective"] != 30.0 || set["warnDays"] != 7.0 {
		t.Fatalf("as the site: %v", set)
	}
	if entries, _, err := EmptyTrash(w.db, item.TrashActor, time.Now().AddDate(0, 0, 31), false); err != nil || entries != 1 {
		t.Fatalf("as the site, after 31 days: %d, %v", entries, err)
	}
	if after := b.expect("GET", "/api/items/"+two, "", http.StatusOK); field(after, "item", "presence") != "purged" {
		t.Fatalf("the second item: %v", after)
	}
}

// An entry goes soon in the days of warning before its removal, not before.
func TestAnEntryGoesSoonInItsLastDays(t *testing.T) {
	at := time.Date(2026, 11, 1, 12, 0, 0, 0, time.UTC)
	for _, c := range []struct {
		days, after int
		soon        bool
	}{{30, 0, false}, {30, 22, false}, {30, 23, true}, {30, 29, true}, {30, 31, true}, {8, 3, false}, {8, 4, true}} {
		until, soon := trashUntil(at, c.days, at.AddDate(0, 0, c.after))
		if !until.Equal(at.AddDate(0, 0, c.days)) || soon != c.soon {
			t.Errorf("%d days, %d days on: until %v, soon %v", c.days, c.after, until, soon)
		}
	}
}
