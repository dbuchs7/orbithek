package item

import (
	"cmp"
	"maps"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Attachment is a file attached to an item (ADR-0045). Its content lives
// outside the event log, encrypted with the item's key; the log holds what
// describes it. Name, Type and SHA256 are content, sealed like a title.
type Attachment struct {
	ID     ID
	Name   string
	Type   string // the media type detected from the content
	Size   int64
	SHA256 string
	// Source names the file this one was made from (ADR-0055): a copy of
	// another item's file, or a new version of a file of the same item. It
	// is content, sealed with the rest.
	Source *Source `json:",omitempty"`
	// Labels are the picture's own labels (ADR-0090): they narrow the
	// album and are no labels of the item, so no kanban or label board
	// shows them. They are content, sealed with the rest.
	Labels []string `json:",omitempty"`
	// Retention is the rule of the file's versions (ADR-0104), kept on its
	// first version; nil follows the album's default. It is content,
	// sealed with the rest.
	Retention *Retention `json:",omitempty"`
	// Notes are the speaker's notes of a picture shown as a slide
	// (ADR-0176), kept on its first version so every version of a drawing
	// shares them. They are content, sealed with the rest.
	Notes string `json:",omitempty"`
	// Photo is what a picture tells about itself (ADR-0177): capture
	// time, place and camera. It is content, sealed with the rest.
	Photo *Photo `json:",omitempty"`
	// Fingerprint is how a picture looks, as 16 hexadecimal digits
	// (ADR-0196): the server makes it when it stores the picture, and the
	// album finds pictures that look the same by it. Empty for a file
	// without one. It is content, sealed with the rest.
	Fingerprint string `json:",omitempty"`
	// Faces are the faces found on this version of a picture and the
	// persons named on them (ADR-0194); FacesSeen says it was searched
	// for faces, also when none were found. They are content, sealed with
	// the rest.
	Faces     []Face `json:",omitempty"`
	FacesSeen bool   `json:",omitempty"`
	// AsGiven tells AddAttachment that the server stored a copy of a photo
	// as its source is given to the copier: without the place its uploader
	// keeps from them (ADR-0178) or a place set by hand replaces
	// (ADR-0181), or with the time set by hand written into it
	// (ADR-0198), so the copy's content differs from its source's. It is
	// never persisted.
	AsGiven bool `json:"-"`
	// Share names where the original of an entry of a file share lies
	// (ADR-0197); nil for every other file. It is content, sealed with
	// the rest.
	Share *ShareFile `json:",omitempty"`
	// FromPreview tells AddAttachment that the server stored the preview
	// of an entry of a file share as a copy's content (ADR-0197), so the
	// copy's content differs from its source's. It is never persisted.
	FromPreview bool `json:"-"`
	// Edited tells AddAttachment that the file is a picture of its item
	// edited in the browser (cut, turned, mirrored or its colours
	// changed) and uploaded as a new version of the version Source names
	// (ADR-draft-pictures-edited-as-new-versions): it takes that
	// version's photo data as the editor sees it, since the browser
	// writes none into the file. It is never persisted.
	Edited bool `json:"-"`
	// Move is set on the events of a move only (ADR-0188), never kept
	// on the file.
	Move *Move `json:",omitempty"`
	// Author and Created come from the event that added it.
	Author  string `json:"-"`
	Created int64  `json:"-"` // Unix seconds
	Deleted bool   `json:"-"`
}

// Move is what the events of a move tell besides the file (ADR-0188).
// AttachmentMovedIn names the item a version came from and who added it
// there, when, and whether it is a deleted version, which still links its
// stack; it is sealed with the rest of the file. AttachmentMovedOut names
// the item it went to, and holds no content.
type Move struct {
	From    ID     `json:"from,omitempty"`
	To      ID     `json:"to,omitempty"`
	Author  string `json:"author,omitempty"`
	Created int64  `json:"created,omitempty"`
	Deleted bool   `json:"deleted,omitempty"`
}

// Source is where a file came from: a file of the same item for a new
// version (a drawing edited again), of another item for a copy.
type Source struct {
	Item       ID
	Attachment ID
}

var (
	itemIDRE       = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)
	attachmentIDRE = regexp.MustCompile(`^[0-9a-f]{32}$`)
	sha256RE       = regexp.MustCompile(`^[0-9a-f]{64}$`)
	fingerprintRE  = regexp.MustCompile(`^[0-9a-f]{16}$`)
)

