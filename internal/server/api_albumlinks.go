package server

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strconv"
	"time"

	"github.com/dbuchs7/orbithek/internal/audit"
	"github.com/dbuchs7/orbithek/internal/auth"
	"github.com/dbuchs7/orbithek/internal/budget"
	"github.com/dbuchs7/orbithek/internal/item"
	"github.com/dbuchs7/orbithek/internal/photo"
)

// Links that show an album folder or collection to people without an
// account (ADR-0295). A link is made by whoever may edit the folder and
// reads, at every request, as its maker reads: nothing the maker cannot
// read is shown, and what is shown is narrowed further, to pictures alone.
// The public routes are few and read-only, answer alike for a link that is
// unknown, ended or turned off, and give no file as it is stored.

// albumLinkRoutes are the routes of the album's links. Making and ending
// one are credential routes and no MCP tools (ADR-0012).
func albumLinkRoutes(h itemHandlers) []Route {
	return []Route{
		{Method: http.MethodGet, Pattern: "/api/album/links", Summary: "The links that show album folders to people without an account: one's own; with target, those to a folder or collection one may edit, whoever made them; with all=1, every link (administrators). enabled says whether the server offers links (OT_ALBUM_LINKS=on)", Handler: http.HandlerFunc(h.listAlbumLinks), Response: albumLinksAnswer{}},
		{Method: http.MethodPost, Pattern: "/api/album/links", Summary: "Make a link that shows an album folder or collection one may edit to whoever holds it, as one reads it oneself: target, name (the folder's when empty), days (1 to 365, 30 when left out), originals (whether the pictures' files may be fetched, without what they tell about themselves) and an optional password; answers the address once (refused unless OT_ALBUM_LINKS=on)", Handler: http.HandlerFunc(h.createAlbumLink), Request: newAlbumLinkRequest{}, Response: newAlbumLinkAnswer{}},
		{Method: http.MethodDelete, Pattern: "/api/album/links/{id}", Summary: "End a link to an album folder: its maker may, and administrators", Handler: http.HandlerFunc(h.revokeAlbumLink)},
		{Method: http.MethodGet, Pattern: "/s/{secret}", Summary: "The page of a link to an album folder (ADR-0295); nothing unless OT_ALBUM_LINKS=on", Access: Public, Handler: http.HandlerFunc(h.albumLinkPage)},
		{Method: http.MethodGet, Pattern: "/api/public/album/{secret}", Summary: "What a link to an album folder shows, by its secret: its name, when it ends and its pictures (id, video, original), offset and limit paging them; 401 with password when it wants its password", Access: Public, Handler: http.HandlerFunc(h.publicAlbum), Response: publicAlbumAnswer{}},
		{Method: http.MethodPost, Pattern: "/api/public/album/{secret}/unlock", Summary: "Give a link's password; the browser then keeps the proof of it as a cookie of that link", Access: Public, Handler: http.HandlerFunc(h.unlockPublicAlbum), Request: unlockAlbumLinkRequest{}},
		{Method: http.MethodGet, Pattern: "/api/public/album/{secret}/{file}/thumbnail", Summary: "A picture a link shows, scaled to edge (400 or 1600) pixels and made anew, so it tells nothing about itself", Access: Public, Handler: http.HandlerFunc(h.publicThumbnail)},
		{Method: http.MethodGet, Pattern: "/api/public/album/{secret}/{file}/original", Summary: "The file of a picture a link shows, where the link allows it, without what it tells about itself but its time and turn", Access: Public, Handler: http.HandlerFunc(h.publicOriginal)},
	}
}

// albumLinkJSON is a link as the API tells of it; never its secret.
type albumLinkJSON struct {
	ID string `json:"id"`
	// Target is the folder or collection, named as far as the caller
	// reads it (D10).
	Target    albumLinkTarget `json:"target"`
	Name      string          `json:"name"`
	Owner     string          `json:"owner"`
	Mine      bool            `json:"mine"`
	Originals bool            `json:"originals"`
	Password  bool            `json:"password"`
	Created   time.Time       `json:"created"`
	Expires   time.Time       `json:"expires"`
	// Opened is the day it was last opened; absent when never.
	Opened *time.Time `json:"opened,omitempty"`
}

