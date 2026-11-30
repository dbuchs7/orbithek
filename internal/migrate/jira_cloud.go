package migrate

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"sort"
	"strings"
	"time"
)

// JiraCloud reads projects and their issues from a Jira Cloud site through
// its REST API v3 (ADR-0023) and produces the Jira part of a Snapshot.
//
// Issue types are read with their statuses and the transitions of their
// workflows. Where a workflow cannot be read, the type may move from any of
// its states to any other, and the report says so. A type's fields are the fields its issues hold a value
// for, and an option field's values are the values its issues use.
type JiraCloud struct {
	// Site is the site's address, e.g. https://example.atlassian.net.
	Site string
	// Email and Token are an Atlassian account's e-mail address and API
	// token; the token is sent only to Site.
	Email, Token string
	// Client sends the requests; nil means http.DefaultClient.
	Client *http.Client
}

// issueLimit is the page size of the issue search; the API caps it.
const issueLimit = 100

// jiraSystemFields are the system fields imported as properties. The others
// are the issue's structure (summary, status, parent, links …), handled on
// their own, or bookkeeping of the source (votes, watchers, last viewed …).
var jiraSystemFields = map[string]bool{
	"assignee": true, "reporter": true, "creator": true, "created": true, "updated": true,
	"duedate": true, "priority": true, "resolution": true, "resolutiondate": true,
	"environment": true, "labels": true, "components": true, "fixVersions": true,
}

// Read reads the given projects, by key.
func (j JiraCloud) Read(ctx context.Context, projectKeys []string) (Snapshot, []Problem, error) {
	base, err := siteURL("jira cloud", j.Site)
	if err != nil {
		return Snapshot{}, nil, err
	}
	snap := Snapshot{Instance: base.Host}
	if len(projectKeys) == 0 {
		return snap, nil, errors.New("jira cloud: name at least one project")
	}
	r := &jiraReader{
		cloudReader: cloudReader{site: cloudSite{label: "jira cloud", base: base, email: j.Email, token: j.Token, client: j.Client}},
		types:       map[string]*jiraType{}, users: map[string]bool{},
	}
	if err := r.readFields(ctx); err != nil {
		return snap, nil, err
	}
	for _, key := range projectKeys {
		var p struct{ ID, Key, Name string }
		err := r.get(ctx, "/rest/api/3/project/"+url.PathEscape(key), &p)
		var status statusError
		if errors.As(err, &status) && status.code == http.StatusNotFound {
			return snap, r.problems, fmt.Errorf("jira cloud: project %s not found, or not readable with this token", key)
		}
		if err != nil {
			return snap, r.problems, err
		}
		snap.Projects = append(snap.Projects, SrcSpace{Key: p.Key, Name: p.Name})
		typeIDs, err := r.readStatuses(ctx, p.Key)
		if err != nil {
			return snap, r.problems, err
		}
		for _, name := range sortedKeys(typeIDs) {
			if err := r.readWorkflow(ctx, p.ID, typeIDs[name], name); err != nil {
				return snap, r.problems, err
			}
		}
		issues, err := r.readIssues(ctx, p.Key)
		if err != nil {
			return snap, r.problems, err
		}
		snap.Issues = append(snap.Issues, issues...)
	}
	r.detachForeignParents(snap.Issues)
	snap.IssueTypes = r.issueTypes()
	for id := range r.users {
		snap.Users = append(snap.Users, SrcUser{ID: id})
	}
	sort.Slice(snap.Users, func(a, b int) bool { return snap.Users[a].ID < snap.Users[b].ID })
	return snap, r.problems, nil
}

type jiraReader struct {
	cloudReader
	fields map[string]jiraField
	types  map[string]*jiraType
	order  []string // type names in the order they were met
	users  map[string]bool
}

type jiraField struct {
	ID, Name string
	Schema   struct{ Type, Items, Custom string }
}

// jiraType collects an issue type across projects.
type jiraType struct {
	statuses    []string
	initial     string
	fields      map[string]*SrcField
	transitions []SrcTransition // nil: no workflow was read
}

