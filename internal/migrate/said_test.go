package migrate

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/dbuchs7/orbithek/internal/item"
	"github.com/dbuchs7/orbithek/internal/storage"
)

// These tests read comments, attachments and history from stand-ins that
// answer as the documentation of the Atlassian Cloud APIs describes them
// (ADR-0280). They have not
// been run against a real site.

func openDB(t *testing.T) *storage.DB {
	t.Helper()
	db, _, err := storage.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

// fileOf reads a live file of an item by name: its record and content.
func fileOf(t *testing.T, db *storage.DB, id item.ID, name string) (item.Attachment, string, int) {
	t.Helper()
	var it item.Item
	db.Read(func(s *item.Store) { it, _ = s.Get(id) })
	var got item.Attachment
	n := 0
	for _, a := range it.Attachments {
		if !a.Deleted && a.Name == name {
			got = a
			n++
		}
	}
	if n == 0 {
		return got, "", 0
	}
	f, err := db.OpenAttachment(id, got.ID)
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	defer f.Close()
	data, _ := io.ReadAll(f)
	return got, string(data), n
}

func importAll(t *testing.T, db *storage.DB, snap Snapshot, fetch Fetcher, dry bool) (Report, FileReport) {
	t.Helper()
	m := Derive(snap)
	opt := Options{Actor: "import", DryRun: dry}
	var rep Report
	var err error
	if dry {
		db.Read(func(s *item.Store) { rep, err = Run(s, snap, m, opt) })
	} else {
		err = db.Write(func(s *item.Store) error {
			rep, err = Run(s, snap, m, opt)
			return err
		})
	}
	if err != nil {
		t.Fatal(err)
	}
	return rep, StoreFiles(context.Background(), db, snap, m, fetch, opt, 1<<20)
}

func TestJiraCommentsFilesAndHistoryAreImported(t *testing.T) {
	f, j := newFakeJira(t)
	adf := func(text string) map[string]any {
		return map[string]any{"type": "doc", "version": 1, "content": []any{map[string]any{"type": "paragraph",
			"content": []any{map[string]any{"type": "text", "text": text}}}}}
	}
	comment := func(id, who, when, text string) map[string]any {
		return map[string]any{"id": id, "author": map[string]any{"accountId": "acc-" + strings.ToLower(who), "displayName": who}, "created": when, "body": adf(text)}
	}
	fields := f.issues[0]["fields"].(map[string]any)
	// The issue carries the first comment of two; the second is on the next page.
	fields["comment"] = map[string]any{"comments": []any{comment("9001", "Anna", "2026-09-30T09:00:00.000+0200", "Seen on staging too")}, "total": 2}
	fields["attachment"] = []any{
		map[string]any{"id": "501", "filename": "trace.log", "size": 11, "content": j.Site + "/rest/api/3/attachment/content/501"},
		map[string]any{"id": "502", "filename": "huge.bin", "size": 5 << 20, "content": j.Site + "/rest/api/3/attachment/content/502"},
		map[string]any{"id": "503", "filename": "elsewhere.txt", "size": 4, "content": "https://files.example/503"},
	}
	f.issues[0]["changelog"] = map[string]any{"total": 1, "histories": []any{map[string]any{
		"author": map[string]any{"accountId": "acc-ben", "displayName": "Ben"}, "created": "2026-09-30T10:30:00.000+0200",
		"items": []any{map[string]any{"field": "status", "fromString": "Triage", "toString": "Open"}, map[string]any{"field": "assignee", "fromString": "", "toString": "Anna"}}}}}
	content, fetched := "stack trace", 0
	f.extra = func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/rest/api/3/issue/10001/comment" && r.URL.Query().Get("startAt") == "1":
			fmt.Fprint(w, `{"comments":[{"id":"9002","author":{"accountId":"acc-ben","displayName":"Ben"},"created":"2026-09-30T11:00:00.000+0200","body":{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"Fixed in the next build"}]}]}}]}`)
		case r.URL.Path == "/rest/api/3/attachment/content/501":
			fetched++
			fmt.Fprint(w, content)
		default:
			http.NotFound(w, r)
		}
	}
	snap, _, err := j.Read(context.Background(), []string{"PLAT"})
	if err != nil {
		t.Fatal(err)
	}
	is := snap.Issues[0]
	if len(is.Comments) != 2 || is.Comments[1].Body != "Fixed in the next build" || is.Comments[0].AuthorName != "Anna" || is.Comments[0].Created.Format("15:04") != "07:00" {
		t.Fatalf("comments read: %+v", is.Comments)
	}
	if len(is.Attachments) != 3 || len(is.History) != 2 || is.History[0].What != "status: Triage → Open" || is.History[1].What != "assignee: (empty) → Anna" {
		t.Fatalf("files %+v, history %+v", is.Attachments, is.History)
	}
	fetch, err := CloudFetcher(j.Site, j.Email, j.Token, j.Client)
	if err != nil {
		t.Fatal(err)
	}

	db := openDB(t)
	// A dry run stores nothing and says what a run would.
	if _, files := importAll(t, db, snap, fetch, true); files.Stored != 4 || fetched != 0 {
		t.Fatalf("dry run: %+v, %d fetched", files, fetched)
	}
	_, files := importAll(t, db, snap, fetch, false)
	if files.Stored != 2 || fetched != 1 || len(files.Problems) != 2 {
		t.Fatalf("first run: %+v, %d fetched", files, fetched)
	}
	if p := fmt.Sprint(files.Problems); !strings.Contains(p, "huge.bin") || !strings.Contains(p, "more than the") || !strings.Contains(p, "elsewhere.txt") || !strings.Contains(p, "not on the site") {
		t.Errorf("problems: %v", p)
	}
	var it item.Item
	db.Read(func(s *item.Store) { it, _ = s.FindByOrigin("jira", snap.Instance, "10001") })
	if len(it.Comments) != 2 || it.Comments[0].Author != "import" ||
		it.Comments[0].Text != "Anna · 2026-09-30 07:00 UTC · Jira comment 9001\n\nSeen on staging too" || !strings.HasPrefix(it.Comments[1].Text, "Ben · 2026-09-30 09:00 UTC · Jira comment 9002\n\n") {
		t.Fatalf("comments written: %+v", it.Comments)
	}
	if _, text, n := fileOf(t, db, it.ID, "trace.log"); n != 1 || text != "stack trace" {
		t.Errorf("trace.log: %d, %q", n, text)
	}
	_, history, _ := fileOf(t, db, it.ID, "History in Jira.md")
	if !strings.Contains(history, "# History in Jira: PLAT-1 Login fails") || !strings.Contains(history, "- 2026-09-30 08:30 · Ben · status: Triage → Open\n") {
		t.Errorf("history: %q", history)
	}

	// A second run brings nothing again: no comment twice, no file fetched.
	rep, files := importAll(t, db, snap, fetch, false)
	db.Read(func(s *item.Store) { it, _ = s.FindByOrigin("jira", snap.Instance, "10001") })
	if rep.Updated != 0 || files.Stored != 0 || files.Unchanged != 2 || fetched != 1 || len(it.Comments) != 2 || len(it.Attachments) != 2 {
		t.Fatalf("second run: %+v, %+v, %d fetched, %d comments, %d files", rep, files, fetched, len(it.Comments), len(it.Attachments))
	}

	// A comment edited in the source is edited here; a file of another
	// size and a longer history become new versions.
	snap.Issues[0].Comments[0].Body = "Seen on staging and production"
	snap.Issues[0].Attachments[0].Size = 12
	content = "stack trace!"
	snap.Issues[0].History = append(snap.Issues[0].History, SrcChange{At: is.History[1].At.Add(3600e9), AuthorName: "Ben", What: "status: Open → Done"})
	rep, files = importAll(t, db, snap, fetch, false)
	db.Read(func(s *item.Store) { it, _ = s.FindByOrigin("jira", snap.Instance, "10001") })
	if rep.Updated != 1 || files.Stored != 2 || len(it.Comments) != 2 || !strings.HasSuffix(it.Comments[0].Text, "staging and production") {
		t.Fatalf("after changes: %+v, %+v, %+v", rep, files, it.Comments)
	}
	if a, text, n := fileOf(t, db, it.ID, "trace.log"); n != 2 || text != "stack trace!" || a.Source == nil || a.Source.Item != it.ID {
		t.Errorf("the new version of trace.log: %d, %q, %+v", n, text, a.Source)
	}
	if _, history, _ := fileOf(t, db, it.ID, "History in Jira.md"); !strings.Contains(history, "status: Open → Done") {
		t.Errorf("history after a change: %q", history)
	}
}