type albumLinkTarget struct {
	ID    string `json:"id"`
	Key   string `json:"key,omitempty"`
	Title string `json:"title,omitempty"`
}

// albumLinksAnswer is what GET /api/album/links answers.
type albumLinksAnswer struct {
	Enabled bool            `json:"enabled"`
	Links   []albumLinkJSON `json:"links"`
}

// newAlbumLinkRequest is what POST /api/album/links takes.
type newAlbumLinkRequest struct {
	Target    string `json:"target"`
	Name      string `json:"name"`
	Days      int    `json:"days"`
	Originals bool   `json:"originals"`
	Password  string `json:"password"`
}

// newAlbumLinkAnswer is what POST /api/album/links answers: the link and,
// once, its address.
type newAlbumLinkAnswer struct {
	Link albumLinkJSON `json:"link"`
	URL  string        `json:"url"`
}

// unlockAlbumLinkRequest is what POST …/unlock takes.
type unlockAlbumLinkRequest struct {
	Password string `json:"password"`
}

// publicAlbumAnswer is what GET /api/public/album/{secret} answers.
type publicAlbumAnswer struct {
	Name     string          `json:"name"`
	Expires  time.Time       `json:"expires"`
	Total    int             `json:"total"`
	Next     int             `json:"next"`
	Pictures []publicPicture `json:"pictures"`
}

// publicPicture is a picture as a link tells of it: what names it within
// the link, whether it is a video, shown by its poster, and whether its
// file may be fetched.
type publicPicture struct {
	ID       item.ID `json:"id"`
	Video    bool    `json:"video,omitempty"`
	Original bool    `json:"original,omitempty"`
}

// linkJSON tells of links as the caller may know them.
func (h itemHandlers) linkJSON(x *item.Session, me auth.UserID, links []auth.AlbumLink) []albumLinkJSON {
	ids := make([]auth.UserID, 0, len(links))
	for _, l := range links {
		ids = append(ids, l.Owner)
	}
	names := h.d.DB.Accounts.Usernames(ids)
	out := []albumLinkJSON{}
	for _, l := range links {
		j := albumLinkJSON{ID: l.ID, Target: albumLinkTarget{ID: l.Target}, Name: l.Name, Owner: names[l.Owner], Mine: l.Owner == me,
			Originals: l.Originals, Password: l.Password, Created: l.Created, Expires: l.Expires}
		if it, err := x.Get(item.ID(l.Target)); err == nil {
			j.Target.Key, j.Target.Title = it.Key, it.Title
		}
		if !l.Opened.IsZero() {
			opened := l.Opened
			j.Opened = &opened
		}
		out = append(out, j)
	}
	return out
}

func (h itemHandlers) listAlbumLinks(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	me := auth.UserID(who(r))
	h.readStore(w, r, func(x *item.Session, s *item.Store) (any, error) {
		var links []auth.AlbumLink
		switch target := q.Get("target"); {
		case q.Get("all") == "1":
			if err := h.isAdmin(s, r); err != nil {
				return nil, err
			}
			links = h.d.DB.Accounts.AlbumLinks("")
		case target != "":
			it, err := resolveItem(x, target)
			if err != nil {
				return nil, err
			}
			if !x.CanEdit(it.ID) {
				return nil, fmt.Errorf("%w: only who may change %s sees its links", item.ErrForbidden, it.Key)
			}
			for _, l := range h.d.DB.Accounts.AlbumLinks("") {
				if l.Target == string(it.ID) {
					links = append(links, l)
				}
			}
		default:
			links = h.d.DB.Accounts.AlbumLinks(me)
		}
		return albumLinksAnswer{Enabled: h.d.AlbumLinks, Links: h.linkJSON(x, me, links)}, nil
	})
}