func (r *jiraReader) readFields(ctx context.Context) error {
	var fields []jiraField
	if err := r.get(ctx, "/rest/api/3/field", &fields); err != nil {
		return err
	}
	r.fields = map[string]jiraField{}
	for _, f := range fields {
		r.fields[f.ID] = f
	}
	return nil
}

func (r *jiraReader) typ(name string) *jiraType {
	t, ok := r.types[name]
	if !ok {
		t = &jiraType{fields: map[string]*SrcField{}}
		r.types[name] = t
		r.order = append(r.order, name)
	}
	return t
}

// readStatuses reads the statuses of a project's issue types and returns
// the types' IDs by name. A type's initial state is its first status of the
// category "new" (To Do), unless its workflow names one.
func (r *jiraReader) readStatuses(ctx context.Context, project string) (map[string]string, error) {
	var types []struct {
		ID       string `json:"id"`
		Name     string `json:"name"`
		Statuses []struct {
			Name     string `json:"name"`
			Category struct {
				Key string `json:"key"`
			} `json:"statusCategory"`
		} `json:"statuses"`
	}
	if err := r.get(ctx, "/rest/api/3/project/"+url.PathEscape(project)+"/statuses", &types); err != nil {
		return nil, err
	}
	ids := map[string]string{}
	for _, it := range types {
		ids[it.Name] = it.ID
		t := r.typ(it.Name)
		for _, st := range it.Statuses {
			if !slices.Contains(t.statuses, st.Name) {
				t.statuses = append(t.statuses, st.Name)
			}
			if t.initial == "" && st.Category.Key == "new" {
				t.initial = st.Name
			}
		}
	}
	return ids, nil
}

// jiraWorkflows is the answer of the workflow read API.
type jiraWorkflows struct {
	Statuses []struct {
		ID              string `json:"id"`
		Name            string `json:"name"`
		StatusReference string `json:"statusReference"`
	} `json:"statuses"`
	Workflows []struct {
		Name        string `json:"name"`
		Transitions []struct {
			Name string `json:"name"`
			Type string `json:"type"` // INITIAL, GLOBAL or DIRECTED
			From []struct {
				StatusReference string `json:"statusReference"`
			} `json:"from"`
			Links []struct {
				FromStatusReference string `json:"fromStatusReference"`
			} `json:"links"`
			ToStatusReference string `json:"toStatusReference"`
			To                *struct {
				StatusReference string `json:"statusReference"`
			} `json:"to"`
		} `json:"transitions"`
	} `json:"workflows"`
}

// readWorkflow reads the transitions of the workflow an issue type uses in a
// project. A workflow that cannot be read leaves the type without
// transitions, which issueTypes reports; it does not stop the import.
func (r *jiraReader) readWorkflow(ctx context.Context, projectID, typeID, typeName string) error {
	ref := "jira type " + typeName
	body := map[string]any{"projectAndIssueTypes": []map[string]string{{"projectId": projectID, "issueTypeId": typeID}}}
	var res jiraWorkflows
	err := r.site.do(ctx, http.MethodPost, "/rest/api/3/workflows", body, &res)
	var status statusError
	switch {
	case errors.As(err, &status) && status.code != http.StatusTooManyRequests:
		r.problem(ref, "its workflow could not be read (%v)", err)
		return nil
	case err != nil:
		return err
	case len(res.Workflows) != 1:
		r.problem(ref, "%d workflows were found for it in project %s, expected one", len(res.Workflows), projectID)
		return nil
	}
	names := map[string]string{} // status reference or ID -> name
	for _, st := range res.Statuses {
		names[st.ID] = st.Name
		if st.StatusReference != "" {
			names[st.StatusReference] = st.Name
		}
	}
	t := r.typ(typeName)
	known := func(ref string) (string, bool) {
		n, ok := names[ref]
		return n, ok && slices.Contains(t.statuses, n)
	}
	var trs []SrcTransition
	initial := ""
	for _, tr := range res.Workflows[0].Transitions {
		toRef := tr.ToStatusReference
		if toRef == "" && tr.To != nil {
			toRef = tr.To.StatusReference
		}
		to, ok := known(toRef)
		if !ok {
			r.problem(ref, "transition %q goes to a status the project does not list; it is not imported", tr.Name)
			continue
		}
		var from []string
		switch tr.Type {
		case "INITIAL":
			initial = to
			continue
		case "GLOBAL":
			for _, s := range t.statuses {
				if s != to {
					from = append(from, s)
				}
			}
		default:
			refs := []string{}
			for _, f := range tr.From {
				refs = append(refs, f.StatusReference)
			}
			for _, l := range tr.Links {
				refs = append(refs, l.FromStatusReference)
			}
			for _, fr := range refs {
				if n, ok := known(fr); ok && !slices.Contains(from, n) {
					from = append(from, n)
				}
			}
		}
		if len(from) > 0 {
			trs = append(trs, SrcTransition{Name: tr.Name, From: from, To: to})
		}
	}
	if initial != "" {
		t.initial = initial
	}
	t.transitions = mergeTransitions(t.transitions, trs)
	if t.transitions == nil {
		t.transitions = []SrcTransition{} // read, but without a way out of any state
	}
	return nil
}

