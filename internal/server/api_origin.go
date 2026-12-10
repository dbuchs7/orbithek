package server

import (
	"errors"
	"net/http"
	"net/url"
	"regexp"

	"github.com/dbuchs7/orbithek/internal/item"
)

// originRoutes lead from the place of an imported item in its source
// system — a wiki page's ID on its site, as the import keeps it (ADR-0023) — to the item, so links into a
// system that was switched off keep working: a web server on the old host
// name sends them here (ADR-draft-links-of-a-source-system-lead-to-its-imported-items).
// Both answer as the caller reads (D10): an origin nobody imported and an
// item the caller may not read are answered alike.
func originRoutes(d Deps) []Route {
	h := originHandlers{d: d}
	return []Route{
		{Method: http.MethodGet, Pattern: "/api/origins/{system}/{instance}/{id}", Summary: "The imported item of a place in a source system, as one reads it: system (as the import names it, ADR-0023), instance (the source's host name, such as wiki.example.com) and the object's ID there (a page ID of a wiki site); 404 alike for an origin nobody imported and an item one may not read (ADR-draft-links-of-a-source-system-lead-to-its-imported-items)", Handler: http.HandlerFunc(h.get), Response: originAnswer{}},
		{Method: http.MethodGet, Pattern: "/go/{system}/{instance}/{id}", Summary: "Where an old link of a source system leads: to the imported item when one is signed in and may read it, else to the page that signs one in and resolves it, or says it is not found (ADR-draft-links-of-a-source-system-lead-to-its-imported-items)", Access: Public, Handler: http.HandlerFunc(h.redirect)},
	}
}

type originHandlers struct{ d Deps }

// originAnswer is what GET /api/origins/{system}/{instance}/{id} answers.
type originAnswer struct {
	ID    string `json:"id"`
	Key   string `json:"key"`
	Title string `json:"title"`
	Space string `json:"space"`
}

// originPart bounds each part of an origin: a system name, a host name and
// an external ID are short and plain. Anything else is no origin and is
// answered as one nobody imported, before the store is asked.
var originPart = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._:-]{0,252}$`)

// resolve finds the item the request's origin names, as the caller reads it.
func (h originHandlers) resolve(r *http.Request) (item.Item, error) {
	system, instance, id := r.PathValue("system"), r.PathValue("instance"), r.PathValue("id")
	for _, p := range []string{system, instance, id} {
		if !originPart.MatchString(p) {
			return item.Item{}, item.ErrNotFound
		}
	}
	var it item.Item
	var err error
	h.d.DB.Read(func(s *item.Store) { it, err = s.As(who(r)).ByOrigin(system, instance, id) })
	return it, err
}

func (h originHandlers) get(w http.ResponseWriter, r *http.Request) {
	it, err := h.resolve(r)
	if errors.Is(err, item.ErrNotFound) {
		writeError(w, http.StatusNotFound, "no item was imported from this origin, or it is not yours to read")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, originAnswer{ID: string(it.ID), Key: it.Key, Title: it.Title, Space: it.Space})
}

// redirect sends an old link on. Signed in and allowed to read, the person
// goes straight to the item; otherwise to the page of the UI that signs
// them in, keeps the origin through it and resolves it, so a person who is
// not signed in learns nothing about the origin from the answer.
func (h originHandlers) redirect(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if _, signedIn := PrincipalFrom(r.Context()); signedIn {
		if it, err := h.resolve(r); err == nil {
			http.Redirect(w, r, "/#/item/"+url.PathEscape(it.Key), http.StatusFound)
			return
		}
	}
	q := url.Values{"system": {r.PathValue("system")}, "instance": {r.PathValue("instance")}, "id": {r.PathValue("id")}}
	http.Redirect(w, r, "/#/origin?"+q.Encode(), http.StatusFound)
}
