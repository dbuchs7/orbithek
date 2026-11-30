package item

import (
	"errors"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/dbuchs7/orbithek/internal/budget"
)

// Requests for a room (ADR-0286). Anyone signed in asks an administrator
// for a room: a proposed key, a name and a purpose. The request is a
// system object, not an item (D1 exempts spaces): its events carry no item
// and appear in nobody's history or change feed. An administrator approves
// it, which creates the space and gives the requester a role in it in one
// batch, or rejects it with a reason; the requester may withdraw it while
// it waits.

// MaxSpaceRequestText bounds a request's purpose and a rejection's reason,
// in characters, as an account request's note is bounded (ADR-0061).
const MaxSpaceRequestText = 500

// The states of a request for a room.
const (
	RequestWaiting   = "waiting"
	RequestApproved  = "approved"
	RequestRejected  = "rejected"
	RequestWithdrawn = "withdrawn"
)

var (
	// ErrTooManyWaiting refuses a request when the requester already has
	// as many waiting as the budget allows each account.
	ErrTooManyWaiting = errors.New("too many of one's requests are waiting")
	// ErrRequestsFull refuses a request when as many wait in the whole
	// installation as the budget allows.
	ErrRequestsFull = errors.New("too many requests are waiting")
)

// SpaceRequest is a request for a room and what became of it.
type SpaceRequest struct {
	ID        ID
	Requester string
	// Key and Name are what the requester proposed.
	Key, Name string
	Purpose   string
	Created   time.Time
	State     string
	// Decided is when it was approved, rejected or withdrawn, by DecidedBy.
	Decided   time.Time
	DecidedBy string
	// Space and SpaceName are the room an approval created, with the role
	// the requester received in it.
	Space     string
	SpaceName string
	Role      Role
	// Reason is a rejection's reason, if one was given.
	Reason string
}

// checkSpaceName validates a space's display name as RenameSpace does and
// returns it trimmed.
func checkSpaceName(name string) (string, error) {
	name = strings.TrimSpace(name)
	switch {
	case name == "":
		return "", invalid("a space needs a name")
	case utf8.RuneCountInString(name) > maxSpaceName:
		return "", invalid("a space's name has at most %d characters", maxSpaceName)
	case strings.ContainsAny(name, "\n\r\t"):
		return "", invalid("a space's name is a single line")
	}
	return name, nil
}

// checkSpaceKeyFree validates a new space's key as CreateSpace does.
func (s *Store) checkSpaceKeyFree(key string) error {
	if !spaceKeyRE.MatchString(key) {
		return invalid("space key %q must be upper-case letters and digits", key)
	}
	if sp, ok := s.spaces[key]; ok {
		if sp.state != "" {
			return invalid("space key %q belonged to a deleted space and is not used again", key)
		}
		return invalid("space %q exists", key)
	}
	return nil
}

// RequestSpace asks an administrator for a room. The key is checked for
// its form only, never against the spaces there are: a refusal for a taken
// key would tell the requester of a space they cannot see (D10). An
// administrator chooses the final key at approval.
func (x *Session) RequestSpace(key, name, purpose string) (SpaceRequest, error) {
	s := x.s
	key = strings.TrimSpace(key)
	if !spaceKeyRE.MatchString(key) {
		return SpaceRequest{}, invalid("space key %q must be upper-case letters and digits", key)
	}
	name, err := checkSpaceName(name)
	if err != nil {
		return SpaceRequest{}, err
	}
	purpose = strings.TrimSpace(purpose)
	switch {
	case purpose == "":
		return SpaceRequest{}, invalid("a request for a room says what the room is for")
	case utf8.RuneCountInString(purpose) > MaxSpaceRequestText:
		return SpaceRequest{}, invalid("a request's purpose has at most %d characters", MaxSpaceRequestText)
	}
	own, all := 0, 0
	for _, id := range s.spaceRequestOrder {
		if rq := s.spaceRequests[id]; rq.State == RequestWaiting {
			all++
			if rq.Requester == x.who {
				own++
			}
		}
	}
	limits := budget.Get() // ADR-0015
	if own >= limits.SpaceRequestsPerAccount {
		return SpaceRequest{}, ErrTooManyWaiting
	}
	if all >= limits.SpaceRequests {
		return SpaceRequest{}, ErrRequestsFull
	}
	id := s.newID()
	if err := s.record(x.who, Event{Kind: SpaceRequested, Request: id, Space: key, SpaceName: name, Text: purpose}); err != nil {
		return SpaceRequest{}, err
	}
	return *s.spaceRequests[id], nil
}

