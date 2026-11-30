package server

import (
	"errors"
	"net/http"
	"time"

	"github.com/dbuchs7/orbithek/internal/audit"
	"github.com/dbuchs7/orbithek/internal/auth"
	"github.com/dbuchs7/orbithek/internal/item"
)

// spaceRequestRoutes are the requests for a room (ADR-0286): anyone signed
// in asks, while administrators allow it; administrators approve or
// reject; the requester may withdraw a waiting request. The routes keep
// the word space (ADR-0118).
func spaceRequestRoutes(d Deps) []Route {
	h := itemHandlers{d: d, log: d.Log}
	return []Route{
		{Method: http.MethodPost, Pattern: "/api/space-requests", Summary: "Ask an administrator for a room: a proposed key, a name and what it is for; while administrators allow requests (ADR-0286). The key is checked for its form only; an administrator chooses the final key", Handler: http.HandlerFunc(h.requestSpace), Request: spaceRequestRequest{}, Response: map[string]spaceRequestJSON{}},
		{Method: http.MethodGet, Pattern: "/api/space-requests", Summary: "The requests for a room: for administrators every waiting one, the oldest first; for everyone else their own, the newest first, with what became of them; open says whether one may ask", Handler: http.HandlerFunc(h.listSpaceRequests), Response: spaceRequestsAnswer{}},
		{Method: http.MethodPost, Pattern: "/api/space-requests/{id}/approve", Summary: "Approve a request for a room: the room is created with the key and name given, or the proposed ones, and the requester receives role in it, space-admin unless given (administrators)", Handler: http.HandlerFunc(h.approveSpaceRequest), Request: approveSpaceRequestRequest{}, Response: map[string]spaceRequestJSON{}},
		{Method: http.MethodPost, Pattern: "/api/space-requests/{id}/reject", Summary: "Reject a request for a room, with an optional reason the requester reads (administrators)", Handler: http.HandlerFunc(h.rejectSpaceRequest), Request: rejectSpaceRequestRequest{}, Response: map[string]spaceRequestJSON{}},
		{Method: http.MethodDelete, Pattern: "/api/space-requests/{id}", Summary: "Withdraw one's own request for a room while it waits", Handler: http.HandlerFunc(h.withdrawSpaceRequest)},
	}
}

// spaceRequestJSON is a request for a room. Who decided is shown to
// administrators only.
type spaceRequestJSON struct {
	ID        item.ID     `json:"id"`
	Requester auth.UserID `json:"requester"`
	// Username is the requester's, empty when the account is gone.
	Username  string     `json:"username"`
	Key       string     `json:"key"`
	Name      string     `json:"name"`
	Purpose   string     `json:"purpose"`
	Created   time.Time  `json:"created"`
	State     string     `json:"state"`
	Decided   *time.Time `json:"decided,omitempty"`
	DecidedBy string     `json:"decidedBy,omitempty"`
	// Space, SpaceName and Role are the room an approval created and the
	// requester's role in it.
	Space     string `json:"space,omitempty"`
	SpaceName string `json:"spaceName,omitempty"`
	Role      string `json:"role,omitempty"`
	Reason    string `json:"reason,omitempty"`
}

// spaceRequestsAnswer is what GET /api/space-requests answers.
type spaceRequestsAnswer struct {
	Requests []spaceRequestJSON `json:"requests"`
	// Open says whether administrators allow requests for a room.
	Open bool `json:"open"`
}

// spaceRequestRequest is what POST /api/space-requests takes.
type spaceRequestRequest struct {
	Key     string `json:"key"`
	Name    string `json:"name"`
	Purpose string `json:"purpose"`
}

// approveSpaceRequestRequest is what POST /api/space-requests/{id}/approve
// takes: an empty key or name keeps the proposed one, an empty role is
// space-admin.
type approveSpaceRequestRequest struct {
	Key  string `json:"key,omitempty"`
	Name string `json:"name,omitempty"`
	Role string `json:"role,omitempty"`
}

// rejectSpaceRequestRequest is what POST /api/space-requests/{id}/reject
// takes.
type rejectSpaceRequestRequest struct {
	Reason string `json:"reason,omitempty"`
}

// toSpaceRequestJSON words a request; admin adds who decided.
func (h itemHandlers) toSpaceRequestJSON(rq item.SpaceRequest, admin bool) spaceRequestJSON {
	id := auth.UserID(rq.Requester)
	out := spaceRequestJSON{ID: rq.ID, Requester: id, Username: h.d.DB.Accounts.Usernames([]auth.UserID{id})[id],
		Key: rq.Key, Name: rq.Name, Purpose: rq.Purpose, Created: rq.Created, State: rq.State,
		Space: rq.Space, SpaceName: rq.SpaceName, Role: roleName(rq.Role), Reason: rq.Reason}
	if !rq.Decided.IsZero() {
		at := rq.Decided
		out.Decided = &at
		if admin {
			out.DecidedBy = rq.DecidedBy
		}
	}
	return out
}

// spaceRequestsOpen says whether administrators allow requests for a room.
func (h itemHandlers) spaceRequestsOpen() bool { return h.d.DB.Site.Access().SpaceRequests }

