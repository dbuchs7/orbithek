package server

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/dbuchs7/orbithek/internal/auth"
	"github.com/dbuchs7/orbithek/internal/budget"
)

// A person without a role asks for a room; an administrator approves it,
// and the room is theirs at once (ADR-0286).
func TestRequestsForARoomThroughTheAPI(t *testing.T) {
	w := newWorld(t)
	ask := `{"key":"DOCS","name":"Documentation","purpose":"Handbooks of the team"}`
	// Closed by default.
	if me := w.carla.expect("GET", "/api/me", "", http.StatusOK); me["spaceRequestsOpen"] != false {
		t.Fatalf("me %v", me)
	}
	w.carla.expect("POST", "/api/space-requests", ask, http.StatusForbidden)
	w.bert.expect("PUT", "/api/settings/access", `{"spaceRequests":true}`, http.StatusForbidden)
	w.admin.expect("PUT", "/api/settings/access", `{"accountRequests":true}`, http.StatusOK)
	// A field left out keeps its value.
	if got := w.admin.expect("PUT", "/api/settings/access", `{"spaceRequests":true}`, http.StatusOK); got["accountRequests"] != true || got["spaceRequests"] != true {
		t.Fatalf("access %v", got)
	}
	if me := w.carla.expect("GET", "/api/me", "", http.StatusOK); me["spaceRequestsOpen"] != true {
		t.Fatalf("me %v", me)
	}

	w.carla.expect("POST", "/api/space-requests", `{"key":"docs","name":"Documentation","purpose":"Handbooks"}`, http.StatusBadRequest)
	rq := w.carla.expect("POST", "/api/space-requests", ask, http.StatusCreated)["request"].(map[string]any)
	if rq["state"] != "waiting" || rq["key"] != "DOCS" || rq["username"] != "carla" {
		t.Fatalf("request %v", rq)
	}
	id := rq["id"].(string)
	// A taken key is not refused: the request tells nothing of rooms the
	// requester cannot see.
	plat := w.carla.expect("POST", "/api/space-requests", `{"key":"PLAT","name":"Platform","purpose":"Ours"}`, http.StatusCreated)["request"].(map[string]any)

	// The administrators are told of each new request, naming the
	// requester.
	adminNotes := w.admin.expect("GET", "/api/notifications?kind=changes", "", http.StatusOK)["notifications"].([]any)
	if len(adminNotes) != 2 || adminNotes[1].(map[string]any)["kind"] != "SpaceRequested" || adminNotes[1].(map[string]any)["space"] != "DOCS" ||
		adminNotes[1].(map[string]any)["actor"] != w.ids["carla"] {
		t.Fatalf("admin's notifications %v", adminNotes)
	}
	if notes := w.bert.expect("GET", "/api/notifications", "", http.StatusOK)["notifications"].([]any); len(notes) != 0 {
		t.Fatalf("bert is told %v", notes)
	}
	if me := w.admin.expect("GET", "/api/me", "", http.StatusOK); me["spaceRequests"] != float64(2) {
		t.Fatalf("an administrator sees the waiting requests: %v", me["spaceRequests"])
	}
	if me := w.bert.expect("GET", "/api/me", "", http.StatusOK); me["spaceRequests"] != float64(0) {
		t.Fatalf("others do not: %v", me["spaceRequests"])
	}
	if list := w.bert.expect("GET", "/api/space-requests", "", http.StatusOK)["requests"].([]any); len(list) != 0 {
		t.Fatalf("bert sees %v", list)
	}
	waiting := w.admin.expect("GET", "/api/space-requests", "", http.StatusOK)["requests"].([]any)
	if len(waiting) != 2 || waiting[0].(map[string]any)["id"] != id || waiting[0].(map[string]any)["purpose"] != "Handbooks of the team" {
		t.Fatalf("waiting %v", waiting)
	}

	w.bert.expect("POST", "/api/space-requests/"+id+"/approve", `{}`, http.StatusForbidden)
	w.bert.expect("DELETE", "/api/space-requests/"+id, "", http.StatusNotFound)
	w.admin.expect("POST", "/api/space-requests/"+id+"/approve", `{"role":"owner"}`, http.StatusBadRequest)
	approved := w.admin.expect("POST", "/api/space-requests/"+id+"/approve", `{"name":"Docs"}`, http.StatusOK)["request"].(map[string]any)
	if approved["state"] != "approved" || approved["space"] != "DOCS" || approved["spaceName"] != "Docs" || approved["role"] != "space-admin" {
		t.Fatalf("approved %v", approved)
	}
	w.admin.expect("POST", "/api/space-requests/"+id+"/approve", `{}`, http.StatusBadRequest)
	// The requester is the room's administrator at once.
	spaces := w.carla.expect("GET", "/api/spaces", "", http.StatusOK)["spaces"].([]any)
	if len(spaces) != 1 || spaces[0].(map[string]any)["key"] != "DOCS" {
		t.Fatalf("carla's spaces %v", spaces)
	}
	w.carla.expect("PUT", "/api/spaces/DOCS/roles/"+w.ids["bert"], `{"role":"editor"}`, http.StatusNoContent)

	// The proposed key is taken: the administrator gives another, or
	// rejects with a reason.
	platID := plat["id"].(string)
	w.admin.expect("POST", "/api/space-requests/"+platID+"/approve", `{}`, http.StatusBadRequest)
	rejected := w.admin.expect("POST", "/api/space-requests/"+platID+"/reject", `{"reason":"Use the room DOCS"}`, http.StatusOK)["request"].(map[string]any)
	if rejected["state"] != "rejected" || rejected["reason"] != "Use the room DOCS" {
		t.Fatalf("rejected %v", rejected)
	}

	// The requester sees their own, the newest first, with what became of
	// them, but not who decided.
	own := w.carla.expect("GET", "/api/space-requests", "", http.StatusOK)["requests"].([]any)
	if len(own) != 2 || own[0].(map[string]any)["state"] != "rejected" || own[1].(map[string]any)["state"] != "approved" || own[0].(map[string]any)["decidedBy"] != nil {
		t.Fatalf("own %v", own)
	}

	// The requester is told of both decisions in their notifications,
	// without the name of who decided.
	notes := w.carla.expect("GET", "/api/notifications", "", http.StatusOK)
	list := notes["notifications"].([]any)
	if len(list) != 2 || notes["unread"] != float64(2) {
		t.Fatalf("carla's notifications %v", notes)
	}
	if n := list[0].(map[string]any); n["kind"] != "SpaceRequestRejected" || n["space"] != "PLAT" || n["actor"] != "" {
		t.Errorf("rejection told as %v", n)
	}
	if n := list[1].(map[string]any); n["kind"] != "SpaceRequestApproved" || n["space"] != "DOCS" || n["title"] != "Docs" {
		t.Errorf("approval told as %v", n)
	}
	if got := w.carla.expect("GET", "/api/notifications?kind=changes", "", http.StatusOK)["notifications"].([]any); len(got) != 2 {
		t.Errorf("the decisions are changes: %v", got)
	}

	// Withdrawing a waiting request.
	tmp := w.carla.expect("POST", "/api/space-requests", `{"key":"TMP","name":"Temporary","purpose":"A week"}`, http.StatusCreated)["request"].(map[string]any)
	w.carla.expect("DELETE", "/api/space-requests/"+tmp["id"].(string), "", http.StatusNoContent)
	w.carla.expect("DELETE", "/api/space-requests/"+tmp["id"].(string), "", http.StatusBadRequest)

	trail := strings.Join(eventsOf(w.admin.expect("GET", "/api/audit", "", http.StatusOK)), ",")
	for _, e := range []string{"space.request", "space.approve", "space.reject", "space.withdraw", "role.grant"} {
		if !strings.Contains(trail, e) {
			t.Errorf("audit trail lacks %s: %s", e, trail)
		}
	}
}

