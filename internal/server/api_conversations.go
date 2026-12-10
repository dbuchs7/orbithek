package server

import (
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/dbuchs7/orbithek/internal/audit"
	"github.com/dbuchs7/orbithek/internal/auth"
	"github.com/dbuchs7/orbithek/internal/item"
	"github.com/dbuchs7/orbithek/internal/site"
	"github.com/dbuchs7/orbithek/internal/storage"
)

// conversationRoutes are direct messages (ADR-0302):
// conversations between people, outside every room they hold a role in,
// read by their participants alone; an inspection by a holder of the
// system role inspection, each with a reason the log and the audit trail
// keep; and the rules for how long messages are kept.
func conversationRoutes(h itemHandlers) []Route {
	a := authHandlers{d: h.d}
	return []Route{
		{Method: http.MethodGet, Pattern: "/api/conversations", Summary: "One's conversations of direct messages, the most recently opened first", Handler: http.HandlerFunc(h.listConversations), Response: conversationsAnswer{}},
		{Method: http.MethodPost, Pattern: "/api/conversations", Summary: "Open the conversation with the people named, by their user IDs, or return it when there is one (created says which); the caller takes part whether named or not", Handler: http.HandlerFunc(h.openConversation), Request: openConversationRequest{}, Response: openConversationAnswer{}},
		{Method: http.MethodGet, Pattern: "/api/conversations/{id}", Summary: "One of one's conversations: its people and the days with messages", Handler: http.HandlerFunc(h.getConversation), Response: conversationAnswer{}},
		{Method: http.MethodGet, Pattern: "/api/conversations/{id}/messages", Summary: "The messages of one day (day=YYYY-MM-DD, by default the newest day with messages) of one of one's conversations, in the order written", Handler: http.HandlerFunc(h.conversationMessages), Response: messagesAnswer{}},
		{Method: http.MethodPost, Pattern: "/api/conversations/{id}/messages", Summary: "Write a message into one of one's conversations", Handler: http.HandlerFunc(h.say), Request: sayRequest{}, Response: messageAnswer{}},
		{Method: http.MethodPut, Pattern: "/api/conversations/{id}/messages/{message}", Summary: "Change the text of one's own message", Handler: http.HandlerFunc(h.editMessage), Request: sayRequest{}, Response: messageAnswer{}},
		{Method: http.MethodDelete, Pattern: "/api/conversations/{id}/messages/{message}", Summary: "Delete one's own message: it stays in its place without text", Handler: http.HandlerFunc(h.deleteMessage)},
		{Method: http.MethodPut, Pattern: "/api/conversations/{id}/messages/{message}/reactions/{reaction}", Summary: "Give one's reaction to a message, by one of the names (or emoji) /api/conversations/reactions lists", Handler: http.HandlerFunc(h.react(true)), Response: messageAnswer{}},
		{Method: http.MethodDelete, Pattern: "/api/conversations/{id}/messages/{message}/reactions/{reaction}", Summary: "Take back one's reaction to a message", Handler: http.HandlerFunc(h.react(false)), Response: messageAnswer{}},
		{Method: http.MethodPut, Pattern: "/api/conversations/{id}/read", Summary: "Mark one of one's conversations read up to its newest message (ADR-0303)", Handler: http.HandlerFunc(h.markConversation(false)), Response: conversationReadAnswer{}},
		{Method: http.MethodDelete, Pattern: "/api/conversations/{id}/read", Summary: "Mark one of one's conversations unread from the newest message someone else wrote, or, where nobody else wrote, keep it unread by hand until it is read (ADR-0303)", Handler: http.HandlerFunc(h.markConversation(true)), Response: conversationReadAnswer{}},
		{Method: http.MethodGet, Pattern: "/api/conversations/unread", Summary: "How many of one's conversations hold messages one has not read or are kept unread by hand, and how many such messages (ADR-0303)", Handler: http.HandlerFunc(h.unreadConversations), Response: unreadConversationsAnswer{}},
		{Method: http.MethodGet, Pattern: "/api/conversations/people", Summary: "Accounts one may write to, whose username contains q, prefixes first: anyone signed in, so a conversation can be opened without a role in any room; suspended accounts and one's own are left out", Handler: http.HandlerFunc(a.conversationPeople), Response: searchUsersAnswer{}},
		{Method: http.MethodGet, Pattern: "/api/conversations/reactions", Summary: "The reactions a message can be given", Handler: http.HandlerFunc(h.listReactions), Response: reactionsAnswer{}},
		{Method: http.MethodGet, Pattern: "/api/conversations/live", Summary: "A stream of server-sent events: event changed with the ID of one's conversation whenever a message in it is written, changed, deleted or reacted to; no content", Handler: http.HandlerFunc(h.conversationStream)},
		{Method: http.MethodPost, Pattern: "/api/conversations/search", Summary: "The conversations a person takes part in, without their messages, with a reason that is recorded (holders of the system role inspection)", Handler: http.HandlerFunc(h.searchConversations), Request: searchConversationsRequest{}, Response: conversationsAnswer{}},
		{Method: http.MethodPost, Pattern: "/api/conversations/{id}/inspection", Summary: "Read a conversation one takes no part in, with every message it still holds, with a reason that is recorded (holders of the system role inspection)", Handler: http.HandlerFunc(h.inspectConversation), Request: reasonRequest{}, Response: inspectionAnswer{}},
		{Method: http.MethodPut, Pattern: "/api/conversations/{id}/hold", Summary: "Keep a conversation from the retention rules, with a reason (holders of the system role inspection)", Handler: http.HandlerFunc(h.holdConversation), Request: reasonRequest{}},
		{Method: http.MethodDelete, Pattern: "/api/conversations/{id}/hold", Summary: "Let the retention rules apply to a held conversation again (holders of the system role inspection)", Handler: http.HandlerFunc(h.releaseConversation)},
		{Method: http.MethodGet, Pattern: "/api/conversations/retention", Summary: "How long direct messages are kept: days (days of messages older than so many days are removed for good every day) and orphanDays (a conversation none of whose people has an account any more), 0 keeping everything; with the bounds", Handler: http.HandlerFunc(h.conversationRetention), Response: conversationRetentionAnswer{}},
		{Method: http.MethodPut, Pattern: "/api/conversations/retention", Summary: "Set how long direct messages are kept (administrators)", Handler: http.HandlerFunc(a.setConversationRetention), Request: site.ConversationRetention{}, Response: conversationRetentionAnswer{}},
		{Method: http.MethodGet, Pattern: "/api/conversations/retention/preview", Summary: "How many days of messages and whole conversations the rule set would remove now; changes nothing (administrators)", Handler: http.HandlerFunc(a.previewConversationRetention), Response: conversationsExpired{}},
		{Method: http.MethodPost, Pattern: "/api/conversations/retention/run", Summary: "Remove for good now what the rule set removes (administrators)", Handler: http.HandlerFunc(a.runConversationRetention), Response: conversationsExpired{}},
	}
}