func TestConfluenceCommentsFilesAndVersionsAreImported(t *testing.T) {
	f, c := newFakeConfluence(t)
	version := func(n int, when, who, msg string) map[string]any {
		return map[string]any{"number": n, "createdAt": when, "authorId": who, "message": msg}
	}
	f.lists = map[string][]map[string]any{
		"100/footer-comments": {{"id": "c1", "version": version(1, "2026-10-02T08:00:00.000Z", "acc-anna", ""),
			"body": map[string]any{"storage": map[string]any{"value": "<p>Please add the on-call rota.</p><p>Thanks</p>"}}}},
		"100/attachments": {
			{"id": "att1", "title": "rota.csv", "fileSize": 9, "downloadLink": "/download/attachments/100/rota.csv?version=1"},
			{"id": "att2", "title": "lost.png", "fileSize": 3},
		},
		"100/versions": {version(3, "2026-10-01T12:00:00.000Z", "acc-ben", "Rota added"), version(2, "2026-09-20T09:00:00.000Z", "acc-anna", "")},
	}
	f.files = map[string]string{"/wiki/download/attachments/100/rota.csv": "mon,anna\n"}
	snap, problems, err := c.Read(context.Background(), []string{"ENG"})
	if err != nil {
		t.Fatal(err)
	}
	home := snap.Pages[0]
	if len(home.Comments) != 1 || home.Comments[0].Body != "Please add the on-call rota.\n\nThanks" || home.Comments[0].Author != "acc-anna" {
		t.Fatalf("comments read: %+v", home.Comments)
	}
	if len(home.Attachments) != 1 || home.Attachments[0].URL != "/wiki/download/attachments/100/rota.csv?version=1" ||
		len(home.History) != 2 || home.History[0].What != "version 2" || home.History[1].What != "version 3: Rota added" {
		t.Fatalf("files %+v, history %+v", home.Attachments, home.History)
	}
	if p := fmt.Sprint(problems); !strings.Contains(p, `attachment "lost.png" has no address`) {
		t.Errorf("problems: %v", p)
	}
	fetch, err := CloudFetcher(c.Site, c.Email, c.Token, c.Client)
	if err != nil {
		t.Fatal(err)
	}
	db := openDB(t)
	_, files := importAll(t, db, snap, fetch, false)
	if files.Stored != 2 || len(files.Problems) != 0 {
		t.Fatalf("files: %+v", files)
	}
	var it item.Item
	db.Read(func(s *item.Store) { it, _ = s.FindByOrigin("confluence", snap.Instance, "100") })
	if len(it.Comments) != 1 || !strings.HasPrefix(it.Comments[0].Text, "acc-anna · 2026-10-02 08:00 UTC · Confluence comment c1\n\nPlease add") {
		t.Fatalf("comments written: %+v", it.Comments)
	}
	if _, text, _ := fileOf(t, db, it.ID, "rota.csv"); text != "mon,anna\n" {
		t.Errorf("rota.csv: %q", text)
	}
	if _, history, _ := fileOf(t, db, it.ID, "History in Confluence.md"); !strings.Contains(history, "- 2026-10-01 12:00 · acc-ben · version 3: Rota added\n") {
		t.Errorf("history: %q", history)
	}
	if _, files := importAll(t, db, snap, fetch, false); files.Stored != 0 || files.Unchanged != 2 {
		t.Fatalf("second run: %+v", files)
	}

	// A site that does not answer a list is told once, and the import goes on.
	f.refuse = map[string]bool{"footer-comments": true}
	snap, problems, err = c.Read(context.Background(), []string{"ENG"})
	n := 0
	for _, p := range problems {
		if strings.Contains(p.Message, "does not answer the comments of pages (status 404)") {
			n++
		}
	}
	if err != nil || n != 1 || len(snap.Pages) != 5 || len(snap.Pages[0].Comments) != 0 || len(snap.Pages[0].Attachments) != 1 {
		t.Fatalf("a refused list: %v, told %d times, %d pages", err, n, len(snap.Pages))
	}
}