func (h itemHandlers) createAlbumLink(w http.ResponseWriter, r *http.Request) {
	var req newAlbumLinkRequest
	if !decode(w, r, &req) {
		return
	}
	if !h.d.AlbumLinks {
		writeError(w, http.StatusForbidden, "links to album folders are turned off on this server")
		return
	}
	var it item.Item
	var err error
	h.d.DB.Read(func(s *item.Store) {
		x := s.As(who(r))
		if it, err = resolveItem(x, req.Target); err != nil {
			return
		}
		switch {
		case it.Presence != item.Live || (it.Type != item.FolderType && it.Type != item.CollectionType):
			err = fmt.Errorf("%w: %s is no folder or collection of the album", item.ErrValidation, it.Key)
		case !x.CanEdit(it.ID):
			err = fmt.Errorf("%w: only who may change %s makes a link to it", item.ErrForbidden, it.Key)
		}
	})
	if err != nil {
		h.fail(w, err)
		return
	}
	me := auth.UserID(who(r))
	link, secret, err := h.d.DB.Accounts.NewAlbumLink(me, string(it.ID), cmp.Or(req.Name, it.Title), req.Days, req.Originals, req.Password)
	switch {
	case errors.Is(err, auth.ErrInvalid):
		writeError(w, http.StatusBadRequest, err.Error())
		return
	case err != nil:
		h.log.Warn("album link not made", "err", err)
		writeError(w, http.StatusInternalServerError, "the link was not made")
		return
	}
	h.d.DB.Audit.Record(audit.Entry{Event: audit.AlbumLinkCreated, Actor: who(r), Addr: clientAddr(r),
		Detail: map[string]string{"link": link.ID, "target": string(it.ID), "expires": link.Expires.Format(time.DateOnly), "originals": strconv.FormatBool(link.Originals), "password": strconv.FormatBool(link.Password)}})
	var out []albumLinkJSON
	h.d.DB.Read(func(s *item.Store) { out = h.linkJSON(s.As(who(r)), me, []auth.AlbumLink{link}) })
	writeJSON(w, http.StatusCreated, newAlbumLinkAnswer{Link: out[0], URL: origin(r) + "/s/" + secret})
}

func (h itemHandlers) revokeAlbumLink(w http.ResponseWriter, r *http.Request) {
	admin := false
	h.d.DB.Read(func(s *item.Store) { admin = h.isAdmin(s, r) == nil })
	link, err := h.d.DB.Accounts.RevokeAlbumLink(auth.UserID(who(r)), r.PathValue("id"), admin)
	switch {
	case errors.Is(err, auth.ErrNotFound):
		writeError(w, http.StatusNotFound, "no such link")
		return
	case err != nil:
		h.log.Warn("album link not ended", "err", err)
		writeError(w, http.StatusInternalServerError, "the link was not ended")
		return
	}
	h.d.DB.Audit.Record(audit.Entry{Event: audit.AlbumLinkRevoked, Actor: who(r), Addr: clientAddr(r), Detail: map[string]string{"link": link.ID, "target": link.Target}})
	w.WriteHeader(http.StatusNoContent)
}

// endLinksTo ends the links to items that went to the trash, and records
// it; a folder restored later has none.
func (h itemHandlers) endLinksTo(r *http.Request, ids []item.ID) {
	if len(ids) == 0 {
		return
	}
	targets := make([]string, len(ids))
	for i, id := range ids {
		targets[i] = string(id)
	}
	n, err := h.d.DB.Accounts.RevokeAlbumLinksTo(auth.UserID(who(r)), targets...)
	if err != nil {
		h.log.Warn("album links of a trashed folder not ended", "err", err)
		return
	}
	if n > 0 {
		h.d.DB.Audit.Record(audit.Entry{Event: audit.AlbumLinkRevoked, Actor: who(r), Addr: clientAddr(r), Detail: map[string]string{"target": targets[0], "links": strconv.Itoa(n), "why": "trash"}})
	}
}

