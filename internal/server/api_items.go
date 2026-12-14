package server

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/dbuchs7/orbithek/internal/audit"
	"github.com/dbuchs7/orbithek/internal/auth"
	"github.com/dbuchs7/orbithek/internal/budget"
	"github.com/dbuchs7/orbithek/internal/diskspace"
	"github.com/dbuchs7/orbithek/internal/item"
	"github.com/dbuchs7/orbithek/internal/notes"
	querylang "github.com/dbuchs7/orbithek/internal/query"
	"github.com/dbuchs7/orbithek/internal/storage"
)

// itemRoutes are the item API (ADR-0028). Every handler acts through
// item.Store.As(principal), so the permission model (ADR-0022) decides, and
// through storage.DB.Read/Write, so commands are serialised (ADR-0008).
func itemRoutes(d Deps) []Route {
	h := itemHandlers{d: d, log: d.Log, waiting: new(atomic.Int64)}
	if h.log == nil {
		h.log = slog.New(slog.DiscardHandler)
	}
	get, post, put, del := http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete
	routes := []Route{
		{Method: get, Pattern: "/api/types", Summary: "List the item types one sees: the installation's and those of one's spaces; space narrows to those its items may have", Handler: http.HandlerFunc(h.listTypes), Response: listTypesAnswer{}},
		{Method: get, Pattern: "/api/types/templates", Summary: "The ready-made types an installation starts from: page, task, decision, topic (ADR-0204), weblink (ADR-0208) and daily note (ADR-0205); a request to read protected content makes its task of the task type when no type can hold it (ADR-0162)", Handler: http.HandlerFunc(h.typeTemplates), Response: typeTemplatesAnswer{}},
		{Method: post, Pattern: "/api/types", Summary: "Define a type or a new version of it: of the whole installation (administrators), or with space a room type of that space (its space administrators)", Handler: http.HandlerFunc(h.defineType), Response: map[string]typeJSON{}, Request: typeJSON{}},
		{Method: del, Pattern: "/api/types/{name}", Summary: "Remove a type that no item and no kanban uses (administrators; a room type also its space administrators)", Handler: http.HandlerFunc(h.removeType)},
		{Method: get, Pattern: "/api/spaces", Summary: "List the spaces one holds a role in", Handler: http.HandlerFunc(h.listSpaces), Response: listSpacesAnswer{}},
		{Method: post, Pattern: "/api/spaces", Summary: "Create a space (administrators)", Handler: http.HandlerFunc(h.createSpace), Response: map[string]spaceJSON{}, Request: spaceJSON{}},
		{Method: put, Pattern: "/api/spaces/{space}/favourite", Summary: "Mark a space one holds a role in as one's favourite; favourites come first on the start page", Handler: http.HandlerFunc(h.markFavourite)},
		{Method: put, Pattern: "/api/me/spaces/order", Summary: "Keep the order one puts one's spaces in, by key; spaces come in it wherever they are listed, those it does not name after them; an empty list goes back to the order they come in (ADR-0268)", Handler: http.HandlerFunc(h.orderSpaces), Request: spaceOrderRequest{}},
		{Method: del, Pattern: "/api/spaces/{space}/favourite", Summary: "Unmark a space as one's favourite", Handler: http.HandlerFunc(h.unmarkFavourite)},
		{Method: put, Pattern: "/api/spaces/{space}/roles/{principal}", Summary: "Grant a space role to a user ID or @group (space administrators)", Handler: http.HandlerFunc(h.grantRole), Request: grantRoleRequest{}},
		{Method: put, Pattern: "/api/groups/{group}/members/{principal}", Summary: "Add a member to a group (administrators)", Handler: http.HandlerFunc(h.addMember)},
		{Method: put, Pattern: "/api/system-roles/{role}/{principal}", Summary: "Grant a system role, admin, erasure or inspection (administrators)", Handler: http.HandlerFunc(h.grantSystemRole)},
		{Method: get, Pattern: "/api/spaces/{space}/roles", Summary: "The roles granted in a space (space administrators)", Handler: http.HandlerFunc(h.listGrants), Response: listGrantsAnswer2{}},
		{Method: del, Pattern: "/api/spaces/{space}/roles/{principal}", Summary: "Take back a role in a space (space administrators)", Handler: http.HandlerFunc(h.revokeRole)},
		{Method: get, Pattern: "/api/groups", Summary: "The groups and their members (administrators)", Handler: http.HandlerFunc(h.listGroups), Response: listGroupsAnswer{}},
		{Method: del, Pattern: "/api/groups/{group}/members/{principal}", Summary: "Take a member out of a group (administrators)", Handler: http.HandlerFunc(h.removeMember)},
		{Method: get, Pattern: "/api/system-roles", Summary: "Who holds the system roles admin, erasure and inspection (administrators)", Handler: http.HandlerFunc(h.listSystemRoles), Response: listSystemRolesAnswer{}},
		{Method: del, Pattern: "/api/system-roles/{role}/{principal}", Summary: "Take back a system role; the last administrator keeps it (administrators)", Handler: http.HandlerFunc(h.revokeSystemRole)},

		{Method: get, Pattern: "/api/audit", Summary: "The security audit trail, newest first, paged; filtered by q, event and actor (administrators)", Handler: http.HandlerFunc(h.listAudit), Response: listAuditAnswer{}},
		{Method: get, Pattern: "/api/audit/verify", Summary: "Check the audit trail's hash chain over the whole journal: entries, the newest link, and the first entry that breaks it (administrators)", Handler: http.HandlerFunc(h.verifyAudit), Response: audit.Check{}},

		{Method: get, Pattern: "/api/items", Summary: "Find readable items, paged; q narrows to items whose key, title, type, state or labels hold every word; query selects and orders them in the query language", Handler: http.HandlerFunc(h.findItems), Response: findItemsAnswer{}},
		{Method: get, Pattern: "/api/spaces/{space}/tree", Summary: "The readable children of an item (parent) or the top of a space, in sibling order, paged; with depth (1 to 5 or all) each with its readable children to that many levels in children, unpaged, at most the budget ChildPages pages, level by level, truncated beyond it, more marking a page whose children are left out (ADR-0239); hide, types separated by commas, leaves their items out, the readable items below one in its place and level (ADR-0240)", Handler: http.HandlerFunc(h.tree), Response: treeAnswer{}},
		{Method: get, Pattern: "/api/starmap", Summary: "The starmap of every space one reads: their readable items with containment, relations and shared labels; label narrows it to the items that carry it. Beyond the budget StarmapNodes, a node per space and type (group, count its items) and edges counting the links between them (grouped) (ADR-0191)", Handler: http.HandlerFunc(h.starmapAll), Response: starmapAllAnswer{}},
		{Method: get, Pattern: "/api/spaces/{space}/starmap", Summary: "The starmap of a space: its readable items, pictures and shared labels with their containment, relations, origins and labels, and related items of other spaces; truncated beyond the budget StarmapNodes", Handler: http.HandlerFunc(h.starmap), Response: starmapAnswer{}},
		{Method: get, Pattern: "/api/search", Summary: "Full-text search over readable items (q; space, type, state, label; within, a page, with scope page, tree or below), best first, paged", Handler: http.HandlerFunc(h.searchItems), Response: searchItemsAnswer{}},
		{Method: post, Pattern: "/api/items", Summary: "Create an item", Handler: http.HandlerFunc(h.createItem), Request: newItemJSON{}, Response: itemAnswer{}},
		{Method: get, Pattern: "/api/items/{ref}", Summary: "Get an item by ID or key", Handler: http.HandlerFunc(h.getItem), Response: getItemAnswer{}},
		{Method: put, Pattern: "/api/items/{ref}/title", Summary: "Set the title", Handler: http.HandlerFunc(h.setTitle), Request: titleRequest{}, Response: itemAnswer{}},
		{Method: put, Pattern: "/api/items/{ref}/labels", Summary: "Replace the labels", Handler: http.HandlerFunc(h.setLabels), Request: labelsRequest{}, Response: itemAnswer{}},
		{Method: get, Pattern: "/api/people", Summary: "The people who made or changed readable items, by username, with how many readable items each made or changed (q: holding it), most items first; only contributors to items the caller reads are named (ADR-0263, ADR-0291)", Handler: http.HandlerFunc(h.listPeople), Response: listPeopleAnswer{}},
		{Method: get, Pattern: "/api/labels", Summary: "The labels of readable items with how many carry each (space; q: holding it; tasks: count only items whose type has a workflow), most used first; pairs adds how many carry two of them at once", Handler: http.HandlerFunc(h.listLabels), Response: listLabelsAnswer{}},
		{Method: put, Pattern: "/api/items/{ref}/properties/{field}", Summary: "Set a property; null unsets it", Handler: http.HandlerFunc(h.setProperty), Request: propertyRequest{}, Response: itemAnswer{}},
		{Method: post, Pattern: "/api/items/{ref}/transitions", Summary: "Perform a workflow transition", Handler: http.HandlerFunc(h.transition), Request: transitionRequest{}, Response: itemAnswer{}},
		{Method: post, Pattern: "/api/items/{ref}/type/plan", Summary: "What changing the item to another type would do: the fields kept and dropped, the required fields still empty and the state it would be in, or the state the new type lacks (stateMissing), which refuses the change; changes nothing (ADR-0267)", Handler: http.HandlerFunc(h.planType), Request: typeRequest{}, Response: typePlan{}},
		{Method: put, Pattern: "/api/items/{ref}/type", Summary: "Change the item to another type: values the new type's fields of the same name and kind take are kept, the others dropped, properties sets fields of the new type; the state is kept, and a state the new workflow lacks refuses the change (ADR-0267, ADR-0273)", Handler: http.HandlerFunc(h.setType), Request: typeRequest{}, Response: itemAnswer{}},
		{Method: put, Pattern: "/api/items/{ref}/body", Summary: "Commit a new version of the body", Handler: http.HandlerFunc(h.commitBody), Response: itemAnswer{}, Request: commitBodyRequest{}},
		{Method: post, Pattern: "/api/items/{ref}/move", Summary: "Move the item and its subtree; with before, also place it among its new siblings", Handler: http.HandlerFunc(h.move), Request: moveRequest{}, Response: itemAnswer{}},
		{Method: post, Pattern: "/api/items/{ref}/embedded", Summary: "Create an item embedded at the end of this item's body", Handler: http.HandlerFunc(h.createEmbedded), Request: newItemJSON{}, Response: itemAnswer{}},
		{Method: get, Pattern: "/api/items/{ref}/embeds", Summary: "How the body's embeds render", Handler: http.HandlerFunc(h.embeds), Response: embedsAnswer{}},
		{Method: get, Pattern: "/api/items/{ref}/history", Summary: "The item's history", Handler: http.HandlerFunc(h.history), Response: historyAnswer{}},
		{Method: get, Pattern: "/api/items/{ref}/versions/{seq}", Summary: "The body as a BodyCommitted event of the history left it", Handler: http.HandlerFunc(h.version), Response: versionAnswer{}},
		{Method: post, Pattern: "/api/items/{ref}/versions/{seq}/restore", Summary: "Make an earlier body the current one; the current one stays in the history", Handler: http.HandlerFunc(h.restoreVersion), Response: itemAnswer{}},
		{Method: get, Pattern: "/api/items/{ref}/relations", Summary: "Relations at one end of the item (direction=outgoing|incoming)", Handler: http.HandlerFunc(h.relations), Response: relationsAnswer{}},
		{Method: get, Pattern: "/api/items/{ref}/impact", Summary: "What depends on the item (direction=affected) or what it depends on (direction=dependson), across rooms, to a depth of 1 to 5 hops or all; picture starts at one of its pictures; only readable items, never through an unreadable one; truncated beyond the budget ImpactNodes", Handler: http.HandlerFunc(h.impact), Response: impactAnswer{}},
		{Method: put, Pattern: "/api/items/{ref}/restriction", Summary: "Narrow who may read or edit the item and its subtree", Handler: http.HandlerFunc(h.restrict), Response: itemAnswer{}, Request: restrictionJSON{}},
		{Method: post, Pattern: "/api/items/{ref}/trash", Summary: "Move the item and its subtree to the trash", Handler: http.HandlerFunc(h.trash), Response: itemAnswer{}},
		{Method: post, Pattern: "/api/items/{ref}/restore", Summary: "Restore a trashed item and its subtree", Handler: http.HandlerFunc(h.restore), Response: itemAnswer{}},
		{Method: post, Pattern: "/api/items/{ref}/purge", Summary: "Delete a trashed item for good; its content becomes unrecoverable", Handler: http.HandlerFunc(h.purge), Response: itemAnswer{}},
		{Method: post, Pattern: "/api/items/{ref}/redact", Summary: "Erase an item at once, with a logged reason (erasure role)", Handler: http.HandlerFunc(h.redact), Response: itemAnswer{}, Request: redactRequest{}},
		{Method: post, Pattern: "/api/relations", Summary: "Add a typed relation", Handler: http.HandlerFunc(h.addRelation), Response: map[string]relationJSON{}, Request: addRelationRequest{}},
		{Method: del, Pattern: "/api/relations/{id}", Summary: "Remove a relation", Handler: http.HandlerFunc(h.removeRelation)},
	}
	routes = append(routes, commentRoutes(h)...)
	routes = append(routes, pdfRoutes(h)...)
	routes = append(routes, copyRoutes(h)...)
	routes = append(routes, spaceTrashRoutes(h)...)
	routes = append(routes, secretRoutes(h)...)
	routes = append(routes, exportRoutes(h)...)
	routes = append(routes, linkCheckRoutes(h)...)
	routes = append(routes, gitFileRoutes(h)...)
	routes = append(routes, webLinkRoutes(h)...)
	routes = append(routes, governanceRoutes(h)...)
	routes = append(routes, kanbanRoutes(h)...)
	routes = append(routes, attachmentRoutes(h)...)
	routes = append(routes, topicRoutes(h)...)
	routes = append(routes, faceRoutes(h)...)
	routes = append(routes, originalRoutes(h)...)
	routes = append(routes, photoRoutes(h)...)
	routes = append(routes, albumLinkRoutes(h)...)
	routes = append(routes, duplicateRoutes(h)...)
	routes = append(routes, retentionRoutes(h)...)
	routes = append(routes, trashRetentionRoutes(h)...)
	routes = append(routes, conversationRoutes(h)...)
	routes = append(routes, noteRoutes(h)...)
	routes = append(routes, noteImportRoutes(h)...)
	routes = append(routes, watchRoutes(h)...)
	routes = append(routes, changeRoutes(h)...)
	routes = append(routes, dailyRoutes(h)...)
	routes = append(routes, contextRoutes(h)...)
	routes = append(routes, whiteboardRoutes(h)...)
	return append(routes, liveRoutes(h)...)
}

