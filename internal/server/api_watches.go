package server

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/dbuchs7/orbithek/internal/auth"
	"github.com/dbuchs7/orbithek/internal/item"
)

// watchRoutes are the routes of watching and notifications (ADR-0046).
func watchRoutes(h itemHandlers) []Route {
	get, put, del, post := http.MethodGet, http.MethodPut, http.MethodDelete, http.MethodPost
	return []Route{
		{Method: put, Pattern: "/api/items/{ref}/watch", Summary: "Watch an item: be told what others change on it and of new items below it; allowed to tokens of scope read (ADR-0121)", ReadScope: true, Handler: http.HandlerFunc(h.watchItem(true)), Response: map[string]bool{}},
		{Method: del, Pattern: "/api/items/{ref}/watch", Summary: "Stop watching an item, also one the caller may no longer read (by its ID); allowed to tokens of scope read (ADR-0121)", ReadScope: true, Handler: http.HandlerFunc(h.watchItem(false)), Response: map[string]bool{}},
		{Method: put, Pattern: "/api/spaces/{space}/watch", Summary: "Watch every item of a space; allowed to tokens of scope read (ADR-0121)", ReadScope: true, Handler: http.HandlerFunc(h.watchSpace(true)), Response: map[string]bool{}},
		{Method: del, Pattern: "/api/spaces/{space}/watch", Summary: "Stop watching a space; allowed to tokens of scope read (ADR-0121)", ReadScope: true, Handler: http.HandlerFunc(h.watchSpace(false)), Response: map[string]bool{}},
		{Method: get, Pattern: "/api/me/watches", Summary: "What one watches", Handler: http.HandlerFunc(h.listWatches), Response: listWatchesAnswer{}},
		{Method: get, Pattern: "/api/notifications", Summary: "What others changed on what one watches and comments mentioning one by @username, newest first, paged (before, limit), with the unread count; filtered by q, unread and kind (mentions, comments, changes, governance)", Handler: http.HandlerFunc(h.notifications), Response: notificationsAnswer{}},
		{Method: post, Pattern: "/api/notifications/seen", Summary: "Mark the notifications up to an event (seq) as seen", Handler: http.HandlerFunc(h.notificationsSeen), Request: notificationsSeenRequest{}},
	}
}

func (h itemHandlers) watchItem(on bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		h.write(w, r, http.StatusOK, func(x *item.Session, _ *item.Store) (any, error) {
			id := item.ID(r.PathValue("ref"))
			if it, err := resolveItem(x, r.PathValue("ref")); err == nil {
				id = it.ID
			} else if on || !x.Watching(id) {
				// A watch of an item one may no longer read ends by its ID
				// (ADR-0121); anything else unreadable stays unknown.
				return nil, err
			}
			if err := x.Watch(id, on); err != nil {
				return nil, err
			}
			return map[string]bool{"watching": on}, nil
		})
	}
}

func (h itemHandlers) watchSpace(on bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		h.write(w, r, http.StatusOK, func(x *item.Session, _ *item.Store) (any, error) {
			if err := x.WatchSpace(r.PathValue("space"), on); err != nil {
				return nil, err
			}
			return map[string]bool{"watching": on}, nil
		})
	}
}

type watchJSON struct {
	Item  item.ID `json:"item,omitempty"`
	Key   string  `json:"key,omitempty"`
	Title string  `json:"title,omitempty"`
	Space string  `json:"space"`
}

func (h itemHandlers) listWatches(w http.ResponseWriter, r *http.Request) {
	h.readStore(w, r, func(x *item.Session, s *item.Store) (any, error) {
		out := []watchJSON{}
		for _, wt := range x.Watches() {
			j := watchJSON{Item: wt.Item, Space: wt.Space}
			if wt.Item != "" {
				it, err := x.Get(wt.Item)
				// A conversation and its days are watched so that their
				// messages reach the bell; they are read in the view of
				// conversations, not listed as items (ADR-draft-conversations-read-and-unread).
				if err != nil || s.IsConversationRoom(it.Space) {
					continue
				}
				j.Key, j.Title, j.Space = it.Key, it.Title, it.Space
			}
			out = append(out, j)
		}
		return map[string]any{"watches": out}, nil
	})
}