// ValidItemID reports whether s has the form of an item ID, so storage
// can use it as a directory name.
func ValidItemID(s string) bool { return itemIDRE.MatchString(s) }

// ValidAttachmentID reports whether s can name an attachment, so storage
// can use it as a file name.
func ValidAttachmentID(s string) bool { return attachmentIDRE.MatchString(s) }

// checkAttachmentName refuses names that are empty, too long, or hold
// control characters or path separators.
func checkAttachmentName(name string) error {
	if strings.TrimSpace(name) == "" || utf8.RuneCountInString(name) > 255 ||
		strings.ContainsAny(name, `/\`) || strings.IndexFunc(name, unicode.IsControl) >= 0 {
		return invalid("file name %q: 1 to 255 characters, no slashes or control characters", name)
	}
	return nil
}

func (it *Item) attachment(id ID) (*Attachment, bool) {
	for i := range it.Attachments {
		if it.Attachments[i].ID == id {
			return &it.Attachments[i], true
		}
	}
	return nil, false
}

// AddAttachment records a file stored for a live item. The caller has
// stored its content under a.ID.
func (s *Store) AddAttachment(actor string, id ID, a Attachment) (Attachment, error) {
	it, err := s.live(id)
	if err != nil {
		return Attachment{}, err
	}
	switch {
	case !ValidAttachmentID(string(a.ID)):
		return Attachment{}, invalid("attachment ID %q", a.ID)
	case a.Size < 0 || !sha256RE.MatchString(a.SHA256) || strings.TrimSpace(a.Type) == "":
		return Attachment{}, invalid("attachment %s: size, type and SHA-256 are required", a.ID)
	}
	if err := checkAttachmentName(a.Name); err != nil {
		return Attachment{}, err
	}
	if _, dup := it.attachment(a.ID); dup {
		return Attachment{}, invalid("attachment %s exists", a.ID)
	}
	if a.Source != nil && (!ValidItemID(string(a.Source.Item)) || !ValidAttachmentID(string(a.Source.Attachment))) {
		return Attachment{}, invalid("attachment %s: source %v", a.ID, *a.Source)
	}
	if err := checkPhoto(a.Photo); err != nil {
		return Attachment{}, err
	}
	if a.Fingerprint != "" && !fingerprintRE.MatchString(a.Fingerprint) {
		return Attachment{}, invalid("attachment %s: the fingerprint must be 16 hexadecimal digits", a.ID)
	}
	rec := Attachment{ID: a.ID, Name: a.Name, Type: a.Type, Size: a.Size, SHA256: a.SHA256, Source: a.Source, Photo: a.Photo, Fingerprint: a.Fingerprint}
	if err := s.record(actor, Event{Kind: AttachmentAdded, Item: id, Attachment: &rec}); err != nil {
		return Attachment{}, err
	}
	got, _ := s.items[id].attachment(a.ID)
	return *got, nil
}

// DeleteAttachment removes a file from a live item. Its content is
// destroyed once the deletion is recorded (ADR-0045).
func (s *Store) DeleteAttachment(actor string, id, attachment ID) error {
	it, err := s.live(id)
	if err != nil {
		return err
	}
	if a, ok := it.attachment(attachment); !ok || a.Deleted {
		return notFound("attachment %s of item %s", attachment, id)
	}
	return s.record(actor, Event{Kind: AttachmentDeleted, Item: id, Attachment: &Attachment{ID: attachment}})
}

func (s *Store) applyAttachment(e Event, touch func(...ID)) {
	it := s.items[e.Item]
	touch(it.ID)
	if e.Attachment == nil { // erased with its item (ADR-0026)
		return
	}
	switch e.Kind {
	case AttachmentAdded:
		a := *e.Attachment
		a.Author, a.Created = e.Actor, e.At.Unix()
		it.Attachments = append(it.Attachments, a)
		// A copy of a protected file, made with its item and so with the
		// same protection, is protected from its first moment on, before
		// a block shows it (ADR-0160).
		if src := a.Source; src != nil && src.Item != it.ID && s.items[src.Item] != nil {
			if sec, ok := s.items[src.Item].fileSecret(src.Attachment); ok {
				if _, kept := it.secret(sec); kept {
					it.secretFiles = maps.Clone(it.secretFiles)
					if it.secretFiles == nil {
						it.secretFiles = map[ID]ID{}
					}
					it.secretFiles[a.ID] = sec
				}
			}
		}
	case AttachmentDeleted:
		if a, ok := it.attachment(e.Attachment.ID); ok {
			// The source stays, so later versions still trace back through
			// a deleted one (ADR-0055); it names files, not their content.
			// So does the rule of the versions, which the first one holds
			// (ADR-0104).
			// So do the notes, which the first one holds as well (ADR-0176):
			// the newer versions still show them.
			*a = Attachment{ID: a.ID, Source: a.Source, Retention: a.Retention, Notes: a.Notes, Author: a.Author, Created: a.Created, Deleted: true}
		}
	case AttachmentLabelled:
		if a, ok := it.attachment(e.Attachment.ID); ok {
			a.Labels = slices.Clone(e.Attachment.Labels)
		}
	case AttachmentNotesSet:
		if a, ok := it.attachment(e.Attachment.ID); ok {
			a.Notes = e.Attachment.Notes
		}
	case AttachmentFacesSet:
		if a, ok := it.attachment(e.Attachment.ID); ok {
			a.Faces, a.FacesSeen = slices.Clone(e.Attachment.Faces), e.Attachment.FacesSeen
		}
	case AttachmentRenamed:
		// Every version of the file takes the name, deleted ones aside,
		// whose names are gone (ADR-0180).
		for i := range it.Attachments {
			if a := &it.Attachments[i]; !a.Deleted && firstVersion(it, *a) == e.Attachment.ID {
				a.Name = e.Attachment.Name
			}
		}
	case AttachmentMovedIn:
		// The version arrives as it was, with who added it and when, so a
		// place kept to its uploader stays theirs (ADR-0178).
		a := *e.Attachment
		if m := a.Move; m != nil {
			a.Author, a.Created, a.Deleted = m.Author, m.Created, m.Deleted
		}
		a.Move = nil
		it.Attachments = append(it.Attachments, a)
	case AttachmentMovedOut:
		it.Attachments = slices.DeleteFunc(it.Attachments, func(a Attachment) bool { return a.ID == e.Attachment.ID })
		// Copies of the file in other items find their original where it
		// went (ADR-0055, ADR-0188).
		if e.Attachment.Move != nil {
			if s.moved == nil {
				s.moved = map[ID]ID{}
			}
			s.moved[e.Attachment.ID] = e.Attachment.Move.To
		}
	case AttachmentPlaceSet, AttachmentTakenSet, AttachmentTurned:
		if a, ok := it.attachment(e.Attachment.ID); ok && e.Attachment.Photo != nil {
			p := *e.Attachment.Photo
			a.Photo = &p
		}
	case AttachmentLinked, AttachmentRelinked, AttachmentWithdrawn, AttachmentRestored:
		s.applyShareFile(it, e)
	case AttachmentRetentionSet:
		if a, ok := it.attachment(e.Attachment.ID); ok {
			if r := e.Attachment.Retention; r != nil {
				c := *r
				a.Retention = &c
			} else {
				a.Retention = nil
			}
		}
	}
}

// LiveAttachments returns the attachments of every item that are not
// deleted, by item, so storage can tell which stored files are still
// needed.
func (s *Store) LiveAttachments() map[ID][]ID {
	out := map[ID][]ID{}
	for _, it := range s.items {
		for _, a := range it.Attachments {
			if !a.Deleted {
				out[it.ID] = append(out[it.ID], a.ID)
			}
		}
	}
	return out
}

// --- sessions ---------------------------------------------------------------

// Attachments returns the attachments of a readable item that are not
// deleted, oldest first.
func (x *Session) Attachments(id ID) ([]Attachment, error) {
	it, err := x.readable(id)
	if err != nil {
		return nil, err
	}
	// The files of protected blocks are listed to their readers only
	// (ADR-0160).
	out := slices.DeleteFunc(slices.Clone(it.Attachments), func(a Attachment) bool { return a.Deleted || !x.s.readsFile(x.who, it, a.ID) })
	for i := range out {
		out[i] = seenBy(x.who, out[i])
	}
	return out, nil
}

// Attachment returns one attachment of a readable item.
func (x *Session) Attachment(id, attachment ID) (Attachment, error) {
	it, err := x.readable(id)
	if err != nil {
		return Attachment{}, err
	}
	a, ok := it.attachment(attachment)
	if !ok || a.Deleted || !x.s.readsFile(x.who, it, attachment) {
		return Attachment{}, notFound("attachment %s of item %s", attachment, id)
	}
	return seenBy(x.who, *a), nil
}

// CanAttach reports whether the principal may add files to an item, so a
// caller can refuse before storing a file nobody may record.
func (x *Session) CanAttach(id ID) error {
	it, err := x.editable(id)
	if err != nil {
		return err
	}
	if it.Presence != Live {
		return invalid("item %s is %s", it.Key, it.Presence)
	}
	return nil
}

// AddAttachment records a stored file on an item the principal may edit.
// A source must be a file the principal may read; a copy from another item
// must have its content, so a mark of origin cannot be made up (ADR-0055).
func (x *Session) AddAttachment(id ID, a Attachment) (Attachment, error) {
	if err := x.CanAttach(id); err != nil {
		return Attachment{}, err
	}
	if a.Source != nil {
		src, err := x.readable(a.Source.Item)
		if err != nil {
			return Attachment{}, err
		}
		from, ok := src.attachment(a.Source.Attachment)
		if !ok || (a.Source.Item != id && from.Deleted) || !x.s.readsFile(x.who, src, a.Source.Attachment) {
			return Attachment{}, notFound("attachment %s of item %s", a.Source.Attachment, a.Source.Item)
		}
		// An entry of a file share gets no new version here: the share is
		// the master (ADR-0197).
		if a.Source.Item == id {
			if err := onShare(from); err != nil {
				return Attachment{}, err
			}
		}
		// A copy of an entry of a file share is its preview, an ordinary
		// file, which the server made (ADR-0197).
		if a.FromPreview != from.Linked() {
			return Attachment{}, invalid("a copy of %s must have its content", a.Source.Attachment)
		}
		// A copy of a photo given to the copier other than as stored has
		// the content as given, which the server made (ADR-0178, ADR-0198).
		if a.Source.Item != id && from.SHA256 != a.SHA256 && !(a.AsGiven && fileAsGiven(x.who, *from)) && !a.FromPreview {
			return Attachment{}, invalid("a copy of %s must have its content", a.Source.Attachment)
		}
		// An edited picture is a new version that takes the photo data
		// of the version it was edited from, as the editor sees it
		// (ADR-draft-pictures-edited-as-new-versions).
		if a.Edited {
			if a.Source.Item != id {
				return Attachment{}, invalid("an edited picture is a new version of a picture of the same item")
			}
			a.Photo = editedPhoto(seenBy(x.who, *from).Photo, a.Photo)
			if err := x.copiesProtection(src, a.Source.Attachment, id); err != nil {
				return Attachment{}, err
			}
			return x.s.AddAttachment(x.who, id, a)
		}
		// A copy takes over a place set by hand on its original, as far as
		// the copier may know it (ADR-0181).
		if from.Photo != nil && from.Photo.PlaceManual && !placeHidden(x.who, *from) {
			var p Photo
			if a.Photo != nil {
				p = *a.Photo
			}
			p.Lat, p.Lon, p.Alt, p.PlaceName, p.PlaceManual = from.Photo.Lat, from.Photo.Lon, nil, from.Photo.PlaceName, true
			a.Photo = &p
		}
		// A copy takes over a time set by hand on its original (ADR-0198).
		if from.Photo != nil && from.Photo.TakenManual {
			var p Photo
			if a.Photo != nil {
				p = *a.Photo
			}
			p.Taken, p.Offset, p.TakenManual = from.Photo.Taken, from.Photo.Offset, true
			a.Photo = &p
		}
		// A copy takes over a turn by hand on its original
		// (ADR-0231): its file, as given or as
		// stored, is shown as the original is.
		if from.Photo != nil && from.Photo.OrientationManual {
			var p Photo
			if a.Photo != nil {
				p = *a.Photo
			}
			p.Orientation, p.OrientationManual = from.Photo.Orientation, true
			a.Photo = &p
		}
		// A copy keeps its place as private as its original's.
		if from.Photo != nil && from.Photo.PlacePrivate && a.Photo.HasPlace() {
			p := *a.Photo
			p.PlacePrivate = true
			a.Photo = &p
		}
		if err := x.copiesProtection(src, a.Source.Attachment, id); err != nil {
			return Attachment{}, err
		}
	}
	return x.s.AddAttachment(x.who, id, a)
}

// copiesProtection refuses a copy of a protected file into another item
// unless that item carries the same protection, as a copy of the whole
// item does (CopySecrets): a protected picture never leaves its protection
// through a copy (ADR-0160).
func (x *Session) copiesProtection(src *Item, file, to ID) error {
	sec, ok := src.fileSecret(file)
	if !ok || src.ID == to {
		return nil
	}
	if t := x.s.items[to]; t != nil {
		if _, kept := t.secret(sec); kept {
			return nil
		}
	}
	return forbidden("the file is protected in %s; a copy would leave its protection, so it is copied only with its item", src.Key)
}

// FileOrigin is where a copied file came from, as its reader may know it.
type FileOrigin struct {
	// Readable is false when the source item is gone or not readable by
	// the principal; nothing else is told then.
	Readable bool
	Item     Item
	// Attachment is the file copied, the very version of it.
	Attachment ID
	// Latest is the newest version of the source file in its item, when it
	// is newer than the one copied (a drawing edited since).
	Latest *Attachment
}

// FileOrigin returns where a copied file of a readable item came from, and
// whether its source has a newer version. ok is false for a file that is
// no copy.
func (x *Session) FileOrigin(id, attachment ID) (o FileOrigin, ok bool, err error) {
	it, err := x.readable(id)
	if err != nil {
		return FileOrigin{}, false, err
	}
	a, found := it.attachment(attachment)
	if !found || a.Deleted || !x.s.readsFile(x.who, it, attachment) {
		return FileOrigin{}, false, notFound("attachment %s of item %s", attachment, id)
	}
	// A version made in the same item leads back to the copy it began as.
	for seen := 0; a.Source != nil && a.Source.Item == id && seen < len(it.Attachments); seen++ {
		prev, found := it.attachment(a.Source.Attachment)
		if !found {
			break
		}
		a = prev
	}
	if a.Source == nil || a.Source.Item == id {
		return FileOrigin{}, false, nil
	}
	// An original moved since is followed to its new item (ADR-0188).
	src, err := x.readable(x.s.sourceItem(*a.Source))
	// An original protected now is told to its readers only (ADR-0160).
	if err != nil || src.Presence != Live || !x.s.readsFile(x.who, src, a.Source.Attachment) {
		return FileOrigin{}, true, nil
	}
	o = FileOrigin{Readable: true, Item: Item{ID: src.ID, Key: src.Key, Title: src.Title, Space: src.Space, Type: src.Type}, Attachment: a.Source.Attachment}
	if latest := latestVersion(src, a.Source.Attachment); latest != nil && latest.ID != a.Source.Attachment && x.s.readsFile(x.who, src, latest.ID) {
		l := seenBy(x.who, *latest)
		o.Latest = &l
	}
	return o, true, nil
}

// latestVersion follows the versions of a file within its item and returns
// the newest that is not deleted, or nil.
func latestVersion(it *Item, from ID) *Attachment {
	family := map[ID]bool{from: true}
	for grew := true; grew; {
		grew = false
		for _, a := range it.Attachments {
			if !family[a.ID] && a.Source != nil && a.Source.Item == it.ID && family[a.Source.Attachment] {
				family[a.ID], grew = true, true
			}
		}
	}
	var latest *Attachment
	for i := range it.Attachments {
		a := &it.Attachments[i]
		if family[a.ID] && !a.Deleted && (latest == nil || a.Created >= latest.Created) {
			latest = a
		}
	}
	return latest
}

// DeleteAttachment removes a file from an item the principal may edit.
func (x *Session) DeleteAttachment(id, attachment ID) error {
	it, err := x.editable(id)
	if err != nil {
		return err
	}
	// A protected file is not destroyed by one who cannot see it.
	if !x.s.readsFile(x.who, it, attachment) {
		return notFound("attachment %s of item %s", attachment, id)
	}
	if a, ok := it.attachment(attachment); ok {
		if err := onShare(a); err != nil {
			return err
		}
	}
	return x.s.DeleteAttachment(x.who, id, attachment)
}

// Picture is a file of a readable item, as the album lists it (ADR-0054).
type Picture struct {
	// Item is the picture's item: its identity, place and labels.
	Item       Item
	Attachment Attachment
	// Used: the item's body shows it. Editable: the principal may edit the
	// item, so delete the picture or label it (ADR-0090).
	Used, Editable bool
	// First is the first version of the file in its item (ADR-0103): a
	// file edited again, e.g. a drawing, names the one it was made from,
	// and all versions of one file share First. A file that is no new
	// version is its own First. Deleted versions still link the chain.
	First ID
	// Retention is the rule of the file's versions, set on its first
	// version (ADR-0104); nil follows the album's default.
	Retention *Retention
	// Notes are the speaker's notes of the file, set on its first version
	// (ADR-0176).
	Notes string
	// order is the file's place among its item's files: of two added in
	// the same second, the later is the newer.
	order int
}

// firstVersion follows a file's versions within its item back to the
// first. A copy from another item begins a chain of its own.
func firstVersion(it *Item, a Attachment) ID {
	for seen := 0; a.Source != nil && a.Source.Item == it.ID && seen < len(it.Attachments); seen++ {
		prev, ok := it.attachment(a.Source.Attachment)
		if !ok {
			break
		}
		a = *prev
	}
	return a.ID
}

// Pictures returns the files of the live items the principal may read,
// for which keep returns true, in space (every space when empty), newest
// first. Reading an item is the right to see its files; the album shows
// nothing one could not open item by item.
//
// The slides a slide deck keeps are copies a text owns, not pictures of the
// album: they are left out (ADR-0260). PicturesWithSlides lists them for
// one item, as the presentation of its decks needs.
func (x *Session) Pictures(space string, keep func(Attachment) bool) []Picture {
	return x.PicturesWithSlides(space, keep, "")
}

// PicturesWithSlides is Pictures, with the slides of the item slidesOf
// (none for no item's) listed among them.
func (x *Session) PicturesWithSlides(space string, keep func(Attachment) bool, slidesOf ID) []Picture {
	var out []Picture
	for _, it := range x.s.items {
		if it.Presence != Live || (space != "" && it.Space != space) || len(it.Attachments) == 0 || !x.s.canRead(x.who, it) {
			continue
		}
		editable := x.s.canEdit(x.who, it) && it.Managed == ""
		for i, a := range it.Attachments {
			if !a.Deleted && !a.Withdrawn() && keep(a) && x.s.readsFile(x.who, it, a.ID) {
				first := firstVersion(it, a)
				if it.ID != slidesOf && it.isSlide(a, first) {
					continue
				}
				out = append(out, Picture{Item: Item{ID: it.ID, Key: it.Key, Title: it.Title, Space: it.Space, Type: it.Type, Parent: it.Parent, Labels: it.Labels}, Attachment: seenBy(x.who, a),
					Used: inBody(it.Body, a.ID), Editable: editable, First: first, Retention: ruleOf(it, first), Notes: notesOf(it, first), order: i})
			}
		}
	}
	slices.SortFunc(out, func(a, b Picture) int {
		if c := cmp.Compare(b.Attachment.Created, a.Attachment.Created); c != 0 {
			return c
		}
		if c := strings.Compare(string(a.Item.ID), string(b.Item.ID)); c != 0 {
			return c
		}
		return cmp.Compare(b.order, a.order)
	})
	return out
}

// Drawing is a file of an item with all its versions (ADR-0169): the first
// version names it, Newest is the version that is not deleted and was
// added last, Versions are the IDs of every version, deleted ones too.
type Drawing struct {
	First    ID
	Newest   Attachment
	Versions []ID
}

// drawing follows file to its stack of versions within its item. A
// deleted version still leads to its stack; a stack whose versions are
// all deleted is not found.
func drawing(it *Item, file ID) (Drawing, bool) {
	a, ok := it.attachment(file)
	if !ok {
		return Drawing{}, false
	}
	d := Drawing{First: firstVersion(it, *a)}
	for _, b := range it.Attachments {
		if firstVersion(it, b) == d.First {
			d.Versions = append(d.Versions, b.ID)
		}
	}
	newest := latestVersion(it, d.First)
	if newest == nil {
		return Drawing{}, false
	}
	d.Newest = *newest
	return d, true
}

// Drawing returns the stack of versions of a file of a live item, as the
// store holds it.
func (s *Store) Drawing(id, file ID) (Drawing, error) {
	it, err := s.live(id)
	if err != nil {
		return Drawing{}, err
	}
	d, ok := drawing(it, file)
	if !ok {
		return Drawing{}, notFound("attachment %s of item %s", file, id)
	}
	return d, nil
}

// Drawing returns the stack of versions of a file of a live item the
// principal may read, whose newest version they may read too.
func (x *Session) Drawing(id, file ID) (Drawing, error) {
	it, err := x.readable(id)
	if err != nil || it.Presence != Live {
		return Drawing{}, notFound("item %s", id)
	}
	d, ok := drawing(it, file)
	if !ok || !x.s.readsFile(x.who, it, d.Newest.ID) {
		return Drawing{}, notFound("attachment %s of item %s", file, id)
	}
	d.Newest = seenBy(x.who, d.Newest)
	return d, nil
}
