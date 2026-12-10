package migrate

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/dbuchs7/orbithek/internal/item"
)

// These tests read from a stand-in that answers as the documentation of
// the Confluence Data Center REST API describes it (ADR-0023). They have
// not been run against a real site.

// dcContext is the context path the stand-in serves the site below.
const dcContext = "/confluence"

// fakeDataCenter serves the parts of the Confluence Data Center REST API
// the reader uses, below dcContext, with two pages per answer so the
// reader has to follow the next links. Its links are relative to the
// site's base, without the context path, as the site writes them.
type fakeDataCenter struct {
	t        *testing.T
	pages    []map[string]any
	restrict map[string]map[string]any // page ID + "/" + operation -> answer; missing: unrestricted
	broken   map[string]bool           // page ID + "/" + operation -> answer 404
	lists    map[string][]map[string]any
	refuse   map[string]bool   // lists answered 404, by their name in the address
	files    map[string]string // download path below the context -> content
	limited  atomic.Int32
	outside  atomic.Int32 // requests outside the context path
}

func (f *fakeDataCenter) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Authorization") != "Bearer secret-pat" {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	if !strings.HasPrefix(r.URL.Path, dcContext+"/") {
		f.outside.Add(1)
		http.NotFound(w, r)
		return
	}
	if f.limited.Load() > 0 {
		f.limited.Add(-1)
		w.Header().Set("Retry-After", "0")
		http.Error(w, "slow down", http.StatusTooManyRequests)
		return
	}
	path := strings.TrimPrefix(r.URL.Path, dcContext)
	q := r.URL.Query()
	links := map[string]any{"base": "http://" + r.Host + dcContext, "context": dcContext}
	answer := func(v any) { _ = json.NewEncoder(w).Encode(v) }
	switch {
	case path == "/rest/api/space/ENG":
		answer(map[string]any{"id": 98305, "key": "ENG", "name": "Engineering", "type": "global"})
	case strings.HasPrefix(path, "/rest/api/space/"):
		http.NotFound(w, r)
	case path == "/rest/api/content":
		if q.Get("spaceKey") != "ENG" || q.Get("type") != "page" || !strings.Contains(q.Get("expand"), "body.storage") || !strings.Contains(q.Get("expand"), "ancestors") {
			f.t.Errorf("pages asked with %v", q)
		}
		start, _ := strconv.Atoi(q.Get("start"))
		end := min(start+2, len(f.pages))
		if end < len(f.pages) {
			links["next"] = fmt.Sprintf("/rest/api/content?spaceKey=ENG&type=page&status=current&expand=body.storage,version,ancestors,history,space&limit=2&start=%d", end)
		}
		answer(map[string]any{"results": f.pages[start:end], "start": start, "limit": 2, "size": end - start, "_links": links})
	case strings.HasSuffix(path, "/restriction/byOperation/read") || strings.HasSuffix(path, "/restriction/byOperation/update"):
		parts := strings.Split(strings.TrimPrefix(path, "/rest/api/content/"), "/")
		key := parts[0] + "/" + parts[len(parts)-1]
		if f.broken[key] {
			http.NotFound(w, r)
			return
		}
		if a, ok := f.restrict[key]; ok {
			answer(a)
			return
		}
		answer(map[string]any{"operation": parts[len(parts)-1], "restrictions": map[string]any{
			"user": map[string]any{"results": []any{}, "size": 0}, "group": map[string]any{"results": []any{}, "size": 0}}})
	case strings.HasPrefix(path, "/rest/api/content/"):
		parts := strings.Split(strings.TrimPrefix(path, "/rest/api/content/"), "/")
		name := parts[len(parts)-1]
		if f.refuse[name] {
			http.NotFound(w, r)
			return
		}
		if name == "comment" && (q.Get("location") != "footer" || q.Get("depth") != "all") {
			f.t.Errorf("comments asked with %v", q)
		}
		list := f.lists[parts[0]+"/"+name]
		if list == nil {
			list = []map[string]any{}
		}
		answer(map[string]any{"results": list, "start": 0, "limit": pageLimit, "size": len(list), "_links": links})
	case f.files[path] != "":
		_, _ = w.Write([]byte(f.files[path]))
	default:
		http.NotFound(w, r)
	}
}

func dcUserJSON(username, name string) map[string]any {
	return map[string]any{"type": "known", "username": username, "userKey": "key-" + username, "displayName": name}
}