// mergeTransitions adds transitions to a type's, keeping names unique as
// the target requires: a transition with the name and target of one already
// there widens its starting states; one with the name of another target is
// named after its target, too.
func mergeTransitions(have, add []SrcTransition) []SrcTransition {
	for _, tr := range add {
		i := slices.IndexFunc(have, func(h SrcTransition) bool { return sanitize(h.Name, "-") == sanitize(tr.Name, "-") })
		switch {
		case i < 0:
			have = append(have, tr)
		case have[i].To == tr.To:
			for _, f := range tr.From {
				if !slices.Contains(have[i].From, f) {
					have[i].From = append(have[i].From, f)
				}
			}
		default:
			tr.Name += " (to " + tr.To + ")"
			have = mergeTransitions(have, []SrcTransition{tr})
		}
	}
	return have
}

func (r *jiraReader) readIssues(ctx context.Context, project string) ([]SrcIssue, error) {
	var out []SrcIssue
	req := struct {
		JQL           string   `json:"jql"`
		Fields        []string `json:"fields"`
		Expand        string   `json:"expand,omitempty"`
		MaxResults    int      `json:"maxResults"`
		NextPageToken string   `json:"nextPageToken,omitempty"`
	}{JQL: fmt.Sprintf("project = %q ORDER BY created ASC", project), Fields: []string{"*all"}, Expand: "changelog", MaxResults: issueLimit}
	for {
		var page struct {
			Issues        []json.RawMessage `json:"issues"`
			NextPageToken string            `json:"nextPageToken"`
		}
		if err := r.site.do(ctx, http.MethodPost, "/rest/api/3/search/jql", req, &page); err != nil {
			return out, err
		}
		for _, raw := range page.Issues {
			if key, level := securityLevel(raw); level != "" {
				r.problem("jira "+key, "it is under the security level %q in the source, which says who reads it there; it is not imported", level)
				continue
			}
			is, err := r.issue(project, raw)
			if err != nil {
				return out, err
			}
			if err := r.said(ctx, &is, raw); err != nil {
				return out, err
			}
			out = append(out, is)
		}
		if page.NextPageToken == "" || len(page.Issues) == 0 {
			return out, nil
		}
		req.NextPageToken = page.NextPageToken
	}
}

// securityLevel is the security level an issue is under in the source, with
// the issue's key, or empty. A level says who of a project's readers reads
// the issue; the import cannot tell who that is here, and an item it wrote
// would be read by everyone who reads its space, so such an issue is left
// out (ADR-0280).
func securityLevel(raw json.RawMessage) (key, level string) {
	var is struct {
		Key    string `json:"key"`
		Fields struct {
			Security *struct {
				ID   string `json:"id"`
				Name string `json:"name"`
			} `json:"security"`
		} `json:"fields"`
	}
	if json.Unmarshal(raw, &is) != nil || is.Fields.Security == nil {
		return is.Key, ""
	}
	if is.Fields.Security.Name != "" {
		return is.Key, is.Fields.Security.Name
	}
	if is.Fields.Security.ID != "" {
		return is.Key, is.Fields.Security.ID
	}
	return is.Key, "unnamed"
}