type itemHandlers struct {
	d   Deps
	log *slog.Logger
	// waiting counts the requests of the change feed held waiting for a
	// change (ADR-0121), bounded by the budget ChangesWaiting.
	waiting *atomic.Int64
}

// who is the item-store principal of a request: the user's permanent ID.
func who(r *http.Request) string {
	p, _ := PrincipalFrom(r.Context())
	return string(p.User)
}

// fail answers an item-model error with its HTTP status.
func (h itemHandlers) fail(w http.ResponseWriter, err error) {
	var qe *querylang.Error
	if spaceRequestFailure(w, err) {
		return
	}
	switch {
	case errors.As(err, &qe):
		// A mistake in a query says where it is (ADR-0136).
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": qe.Error(), "at": qe.Pos})
	case errors.Is(err, item.ErrReferenced):
		writeError(w, http.StatusConflict, err.Error())
	case errors.Is(err, item.ErrValidation):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, item.ErrNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, item.ErrForbidden):
		writeError(w, http.StatusForbidden, err.Error())
	case errors.Is(err, errBadInput), errors.Is(err, notes.ErrInvalid):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, notes.ErrNotFound):
		writeError(w, http.StatusNotFound, "note not found")
	case errors.Is(err, storage.ErrNothingNew):
		// Nothing new is made from the critical level on (ADR-0163).
		writeError(w, http.StatusInsufficientStorage, NothingNewMessage)
	case errors.Is(err, storage.ErrNoSpace):
		// The storage is almost full (ADR-0150): uploads are refused from
		// the critical level on, every other change below the floor.
		writeError(w, http.StatusInsufficientStorage, "the storage is almost full; an administrator has to make room")
	default:
		h.log.Error("request failed", "err", err)
		writeError(w, http.StatusInternalServerError, "the change was not made")
	}
}

// NothingNewMessage answers a command that would make something new while
// the storage is almost full (ADR-0163).
const NothingNewMessage = "The storage is almost full: no new pages, tasks or rooms can be created until there is room again. Reading, editing existing entries and deleting stay possible."

var errBadInput = errors.New("bad input")

func badInput(format string, args ...any) error {
	return fmt.Errorf("%w: %s", errBadInput, fmt.Sprintf(format, args...))
}

