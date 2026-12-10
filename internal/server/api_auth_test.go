package server

import (
	"bytes"
	"encoding/json"
	"github.com/dbuchs7/orbithek/internal/buildinfo"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/dbuchs7/orbithek/internal/audit"
	"github.com/dbuchs7/orbithek/internal/auth"
	"github.com/dbuchs7/orbithek/internal/budget"
)

const adminPassword = "admin password!"

type client struct {
	t      *testing.T
	h      http.Handler
	cookie *http.Cookie
	bearer string
	// password is what the client signed in with: given again where a
	// change asks for it (ADR-0229).
	password string
}

func (c *client) do(method, path, body string) *httptest.ResponseRecorder {
	c.t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.RemoteAddr = "192.0.2.1:4000"
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.cookie != nil {
		req.AddCookie(c.cookie)
	}
	if c.bearer != "" {
		req.Header.Set("Authorization", "Bearer "+c.bearer)
	}
	rec := httptest.NewRecorder()
	c.h.ServeHTTP(rec, req)
	return rec
}

func (c *client) expect(method, path, body string, status int) map[string]any {
	c.t.Helper()
	rec := c.do(method, path, body)
	if rec.Code != status {
		c.t.Fatalf("%s %s: status %d, want %d; body %s", method, path, rec.Code, status, rec.Body)
	}
	var out map[string]any
	if rec.Body.Len() > 0 {
		_ = json.Unmarshal(rec.Body.Bytes(), &out)
	}
	return out
}

func (c *client) login(username, password string) {
	c.t.Helper()
	rec := c.do("POST", "/api/login", `{"username":"`+username+`","password":"`+password+`"}`)
	if rec.Code != http.StatusOK {
		c.t.Fatalf("login %s: %d %s", username, rec.Code, rec.Body)
	}
	for _, ck := range rec.Result().Cookies() {
		if ck.Name == SessionCookie {
			c.cookie = ck
		}
	}
	c.password = password
}

func setupAuth(t *testing.T, opts ...func(*Deps)) (http.Handler, Deps) {
	t.Helper()
	d := testDeps(t)
	for _, o := range opts {
		o(&d)
	}
	if _, err := d.DB.EnsureAdmin("admin", adminPassword); err != nil {
		t.Fatal(err)
	}
	d.Collab = NewCollab(d.DB)
	// Every exchange with a described route is held against its types.
	routes := Routes(d)
	return fitting(t, routes, Handler(routes, d.DB.Accounts)), d
}

// publicAPI is every API route an anonymous caller may reach. Adding one is
// a security decision; this list makes it a visible one.
var publicAPI = map[string]bool{
	"/api/login":                  true,
	"/api/oidc":                   true, // whether single sign-on exists
	"/api/oidc/login":             true,
	"/api/oidc/callback":          true,
	"/api/signup":                 true, // asking for an account (ADR-0061)
	"/api/password-reset":         true, // a forgotten password (ADR-0064)
	"/api/password-reset/confirm": true,
	// The engine's redirect back to a begun connection (ADR-0151): the
	// session cookie is not sent with it, the state cookie binds it.
	"/api/engines/{id}/connect/callback": true,
	// The client metadata document engines read this server's name,
	// callbacks and public key from (ADR-0152); it holds no secret.
	"/api/engines/client-metadata": true,
	// Google's redirect back to a begun connection of a person's Google
	// account (ADR-0174), bound by its state cookie as the engine's is.
	"/api/calendar-accounts/google/callback": true,
	"/api/album/google/callback":             true, // back from signing in at Google for an import (ADR-0177)
	// What a link to an album folder shows to whoever holds its secret
	// (ADR-0295): read-only, pictures alone, nothing unless
	// OT_ALBUM_LINKS=on.
	"/api/public/album/{secret}":                  true,
	"/api/public/album/{secret}/unlock":           true,
	"/api/public/album/{secret}/{file}/thumbnail": true,
	"/api/public/album/{secret}/{file}/original":  true,
}

func TestEveryAPIRouteButLoginNeedsAPrincipal(t *testing.T) {
	for _, rt := range Routes(testDeps(t)) {
		if !strings.HasPrefix(rt.Pattern, "/api/") {
			continue
		}
		if want := publicAPI[rt.Pattern]; (rt.Access == Public) != want {
			t.Errorf("%s %s is %s", rt.Method, rt.Pattern, rt.Access)
		}
	}
	h, _ := setupAuth(t)
	anon := &client{t: t, h: h}
	for _, rt := range Routes(testDeps(t)) {
		if strings.HasPrefix(rt.Pattern, "/api/") && rt.Access != Public {
			path := strings.ReplaceAll(rt.Pattern, "{id}", "x")
			anon.expect(rt.Method, path, "", http.StatusUnauthorized)
		}
	}
}