type (
	// conversationJSON is a conversation; held and holdReason are told to
	// inspectors only.
	conversationJSON struct {
		ID           item.ID                  `json:"id"`
		Participants []conversationPersonJSON `json:"participants"`
		Created      time.Time                `json:"created"`
		Days         []string                 `json:"days"`
		Held         bool                     `json:"held,omitempty"`
		HoldReason   string                   `json:"holdReason,omitempty"`
		// Unread counts the messages by others one has not read
		// (ADR-0303).
		Unread int `json:"unread"`
		// MarkedUnread is set while one keeps the conversation unread by
		// hand, where nobody else wrote (ADR-0303).
		MarkedUnread bool `json:"markedUnread,omitempty"`
	}
	// conversationReadAnswer is where one stands in a conversation after
	// marking it read or unread (ADR-0303).
	conversationReadAnswer struct {
		Unread       int  `json:"unread"`
		MarkedUnread bool `json:"markedUnread,omitempty"`
	}
	// unreadConversationsAnswer counts one's conversations with unread
	// messages and those messages (ADR-0303).
	unreadConversationsAnswer struct {
		Conversations int `json:"conversations"`
		Messages      int `json:"messages"`
	}
	// conversationPersonJSON is one person of a conversation; username is empty
	// when the account is gone.
	conversationPersonJSON struct {
		ID       auth.UserID `json:"id"`
		Username string      `json:"username"`
	}
	messageJSON struct {
		ID        item.ID        `json:"id"`
		Author    auth.UserID    `json:"author"`
		At        time.Time      `json:"at"`
		Edited    *time.Time     `json:"edited,omitempty"`
		Text      string         `json:"text"`
		Deleted   bool           `json:"deleted,omitempty"`
		Reactions []reactionJSON `json:"reactions,omitempty"`
	}
	reactionJSON struct {
		Reaction string        `json:"reaction"`
		People   []auth.UserID `json:"people"`
	}
	reactionsAnswer struct {
		Reactions []string `json:"reactions"`
		// Names are the reactions' ASCII names, in the same order; a
		// client puts a name rather than the emoji into the URL.
		Names []string `json:"names"`
	}
	conversationDayJSON struct {
		Day      string        `json:"day"`
		Messages []messageJSON `json:"messages"`
	}
	conversationsAnswer struct {
		Conversations []conversationJSON `json:"conversations"`
	}
	conversationAnswer struct {
		Conversation conversationJSON `json:"conversation"`
	}
	openConversationRequest struct {
		People []string `json:"people"`
	}
	openConversationAnswer struct {
		Conversation conversationJSON `json:"conversation"`
		Created      bool             `json:"created"`
	}
	messagesAnswer struct {
		Day      string        `json:"day"`
		Messages []messageJSON `json:"messages"`
	}
	sayRequest struct {
		Text string `json:"text"`
	}
	messageAnswer struct {
		Message messageJSON `json:"message"`
	}
	searchConversationsRequest struct {
		Person string `json:"person"`
		Reason string `json:"reason"`
	}
	reasonRequest struct {
		Reason string `json:"reason"`
	}
	inspectionAnswer struct {
		Conversation conversationJSON      `json:"conversation"`
		Days         []conversationDayJSON `json:"days"`
	}
	conversationRetentionAnswer struct {
		Settings site.ConversationRetention `json:"settings"`
		MinDays  int                        `json:"minDays"`
		MaxDays  int                        `json:"maxDays"`
	}
	// conversationsExpired counts what the rule removes, or removed.
	conversationsExpired struct {
		Days          int `json:"days"`
		Conversations int `json:"conversations"`
	}
)

