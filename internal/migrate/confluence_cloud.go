package migrate

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/dbuchs7/orbithek/internal/item"
)

// ConfluenceCloud reads spaces and pages from a Confluence Cloud site
// through its REST API (ADR-0023): spaces and pages with their storage
// format through API v2, page restrictions through API v1. It produces the
// Confluence part of a Snapshot.
//
// Restrictions are read conservatively: when the restriction of a page
// cannot be read or understood, the page is restricted to a principal no
// one holds, so the import never shows a page to more people than the
// source did; the report says so.
type ConfluenceCloud struct {
	// Site is the site's address, e.g. https://example.atlassian.net.
	Site string
	// Email and Token are an Atlassian account's e-mail address and API
	// token; the token is sent only to Site.
	Email, Token string
	// Client sends the requests; nil means http.DefaultClient.
	Client *http.Client
}

// unreadableRestriction is the placeholder account a page is restricted to
// when its restriction cannot be read.
const unreadableRestriction = "restriction-unreadable"

// Read reads the given spaces, by key. Problems that do not stop the read
// (a page whose restriction is unreadable, a page under a non-page parent)
// are returned with the snapshot.
func (c ConfluenceCloud) Read(ctx context.Context, spaceKeys []string) (Snapshot, []Problem, error) {
	base, err := siteURL("confluence cloud", c.Site)
	if err != nil {
		return Snapshot{}, nil, err
	}
	r := cloudReader{site: cloudSite{label: "confluence cloud", base: base, email: c.Email, token: c.Token, client: c.Client}}
	snap := Snapshot{Instance: base.Host}
	if len(spaceKeys) == 0 {
		return snap, nil, errors.New("confluence cloud: name at least one space")
	}

	var spaces struct {
		Results []struct{ ID, Key, Name string } `json:"results"`
	}
	q := url.Values{"keys": {strings.Join(spaceKeys, ",")}, "limit": {strconv.Itoa(pageLimit)}}
	if err := r.get(ctx, "/wiki/api/v2/spaces?"+q.Encode(), &spaces); err != nil {
		return snap, nil, err
	}
	ids := map[string]string{}
	for _, sp := range spaces.Results {
		ids[sp.Key] = sp.ID
		snap.Spaces = append(snap.Spaces, SrcSpace{Key: sp.Key, Name: sp.Name})
	}
	for _, k := range spaceKeys {
		if ids[k] == "" {
			return snap, nil, fmt.Errorf("confluence cloud: space %s not found, or not readable with this token", k)
		}
	}

	users := map[string]bool{}
	for _, sp := range snap.Spaces {
		next := "/wiki/api/v2/pages?" + url.Values{
			"space-id": {ids[sp.Key]}, "body-format": {"storage"}, "status": {"current"}, "limit": {strconv.Itoa(pageLimit)},
		}.Encode()
		for next != "" {
			var chunk struct {
				Results []json.RawMessage `json:"results"`
				Links   struct {
					Next string `json:"next"`
				} `json:"_links"`
			}
			if err := r.get(ctx, next, &chunk); err != nil {
				return snap, r.problems, err
			}
			for _, raw := range chunk.Results {
				p, err := r.page(ctx, sp.Key, raw, users)
				if err != nil {
					return snap, r.problems, err
				}
				snap.Pages = append(snap.Pages, p)
			}
			next = chunk.Links.Next
		}
	}
	for id := range users {
		snap.Users = append(snap.Users, SrcUser{ID: id})
	}
	return snap, r.problems, nil
}

type cloudReader struct {
	site     cloudSite
	problems []Problem
	// refused names the lists of a page the site did not answer, each
	// reported once.
	refused map[string]bool
}

