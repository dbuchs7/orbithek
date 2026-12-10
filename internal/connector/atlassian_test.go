package connector

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/dbuchs7/orbithek/internal/item"
	"github.com/dbuchs7/orbithek/internal/migrate"
	"github.com/dbuchs7/orbithek/internal/site"
)

// atlassianSite answers the requests of the Atlassian Cloud readers: one
// Confluence space with two pages, the second readable only by acc-anna
// and a group, and one Jira project with one issue assigned to acc-anna.
func atlassianSite(t *testing.T) *httptest.Server {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if u, p, _ := r.BasicAuth(); u != "anna@acme.example" || p != "tok" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		answer := func(v any) { _ = json.NewEncoder(w).Encode(v) }
		page := func(id, title, parent string) map[string]any {
			p := map[string]any{"id": id, "title": title, "version": map[string]any{"number": 1},
				"body": map[string]any{"storage": map[string]any{"value": "<p>" + title + "</p>"}}}
			if parent != "" {
				p["parentId"], p["parentType"] = parent, "page"
			}
			return p
		}
		none := map[string]any{"results": []any{}}
		switch {
		case r.URL.Path == "/wiki/api/v2/spaces":
			answer(map[string]any{"results": []any{map[string]any{"id": "7", "key": "ENG", "name": "Engineering"}}})
		case r.URL.Path == "/wiki/api/v2/pages":
			answer(map[string]any{"results": []any{page("1", "Home", ""), page("2", "Private", "1")}})
		case r.URL.Path == "/wiki/rest/api/content/2/restriction/byOperation/read":
			answer(map[string]any{"restrictions": map[string]any{"user": map[string]any{"results": []any{map[string]any{"accountId": "acc-anna"}}},
				"group": map[string]any{"results": []any{map[string]any{"name": "dev team"}}}}})
		// What was said below the first page, attached to it, and its versions.
		case r.URL.Path == "/wiki/api/v2/pages/1/footer-comments":
			answer(map[string]any{"results": []any{map[string]any{"id": "c1", "version": map[string]any{"createdAt": "2026-10-02T08:00:00.000Z", "authorId": "acc-anna"},
				"body": map[string]any{"storage": map[string]any{"value": "<p>Please add the rota.</p>"}}}}})
		case r.URL.Path == "/wiki/api/v2/pages/1/attachments":
			answer(map[string]any{"results": []any{map[string]any{"id": "att1", "title": "rota.csv", "fileSize": 9, "downloadLink": "/download/attachments/1/rota.csv"}}})
		case r.URL.Path == "/wiki/api/v2/pages/1/versions":
			answer(map[string]any{"results": []any{map[string]any{"number": 1, "createdAt": "2026-10-01T12:00:00.000Z", "authorId": "acc-anna", "message": "First"}}})
		case r.URL.Path == "/wiki/download/attachments/1/rota.csv":
			_, _ = w.Write([]byte("mon,anna\n"))
		case strings.HasPrefix(r.URL.Path, "/wiki/api/v2/pages/"):
			answer(none)
		case strings.HasPrefix(r.URL.Path, "/wiki/rest/api/content/"):
			answer(map[string]any{"restrictions": map[string]any{"user": none, "group": none}})
		case r.URL.Path == "/rest/api/3/field":
			answer([]any{map[string]any{"id": "assignee", "name": "Assignee", "schema": map[string]any{"type": "user"}}})
		case r.URL.Path == "/rest/api/3/project/PLAT":
			answer(map[string]any{"key": "PLAT", "name": "Platform"})
		case r.URL.Path == "/rest/api/3/project/PLAT/statuses":
			answer([]any{map[string]any{"name": "Task", "statuses": []any{
				map[string]any{"name": "Open", "statusCategory": map[string]any{"key": "new"}},
				map[string]any{"name": "Done", "statusCategory": map[string]any{"key": "done"}}}}})
		case r.URL.Path == "/rest/api/3/search/jql":
			answer(map[string]any{"issues": []any{map[string]any{"id": "10001", "key": "PLAT-1", "fields": map[string]any{
				"summary": "Rotate keys", "issuetype": map[string]any{"name": "Task"}, "status": map[string]any{"name": "Open"},
				"assignee": map[string]any{"accountId": "acc-anna"}}}}})
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

// atlassianSetup is a fixture with an Atlassian connector "acme" to the
// fake site and a local account anna.
func atlassianSetup(t *testing.T) (*fixture, site.Connector, string) {
	t.Helper()
	f := setup(t)
	anna, err := f.db.Accounts.CreateUser("Anna", "a long enough password")
	if err != nil {
		t.Fatal(err)
	}
	srv := atlassianSite(t)
	c := site.ConnectorTemplates()[2]
	c.ID, c.Name, c.Enabled = "acme", "Acme", true
	c.Atlassian.Site, c.Atlassian.Spaces, c.Atlassian.Projects = srv.URL, []string{"ENG"}, []string{"PLAT"}
	c.Atlassian.Users = map[string]string{"acc-anna": "anna"}
	c.Atlassian.Groups = map[string]string{"dev team": "@engineering"}
	c.Atlassian.Grants = []string{"@engineering=editor", "anna=space-admin"}
	if c, err = f.db.Site.SetConnector("admin", c); err != nil {
		t.Fatal(err)
	}
	f.r.getenv = allowPrivate(func(k string) string {
		return map[string]string{EmailVar("acme"): "anna@acme.example", TokenVar("acme"): "tok"}[k]
	})
	return f, c, string(anna.ID)
}

func TestAnAtlassianSiteIsImportedByAConnector(t *testing.T) {
	f, _, anna := atlassianSetup(t)
	ctx := context.Background()
	dry, err := f.r.Run(ctx, "acme", true, "admin")
	if err != nil || dry.Datasets != 3 || dry.New != 3 || dry.Entries != 3 {
		t.Fatalf("dry run %+v %v", dry, err)
	}
	f.db.Read(func(s *item.Store) {
		if s.HasSpace("ENG") || s.HasSpace("PLAT") {
			t.Error("the dry run wrote")
		}
	})
	res, err := f.r.Run(ctx, "acme", false, "admin")
	if err != nil || res.New != 3 || res.Changed+res.Unchanged != 0 {
		t.Fatalf("run %+v %v", res, err)
	}
	var pages, issues []item.Item
	f.db.Read(func(s *item.Store) {
		pages, issues = s.Find(item.Query{Space: "ENG"}), s.Find(item.Query{Space: "PLAT"})
		for _, space := range []string{"ENG", "PLAT"} {
			if s.GrantedRole(space, "@engineering") != item.Editor || s.GrantedRole(space, anna) != item.SpaceAdmin {
				t.Errorf("roles in %s not granted", space)
			}
		}
	})
	if len(pages) != 2 || len(issues) != 1 || issues[0].Key != "PLAT-1" || issues[0].Properties["assignee"] != anna {
		t.Fatalf("pages %+v\nissues %+v", pages, issues)
	}
	for _, it := range append(pages, issues...) {
		if it.Managed != "sync:acme" || it.Origin.System != "confluence" && it.Origin.System != "jira" {
			t.Errorf("%s is managed by %q, from %q", it.Key, it.Managed, it.Origin.System)
		}
		if want := []string{anna, "@engineering"}; it.Title == "Private" && !slices.Equal(it.Restriction.Read, want) {
			t.Errorf("the restriction names %v, want %v", it.Restriction.Read, want)
		}
	}
	// What was said below the page and attached to it came along, with
	// the source's history as a file; the person the account is mapped to
	// is named.
	var home item.Item
	f.db.Read(func(s *item.Store) { home, _ = s.FindByOrigin("confluence", pages[0].Origin.Instance, "1") })
	var names []string
	for _, a := range home.Attachments {
		names = append(names, a.Name)
	}
	slices.Sort(names)
	if len(home.Comments) != 1 || !strings.HasSuffix(home.Comments[0].Text, " · 2026-10-02 08:00 UTC · Confluence comment c1\n\nPlease add the rota.") ||
		!slices.Equal(names, []string{"History in Confluence.md", "rota.csv"}) {
		t.Errorf("comments %+v, files %v", home.Comments, names)
	}
	// People may not change what the connector keeps in step.
	if err := f.db.Write(func(s *item.Store) error { return s.As(anna).SetTitle(pages[0].ID, "Mine") }); err == nil {
		t.Error("a managed page was changed")
	}
	again, err := f.r.Run(ctx, "acme", false, "admin")
	if err != nil || again.Unchanged != 3 || again.New+again.Changed != 0 {
		t.Errorf("a second run %+v %v", again, err)
	}

	// The cut-over: the items become people's, and the schedule stops.
	spaces, err := f.r.ReleaseAtlassian("acme", "admin")
	if err != nil || !slices.Equal(spaces, []string{"ENG", "PLAT"}) {
		t.Fatalf("released %v %v", spaces, err)
	}
	if c, _ := f.db.Site.Connector("acme"); c.Enabled {
		t.Error("the schedule runs on after the cut-over")
	}
	if err := f.db.Write(func(s *item.Store) error { return s.As(anna).SetTitle(pages[0].ID, "Mine") }); err != nil {
		t.Errorf("a released page: %v", err)
	}
	if _, err := f.r.ReleaseAtlassian(id, "admin"); !errors.Is(err, ErrNotManaging) {
		t.Errorf("a CKAN connector released: %v", err)
	}
	if _, err := f.r.ReleaseAtlassian("nope", "admin"); !errors.Is(err, ErrUnknown) {
		t.Errorf("no connector: %v", err)
	}
}

func TestAConnectorContinuesTheImportCommand(t *testing.T) {
	f, c, _ := atlassianSetup(t)
	ctx := context.Background()
	// The import command wrote the site before, as "import".
	snap, _, err := migrate.ReadCloud(ctx, c.Atlassian.Site, "anna@acme.example", "tok", nil, c.Atlassian.Spaces, c.Atlassian.Projects)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.db.Write(func(s *item.Store) error {
		_, err := migrate.Run(s, snap, migrate.Derive(snap), migrate.Options{Actor: "import"})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	res, err := f.r.Run(ctx, "acme", false, "admin")
	if err != nil || res.New != 0 || res.Changed != 3 {
		t.Fatalf("the connector took the items over: %+v %v", res, err)
	}
}

func TestAtlassianRunsThatCannotWork(t *testing.T) {
	f, c, _ := atlassianSetup(t)
	ctx := context.Background()
	f.r.getenv = allowPrivate(func(string) string { return "" })
	if _, err := f.r.Run(ctx, "acme", true, "admin"); !errors.Is(err, ErrNoCredential) || !strings.Contains(err.Error(), "OT_CONNECTOR_ACME_EMAIL") {
		t.Errorf("no credential: %v", err)
	}
	if st := f.r.Status("acme"); st.EmailVar != "OT_CONNECTOR_ACME_EMAIL" || st.Email || st.Credential {
		t.Errorf("status %+v", st)
	}
	f.r.getenv = allowPrivate(func(k string) string {
		return map[string]string{EmailVar("acme"): "anna@acme.example", TokenVar("acme"): "wrong"}[k]
	})
	if _, err := f.r.Run(ctx, "acme", true, "admin"); err == nil || !strings.Contains(err.Error(), "401") {
		t.Errorf("a wrong token: %v", err)
	}
	f.r.getenv = allowPrivate(func(k string) string {
		return map[string]string{EmailVar("acme"): "anna@acme.example", TokenVar("acme"): "tok"}[k]
	})
	c.Atlassian.Users = map[string]string{"acc-anna": "nobody"}
	f.db.Site.SetConnector("admin", c)
	if _, err := f.r.Run(ctx, "acme", true, "admin"); err == nil || !strings.Contains(err.Error(), `no local account "nobody"`) {
		t.Errorf("an unknown username: %v", err)
	}
	if err := CheckAccounts(f.db.Accounts, c); err == nil {
		t.Error("an unknown username is not found on saving")
	}
	c.Atlassian.Users, c.Atlassian.Grants = nil, []string{"nobody=viewer"}
	f.db.Site.SetConnector("admin", c)
	if _, err := f.r.Run(ctx, "acme", true, "admin"); err == nil || !strings.Contains(err.Error(), `"nobody" (named in a grant)`) {
		t.Errorf("an unknown username in a grant: %v", err)
	}
	if CheckAccounts(f.db.Accounts, site.Connector{}) != nil {
		t.Error("a connector of another kind")
	}
}

func TestManyProblemsAreCounted(t *testing.T) {
	f, c, _ := atlassianSetup(t)
	var snap migrate.Snapshot
	snap.Instance = "acme.example"
	for i := range problemsShown + 5 {
		snap.Pages = append(snap.Pages, migrate.SrcPage{ID: strings.Repeat("x", i+1), Space: "NOPE", Title: "t"})
	}
	res, err := writeAtlassian(context.Background(), f.db, c, snap, nil, true)
	if err != nil || len(res.Problems) != problemsShown || !strings.HasPrefix(res.Problems[problemsShown-1], "and ") {
		t.Fatalf("%d problems, the last %q: %v", len(res.Problems), res.Problems[len(res.Problems)-1], err)
	}
}

// dataCenterSite answers the requests of the Confluence Data Center reader
// below the context path /wiki, with a personal access token: one space
// with two pages, the second readable only by jdoe and a group, and a file
// on the first, whose download link is relative to the site's base.
func dataCenterSite(t *testing.T) *httptest.Server {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer pat" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		answer := func(v any) { _ = json.NewEncoder(w).Encode(v) }
		user := map[string]any{"type": "known", "username": "jdoe", "userKey": "k1", "displayName": "Jane Doe"}
		page := func(id, title string, ancestors ...string) map[string]any {
			var anc []any
			for _, a := range ancestors {
				anc = append(anc, map[string]any{"id": a, "type": "page"})
			}
			return map[string]any{"id": id, "type": "page", "title": title, "ancestors": anc,
				"version": map[string]any{"number": 1, "by": user, "when": "2026-10-01T12:00:00.000Z"},
				"body":    map[string]any{"storage": map[string]any{"value": "<p>" + title + "</p>"}}}
		}
		none := map[string]any{"results": []any{}, "_links": map[string]any{}}
		switch p := r.URL.Path; {
		case p == "/wiki/rest/api/space/DOCS":
			answer(map[string]any{"key": "DOCS", "name": "Documentation"})
		case p == "/wiki/rest/api/content" && r.URL.Query().Get("start") == "0":
			answer(map[string]any{"results": []any{page("11", "Start")}, "_links": map[string]any{"next": "/rest/api/content?spaceKey=DOCS&type=page&start=1&limit=1"}})
		case p == "/wiki/rest/api/content":
			answer(map[string]any{"results": []any{page("12", "Private", "11")}, "_links": map[string]any{}})
		case p == "/wiki/rest/api/content/12/restriction/byOperation/read":
			answer(map[string]any{"restrictions": map[string]any{"user": map[string]any{"results": []any{user}},
				"group": map[string]any{"results": []any{map[string]any{"name": "writers"}}}}})
		case strings.HasSuffix(p, "/restriction/byOperation/read") || strings.HasSuffix(p, "/restriction/byOperation/update"):
			answer(map[string]any{"restrictions": map[string]any{"user": none, "group": none}})
		case p == "/wiki/rest/api/content/11/child/attachment":
			answer(map[string]any{"results": []any{map[string]any{"id": "att9", "title": "plan.txt", "extensions": map[string]any{"fileSize": 5},
				"_links": map[string]any{"download": "/download/attachments/11/plan.txt?version=1"}}}})
		case p == "/wiki/download/attachments/11/plan.txt":
			_, _ = w.Write([]byte("plan\n"))
		case strings.HasPrefix(p, "/wiki/rest/api/content/"):
			answer(none)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

// A connector to a Data Center site is checked when it is saved and reads
// the site with its token alone (ADR-0128): one connector per space.
func TestADataCenterSpaceIsImportedByAConnector(t *testing.T) {
	f := setup(t)
	anna, err := f.db.Accounts.CreateUser("Anna", "a long enough password")
	if err != nil {
		t.Fatal(err)
	}
	srv := dataCenterSite(t)
	c := site.ConnectorTemplates()[2]
	c.ID, c.Name, c.Enabled = "docs", "Docs", true
	c.Atlassian.Edition, c.Atlassian.Site, c.Atlassian.Spaces = "datacenter", srv.URL+"/wiki", []string{"DOCS"}
	c.Atlassian.Users = map[string]string{"jdoe": "anna"}
	c.Atlassian.Groups = map[string]string{"writers": "@writers"}
	c.Atlassian.Grants = []string{"@writers=editor"}
	bad := c
	bad.Atlassian = &site.Atlassian{Edition: "datacenter", Site: srv.URL + "/wiki", Spaces: []string{"DOCS"}, Projects: []string{"PLAT"}}
	if _, err := f.db.Site.SetConnector("admin", bad); !errors.Is(err, site.ErrInvalid) {
		t.Fatalf("projects of a Data Center site: %v", err)
	}
	if err := CheckAccounts(f.db.Accounts, c); err != nil {
		t.Fatal(err)
	}
	if c, err = f.db.Site.SetConnector("admin", c); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	f.r.getenv = allowPrivate(func(string) string { return "" })
	if _, err := f.r.Run(ctx, "docs", true, "admin"); !errors.Is(err, ErrNoCredential) || !strings.Contains(err.Error(), "OT_CONNECTOR_DOCS_TOKEN") || strings.Contains(err.Error(), "EMAIL") {
		t.Errorf("no credential: %v", err)
	}
	if st := f.r.Status("docs"); st.EmailVar != "" || st.CredentialVar != "OT_CONNECTOR_DOCS_TOKEN" || st.Credential {
		t.Errorf("status %+v", st)
	}
	f.r.getenv = allowPrivate(func(k string) string { return map[string]string{TokenVar("docs"): "pat"}[k] })
	if st := f.r.Status("docs"); !st.Credential {
		t.Errorf("status %+v", st)
	}
	dry, err := f.r.Run(ctx, "docs", true, "admin")
	if err != nil || dry.Datasets != 2 || dry.New != 2 {
		t.Fatalf("dry run %+v %v", dry, err)
	}
	res, err := f.r.Run(ctx, "docs", false, "admin")
	if err != nil || res.New != 2 {
		t.Fatalf("run %+v %v", res, err)
	}
	var pages []item.Item
	f.db.Read(func(s *item.Store) {
		pages = s.Find(item.Query{Space: "DOCS"})
		if s.GrantedRole("DOCS", "@writers") != item.Editor {
			t.Error("the role is not granted")
		}
	})
	if len(pages) != 2 {
		t.Fatalf("pages %+v", pages)
	}
	for _, it := range pages {
		if it.Managed != "sync:docs" || it.Origin.System != "confluence" {
			t.Errorf("%s is managed by %q, from %q", it.Key, it.Managed, it.Origin.System)
		}
		if want := []string{string(anna.ID), "@writers"}; it.Title == "Private" && !slices.Equal(it.Restriction.Read, want) {
			t.Errorf("the restriction names %v, want %v", it.Restriction.Read, want)
		}
		if it.Title == "Start" && (len(it.Attachments) != 1 || it.Attachments[0].Name != "plan.txt") {
			t.Errorf("the file below the context path: %+v", it.Attachments)
		}
	}
	again, err := f.r.Run(ctx, "docs", false, "admin")
	if err != nil || again.Unchanged != 2 || again.New+again.Changed != 0 {
		t.Errorf("a second run %+v %v", again, err)
	}
	if spaces, err := f.r.ReleaseAtlassian("docs", "admin"); err != nil || !slices.Equal(spaces, []string{"DOCS"}) {
		t.Errorf("released %v %v", spaces, err)
	}
}