func (h itemHandlers) toConversationJSON(c item.Conversation) conversationJSON {
	ids := make([]auth.UserID, len(c.Participants))
	for i, p := range c.Participants {
		ids[i] = auth.UserID(p)
	}
	names := h.d.DB.Accounts.Usernames(ids)
	out := conversationJSON{ID: c.ID, Created: c.Created, Participants: make([]conversationPersonJSON, len(ids)), Days: make([]string, len(c.Days)), Held: c.Held, HoldReason: c.HoldReason, Unread: c.Unread, MarkedUnread: c.MarkedUnread}
	for i, id := range ids {
		out.Participants[i] = conversationPersonJSON{ID: id, Username: names[id]}
	}
	for i, d := range c.Days {
		out.Days[i] = d.Format(time.DateOnly)
	}
	return out
}

func toMessagesJSON(ms []item.Message) []messageJSON {
	out := make([]messageJSON, len(ms))
	for i, m := range ms {
		out[i] = messageJSON{ID: m.ID, Author: auth.UserID(m.Author), At: m.At, Text: m.Text, Deleted: m.Deleted}
		if !m.Edited.IsZero() {
			at := m.Edited
			out[i].Edited = &at
		}
		for _, r := range m.Reactions {
			people := make([]auth.UserID, len(r.People))
			for k, p := range r.People {
				people[k] = auth.UserID(p)
			}
			out[i].Reactions = append(out[i].Reactions, reactionJSON{Reaction: r.Reaction, People: people})
		}
	}
	return out
}

func (h itemHandlers) listConversations(w http.ResponseWriter, r *http.Request) {
	h.readStore(w, r, func(x *item.Session, _ *item.Store) (any, error) {
		out := conversationsAnswer{Conversations: []conversationJSON{}}
		for _, c := range h.reader(r, x).Conversations() {
			out.Conversations = append(out.Conversations, h.toConversationJSON(c))
		}
		return out, nil
	})
}

