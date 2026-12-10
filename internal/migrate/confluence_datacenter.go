package migrate

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
)

// ConfluenceDataCenter reads spaces and pages from a Confluence Data Center
// or Server site through its REST API (ADR-0023): the space, its pages with
// their storage format, ancestors and versions, page restrictions, footer
// comments, attachments and versions, all below <site>/rest/api. It
// produces the same Confluence part of a Snapshot as ConfluenceCloud, so
// mapping and writing do not care which edition the pages came from.
//
// The site may be served below a context path, e.g.
// https://wiki.example.com/confluence: every request, next link and
// download link is resolved below it. The site's own links are relative to
// that base, so a link that does not carry the context path gets it.
//
// A Data Center site names its accounts by username and user key, not by
// account ID; the reader takes the username as the source account, so the
// account mapping (Mapping.Users) is written as "username local-username".
// Restrictions are read conservatively, as for ConfluenceCloud.
type ConfluenceDataCenter struct {
	// Site is the site's address with its context path, if any, e.g.
	// https://wiki.example.com or https://wiki.example.com/confluence.
	Site string
	// Token is a personal access token, sent as a bearer token only to
	// Site.
	Token string
	// Client sends the requests; nil means http.DefaultClient.
	Client *http.Client
}

const dcLabel = "confluence data center"

// dcReader reads one Data Center site.
type dcReader struct {
	site cloudSite
	// context is the site's context path without a trailing slash, ""
	// when it is served at the root.
	context  string
	problems []Problem
	refused  map[string]bool
}

// Read reads the given spaces, by key. Problems that do not stop the read
// are returned with the snapshot, as ConfluenceCloud does.
func (c ConfluenceDataCenter) Read(ctx context.Context, spaceKeys []string) (Snapshot, []Problem, error) {
	base, err := siteURL(dcLabel, c.Site)
	if err != nil {
		return Snapshot{}, nil, err
	}
	if base.RawQuery != "" || base.Fragment != "" || base.User != nil {
		return Snapshot{}, nil, fmt.Errorf("%s: %q is not a site address", dcLabel, c.Site)
	}
	r := &dcReader{
		site:    cloudSite{label: dcLabel, base: &url.URL{Scheme: base.Scheme, Host: base.Host}, token: c.Token, bearer: true, client: c.Client},
		context: strings.TrimRight(base.Path, "/"),
	}
	snap := Snapshot{Instance: base.Host}
	if len(spaceKeys) == 0 {
		return snap, nil, errors.New(dcLabel + ": name at least one space")
	}
	for _, k := range spaceKeys {
		var sp struct{ Key, Name string }
		err := r.get(ctx, "/rest/api/space/"+url.PathEscape(k), &sp)
		var se statusError
		if errors.As(err, &se) && (se.code == http.StatusNotFound || se.code == http.StatusForbidden) {
			return snap, nil, fmt.Errorf("%s: space %s not found, or not readable with this token", dcLabel, k)
		}
		if err != nil {
			return snap, nil, err
		}
		if sp.Key == "" {
			sp.Key = k
		}
		snap.Spaces = append(snap.Spaces, SrcSpace{Key: sp.Key, Name: sp.Name})
	}

	users := map[string]string{}
	for _, sp := range snap.Spaces {
		path := "/rest/api/content?" + url.Values{
			"spaceKey": {sp.Key}, "type": {"page"}, "status": {"current"}, "start": {"0"}, "limit": {strconv.Itoa(pageLimit)},
			"expand": {"body.storage,version,ancestors,history,space"},
		}.Encode()
		err := r.each(ctx, path, func(raw json.RawMessage) error {
			p, err := r.page(ctx, sp.Key, raw, users)
			if err != nil {
				return err
			}
			snap.Pages = append(snap.Pages, p)
			return nil
		})
		if err != nil {
			return snap, r.problems, err
		}
	}
	for _, id := range slices.Sorted(maps.Keys(users)) {
		snap.Users = append(snap.Users, SrcUser{ID: id, Name: users[id]})
	}
	return snap, r.problems, nil
}