// SpaceRequests lists the principal's own requests, newest first.
func (x *Session) SpaceRequests() []SpaceRequest {
	var out []SpaceRequest
	for _, id := range slices.Backward(x.s.spaceRequestOrder) {
		if rq := x.s.spaceRequests[id]; rq.Requester == x.who {
			out = append(out, *rq)
		}
	}
	return out
}

// WithdrawSpaceRequest withdraws one of the principal's own requests while
// it waits. Another's request is not found, as if it did not exist.
func (x *Session) WithdrawSpaceRequest(id ID) error {
	rq, ok := x.s.spaceRequests[id]
	if !ok || rq.Requester != x.who {
		return notFound("request %s", id)
	}
	if rq.State != RequestWaiting {
		return invalid("the request is %s; only a waiting request is withdrawn", rq.State)
	}
	return x.s.record(x.who, Event{Kind: SpaceRequestWithdrawn, Request: id})
}

// SpaceRequest returns a request by its ID (administrators).
func (s *Store) SpaceRequest(id ID) (SpaceRequest, bool) {
	rq, ok := s.spaceRequests[id]
	if !ok {
		return SpaceRequest{}, false
	}
	return *rq, true
}

// AllSpaceRequests lists every request in the order they were made.
func (s *Store) AllSpaceRequests() []SpaceRequest {
	out := make([]SpaceRequest, 0, len(s.spaceRequestOrder))
	for _, id := range s.spaceRequestOrder {
		out = append(out, *s.spaceRequests[id])
	}
	return out
}

// WaitingSpaceRequests lists the requests waiting for a decision, the
// oldest first (administrators).
func (s *Store) WaitingSpaceRequests() []SpaceRequest {
	var out []SpaceRequest
	for _, id := range s.spaceRequestOrder {
		if rq := s.spaceRequests[id]; rq.State == RequestWaiting {
			out = append(out, *rq)
		}
	}
	return out
}

// waitingSpaceRequest returns a request that waits for a decision.
func (s *Store) waitingSpaceRequest(id ID) (*SpaceRequest, error) {
	rq, ok := s.spaceRequests[id]
	if !ok {
		return nil, notFound("request %s", id)
	}
	if rq.State != RequestWaiting {
		return nil, invalid("the request is %s already", rq.State)
	}
	return rq, nil
}

// ApproveSpaceRequest creates the room a request asks for and gives the
// requester role in it, in one batch with the approval (administrators).
// An empty key or name keeps the proposed one. A key that is taken, or was
// a deleted space's, refuses the whole batch; the request keeps waiting.
func (s *Store) ApproveSpaceRequest(actor string, id ID, key, name string, role Role) (SpaceRequest, error) {
	rq, err := s.waitingSpaceRequest(id)
	if err != nil {
		return SpaceRequest{}, err
	}
	if key = strings.TrimSpace(key); key == "" {
		key = rq.Key
	}
	if strings.TrimSpace(name) == "" {
		name = rq.Name
	}
	if name, err = checkSpaceName(name); err != nil {
		return SpaceRequest{}, err
	}
	if err := s.checkSpaceKeyFree(key); err != nil {
		return SpaceRequest{}, err
	}
	if role < Viewer || role > SpaceAdmin {
		return SpaceRequest{}, invalid("unknown role %d", role)
	}
	if err := s.recordBatch(actor,
		Event{Kind: SpaceRequestApproved, Request: id, Space: key, SpaceName: name, Principal: rq.Requester, Role: role},
		Event{Kind: SpaceCreated, Space: key, SpaceName: name},
		Event{Kind: RoleGranted, Space: key, Principal: rq.Requester, Role: role},
	); err != nil {
		return SpaceRequest{}, err
	}
	return *s.spaceRequests[id], nil
}