func TestTheFetcherAsksOnlyTheSite(t *testing.T) {
	fetch, err := CloudFetcher("https://acme.atlassian.net", "a@b.example", "token", nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, u := range []string{"https://evil.example/x", "//evil.example/x", "http://acme.atlassian.net/x", ""} {
		if _, err := fetch(context.Background(), SrcAttachment{URL: u}); err == nil {
			t.Errorf("%q is fetched", u)
		}
	}
	if _, err := CloudFetcher("not a site", "", "", nil); err == nil {
		t.Error("a bad site address")
	}
}

// A comment the source shows to a role, a group or the agents of a service
// project only is not imported: here everyone who reads the item would
// read it.
func TestARestrictedJiraCommentIsNotImported(t *testing.T) {
	f, j := newFakeJira(t)
	body := map[string]any{"type": "doc", "version": 1, "content": []any{map[string]any{"type": "paragraph",
		"content": []any{map[string]any{"type": "text", "text": "INTERNAL"}}}}}
	comment := func(id string, more map[string]any) map[string]any {
		c := map[string]any{"id": id, "author": map[string]any{"accountId": "acc-ben", "displayName": "Ben"}, "created": "2026-09-30T09:00:00.000+0200", "body": body}
		for k, v := range more {
			c[k] = v
		}
		return c
	}
	fields := f.issues[0]["fields"].(map[string]any)
	fields["comment"] = map[string]any{"total": 5, "comments": []any{
		comment("9001", nil),
		comment("9002", map[string]any{"visibility": map[string]any{"type": "role", "value": "Administrators"}}),
		comment("9003", map[string]any{"jsdPublic": false}),
		comment("9004", map[string]any{"jsdPublic": true}),
		comment("9005", map[string]any{"visibility": map[string]any{"type": "group"}}),
	}}
	snap, problems, err := j.Read(context.Background(), []string{"PLAT"})
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, c := range snap.Issues[0].Comments {
		ids = append(ids, c.ID)
	}
	if strings.Join(ids, ",") != "9001,9004" {
		t.Fatalf("comments imported: %v, want the two everyone reads", ids)
	}
	told := ""
	for _, p := range problems {
		told += p.Source + ": " + p.Message + "\n"
	}
	for _, want := range []string{`comment 9002 is restricted to the role "Administrators"`, "comment 9003 is an internal note", "comment 9005 is restricted"} {
		if !strings.Contains(told, want) {
			t.Errorf("the report does not say %q:\n%s", want, told)
		}
	}
}

// An issue under a security level of the source is read there by some of
// the project's readers only. The import leaves it out and says so; an
// issue that points at it is imported without the link.
func TestAnIssueUnderASecurityLevelIsNotImported(t *testing.T) {
	f, j := newFakeJira(t)
	// PLAT-2 is the one PLAT-1 blocks; PLAT-3 a sub-task of PLAT-1.
	f.issues[1]["fields"].(map[string]any)["security"] = map[string]any{"id": "10100", "name": "Staff only"}
	f.issues[1]["fields"].(map[string]any)["comment"] = map[string]any{"total": 1, "comments": []any{map[string]any{"id": "9100",
		"author": map[string]any{"accountId": "acc-ben", "displayName": "Ben"}, "created": "2026-09-30T09:00:00.000+0200",
		"body": map[string]any{"type": "doc", "version": 1, "content": []any{map[string]any{"type": "paragraph",
			"content": []any{map[string]any{"type": "text", "text": "SECRET"}}}}}}}}
	f.issues[2]["fields"].(map[string]any)["security"] = map[string]any{"id": "10101"}
	snap, problems, err := j.Read(context.Background(), []string{"PLAT"})
	if err != nil {
		t.Fatal(err)
	}
	var keys []string
	for _, is := range snap.Issues {
		keys = append(keys, is.Key)
		if strings.Contains(is.Raw, "SECRET") || strings.Contains(is.Raw, "Session expires") {
			t.Errorf("%s carries the issue left out", is.Key)
		}
	}
	if strings.Join(keys, ",") != "PLAT-1,PLAT-4" {
		t.Fatalf("issues read: %v, want those under no security level", keys)
	}
	told := ""
	for _, p := range problems {
		told += p.Source + ": " + p.Message + "\n"
	}
	for _, want := range []string{`jira PLAT-2: it is under the security level "Staff only"`, `jira PLAT-3: it is under the security level "10101"`} {
		if !strings.Contains(told, want) {
			t.Errorf("the report does not say %q:\n%s", want, told)
		}
	}
	// The run writes what was read, and nothing of the issues left out.
	db := openDB(t)
	importAll(t, db, snap, nil, false)
	db.Read(func(s *item.Store) {
		if _, ok := s.FindByOrigin("jira", snap.Instance, "10001"); !ok {
			t.Error("PLAT-1 was not imported")
		}
		for _, id := range []string{"10002", "10003"} {
			if it, ok := s.FindByOrigin("jira", snap.Instance, id); ok {
				t.Errorf("%s %q was imported", it.Key, it.Title)
			}
		}
	})
}

// A comment is the source's when the import wrote it. One a person wrote
// with a first line that looks like the import's is theirs, and a run
// leaves it alone.
func TestACommentSomeoneWroteIsNotTakenForTheSources(t *testing.T) {
	f, j := newFakeJira(t)
	body := func(text string) map[string]any {
		return map[string]any{"type": "doc", "version": 1, "content": []any{map[string]any{"type": "paragraph",
			"content": []any{map[string]any{"type": "text", "text": text}}}}}
	}
	comment := func(id, text string) map[string]any {
		return map[string]any{"id": id, "author": map[string]any{"accountId": "acc-ben", "displayName": "Ben"}, "created": "2026-09-30T09:00:00.000+0200", "body": body(text)}
	}
	fields := f.issues[0]["fields"].(map[string]any)
	fields["comment"] = map[string]any{"total": 1, "comments": []any{comment("9001", "First")}}
	snap, _, err := j.Read(context.Background(), []string{"PLAT"})
	if err != nil {
		t.Fatal(err)
	}
	db := openDB(t)
	importAll(t, db, snap, nil, false)
	var id item.ID
	db.Read(func(s *item.Store) {
		it, _ := s.FindByOrigin("jira", snap.Instance, "10001")
		id = it.ID
	})
	const theirs = "note to self · Jira comment 9002\n\nmine"
	if err := db.Write(func(s *item.Store) error { _, err := s.AddComment("mallory", id, theirs); return err }); err != nil {
		t.Fatal(err)
	}
	// The source gains the comment whose number the person guessed.
	fields["comment"] = map[string]any{"total": 2, "comments": []any{comment("9001", "First"), comment("9002", "From the source")}}
	snap, _, err = j.Read(context.Background(), []string{"PLAT"})
	if err != nil {
		t.Fatal(err)
	}
	importAll(t, db, snap, nil, false)
	db.Read(func(s *item.Store) {
		it, _ := s.Get(id)
		var texts []string
		for _, c := range it.Comments {
			texts = append(texts, c.Author+": "+c.Text)
		}
		all := strings.Join(texts, "\n---\n")
		if len(it.Comments) != 3 || !strings.Contains(all, "mallory: "+theirs) || !strings.Contains(all, "import: Ben · 2026-09-30 07:00 UTC · Jira comment 9002\n\nFrom the source") {
			t.Errorf("comments after the second run:\n%s", all)
		}
	})
}

// The history tells the values of the fields that say where an issue
// stood, and of any other field only that it changed.
func TestTheHistoryKeepsNoTextOfOtherFields(t *testing.T) {
	f, j := newFakeJira(t)
	f.issues[0]["changelog"] = map[string]any{"total": 1, "histories": []any{map[string]any{
		"author": map[string]any{"accountId": "acc-ben", "displayName": "Ben"}, "created": "2026-09-30T10:30:00.000+0200",
		"items": []any{
			map[string]any{"field": "Status", "fromString": "Triage", "toString": "Open"},
			map[string]any{"field": "description", "fromString": "the password is hunter2", "toString": "Steps to reproduce"},
			map[string]any{"field": "Customer contract", "fromString": "", "toString": "ACME, 4 million"},
		}}}}
	snap, _, err := j.Read(context.Background(), []string{"PLAT"})
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, h := range snap.Issues[0].History {
		got = append(got, h.What)
	}
	if want := "Status: Triage → Open|description: changed|Customer contract: changed"; strings.Join(got, "|") != want {
		t.Errorf("history %q, want %q", strings.Join(got, "|"), want)
	}
}