// path resolves a link of the site — a path the reader builds, or a next
// or download link the site answers — to a path of its host below the
// context path. A link the site makes is relative to its base, which holds
// the context path; an absolute link must name the site's own scheme and
// host, so the token never travels elsewhere.
func (r *dcReader) path(link string) (string, error) {
	ref, err := url.Parse(link)
	if err != nil {
		return "", fmt.Errorf("%s: unexpected link %q", dcLabel, link)
	}
	if ref.IsAbs() || ref.Host != "" {
		if ref.Scheme != r.site.base.Scheme || ref.Host != r.site.base.Host {
			return "", fmt.Errorf("%s: unexpected link %q", dcLabel, link)
		}
		return ref.RequestURI(), nil
	}
	if !strings.HasPrefix(ref.Path, "/") {
		return "", fmt.Errorf("%s: unexpected link %q", dcLabel, link)
	}
	if r.context != "" && ref.Path != r.context && !strings.HasPrefix(ref.Path, r.context+"/") {
		return r.context + link, nil
	}
	return link, nil
}

func (r *dcReader) get(ctx context.Context, link string, v any) error {
	p, err := r.path(link)
	if err != nil {
		return err
	}
	return r.site.do(ctx, http.MethodGet, p, nil, v)
}

// each reads every page of a list, following its next links, and hands
// its results on.
func (r *dcReader) each(ctx context.Context, path string, fn func(json.RawMessage) error) error {
	seen := map[string]bool{}
	for next := path; next != ""; {
		if seen[next] {
			return fmt.Errorf("%s: the list at %s leads back to itself", dcLabel, next)
		}
		seen[next] = true
		var chunk struct {
			Results []json.RawMessage `json:"results"`
			Links   struct {
				Next string `json:"next"`
			} `json:"_links"`
		}
		if err := r.get(ctx, next, &chunk); err != nil {
			return err
		}
		for _, raw := range chunk.Results {
			if err := fn(raw); err != nil {
				return err
			}
		}
		next = chunk.Links.Next
	}
	return nil
}

// list reads a list that belongs to a page — its comments, files or
// versions. A site that refuses or does not know the list does not stop
// the import: it is said once, and the pages come without it.
func (r *dcReader) list(ctx context.Context, what, path string, fn func(json.RawMessage) error) error {
	if r.refused[what] {
		return nil
	}
	err := r.each(ctx, path, fn)
	var se statusError
	if errors.As(err, &se) && (se.code == http.StatusNotFound || se.code == http.StatusForbidden || se.code == http.StatusUnauthorized) {
		if r.refused == nil {
			r.refused = map[string]bool{}
		}
		r.refused[what] = true
		r.problem("confluence", "the site does not answer the %s of pages (status %d); none are imported", what, se.code)
		return nil
	}
	return err
}

func (r *dcReader) problem(source, format string, args ...any) {
	r.problems = append(r.problems, Problem{Source: source, Message: fmt.Sprintf(format, args...)})
}

// dcUser is an account as a Data Center site names it.
type dcUser struct {
	Type        string `json:"type"`
	Username    string `json:"username"`
	UserKey     string `json:"userKey"`
	DisplayName string `json:"displayName"`
}

// account is the source account the import knows a user by, its username,
// and records it with its name in users. An anonymous user, or one without
// a username, is no account: "".
func (u *dcUser) account(users map[string]string) string {
	if u == nil || u.Username == "" {
		return ""
	}
	if users[u.Username] == "" || u.DisplayName != "" {
		users[u.Username] = u.DisplayName
	}
	return u.Username
}

func (u *dcUser) name() string {
	if u == nil {
		return ""
	}
	return u.DisplayName
}

// dcVersion is a version of a page, a comment or a file.
type dcVersion struct {
	By      *dcUser `json:"by"`
	When    string  `json:"when"`
	Number  int     `json:"number"`
	Message string  `json:"message"`
}

// dcHistory is who created a page or a comment, and when.
type dcHistory struct {
	CreatedBy   *dcUser `json:"createdBy"`
	CreatedDate string  `json:"createdDate"`
}

// dcTime reads a time as a Data Center site writes it, with or without a
// colon in its offset.
func dcTime(s string) time.Time {
	for _, layout := range []string{time.RFC3339Nano, "2006-01-02T15:04:05.000-0700", "2006-01-02T15:04:05-0700"} {
		if t, err := time.Parse(layout, s); err == nil {
			return t.UTC()
		}
	}
	return time.Time{}
}

