package server

import (
	"errors"
	"fmt"
	"github.com/dbuchs7/orbithek/internal/budget"
	"github.com/dbuchs7/orbithek/internal/buildinfo"
	"github.com/dbuchs7/orbithek/internal/web"
	"maps"
	"net"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/dbuchs7/orbithek/internal/audit"
	"github.com/dbuchs7/orbithek/internal/auth"
	"github.com/dbuchs7/orbithek/internal/item"
)

// authRoutes are the routes of the principal boundary (ADR-0013, ADR-0027).
func authRoutes(d Deps) []Route {
	h := authHandlers{d: d}
	return []Route{
		{Method: http.MethodPost, Pattern: "/api/login", Summary: "Log in with username and password; sets the session cookie", Access: Public, Handler: http.HandlerFunc(h.login), Response: map[string]userJSON{}, Request: loginRequest{}},
		{Method: http.MethodPost, Pattern: "/api/logout", Summary: "End the current session", Handler: http.HandlerFunc(h.logout)},
		{Method: http.MethodGet, Pattern: "/api/me", Summary: "The authenticated principal", Handler: http.HandlerFunc(h.me), Response: meAnswer{}},
		{Method: http.MethodPut, Pattern: "/api/me/password", Summary: "Change one's own password", Handler: http.HandlerFunc(h.setPassword), Request: setPasswordRequest{}},
		{Method: http.MethodPut, Pattern: "/api/me/language", Summary: "Choose one's UI language (one of the web UI's languages, or empty)", Handler: http.HandlerFunc(h.setLanguage), Request: setLanguageRequest{}},
		{Method: http.MethodPut, Pattern: "/api/me/display-name", Summary: "Choose the name one is called by, at most 64 characters without control characters; empty clears it, and the username stays", Handler: http.HandlerFunc(h.setDisplayName), Request: setDisplayNameRequest{}},
		{Method: http.MethodGet, Pattern: "/api/tokens", Summary: "List one's own API tokens", Handler: http.HandlerFunc(h.listTokens), Response: listTokensAnswer{}},
		{Method: http.MethodPost, Pattern: "/api/tokens", Summary: "Create an API token; the secret is returned once", Handler: http.HandlerFunc(h.createToken), Response: createTokenAnswer{}, Request: createTokenRequest{}},
		{Method: http.MethodDelete, Pattern: "/api/tokens/{id}", Summary: "Revoke one of one's own API tokens", Handler: http.HandlerFunc(h.revokeToken)},
		{Method: http.MethodGet, Pattern: "/api/users", Summary: "List accounts (administrators and space administrators)", Handler: http.HandlerFunc(h.listUsers), Response: listUsersAnswer{}},
		{Method: http.MethodGet, Pattern: "/api/users/search", Summary: "Accounts whose username contains q, for choosing a person in a field (those who may edit in a space)", Handler: http.HandlerFunc(h.searchUsers), Response: searchUsersAnswer{}},
		{Method: http.MethodGet, Pattern: "/api/groups/search", Summary: "Groups whose name contains q, by name only, for protecting an item for a group (those who may edit in a space)", Handler: http.HandlerFunc(h.searchGroups), Response: searchGroupsAnswer{}},
		{Method: http.MethodGet, Pattern: "/api/users/names", Summary: "Usernames of the user IDs given as id parameters, for showing authors, and which of them have a profile picture", Handler: http.HandlerFunc(h.userNames), Response: userNamesAnswer{}},
		{Method: http.MethodPost, Pattern: "/api/users", Summary: "Create an account (administrators)", Handler: http.HandlerFunc(h.createUser), Response: map[string]userJSON{}, Request: createUserRequest{}},
		{Method: http.MethodPost, Pattern: "/api/backup", Summary: "Download an encrypted backup of the data directory (administrators; passphrase in the body)", Handler: http.HandlerFunc(h.backup), Request: backupRequest{}},
	}
}

func setSessionCookie(w http.ResponseWriter, r *http.Request, secret string) {
	http.SetCookie(w, &http.Cookie{
		Name: SessionCookie, Value: secret, Path: "/",
		MaxAge: int(auth.SessionLifetime.Seconds()), HttpOnly: true,
		SameSite: http.SameSiteStrictMode, Secure: isSecure(r),
	})
}

