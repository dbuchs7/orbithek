package server

import (
	"net/http"
	"testing"
)

// An item changes its type through the API: the plan tells what it does,
// the change keeps what the new type takes, and the history names both
// types (ADR-0267).
func TestAnItemChangesItsTypeThroughTheAPI(t *testing.T) {
	w := newWorld(t)
	b := w.bert
	w.admin.expect("POST", "/api/types", `{"name":"bug","body":true,"fields":[
		{"name":"priority","kind":"enum","values":["low","urgent"]},
		{"name":"severity","kind":"enum","required":true,"values":["minor","major"]},
		{"name":"found","kind":"date"}],
		"workflow":{"initial":"new","states":["new","done"],"transitions":[{"name":"fix","from":["new"],"to":"done"}]}}`, http.StatusCreated)

	created := b.expect("POST", "/api/items", `{"space":"PLAT","type":"task","title":"Crash on save",
		"properties":{"priority":"low","estimate":3}}`, http.StatusCreated)
	id := field(created, "item", "id").(string)
	// The bug's workflow has no "open": the change is refused until the
	// task is in a state both have (ADR-draft-a-change-of-type-keeps-the-state).
	if early := b.expect("POST", "/api/items/"+id+"/type/plan", `{"type":"bug"}`, http.StatusOK); early["stateMissing"] != "open" {
		t.Fatalf("plan in a state the new type lacks: %v", early)
	}
	b.expect("PUT", "/api/items/"+id+"/type", `{"type":"bug","properties":{"severity":"major"}}`, http.StatusBadRequest)
	b.expect("POST", "/api/items/"+id+"/transitions", `{"name":"finish"}`, http.StatusOK)

	plan := b.expect("POST", "/api/items/PLAT-1/type/plan", `{"type":"bug"}`, http.StatusOK)
	if got := plan["kept"].([]any); len(got) != 1 || got[0] != "priority" {
		t.Fatalf("kept = %v", plan["kept"])
	}
	if got := plan["dropped"].([]any); len(got) != 1 || got[0] != "estimate" {
		t.Fatalf("dropped = %v", plan["dropped"])
	}
	if got := plan["missing"].([]any); len(got) != 1 || got[0] != "severity" {
		t.Fatalf("missing = %v", plan["missing"])
	}
	if plan["state"] != "done" || plan["stateKept"] != true {
		t.Fatalf("state = %v kept %v", plan["state"], plan["stateKept"])
	}
	// The plan changed nothing.
	if got := b.expect("GET", "/api/items/"+id, "", http.StatusOK); field(got, "item", "type") != "task" {
		t.Fatalf("the plan changed the item: %v", got)
	}

	b.expect("PUT", "/api/items/"+id+"/type", `{"type":"bug"}`, http.StatusBadRequest)
	b.expect("PUT", "/api/items/"+id+"/type", `{"type":"bug","properties":{"severity":"huge"}}`, http.StatusBadRequest)
	b.expect("PUT", "/api/items/"+id+"/type", `{"type":"nothing"}`, http.StatusNotFound)
	w.vera.expect("PUT", "/api/items/"+id+"/type", `{"type":"bug","properties":{"severity":"major"}}`, http.StatusForbidden)
	w.carla.expect("PUT", "/api/items/"+id+"/type", `{"type":"bug","properties":{"severity":"major"}}`, http.StatusNotFound)
	w.carla.expect("POST", "/api/items/"+id+"/type/plan", `{"type":"bug"}`, http.StatusNotFound)

	changed := b.expect("PUT", "/api/items/"+id+"/type", `{"type":"bug","properties":{"severity":"major","found":"2026-11-30"}}`, http.StatusOK)
	props := field(changed, "item", "properties").(map[string]any)
	if field(changed, "item", "type") != "bug" || field(changed, "item", "state") != "done" || field(changed, "item", "key") != "PLAT-1" ||
		props["priority"] != "low" || props["severity"] != "major" || props["found"] != "2026-11-30T00:00:00Z" || props["estimate"] != nil {
		t.Fatalf("after the change: %v", changed)
	}

	hist := b.expect("GET", "/api/items/"+id+"/history", "", http.StatusOK)["events"].([]any)
	last := hist[len(hist)-1].(map[string]any)
	if last["kind"] != "ItemRetyped" || last["fromType"] != "task" || last["type"] != "bug" || last["to"] != "done" {
		t.Fatalf("history entry: %v", last)
	}
}