type dcPage struct {
	ID        string     `json:"id"`
	Type      string     `json:"type"`
	Title     string     `json:"title"`
	History   *dcHistory `json:"history"`
	Version   dcVersion  `json:"version"`
	Ancestors []struct {
		ID    string `json:"id"`
		Type  string `json:"type"`
		Title string `json:"title"`
	} `json:"ancestors"`
	Body struct {
		Storage struct {
			Value string `json:"value"`
		} `json:"storage"`
	} `json:"body"`
}

func (r *dcReader) page(ctx context.Context, space string, raw json.RawMessage, users map[string]string) (SrcPage, error) {
	var p dcPage
	if err := json.Unmarshal(raw, &p); err != nil {
		return SrcPage{}, fmt.Errorf("%s: reading a page: %w", dcLabel, err)
	}
	ref := "confluence page " + p.ID + " (" + p.Title + ")"
	// The last ancestor is the page's parent.
	parent := ""
	if n := len(p.Ancestors); n > 0 {
		switch a := p.Ancestors[n-1]; {
		case a.Type == "" || a.Type == "page":
			parent = a.ID
		default:
			r.problem(ref, "its parent is a %s, which is not imported; the page is placed at the top of the space", a.Type)
		}
	}
	if p.History != nil {
		p.History.CreatedBy.account(users)
	}
	p.Version.By.account(users)
	read, err := r.restriction(ctx, p.ID, "read", ref, users)
	if err != nil {
		return SrcPage{}, err
	}
	edit, err := r.restriction(ctx, p.ID, "update", ref, users)
	if err != nil {
		return SrcPage{}, err
	}
	out := SrcPage{
		ID: p.ID, Space: space, Title: p.Title, Parent: parent, Body: p.Body.Storage.Value,
		ReadAllowList: read, EditAllowList: edit,
		Version: strconv.Itoa(p.Version.Number), Raw: string(raw),
	}
	if err := r.said(ctx, &out, space, users); err != nil {
		return SrcPage{}, err
	}
	return out, nil
}

// restriction returns the accounts a page restricts an operation to, or
// nil when it is not restricted; a group becomes "group:<name>". What
// cannot be read or understood restricts the page to a principal no one
// holds, never opens it: also a user the restriction names without a
// username, whom the import could not name here.
func (r *dcReader) restriction(ctx context.Context, pageID, op, ref string, users map[string]string) ([]string, error) {
	var res struct {
		Restrictions *struct {
			User *struct {
				Results []dcUser `json:"results"`
			} `json:"user"`
			Group *struct {
				Results []struct {
					Name string `json:"name"`
				} `json:"results"`
			} `json:"group"`
		} `json:"restrictions"`
	}
	path := fmt.Sprintf("/rest/api/content/%s/restriction/byOperation/%s?expand=restrictions.user,restrictions.group",
		url.PathEscape(pageID), op)
	err := r.get(ctx, path, &res)
	var status statusError
	switch {
	case errors.As(err, &status) && status.code != http.StatusTooManyRequests:
		r.problem(ref, "the %s restriction could not be read (%v); the page is restricted to no one until it is checked", op, err)
		return []string{unreadableRestriction}, nil
	case err != nil:
		return nil, err
	case res.Restrictions == nil:
		r.problem(ref, "the %s restriction has an unexpected form; the page is restricted to no one until it is checked", op)
		return []string{unreadableRestriction}, nil
	}
	var out []string
	if u := res.Restrictions.User; u != nil {
		for _, a := range u.Results {
			if acc := a.account(users); acc != "" {
				out = append(out, acc)
				continue
			}
			r.problem(ref, "the %s restriction names a user without a username (key %q); the page is restricted to no one in that user's place", op, a.UserKey)
			if !slices.Contains(out, unreadableRestriction) {
				out = append(out, unreadableRestriction)
			}
		}
	}
	if g := res.Restrictions.Group; g != nil {
		for _, grp := range g.Results {
			out = append(out, "group:"+grp.Name)
		}
	}
	return out, nil
}