type authHandlers struct {
	d Deps
}

func (h authHandlers) record(e audit.Entry) { h.d.DB.Audit.Record(e) }

type userJSON struct {
	ID       auth.UserID `json:"id"`
	Username string      `json:"username"`
	// DisplayName is the name the user chose to be called by, given to
	// the user themselves only (ADR-0246).
	DisplayName string `json:"displayName,omitempty"`
	// Email and Channels are listed to administrators only (ADR-0061).
	Email    string   `json:"email,omitempty"`
	Channels []string `json:"channels,omitempty"`
	// Identities names the sign-in providers the account is linked to,
	// for administrators only (ADR-0229).
	Identities []string `json:"identities,omitempty"`
	// Suspended says the account may not sign in
	// (ADR-0262).
	Suspended bool `json:"suspended,omitempty"`
}

type tokenJSON struct {
	ID      string     `json:"id"`
	Name    string     `json:"name"`
	Scope   auth.Scope `json:"scope"`
	Created time.Time  `json:"created"`
	Expires time.Time  `json:"expires"`
}

func toTokenJSON(t auth.Token) tokenJSON {
	return tokenJSON{ID: t.ID, Name: t.Name, Scope: t.Scope, Created: t.Created, Expires: t.Expires}
}

// clientAddr is the peer address. Forwarding headers are not trusted: they
// are set by whoever sends the request (ADR-0027).
func clientAddr(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func (h authHandlers) login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := readJSON(w, r, &req); err != nil {
		badRequest(w, err)
		return
	}
	addr := clientAddr(r)
	secret, p, err := h.d.DB.Accounts.Login(req.Username, req.Password, addr)
	var throttled *auth.ThrottledError
	switch {
	case errors.As(err, &throttled):
		h.record(audit.Entry{Event: audit.LoginThrottled, Addr: addr, Detail: map[string]string{"username": req.Username}})
		w.Header().Set("Retry-After", strconv.Itoa(int(throttled.Wait.Seconds())+1))
		writeError(w, http.StatusTooManyRequests, "too many failed attempts; try again later")
		return
	case errors.Is(err, auth.ErrSuspended):
		// Said only to whoever knows the password
		// (ADR-0262).
		h.record(audit.Entry{Event: audit.LoginFailed, Addr: addr, Detail: map[string]string{"username": req.Username, "reason": "suspended"}})
		writeError(w, http.StatusForbidden, "this account is suspended; ask an administrator")
		return
	case err != nil:
		h.record(audit.Entry{Event: audit.LoginFailed, Addr: addr, Detail: map[string]string{"username": req.Username}})
		writeError(w, http.StatusUnauthorized, "wrong username or password")
		return
	}
	h.record(audit.Entry{Event: audit.Login, Actor: string(p.User), Addr: addr})
	setSessionCookie(w, r, secret)
	writeJSON(w, http.StatusOK, map[string]userJSON{"user": {ID: p.User, Username: p.Username}})
}

func (h authHandlers) logout(w http.ResponseWriter, r *http.Request) {
	p, _ := PrincipalFrom(r.Context())
	if p.Via == "session" {
		h.d.DB.Accounts.Logout(p.Session)
		h.record(audit.Entry{Event: audit.Logout, Actor: string(p.User), Addr: clientAddr(r)})
	}
	http.SetCookie(w, &http.Cookie{Name: SessionCookie, Value: "", Path: "/", MaxAge: -1, HttpOnly: true, SameSite: http.SameSiteStrictMode, Secure: isSecure(r)})
	w.WriteHeader(http.StatusNoContent)
}

func (h authHandlers) isAdmin(p auth.Principal) bool { return h.hasSystemRole(p, item.RoleAdmin) }

func (h authHandlers) hasSystemRole(p auth.Principal, role string) bool {
	held := false
	h.d.DB.Read(func(s *item.Store) { held = s.HasSystemRole(string(p.User), role) })
	return held
}

