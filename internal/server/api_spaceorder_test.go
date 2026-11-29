package server

import (
	"net/http"
	"slices"
	"testing"
)

// A person puts their spaces in an order of their own: the list of
// spaces comes in it for them alone, spaces the order does not name
// follow, and a space one holds no role in is neither kept nor told of
// (ADR-draft-a-person-orders-their-rooms).
func TestAPersonOrdersTheirSpaces(t *testing.T) {
	w := newWorld(t)
	for _, key := range []string{"OPS", "HR", "SECRET"} {
		w.admin.expect("POST", "/api/spaces", `{"key":"`+key+`","name":"`+key+` room"}`, http.StatusCreated)
	}
	for _, key := range []string{"OPS", "HR"} {
		w.admin.expect("PUT", "/api/spaces/"+key+"/roles/"+w.ids["bert"], `{"role":"viewer"}`, http.StatusNoContent)
		w.admin.expect("PUT", "/api/spaces/"+key+"/roles/"+w.ids["vera"], `{"role":"viewer"}`, http.StatusNoContent)
	}
	keys := func(c *client) []string {
		var out []string
		for _, s := range c.expect("GET", "/api/spaces", "", http.StatusOK)["spaces"].([]any) {
			out = append(out, s.(map[string]any)["key"].(string))
		}
		return out
	}
	before := keys(w.bert)
	if len(before) != 3 {
		t.Fatalf("bert's spaces %v", before)
	}

	w.bert.expect("PUT", "/api/me/spaces/order", `{"spaces":["OPS","SECRET","PLAT"]}`, http.StatusNoContent)
	if got := keys(w.bert); !slices.Equal(got, []string{"OPS", "PLAT", "HR"}) {
		t.Fatalf("bert's order %v", got)
	}
	if got := keys(w.vera); !slices.Equal(got, before) {
		t.Fatalf("vera's spaces follow bert's order: %v", got)
	}
	// A space that comes later joins after those the order names.
	w.admin.expect("POST", "/api/spaces", `{"key":"NEW","name":"New room"}`, http.StatusCreated)
	w.admin.expect("PUT", "/api/spaces/NEW/roles/"+w.ids["bert"], `{"role":"viewer"}`, http.StatusNoContent)
	if got := keys(w.bert); !slices.Equal(got[:2], []string{"OPS", "PLAT"}) || len(got) != 4 {
		t.Fatalf("with a new space: %v", got)
	}

	w.bert.expect("PUT", "/api/me/spaces/order", `{"spaces":["OPS","OPS"]}`, http.StatusBadRequest)
	w.bert.expect("PUT", "/api/me/spaces/order", `{"spaces":`, http.StatusBadRequest)
	w.bert.expect("PUT", "/api/me/spaces/order", `{"spaces":[]}`, http.StatusNoContent)
	if got := keys(w.bert); slices.Equal(got[:2], []string{"OPS", "PLAT"}) {
		t.Fatalf("after clearing: %v", got)
	}
}