// readMarks are the caller's marks of their conversations, kept in the
// accounts (ADR-0303).
func (h itemHandlers) readMarks(r *http.Request) map[item.ID]item.ReadMark {
	return readMarksOf(h.d.DB.Accounts, auth.UserID(who(r)))
}

// readMarksOf are the marks up to which a user has read their
// conversations.
func readMarksOf(a *auth.Accounts, user auth.UserID) map[item.ID]item.ReadMark {
	marks := a.ConversationsRead(user)
	out := make(map[item.ID]item.ReadMark, len(marks))
	for c, m := range marks {
		out[item.ID(c)] = item.ReadMark{Seen: m.Seen, Unread: m.Unread}
	}
	return out
}

// reader is the caller's session with their read marks.
func (h itemHandlers) reader(r *http.Request, x *item.Session) *item.Session {
	return x.ReadConversations(h.readMarks(r))
}

// markConversation marks one of the caller's conversations read, or with
// unread, unread from the newest message someone else wrote, or kept
// unread by hand where nobody else wrote. The mark is
// the caller's own and kept in the accounts, so the item store only
// reads.
func (h itemHandlers) markConversation(unread bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := item.ID(r.PathValue("id"))
		var mark item.ReadMark
		var changed bool
		var err error
		h.d.DB.Read(func(s *item.Store) { mark, changed, err = s.As(who(r)).ConversationReadMark(id, unread) })
		if err != nil {
			h.fail(w, err)
			return
		}
		if changed {
			if err := h.d.DB.Accounts.SetConversationRead(auth.UserID(who(r)), string(id), auth.ConversationMark{Seen: mark.Seen, Unread: mark.Unread}); err != nil {
				if errors.Is(err, auth.ErrInvalid) {
					writeError(w, http.StatusBadRequest, err.Error())
					return
				}
				h.log.Warn("conversation read mark not kept", "err", err)
				writeError(w, http.StatusInternalServerError, "the mark was not kept")
				return
			}
		}
		h.read(w, r, func(x *item.Session) (any, error) {
			c, err := h.reader(r, x).Conversation(id)
			if err != nil {
				return nil, err
			}
			return conversationReadAnswer{Unread: c.Unread, MarkedUnread: c.MarkedUnread}, nil
		})
	}
}

func (h itemHandlers) unreadConversations(w http.ResponseWriter, r *http.Request) {
	h.read(w, r, func(x *item.Session) (any, error) {
		n, m := h.reader(r, x).UnreadConversations()
		return unreadConversationsAnswer{Conversations: n, Messages: m}, nil
	})
}

func (h itemHandlers) openConversation(w http.ResponseWriter, r *http.Request) {
	var req openConversationRequest
	if !decode(w, r, &req) {
		return
	}
	// A conversation is with people who have an account (ADR-0256).
	for _, p := range req.People {
		if p == who(r) {
			continue
		}
		if err := h.account(p); err != nil {
			h.fail(w, err)
			return
		}
	}
	h.write(w, r, http.StatusOK, func(x *item.Session, _ *item.Store) (any, error) {
		c, created, err := x.OpenConversation(req.People)
		if err != nil {
			return nil, err
		}
		return openConversationAnswer{Conversation: h.toConversationJSON(c), Created: created}, nil
	})
}

func (h itemHandlers) getConversation(w http.ResponseWriter, r *http.Request) {
	h.readStore(w, r, func(x *item.Session, _ *item.Store) (any, error) {
		c, err := h.reader(r, x).Conversation(item.ID(r.PathValue("id")))
		if err != nil {
			return nil, err
		}
		return conversationAnswer{Conversation: h.toConversationJSON(c)}, nil
	})
}

