package migrate

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/dbuchs7/orbithek/internal/item"
)

// The files of an import (ADR-0280):
// what was attached to an issue or a page in the source becomes a file of
// the item, and the source's history of it a text file beside them. They
// are stored after Run, outside the store's lock: a file's content goes
// to the attachment store first, and its record to the item after.

// FileStore is where the files of an import go: the attachment store and
// the item store it belongs to. *storage.DB is one.
type FileStore interface {
	Read(func(*item.Store))
	Write(func(*item.Store) error) error
	StoreAttachment(id item.ID, content io.Reader, limit int64) (item.Attachment, error)
	DiscardAttachment(id, attachment item.ID)
}

// Fetcher reads the content of a source attachment.
type Fetcher func(ctx context.Context, a SrcAttachment) (io.ReadCloser, error)

// FileReport summarises StoreFiles: the files stored, those that were
// there already, and what could not be stored.
type FileReport struct {
	Stored, Unchanged int
	Problems          []Problem
}

// maxImportedFiles bounds the files one run stores, so a source with an
// unexpected mass of them does not fill the disk in one go; the next run
// goes on, as files stored are not fetched again.
const maxImportedFiles = 5000

// historyName is the name of the file that holds the source's history.
func historyName(system string) string { return "History in " + system + ".md" }

// historyText is the source's history of an issue or a page as a text: a
// heading and a line per change, oldest first; empty without changes.
func historyText(system, title string, changes []SrcChange, who func(account, name string) string) string {
	if len(changes) == 0 {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "# History in %s: %s\n\nWhat changed in %s before the import, oldest first. Times are UTC.\n\n", system, title, system)
	for _, c := range changes {
		when := "unknown time"
		if !c.At.IsZero() {
			when = c.At.UTC().Format("2006-01-02 15:04")
		}
		fmt.Fprintf(&b, "- %s · %s · %s\n", when, who(c.Author, c.AuthorName), strings.ReplaceAll(c.What, "\n", " "))
	}
	return b.String()
}

// StoreFiles stores the attachments of the snapshot's issues and pages
// with their items, and each one's history as a text file, for the items
// Run imported. A file the item has already — the same name and size, or
// for the history the same content — is not stored again; a file whose
// content changed becomes a new version of it. A file larger than limit
// is reported and left out. With opt.DryRun nothing is fetched or
// written; the report counts what would be stored.
func StoreFiles(ctx context.Context, db FileStore, snap Snapshot, m Mapping, fetch Fetcher, opt Options, limit int64) FileReport {
	var rep FileReport
	problem := func(source, format string, args ...any) {
		rep.Problems = append(rep.Problems, Problem{Source: source, Message: fmt.Sprintf(format, args...)})
	}
	who := func(account, name string) string { return whoOf(m, account, name) }
	type owner struct {
		system, label, id, ref, title string
		files                         []SrcAttachment
		history                       []SrcChange
	}
	var owners []owner
	for _, is := range snap.Issues {
		owners = append(owners, owner{"jira", "Jira", is.ID, "jira " + is.Key, is.Key + " " + is.Summary, is.Attachments, is.History})
	}
	for _, p := range snap.Pages {
		owners = append(owners, owner{"confluence", "Confluence", p.ID, "confluence page " + p.ID + " (" + p.Title + ")", p.Title, p.Attachments, p.History})
	}
	full := false
	for _, o := range owners {
		if len(o.files) == 0 && len(o.history) == 0 {
			continue
		}
		var it item.Item
		found := false
		db.Read(func(s *item.Store) {
			it, found = s.FindByOrigin(o.system, snap.Instance, o.id)
		})
		if !found && opt.DryRun {
			// A dry run wrote no item: every file of it would be stored.
			rep.Stored += len(o.files)
			if len(o.history) > 0 {
				rep.Stored++
			}
			continue
		}
		if !found || it.Presence != item.Live {
			continue // not imported, or trashed here since: reported by Run, or a person's decision
		}
		// have is the newest file of a name the item holds.
		have := func(name string) (item.Attachment, bool) {
			for i := len(it.Attachments) - 1; i >= 0; i-- {
				if a := it.Attachments[i]; !a.Deleted && a.Name == name {
					return a, true
				}
			}
			return item.Attachment{}, false
		}
		store := func(name string, size int64, open func() (io.ReadCloser, error), sameSize bool) {
			old, exists := have(name)
			if exists && sameSize && old.Size == size {
				rep.Unchanged++
				return
			}
			if size > limit {
				problem(o.ref, "file %q has %d bytes, more than the %d a file may have; it is not imported", name, size, limit)
				return
			}
			if full {
				return
			}
			if rep.Stored >= maxImportedFiles {
				full = true
				problem("files", "more than %d files to store; the next run goes on", maxImportedFiles)
				return
			}
			if opt.DryRun {
				rep.Stored++
				return
			}
			content, err := open()
			if err != nil {
				problem(o.ref, "file %q not read: %v", name, err)
				return
			}
			a, err := db.StoreAttachment(it.ID, content, limit)
			content.Close()
			if err != nil {
				problem(o.ref, "file %q not stored: %v", name, err)
				return
			}
			if exists && old.SHA256 == a.SHA256 {
				db.DiscardAttachment(it.ID, a.ID)
				rep.Unchanged++
				return
			}
			a.Name = name
			if exists {
				a.Source = &item.Source{Item: it.ID, Attachment: old.ID} // a new version of the file
			}
			err = db.Write(func(s *item.Store) error {
				_, err := s.AddAttachment(opt.Actor, it.ID, a)
				return err
			})
			if err != nil {
				db.DiscardAttachment(it.ID, a.ID)
				problem(o.ref, "file %q not recorded: %v", name, err)
				return
			}
			it.Attachments = append(it.Attachments, a)
			rep.Stored++
		}
		seen := map[string]bool{}
		for _, f := range o.files {
			name := strings.TrimSpace(f.Name)
			if name == "" || seen[name] {
				// Two files of one name: the source keeps both, an item
				// holds versions of one. The first is taken.
				if name != "" {
					problem(o.ref, "a second file named %q is not imported", name)
				}
				continue
			}
			seen[name] = true
			f := f
			store(name, f.Size, func() (io.ReadCloser, error) { return fetch(ctx, f) }, true)
		}
		if text := historyText(o.label, o.title, o.history, who); text != "" && !seen[historyName(o.label)] {
			store(historyName(o.label), int64(len(text)), func() (io.ReadCloser, error) { return io.NopCloser(strings.NewReader(text)), nil }, false)
		}
	}
	return rep
}