// --- the public side ------------------------------------------------------

// albumLinkCookie names the cookie that keeps the proof of a link's password.
const albumLinkCookie = "ot_album_link"

// noLink answers as an unknown link is answered.
func noLink(w http.ResponseWriter) { writeError(w, http.StatusNotFound, "no such link") }

// publicHeaders keep a link's answers out of search engines and caches
// others share.
func publicHeaders(w http.ResponseWriter) {
	w.Header().Set("X-Robots-Tag", "noindex, nofollow")
	w.Header().Set("Cache-Control", "private, no-store")
}

// openLink answers the link of a public request, or answers the request
// itself: 404 for a link that is unknown, ended or turned off, 401 for one
// that wants its password, 429 while wrong passwords are counted against
// the caller.
func (h itemHandlers) openLink(w http.ResponseWriter, r *http.Request, password string) (auth.AlbumLink, bool) {
	publicHeaders(w)
	if !h.d.AlbumLinks {
		noLink(w)
		return auth.AlbumLink{}, false
	}
	proof := ""
	if c, err := r.Cookie(albumLinkCookie); err == nil {
		proof = c.Value
	}
	link, err := h.d.DB.Accounts.OpenAlbumLink(r.PathValue("secret"), password, proof, clientAddr(r))
	var throttled *auth.ThrottledError
	switch {
	case errors.As(err, &throttled):
		w.Header().Set("Retry-After", strconv.Itoa(int(throttled.Wait.Seconds())+1))
		writeError(w, http.StatusTooManyRequests, "too many wrong passwords; try again later")
		return auth.AlbumLink{}, false
	case errors.Is(err, auth.ErrLinkPassword):
		writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "this link needs its password", "password": true})
		return auth.AlbumLink{}, false
	case err != nil:
		noLink(w)
		return auth.AlbumLink{}, false
	}
	return link, true
}

// linkPictures are the pictures a link shows, as its maker reads its
// folder or collection now, in the order of its slides: the newest version
// of each file, never a protected one (ADR-0160), and of an entry of a
// file share only one the server holds a preview of. ok is false when the
// maker no longer reads the target, or it is no live folder or collection.
func (h itemHandlers) linkPictures(x *item.Session, link auth.AlbumLink) (pictures []item.Picture, ok bool) {
	it, err := x.Get(item.ID(link.Target))
	if err != nil || it.Presence != item.Live {
		return nil, false
	}
	f := albumFilter{slides: true}
	switch it.Type {
	case item.FolderType:
		f.folder = it.ID
	case item.CollectionType:
		_, rule, err := x.Collection(it.ID)
		if err != nil {
			return nil, false
		}
		f.inRule, f.collection = rule.Matches, it.ID
	default:
		return nil, false
	}
	withSlideRanks(x, &f)
	for _, st := range albumStacks(x, f) {
		p := st[0]
		if x.FileProtected(p.Item.ID, p.Attachment.ID) || (p.Attachment.Linked() && !h.d.DB.HasPreview(p.Item.ID, p.Attachment.ID)) {
			continue
		}
		pictures = append(pictures, p)
	}
	return pictures, true
}

// originalTypes are the formats a link gives a picture's file in: those
// the server removes from what they tell about themselves.
var originalTypes = map[string]bool{"image/jpeg": true, "image/png": true, "image/webp": true}

// givesOriginal reports whether a link gives a picture's file: it allows
// originals, and the file is a picture of the server's own in a format it
// can bare.
func givesOriginal(link auth.AlbumLink, a item.Attachment) bool {
	return link.Originals && originalTypes[a.Type] && !a.Linked()
}