func (h itemHandlers) conversationMessages(w http.ResponseWriter, r *http.Request) {
	var day time.Time
	if v := r.URL.Query().Get("day"); v != "" {
		d, err := time.Parse(time.DateOnly, v)
		if err != nil {
			writeError(w, http.StatusBadRequest, "day is YYYY-MM-DD")
			return
		}
		day = d
	}
	h.readStore(w, r, func(x *item.Session, _ *item.Store) (any, error) {
		id := item.ID(r.PathValue("id"))
		c, err := x.Conversation(id)
		if err != nil {
			return nil, err
		}
		out := messagesAnswer{Messages: []messageJSON{}}
		if day.IsZero() {
			if len(c.Days) == 0 {
				return out, nil
			}
			day = c.Days[len(c.Days)-1]
		}
		ms, err := x.ConversationMessages(id, day)
		if err != nil {
			return nil, err
		}
		out.Day, out.Messages = day.Format(time.DateOnly), toMessagesJSON(ms)
		return out, nil
	})
}

func (h itemHandlers) say(w http.ResponseWriter, r *http.Request) {
	var req sayRequest
	if !decode(w, r, &req) {
		return
	}
	h.write(w, r, http.StatusCreated, func(x *item.Session, _ *item.Store) (any, error) {
		m, err := x.Say(item.ID(r.PathValue("id")), req.Text)
		if err != nil {
			return nil, err
		}
		return messageAnswer{Message: toMessagesJSON([]item.Message{m})[0]}, nil
	})
}

func (h itemHandlers) editMessage(w http.ResponseWriter, r *http.Request) {
	var req sayRequest
	if !decode(w, r, &req) {
		return
	}
	h.write(w, r, http.StatusOK, func(x *item.Session, _ *item.Store) (any, error) {
		m, err := x.EditMessage(item.ID(r.PathValue("id")), item.ID(r.PathValue("message")), req.Text)
		if err != nil {
			return nil, err
		}
		return messageAnswer{Message: toMessagesJSON([]item.Message{m})[0]}, nil
	})
}

func (h itemHandlers) deleteMessage(w http.ResponseWriter, r *http.Request) {
	h.write(w, r, 0, func(x *item.Session, _ *item.Store) (any, error) {
		return nil, x.DeleteMessage(item.ID(r.PathValue("id")), item.ID(r.PathValue("message")))
	})
}

func (h itemHandlers) react(on bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		h.write(w, r, http.StatusOK, func(x *item.Session, _ *item.Store) (any, error) {
			m, err := x.React(item.ID(r.PathValue("id")), item.ID(r.PathValue("message")), r.PathValue("reaction"), on)
			if err != nil {
				return nil, err
			}
			return messageAnswer{Message: toMessagesJSON([]item.Message{m})[0]}, nil
		})
	}
}

func (h itemHandlers) listReactions(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, reactionsAnswer{Reactions: item.Reactions, Names: item.ReactionNames})
}

// conversationStream tells the caller, while it is open, which of their
// conversations changed; the page then fetches what it shows again. It
// says which conversation, never what changed, so nothing is told that a
// fetch would not tell.
func (h itemHandlers) conversationStream(w http.ResponseWriter, r *http.Request) {
	if h.d.Conversations == nil {
		writeError(w, http.StatusServiceUnavailable, "no live delivery")
		return
	}
	c, leave, err := h.d.Conversations.Subscribe(who(r))
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, err.Error())
		return
	}
	defer leave()
	rc := http.NewResponseController(w)
	hd := w.Header()
	hd.Set("Content-Type", "text/event-stream")
	hd.Set("Cache-Control", "no-store")
	hd.Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	beat := time.NewTicker(HeartbeatInterval)
	defer beat.Stop()
	write := func(chunk string) bool {
		_ = rc.SetWriteDeadline(time.Now().Add(HeartbeatInterval + 10*time.Second))
		if _, err := io.WriteString(w, chunk); err != nil {
			return false
		}
		return rc.Flush() == nil
	}
	if !write(": open\n\n") {
		return
	}
	for {
		select {
		case <-r.Context().Done():
			return
		case <-beat.C:
			if !write(": ping\n\n") {
				return
			}
		case id := <-c:
			if !write("event: changed\ndata: {\"conversation\":\"" + string(id) + "\"}\n\n") {
				return
			}
		}
	}
}