func TestLoginSessionAndLogout(t *testing.T) {
	h, _ := setupAuth(t)
	c := &client{t: t, h: h}
	c.expect("POST", "/api/login", `{"username":"admin","password":"wrong password!"}`, http.StatusUnauthorized)
	c.expect("POST", "/api/login", `{"username":"nobody","password":"wrong password!"}`, http.StatusUnauthorized)

	c.login("admin", adminPassword)
	if !c.cookie.HttpOnly || c.cookie.SameSite != http.SameSiteStrictMode || c.cookie.Path != "/" {
		t.Fatalf("cookie %+v", c.cookie)
	}
	me := c.expect("GET", "/api/me", "", http.StatusOK)
	if me["admin"] != true || me["via"] != "session" {
		t.Fatalf("me %v", me)
	}
	// Signed-in users see which build runs, for the footer; anonymous
	// callers do not (the next request after logout is refused).
	if v, _ := me["version"].(string); v != buildinfo.Get().Version || v == "" {
		t.Fatalf("version %v, want %q", me["version"], buildinfo.Get().Version)
	}
	c.expect("POST", "/api/logout", "", http.StatusNoContent)
	c.expect("GET", "/api/me", "", http.StatusUnauthorized)
}

func TestRequestBodiesAreStrict(t *testing.T) {
	h, _ := setupAuth(t)
	c := &client{t: t, h: h}
	req := httptest.NewRequest("POST", "/api/login", strings.NewReader(`{"username":"admin","password":"x"}`))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded") // what a cross-site form sends
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("form-encoded login: %d", rec.Code)
	}
	c.expect("POST", "/api/login", `{"username":"admin","password":"x","admin":true}`, http.StatusBadRequest)
	c.expect("POST", "/api/login", `{"username":"admin"} {}`, http.StatusBadRequest)
	c.expect("POST", "/api/login", `{"username":"admin"} x`, http.StatusBadRequest)
	big := `{"username":"` + strings.Repeat("a", int(budget.Get().RequestBody)) + `"}`
	c.expect("POST", "/api/login", big, http.StatusRequestEntityTooLarge)
}

func TestLoginIsThrottled(t *testing.T) {
	h, _ := setupAuth(t)
	c := &client{t: t, h: h}
	for range auth.MaxFailures {
		c.expect("POST", "/api/login", `{"username":"admin","password":"wrong password!"}`, http.StatusUnauthorized)
	}
	rec := c.do("POST", "/api/login", `{"username":"admin","password":"`+adminPassword+`"}`)
	if rec.Code != http.StatusTooManyRequests || rec.Header().Get("Retry-After") == "" {
		t.Fatalf("status %d, Retry-After %q", rec.Code, rec.Header().Get("Retry-After"))
	}
}

func TestTokens(t *testing.T) {
	h, _ := setupAuth(t)
	c := &client{t: t, h: h}
	c.login("admin", adminPassword)
	c.expect("POST", "/api/tokens", `{"password":"`+adminPassword+`","name":"x","scope":"root","days":1}`, http.StatusBadRequest)
	c.expect("POST", "/api/tokens", `{"password":"`+adminPassword+`","name":"x"`, http.StatusBadRequest)

	read := c.expect("POST", "/api/tokens", `{"password":"`+adminPassword+`","name":"reader","scope":"read","days":1}`, http.StatusCreated)
	full := c.expect("POST", "/api/tokens", `{"password":"`+adminPassword+`","name":"ci","scope":"full","days":30}`, http.StatusCreated)
	if !strings.HasPrefix(read["secret"].(string), auth.TokenPrefix) {
		t.Fatalf("secret %v", read["secret"])
	}
	list := c.expect("GET", "/api/tokens", "", http.StatusOK)
	if n := len(list["tokens"].([]any)); n != 2 {
		t.Fatalf("%d tokens listed", n)
	}
	if bytes.Contains([]byte(c.do("GET", "/api/tokens", "").Body.String()), []byte(auth.TokenPrefix)) {
		t.Fatal("the listing shows a secret")
	}

	r := &client{t: t, h: h, bearer: read["secret"].(string)}
	if me := r.expect("GET", "/api/me", "", http.StatusOK); me["scope"] != "read" || me["via"] != "token" {
		t.Fatalf("read token: %v", me)
	}
	r.expect("POST", "/api/tokens", `{"name":"y","scope":"full","days":1}`, http.StatusForbidden)
	r.expect("POST", "/api/logout", "", http.StatusForbidden)

	f := &client{t: t, h: h, bearer: full["secret"].(string)}
	f.expect("GET", "/api/me", "", http.StatusOK)
	f.expect("POST", "/api/logout", "", http.StatusNoContent) // a token has no session to end
	id := full["token"].(map[string]any)["id"].(string)
	c.expect("DELETE", "/api/tokens/"+id, "", http.StatusNoContent)
	c.expect("DELETE", "/api/tokens/"+id, "", http.StatusNotFound)
	f.expect("GET", "/api/me", "", http.StatusUnauthorized)

	// A credential that does not resolve is not replaced by the cookie.
	both := &client{t: t, h: h, cookie: c.cookie, bearer: "ot_forged"}
	both.expect("GET", "/api/me", "", http.StatusUnauthorized)
	basic := httptest.NewRequest("GET", "/api/me", nil)
	basic.Header.Set("Authorization", "Basic YWRtaW46eA==")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, basic)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("basic auth: %d", rec.Code)
	}
}

