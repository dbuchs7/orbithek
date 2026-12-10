package server

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/dbuchs7/orbithek/internal/audit"
)

// Two people write to each other outside every room; an administrator
// reads nothing, an inspector reads with a reason that the audit trail
// keeps, and the retention rule removes the day once it is past
// (ADR-draft-direct-messages).
func TestDirectMessagesThroughTheAPI(t *testing.T) {
	w := newWorld(t)
	carla := w.ids["carla"]
	w.bert.expect("POST", "/api/conversations", `{"people":["nobody"]}`, http.StatusBadRequest)
	w.bert.expect("POST", "/api/conversations", `{"people":[]}`, http.StatusBadRequest)
	opened := w.bert.expect("POST", "/api/conversations", `{"people":["`+carla+`"]}`, http.StatusOK)
	if opened["created"] != true {
		t.Fatalf("opened %v", opened)
	}
	id := field(opened, "conversation", "id").(string)
	again := w.carla.expect("POST", "/api/conversations", `{"people":["`+w.ids["bert"]+`"]}`, http.StatusOK)
	if again["created"] != false || field(again, "conversation", "id") != id {
		t.Fatalf("carla opened %v", again)
	}
	w.bert.expect("POST", "/api/conversations/"+id+"/messages", `{"text":"Hallo Carla"}`, http.StatusCreated)
	w.carla.expect("POST", "/api/conversations/"+id+"/messages", `{"text":"Hallo Bert"}`, http.StatusCreated)
	w.carla.expect("POST", "/api/conversations/"+id+"/messages", `{"text":"  "}`, http.StatusBadRequest)

	msgs := w.carla.expect("GET", "/api/conversations/"+id+"/messages", "", http.StatusOK)["messages"].([]any)
	if len(msgs) != 2 || msgs[0].(map[string]any)["text"] != "Hallo Carla" {
		t.Fatalf("messages %v", msgs)
	}
	list := w.bert.expect("GET", "/api/conversations", "", http.StatusOK)["conversations"].([]any)
	if len(list) != 1 || !strings.Contains(fmt.Sprint(list[0]), "carla") {
		t.Fatalf("bert's conversations %v", list)
	}
	// Nobody else reads it, administrators included, and the room is in
	// nobody's list of rooms.
	for name, c := range map[string]*client{"admin": w.admin, "vera": w.vera} {
		c.expect("GET", "/api/conversations/"+id, "", http.StatusNotFound)
		c.expect("GET", "/api/conversations/"+id+"/messages", "", http.StatusNotFound)
		c.expect("POST", "/api/conversations/"+id+"/messages", `{"text":"x"}`, http.StatusNotFound)
		c.expect("GET", "/api/items/"+id, "", http.StatusNotFound)
		if spaces := fmt.Sprint(c.expect("GET", "/api/spaces", "", http.StatusOK)); strings.Contains(spaces, `"DM"`) || strings.Contains(spaces, "Direct messages") {
			t.Errorf("%s lists the room of direct messages: %s", name, spaces)
		}
	}
	w.admin.expect("POST", "/api/conversations/"+id+"/inspection", `{"reason":"curious"}`, http.StatusForbidden)

	// An inspector reads with a reason, which the audit trail keeps.
	w.admin.expect("PUT", "/api/system-roles/inspection/"+w.ids["vera"], "", http.StatusNoContent)
	if me := w.vera.expect("GET", "/api/me", "", http.StatusOK); me["inspection"] != true {
		t.Fatalf("me %v", me)
	}
	w.vera.expect("POST", "/api/conversations/"+id+"/inspection", `{"reason":""}`, http.StatusBadRequest)
	found := w.vera.expect("POST", "/api/conversations/search", `{"person":"`+carla+`","reason":"Case 9"}`, http.StatusOK)["conversations"].([]any)
	if len(found) != 1 {
		t.Fatalf("found %v", found)
	}
	got := w.vera.expect("POST", "/api/conversations/"+id+"/inspection", `{"reason":"Case 9"}`, http.StatusOK)
	if !strings.Contains(fmt.Sprint(got["days"]), "Hallo Bert") {
		t.Fatalf("inspected %v", got)
	}
	w.vera.expect("GET", "/api/conversations/"+id, "", http.StatusNotFound)
	inspected := false
	for _, e := range w.db.Audit.List(0, 1000) {
		if e.Event == audit.ConversationInspected && e.Subject == id && e.Detail["reason"] == "Case 9" && e.Actor == w.ids["vera"] {
			inspected = true
		}
	}
	if !inspected {
		t.Error("the audit trail does not keep the inspection")
	}

	// The retention rule: everyone reads it, administrators set it.
	w.bert.expect("PUT", "/api/conversations/retention", `{"days":30}`, http.StatusForbidden)
	w.admin.expect("PUT", "/api/conversations/retention", `{"days":3}`, http.StatusBadRequest)
	w.admin.expect("POST", "/api/conversations/retention/run", "", http.StatusConflict)
	w.admin.expect("PUT", "/api/conversations/retention", `{"days":30,"orphanDays":0}`, http.StatusOK)
	if got := w.bert.expect("GET", "/api/conversations/retention", "", http.StatusOK); field(got, "settings", "days") != float64(30) {
		t.Fatalf("retention %v", got)
	}
	if got := w.admin.expect("GET", "/api/conversations/retention/preview", "", http.StatusOK); got["days"] != float64(0) {
		t.Fatalf("today's messages expire: %v", got)
	}
	// A held conversation stays; released, its day goes once past.
	w.vera.expect("PUT", "/api/conversations/"+id+"/hold", `{"reason":"Case 9"}`, http.StatusNoContent)
	later := time.Now().AddDate(0, 0, 40)
	if days, convs, err := ExpireConversations(w.db, "conversations", later); err != nil || days+convs != 0 {
		t.Fatalf("held: removed %d days, %d conversations, %v", days, convs, err)
	}
	w.vera.expect("DELETE", "/api/conversations/"+id+"/hold", "", http.StatusNoContent)
	if days, _, err := ExpireConversations(w.db, "conversations", later); err != nil || days != 1 {
		t.Fatalf("released: removed %d days, %v", days, err)
	}
	if msgs := w.carla.expect("GET", "/api/conversations/"+id+"/messages", "", http.StatusOK)["messages"].([]any); len(msgs) != 0 {
		t.Fatalf("after the retention: %v", msgs)
	}
}