func (h itemHandlers) searchConversations(w http.ResponseWriter, r *http.Request) {
	var req searchConversationsRequest
	if !decode(w, r, &req) {
		return
	}
	h.write(w, r, http.StatusOK, func(x *item.Session, _ *item.Store) (any, error) {
		found, err := x.FindConversationsOf(req.Person, req.Reason)
		if err != nil {
			return nil, err
		}
		h.d.DB.Audit.Record(audit.Entry{Event: audit.ConversationsSearched, Actor: who(r), Addr: clientAddr(r), Subject: req.Person,
			Detail: map[string]string{"reason": req.Reason, "found": strconv.Itoa(len(found))}})
		out := conversationsAnswer{Conversations: []conversationJSON{}}
		for _, c := range found {
			out.Conversations = append(out.Conversations, h.toConversationJSON(c))
		}
		return out, nil
	})
}

func (h itemHandlers) inspectConversation(w http.ResponseWriter, r *http.Request) {
	var req reasonRequest
	if !decode(w, r, &req) {
		return
	}
	h.write(w, r, http.StatusOK, func(x *item.Session, _ *item.Store) (any, error) {
		id := item.ID(r.PathValue("id"))
		c, days, err := x.InspectConversation(id, req.Reason)
		if err != nil {
			return nil, err
		}
		h.d.DB.Audit.Record(audit.Entry{Event: audit.ConversationInspected, Actor: who(r), Addr: clientAddr(r), Subject: string(id),
			Detail: map[string]string{"reason": req.Reason}})
		out := inspectionAnswer{Conversation: h.toConversationJSON(c), Days: []conversationDayJSON{}}
		for _, d := range days {
			out.Days = append(out.Days, conversationDayJSON{Day: d.Day.Format(time.DateOnly), Messages: toMessagesJSON(d.Messages)})
		}
		return out, nil
	})
}

func (h itemHandlers) holdConversation(w http.ResponseWriter, r *http.Request) {
	var req reasonRequest
	if !decode(w, r, &req) {
		return
	}
	h.write(w, r, 0, func(x *item.Session, _ *item.Store) (any, error) {
		id := item.ID(r.PathValue("id"))
		if err := x.HoldConversation(id, req.Reason); err != nil {
			return nil, err
		}
		h.d.DB.Audit.Record(audit.Entry{Event: audit.ConversationHeld, Actor: who(r), Addr: clientAddr(r), Subject: string(id),
			Detail: map[string]string{"reason": req.Reason}})
		return nil, nil
	})
}

func (h itemHandlers) releaseConversation(w http.ResponseWriter, r *http.Request) {
	h.write(w, r, 0, func(x *item.Session, _ *item.Store) (any, error) {
		id := item.ID(r.PathValue("id"))
		if err := x.ReleaseConversation(id); err != nil {
			return nil, err
		}
		h.d.DB.Audit.Record(audit.Entry{Event: audit.ConversationReleased, Actor: who(r), Addr: clientAddr(r), Subject: string(id)})
		return nil, nil
	})
}

func conversationRetentionOf(s *site.Settings) conversationRetentionAnswer {
	return conversationRetentionAnswer{Settings: s.ConversationRetention(), MinDays: site.MinConversationDays, MaxDays: site.MaxConversationDays}
}

func (h itemHandlers) conversationRetention(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, conversationRetentionOf(h.d.DB.Site))
}

func (h authHandlers) setConversationRetention(w http.ResponseWriter, r *http.Request) {
	actor, ok := h.adminOnly(w, r)
	if !ok {
		return
	}
	var req site.ConversationRetention
	if err := readJSON(w, r, &req); err != nil {
		badRequest(w, err)
		return
	}
	switch err := h.d.DB.Site.SetConversationRetention(actor, req); {
	case errors.Is(err, site.ErrInvalid):
		writeError(w, http.StatusBadRequest, err.Error())
		return
	case err != nil:
		writeError(w, http.StatusInternalServerError, "setting not saved")
		return
	}
	h.record(audit.Entry{Event: audit.ConversationRetentionChange, Actor: actor, Addr: clientAddr(r), Detail: map[string]string{
		"days": strconv.Itoa(req.Days), "orphanDays": strconv.Itoa(req.OrphanDays),
	}})
	writeJSON(w, http.StatusOK, conversationRetentionOf(h.d.DB.Site))
}