func (h authHandlers) me(w http.ResponseWriter, r *http.Request) {
	p, _ := PrincipalFrom(r.Context())
	writeJSON(w, http.StatusOK, map[string]any{
		"user":  userJSON{ID: p.User, Username: p.Username, DisplayName: h.d.DB.Accounts.DisplayName(p.User)},
		"via":   p.Via,
		"scope": p.Scope,
		"admin": h.isAdmin(p),
		// Whether the account has a password, which some changes ask
		// for again (ADR-0229).
		"password": h.d.DB.Accounts.HasPassword(p.User),
		// Whether the caller may erase content for good (ADR-0026), so the
		// UI offers redaction only to them.
		"erasure": h.hasSystemRole(p, item.RoleErasure),
		// Whether the caller may inspect conversations of direct messages
		// (ADR-draft-direct-messages).
		"inspection": h.hasSystemRole(p, item.RoleInspection),
		// avatar names the caller's profile picture's content, or is empty
		// when they have none (ADR-0050).
		"avatar": h.avatarTagOf(p.User),
		// The account requests waiting for an administrator (ADR-0061),
		// counted for administrators only.
		"requests": h.waitingRequests(p),
		// The requests for a room waiting for an administrator, counted
		// for administrators only, and whether one may ask for a room
		// (ADR-0286).
		"spaceRequests":     h.waitingSpaceRequests(p),
		"spaceRequestsOpen": h.d.DB.Site.Access().SpaceRequests,
		// The UI language the user chose (ADR-0017), or empty: the UI
		// then suggests the browser's language once.
		"language":  h.d.DB.Accounts.Language(p.User),
		"languages": web.Languages,
		// The running build, for the UI's footer. Only signed-in callers
		// learn it; an anonymous one cannot probe for a vulnerable version.
		"version":  buildinfo.Get().Version,
		"revision": shortRevision(buildinfo.Get()),
	})
}

// shortRevision is the commit the binary was built from, shortened, or
// empty when the build carries none (a container image is built without
// the repository's history).
func shortRevision(in buildinfo.Info) string {
	r := in.Revision
	if len(r) > 12 {
		r = r[:12]
	}
	if r != "" && in.Modified {
		r += "+dirty"
	}
	return r
}

func (h authHandlers) setPassword(w http.ResponseWriter, r *http.Request) {
	p, _ := PrincipalFrom(r.Context())
	var req setPasswordRequest
	if err := readJSON(w, r, &req); err != nil {
		badRequest(w, err)
		return
	}
	addr := clientAddr(r)
	var throttled *auth.ThrottledError
	switch err := h.d.DB.Accounts.SetPassword(p.User, req.Current, req.New, addr); {
	case errors.As(err, &throttled):
		h.record(audit.Entry{Event: audit.PasswordFailed, Actor: string(p.User), Addr: addr, Detail: map[string]string{"throttled": "true"}})
		w.Header().Set("Retry-After", strconv.Itoa(int(throttled.Wait.Seconds())+1))
		writeError(w, http.StatusTooManyRequests, "too many failed attempts")
	case errors.Is(err, auth.ErrInvalid):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, auth.ErrUnauthorized):
		h.record(audit.Entry{Event: audit.PasswordFailed, Actor: string(p.User), Addr: clientAddr(r)})
		writeError(w, http.StatusForbidden, "the current password is wrong")
	case err != nil:
		writeError(w, http.StatusInternalServerError, "password not changed")
	default:
		h.record(audit.Entry{Event: audit.PasswordChanged, Actor: string(p.User), Addr: clientAddr(r)})
		w.WriteHeader(http.StatusNoContent)
	}
}

func (h authHandlers) listTokens(w http.ResponseWriter, r *http.Request) {
	p, _ := PrincipalFrom(r.Context())
	out := []tokenJSON{}
	for _, t := range h.d.DB.Accounts.Tokens(p.User) {
		out = append(out, toTokenJSON(t))
	}
	writeJSON(w, http.StatusOK, map[string]any{"tokens": out})
}