func (h itemHandlers) requestSpace(w http.ResponseWriter, r *http.Request) {
	if !h.spaceRequestsOpen() {
		writeError(w, http.StatusForbidden, "requests for a room are not accepted here; ask an administrator")
		return
	}
	var req spaceRequestRequest
	if !decode(w, r, &req) {
		return
	}
	h.write(w, r, http.StatusCreated, func(x *item.Session, _ *item.Store) (any, error) {
		rq, err := x.RequestSpace(req.Key, req.Name, req.Purpose)
		if err != nil {
			return nil, err
		}
		h.d.DB.Audit.Record(audit.Entry{Event: audit.SpaceRequested, Actor: who(r), Addr: clientAddr(r), Subject: string(rq.ID),
			Detail: map[string]string{"key": rq.Key}})
		return map[string]spaceRequestJSON{"request": h.toSpaceRequestJSON(rq, false)}, nil
	})
}

func (h itemHandlers) listSpaceRequests(w http.ResponseWriter, r *http.Request) {
	h.readStore(w, r, func(x *item.Session, s *item.Store) (any, error) {
		out := spaceRequestsAnswer{Requests: []spaceRequestJSON{}, Open: h.spaceRequestsOpen()}
		admin := h.isAdmin(s, r) == nil
		list := x.SpaceRequests()
		if admin {
			list = s.WaitingSpaceRequests()
		}
		for _, rq := range list {
			out.Requests = append(out.Requests, h.toSpaceRequestJSON(rq, admin))
		}
		return out, nil
	})
}

func (h itemHandlers) approveSpaceRequest(w http.ResponseWriter, r *http.Request) {
	var req approveSpaceRequestRequest
	if !decode(w, r, &req) {
		return
	}
	role := item.SpaceAdmin
	if req.Role != "" {
		var ok bool
		if role, ok = roleByName[req.Role]; !ok {
			writeError(w, http.StatusBadRequest, "role must be viewer, editor or space-admin")
			return
		}
	}
	id := item.ID(r.PathValue("id"))
	h.write(w, r, http.StatusOK, func(_ *item.Session, s *item.Store) (any, error) {
		if err := h.isAdmin(s, r); err != nil {
			return nil, err
		}
		// A deleted account's requests were withdrawn with it; this
		// guards a request decided while it was being deleted.
		if rq, ok := s.SpaceRequest(id); ok {
			requester := auth.UserID(rq.Requester)
			if _, exists := h.d.DB.Accounts.Usernames([]auth.UserID{requester})[requester]; !exists {
				return nil, errRequesterGone
			}
		}
		rq, err := s.ApproveSpaceRequest(who(r), id, req.Key, req.Name, role)
		if err != nil {
			return nil, err
		}
		h.d.DB.Audit.Record(audit.Entry{Event: audit.SpaceApproved, Actor: who(r), Addr: clientAddr(r), Subject: string(rq.ID),
			Detail: map[string]string{"space": rq.Space, "requester": rq.Requester}})
		h.d.DB.Audit.Record(audit.Entry{Event: audit.RoleGranted, Actor: who(r), Addr: clientAddr(r), Subject: rq.Requester,
			Detail: map[string]string{"space": rq.Space, "role": roleName(rq.Role)}})
		return map[string]spaceRequestJSON{"request": h.toSpaceRequestJSON(rq, true)}, nil
	})
}

// errRequesterGone refuses to approve a request whose requester's account
// no longer exists.
var errRequesterGone = badInput("the requester's account no longer exists; reject the request")

func (h itemHandlers) rejectSpaceRequest(w http.ResponseWriter, r *http.Request) {
	var req rejectSpaceRequestRequest
	if !decode(w, r, &req) {
		return
	}
	id := item.ID(r.PathValue("id"))
	h.write(w, r, http.StatusOK, func(_ *item.Session, s *item.Store) (any, error) {
		if err := h.isAdmin(s, r); err != nil {
			return nil, err
		}
		rq, err := s.RejectSpaceRequest(who(r), id, req.Reason)
		if err != nil {
			return nil, err
		}
		h.d.DB.Audit.Record(audit.Entry{Event: audit.SpaceRejected, Actor: who(r), Addr: clientAddr(r), Subject: string(rq.ID),
			Detail: map[string]string{"key": rq.Key, "requester": rq.Requester}})
		return map[string]spaceRequestJSON{"request": h.toSpaceRequestJSON(rq, true)}, nil
	})
}

func (h itemHandlers) withdrawSpaceRequest(w http.ResponseWriter, r *http.Request) {
	id := item.ID(r.PathValue("id"))
	h.write(w, r, http.StatusNoContent, func(x *item.Session, _ *item.Store) (any, error) {
		if err := x.WithdrawSpaceRequest(id); err != nil {
			return nil, err
		}
		h.d.DB.Audit.Record(audit.Entry{Event: audit.SpaceWithdrawn, Actor: who(r), Addr: clientAddr(r), Subject: string(id)})
		return nil, nil
	})
}

// waitingSpaceRequests counts the requests for a room for an
// administrator, and is 0 for everyone else.
func (h authHandlers) waitingSpaceRequests(p auth.Principal) int {
	if !h.isAdmin(p) {
		return 0
	}
	n := 0
	h.d.DB.Read(func(s *item.Store) { n = len(s.WaitingSpaceRequests()) })
	return n
}

// spaceRequestFailure maps the refusals of a request beyond the budgets
// (ADR-0015, ADR-0286), or reports false.
func spaceRequestFailure(w http.ResponseWriter, err error) bool {
	switch {
	case errors.Is(err, item.ErrTooManyWaiting):
		w.Header().Set("Retry-After", "3600")
		writeError(w, http.StatusTooManyRequests, "too many of your requests are waiting; withdraw one or wait for a decision")
	case errors.Is(err, item.ErrRequestsFull):
		w.Header().Set("Retry-After", "3600")
		writeError(w, http.StatusServiceUnavailable, "too many requests are waiting; try again later")
	default:
		return false
	}
	return true
}
