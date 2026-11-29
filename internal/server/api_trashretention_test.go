package server

import (
	"net/http"
	"testing"
	"time"

	"github.com/dbuchs7/orbithek/internal/item"
)

// The trash keeps items for a period administrators set; a run removes
// what is overdue for good and leaves the rest
// (ADR-draft-the-trash-keeps-items-for-a-time).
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
	entries, items, err := EmptyTrash(w.db, item.TrashActor, time.Now().AddDate(0, 0, 31))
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
	if entries, _, err := EmptyTrash(w.db, item.TrashActor, time.Now().AddDate(1, 0, 0)); err != nil || entries != 0 {
		t.Fatalf("without a period: %d entries, %v", entries, err)
	}
}