type notificationJSON struct {
	Seq     int            `json:"seq"`
	At      time.Time      `json:"at"`
	Actor   string         `json:"actor"`
	Kind    item.EventKind `json:"kind"`
	Item    item.ID        `json:"item"`
	Key     string         `json:"key"`
	Title   string         `json:"title"`
	Space   string         `json:"space"`
	Created bool           `json:"created,omitempty"`
	// Mentioned: the comment names the reader by @username.
	Mentioned bool `json:"mentioned,omitempty"`
	Unread    bool `json:"unread,omitempty"`
	// Conversation names the conversation of direct messages of a
	// message, so the notification leads there (ADR-draft-conversations-read-and-unread).
	Conversation *notificationConversationJSON `json:"conversation,omitempty"`
}

// notificationConversationJSON is the conversation of a message: its ID
// and the usernames of its other people, empty for an account that is no
// more.
type notificationConversationJSON struct {
	ID     item.ID  `json:"id"`
	People []string `json:"people"`
}

// unreadCap bounds the unread count the navigation shows ("99+").
const unreadCap = 100

// defaultStale is how long an item may stay unchanged before governance
// names it (ADR-0040).
const defaultStale = 365 * 24 * time.Hour

// findingJSON is a governance finding one is responsible for (ADR-0057).
type findingJSON struct {
	Kind   string  `json:"kind"` // sensitive, stale or implausible
	Item   item.ID `json:"item"`
	Key    string  `json:"key"`
	Title  string  `json:"title"`
	Detail string  `json:"detail,omitempty"`
	// Since is when a stale item changed last.
	Since *time.Time `json:"since,omitempty"`
	// Release reports that the reader may release a held item (ADR-0058).
	Release bool `json:"release,omitempty"`
}

// findingsLimit bounds the findings listed; the counts are complete.
const findingsLimit = 100

// findingsOf counts the findings one is responsible for and, with list,
// lists them.
func findingsOf(r item.Report, list bool) map[string]any {
	out := map[string]any{"sensitive": len(r.Sensitive), "stale": len(r.Stale), "implausible": len(r.Implausible), "personal": len(r.Personal), "reviews": len(r.Reviews)}
	if !list {
		return out
	}
	items := []findingJSON{}
	for _, f := range r.Sensitive {
		items = append(items, findingJSON{Kind: "sensitive", Item: f.Item, Key: f.Key, Title: f.Title, Detail: f.Kind + " · " + f.Where})
	}
	for _, f := range r.Personal {
		detail := ""
		if len(f.Findings) > 0 {
			detail = f.Findings[0].Category
		}
		items = append(items, findingJSON{Kind: "personal", Item: f.Item, Key: f.Key, Title: f.Title, Detail: detail, Release: f.MayRelease})
	}
	for _, f := range r.Implausible {
		items = append(items, findingJSON{Kind: "implausible", Item: f.Item, Key: f.Key, Title: f.Title, Detail: f.Problem})
	}
	for _, f := range r.Reviews {
		var since *time.Time
		if !f.LastReview.IsZero() {
			last := f.LastReview
			since = &last
		}
		items = append(items, findingJSON{Kind: "review", Item: f.Item, Key: f.Key, Title: f.Title, Since: since})
	}
	for _, f := range r.Stale {
		since := f.LastChange
		items = append(items, findingJSON{Kind: "stale", Item: f.Item, Key: f.Key, Title: f.Title, Since: &since})
	}
	out["items"] = items[:min(len(items), findingsLimit)]
	return out
}

