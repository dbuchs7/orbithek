package server

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/dbuchs7/orbithek/internal/audit"
	"github.com/dbuchs7/orbithek/internal/item"
)

// Two people write to each other outside every room; an administrator
// reads nothing, an inspector reads with a reason that the audit trail
// keeps, and the retention rule removes the day once it is past
// (ADR-0302).
func TestDirectMessagesThroughTheAPI(t *testing.T) {
	w := newWorld(t)
	carla := w.ids["carla"]
	// Everyone signed in finds the people to write to, without themselves.
	people := fmt.Sprint(w.vera.expect("GET", "/api/conversations/people?q=car", "", http.StatusOK)["users"])
	if !strings.Contains(people, "carla") || strings.Contains(people, "vera") {
		t.Fatalf("vera found %s", people)
	}
	if mine := fmt.Sprint(w.vera.expect("GET", "/api/conversations/people?q=ver", "", http.StatusOK)["users"]); strings.Contains(mine, "vera") {
		t.Fatalf("vera found herself: %s", mine)
	}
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

// Messages are changed and deleted by their authors only, reacted to by
// the participants, and each change reaches the other participant's
// open stream at once, naming the conversation and nothing else
// (ADR-0302).
func TestMessagesAreEditedReactedToAndDeliveredLive(t *testing.T) {
	w := newWorld(t)
	srv := httptest.NewServer(w.bert.h)
	// Closed after the streams, which the cleanups of openStreamAt close.
	t.Cleanup(srv.Close)
	id := field(w.bert.expect("POST", "/api/conversations", `{"people":["`+w.ids["carla"]+`"]}`, http.StatusOK), "conversation", "id").(string)
	carla := openStreamAt(t, srv, w.carla, "/api/conversations/live")
	vera := openStreamAt(t, srv, w.vera, "/api/conversations/live")

	msg := field(w.bert.expect("POST", "/api/conversations/"+id+"/messages", `{"text":"Um 9?"}`, http.StatusCreated), "message", "id").(string)
	if got := carla.next("changed"); got["conversation"] != id || len(got) != 1 {
		t.Fatalf("carla's stream %v", got)
	}
	base := "/api/conversations/" + id + "/messages/" + msg
	w.carla.expect("PUT", base, `{"text":"Um 10?"}`, http.StatusForbidden)
	w.carla.expect("DELETE", base, "", http.StatusForbidden)
	w.vera.expect("PUT", base, `{"text":"x"}`, http.StatusNotFound)
	edited := w.bert.expect("PUT", base, `{"text":"Um 10?"}`, http.StatusOK)
	if field(edited, "message", "text") != "Um 10?" || field(edited, "message", "edited") == nil {
		t.Fatalf("edited %v", edited)
	}
	carla.next("changed")

	w.carla.expect("PUT", base+"/reactions/"+url.PathEscape("🙈"), "", http.StatusBadRequest)
	reacted := w.carla.expect("PUT", base+"/reactions/"+url.PathEscape("👍"), "", http.StatusOK)
	if !strings.Contains(fmt.Sprint(field(reacted, "message", "reactions")), w.ids["carla"]) {
		t.Fatalf("reacted %v", reacted)
	}
	if got := w.bert.expect("GET", "/api/conversations/reactions", "", http.StatusOK)["reactions"].([]any); len(got) != len(item.Reactions) {
		t.Fatalf("reactions %v", got)
	}
	w.carla.expect("DELETE", base+"/reactions/"+url.PathEscape("👍"), "", http.StatusOK)
	names := w.bert.expect("GET", "/api/conversations/reactions", "", http.StatusOK)["names"].([]any)
	if len(names) != len(item.Reactions) {
		t.Fatalf("names %v", names)
	}
	for i, n := range names {
		reacted := w.carla.expect("PUT", base+"/reactions/"+n.(string), "", http.StatusOK)
		if got := fmt.Sprint(field(reacted, "message", "reactions")); !strings.Contains(got, item.Reactions[i]) {
			t.Fatalf("%s gave %v, want %s", n, got, item.Reactions[i])
		}
		w.carla.expect("DELETE", base+"/reactions/"+n.(string), "", http.StatusOK)
	}
	for _, r := range item.Reactions {
		w.carla.expect("PUT", base+"/reactions/"+url.PathEscape(r), "", http.StatusOK)
		w.carla.expect("DELETE", base+"/reactions/"+url.PathEscape(r), "", http.StatusOK)
	}
	w.bert.expect("DELETE", base, "", http.StatusNoContent)
	msgs := w.carla.expect("GET", "/api/conversations/"+id+"/messages", "", http.StatusOK)["messages"].([]any)
	if m := msgs[0].(map[string]any); m["deleted"] != true || m["text"] != "" {
		t.Fatalf("after deleting: %v", m)
	}
	// vera takes no part and is told nothing.
	select {
	case e := <-vera.events:
		t.Fatalf("vera is told %v", e)
	case <-time.After(200 * time.Millisecond):
	}
}

// A message waits unread in its conversation and in the bell until its
// reader opens the conversation; the reader marks it unread again, and
// the mark survives the request (ADR-0303).
func TestConversationsAreReadAndUnreadAndToldInTheBell(t *testing.T) {
	w := newWorld(t)
	opened := w.bert.expect("POST", "/api/conversations", `{"people":["`+w.ids["carla"]+`"]}`, http.StatusOK)
	id := field(opened, "conversation", "id").(string)
	// Nothing to mark unread yet, and marking read changes nothing.
	w.carla.expect("DELETE", "/api/conversations/"+id+"/read", "", http.StatusBadRequest)
	w.carla.expect("PUT", "/api/conversations/"+id+"/read", "", http.StatusOK)
	w.bert.expect("POST", "/api/conversations/"+id+"/messages", `{"text":"Hallo Carla"}`, http.StatusCreated)
	w.bert.expect("POST", "/api/conversations/"+id+"/messages", `{"text":"Kommst du?"}`, http.StatusCreated)

	unread := w.carla.expect("GET", "/api/conversations/unread", "", http.StatusOK)
	if unread["conversations"] != 1.0 || unread["messages"] != 2.0 {
		t.Fatalf("carla's unread %v", unread)
	}
	if n := field(w.carla.expect("GET", "/api/conversations/"+id, "", http.StatusOK), "conversation", "unread"); n != 2.0 {
		t.Errorf("the conversation has %v unread, want 2", n)
	}
	if list := w.carla.expect("GET", "/api/conversations", "", http.StatusOK)["conversations"].([]any); list[0].(map[string]any)["unread"] != 2.0 {
		t.Errorf("the list says %v", list)
	}
	if mine := w.bert.expect("GET", "/api/conversations/unread", "", http.StatusOK); mine["messages"] != 0.0 {
		t.Errorf("bert's own messages are unread to him: %v", mine)
	}
	// The bell tells both messages, leading to the conversation.
	bell := w.carla.expect("GET", "/api/notifications", "", http.StatusOK)
	notes := bell["notifications"].([]any)
	if bell["unread"] != 2.0 || len(notes) != 2 {
		t.Fatalf("carla's bell %v", bell)
	}
	for _, n := range notes {
		c, _ := n.(map[string]any)["conversation"].(map[string]any)
		if c["id"] != id || fmt.Sprint(c["people"]) != "[bert]" || n.(map[string]any)["unread"] != true {
			t.Errorf("notification %v, want an unread message of %s with bert", n, id)
		}
	}

	// Read: nothing unread, in the conversation or in the bell.
	if got := w.carla.expect("PUT", "/api/conversations/"+id+"/read", "", http.StatusOK); got["unread"] != 0.0 {
		t.Fatalf("after reading %v", got)
	}
	if bell := w.carla.expect("GET", "/api/notifications", "", http.StatusOK); bell["unread"] != 0.0 {
		t.Errorf("the bell after reading %v", bell)
	}
	if only := w.carla.expect("GET", "/api/notifications?unread=1", "", http.StatusOK)["notifications"].([]any); len(only) != 0 {
		t.Errorf("unread notifications after reading %v", only)
	}
	// Unread again: the newest message counts, in the bell too.
	if got := w.carla.expect("DELETE", "/api/conversations/"+id+"/read", "", http.StatusOK); got["unread"] != 1.0 {
		t.Fatalf("after marking unread %v", got)
	}
	if bell := w.carla.expect("GET", "/api/notifications", "", http.StatusOK); bell["unread"] != 1.0 {
		t.Errorf("the bell after marking unread %v", bell)
	}
	// bert wrote alone: marked unread, his conversation is kept unread by
	// hand, without an unread message and without a bell, until he reads it.
	if got := w.bert.expect("DELETE", "/api/conversations/"+id+"/read", "", http.StatusOK); got["unread"] != 0.0 || got["markedUnread"] != true {
		t.Fatalf("bert after marking unread %v", got)
	}
	if mine := w.bert.expect("GET", "/api/conversations/unread", "", http.StatusOK); mine["conversations"] != 1.0 || mine["messages"] != 0.0 {
		t.Errorf("bert's unread after marking unread %v", mine)
	}
	if list := w.bert.expect("GET", "/api/conversations", "", http.StatusOK)["conversations"].([]any); list[0].(map[string]any)["markedUnread"] != true {
		t.Errorf("bert's list says %v", list)
	}
	if bell := w.bert.expect("GET", "/api/notifications", "", http.StatusOK); bell["unread"] != 0.0 {
		t.Errorf("bert's bell after marking unread %v", bell)
	}
	if got := w.bert.expect("PUT", "/api/conversations/"+id+"/read", "", http.StatusOK); got["markedUnread"] != nil {
		t.Errorf("bert after reading %v", got)
	}
	if mine := w.bert.expect("GET", "/api/conversations/unread", "", http.StatusOK); mine["conversations"] != 0.0 {
		t.Errorf("bert's unread after reading %v", mine)
	}
	// Nobody else marks it.
	for _, c := range []*client{w.admin, w.vera} {
		c.expect("PUT", "/api/conversations/"+id+"/read", "", http.StatusNotFound)
		c.expect("DELETE", "/api/conversations/"+id+"/read", "", http.StatusNotFound)
	}
}

// The watches that bring a conversation's messages to the bell are not
// listed among what one watches (ADR-0303).
func TestConversationWatchesAreNotListed(t *testing.T) {
	w := newWorld(t)
	opened := w.bert.expect("POST", "/api/conversations", `{"people":["`+w.ids["carla"]+`"]}`, http.StatusOK)
	id := field(opened, "conversation", "id").(string)
	w.bert.expect("POST", "/api/conversations/"+id+"/messages", `{"text":"Hallo"}`, http.StatusCreated)
	if watches := w.carla.expect("GET", "/api/me/watches", "", http.StatusOK)["watches"].([]any); len(watches) != 0 {
		t.Errorf("carla's watches list the conversation: %v", watches)
	}
}

// The search finds messages for the people of their conversation and
// names the conversation, the others in it and the day, so a hit leads
// into the conversation instead of to an item of the hidden room; for
// everyone else, administrators included, there is no hit
// (ADR-0305).
func TestMessagesAreFoundBySearch(t *testing.T) {
	w := newWorld(t)
	opened := w.bert.expect("POST", "/api/conversations", `{"people":["`+w.ids["carla"]+`"]}`, http.StatusOK)
	id := field(opened, "conversation", "id").(string)
	said := w.bert.expect("POST", "/api/conversations/"+id+"/messages", `{"text":"Das Budget für Zürich steht"}`, http.StatusCreated)
	msg := field(said, "message", "id").(string)

	hits := w.carla.expect("GET", "/api/search?q=zurich+budget", "", http.StatusOK)["hits"].([]any)
	if len(hits) != 1 {
		t.Fatalf("carla found %v", hits)
	}
	hit := hits[0].(map[string]any)
	if hit["comment"] != msg || !strings.Contains(fmt.Sprint(hit["snippet"]), "Budget") {
		t.Errorf("the hit names the message %v with %q", hit["comment"], hit["snippet"])
	}
	conv, _ := hit["conversation"].(map[string]any)
	today := time.Now().UTC().Format(time.DateOnly)
	if conv == nil || conv["id"] != id || fmt.Sprint(conv["people"]) != "[bert]" || conv["day"] != today {
		t.Errorf("the hit names the conversation %v, want %s with bert on %s", conv, id, today)
	}
	// A hit of a room says no conversation.
	w.admin.expect("POST", "/api/items", `{"space":"PLAT","type":"task","title":"Budget Zürich","properties":{"priority":"low"}}`, http.StatusCreated)
	for _, x := range w.admin.expect("GET", "/api/search?q=zurich+budget", "", http.StatusOK)["hits"].([]any) {
		if c, ok := x.(map[string]any)["conversation"]; ok || x.(map[string]any)["item"].(map[string]any)["space"] != "PLAT" {
			t.Errorf("the administrator's hit %v names a conversation %v", x, c)
		}
	}
	for name, c := range map[string]*client{"admin": w.admin, "vera": w.vera} {
		for _, x := range c.expect("GET", "/api/search?q=zurich+budget", "", http.StatusOK)["hits"].([]any) {
			if x.(map[string]any)["comment"] == msg {
				t.Errorf("%s found the message: %v", name, x)
			}
		}
	}
}