func dcPageJSON(id, title string, ancestors []string, body string, version int) map[string]any {
	var anc []any
	for _, a := range ancestors {
		anc = append(anc, map[string]any{"id": a, "type": "page", "title": "page " + a})
	}
	return map[string]any{"id": id, "type": "page", "status": "current", "title": title,
		"space":     map[string]any{"key": "ENG"},
		"history":   map[string]any{"createdBy": dcUserJSON("jdoe", "Jane Doe"), "createdDate": "2026-09-01T10:00:00.000+02:00"},
		"version":   map[string]any{"by": dcUserJSON("jdoe", "Jane Doe"), "when": "2026-10-01T12:00:00.000+02:00", "number": version},
		"ancestors": anc,
		"body":      map[string]any{"storage": map[string]any{"value": body, "representation": "storage"}}}
}

func newFakeDataCenter(t *testing.T) (*fakeDataCenter, ConfluenceDataCenter) {
	f := &fakeDataCenter{t: t, restrict: map[string]map[string]any{}, broken: map[string]bool{}}
	f.pages = []map[string]any{
		dcPageJSON("100", "Home", nil, "<p>Welcome</p>", 3),
		dcPageJSON("101", "Secrets", []string{"100"}, "<p>Only for a few</p>", 1),
		dcPageJSON("102", "Unknown access", []string{"100"}, "<p>Who may read this?</p>", 1),
		dcPageJSON("103", "Child", []string{"100", "101"}, `<p>See <ac:link><ri:page ri:content-title="Home"/></ac:link></p>`, 2),
		dcPageJSON("104", "Someone gone", []string{"100"}, "<p>Kept for one</p>", 1),
	}
	f.restrict["101/read"] = map[string]any{"operation": "read", "restrictions": map[string]any{
		"user":  map[string]any{"results": []any{dcUserJSON("jdoe", "Jane Doe")}},
		"group": map[string]any{"results": []any{map[string]any{"type": "group", "name": "devs"}}},
	}}
	f.broken["102/read"] = true
	// A user the site names without a username, as an anonymised one.
	f.restrict["104/update"] = map[string]any{"operation": "update", "restrictions": map[string]any{
		"user":  map[string]any{"results": []any{map[string]any{"type": "known", "userKey": "8a7f808a"}}},
		"group": map[string]any{"results": []any{}},
	}}
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)
	return f, ConfluenceDataCenter{Site: srv.URL + dcContext + "/", Token: "secret-pat", Client: srv.Client()}
}

func TestConfluenceDataCenterReadsSpacesPagesAndRestrictions(t *testing.T) {
	f, c := newFakeDataCenter(t)
	f.limited.Store(1) // the site asks the reader to slow down once
	snap, problems, err := c.Read(context.Background(), []string{"ENG"})
	if err != nil {
		t.Fatal(err)
	}
	if f.outside.Load() != 0 {
		t.Errorf("%d requests went outside the context path", f.outside.Load())
	}
	if len(snap.Spaces) != 1 || snap.Spaces[0] != (SrcSpace{Key: "ENG", Name: "Engineering"}) || !strings.HasPrefix(snap.Instance, "127.0.0.1:") {
		t.Fatalf("spaces %+v, instance %q", snap.Spaces, snap.Instance)
	}
	if len(snap.Pages) != 5 {
		t.Fatalf("%d pages, want 5 across three answers", len(snap.Pages))
	}
	byID := map[string]SrcPage{}
	for _, p := range snap.Pages {
		byID[p.ID] = p
	}
	if p := byID["100"]; p.Parent != "" || p.Body != "<p>Welcome</p>" || p.Version != "3" || p.Space != "ENG" || !strings.Contains(p.Raw, `"title":"Home"`) ||
		p.ReadAllowList != nil || p.EditAllowList != nil {
		t.Errorf("home %+v", p)
	}
	if p := byID["101"]; p.Parent != "100" || !slices.Equal(p.ReadAllowList, []string{"jdoe", "group:devs"}) || p.EditAllowList != nil {
		t.Errorf("secrets %+v", p)
	}
	// The parent is the last ancestor.
	if p := byID["103"]; p.Parent != "101" {
		t.Errorf("child %+v", p)
	}
	// An unreadable restriction, and a user named without a username,
	// restrict; they never open the page.
	if p := byID["102"]; !slices.Equal(p.ReadAllowList, []string{unreadableRestriction}) {
		t.Errorf("unknown access %+v", p)
	}
	if p := byID["104"]; p.ReadAllowList != nil || !slices.Equal(p.EditAllowList, []string{unreadableRestriction}) {
		t.Errorf("someone gone %+v", p)
	}
	text := fmt.Sprint(problems)
	for _, want := range []string{"102", "restricted to no one", "without a username", "8a7f808a"} {
		if !strings.Contains(text, want) {
			t.Errorf("problems lack %q: %v", want, problems)
		}
	}
	// Accounts are named by their usernames, with the names the site gives.
	if !slices.Equal(snap.Users, []SrcUser{{ID: "jdoe", Name: "Jane Doe"}}) {
		t.Errorf("users %+v", snap.Users)
	}
}