// CloudFetcher reads attachments from an Atlassian Cloud site with an
// account's e-mail address and API token. Only addresses of the site are
// asked: the credential goes nowhere else. The site may answer with a
// redirect to where the content lies; the client follows it without the
// credential, as net/http does for another host.
func CloudFetcher(site, email, token string, client *http.Client) (Fetcher, error) {
	return siteFetcher(site, func(req *http.Request) { req.SetBasicAuth(email, token) }, client)
}

// DataCenterFetcher reads attachments from a Confluence Data Center or
// Server site with a personal access token, as CloudFetcher does from a
// Cloud site. The readers give the address of a file as a path on the
// site's host, its context path included.
func DataCenterFetcher(site, token string, client *http.Client) (Fetcher, error) {
	return siteFetcher(site, func(req *http.Request) { req.Header.Set("Authorization", "Bearer "+token) }, client)
}

// siteFetcher reads attachments from addresses on a site's scheme and host
// only, putting the credential on each request with authorize.
func siteFetcher(site string, authorize func(*http.Request), client *http.Client) (Fetcher, error) {
	base, err := siteURL("import", site)
	if err != nil {
		return nil, err
	}
	if client == nil {
		client = http.DefaultClient
	}
	return func(ctx context.Context, a SrcAttachment) (io.ReadCloser, error) {
		ref, err := url.Parse(a.URL)
		if err != nil || a.URL == "" {
			return nil, fmt.Errorf("no address to read it from")
		}
		target := base.ResolveReference(ref)
		if target.Scheme != base.Scheme || target.Host != base.Host {
			return nil, fmt.Errorf("its address is on %s, not on the site", target.Host)
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, target.String(), nil)
		if err != nil {
			return nil, err
		}
		authorize(req)
		res, err := client.Do(req)
		if err != nil {
			return nil, err
		}
		if res.StatusCode != http.StatusOK {
			res.Body.Close()
			return nil, fmt.Errorf("status %d", res.StatusCode)
		}
		return res.Body, nil
	}, nil
}

// HasFiles reports whether the snapshot names any attachment or history,
// so a caller without them need not open the attachment store.
func (s Snapshot) HasFiles() bool {
	return slices.ContainsFunc(s.Issues, func(i SrcIssue) bool { return len(i.Attachments)+len(i.History) > 0 }) ||
		slices.ContainsFunc(s.Pages, func(p SrcPage) bool { return len(p.Attachments)+len(p.History) > 0 })
}