// list reads a list that belongs to a page — its comments, files or
// versions. A site that refuses or does not know the list does not stop
// the import: it is said once, and the pages come without it.
func (r *cloudReader) list(ctx context.Context, what, path string, fn func(json.RawMessage) error) error {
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

func (r *cloudReader) get(ctx context.Context, path string, v any) error {
	return r.site.do(ctx, http.MethodGet, path, nil, v)
}

type cloudPage struct {
	ID         string `json:"id"`
	Title      string `json:"title"`
	ParentID   string `json:"parentId"`
	ParentType string `json:"parentType"`
	AuthorID   string `json:"authorId"`
	Version    struct {
		Number int `json:"number"`
	} `json:"version"`
	Body struct {
		Storage struct {
			Value string `json:"value"`
		} `json:"storage"`
	} `json:"body"`
}

func (r *cloudReader) page(ctx context.Context, space string, raw json.RawMessage, users map[string]bool) (SrcPage, error) {
	var p cloudPage
	if err := json.Unmarshal(raw, &p); err != nil {
		return SrcPage{}, fmt.Errorf("confluence cloud: reading a page: %w", err)
	}
	ref := "confluence page " + p.ID + " (" + p.Title + ")"
	parent := ""
	switch {
	case p.ParentID == "" || p.ParentType == "":
	case p.ParentType == "page":
		parent = p.ParentID
	default:
		r.problem(ref, "its parent is a %s, which is not imported; the page is placed at the top of the space", p.ParentType)
	}
	if p.AuthorID != "" {
		users[p.AuthorID] = true
	}
	read, err := r.restriction(ctx, p.ID, "read", ref)
	if err != nil {
		return SrcPage{}, err
	}
	edit, err := r.restriction(ctx, p.ID, "update", ref)
	if err != nil {
		return SrcPage{}, err
	}
	for _, a := range append(read, edit...) {
		users[a] = true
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

// cloudVersion is who made a version of a page, a comment or a file, and
// when.
type cloudVersion struct {
	Number    int    `json:"number"`
	CreatedAt string `json:"createdAt"`
	AuthorID  string `json:"authorId"`
	Message   string `json:"message"`
}

func cloudTime(s string) time.Time {
	t, _ := time.Parse(time.RFC3339Nano, s)
	return t.UTC()
}

// each reads every page of a list of the v2 API and hands its results on.
func (r *cloudReader) each(ctx context.Context, path string, fn func(json.RawMessage) error) error {
	for next := path; next != ""; {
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

// said reads what people said below a page, attached to it and how it
// changed (ADR-draft-an-import-brings-comments-files-and-history): its
// footer comments, its attachments and its versions.
func (r *cloudReader) said(ctx context.Context, p *SrcPage, space string, users map[string]bool) error {
	ref := "confluence page " + p.ID + " (" + p.Title + ")"
	base := "/wiki/api/v2/pages/" + url.PathEscape(p.ID)
	limit := "limit=" + strconv.Itoa(pageLimit)
	err := r.list(ctx, "comments", base+"/footer-comments?body-format=storage&"+limit, func(raw json.RawMessage) error {
		var c struct {
			ID      string       `json:"id"`
			Version cloudVersion `json:"version"`
			Body    struct {
				Storage struct {
					Value string `json:"value"`
				} `json:"storage"`
			} `json:"body"`
		}
		if err := json.Unmarshal(raw, &c); err != nil {
			return fmt.Errorf("confluence cloud: reading a comment of page %s: %w", p.ID, err)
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
		if c.Version.AuthorID != "" {
			users[c.Version.AuthorID] = true
		}
		p.Comments = append(p.Comments, SrcComment{ID: c.ID, Author: c.Version.AuthorID, Created: cloudTime(c.Version.CreatedAt), Body: strings.Join(lines, "\n\n")})
		return nil
	})
	if err != nil {
		return err
	}
	err = r.list(ctx, "attachments", base+"/attachments?"+limit, func(raw json.RawMessage) error {
		var a struct {
			ID       string `json:"id"`
			Title    string `json:"title"`
			FileSize int64  `json:"fileSize"`
			Download string `json:"downloadLink"`
		}
		if err := json.Unmarshal(raw, &a); err != nil {
			return fmt.Errorf("confluence cloud: reading an attachment of page %s: %w", p.ID, err)
		}
		if a.Download == "" {
			r.problem(ref, "attachment %q has no address to read it from; it is not imported", a.Title)
			return nil
		}
		// The link is a path below the wiki.
		link := a.Download
		if strings.HasPrefix(link, "/") && !strings.HasPrefix(link, "/wiki/") {
			link = "/wiki" + link
		}
		p.Attachments = append(p.Attachments, SrcAttachment{ID: a.ID, Name: a.Title, Size: a.FileSize, URL: link})
		return nil
	})
	if err != nil {
		return err
	}
	err = r.list(ctx, "versions", base+"/versions?"+limit, func(raw json.RawMessage) error {
		var v cloudVersion
		if err := json.Unmarshal(raw, &v); err != nil {
			return fmt.Errorf("confluence cloud: reading a version of page %s: %w", p.ID, err)
		}
		what := "version " + strconv.Itoa(v.Number)
		if m := strings.TrimSpace(v.Message); m != "" {
			what += ": " + m
		}
		if v.AuthorID != "" {
			users[v.AuthorID] = true
		}
		p.History = append(p.History, SrcChange{At: cloudTime(v.CreatedAt), Author: v.AuthorID, What: what})
		return nil
	})
	slices.SortStableFunc(p.History, func(a, b SrcChange) int { return a.At.Compare(b.At) })
	return err
}

// restriction returns the accounts a page restricts an operation to, or
// nil when it is not restricted. A group becomes "group:<name>", which
// Mapping.Groups maps to a local group; unmapped, it is a placeholder no one
// holds, which is narrower than the source.
func (r *cloudReader) restriction(ctx context.Context, pageID, op, ref string) ([]string, error) {
	var res struct {
		Restrictions *struct {
			User *struct {
				Results []struct {
					AccountID string `json:"accountId"`
				} `json:"results"`
			} `json:"user"`
			Group *struct {
				Results []struct {
					Name string `json:"name"`
				} `json:"results"`
			} `json:"group"`
		} `json:"restrictions"`
	}
	path := fmt.Sprintf("/wiki/rest/api/content/%s/restriction/byOperation/%s?expand=restrictions.user,restrictions.group",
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
			if a.AccountID != "" {
				out = append(out, a.AccountID)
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

func (r *cloudReader) problem(source, format string, args ...any) {
	r.problems = append(r.problems, Problem{Source: source, Message: fmt.Sprintf(format, args...)})
}

// noResolver resolves nothing: the text of a comment keeps its links as
// they read.
type noResolver struct{}

func (noResolver) Page(string, string) (item.ID, bool) { return "", false }
func (noResolver) Issue(string) (item.ID, bool)        { return "", false }
func (noResolver) User(string) (string, bool)          { return "", false }