func (r *jiraReader) issue(project string, raw json.RawMessage) (SrcIssue, error) {
	var is struct {
		ID     string                     `json:"id"`
		Key    string                     `json:"key"`
		Fields map[string]json.RawMessage `json:"fields"`
	}
	if err := json.Unmarshal(raw, &is); err != nil {
		return SrcIssue{}, fmt.Errorf("jira cloud: reading an issue: %w", err)
	}
	ref := "jira " + is.Key
	var head struct {
		Summary   string `json:"summary"`
		Updated   string `json:"updated"`
		IssueType struct {
			Name string `json:"name"`
		} `json:"issuetype"`
		Status struct {
			Name string `json:"name"`
		} `json:"status"`
		Parent *struct {
			ID string `json:"id"`
		} `json:"parent"`
		Links []struct {
			Type struct {
				Name string `json:"name"`
			} `json:"type"`
			Outward *struct {
				ID string `json:"id"`
			} `json:"outwardIssue"`
		} `json:"issuelinks"`
	}
	fields, _ := json.Marshal(is.Fields)
	if err := json.Unmarshal(fields, &head); err != nil {
		return SrcIssue{}, fmt.Errorf("jira cloud: reading %s: %w", is.Key, err)
	}
	out := SrcIssue{
		ID: is.ID, Key: is.Key, Project: project, Type: head.IssueType.Name, Summary: head.Summary,
		Status: head.Status.Name, Version: head.Updated, Raw: string(raw), Fields: map[string]any{},
	}
	if head.Parent != nil {
		out.Parent = head.Parent.ID
	}
	// Every link appears on both issues; the outward side imports it once.
	for _, l := range head.Links {
		if l.Outward != nil && l.Outward.ID != "" {
			out.Links = append(out.Links, SrcLink{Type: l.Type.Name, Target: l.Outward.ID})
		}
	}
	desc, dropped := ADFText(is.Fields["description"])
	out.Description = desc
	for _, d := range dropped {
		r.problem(ref, "the description holds %s, which are not imported", d)
	}

	t := r.typ(head.IssueType.Name)
	for _, id := range sortedKeys(is.Fields) {
		f, known := r.fields[id]
		if !known || !f.isProperty() {
			continue
		}
		v := is.Fields[id]
		if len(v) == 0 || string(v) == "null" || string(v) == "[]" {
			continue
		}
		kind, val, ok := r.value(f, v)
		sf, seen := t.fields[id]
		if !seen {
			sf = &SrcField{ID: id, Name: f.Name, Kind: kind}
			t.fields[id] = sf
		}
		if !ok {
			continue
		}
		if s, isOption := val.(string); isOption && kind == "option" && !slices.Contains(sf.Options, s) {
			sf.Options = append(sf.Options, s)
		}
		if kind == "user" {
			r.users[val.(string)] = true
		}
		out.Fields[id] = val
	}
	return out, nil
}

// isProperty reports whether a field is imported as a property.
func (f jiraField) isProperty() bool {
	return strings.HasPrefix(f.ID, "customfield_") || jiraSystemFields[f.ID]
}

// value converts a field's value to the form of SrcIssue.Fields for its
// kind. A kind the engine cannot map is passed through as the schema's type,
// so the mapping reports the field once; its values stay in the raw source.
func (r *jiraReader) value(f jiraField, v json.RawMessage) (kind string, val any, ok bool) {
	switch f.Schema.Type {
	case "string":
		var s string
		if json.Unmarshal(v, &s) == nil {
			return "string", s, true
		}
		text, _ := ADFText(v) // a rich text field
		return "string", text, true
	case "number":
		var n float64
		return "number", n, json.Unmarshal(v, &n) == nil
	case "date", "datetime":
		var s string
		if json.Unmarshal(v, &s) != nil {
			return "date", nil, false
		}
		if t, err := time.Parse("2006-01-02T15:04:05.000-0700", s); err == nil {
			s = t.Format(time.RFC3339)
		}
		return "date", s, true
	case "user":
		var u struct {
			AccountID string `json:"accountId"`
		}
		return "user", u.AccountID, json.Unmarshal(v, &u) == nil && u.AccountID != ""
	case "option", "priority", "resolution":
		var o struct{ Value, Name string }
		if json.Unmarshal(v, &o) != nil {
			return "option", nil, false
		}
		if o.Value == "" {
			o.Value = o.Name
		}
		return "option", o.Value, o.Value != ""
	}
	kind = f.Schema.Type
	if f.Schema.Items != "" {
		kind += " of " + f.Schema.Items
	}
	return kind, nil, false
}

