package server

import (
	"net/http"
	"strings"
	"testing"

	"github.com/dbuchs7/orbithek/internal/item"
)

// wikiSystem is the system the import names a wiki page's origin by.
const wikiSystem = "confluence" // ADR-0023

// An old link of a wiki site names a page by its ID on that site. The routes of
// ADR-draft-links-of-a-source-system-lead-to-its-imported-items lead it to
// the imported item, as the caller reads it (D10).
func TestAnOldLinkLeadsToTheImportedItem(t *testing.T) {
	w := newWorld(t)
	var it item.Item
	if err := w.db.Write(func(s *item.Store) error {
		var err error
		it, _, err = s.Upsert("import", item.Upsert{
			Origin: item.Origin{System: wikiSystem, Instance: "wiki.example.com", ExternalID: "123456", Version: "1", Raw: "<p/>"},
			Space:  "PLAT", Type: "task", Title: "Runbook", Properties: item.Props{"priority": "low"}})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	api := "/api/origins/" + wikiSystem + "/wiki.example.com/"

	got := w.vera.expect("GET", api+"123456", "", http.StatusOK)
	if got["id"] != string(it.ID) || got["key"] != it.Key || got["title"] != "Runbook" || got["space"] != "PLAT" {
		t.Fatalf("a reader of PLAT gets %v", got)
	}

	// An unreadable item and an origin nobody imported read alike.
	unreadable := w.carla.do("GET", api+"123456", "")
	unknown := w.carla.do("GET", api+"999999", "")
	if unreadable.Code != http.StatusNotFound || unknown.Code != http.StatusNotFound || unreadable.Body.String() != unknown.Body.String() {
		t.Fatalf("unreadable %d %s, unknown %d %s", unreadable.Code, unreadable.Body, unknown.Code, unknown.Body)
	}
	if strings.Contains(unreadable.Body.String(), it.Key) || strings.Contains(unreadable.Body.String(), "Runbook") {
		t.Fatalf("the refusal names the item: %s", unreadable.Body)
	}
	if rec := w.vera.do("GET", api+strings.Repeat("9", 300), ""); rec.Code != http.StatusNotFound {
		t.Fatalf("an over-long ID: %d", rec.Code)
	}
	anonymous := &client{t: t, h: w.admin.h}
	if rec := anonymous.do("GET", api+"123456", ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("the lookup without a session: %d", rec.Code)
	}

	// The redirect: straight to the item for a reader…
	rec := w.vera.do("GET", "/go/"+wikiSystem+"/wiki.example.com/123456", "")
	if rec.Code != http.StatusFound || rec.Header().Get("Location") != "/#/item/"+it.Key || rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("reader: %d %v", rec.Code, rec.Header())
	}
	// …and to the page that signs in and resolves it for everyone else, in
	// one answer whether the item is there or not.
	want := "/#/origin?id=123456&instance=wiki.example.com&system=" + wikiSystem
	for name, c := range map[string]*client{"anonymous": anonymous, "carla": w.carla} {
		rec := c.do("GET", "/go/"+wikiSystem+"/wiki.example.com/123456", "")
		if rec.Code != http.StatusFound || rec.Header().Get("Location") != want {
			t.Fatalf("%s: %d %q", name, rec.Code, rec.Header().Get("Location"))
		}
	}
	rec = anonymous.do("GET", "/go/"+wikiSystem+"/wiki.example.com/999999", "")
	if rec.Header().Get("Location") != strings.Replace(want, "123456", "999999", 1) {
		t.Fatalf("an unknown origin: %q", rec.Header().Get("Location"))
	}
}
