package server

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

// TestASuspendedAccountReadsNothingByItsFeedOrItsStream (ADR-0262):
// suspending closes every way into an account. A calendar feed reads as its
// owner and a live session's stream stays open on its own, so both are ways
// in: the feed opens nothing while its owner is suspended, and the stream
// ends when the account is suspended, not when something else next changes.
func TestASuspendedAccountReadsNothingByItsFeedOrItsStream(t *testing.T) {
	w := newWorld(t, feedsOn)
	srv := httptest.NewServer(w.bert.h)
	defer srv.Close()
	bert := w.ids["bert"]

	v := w.bert.expect("POST", "/api/me/calendar-views", `{"name":"Platform","params":"space=PLAT"}`, http.StatusCreated)
	f := w.bert.expect("POST", "/api/me/calendar-views/"+field(v, "view", "id").(string)+"/feed", "{}", http.StatusCreated)
	feed, _ := url.Parse(f["url"].(string))
	anon := &client{t: t, h: w.bert.h}
	if rec := anon.do("GET", feed.Path, ""); rec.Code != http.StatusOK {
		t.Fatalf("the feed before: %d", rec.Code)
	}

	w.bert.expect("POST", "/api/items", `{"space":"PLAT","type":"task","title":"Runbook","properties":{"priority":"low"}}`, http.StatusCreated)
	stream := openStream(t, srv, w.bert, "PLAT-1")
	stream.next("snapshot")
	other := openStream(t, srv, w.vera, "PLAT-1")
	other.next("snapshot")

	w.admin.expect("PUT", "/api/users/"+bert+"/suspended", `{"suspended":true}`, http.StatusNoContent)
	if rec := anon.do("GET", feed.Path, ""); rec.Code != http.StatusNotFound {
		t.Errorf("the feed of a suspended account: %d, want it to open nothing", rec.Code)
	}
	if e := stream.next("closed"); e["reason"] == "" {
		t.Errorf("the stream of a suspended account closes with %v", e)
	}
	stream.ends()
	// Who was beside it reads on, and sees it gone.
	// (Earlier presence events, of the joining, come first.)
	for {
		if e := other.next("presence"); len(e["participants"].([]any)) == 1 {
			break
		}
	}

	// Reactivated, the feed's address works as before.
	w.admin.expect("PUT", "/api/users/"+bert+"/suspended", `{"suspended":false}`, http.StatusNoContent)
	if rec := anon.do("GET", feed.Path, ""); rec.Code != http.StatusOK {
		t.Errorf("the feed after reactivating: %d", rec.Code)
	}
	// The server waits for its open streams when it closes.
	other.res.Body.Close()
}