// linkPicture finds one picture a link shows.
func (h itemHandlers) linkPicture(r *http.Request, link auth.AlbumLink) (item.Picture, bool) {
	var found item.Picture
	ok := false
	h.d.DB.Read(func(s *item.Store) {
		pictures, live := h.linkPictures(s.As(string(link.Owner)), link)
		if !live {
			return
		}
		want := item.ID(r.PathValue("file"))
		if i := slices.IndexFunc(pictures, func(p item.Picture) bool { return p.Attachment.ID == want }); i >= 0 {
			found, ok = pictures[i], true
		}
	})
	return found, ok
}

func (h itemHandlers) albumLinkPage(w http.ResponseWriter, r *http.Request) {
	publicHeaders(w)
	if !h.d.AlbumLinks || !h.d.DB.Accounts.AlbumLinkKnown(r.PathValue("secret")) {
		http.NotFound(w, r)
		return
	}
	http.ServeFileFS(w, r, h.d.UI, "linkpage.html")
}

func (h itemHandlers) publicAlbum(w http.ResponseWriter, r *http.Request) {
	link, ok := h.openLink(w, r, "")
	if !ok {
		return
	}
	q := r.URL.Query()
	offset, limit := 0, 60
	if v := q.Get("offset"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 {
			writeError(w, http.StatusBadRequest, "offset must be a number from 0")
			return
		}
		offset = n
	}
	if v := q.Get("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > albumLimit {
			writeError(w, http.StatusBadRequest, fmt.Sprintf("limit must be from 1 to %d", albumLimit))
			return
		}
		limit = n
	}
	var pictures []item.Picture
	live := false
	h.d.DB.Read(func(s *item.Store) { pictures, live = h.linkPictures(s.As(string(link.Owner)), link) })
	if !live {
		noLink(w)
		return
	}
	offset = min(offset, len(pictures))
	out := publicAlbumAnswer{Name: link.Name, Expires: link.Expires, Total: len(pictures), Pictures: []publicPicture{}}
	for _, p := range pictures[offset:min(offset+limit, len(pictures))] {
		out.Pictures = append(out.Pictures, publicPicture{ID: p.Attachment.ID, Video: albumVideo(p.Attachment), Original: givesOriginal(link, p.Attachment)})
	}
	if offset+limit < len(pictures) {
		out.Next = offset + limit
	}
	writeJSON(w, http.StatusOK, out)
}

func (h itemHandlers) unlockPublicAlbum(w http.ResponseWriter, r *http.Request) {
	var req unlockAlbumLinkRequest
	if !decode(w, r, &req) {
		return
	}
	if req.Password == "" {
		publicHeaders(w)
		writeError(w, http.StatusBadRequest, "a password is needed")
		return
	}
	if _, ok := h.openLink(w, r, req.Password); !ok {
		return
	}
	secret := r.PathValue("secret")
	// The proof is kept for this link's own addresses only, and for a
	// while: twelve hours, after which the password is asked again.
	http.SetCookie(w, &http.Cookie{Name: albumLinkCookie, Value: h.d.DB.Accounts.LinkProof(secret), Path: "/api/public/album/" + secret, MaxAge: 12 * 60 * 60,
		HttpOnly: true, SameSite: http.SameSiteStrictMode, Secure: isSecure(r)})
	w.WriteHeader(http.StatusNoContent)
}