// RejectSpaceRequest rejects a waiting request, with an optional reason
// the requester reads (administrators).
func (s *Store) RejectSpaceRequest(actor string, id ID, reason string) (SpaceRequest, error) {
	if _, err := s.waitingSpaceRequest(id); err != nil {
		return SpaceRequest{}, err
	}
	reason = strings.TrimSpace(reason)
	if utf8.RuneCountInString(reason) > MaxSpaceRequestText {
		return SpaceRequest{}, invalid("a rejection's reason has at most %d characters", MaxSpaceRequestText)
	}
	if err := s.record(actor, Event{Kind: SpaceRequestRejected, Request: id, Reason: reason}); err != nil {
		return SpaceRequest{}, err
	}
	return *s.spaceRequests[id], nil
}

// withdrawSpaceRequestsOf returns the events that withdraw every waiting
// request of a principal, as when its account is deleted.
func (s *Store) withdrawSpaceRequestsOf(principal string) []Event {
	var events []Event
	for _, id := range s.spaceRequestOrder {
		if rq := s.spaceRequests[id]; rq.Requester == principal && rq.State == RequestWaiting {
			events = append(events, Event{Kind: SpaceRequestWithdrawn, Request: id})
		}
	}
	return events
}

// spaceRequestAlert tells the requester of the decision about their own
// request for a room: approved, with the room created, or rejected
// (ADR-0289). Withdrawing is their
// own act or their account's end, and is not told. Who decided is not
// named, as the requester's list of requests does not name them; Actor is
// empty. Space and Title are the room created, or the key and name asked
// for.
//
// A new request tells the installation's administrators, who decide it,
// naming the requester and the key and name asked for
// (ADR-draft-administrators-hear-of-a-new-request); not the requester, and
// not one who became an account after it was made.
func (x *Session) spaceRequestAlert(e Event) (Notification, bool) {
	if e.Kind == SpaceRequested {
		if e.Actor == x.who || e.At.Before(x.since) || !x.s.hasSystemRole(x.who, RoleAdmin) {
			return Notification{}, false
		}
		return Notification{Seq: e.Seq, At: e.At, Actor: e.Actor, Kind: e.Kind, Space: e.Space, Title: e.SpaceName}, true
	}
	if e.Kind != SpaceRequestApproved && e.Kind != SpaceRequestRejected {
		return Notification{}, false
	}
	rq := x.s.spaceRequests[e.Request]
	if rq == nil || rq.Requester != x.who || e.Actor == x.who {
		return Notification{}, false
	}
	n := Notification{Seq: e.Seq, At: e.At, Kind: e.Kind, Space: rq.Key, Title: rq.Name}
	if e.Kind == SpaceRequestApproved {
		n.Space, n.Title = e.Space, e.SpaceName
	}
	return n, true
}

// applySpaceRequest applies a request's events; it runs live and on
// replay. The space and the role an approval brings are their own events
// of the same batch.
func (s *Store) applySpaceRequest(e Event) {
	if e.Kind == SpaceRequested {
		if s.spaceRequests == nil {
			s.spaceRequests = map[ID]*SpaceRequest{}
		}
		s.spaceRequests[e.Request] = &SpaceRequest{ID: e.Request, Requester: e.Actor, Key: e.Space, Name: e.SpaceName,
			Purpose: e.Text, Created: e.At, State: RequestWaiting}
		s.spaceRequestOrder = append(s.spaceRequestOrder, e.Request)
		return
	}
	rq := s.spaceRequests[e.Request]
	if rq == nil {
		return
	}
	rq.Decided, rq.DecidedBy = e.At, e.Actor
	switch e.Kind {
	case SpaceRequestApproved:
		rq.State, rq.Space, rq.SpaceName, rq.Role = RequestApproved, e.Space, e.SpaceName, e.Role
	case SpaceRequestRejected:
		rq.State, rq.Reason = RequestRejected, e.Reason
	case SpaceRequestWithdrawn:
		rq.State = RequestWithdrawn
	}
}