func TestRequestsForARoomBeyondTheBudgets(t *testing.T) {
	small := budget.Default()
	small.SpaceRequestsPerAccount, small.SpaceRequests = 1, 2
	budget.Set(small)
	t.Cleanup(func() { budget.Set(budget.Default()) })
	w := newWorld(t)
	w.admin.expect("PUT", "/api/settings/access", `{"spaceRequests":true}`, http.StatusOK)
	w.carla.expect("POST", "/api/space-requests", `{"key":"A","name":"A","purpose":"a"}`, http.StatusCreated)
	w.carla.expect("POST", "/api/space-requests", `{"key":"B","name":"B","purpose":"b"}`, http.StatusTooManyRequests)
	w.bert.expect("POST", "/api/space-requests", `{"key":"C","name":"C","purpose":"c"}`, http.StatusCreated)
	w.vera.expect("POST", "/api/space-requests", `{"key":"D","name":"D","purpose":"d"}`, http.StatusServiceUnavailable)
}

// Deleting an account withdraws its waiting requests.
func TestDeletingAnAccountWithdrawsItsRequestsForARoom(t *testing.T) {
	w := newWorld(t)
	w.admin.expect("PUT", "/api/settings/access", `{"spaceRequests":true}`, http.StatusOK)
	w.carla.expect("POST", "/api/space-requests", `{"key":"DOCS","name":"Documentation","purpose":"Handbooks"}`, http.StatusCreated)
	w.admin.expect("DELETE", "/api/users/"+w.ids["carla"], "", http.StatusNoContent)
	if list := w.admin.expect("GET", "/api/space-requests", "", http.StatusOK)["requests"].([]any); len(list) != 0 {
		t.Fatalf("a deleted account's request still waits: %v", list)
	}
}