func (h itemHandlers) publicThumbnail(w http.ResponseWriter, r *http.Request) {
	link, ok := h.openLink(w, r, "")
	if !ok {
		return
	}
	edge, ok := thumbnailEdges[cmp.Or(r.URL.Query().Get("edge"), "400")]
	if !ok {
		writeError(w, http.StatusBadRequest, "edge is 400 or 1600")
		return
	}
	pic, ok := h.linkPicture(r, link)
	if !ok {
		noLink(w)
		return
	}
	a := pic.Attachment
	turn := ""
	if a.Photo != nil && a.Photo.OrientationManual {
		turn = "-o" + strconv.Itoa(a.Photo.Orientation)
	}
	p := h.photos()
	key := string(a.ID) + ":" + strconv.Itoa(edge) + turn
	data, kind, hit := p.thumbs.get(key)
	if !hit {
		var err error
		// A picture that cannot be scaled is not given as it is stored:
		// the link shows nothing of it.
		if data, kind, err = h.makeThumbnail(r.Context(), p, pic.Item.ID, a, edge); err != nil {
			noLink(w)
			return
		}
		p.thumbs.put(key, kind, data)
	}
	hd := w.Header()
	hd.Set("Content-Type", kind)
	hd.Set("X-Content-Type-Options", "nosniff")
	hd.Set("Content-Security-Policy", "default-src 'none'; sandbox")
	hd.Set("Cache-Control", "private, max-age=3600")
	hd.Set("Content-Length", strconv.Itoa(len(data)))
	w.WriteHeader(http.StatusOK)
	w.Write(data)
}

// errTellsItself refuses a file that still tells about itself once what
// it tells was removed.
var errTellsItself = errors.New("the file still tells about itself")

// bareOriginal reads a picture's file and removes what it tells about
// itself (photo.StripMetadata), then writes back the time it was taken
// and how it is turned, which a viewer needs. A file that still tells a
// place or a camera afterwards is refused, never given.
func (h itemHandlers) bareOriginal(id item.ID, a item.Attachment) ([]byte, error) {
	if a.Size > budget.Get().AttachmentBytes {
		return nil, errTooLargeBare
	}
	c, err := h.d.DB.OpenAttachment(id, a.ID)
	if err != nil {
		return nil, err
	}
	defer c.Close()
	data, err := io.ReadAll(io.LimitReader(c, a.Size+1))
	if err != nil {
		return nil, err
	}
	out := photo.StripMetadata(data, a.Type)
	if a.Photo != nil {
		if a.Photo.Taken != "" {
			if with, ok := photo.SetTaken(out, a.Type, a.Photo.Taken, a.Photo.Offset); ok {
				out = with
			}
		}
		if o := storedOrientation(a); o > 1 {
			if with, ok := photo.SetOrientation(out, a.Type, o); ok {
				out = with
			}
		}
	}
	if m := photo.Read(bytes.NewReader(out), a.Type); m.Lat != nil || m.Lon != nil || m.Make != "" || m.Model != "" || m.Lens != "" {
		return nil, errTellsItself
	}
	return out, nil
}

// errTooLargeBare refuses a file larger than a picture may be.
var errTooLargeBare = errors.New("the file is too large to give out bare")

// originalNames are the extensions a link names a picture's file with;
// the file's own name, which a person chose, is not told.
var originalNames = map[string]string{"image/jpeg": ".jpg", "image/png": ".png", "image/webp": ".webp"}

func (h itemHandlers) publicOriginal(w http.ResponseWriter, r *http.Request) {
	link, ok := h.openLink(w, r, "")
	if !ok {
		return
	}
	pic, ok := h.linkPicture(r, link)
	if !ok || !givesOriginal(link, pic.Attachment) {
		noLink(w)
		return
	}
	data, err := h.bareOriginal(pic.Item.ID, pic.Attachment)
	if err != nil {
		h.log.Warn("a link's original not given", "attachment", pic.Attachment.ID, "err", err)
		noLink(w)
		return
	}
	a := pic.Attachment
	hd := w.Header()
	hd.Set("Content-Type", a.Type)
	hd.Set("X-Content-Type-Options", "nosniff")
	hd.Set("Content-Security-Policy", "default-src 'none'; sandbox")
	hd.Set("Content-Disposition", fmt.Sprintf(`attachment; filename="picture-%s%s"`, string(a.ID)[:8], originalNames[a.Type]))
	hd.Set("Content-Length", strconv.Itoa(len(data)))
	w.WriteHeader(http.StatusOK)
	w.Write(data)
}