// conversationExpiry turns the rule into the times before which messages
// and orphaned conversations go, with alive telling whether an account
// still exists.
func conversationExpiry(db *storage.DB, now time.Time) item.ConversationExpiry {
	rule := db.Site.ConversationRetention()
	var e item.ConversationExpiry
	if rule.Days > 0 {
		e.MessagesBefore = now.AddDate(0, 0, -rule.Days)
	}
	if rule.OrphanDays > 0 {
		e.OrphanedBefore = now.AddDate(0, 0, -rule.OrphanDays)
		e.Alive = func(p string) bool {
			_, ok := db.Accounts.Usernames([]auth.UserID{auth.UserID(p)})[auth.UserID(p)]
			return ok
		}
	}
	return e
}

func (h authHandlers) previewConversationRetention(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.adminOnly(w, r); !ok {
		return
	}
	rules := conversationExpiry(h.d.DB, time.Now())
	var out conversationsExpired
	h.d.DB.Read(func(s *item.Store) { out.Days, out.Conversations = s.ExpiredConversations(rules) })
	writeJSON(w, http.StatusOK, out)
}

func (h authHandlers) runConversationRetention(w http.ResponseWriter, r *http.Request) {
	actor, ok := h.adminOnly(w, r)
	if !ok {
		return
	}
	if !h.d.DB.Site.ConversationRetention().Removes() {
		writeError(w, http.StatusConflict, "set a period first")
		return
	}
	days, convs, err := ExpireConversations(h.d.DB, actor, time.Now())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "removing direct messages stopped: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, conversationsExpired{Days: days, Conversations: convs})
}

// conversationBatch bounds how many entries one run removes, so a backlog
// does not hold the store's lock for long; the next day's run goes on.
const conversationBatch = 500

// ExpireConversations removes for good what the retention rule of direct
// messages removes now and records in the audit trail what it did,
// started by actor (ADR-0302). The server runs it every
// day; a rule that removes nothing makes it do nothing.
func ExpireConversations(db *storage.DB, actor string, now time.Time) (days, conversations int, err error) {
	rule := db.Site.ConversationRetention()
	if !rule.Removes() {
		return 0, 0, nil
	}
	rules := conversationExpiry(db, now)
	err = db.Write(func(s *item.Store) error {
		var err error
		days, conversations, err = s.ExpireConversations(rules, conversationBatch)
		return err
	})
	if days+conversations > 0 || err != nil {
		detail := map[string]string{"days": strconv.Itoa(days), "conversations": strconv.Itoa(conversations),
			"rule.days": strconv.Itoa(rule.Days), "rule.orphanDays": strconv.Itoa(rule.OrphanDays)}
		if err != nil {
			detail["error"] = err.Error()
		}
		db.Audit.Record(audit.Entry{Event: audit.ConversationsExpired, Actor: actor, Detail: detail})
	}
	return days, conversations, err
}

// conversationPeople finds the accounts one may open a conversation with
// by part of their username, prefixes first. Unlike /api/users/search it
// is open to everyone signed in, since writing to someone needs no role
// in a room; it names usernames only, as /api/users/names does.
func (h authHandlers) conversationPeople(w http.ResponseWriter, r *http.Request) {
	p, ok := PrincipalFrom(r.Context())
	if !ok || p.User == "" {
		writeError(w, http.StatusUnauthorized, "sign in first")
		return
	}
	q := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))
	var prefix, inner []userJSON
	for _, u := range h.d.DB.Accounts.Users() {
		if u.Suspended || u.ID == p.User {
			continue
		}
		name := strings.ToLower(u.Username)
		switch {
		case strings.HasPrefix(name, q):
			prefix = append(prefix, userJSON{ID: u.ID, Username: u.Username})
		case strings.Contains(name, q):
			inner = append(inner, userJSON{ID: u.ID, Username: u.Username})
		}
	}
	out := append(prefix, inner...)
	if out == nil {
		out = []userJSON{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"users": out[:min(len(out), searchLimit)]})
}