// A requester with a channel hears of the decision in the next digest,
// as of any notification (ADR-0289).
func TestTheDigestTellsOfRequestsAndDecisions(t *testing.T) {
	w, box := messagingWorld(t)
	if err := w.db.Accounts.SetContacts(auth.UserID(w.ids["carla"]), auth.Contacts{Email: "carla@example.org"}); err != nil {
		t.Fatal(err)
	}
	w.admin.expect("PUT", "/api/settings/access", `{"spaceRequests":true}`, http.StatusOK)
	id := w.carla.expect("POST", "/api/space-requests", `{"key":"DOCS","name":"Documentation","purpose":"Handbooks"}`, http.StatusCreated)["request"].(map[string]any)["id"].(string)
	m := w.deps.Messages
	m.Digest(context.Background()) // the first round only marks where carla stands
	w.admin.expect("POST", "/api/space-requests/"+id+"/approve", `{}`, http.StatusOK)
	// The administration hears of a new request the same way.
	adminID := w.admin.expect("GET", "/api/me", "", http.StatusOK)["user"].(map[string]any)["id"].(string)
	if err := w.db.Accounts.SetContacts(auth.UserID(adminID), auth.Contacts{Email: "admin@example.org"}); err != nil {
		t.Fatal(err)
	}
	m.Digest(context.Background()) // marks where the administrator stands
	w.bert.expect("POST", "/api/space-requests", `{"key":"OPS","name":"Operations","purpose":"Runbooks"}`, http.StatusCreated)
	m.Digest(context.Background())
	if got := box.to("admin@example.org"); len(got) != 1 || got[0].Link != "https://wiki.example.org/#/notifications" {
		t.Fatalf("the administrator's messages %+v", got)
	}
	m.Digest(context.Background())
	if got := box.to("carla@example.org"); len(got) != 1 || got[0].Link != "https://wiki.example.org/#/notifications" {
		t.Fatalf("carla's messages %+v", got)
	}
}