// read runs fn on a read-only view and answers its result.
func (h itemHandlers) read(w http.ResponseWriter, r *http.Request, fn func(*item.Session) (any, error)) {
	var out any
	var err error
	h.d.DB.Read(func(s *item.Store) { out, err = fn(s.As(who(r))) })
	if err != nil {
		h.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// readStore is read for a reader that also needs the store itself, such
// as the groups a principal names.
func (h itemHandlers) readStore(w http.ResponseWriter, r *http.Request, fn func(*item.Session, *item.Store) (any, error)) {
	var out any
	var err error
	h.d.DB.Read(func(s *item.Store) { out, err = fn(s.As(who(r)), s) })
	if err != nil {
		h.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// write runs fn as the single writer and answers its result; a nil result
// answers 204.
func (h itemHandlers) write(w http.ResponseWriter, r *http.Request, status int, fn func(*item.Session, *item.Store) (any, error)) {
	// A full file system only reads, apart from what makes room (ADR-0150).
	if h.d.DB.Space() == diskspace.Full && !freesSpace(r) {
		h.fail(w, storage.ErrNoSpace)
		return
	}
	var out any
	err := h.d.DB.Write(func(s *item.Store) error {
		var err error
		out, err = fn(s.As(who(r)), s)
		return err
	})
	if err == nil && h.d.Collab != nil {
		// A command may have erased an item or changed who may see it;
		// live sessions follow at once (ADR-0010, ADR-0026). This runs
		// outside the store's lock: the hub calls the store under its own.
		h.d.Collab.Revalidate()
	}
	if err == nil && h.d.Whiteboards != nil {
		h.d.Whiteboards.Revalidate()
	}
	if err == nil && h.d.Conversations != nil {
		h.d.Conversations.Notice(h.d.DB)
	}
	switch {
	case err != nil:
		h.fail(w, err)
	case out == nil:
		w.WriteHeader(http.StatusNoContent)
	default:
		writeJSON(w, status, out)
	}
}

// decode reads the request body or answers the error; it reports success.
func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	if err := readJSON(w, r, v); err != nil {
		badRequest(w, err)
		return false
	}
	return true
}

// decodeLarge is decode for a route whose request carries the blocks of an
// item's body, read up to the budget BodyRequestBytes (ADR-0015).
func decodeLarge(w http.ResponseWriter, r *http.Request, v any) bool {
	if err := readJSONUpTo(w, r, v, bodyRequestLimit()); err != nil {
		badRequest(w, err)
		return false
	}
	return true
}

// bodyRequestLimit is the largest request that carries a body: never less
// than an ordinary request may be, should RequestBody be set higher.
func bodyRequestLimit() int64 {
	b := budget.Get()
	return max(b.BodyRequestBytes, b.RequestBody)
}

// resolveItem finds a readable item by ID or by current or former key.
func resolveItem(x *item.Session, ref string) (item.Item, error) {
	it, err := x.Get(item.ID(ref))
	if errors.Is(err, item.ErrNotFound) {
		return x.ByKey(ref)
	}
	return it, err
}

func (h itemHandlers) isAdmin(s *item.Store, r *http.Request) error {
	if !s.HasSystemRole(who(r), item.RoleAdmin) {
		return fmt.Errorf("%w: administrators only", item.ErrForbidden)
	}
	return nil
}

// --- types, spaces, roles ---------------------------------------------------

// listTypes lists the types the caller sees: the installation's and those
// of the spaces they hold a role in; with space, only those items there
// may have (ADR-0201). Each says whether the caller may change it.
func (h itemHandlers) listTypes(w http.ResponseWriter, r *http.Request) {
	space := r.URL.Query().Get("space")
	h.read(w, r, func(x *item.Session) (any, error) {
		out := []typeJSON{}
		for _, td := range x.Types(space) {
			j := toTypeJSON(td)
			j.Editable = x.MayDefineTypes(td.Space)
			out = append(out, j)
		}
		return map[string]any{"types": out}, nil
	})
}

func (h itemHandlers) typeTemplates(w http.ResponseWriter, r *http.Request) {
	out := []typeJSON{}
	for _, td := range item.TypeTemplates() {
		out = append(out, toTypeJSON(td))
	}
	writeJSON(w, http.StatusOK, map[string]any{"templates": out})
}

func (h itemHandlers) defineType(w http.ResponseWriter, r *http.Request) {
	var req typeJSON
	if !decode(w, r, &req) {
		return
	}
	h.write(w, r, http.StatusCreated, func(x *item.Session, s *item.Store) (any, error) {
		td, err := req.toTypeDef()
		if err != nil {
			return nil, err
		}
		// A type names a template that is there (ADR-0167).
		if td.Template != "" && h.d.DB.Site.NewestWordTemplate(td.Template) == 0 {
			return nil, fmt.Errorf("%w: there is no Word template %q", item.ErrValidation, td.Template)
		}
		// A room type is its space's administrators' to define, through
		// their session (ADR-0201).
		if req.Space != "" {
			td, err := x.DefineType(td)
			if err != nil {
				return nil, err
			}
			j := toTypeJSON(td)
			j.Editable = true
			return map[string]typeJSON{"type": j}, nil
		}
		if err := h.isAdmin(s, r); err != nil {
			return nil, err
		}
		if err := s.DefineType(who(r), td); err != nil {
			return nil, err
		}
		j := toTypeJSON(s.Type(req.Name))
		j.Editable = true
		return map[string]typeJSON{"type": j}, nil
	})
}

// removeType takes a type out of use (ADR-0094).
func (h itemHandlers) removeType(w http.ResponseWriter, r *http.Request) {
	h.write(w, r, http.StatusNoContent, func(x *item.Session, s *item.Store) (any, error) {
		name := r.PathValue("name")
		// A room type is removed by its space's administrators (ADR-0201);
		// one of a space deleted since, by the installation's.
		if sp := s.Type(name).Space; sp != "" && s.HasSpace(sp) {
			return nil, x.RemoveType(name)
		}
		if err := h.isAdmin(s, r); err != nil {
			return nil, err
		}
		return nil, s.RemoveType(who(r), name)
	})
}

func (h itemHandlers) listSpaces(w http.ResponseWriter, r *http.Request) {
	h.read(w, r, func(x *item.Session) (any, error) {
		out := []spaceJSON{}
		favourites := h.d.DB.Accounts.Favourites(auth.UserID(who(r)))
		for _, sp := range x.Spaces() {
			out = append(out, spaceJSON{Key: sp.Key, Name: sp.Name, Role: roleName(x.Role(sp.Key)), Icon: spaceIconTag(h.d.DB.Site, sp.Key),
				Favourite: slices.Contains(favourites, sp.Key)})
		}
		inOwnOrder(out, h.d.DB.Accounts.SpaceOrder(auth.UserID(who(r))))
		return map[string]any{"spaces": out}, nil
	})
}

// inOwnOrder puts spaces in the order a person gave them
// (ADR-0268): those the order names first,
// as it names them, the others after them as they came.
func inOwnOrder(spaces []spaceJSON, order []string) {
	if len(order) == 0 {
		return
	}
	at := make(map[string]int, len(order))
	for i, key := range order {
		at[key] = i
	}
	place := func(sp spaceJSON) int {
		if i, ok := at[sp.Key]; ok {
			return i
		}
		return len(order)
	}
	slices.SortStableFunc(spaces, func(a, b spaceJSON) int { return cmp.Compare(place(a), place(b)) })
}

// spaceOrderRequest is the order a person puts their spaces in.
type spaceOrderRequest struct {
	Spaces []string `json:"spaces"`
}

// orderSpaces keeps a person's order of spaces with their account. Keys
// of spaces one holds no role in are left out without a word: such a
// space does not exist for the caller (D10).
func (h itemHandlers) orderSpaces(w http.ResponseWriter, r *http.Request) {
	var req spaceOrderRequest
	if !decode(w, r, &req) {
		return
	}
	held := map[string]bool{}
	h.d.DB.Read(func(s *item.Store) {
		for _, sp := range s.As(who(r)).Spaces() {
			held[sp.Key] = true
		}
	})
	var order []string
	for _, key := range req.Spaces {
		if held[key] {
			order = append(order, key)
		}
	}
	switch err := h.d.DB.Accounts.SetSpaceOrder(auth.UserID(who(r)), order); {
	case errors.Is(err, auth.ErrInvalid):
		writeError(w, http.StatusBadRequest, err.Error())
	case err != nil:
		h.fail(w, err)
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

// markFavourite and unmarkFavourite keep the spaces a person marked as
// favourites, with their account (ADR-0145). Only a space one holds a role
// in can be marked; one that is not found answers 404, as for a space one
// may not see. Unmarking is allowed for any key, so a favourite outlives
// neither a lost role nor a removed space for long.
func (h itemHandlers) markFavourite(w http.ResponseWriter, r *http.Request) {
	h.setFavourite(w, r, true)
}

func (h itemHandlers) unmarkFavourite(w http.ResponseWriter, r *http.Request) {
	h.setFavourite(w, r, false)
}

func (h itemHandlers) setFavourite(w http.ResponseWriter, r *http.Request, on bool) {
	space := r.PathValue("space")
	if on {
		var held bool
		h.d.DB.Read(func(s *item.Store) { held = s.As(who(r)).Role(space) >= item.Viewer })
		if !held {
			h.fail(w, fmt.Errorf("space %s: %w", space, item.ErrNotFound))
			return
		}
	}
	switch err := h.d.DB.Accounts.SetFavourite(auth.UserID(who(r)), space, on); {
	case errors.Is(err, auth.ErrInvalid):
		writeError(w, http.StatusBadRequest, err.Error())
	case err != nil:
		h.fail(w, err)
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

func (h itemHandlers) createSpace(w http.ResponseWriter, r *http.Request) {
	var req spaceJSON
	if !decode(w, r, &req) {
		return
	}
	h.write(w, r, http.StatusCreated, func(_ *item.Session, s *item.Store) (any, error) {
		if err := h.isAdmin(s, r); err != nil {
			return nil, err
		}
		if err := s.CreateSpace(who(r), req.Key, req.Name); err != nil {
			return nil, err
		}
		return map[string]spaceJSON{"space": req}, nil
	})
}

var roleByName = map[string]item.Role{"viewer": item.Viewer, "editor": item.Editor, "space-admin": item.SpaceAdmin}

// roleName is the API name of a role, or empty for none.
func roleName(r item.Role) string {
	for name, role := range roleByName {
		if role == r {
			return name
		}
	}
	return ""
}

func (h itemHandlers) grantRole(w http.ResponseWriter, r *http.Request) {
	var req grantRoleRequest
	if !decode(w, r, &req) {
		return
	}
	role, ok := roleByName[req.Role]
	if !ok {
		writeError(w, http.StatusBadRequest, "role must be viewer, editor or space-admin")
		return
	}
	h.write(w, r, 0, func(x *item.Session, s *item.Store) (any, error) {
		// Whoever administers the room learns whether the principal
		// exists; whoever does not is refused by Grant as before
		// (ADR-0255).
		if _, err := x.SpaceGrants(r.PathValue("space")); err == nil {
			if err := h.existing(s, []string{r.PathValue("principal")}); err != nil {
				return nil, err
			}
		}
		if err := x.Grant(r.PathValue("space"), r.PathValue("principal"), role); err != nil {
			return nil, err
		}
		h.d.DB.Audit.Record(audit.Entry{Event: audit.RoleGranted, Actor: who(r), Addr: clientAddr(r), Subject: r.PathValue("principal"),
			Detail: map[string]string{"space": r.PathValue("space"), "role": req.Role}})
		return nil, nil
	})
}

func (h itemHandlers) addMember(w http.ResponseWriter, r *http.Request) {
	h.write(w, r, 0, func(_ *item.Session, s *item.Store) (any, error) {
		if err := h.isAdmin(s, r); err != nil {
			return nil, err
		}
		// A group's member is an account: groups do not hold groups, and
		// a member no account answers to would make an empty group look
		// filled (ADR-0256).
		if err := h.account(r.PathValue("principal")); err != nil {
			return nil, err
		}
		if err := s.AddToGroup(who(r), r.PathValue("group"), r.PathValue("principal")); err != nil {
			return nil, err
		}
		h.d.DB.Audit.Record(audit.Entry{Event: audit.GroupMember, Actor: who(r), Addr: clientAddr(r), Subject: r.PathValue("principal"),
			Detail: map[string]string{"group": r.PathValue("group")}})
		return nil, nil
	})
}

func (h itemHandlers) grantSystemRole(w http.ResponseWriter, r *http.Request) {
	role := r.PathValue("role")
	if role != item.RoleAdmin && role != item.RoleErasure && role != item.RoleInspection {
		writeError(w, http.StatusBadRequest, "role must be admin, erasure or inspection")
		return
	}
	h.write(w, r, 0, func(_ *item.Session, s *item.Store) (any, error) {
		if err := h.isAdmin(s, r); err != nil {
			return nil, err
		}
		// A system role goes to an account (ADR-0256).
		if err := h.account(r.PathValue("principal")); err != nil {
			return nil, err
		}
		if err := s.GrantSystemRole(who(r), r.PathValue("principal"), role); err != nil {
			return nil, err
		}
		h.d.DB.Audit.Record(audit.Entry{Event: audit.SystemRole, Actor: who(r), Addr: clientAddr(r), Subject: r.PathValue("principal"), Detail: map[string]string{"role": role}})
		return nil, nil
	})
}

// listGrants lists the roles granted in a space (ADR-0048).
func (h itemHandlers) listGrants(w http.ResponseWriter, r *http.Request) {
	type grantJSON struct {
		Principal string `json:"principal"`
		Role      string `json:"role"`
		// Unknown marks a grant that reaches nobody: no account has the
		// ID, or the group has no members (ADR-0255).
		Unknown bool `json:"unknown,omitempty"`
	}
	var out []grantJSON
	var err error
	h.d.DB.Read(func(s *item.Store) {
		var grants []item.Grant
		if grants, err = s.As(who(r)).SpaceGrants(r.PathValue("space")); err != nil {
			return
		}
		out = make([]grantJSON, 0, len(grants))
		for _, g := range grants {
			out = append(out, grantJSON{Principal: g.Principal, Role: roleName(g.Role), Unknown: h.existing(s, []string{g.Principal}) != nil})
		}
	})
	if err != nil {
		h.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"roles": out})
}

// hasAccount reports whether one of the members is the ID of an account;
// a member stored before accounts were checked may be none (ADR-0256).
func (h itemHandlers) hasAccount(members []string) bool {
	if len(members) == 0 {
		return false
	}
	ids := make([]auth.UserID, len(members))
	for i, m := range members {
		ids[i] = auth.UserID(m)
	}
	return len(h.d.DB.Accounts.Usernames(ids)) > 0
}

// withoutAccount lists the principals that are not the ID of an account.
func (h itemHandlers) withoutAccount(principals []string) []string {
	ids := make([]auth.UserID, len(principals))
	for i, p := range principals {
		ids[i] = auth.UserID(p)
	}
	known := h.d.DB.Accounts.Usernames(ids)
	var out []string
	for _, p := range principals {
		if _, ok := known[auth.UserID(p)]; !ok {
			out = append(out, p)
		}
	}
	return out
}

// account refuses a principal that is not the ID of an account.
func (h itemHandlers) account(principal string) error {
	if _, ok := h.d.DB.Accounts.Usernames([]auth.UserID{auth.UserID(principal)})[auth.UserID(principal)]; !ok {
		return fmt.Errorf("%w: there is no user %s", item.ErrValidation, principal)
	}
	return nil
}

// unknownReaders marks, on each protected passage the caller sees the
// readers of, those that reach nobody: no account has the ID, or the
// group has no members (ADR-0256).
func (h itemHandlers) unknownReaders(s *item.Store, j itemJSON) itemJSON {
	for i := range j.Secrets {
		for _, p := range j.Secrets[i].Readers {
			if h.existing(s, []string{p}) != nil {
				j.Secrets[i].UnknownReaders = append(j.Secrets[i].UnknownReaders, p)
			}
		}
	}
	return j
}

// existing refuses principals that reach nobody: a group is named with
// "@" and has a member with an account, anything else is the ID of an
// account. A grant, a restriction or a reader of such a name would open
// nothing to anyone and look as if it did (ADR-0078, ADR-0255,
// ADR-0256).
func (h itemHandlers) existing(s *item.Store, principals []string) error {
	var users []auth.UserID
	for _, p := range principals {
		if g, ok := strings.CutPrefix(p, "@"); ok {
			if !h.hasAccount(s.GroupMembers(g)) {
				return fmt.Errorf("%w: there is no group %s", item.ErrValidation, p)
			}
		} else {
			users = append(users, auth.UserID(p))
		}
	}
	if len(users) == 0 {
		return nil
	}
	known := h.d.DB.Accounts.Usernames(users)
	for _, u := range users {
		if _, ok := known[u]; !ok {
			return fmt.Errorf("%w: there is no user %s", item.ErrValidation, u)
		}
	}
	return nil
}

func (h itemHandlers) revokeRole(w http.ResponseWriter, r *http.Request) {
	h.write(w, r, 0, func(x *item.Session, _ *item.Store) (any, error) {
		if err := x.Revoke(r.PathValue("space"), r.PathValue("principal")); err != nil {
			return nil, err
		}
		h.d.DB.Audit.Record(audit.Entry{Event: audit.RoleRevoked, Actor: who(r), Addr: clientAddr(r), Subject: r.PathValue("principal"),
			Detail: map[string]string{"space": r.PathValue("space")}})
		return nil, nil
	})
}

func (h itemHandlers) listGroups(w http.ResponseWriter, r *http.Request) {
	h.adminRead(w, r, func(s *item.Store) any {
		out := []map[string]any{}
		groups := s.Groups()
		for _, name := range slices.Sorted(maps.Keys(groups)) {
			g := map[string]any{"name": name, "members": groups[name]}
			// Members without an account, stored before ADR-0256, are
			// named; a group of none but them reaches nobody
			// (ADR-0257).
			if unknown := h.withoutAccount(groups[name]); len(unknown) > 0 {
				g["unknown"] = unknown
				g["reachesNobody"] = len(unknown) == len(groups[name])
			}
			out = append(out, g)
		}
		return map[string]any{"groups": out}
	})
}

func (h itemHandlers) removeMember(w http.ResponseWriter, r *http.Request) {
	h.write(w, r, 0, func(_ *item.Session, s *item.Store) (any, error) {
		if err := h.isAdmin(s, r); err != nil {
			return nil, err
		}
		if err := s.RemoveFromGroup(who(r), r.PathValue("group"), r.PathValue("principal")); err != nil {
			return nil, err
		}
		h.d.DB.Audit.Record(audit.Entry{Event: audit.GroupLeft, Actor: who(r), Addr: clientAddr(r), Subject: r.PathValue("principal"),
			Detail: map[string]string{"group": r.PathValue("group")}})
		return nil, nil
	})
}

func (h itemHandlers) listSystemRoles(w http.ResponseWriter, r *http.Request) {
	h.adminRead(w, r, func(s *item.Store) any {
		out := []map[string]any{}
		holders := s.SystemRoles()
		for _, p := range slices.Sorted(maps.Keys(holders)) {
			if len(holders[p]) > 0 {
				x := map[string]any{"principal": p, "roles": holders[p]}
				if h.account(p) != nil {
					x["unknown"] = true
				}
				out = append(out, x)
			}
		}
		return map[string]any{"holders": out}
	})
}

func (h itemHandlers) revokeSystemRole(w http.ResponseWriter, r *http.Request) {
	h.write(w, r, 0, func(_ *item.Session, s *item.Store) (any, error) {
		if err := h.isAdmin(s, r); err != nil {
			return nil, err
		}
		// The last administrator with an account keeps the role: a holder
		// without one administers nothing (ADR-0257), and neither does a
		// suspended account (ADR-0262).
		if p := r.PathValue("principal"); r.PathValue("role") == item.RoleAdmin && h.account(p) == nil {
			if !(authHandlers{d: h.d}).otherAdminSignsIn(s, auth.UserID(p)) {
				return nil, fmt.Errorf("%w: %s is the last administrator", item.ErrValidation, p)
			}
		}
		if err := s.RevokeSystemRole(who(r), r.PathValue("principal"), r.PathValue("role")); err != nil {
			return nil, err
		}
		h.d.DB.Audit.Record(audit.Entry{Event: audit.SystemRoleTaken, Actor: who(r), Addr: clientAddr(r), Subject: r.PathValue("principal"),
			Detail: map[string]string{"role": r.PathValue("role")}})
		return nil, nil
	})
}

// adminRead answers a read only administrators may make.
func (h itemHandlers) adminRead(w http.ResponseWriter, r *http.Request, fn func(s *item.Store) any) {
	var out any
	var err error
	h.d.DB.Read(func(s *item.Store) {
		if err = h.isAdmin(s, r); err == nil {
			out = fn(s)
		}
	})
	if err != nil {
		h.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// verifyAudit checks the trail's chain (ADR-0123). It reads the whole
// journal, so it is asked for, not run with every listing.
func (h itemHandlers) verifyAudit(w http.ResponseWriter, r *http.Request) {
	admin := false
	h.d.DB.Read(func(s *item.Store) { admin = s.HasSystemRole(who(r), item.RoleAdmin) })
	if !admin {
		writeError(w, http.StatusForbidden, "administrators only")
		return
	}
	c, err := h.d.DB.Audit.Verify(time.Now())
	if err != nil {
		h.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, c)
}

func (h itemHandlers) listAudit(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, before := 100, 0
	var err error
	if v := q.Get("limit"); v != "" {
		if limit, err = strconv.Atoi(v); err != nil || limit < 1 || limit > budget.Get().PageItems {
			writeError(w, http.StatusBadRequest, fmt.Sprintf("limit must be 1 to %d", budget.Get().PageItems))
			return
		}
	}
	if v := q.Get("before"); v != "" {
		if before, err = strconv.Atoi(v); err != nil || before < 1 {
			writeError(w, http.StatusBadRequest, "before must be a sequence number")
			return
		}
	}
	admin := false
	h.d.DB.Read(func(s *item.Store) { admin = s.HasSystemRole(who(r), item.RoleAdmin) })
	if !admin {
		writeError(w, http.StatusForbidden, "administrators only")
		return
	}
	// The trail's filter (ADR-0098): words of the event, who acted, what
	// it is about and its details; event, an exact event; actor, a user ID.
	text, event, actor := q.Get("q"), q.Get("event"), q.Get("actor")
	var keep func(audit.Entry) bool
	if strings.TrimSpace(text) != "" || event != "" || actor != "" {
		names := map[auth.UserID]string{}
		name := func(id string) string {
			if n, ok := names[auth.UserID(id)]; ok {
				return n
			}
			n := h.d.DB.Accounts.Usernames([]auth.UserID{auth.UserID(id)})[auth.UserID(id)]
			names[auth.UserID(id)] = n
			return n
		}
		keep = func(e audit.Entry) bool {
			if (event != "" && e.Event != event) || (actor != "" && e.Actor != actor) {
				return false
			}
			words := []string{e.Event, e.Actor, name(e.Actor), e.Addr, e.Subject}
			for k, v := range e.Detail {
				words = append(words, k, v)
			}
			return item.HasWords(strings.Join(words, " "), text)
		}
	}
	entries, err := h.d.DB.Audit.ListAll(before, limit, keep)
	if err != nil {
		h.fail(w, err)
		return
	}
	res := map[string]any{"entries": nonNilSlice(entries)}
	if len(entries) == limit {
		res["next"] = entries[len(entries)-1].Seq
	}
	writeJSON(w, http.StatusOK, res)
}

// --- items -------------------------------------------------------------------

func (h itemHandlers) findItems(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, ok := parseLimit(w, q)
	if !ok {
		return
	}
	where, ok := parseWhere(w, q)
	if !ok {
		return
	}
	query := item.Query{Space: q.Get("space"), Type: q.Get("type"), State: q.Get("state"), Parent: item.ID(q.Get("parent")),
		IncludeDeleted: q.Get("deleted") == "true", Label: q.Get("label"), WhereText: where, Text: q.Get("q")}
	h.read(w, r, func(x *item.Session) (any, error) {
		find := x.FindPage
		if q.Has("query") {
			// The query language (ADR-0136) narrows the listing further.
			find = func(base item.Query, after item.ID, limit int) ([]item.Item, int, item.ID, error) {
				return x.SelectPage(base, q.Get("query"), h.queryEnv(), after, limit)
			}
		}
		page, total, next, err := find(query, item.ID(q.Get("after")), limit)
		var qe *querylang.Error
		switch {
		case errors.As(err, &qe):
			return nil, err
		case err != nil:
			return nil, badInput("%s", strings.TrimPrefix(err.Error(), item.ErrValidation.Error()+": "))
		}
		res := map[string]any{"total": map[string]any{"value": total, "exact": true}}
		if next != "" {
			res["next"] = next
		}
		out := make([]itemJSON, len(page))
		ids := make([]item.ID, len(page))
		for i, it := range page {
			ids[i] = it.ID
		}
		// What each item is related to, as far as the caller may read it
		// (ADR-0137, D10).
		related := x.RelationSummaries(ids)
		// When each changed, for a view's column updated (ADR-0203).
		changed := x.LastChanges(ids)
		for i, it := range page {
			out[i] = toItemJSON(it)
			out[i].RelationCount, out[i].WaitingOn = related[it.ID][0], related[it.ID][1]
			if at, ok := changed[it.ID]; ok {
				out[i].Updated = &at
			}
		}
		res["items"] = out
		return res, nil
	})
}

// queryEnv is what a query reads besides the items (ADR-0136): the time,
// and the accounts a name in a user condition stands for, by username in
// any case. The accounts are listed once per request, when a condition
// names someone.
func (h itemHandlers) queryEnv() item.QueryEnv {
	var byName map[string][]string
	return item.QueryEnv{Now: time.Now(), Users: func(name string) []string {
		if byName == nil {
			byName = map[string][]string{}
			for _, u := range h.d.DB.Accounts.Users() {
				k := strings.ToLower(u.Username)
				byName[k] = append(byName[k], string(u.ID))
			}
		}
		return byName[strings.ToLower(name)]
	}}
}

// usernames returns the words a user is found by in a search: their
// username, never their mail address, nor their display name, which only
// they see (ADR-0246; ADR-0263).
// Each user is looked up once per request.
func (h itemHandlers) usernames() func(user string) string {
	known := map[string]string{}
	return func(user string) string {
		if user == "" {
			return ""
		}
		if n, ok := known[user]; ok {
			return n
		}
		n := h.d.DB.Accounts.Usernames([]auth.UserID{auth.UserID(user)})[auth.UserID(user)]
		known[user] = n
		return n
	}
}

// listPeople names the people who made or changed readable items, with
// how many each made or changed, those whose username holds q, most items
// first: the suggestions of the search at the top (ADR-0263,
// ADR-0291). It names
// only contributors to items the caller reads, so it cannot list the
// accounts.
func (h itemHandlers) listPeople(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	name := h.usernames()
	h.read(w, r, func(x *item.Session) (any, error) {
		type person struct {
			User     string `json:"user"`
			Username string `json:"username"`
			Count    int    `json:"count"`
		}
		all := []person{}
		for user, n := range x.Contributors() {
			un := name(user)
			if un == "" || !item.HasWords(un, q) {
				continue
			}
			all = append(all, person{User: user, Username: un, Count: n})
		}
		slices.SortFunc(all, func(a, b person) int {
			if a.Count != b.Count {
				return b.Count - a.Count
			}
			return strings.Compare(strings.ToLower(a.Username), strings.ToLower(b.Username))
		})
		page := all[:min(len(all), budget.Get().PageItems)]
		return map[string]any{"people": page, "total": map[string]any{"value": len(all), "exact": true}}, nil
	})
}

// parseWhere reads the where conditions of a listing (ADR-0074): each
// where=<field>=<value> requires the field to read as the value, a date as
// YYYY-MM-DD; e.g. where=source-id=abc finds an item by its identifier in
// another system.
func parseWhere(w http.ResponseWriter, q url.Values) (map[string]string, bool) {
	if len(q["where"]) == 0 {
		return nil, true
	}
	out := map[string]string{}
	for _, c := range q["where"] {
		name, value, ok := strings.Cut(c, "=")
		if !ok || name == "" {
			writeError(w, http.StatusBadRequest, "where is <field>=<value>")
			return nil, false
		}
		out[name] = value
	}
	return out, true
}

// searchItems answers a full-text search (ADR-0033).
func (h itemHandlers) searchItems(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, ok := parseLimit(w, q)
	if !ok {
		return
	}
	where, ok := parseWhere(w, q)
	if !ok {
		return
	}
	query := item.Query{Space: q.Get("space"), Type: q.Get("type"), State: q.Get("state"), Label: q.Get("label"), WhereText: where, Names: h.usernames(), Scope: q.Get("scope")}
	p, _ := PrincipalFrom(r.Context())
	h.readStore(w, r, func(x *item.Session, s *item.Store) (any, error) {
		// A search field in a text narrows to a page, named by its ID or
		// key (ADR-0264); one the caller does
		// not read is not found (D10).
		if ref := q.Get("within"); ref != "" {
			page, err := resolveItem(x, ref)
			if err != nil {
				return nil, err
			}
			query.Within = page.ID
		}
		start := time.Now()
		all, err := x.Search(q.Get("q"), query)
		if h.d.Metrics != nil {
			h.d.Metrics.ObserveSearch(time.Since(start))
		}
		if err != nil {
			return nil, err
		}
		page, res, err := paged(all, func(hit item.Hit) item.ID { return hit.Item.ID }, item.ID(q.Get("after")), limit)
		if err != nil {
			return nil, err
		}
		out := make([]hitJSON, len(page))
		for i, hit := range page {
			out[i] = hitJSON{Item: toItemJSON(hit.Item), Score: hit.Score, Stars: hit.Stars, Snippet: hit.Snippet, Comment: hit.Comment,
				Matched: nonNil(hit.Matched), Missing: nonNil(hit.Missing), Conversation: h.hitConversation(s, hit.Item, p.User)}
		}
		res["hits"] = out
		return res, nil
	})
}

type hitJSON struct {
	Item  itemJSON `json:"item"`
	Score int      `json:"score"`
	// Stars rate the hit from 1 to 5 (ADR-0072).
	Stars   int    `json:"stars"`
	Snippet string `json:"snippet,omitempty"`
	// Comment is the comment the snippet comes from (ADR-0035).
	Comment item.ID `json:"comment,omitempty"`
	// Matched and Missing are the words of the search the item holds and
	// does not, as typed (ADR-0083).
	Matched []string `json:"matched"`
	Missing []string `json:"missing"`
	// Conversation names the conversation of direct messages a hit
	// belongs to, so the hit leads into it (ADR-0305).
	Conversation *hitConversationJSON `json:"conversation,omitempty"`
}

// hitConversationJSON is the conversation of a hit: its ID, its people
// other than the reader, by username, and, for a day's messages, the day.
type hitConversationJSON struct {
	ID     item.ID  `json:"id"`
	People []string `json:"people"`
	Day    string   `json:"day,omitempty"`
}

// hitConversation names the conversation a hit of the room of direct
// messages belongs to, nil for any other hit. The search itself stays
// the same for every item (D6); only its answer says where a message is
// read, as a notification does (ADR-0303). The reader takes part in the
// conversation, else the search would not have found it (D10).
func (h itemHandlers) hitConversation(s *item.Store, it item.Item, reader auth.UserID) *hitConversationJSON {
	if !s.IsConversationRoom(it.Space) {
		return nil
	}
	named := h.notificationConversation(s, it.ID, reader)
	if named == nil {
		return nil
	}
	out := &hitConversationJSON{ID: named.ID, People: named.People}
	if it.Parent != "" {
		if day, ok := item.DayOf(it.Properties[item.ConversationField]); ok {
			out.Day = day.Format(time.DateOnly)
		}
	}
	return out
}

func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

// parseLimit reads the page size, 100 by default; it answers 400 itself.
func parseLimit(w http.ResponseWriter, q url.Values) (int, bool) {
	v := q.Get("limit")
	if v == "" {
		return 100, true
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 1 || n > budget.Get().PageItems {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("limit must be 1 to %d", budget.Get().PageItems))
		return 0, false
	}
	return n, true
}

// paged cuts the page after the cursor out of a complete listing and
// returns it with the listing's total and, when more follow, the next
// cursor.
func paged[T any](all []T, id func(T) item.ID, after item.ID, limit int) ([]T, map[string]any, error) {
	start := 0
	if after != "" {
		start = -1
		for i, v := range all {
			if id(v) == after {
				start = i + 1
			}
		}
		if start < 0 {
			return nil, nil, badInput("cursor %q is not in this listing", after)
		}
	}
	page := all[start:min(start+limit, len(all))]
	res := map[string]any{"total": map[string]any{"value": len(all), "exact": true}}
	if start+limit < len(all) {
		res["next"] = id(page[len(page)-1])
	}
	return page, res, nil
}

type newItemJSON struct {
	Space      string                     `json:"space"`
	Type       string                     `json:"type"`
	Parent     item.ID                    `json:"parent"`
	Title      string                     `json:"title"`
	Properties map[string]json.RawMessage `json:"properties"`
	// Body is the item's first body, saved with it.
	Body []blockJSON `json:"body"`
	// Numbered numbers its headings, or not; absent, the item does as its
	// type says (ADR-0241).
	Numbered *bool `json:"numbered"`
}

func (n newItemJSON) toNewItem(s *item.Store) (item.NewItem, error) {
	props, err := coerceProps(s.Type(n.Type), n.Properties)
	if err != nil {
		return item.NewItem{}, err
	}
	out := item.NewItem{Space: n.Space, Type: n.Type, Parent: n.Parent, Title: n.Title, Properties: props}
	// A page made without a text begins with its type's (ADR-0167).
	td := s.Type(n.Type)
	if n.Body == nil && td.Start != nil && len(td.Start.Blocks) > 0 {
		for _, b := range td.Start.Blocks {
			n.Body = append(n.Body, toBlockJSON(b))
		}
	}
	// Its headings are numbered as its type says, with a text given or not,
	// unless the request says otherwise (ADR-0241).
	numbered := td.Start != nil && td.Start.Numbered
	if n.Numbered != nil {
		numbered = *n.Numbered
	}
	if n.Body != nil || numbered {
		doc, err := toDoc(n.Body, nil)
		if err != nil {
			return item.NewItem{}, err
		}
		doc.Numbered = numbered
		out.Body = &doc
	}
	return out, nil
}

func (h itemHandlers) createItem(w http.ResponseWriter, r *http.Request) {
	var req newItemJSON
	if !decodeLarge(w, r, &req) {
		return
	}
	h.write(w, r, http.StatusCreated, func(x *item.Session, s *item.Store) (any, error) {
		n, err := req.toNewItem(s)
		if err != nil {
			return nil, err
		}
		itemRefs(x, s.Type(n.Type), n.Properties)
		it, err := x.Create(n)
		if err != nil {
			return nil, err
		}
		return itemAnswer{Item: toItemJSON(it)}, nil
	})
}

func (h itemHandlers) getItem(w http.ResponseWriter, r *http.Request) {
	h.readStore(w, r, func(x *item.Session, s *item.Store) (any, error) {
		it, err := resolveItem(x, r.PathValue("ref"))
		if err != nil {
			return nil, err
		}
		// editable tells the UI whether to offer changes: the caller's
		// role, the item's restriction and an import's hold decide it.
		// may names the removals the server would allow, so the UI offers
		// no button it refuses: trashing needs every page below editable,
		// restoring everything trashed with it, purging a space admin.
		may := map[string]bool{}
		if it.Presence == item.Live {
			may["trash"] = x.MayTrash(it.ID)
		} else if it.Presence == item.Trashed {
			may["restore"], may["purge"] = x.MayRestore(it.ID), x.MayPurge(it.ID)
		}
		return map[string]any{"item": h.unknownReaders(s, withSecrets(x, toItemJSON(it))), "editable": x.CanEdit(it.ID), "may": may}, nil
	})
}

// change runs a command on the item named in the path and answers the
// item as it is afterwards.
// The requests and the answer of the routes that change one item, named so
// that the description of the API derives their schemas (ADR-0011).
type (
	titleRequest struct {
		Title string `json:"title"`
	}
	labelsRequest struct {
		Labels []string `json:"labels"`
	}
	propertyRequest struct {
		// Value is the field's new value; null unsets it.
		Value json.RawMessage `json:"value"`
	}
	transitionRequest struct {
		Name string `json:"name"`
	}
	// typeRequest names the type an item changes to and values for that
	// type's fields.
	typeRequest struct {
		Type       string                     `json:"type"`
		Properties map[string]json.RawMessage `json:"properties,omitempty"`
	}
	// typePlan is what a change of type would do.
	typePlan struct {
		Type        string   `json:"type"`
		TypeVersion int      `json:"typeVersion"`
		Kept        []string `json:"kept"`
		Dropped     []string `json:"dropped"`
		Missing     []string `json:"missing"`
		State       string   `json:"state,omitempty"`
		StateKept   bool     `json:"stateKept,omitempty"`
		// StateMissing is the item's state when the new type lacks it;
		// the change is refused until the item is in a state both have.
		StateMissing string `json:"stateMissing,omitempty"`
	}
	moveRequest struct {
		// Space is the space to move to; empty, the new parent's, or the
		// item's own when it goes to the top (ADR-draft-agents-move-items).
		Space string `json:"space"`
		// Parent is the new parent's ID or key, or empty for the top of
		// the space.
		Parent string `json:"parent"`
		// Before places the item before this sibling (ID or key), or last
		// when empty (ADR-0041); absent, the sibling order is kept.
		Before *string `json:"before"`
	}
	// itemAnswer is the item as the caller reads it after the change.
	itemAnswer struct {
		Item itemJSON `json:"item"`
	}
)

func (h itemHandlers) change(w http.ResponseWriter, r *http.Request, cmd func(x *item.Session, s *item.Store, it item.Item) error) {
	h.write(w, r, http.StatusOK, func(x *item.Session, s *item.Store) (any, error) {
		it, err := resolveItem(x, r.PathValue("ref"))
		if err != nil {
			return nil, err
		}
		if err := cmd(x, s, it); err != nil {
			return nil, err
		}
		// Read as the caller reads it: passages they may not read stay
		// veiled (ADR-0088).
		after, err := x.Get(it.ID)
		if err != nil {
			return nil, err
		}
		return itemAnswer{Item: h.unknownReaders(s, withSecrets(x, toItemJSON(after)))}, nil
	})
}

func (h itemHandlers) setTitle(w http.ResponseWriter, r *http.Request) {
	var req titleRequest
	if decode(w, r, &req) {
		h.change(w, r, func(x *item.Session, _ *item.Store, it item.Item) error { return x.SetTitle(it.ID, req.Title) })
	}
}

func (h itemHandlers) setProperty(w http.ResponseWriter, r *http.Request) {
	var req propertyRequest
	if !decode(w, r, &req) {
		return
	}
	field := r.PathValue("field")
	h.change(w, r, func(x *item.Session, s *item.Store, it item.Item) error {
		td, _ := s.TypeAt(it.Type, it.TypeVersion)
		v, err := coerceValue(td, field, req.Value)
		if err != nil {
			return err
		}
		props := item.Props{field: v}
		itemRefs(x, td, props)
		return x.SetProperty(it.ID, field, props[field])
	})
}

// typeChange reads the values a change of type gives for the new type's
// fields, item references by ID or key.
func (req typeRequest) props(x *item.Session, s *item.Store) (item.Props, error) {
	td := s.Type(req.Type)
	props, err := coerceProps(td, req.Properties)
	if err != nil {
		return nil, err
	}
	itemRefs(x, td, props)
	return props, nil
}

func (h itemHandlers) planType(w http.ResponseWriter, r *http.Request) {
	var req typeRequest
	if !decode(w, r, &req) {
		return
	}
	h.readStore(w, r, func(x *item.Session, s *item.Store) (any, error) {
		it, err := resolveItem(x, r.PathValue("ref"))
		if err != nil {
			return nil, err
		}
		props, err := req.props(x, s)
		if err != nil {
			return nil, err
		}
		plan, err := x.PlanRetype(it.ID, req.Type, props)
		if err != nil {
			return nil, err
		}
		return typePlan{Type: plan.Type, TypeVersion: plan.TypeVersion, Kept: nonNilSlice(plan.Kept), Dropped: nonNilSlice(plan.Dropped),
			Missing: nonNilSlice(plan.Missing), State: plan.State, StateKept: plan.StateKept, StateMissing: plan.StateMissing}, nil
	})
}

func (h itemHandlers) setType(w http.ResponseWriter, r *http.Request) {
	var req typeRequest
	if !decode(w, r, &req) {
		return
	}
	h.change(w, r, func(x *item.Session, s *item.Store, it item.Item) error {
		props, err := req.props(x, s)
		if err != nil {
			return err
		}
		return x.Retype(it.ID, req.Type, props)
	})
}

func (h itemHandlers) transition(w http.ResponseWriter, r *http.Request) {
	var req transitionRequest
	if decode(w, r, &req) {
		h.change(w, r, func(x *item.Session, _ *item.Store, it item.Item) error { return x.Transition(it.ID, req.Name) })
	}
}

func (h itemHandlers) commitBody(w http.ResponseWriter, r *http.Request) {
	var req commitBodyRequest
	if !decodeLarge(w, r, &req) {
		return
	}
	// Checked before the write: the hub must not be called under the
	// store's lock. A session that starts in between is reset by its next
	// commit instead (collab.ErrDiverged).
	if id, err := h.resolveID(r); err == nil && h.d.Collab != nil && h.d.Collab.Busy(id) {
		writeError(w, http.StatusConflict, "the body is being edited in a live session; join it instead")
		return
	}
	h.change(w, r, func(x *item.Session, _ *item.Store, it item.Item) error {
		doc, err := toDoc(req.Blocks, func(text string) bool {
			return slices.ContainsFunc(it.Body.Blocks, func(b item.Block) bool { return b.Kind == item.Unsupported && b.Text == text })
		})
		if err != nil {
			return err
		}
		doc.Numbered = it.Body.Numbered
		if req.Numbered != nil {
			doc.Numbered = *req.Numbered
		}
		return x.CommitBody(it.ID, doc)
	})
}

func (h itemHandlers) move(w http.ResponseWriter, r *http.Request) {
	var req moveRequest
	if decode(w, r, &req) {
		h.change(w, r, func(x *item.Session, s *item.Store, it item.Item) error {
			// The parent is named by ID or key, as agents know items by
			// either, and the space follows from it when left out
			// (ADR-draft-agents-move-items).
			var parent item.ID
			space := req.Space
			if req.Parent != "" {
				p, err := resolveItem(x, req.Parent)
				if err != nil {
					return err
				}
				parent = p.ID
				if space == "" {
					space = p.Space
				}
			} else if space == "" {
				space = it.Space
			}
			// Nothing moves into or out of the folders of a file share, but
			// the bound folder itself, with them (ADR-0197).
			for _, at := range []item.ID{it.Parent, parent} {
				if sh, ok := shareTree(s, h.d.DB.Site, at); ok {
					return treeRefusal(sh)
				}
			}
			if req.Before == nil {
				return x.Move(it.ID, space, parent)
			}
			var before item.ID
			if *req.Before != "" {
				b, err := resolveItem(x, *req.Before)
				if err != nil {
					return err
				}
				before = b.ID
			}
			return x.Place(it.ID, space, parent, before)
		})
	}
}

// setLabels replaces an item's labels (ADR-0044).
func (h itemHandlers) setLabels(w http.ResponseWriter, r *http.Request) {
	var req labelsRequest
	if decode(w, r, &req) {
		h.change(w, r, func(x *item.Session, _ *item.Store, it item.Item) error { return x.SetLabels(it.ID, req.Labels) })
	}
}

// listLabels counts the labels of the readable items (ADR-0044).
func (h itemHandlers) listLabels(w http.ResponseWriter, r *http.Request) {
	h.read(w, r, func(x *item.Session) (any, error) {
		count := x.Labels
		// tasks counts only the tasks, the items whose type has a
		// workflow: the labels a board by label shows (ADR-0092).
		if r.URL.Query().Get("tasks") != "" {
			count = x.TaskLabels
		}
		all := count(r.URL.Query().Get("space"))
		// q narrows them to those holding it, as typed in a label field:
		// the suggestions while one labels an item.
		if q, _ := item.NormalLabel(r.URL.Query().Get("q")); q != "" {
			all = slices.DeleteFunc(all, func(l item.LabelCount) bool { return !strings.Contains(l.Label, q) })
		}
		out := []map[string]any{}
		// The most used labels, as many as a page holds; the total says
		// how many there are (ADR-0015).
		page := all[:min(len(all), budget.Get().PageItems)]
		names := make([]string, 0, len(page))
		for _, l := range page {
			out = append(out, map[string]any{"label": l.Label, "count": l.Count})
			names = append(names, l.Label)
		}
		res := map[string]any{"labels": out, "total": map[string]any{"value": len(all), "exact": true}}
		// pairs adds how many items carry two of these labels at once,
		// the lines of the labels' starmap (ADR-0165): only pairs of the
		// labels on the page, the most shared as many as a page holds.
		if q := r.URL.Query().Get("pairs"); q != "" && q != "0" && q != "false" && q != "off" {
			tasks := r.URL.Query().Get("tasks") != ""
			pairs := x.LabelPairs(r.URL.Query().Get("space"), tasks, names)
			list := []map[string]any{}
			for _, p := range pairs[:min(len(pairs), budget.Get().PageItems)] {
				list = append(list, map[string]any{"labels": []string{p.A, p.B}, "count": p.Count})
			}
			res["pairs"] = list
			res["pairsTotal"] = map[string]any{"value": len(pairs), "exact": true}
		}
		return res, nil
	})
}

// treeNodeJSON is one entry of a page tree.
type treeNodeJSON struct {
	ID          item.ID `json:"id"`
	Key         string  `json:"key"`
	Title       string  `json:"title"`
	Type        string  `json:"type"`
	HasChildren bool    `json:"hasChildren"`
}

// childPageJSON is one page of a list of child pages with its children
// (ADR-0239).
type childPageJSON struct {
	treeNodeJSON
	Children []childPageJSON `json:"children,omitempty"`
	More     bool            `json:"more,omitempty"`
	// Under names the left-out item the page stands in place of
	// (ADR-0240).
	Under *underJSON `json:"under,omitempty"`
}

// underJSON names a left-out item by its ID, key and title.
type underJSON struct {
	ID    item.ID `json:"id"`
	Key   string  `json:"key"`
	Title string  `json:"title"`
}

func toChildPagesJSON(pages []item.ChildPage) []childPageJSON {
	out := make([]childPageJSON, len(pages))
	for i, p := range pages {
		out[i] = childPageJSON{treeNodeJSON: treeNodeJSON{ID: p.Item.ID, Key: p.Item.Key, Title: p.Item.Title, Type: p.Item.Type,
			HasChildren: p.More || len(p.Children) > 0}, Children: toChildPagesJSON(p.Children), More: p.More}
		if p.Under != nil {
			out[i].Under = &underJSON{ID: p.Under.ID, Key: p.Under.Key, Title: p.Under.Title}
		}
	}
	return out
}

// parseDepth reads how many levels of child pages are asked for: 1 to
// item.MaxChildrenDepth, or "all" for item.ChildrenAll.
func parseDepth(v string) (int, error) {
	if v == "all" {
		return item.ChildrenAll, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 1 || n > item.MaxChildrenDepth {
		return 0, badInput("depth must be 1 to %d or all", item.MaxChildrenDepth)
	}
	return n, nil
}

// tree lists one level of a space's page tree (ADR-0041), or, with a
// depth, the levels a list of child pages shows
// (ADR-0239).
func (h itemHandlers) tree(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, ok := parseLimit(w, q)
	if !ok {
		return
	}
	h.read(w, r, func(x *item.Session) (any, error) {
		var parent item.ID
		if ref := q.Get("parent"); ref != "" {
			p, err := resolveItem(x, ref)
			if err != nil {
				return nil, err
			}
			parent = p.ID
		}
		if q.Has("depth") {
			depth, err := parseDepth(q.Get("depth"))
			if err != nil {
				return nil, err
			}
			var hide []string
			for _, ty := range strings.Split(q.Get("hide"), ",") {
				if ty = strings.TrimSpace(ty); ty != "" {
					hide = append(hide, ty)
				}
			}
			pages, cut, err := x.ChildPages(r.PathValue("space"), parent, depth, budget.Get().ChildPages, hide)
			if err != nil {
				return nil, err
			}
			return map[string]any{"items": toChildPagesJSON(pages), "truncated": cut}, nil
		}
		nodes, err := x.Tree(r.PathValue("space"), parent)
		if err != nil {
			return nil, err
		}
		page, res, err := paged(nodes, func(n item.TreeNode) item.ID { return n.Item.ID }, item.ID(q.Get("after")), limit)
		if err != nil {
			return nil, err
		}
		out := make([]treeNodeJSON, len(page))
		for i, n := range page {
			out[i] = treeNodeJSON{ID: n.Item.ID, Key: n.Item.Key, Title: n.Item.Title, Type: n.Item.Type, HasChildren: n.HasChildren}
		}
		res["items"] = out
		return res, nil
	})
}

type starNodeJSON struct {
	ID      string   `json:"id"`
	Kind    string   `json:"kind"`
	Key     string   `json:"key,omitempty"`
	Title   string   `json:"title,omitempty"`
	Type    string   `json:"type,omitempty"`
	Space   string   `json:"space,omitempty"`
	State   string   `json:"state,omitempty"`
	Outside bool     `json:"outside,omitempty"`
	Labels  []string `json:"labels,omitempty"`
	Item    item.ID  `json:"item,omitempty"`
	Name    string   `json:"name,omitempty"`
	Count   int      `json:"count,omitempty"`
	// Creator is the username of whoever made an item
	// (ADR-0263).
	Creator string `json:"creator,omitempty"`
	// Contributors are the usernames of the others who changed an item
	// (ADR-0291).
	Contributors []string `json:"contributors,omitempty"`
}

type starEdgeJSON struct {
	From  string `json:"from"`
	To    string `json:"to"`
	Kind  string `json:"kind"`
	Type  string `json:"type,omitempty"`
	Count int    `json:"count,omitempty"`
}

// starmap answers the graph of a space as the caller may read it
// (ADR-0157), at most the budget StarmapNodes of nodes.
func (h itemHandlers) starmap(w http.ResponseWriter, r *http.Request) {
	h.read(w, r, func(x *item.Session) (any, error) {
		m, err := x.Starmap(r.PathValue("space"), budget.Get().StarmapNodes)
		if err != nil {
			return nil, err
		}
		nodes := make([]starNodeJSON, len(m.Nodes))
		name := h.usernames()
		for i, n := range m.Nodes {
			nodes[i] = toStarNodeJSON(n, name)
		}
		return map[string]any{"nodes": nodes, "edges": toStarEdgesJSON(m.Edges), "truncated": m.Truncated}, nil
	})
}

// starmapAll answers the starmap of every space the caller reads, as
// items or, when they are too many, as groups per space and type
// (ADR-0191).
func (h itemHandlers) starmapAll(w http.ResponseWriter, r *http.Request) {
	h.read(w, r, func(x *item.Session) (any, error) {
		m := x.StarmapAll(r.URL.Query().Get("label"), budget.Get().StarmapNodes)
		nodes := make([]starNodeJSON, len(m.Nodes))
		name := h.usernames()
		for i, n := range m.Nodes {
			nodes[i] = toStarNodeJSON(n, name)
		}
		return map[string]any{"nodes": nodes, "edges": toStarEdgesJSON(m.Edges), "truncated": m.Truncated, "grouped": m.Grouped, "items": m.Items}, nil
	})
}

type impactNodeJSON struct {
	starNodeJSON
	Distance int            `json:"distance"`
	Via      []starEdgeJSON `json:"via"`
}

// usernamesOf names each user by name, leaving out those name does not know.
func usernamesOf(users []string, name func(string) string) []string {
	var out []string
	for _, u := range users {
		if n := name(u); n != "" {
			out = append(out, n)
		}
	}
	return out
}

// toStarNodeJSON gives a node with its creator and contributors named by
// name.
func toStarNodeJSON(n item.StarNode, name func(string) string) starNodeJSON {
	return starNodeJSON{ID: n.ID, Kind: n.Kind, Key: n.Key, Title: n.Title, Type: n.Type, Space: n.Space, State: n.State,
		Outside: n.Outside, Labels: n.Labels, Item: n.Item, Name: n.Name, Count: n.Count, Creator: name(n.Creator), Contributors: usernamesOf(n.Contributors, name)}
}

func toStarEdgesJSON(edges []item.StarEdge) []starEdgeJSON {
	out := make([]starEdgeJSON, len(edges))
	for i, e := range edges {
		out[i] = starEdgeJSON{From: e.From, To: e.To, Kind: e.Kind, Type: e.Type, Count: e.Count}
	}
	return out
}

// impact answers what depends on an item or one of its pictures, or what
// it depends on, to a depth (ADR-0159), at most the budget ImpactNodes of
// nodes.
func (h itemHandlers) impact(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	direction := cmp.Or(q.Get("direction"), item.ImpactAffected)
	if direction != item.ImpactAffected && direction != item.ImpactDependsOn {
		writeError(w, http.StatusBadRequest, "direction must be affected or dependson")
		return
	}
	depth := 1
	switch raw := q.Get("depth"); raw {
	case "":
	case "all":
		depth = 0
	default:
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 || n > 5 {
			writeError(w, http.StatusBadRequest, "depth must be 1 to 5 or all")
			return
		}
		depth = n
	}
	h.read(w, r, func(x *item.Session) (any, error) {
		it, err := resolveItem(x, r.PathValue("ref"))
		if err != nil {
			return nil, err
		}
		start := string(it.ID)
		if pic := q.Get("picture"); pic != "" {
			start = "picture:" + start + "/" + pic
		}
		m, err := x.Impact(start, direction, depth, budget.Get().ImpactNodes)
		if err != nil {
			return nil, err
		}
		nodes := make([]impactNodeJSON, len(m.Nodes))
		name := h.usernames()
		for i, n := range m.Nodes {
			nodes[i] = impactNodeJSON{starNodeJSON: toStarNodeJSON(n.StarNode, name), Distance: n.Distance, Via: toStarEdgesJSON(n.Via)}
		}
		var shownDepth any = m.Depth
		if m.Depth == 0 {
			shownDepth = "all"
		}
		return map[string]any{"start": m.Start, "space": m.Space, "direction": m.Direction, "depth": shownDepth,
			"nodes": nodes, "edges": toStarEdgesJSON(m.Edges), "truncated": m.Truncated, "complete": m.Complete}, nil
	})
}

func (h itemHandlers) createEmbedded(w http.ResponseWriter, r *http.Request) {
	var req newItemJSON
	if !decodeLarge(w, r, &req) {
		return
	}
	h.write(w, r, http.StatusCreated, func(x *item.Session, s *item.Store) (any, error) {
		host, err := resolveItem(x, r.PathValue("ref"))
		if err != nil {
			return nil, err
		}
		n, err := req.toNewItem(s)
		if err != nil {
			return nil, err
		}
		itemRefs(x, s.Type(n.Type), n.Properties)
		it, err := x.CreateEmbedded(host.ID, n)
		if err != nil {
			return nil, err
		}
		return itemAnswer{Item: toItemJSON(it)}, nil
	})
}

func (h itemHandlers) embeds(w http.ResponseWriter, r *http.Request) {
	h.read(w, r, func(x *item.Session) (any, error) {
		it, err := resolveItem(x, r.PathValue("ref"))
		if err != nil {
			return nil, err
		}
		views, err := x.Embeds(it.ID)
		out := []embedJSON{}
		for _, v := range views {
			out = append(out, embedJSON{Ref: v.Ref, Key: v.Key, Title: v.Title, Child: v.Child, Presence: string(v.Presence), Restricted: v.Restricted})
		}
		return map[string]any{"embeds": out}, err
	})
}

func (h itemHandlers) history(w http.ResponseWriter, r *http.Request) {
	h.read(w, r, func(x *item.Session) (any, error) {
		it, err := resolveItem(x, r.PathValue("ref"))
		if err != nil {
			return nil, err
		}
		events, err := x.History(it.ID)
		out := []eventJSON{}
		for _, e := range events {
			out = append(out, toEventJSON(e))
		}
		return map[string]any{"events": out}, err
	})
}

// versionSeq reads the {seq} of a version route.
func versionSeq(r *http.Request) (int, error) {
	seq, err := strconv.Atoi(r.PathValue("seq"))
	if err != nil || seq < 1 {
		return 0, badInput("version must be the sequence number of a BodyCommitted event")
	}
	return seq, nil
}

// version answers one earlier body of an item (ADR-0043).
func (h itemHandlers) version(w http.ResponseWriter, r *http.Request) {
	h.read(w, r, func(x *item.Session) (any, error) {
		it, err := resolveItem(x, r.PathValue("ref"))
		if err != nil {
			return nil, err
		}
		seq, err := versionSeq(r)
		if err != nil {
			return nil, err
		}
		v, err := x.BodyAt(it.ID, seq)
		if err != nil {
			return nil, err
		}
		body := []blockJSON{}
		for _, b := range v.Body.Blocks {
			body = append(body, toBlockJSON(b))
		}
		return map[string]any{"seq": v.Seq, "at": v.At, "actor": v.Actor, "body": body, "numbered": v.Body.Numbered}, nil
	})
}

// restoreVersion makes an earlier body the current one (ADR-0043).
func (h itemHandlers) restoreVersion(w http.ResponseWriter, r *http.Request) {
	seq, err := versionSeq(r)
	if err != nil {
		h.fail(w, err)
		return
	}
	// As for a commit: a body being edited live is not replaced under the
	// people editing it.
	if id, err := h.resolveID(r); err == nil && h.d.Collab != nil && h.d.Collab.Busy(id) {
		writeError(w, http.StatusConflict, "the body is being edited in a live session; try again when it is saved")
		return
	}
	h.change(w, r, func(x *item.Session, _ *item.Store, it item.Item) error { return x.RestoreBody(it.ID, seq) })
}

func (h itemHandlers) relations(w http.ResponseWriter, r *http.Request) {
	dir := item.Outgoing
	switch r.URL.Query().Get("direction") {
	case "", "outgoing":
	case "incoming":
		dir = item.Incoming
	default:
		writeError(w, http.StatusBadRequest, "direction must be outgoing or incoming")
		return
	}
	h.read(w, r, func(x *item.Session) (any, error) {
		it, err := resolveItem(x, r.PathValue("ref"))
		if err != nil {
			return nil, err
		}
		rels, err := x.Relations(it.ID, dir)
		out := []relationJSON{}
		for _, rel := range rels {
			out = append(out, relationJSON{ID: rel.ID, Type: rel.Type, From: rel.From, To: rel.To, Derived: rel.Derived})
		}
		return map[string]any{"relations": out}, err
	})
}

func (h itemHandlers) restrict(w http.ResponseWriter, r *http.Request) {
	var req restrictionJSON
	if decode(w, r, &req) {
		h.change(w, r, func(x *item.Session, s *item.Store, it item.Item) error {
			// Only people and groups that exist: a typing error would
			// otherwise close the item to everyone but its space's
			// administrators (ADR-0078).
			if err := h.existing(s, slices.Concat(req.Read, req.Edit)); err != nil {
				return err
			}
			return x.Restrict(it.ID, item.Restriction{Read: req.Read, Edit: req.Edit})
		})
	}
}

func (h itemHandlers) trash(w http.ResponseWriter, r *http.Request) {
	var gone []item.ID
	h.change(w, r, func(x *item.Session, s *item.Store, it item.Item) error {
		// A folder of a file share goes when the share is removed or its
		// directory is gone (ADR-0197).
		if sh, ok := shareTree(s, h.d.DB.Site, it.ID); ok {
			return treeRefusal(sh)
		}
		below := s.Subtree(it.ID)
		if err := x.Trash(it.ID); err != nil {
			return err
		}
		gone = below
		return nil
	})
	// The links to a folder end with it, and to what went with it
	// (ADR-0295).
	h.endLinksTo(r, gone)
}

func (h itemHandlers) restore(w http.ResponseWriter, r *http.Request) {
	h.change(w, r, func(x *item.Session, _ *item.Store, it item.Item) error { return x.Restore(it.ID) })
}

func (h itemHandlers) purge(w http.ResponseWriter, r *http.Request) {
	h.change(w, r, func(x *item.Session, _ *item.Store, it item.Item) error {
		if err := x.Purge(it.ID); err != nil {
			return err
		}
		h.d.DB.Audit.Record(audit.Entry{Event: audit.ItemPurged, Actor: who(r), Addr: clientAddr(r), Subject: string(it.ID), Detail: map[string]string{"key": it.Key}})
		return nil
	})
}

func (h itemHandlers) redact(w http.ResponseWriter, r *http.Request) {
	var req redactRequest
	if decode(w, r, &req) {
		h.change(w, r, func(x *item.Session, _ *item.Store, it item.Item) error {
			if err := x.Redact(it.ID, req.Reason); err != nil {
				return err
			}
			h.d.DB.Audit.Record(audit.Entry{Event: audit.ItemRedacted, Actor: who(r), Addr: clientAddr(r), Subject: string(it.ID), Detail: map[string]string{"key": it.Key, "reason": req.Reason}})
			return nil
		})
	}
}

func (h itemHandlers) addRelation(w http.ResponseWriter, r *http.Request) {
	var req addRelationRequest
	if !decode(w, r, &req) {
		return
	}
	h.write(w, r, http.StatusCreated, func(x *item.Session, _ *item.Store) (any, error) {
		if err := x.AddRelation(req.Type, req.From, req.To); err != nil {
			return nil, err
		}
		rels, err := x.Relations(req.From, item.Outgoing)
		if err != nil {
			return nil, err
		}
		// Relations are listed in creation order: the last match is the new one.
		var rel item.Relation
		for _, c := range rels {
			if !c.Derived && c.Type == req.Type && c.To == req.To {
				rel = c
			}
		}
		return map[string]relationJSON{"relation": {ID: rel.ID, Type: rel.Type, From: rel.From, To: rel.To}}, nil
	})
}

func (h itemHandlers) removeRelation(w http.ResponseWriter, r *http.Request) {
	h.write(w, r, 0, func(x *item.Session, _ *item.Store) (any, error) {
		return nil, x.RemoveRelation(item.ID(r.PathValue("id")))
	})
}

// --- values -----------------------------------------------------------------

func coerceProps(td item.TypeDef, raw map[string]json.RawMessage) (item.Props, error) {
	if raw == nil {
		return nil, nil
	}
	props := item.Props{}
	for k, v := range raw {
		val, err := coerceValue(td, k, v)
		if err != nil {
			return nil, err
		}
		if val != nil {
			props[k] = val
		}
	}
	return props, nil
}

// coerceValue turns a JSON value into the Go value the field's kind takes:
// whole numbers become int, other numbers float64, dates time.Time. Fields
// the type does not know keep their JSON value, so the store's validation
// names them.
func coerceValue(td item.TypeDef, field string, raw json.RawMessage) (any, error) {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || string(raw) == "null" {
		return nil, nil
	}
	var kind item.FieldKind
	for _, f := range td.Fields {
		if f.Name == field {
			kind = f.Kind
		}
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return nil, badInput("field %q: %v", field, err)
	}
	switch kind {
	case item.KindNumber:
		n, ok := v.(json.Number)
		if !ok {
			return v, nil // the store reports the wrong kind
		}
		if !strings.ContainsAny(n.String(), ".eE") {
			if i, err := strconv.Atoi(n.String()); err == nil {
				return i, nil
			}
		}
		f, err := n.Float64()
		if err != nil {
			return nil, badInput("field %q: %v", field, err)
		}
		return f, nil
	case item.KindDate:
		s, ok := v.(string)
		if !ok {
			return v, nil
		}
		for _, layout := range []string{time.RFC3339Nano, time.DateOnly} {
			if t, err := time.Parse(layout, s); err == nil {
				return t, nil
			}
		}
		return nil, badInput("field %q: %q is not an RFC 3339 date-time or a YYYY-MM-DD date", field, s)
	case item.KindDateTime:
		// A point in time needs its offset: a bare date or a time without
		// one names no single moment (ADR-0166). It is kept to the second.
		s, ok := v.(string)
		if !ok {
			return v, nil
		}
		t, err := time.Parse(time.RFC3339Nano, s)
		if err != nil {
			return nil, badInput("field %q: %q is not an RFC 3339 date-time with an offset or Z, such as 2026-11-09T14:30:00+01:00", field, s)
		}
		return t.UTC().Truncate(time.Second), nil
	case item.KindRecurrence:
		// A rule is kept in its one canonical form (ADR-0168).
		s, ok := v.(string)
		if !ok {
			return v, nil
		}
		norm, err := item.NormalRecurrence(s)
		if err != nil {
			return nil, badInput("field %q: %v", field, err)
		}
		return norm, nil
	case item.KindItem:
		// An item is named by its ID or key; itemRefs resolves a key as
		// the caller reads it (ADR-0202).
		if s, ok := v.(string); ok {
			return item.ID(s), nil
		}
	case item.KindRating:
		if n, ok := v.(json.Number); ok {
			if i, err := strconv.Atoi(n.String()); err == nil {
				return i, nil
			}
		}
	case item.KindMulti:
		// Several values, or one alone; none unsets the field.
		switch x := v.(type) {
		case string:
			return []string{x}, nil
		case []any:
			list := make([]string, 0, len(x))
			for _, e := range x {
				s, ok := e.(string)
				if !ok {
					return nil, badInput("field %q: a multi field holds a list of texts", field)
				}
				list = append(list, s)
			}
			if len(list) == 0 {
				return nil, nil
			}
			return list, nil
		}
	}
	return v, nil
}

// itemRefs resolves the values of item fields named by a key to the IDs of
// the items, as the caller reads them: a key of an item the caller may not
// read stays as typed, and the store answers that no such item exists
// (D10, ADR-0202).
func itemRefs(x *item.Session, td item.TypeDef, props item.Props) {
	for _, f := range td.Fields {
		if id, ok := props[f.Name].(item.ID); ok && f.Kind == item.KindItem {
			if it, err := resolveItem(x, string(id)); err == nil {
				props[f.Name] = it.ID
			}
		}
	}
}

func nonNilSlice[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}