func (h authHandlers) createToken(w http.ResponseWriter, r *http.Request) {
	p, _ := PrincipalFrom(r.Context())
	var req createTokenRequest
	if err := readJSON(w, r, &req); err != nil {
		badRequest(w, err)
		return
	}
	if req.Scope == auth.ScopeMetrics && !h.isAdmin(p) {
		writeError(w, http.StatusForbidden, "only administrators create metrics tokens")
		return
	}
	// A token outlives the session that made it, and a change of the
	// password: making one is asked of the person, not of whoever holds
	// the session or another token.
	if p.Via != "session" {
		writeError(w, http.StatusForbidden, "making a token needs a signed-in browser, not a token")
		return
	}
	if reason := confirmAgain(w, r, h.d.DB.Accounts, p, req.Password); reason != "" {
		h.record(audit.Entry{Event: audit.TokenRefused, Actor: string(p.User), Addr: clientAddr(r), Detail: map[string]string{"reason": reason}})
		return
	}
	secret, t, err := h.d.DB.Accounts.CreateToken(p.User, req.Name, req.Scope, time.Duration(req.Days)*24*time.Hour)
	if errors.Is(err, auth.ErrInvalid) {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "token not created")
		return
	}
	h.record(audit.Entry{Event: audit.TokenCreated, Actor: string(p.User), Addr: clientAddr(r), Subject: t.ID, Detail: map[string]string{"scope": string(t.Scope), "name": t.Name}})
	writeJSON(w, http.StatusCreated, map[string]any{"token": toTokenJSON(t), "secret": secret})
}

func (h authHandlers) revokeToken(w http.ResponseWriter, r *http.Request) {
	p, _ := PrincipalFrom(r.Context())
	id := r.PathValue("id")
	switch err := h.d.DB.Accounts.RevokeToken(p.User, id); {
	case errors.Is(err, auth.ErrNotFound):
		writeError(w, http.StatusNotFound, "no such token")
	case err != nil:
		writeError(w, http.StatusInternalServerError, "token not revoked")
	default:
		h.record(audit.Entry{Event: audit.TokenRevoked, Actor: string(p.User), Addr: clientAddr(r), Subject: id})
		w.WriteHeader(http.StatusNoContent)
	}
}

// listUsers lists the accounts for administrators and for space
// administrators, who choose among them whom to grant a role.
func (h authHandlers) listUsers(w http.ResponseWriter, r *http.Request) {
	p, _ := PrincipalFrom(r.Context())
	may := false
	h.d.DB.Read(func(s *item.Store) { may = s.As(string(p.User)).AdministersASpace() })
	if !may {
		writeError(w, http.StatusForbidden, "administrators and space administrators only")
		return
	}
	out := []userJSON{}
	admin := h.isAdmin(p)
	for _, u := range h.d.DB.Accounts.Users() {
		j := userJSON{ID: u.ID, Username: u.Username, Suspended: u.Suspended}
		if admin {
			c := h.d.DB.Accounts.Contacts(u.ID)
			j.Email, j.Channels = c.Email, c.Channels()
			j.Identities = oidcHandlers{d: h.d}.providerIDs(u.ID)
		}
		out = append(out, j)
	}
	writeJSON(w, http.StatusOK, map[string]any{"users": out})
}

func (h authHandlers) createUser(w http.ResponseWriter, r *http.Request) {
	p, _ := PrincipalFrom(r.Context())
	if !h.isAdmin(p) {
		writeError(w, http.StatusForbidden, "administrators only")
		return
	}
	var req createUserRequest
	if err := readJSON(w, r, &req); err != nil {
		badRequest(w, err)
		return
	}
	u, err := h.d.DB.Accounts.CreateUser(req.Username, req.Password)
	switch {
	case errors.Is(err, auth.ErrInvalid):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, auth.ErrExists):
		writeError(w, http.StatusConflict, "username taken")
	case err != nil:
		writeError(w, http.StatusInternalServerError, "account not created")
	default:
		h.record(audit.Entry{Event: audit.UserCreated, Actor: string(p.User), Addr: clientAddr(r), Subject: string(u.ID), Detail: map[string]string{"username": u.Username}})
		writeJSON(w, http.StatusCreated, map[string]userJSON{"user": {ID: u.ID, Username: u.Username}})
	}
}