func TestConfluenceDataCenterFailsClearly(t *testing.T) {
	_, c := newFakeDataCenter(t)
	if _, _, err := c.Read(context.Background(), []string{"NOPE"}); err == nil || !strings.Contains(err.Error(), "space NOPE not found") {
		t.Errorf("unknown space: %v", err)
	}
	bad := c
	bad.Token = "wrong"
	if _, _, err := bad.Read(context.Background(), []string{"ENG"}); err == nil || !strings.Contains(err.Error(), "401") {
		t.Errorf("wrong token: %v", err)
	}
	// Without the context path the site is not found.
	root := c
	root.Site = strings.TrimSuffix(c.Site, dcContext+"/")
	if _, _, err := root.Read(context.Background(), []string{"ENG"}); err == nil {
		t.Error("the site was read without its context path")
	}
	for _, site := range []string{"", "ftp://x", "not a url", "https://wiki.example/?x=1"} {
		if _, _, err := (ConfluenceDataCenter{Site: site}).Read(context.Background(), []string{"ENG"}); err == nil {
			t.Errorf("site %q accepted", site)
		}
	}
	if _, _, err := c.Read(context.Background(), nil); err == nil {
		t.Error("no spaces accepted")
	}
	// Jira Data Center is not read, and naming projects says so.
	if _, _, err := ReadDataCenter(context.Background(), c.Site, c.Token, c.Client, []string{"ENG"}, []string{"PLAT"}); err == nil || !strings.Contains(err.Error(), "projects are not read") {
		t.Errorf("projects: %v", err)
	}
}

func TestConfluenceDataCenterRefusesForeignLinks(t *testing.T) {
	r := &dcReader{site: cloudSite{label: dcLabel, base: mustURL(t, "https://wiki.example"), token: "t", bearer: true}, context: dcContext}
	for _, link := range []string{"https://evil.example/rest/api/content", "//evil.example/rest/api/content", "http://wiki.example/rest/api/content", "rest/api/content"} {
		if _, err := r.path(link); err == nil || !strings.Contains(err.Error(), "unexpected link") {
			t.Errorf("%s: %v", link, err)
		}
	}
	for link, want := range map[string]string{
		"/rest/api/content?start=2":                    "/confluence/rest/api/content?start=2",
		"/confluence/rest/api/content?start=2":         "/confluence/rest/api/content?start=2",
		"https://wiki.example/confluence/download/a/1": "/confluence/download/a/1",
		"/download/attachments/1/a%20b.png?version=2":  "/confluence/download/attachments/1/a%20b.png?version=2",
	} {
		if got, err := r.path(link); err != nil || got != want {
			t.Errorf("%s: %q %v, want %q", link, got, err, want)
		}
	}
}