func TestUsersAndPasswords(t *testing.T) {
	h, _ := setupAuth(t)
	admin := &client{t: t, h: h}
	admin.login("admin", adminPassword)
	admin.expect("POST", "/api/users", `{"username":"bert","password":"short"}`, http.StatusBadRequest)
	admin.expect("POST", "/api/users", `{"username":"bert","password":"bert's password"}`, http.StatusCreated)
	admin.expect("POST", "/api/users", `{"username":"Bert","password":"bert's password"}`, http.StatusConflict)
	admin.expect("POST", "/api/users", `{"username":1}`, http.StatusBadRequest)
	if users := admin.expect("GET", "/api/users", "", http.StatusOK); len(users["users"].([]any)) != 2 {
		t.Fatalf("users %v", users)
	}

	bert := &client{t: t, h: h}
	bert.login("bert", "bert's password")
	if me := bert.expect("GET", "/api/me", "", http.StatusOK); me["admin"] != false {
		t.Fatalf("bert is admin: %v", me)
	}
	bert.expect("GET", "/api/users", "", http.StatusForbidden)
	bert.expect("POST", "/api/users", `{"username":"carla","password":"carla's password"}`, http.StatusForbidden)

	bert.expect("PUT", "/api/me/password", `{"current":"wrong password!","new":"a new password!"}`, http.StatusForbidden)
	bert.expect("PUT", "/api/me/password", `{"current":"bert's password","new":"short"}`, http.StatusBadRequest)
	bert.expect("PUT", "/api/me/password", `{"current":"bert's password"`, http.StatusBadRequest)
	bert.expect("PUT", "/api/me/password", `{"current":"bert's password","new":"a new password!"}`, http.StatusNoContent)
	bert.expect("GET", "/api/me", "", http.StatusUnauthorized) // sessions end with the old password
	bert.login("bert", "a new password!")
}

func TestLanguageThroughTheAPI(t *testing.T) {
	w := newWorld(t)
	me := w.bert.expect("GET", "/api/me", "", http.StatusOK)
	if me["language"] != "" || len(me["languages"].([]any)) < 2 {
		t.Fatalf("me %v", me)
	}
	w.bert.expect("PUT", "/api/me/language", `{"language":"de"}`, http.StatusNoContent)
	if got := w.bert.expect("GET", "/api/me", "", http.StatusOK)["language"]; got != "de" {
		t.Fatalf("language %v", got)
	}
	if got := w.vera.expect("GET", "/api/me", "", http.StatusOK)["language"]; got != "" {
		t.Fatalf("another user's language changed: %v", got)
	}
	w.bert.expect("PUT", "/api/me/language", `{"language":"fr"}`, http.StatusBadRequest)
	w.bert.expect("PUT", "/api/me/language", `{"language":""}`, http.StatusNoContent)
}