// said reads what people said below a page, attached to it and how it
// changed (ADR-0280): its footer comments, its attachments and its
// versions.
func (r *dcReader) said(ctx context.Context, p *SrcPage, space string, users map[string]string) error {
	ref := "confluence page " + p.ID + " (" + p.Title + ")"
	base := "/rest/api/content/" + url.PathEscape(p.ID)
	paged := url.Values{"start": {"0"}, "limit": {strconv.Itoa(pageLimit)}}
	comments := url.Values{"expand": {"body.storage,version,history"}, "depth": {"all"}, "location": {"footer"}}
	for k, v := range paged {
		comments[k] = v
	}
	err := r.list(ctx, "comments", base+"/child/comment?"+comments.Encode(), func(raw json.RawMessage) error {
		var c struct {
			ID      string     `json:"id"`
			Version dcVersion  `json:"version"`
			History *dcHistory `json:"history"`
			Body    struct {
				Storage struct {
					Value string `json:"value"`
				} `json:"storage"`
			} `json:"body"`
		}
		if err := json.Unmarshal(raw, &c); err != nil {
			return fmt.Errorf("%s: reading a comment of page %s: %w", dcLabel, p.ID, err)
		}
		doc, problems := ConvertStorage(c.Body.Storage.Value, space, noResolver{})
		for _, msg := range problems {
			r.problem(ref, "comment %s: %s", c.ID, msg)
		}
		var lines []string
		for _, b := range doc.Blocks {
			if t := strings.TrimSpace(b.Text); t != "" {
				lines = append(lines, t)
			}
		}
		if len(lines) == 0 {
			return nil
		}
		// Who wrote the comment and when; the version says who changed
		// it last, where the site gives no history.
		author, when := c.Version.By, c.Version.When
		if c.History != nil && c.History.CreatedBy != nil {
			author, when = c.History.CreatedBy, c.History.CreatedDate
		}
		p.Comments = append(p.Comments, SrcComment{ID: c.ID, Author: author.account(users), AuthorName: author.name(),
			Created: dcTime(when), Body: strings.Join(lines, "\n\n")})
		return nil
	})
	if err != nil {
		return err
	}
	attachments := url.Values{"expand": {"version"}}
	for k, v := range paged {
		attachments[k] = v
	}
	err = r.list(ctx, "attachments", base+"/child/attachment?"+attachments.Encode(), func(raw json.RawMessage) error {
		var a struct {
			ID         string `json:"id"`
			Title      string `json:"title"`
			Extensions struct {
				FileSize int64 `json:"fileSize"`
			} `json:"extensions"`
			Links struct {
				Download string `json:"download"`
			} `json:"_links"`
		}
		if err := json.Unmarshal(raw, &a); err != nil {
			return fmt.Errorf("%s: reading an attachment of page %s: %w", dcLabel, p.ID, err)
		}
		if a.Links.Download == "" {
			r.problem(ref, "attachment %q has no address to read it from; it is not imported", a.Title)
			return nil
		}
		// The link is relative to the site's base, below its context
		// path; the fetcher is given the path on the host.
		link, err := r.path(a.Links.Download)
		if err != nil {
			r.problem(ref, "attachment %q is not on the site (%v); it is not imported", a.Title, err)
			return nil
		}
		p.Attachments = append(p.Attachments, SrcAttachment{ID: a.ID, Name: a.Title, Size: a.Extensions.FileSize, URL: link})
		return nil
	})
	if err != nil {
		return err
	}
	err = r.list(ctx, "versions", base+"/version?"+paged.Encode(), func(raw json.RawMessage) error {
		var v dcVersion
		if err := json.Unmarshal(raw, &v); err != nil {
			return fmt.Errorf("%s: reading a version of page %s: %w", dcLabel, p.ID, err)
		}
		what := "version " + strconv.Itoa(v.Number)
		if m := strings.TrimSpace(v.Message); m != "" {
			what += ": " + m
		}
		p.History = append(p.History, SrcChange{At: dcTime(v.When), Author: v.By.account(users), AuthorName: v.By.name(), What: what})
		return nil
	})
	slices.SortStableFunc(p.History, func(a, b SrcChange) int { return a.At.Compare(b.At) })
	return err
}