// detachForeignParents places issues whose parent was not read (an epic in
// another project) at the top, reported: the engine would refuse them.
func (r *jiraReader) detachForeignParents(issues []SrcIssue) {
	read := map[string]bool{}
	for _, is := range issues {
		read[is.ID] = true
	}
	for i, is := range issues {
		if is.Parent != "" && !read[is.Parent] {
			r.problem("jira "+is.Key, "its parent issue %s is not part of the import; the issue is placed at the top of its space", is.Parent)
			issues[i].Parent = ""
		}
	}
}

// issueTypes builds the types. A type whose workflow could not be read can
// reach every state from every other, and the report says so once.
func (r *jiraReader) issueTypes() []SrcIssueType {
	var out []SrcIssueType
	for _, name := range r.order {
		t := r.types[name]
		it := SrcIssueType{Name: name}
		for _, id := range sortedKeys(t.fields) {
			it.Fields = append(it.Fields, *t.fields[id])
		}
		if len(t.statuses) > 0 {
			wf := SrcWorkflow{Initial: t.initial, Statuses: t.statuses}
			if wf.Initial == "" {
				wf.Initial = t.statuses[0]
			}
			if t.transitions != nil {
				wf.Transitions = t.transitions
			} else {
				for _, to := range t.statuses {
					var from []string
					for _, s := range t.statuses {
						if s != to {
							from = append(from, s)
						}
					}
					if len(from) > 0 {
						wf.Transitions = append(wf.Transitions, SrcTransition{Name: to, From: from, To: to})
					}
				}
				r.problem("jira type "+name, "no workflow was read for it; every state can be reached from every other until the type is edited")
			}
			it.Workflow = wf
		}
		out = append(out, it)
	}
	return out
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func unixDate(sec int64) string { return time.Unix(sec, 0).UTC().Format("2006-01-02") }

// jiraTime reads a time as Jira writes it, with a zone without a colon.
func jiraTime(s string) time.Time {
	for _, layout := range []string{"2006-01-02T15:04:05.000-0700", time.RFC3339Nano} {
		if t, err := time.Parse(layout, s); err == nil {
			return t.UTC()
		}
	}
	return time.Time{}
}

type jiraAuthor struct {
	AccountID   string `json:"accountId"`
	DisplayName string `json:"displayName"`
}

type jiraComment struct {
	ID      string          `json:"id"`
	Author  jiraAuthor      `json:"author"`
	Created string          `json:"created"`
	Body    json.RawMessage `json:"body"`
	// Visibility names the role or group a comment is restricted to, and
	// JSDPublic is false for an internal note of a service project. Both
	// are absent on a comment everyone who reads the issue reads.
	Visibility *struct {
		Type  string `json:"type"`
		Value string `json:"value"`
	} `json:"visibility"`
	JSDPublic *bool `json:"jsdPublic"`
}

// restricted tells why not everyone who reads the issue reads the comment,
// or is empty. An item's comments are read by all who read the item, so
// such a comment is not imported (ADR-0280).
func (c jiraComment) restricted() string {
	switch {
	case c.Visibility != nil && c.Visibility.Value != "":
		return fmt.Sprintf("restricted to the %s %q", c.Visibility.Type, c.Visibility.Value)
	case c.Visibility != nil:
		return "restricted"
	case c.JSDPublic != nil && !*c.JSDPublic:
		return "an internal note"
	}
	return ""
}

type jiraHistory struct {
	Author  jiraAuthor `json:"author"`
	Created string     `json:"created"`
	Items   []struct {
		Field string `json:"field"`
		From  string `json:"fromString"`
		To    string `json:"toString"`
	} `json:"items"`
}

// said reads what people said about an issue, attached to it and changed
// on it (ADR-0280): the
// comments and attachments in its fields and the changelog asked for with
// it, and the pages after the first where the issue has more.
func (r *jiraReader) said(ctx context.Context, is *SrcIssue, raw json.RawMessage) error {
	var got struct {
		Fields struct {
			Comment struct {
				Comments []jiraComment `json:"comments"`
				Total    int           `json:"total"`
			} `json:"comment"`
			Attachment []struct {
				ID       string `json:"id"`
				Filename string `json:"filename"`
				Size     int64  `json:"size"`
				Content  string `json:"content"`
			} `json:"attachment"`
		} `json:"fields"`
		Changelog struct {
			Histories []jiraHistory `json:"histories"`
			Total     int           `json:"total"`
		} `json:"changelog"`
	}
	if err := json.Unmarshal(raw, &got); err != nil {
		return fmt.Errorf("jira cloud: reading %s: %w", is.Key, err)
	}
	ref := "jira " + is.Key
	comments := got.Fields.Comment.Comments
	for len(comments) < got.Fields.Comment.Total {
		var page struct {
			Comments []jiraComment `json:"comments"`
		}
		path := fmt.Sprintf("/rest/api/3/issue/%s/comment?startAt=%d&maxResults=%d", url.PathEscape(is.ID), len(comments), issueLimit)
		if err := r.get(ctx, path, &page); err != nil {
			return err
		}
		if len(page.Comments) == 0 {
			break
		}
		comments = append(comments, page.Comments...)
	}
	for _, c := range comments {
		if why := c.restricted(); why != "" {
			r.problem(ref, "comment %s is %s in the source and is not imported", c.ID, why)
			continue
		}
		text, dropped := ADFText(c.Body)
		for _, d := range dropped {
			r.problem(ref, "comment %s holds %s, which are not imported", c.ID, d)
		}
		if strings.TrimSpace(text) == "" {
			continue
		}
		is.Comments = append(is.Comments, SrcComment{ID: c.ID, Author: c.Author.AccountID, AuthorName: c.Author.DisplayName, Created: jiraTime(c.Created), Body: text})
	}
	for _, a := range got.Fields.Attachment {
		is.Attachments = append(is.Attachments, SrcAttachment{ID: a.ID, Name: a.Filename, Size: a.Size, URL: a.Content})
	}
	histories := got.Changelog.Histories
	for len(histories) < got.Changelog.Total {
		var page struct {
			Values []jiraHistory `json:"values"`
		}
		path := fmt.Sprintf("/rest/api/3/issue/%s/changelog?startAt=%d&maxResults=%d", url.PathEscape(is.ID), len(histories), issueLimit)
		if err := r.get(ctx, path, &page); err != nil {
			return err
		}
		if len(page.Values) == 0 {
			break
		}
		histories = append(histories, page.Values...)
	}
	for _, h := range histories {
		for _, it := range h.Items {
			what := it.Field + ": changed"
			if historyValues[strings.ToLower(it.Field)] {
				what = fmt.Sprintf("%s: %s → %s", it.Field, orNothing(it.From), orNothing(it.To))
			}
			is.History = append(is.History, SrcChange{At: jiraTime(h.Created), Author: h.Author.AccountID, AuthorName: h.Author.DisplayName, What: what})
		}
	}
	slices.SortStableFunc(is.History, func(a, b SrcChange) int { return a.At.Compare(b.At) })
	return nil
}

// historyValues are the fields whose earlier and later values the history
// of an issue tells: the ones that say where the issue stood, each a name
// out of a list. Of any other field it tells that it changed and no more —
// a text someone removed, or a field the import does not bring, would
// otherwise be kept for everyone who reads the item (ADR-0280).
var historyValues = map[string]bool{
	"status": true, "resolution": true, "priority": true, "issuetype": true, "assignee": true,
	"labels": true, "fix version": true, "component": true, "sprint": true, "duedate": true,
}

// orNothing names an empty value of a changed field.
func orNothing(s string) string {
	if strings.TrimSpace(s) == "" {
		return "(empty)"
	}
	return s
}