// TestDisplayNameThroughTheAPI: one chooses the name one is called by on
// one's own account; GET /api/me names it beside the username, which stays
// (ADR-0246).
func TestDisplayNameThroughTheAPI(t *testing.T) {
	w := newWorld(t)
	user := func(c *client) map[string]any {
		return c.expect("GET", "/api/me", "", http.StatusOK)["user"].(map[string]any)
	}
	if got, ok := user(w.bert)["displayName"]; ok {
		t.Fatalf("a display name before one was chosen: %v", got)
	}
	w.bert.expect("PUT", "/api/me/display-name", `{"displayName":"  Bert Muster "}`, http.StatusNoContent)
	if got := user(w.bert); got["displayName"] != "Bert Muster" || got["username"] != "bert" {
		t.Fatalf("user %v", got)
	}
	if got, ok := user(w.vera)["displayName"]; ok {
		t.Fatalf("another user's display name changed: %v", got)
	}
	w.bert.expect("PUT", "/api/me/display-name", `{"displayName":"`+strings.Repeat("x", auth.MaxDisplayName+1)+`"}`, http.StatusBadRequest)
	w.bert.expect("PUT", "/api/me/display-name", `{"displayName":"Bert\nMuster"}`, http.StatusBadRequest)
	if got := user(w.bert)["displayName"]; got != "Bert Muster" {
		t.Fatalf("a refused name changed the display name: %v", got)
	}
	w.bert.expect("PUT", "/api/me/display-name", `{"displayName":""}`, http.StatusNoContent)
	if got, ok := user(w.bert)["displayName"]; ok {
		t.Fatalf("a cleared display name: %v", got)
	}
}

func TestUserNamesForAnyoneSignedIn(t *testing.T) {
	w := newWorld(t)
	got := w.carla.expect("GET", "/api/users/names?id="+w.ids["bert"]+"&id="+w.ids["vera"]+"&id=nobody", "", http.StatusOK)
	names := got["names"].(map[string]any)
	if names[w.ids["bert"]] != "bert" || names[w.ids["vera"]] != "vera" || len(names) != 2 {
		t.Fatalf("names %v", names)
	}
	if rec := (&client{t: t, h: w.carla.h}).do("GET", "/api/users/names?id="+w.ids["bert"], ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("anonymous: %d", rec.Code)
	}
	many := strings.Repeat("&id=x", budget.Get().PageItems+1)
	w.carla.expect("GET", "/api/users/names?"+many[1:], "", http.StatusBadRequest)
}

// TestAWrongCurrentPasswordIsThrottledThroughTheAPI: the change of one's
// own password counts wrong current passwords as a login counts wrong
// ones, and answers 429 with how long to wait.
func TestAWrongCurrentPasswordIsThrottledThroughTheAPI(t *testing.T) {
	w := newWorld(t)
	for range auth.MaxFailures {
		w.vera.expect("PUT", "/api/me/password", `{"current":"wrong password!","new":"a new password!"}`, http.StatusForbidden)
	}
	rec := w.vera.do("PUT", "/api/me/password", `{"current":"wrong password!","new":"a new password!"}`)
	if rec.Code != http.StatusTooManyRequests || rec.Header().Get("Retry-After") == "" {
		t.Fatalf("after %d wrong passwords: %d, Retry-After %q", auth.MaxFailures, rec.Code, rec.Header().Get("Retry-After"))
	}
	failed := 0
	for _, e := range w.db.Audit.List(0, 1000) {
		if e.Event == audit.PasswordFailed {
			failed++
		}
	}
	if failed != auth.MaxFailures+1 {
		t.Errorf("%d failures audited, want every one and the refusal", failed)
	}
}

// TestAChangeWithASessionComesFromTheServersOwnPages (ADR-0027): the
// session cookie is sent by the browser itself. A change it carries is
// taken only when the browser says the request was made by a page of this
// server; a request from another site — or from another host of the same
// site, which SameSite=Strict lets through — is answered as one without a
// session. Reading, a token, and a client that is no browser are left alone.
func TestAChangeWithASessionComesFromTheServersOwnPages(t *testing.T) {
	w := newWorld(t)
	w.bert.expect("POST", "/api/items", `{"space":"PLAT","type":"task","title":"Kept","properties":{"priority":"low"}}`, http.StatusCreated)
	send := func(method, path string, headers map[string]string) int {
		req := httptest.NewRequest(method, path, nil)
		req.AddCookie(w.bert.cookie)
		for k, v := range headers {
			req.Header.Set(k, v)
		}
		rec := httptest.NewRecorder()
		w.bert.h.ServeHTTP(rec, req)
		return rec.Code
	}
	trash := "/api/items/PLAT-1/trash"
	for name, h := range map[string]map[string]string{
		"another site":                  {"Sec-Fetch-Site": "cross-site"},
		"another host of the same site": {"Sec-Fetch-Site": "same-site"},
		"another origin, by Origin":     {"Origin": "https://elsewhere.example"},
		"an opaque origin":              {"Origin": "null"},
	} {
		if code := send("POST", trash, h); code != http.StatusUnauthorized {
			t.Errorf("a change from %s: %d, want it answered as without a session", name, code)
		}
	}
	if got := w.bert.expect("GET", "/api/items/PLAT-1", "", http.StatusOK); field(got, "item", "presence") != "live" {
		t.Fatalf("the item was changed: %v", got)
	}
	// Reading from elsewhere is as before: the cookie's own rule covers it.
	if code := send("GET", "/api/items/PLAT-1", map[string]string{"Sec-Fetch-Site": "cross-site"}); code != http.StatusOK {
		t.Errorf("reading: %d", code)
	}
	// The server's own pages, an address typed, and a client that is no browser.
	for name, h := range map[string]map[string]string{
		"the same origin": {"Sec-Fetch-Site": "same-origin", "Origin": "https://elsewhere.example"},
		"its own host":    {"Origin": "http://example.com"},
		"no browser":      {},
	} {
		code := send("POST", trash, h)
		if code != http.StatusOK && code != http.StatusNoContent {
			t.Errorf("a change from %s: %d", name, code)
		}
		w.bert.expect("POST", "/api/items/PLAT-1/restore", "", http.StatusOK)
	}
	// A token is no cookie: it is not sent by the browser on its own.
	secret := w.bert.expect("POST", "/api/tokens", `{"password":"bert's password","name":"script","scope":"full","days":1}`, http.StatusCreated)["secret"].(string)
	req := httptest.NewRequest("POST", trash, nil)
	req.Header.Set("Authorization", "Bearer "+secret)
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	rec := httptest.NewRecorder()
	w.bert.h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK && rec.Code != http.StatusNoContent {
		t.Errorf("a token from elsewhere: %d", rec.Code)
	}
}