func TestConfluenceDataCenterImportsEndToEnd(t *testing.T) {
	f, c := newFakeDataCenter(t)
	user := func(name string) map[string]any { return dcUserJSON(name, strings.ToUpper(name[:1])+name[1:]) }
	f.lists = map[string][]map[string]any{
		"100/comment": {{"id": "c1", "type": "comment",
			"history": map[string]any{"createdBy": user("anna"), "createdDate": "2026-10-02T10:00:00.000+02:00"},
			"version": map[string]any{"by": user("ben"), "when": "2026-10-03T10:00:00.000+02:00", "number": 2},
			"body":    map[string]any{"storage": map[string]any{"value": "<p>Please add the on-call rota.</p><p>Thanks</p>"}}}},
		"100/attachment": {
			{"id": "att1", "type": "attachment", "title": "rota.csv", "extensions": map[string]any{"fileSize": 9, "mediaType": "text/csv"},
				"_links": map[string]any{"download": "/download/attachments/100/rota.csv?version=1&api=v2"}},
			{"id": "att2", "type": "attachment", "title": "lost.png", "extensions": map[string]any{"fileSize": 3}, "_links": map[string]any{}},
		},
		"100/version": {
			{"by": user("ben"), "when": "2026-10-01T12:00:00.000+0200", "number": 3, "message": "Rota added"},
			{"by": user("anna"), "when": "2026-09-20T09:00:00.000Z", "number": 2},
		},
	}
	f.files = map[string]string{"/download/attachments/100/rota.csv": "mon,anna\n"}
	snap, problems, err := c.Read(context.Background(), []string{"ENG"})
	if err != nil {
		t.Fatal(err)
	}
	home := snap.Pages[0]
	if len(home.Comments) != 1 || home.Comments[0].Body != "Please add the on-call rota.\n\nThanks" || home.Comments[0].Author != "anna" || home.Comments[0].AuthorName != "Anna" {
		t.Fatalf("comments read: %+v", home.Comments)
	}
	if len(home.Attachments) != 1 || home.Attachments[0].URL != "/confluence/download/attachments/100/rota.csv?version=1&api=v2" ||
		len(home.History) != 2 || home.History[0].What != "version 2" || home.History[1].What != "version 3: Rota added" || home.History[1].At.Hour() != 10 {
		t.Fatalf("files %+v, history %+v", home.Attachments, home.History)
	}
	if p := fmt.Sprint(problems); !strings.Contains(p, `attachment "lost.png" has no address`) {
		t.Errorf("problems: %v", p)
	}
	fetch, err := DataCenterFetcher(c.Site, c.Token, c.Client)
	if err != nil {
		t.Fatal(err)
	}
	db := openDB(t)
	rep, files := importAll(t, db, snap, fetch, false)
	if rep.Created != 5 || files.Stored != 2 || len(files.Problems) != 0 {
		t.Fatalf("report %+v, files %+v", rep, files)
	}
	var items []item.Item
	db.Read(func(s *item.Store) { items = s.Find(item.Query{Space: "ENG"}) })
	byTitle := map[string]item.Item{}
	for _, it := range items {
		byTitle[it.Title] = it
	}
	if it := byTitle["Child"]; it.Parent != byTitle["Secrets"].ID || len(it.Body.Blocks) == 0 || !slices.Contains(it.Body.Blocks[0].Mentions, byTitle["Home"].ID) {
		t.Fatalf("tree or link lost: %+v", it)
	}
	if r := byTitle["Unknown access"].Restriction.Read; len(r) != 1 || !strings.Contains(r[0], unreadableRestriction) {
		t.Fatalf("unknown access restriction %v", r)
	}
	it := byTitle["Home"]
	if it.Origin == nil || it.Origin.System != "confluence" || it.Origin.Instance != snap.Instance {
		t.Fatalf("origin %+v", it.Origin)
	}
	if len(it.Comments) != 1 || !strings.HasPrefix(it.Comments[0].Text, "Anna · 2026-10-02 08:00 UTC · Confluence comment c1\n\nPlease add") {
		t.Fatalf("comments written: %+v", it.Comments)
	}
	if _, text, _ := fileOf(t, db, it.ID, "rota.csv"); text != "mon,anna\n" {
		t.Errorf("rota.csv: %q", text)
	}
	if _, history, _ := fileOf(t, db, it.ID, "History in Confluence.md"); !strings.Contains(history, "- 2026-10-01 10:00 · Ben · version 3: Rota added\n") {
		t.Errorf("history: %q", history)
	}
	// A second run changes nothing.
	if rep, files := importAll(t, db, snap, fetch, false); rep.Created+rep.Updated != 0 || files.Stored != 0 || files.Unchanged != 2 {
		t.Fatalf("second run: %+v %+v", rep, files)
	}

	// A site that does not answer a list — the versions, which older sites
	// lack — is told once, and the import goes on.
	f.refuse = map[string]bool{"version": true}
	snap, problems, err = c.Read(context.Background(), []string{"ENG"})
	n := 0
	for _, p := range problems {
		if strings.Contains(p.Message, "does not answer the versions of pages (status 404)") {
			n++
		}
	}
	if err != nil || n != 1 || len(snap.Pages) != 5 || len(snap.Pages[0].History) != 0 || len(snap.Pages[0].Comments) != 1 {
		t.Fatalf("a refused list: %v, told %d times, %d pages", err, n, len(snap.Pages))
	}
}

func TestTheDataCenterFetcherAsksOnlyTheSite(t *testing.T) {
	fetch, err := DataCenterFetcher("https://wiki.example/confluence", "token", nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, u := range []string{"https://evil.example/x", "//evil.example/x", "http://wiki.example/x", ""} {
		if _, err := fetch(context.Background(), SrcAttachment{URL: u}); err == nil {
			t.Errorf("%q is fetched", u)
		}
	}
}

func mustURL(t *testing.T, s string) *url.URL {
	t.Helper()
	u, err := url.Parse(s)
	if err != nil {
		t.Fatal(err)
	}
	return u
}