func (h authHandlers) setLanguage(w http.ResponseWriter, r *http.Request) {
	p, _ := PrincipalFrom(r.Context())
	var req setLanguageRequest
	if err := readJSON(w, r, &req); err != nil {
		badRequest(w, err)
		return
	}
	if req.Language != "" && !slices.Contains(web.Languages, req.Language) {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("language must be one of %v, or empty", web.Languages))
		return
	}
	if err := h.d.DB.Accounts.SetLanguage(p.User, req.Language); err != nil {
		writeError(w, http.StatusInternalServerError, "language not saved")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// setDisplayName records the name the caller chose to be called by
// (ADR-0246).
func (h authHandlers) setDisplayName(w http.ResponseWriter, r *http.Request) {
	p, _ := PrincipalFrom(r.Context())
	var req setDisplayNameRequest
	if err := readJSON(w, r, &req); err != nil {
		badRequest(w, err)
		return
	}
	switch err := h.d.DB.Accounts.SetDisplayName(p.User, req.DisplayName); {
	case errors.Is(err, auth.ErrInvalid):
		writeError(w, http.StatusBadRequest, err.Error())
	case err != nil:
		writeError(w, http.StatusInternalServerError, "display name not saved")
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

// userNames resolves user IDs to usernames for anyone signed in, so the UI
// can show who wrote or changed something instead of an ID. IDs are random
// and appear only in what the caller may read, so this reveals the names
// of people whose work the caller sees, and cannot list the accounts.
func (h authHandlers) userNames(w http.ResponseWriter, r *http.Request) {
	raw := r.URL.Query()["id"]
	if max := budget.Get().PageItems; len(raw) > max {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("at most %d ids per request", max))
		return
	}
	ids := make([]auth.UserID, len(raw))
	for i, id := range raw {
		ids[i] = auth.UserID(id)
	}
	names := map[auth.UserID]string{}
	// avatars names the content of the profile pictures of those who have
	// one (ADR-0050), so the UI shows them beside the names.
	avatars := map[auth.UserID]string{}
	for id, name := range h.d.DB.Accounts.Usernames(ids) {
		names[id] = name
		if tag := h.avatarTagOf(id); tag != "" {
			avatars[id] = tag
		}
	}
	// deleted names the IDs of deleted accounts, so the UI says so
	// instead of showing an ID (ADR-0262).
	deleted := []auth.UserID{}
	for id := range h.d.DB.Accounts.Deleted(ids) {
		deleted = append(deleted, id)
	}
	slices.Sort(deleted)
	writeJSON(w, http.StatusOK, map[string]any{"names": names, "avatars": avatars, "deleted": deleted})
}

// searchLimit bounds the matches a user search answers with.
const searchLimit = 20

// searchUsers finds accounts by part of their username, prefixes first,
// for choosing an assignee by typing a few letters.
func (h authHandlers) searchUsers(w http.ResponseWriter, r *http.Request) {
	p, _ := PrincipalFrom(r.Context())
	may := false
	h.d.DB.Read(func(s *item.Store) { may = s.As(string(p.User)).EditsASpace() })
	if !may {
		writeError(w, http.StatusForbidden, "only those who may edit in a space look up people")
		return
	}
	q := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))
	var prefix, inner []userJSON
	for _, u := range h.d.DB.Accounts.Users() {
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

// searchGroups finds groups by name for those who may edit in a space, so
// they can protect an item for a group (ADR-0078). It names the groups,
// not their members.
func (h authHandlers) searchGroups(w http.ResponseWriter, r *http.Request) {
	p, _ := PrincipalFrom(r.Context())
	q := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))
	may := false
	var groups []string
	h.d.DB.Read(func(s *item.Store) {
		if may = s.As(string(p.User)).EditsASpace(); may {
			groups = slices.Sorted(maps.Keys(s.Groups()))
		}
	})
	if !may {
		writeError(w, http.StatusForbidden, "only those who may edit in a space look up groups")
		return
	}
	var prefix, inner []string
	for _, g := range groups {
		name := strings.ToLower(g)
		switch {
		case strings.HasPrefix(name, q):
			prefix = append(prefix, g)
		case strings.Contains(name, q):
			inner = append(inner, g)
		}
	}
	out := append(prefix, inner...)
	if out == nil {
		out = []string{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"groups": out[:min(len(out), searchLimit)]})
}

func (h authHandlers) avatarTagOf(id auth.UserID) string {
	if data, _ := h.d.DB.Accounts.Avatar(id); data != nil {
		return avatarTag(data)
	}
	return ""
}