func (h itemHandlers) notifications(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, ok := parseLimit(w, q)
	if !ok {
		return
	}
	before := 0
	if v := q.Get("before"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 {
			writeError(w, http.StatusBadRequest, "before must be the seq of a notification")
			return
		}
		before = n
	}
	seen := h.d.DB.Accounts.Seen(auth.UserID(who(r)))
	// A message read in its conversation is seen (ADR-draft-conversations-read-and-unread); the session
	// that knows the marks is made below.
	var reader *item.Session
	isSeen := func(n item.Notification) bool { return reader.IsSeen(n, seen) }
	keep, ok := h.notificationFilter(w, q, isSeen)
	if !ok {
		return
	}
	p, _ := PrincipalFrom(r.Context())
	marks := h.readMarks(r)
	h.readStore(w, r, func(x *item.Session, s *item.Store) (any, error) {
		x = x.Named(p.Username).Since(h.d.DB.Accounts.Made(p.User)).ReadConversations(marks)
		reader = x
		list, more := x.NotificationsWhere(before, limit, keep)
		out := []notificationJSON{}
		for _, n := range list {
			j := notificationJSON{Seq: n.Seq, At: n.At, Actor: n.Actor, Kind: n.Kind, Item: n.Item, Key: n.Key,
				Title: n.Title, Space: n.Space, Created: n.Created, Mentioned: n.Mentioned, Unread: !x.IsSeen(n, seen)}
			if n.Conversation != "" {
				j.Conversation = h.notificationConversation(s, n.Conversation, p.User)
			}
			out = append(out, j)
		}
		res := map[string]any{"notifications": out, "unread": x.Unread(seen, unreadCap), "seen": seen,
			"findings": findingsOf(x.Findings(time.Now(), defaultStale), q.Get("findings") != "")}
		if more {
			res["next"] = list[len(list)-1].Seq
		}
		return res, nil
	})
}

// notificationConversation names a message's conversation and its people
// other than the reader.
func (h itemHandlers) notificationConversation(s *item.Store, conv item.ID, reader auth.UserID) *notificationConversationJSON {
	_, people, ok := s.ConversationOf(conv)
	if !ok {
		return nil
	}
	var ids []auth.UserID
	for _, p := range people {
		if auth.UserID(p) != reader {
			ids = append(ids, auth.UserID(p))
		}
	}
	names := h.d.DB.Accounts.Usernames(ids)
	out := &notificationConversationJSON{ID: conv, People: make([]string, len(ids))}
	for i, id := range ids {
		out.People[i] = names[id]
	}
	return out
}

// notificationFilter narrows the notifications as the list's filter asks
// (ADR-0098): q, words of the key, title, space or who acted; unread; and
// kind, one of mentions, comments, changes or governance. seen tells
// whether a notification counts as seen.
func (h itemHandlers) notificationFilter(w http.ResponseWriter, q url.Values, seen func(item.Notification) bool) (func(item.Notification) bool, bool) {
	text, unread, kind := q.Get("q"), q.Get("unread") != "", q.Get("kind")
	switch kind {
	case "", "mentions", "comments", "changes", "governance":
	default:
		writeError(w, http.StatusBadRequest, "kind is mentions, comments, changes or governance")
		return nil, false
	}
	if strings.TrimSpace(text) == "" && !unread && kind == "" {
		return nil, true
	}
	names := map[string]string{}
	actor := func(id string) string {
		if n, ok := names[id]; ok {
			return n
		}
		n := h.d.DB.Accounts.Usernames([]auth.UserID{auth.UserID(id)})[auth.UserID(id)]
		names[id] = n
		return n
	}
	return func(n item.Notification) bool {
		governance := n.Actor == item.GovernanceActor
		switch {
		case unread && seen(n):
			return false
		case kind == "mentions" && !n.Mentioned,
			kind == "comments" && (n.Mentioned || n.Kind != item.CommentAdded),
			kind == "governance" && !governance,
			kind == "changes" && (n.Mentioned || governance || n.Kind == item.CommentAdded):
			return false
		}
		return item.HasWords(n.Key+" "+n.Title+" "+n.Space+" "+actor(n.Actor), text)
	}, true
}

func (h itemHandlers) notificationsSeen(w http.ResponseWriter, r *http.Request) {
	var req notificationsSeenRequest
	if !decode(w, r, &req) {
		return
	}
	if req.Seq < 0 {
		writeError(w, http.StatusBadRequest, "seq must not be negative")
		return
	}
	if err := h.d.DB.Accounts.SetSeen(auth.UserID(who(r)), req.Seq); err != nil {
		h.fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