// TestWhatLetsSomeoneKeepAnAccountAsksForThePasswordAgain (ADR-0229): a
// token outlives the session that made it, and a password reset goes to
// the account's mail address. Making a token and changing that address
// are asked of the person: the password is given again, a signed-in
// browser is needed, and a refusal is audited. The other channels, and an
// address that stays as it is, are saved as before.
func TestWhatLetsSomeoneKeepAnAccountAsksForThePasswordAgain(t *testing.T) {
	w := newWorld(t)
	token := `{"name":"script","scope":"full","days":1`
	for name, body := range map[string]string{"no password": token + `}`, "a wrong password": token + `,"password":"not bert's password"}`} {
		got := w.bert.expect("POST", "/api/tokens", body, http.StatusForbidden)
		if got["code"] != "password" {
			t.Errorf("a token with %s: %v", name, got)
		}
	}
	secret := w.bert.expect("POST", "/api/tokens", token+`,"password":"bert's password"}`, http.StatusCreated)["secret"].(string)
	script := &client{t: t, h: w.bert.h, bearer: secret}
	// A token makes no token and changes no address, whatever it knows.
	script.expect("POST", "/api/tokens", token+`,"password":"bert's password"}`, http.StatusForbidden)
	script.expect("PUT", "/api/me/contacts", `{"email":"elsewhere@example.org","password":"bert's password"}`, http.StatusForbidden)
	// Another channel needs no password, with a session or a token.
	script.expect("PUT", "/api/me/contacts", `{"teams":"https://example.webhook.office.com/webhookb2/x"}`, http.StatusOK)

	for name, body := range map[string]string{"no password": `{"email":"bert@example.org"}`, "a wrong password": `{"email":"bert@example.org","password":"not bert's password"}`} {
		got := w.bert.expect("PUT", "/api/me/contacts", body, http.StatusForbidden)
		if got["code"] != "password" {
			t.Errorf("a mail address with %s: %v", name, got)
		}
	}
	if got := w.bert.expect("GET", "/api/me/contacts", "", http.StatusOK); got["email"] != nil && got["email"] != "" {
		t.Fatalf("the address was changed: %v", got)
	}
	w.bert.expect("PUT", "/api/me/contacts", `{"email":"bert@example.org","password":"bert's password"}`, http.StatusOK)
	// The same address again, with another channel: nothing to confirm.
	w.bert.expect("PUT", "/api/me/contacts", `{"email":"bert@example.org","teams":"https://example.webhook.office.com/webhookb2/y"}`, http.StatusOK)
	// Taking the address away is a change of it.
	w.bert.expect("PUT", "/api/me/contacts", `{"teams":"https://example.webhook.office.com/webhookb2/y"}`, http.StatusForbidden)

	refused := map[string]int{}
	for _, e := range w.db.Audit.List(0, 1000) {
		refused[e.Event]++
	}
	if refused[audit.TokenRefused] != 2 || refused[audit.ContactsRefused] != 3 {
		t.Errorf("refusals audited: %d tokens, %d addresses", refused[audit.TokenRefused], refused[audit.ContactsRefused])
	}
}
