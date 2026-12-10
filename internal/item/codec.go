package item

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math"
	"slices"
	"strconv"
	"time"
	"unicode/utf8"
)

// CodecVersion is the version of the persisted event format (ADR-0025). A
// reader refuses events from a newer version rather than misreading them.
//
//   - 1: plaintext events.
//   - 2: content may be sealed with a key per item, and events may be marked
//     erased (ADR-0026). Version 1 events are still read.
//   - 3: body blocks may carry a heading level, marks, and the kinds bullet,
//     ordered, quote and code (ADR-0032). Versions 1 and 2 are still read.
//   - 4: comments: the kinds CommentAdded, CommentEdited and CommentDeleted
//     and the fields comment and text; text is sealed content (ADR-0035).
//     Versions 1 to 3 are still read.
//   - 5: ItemMoved may carry order, the new order of the siblings
//     (ADR-0041). Versions 1 to 4 are still read.
//   - 6: body blocks may be tasks, panels, tables, tables of contents and
//     lists of child pages, with the block fields Checked and Tone
//     (ADR-0042). Versions 1 to 5 are still read.
//   - 7: the kind LabelsSet and the field labels, sealed content
//     (ADR-0044). Versions 1 to 6 are still read.
//   - 8: the kinds AttachmentAdded and AttachmentDeleted with the field
//     attachment, sealed when it describes a file, and the block kind
//     image (ADR-0045). Versions 1 to 7 are still read.
//   - 9: the kinds Watched and Unwatched (ADR-0046). Versions 1 to 8 are
//     still read.
//   - 10: CommentAdded may carry anchor, sealed content, and reply; the
//     kinds CommentResolved and CommentReopened (ADR-0047). Versions 1 to
//     9 are still read.
//   - 11: the kinds RoleRevoked, GroupMemberRemoved and SystemRoleRevoked
//     (ADR-0048). Versions 1 to 10 are still read.
//   - 12: an attachment may carry Source, the file it was copied from or is
//     a new version of, sealed with the rest of it (ADR-0055). Versions 1
//     to 11 are still read.
//   - 13: an image block may carry Width, in percent of the text column
//     (ADR-0056). Versions 1 to 12 are still read.
//   - 14: the kinds HoldSet, with hold, and HoldReleased, with outcome and
//     text, both sealed content (ADR-0058). Versions 1 to 13 are still read.
//   - 15: blocks may carry Align, the block kind divider, and the marks
//     underline, strike and highlight (ADR-0059). Versions 1 to 14 are
//     still read.
//   - 16: the kinds KanbanSet and KanbanRemoved with the field kanban
//     (ADR-0060). Versions 1 to 15 are still read.
//   - 17: the kinds SpaceTrashed, SpaceRestored and SpacePurged (ADR-0069).
//     Versions 1 to 16 are still read.
//   - 18: a type may have url fields, unique and recommended fields and a
//     review rule (ADR-0074). Versions 1 to 17 are still read.
//   - 19: a kanban may have columns and card fields, and the kind
//     KanbanCardPlaced (ADR-0076). Versions 1 to 18 are still read.
//   - 20: the kind SpaceRenamed (ADR-0086). Versions 1 to 19 are still
//     read.
//   - 21: protected passages (ADR-0088): the mark secret, the field
//     secret and the kinds SecretSet, SecretRemoved, SecretRequested,
//     SecretGranted and SecretDeclined; a sealed body keeps the text of
//     each passage apart, in secrets, sealed with the passage's own key.
//     Versions 1 to 20 are still read.
//   - 22: the kind SecretErased, with secret and the comments it veils in
//     members (ADR-0089). Versions 1 to 21 are still read.
//   - 23: an attachment may carry labels, and the kind AttachmentLabelled
//     with attachment, sealed (ADR-0090). Versions 1 to 22 are still read.
//   - 24: the kind TypeRemoved with the type's name (ADR-0094). Versions 1
//     to 23 are still read.
//   - 25: the block kind video (ADR-0097). Versions 1 to 24 are still read.
//   - 26: an attachment may carry Retention, and the kind
//     AttachmentRetentionSet with attachment, sealed (ADR-0104). Versions 1
//     to 25 are still read.
//   - 27: the block kind tasklist, its text a label (ADR-0114). Versions 1
//     to 26 are still read.
//   - 28: the block kinds figures and tables (ADR-0119). Versions 1 to 27
//     are still read.
//   - 29: the block kinds bpmn and process, and the block fields Engine and
//     Process (ADR-0129). Versions 1 to 28 are still read.
//   - 30: a kanban column may carry Limit, and a kanban ColorField and
//     Colors (ADR-0134). Versions 1 to 29 are still read.
//   - 31: a kanban may carry LaneField (ADR-0137). Versions 1 to 30 are
//     still read.
//   - 32: a bpmn or a process block may carry View (ADR-0143). Versions 1
//     to 31 are still read.
//   - 33: the block kinds form and decision, and the block fields Form and
//     Decision (ADR-0144). Versions 1 to 32 are still read.
//   - 34: the block kind architecture, and the block fields Application,
//     Release and Layers (ADR-0146). Versions 1 to 33 are still read.
//   - 35: the block kind startform, the block fields Link and Prefill, and
//     a form block's View and Process (ADR-0148). Versions 1 to 34 are
//     still read.
//   - 36: an imported item may carry Linked and LinkedFields, the process
//     engine whose user task it is and the fields that engine owns
//     (ADR-0151). Versions 1 to 35 are still read.
//   - 37: a tasklist block may carry Query, a query of the query language
//     in place of its label (ADR-0136, ADR-0151). Versions 1 to 36 are
//     still read.
//   - 38: a block may carry Secret, the protection of the whole block; a
//     sealed body keeps the protected blocks apart, in secretBlocks, sealed
//     with their protection's own key, and holds in their places blocks
//     that name only the protection (ADR-0160). Versions 1 to 37 are still
//     read.
//   - 39: SecretRequested may carry task, the task item made for the
//     request in the same batch (ADR-0162). Versions 1 to 38 are still
//     read; their requests have no task.
//   - 40: a field may be of the kind datetime, a point in time; its values
//     are written as dates are, in UTC (ADR-0166). Versions 1 to 39 are
//     still read; they hold no such field.
//   - 41: a type may name a Word template (Template) and a start text
//     (Start); ItemCreated may carry template, the version of that
//     template the item is made with, and TemplateSet moves an item to
//     another (ADR-0167). Versions 1 to 40 are still read; their items
//     have no template.
//   - 42: a field may be of the kind recurrence, the rule by which an
//     item repeats, with its exceptions, written as text (ADR-0168).
//     Versions 1 to 41 are still read.
//   - 43: an anchor may name an element of a drawing, with Drawing and
//     Element, sealed with the rest of it (ADR-0171). Versions 1 to 42 are
//     still read.
//   - 44: an attachment may carry Notes, and the kind AttachmentNotesSet
//     with attachment, sealed (ADR-0176). Versions 1 to 43 are still
//     read; their pictures have no notes.
//   - 45: an attachment may carry Photo, what a picture tells about itself
//     (capture time, place, camera), sealed with the rest of it
//     (ADR-0177). Versions 1 to 44 are still read; their pictures have no
//     photo data.
//   - 46: photo data may carry PlacePrivate, and the kind
//     AttachmentPlaceSet with attachment, sealed (ADR-0178). Versions 1 to
//     45 are still read; their places are every reader's.
//   - 47: the kind AttachmentRenamed with attachment, sealed: the first
//     version of a file and the name every version takes (ADR-0180).
//     Versions 1 to 46 are still read.
//   - 48: photo data may carry PlaceName and PlaceManual, a place set or
//     removed by hand, with AttachmentPlaceSet (ADR-0181). Versions 1 to
//     47 are still read; their places are the files' own.
//   - 49: the kinds AttachmentMovedIn, with the moved version and its Move
//     (the item it came from, who added it, when, whether deleted),
//     sealed, and AttachmentMovedOut, with the version's ID and the item it
//     went to (ADR-0188). Versions 1 to 48 are still read.
//   - 50: photo data may carry Duration, how long a video of the album
//     plays (ADR-0189). Versions 1 to 49 are still read.
//   - 51: an attachment may carry Faces and FacesSeen, and the kind
//     AttachmentFacesSet with attachment, sealed (ADR-0194). Versions 1 to
//     50 are still read; their pictures were not searched for faces.
//   - 52: the kind PicturesOrdered with order, the first versions of the
//     stacks of a folder or collection of the album in the order of its
//     slides set by hand; not sealed, as it names files only (ADR-0195).
//     Versions 1 to 51 are still read; their slides are ordered by name.
//   - 53: an attachment may carry Fingerprint, how a picture looks, sealed
//     with the rest of it (ADR-0196). Versions 1 to 52 are still read;
//     their pictures have no fingerprint.
//   - 54: photo data may carry TakenManual, a time set by hand, and the
//     kind AttachmentTakenSet with attachment, sealed (ADR-0198). Versions
//     1 to 53 are still read; their times are the files' own.
//   - 55: a type may carry Space, the room it belongs to (ADR-0201); a
//     field may carry Targets and be of the kinds item, multi, rating and
//     file, and a value may be a reference (t "r", an ID) or a list of
//     strings (t "l", as JSON) (ADR-0202). Versions 1 to 54 are still
//     read; they hold no room type, no such field and no such value.
//   - 56: the block kind view, with the block fields Layout, ItemType,
//     Space, Group, Columns and Sort and its Query, sealed with the body
//     (ADR-0203); and the kind ItemsOrdered with order, the items of a
//     label's page in the order set by hand, not sealed, as it names items
//     by ID only (ADR-0204). Versions 1 to 55 are still read; their bodies
//     hold no view and their pages no order.
//   - 57: not used; no log was written with it.
//   - 58: an anchor may name a highlight in a PDF, with File, Version,
//     Page, Rects and Color, sealed with the rest of it (ADR-0210).
//     Versions 1 to 57 are still read; their comments are on no PDF.
//   - 59: a table block may carry marks inside its cells and the block
//     fields Widths, Heights and Cells, its column widths, row heights and
//     coloured cells, sealed with the body (ADR-0214). Versions 1 to 58
//     are still read; their tables are plain and sized by their text.
//   - 60: an attachment may carry Share, where the original of an entry
//     of a file share lies (share, path, tag), sealed with the rest of
//     it, and the kinds AttachmentLinked, AttachmentRelinked and
//     AttachmentRestored with attachment, sealed, and AttachmentWithdrawn
//     with the attachment's ID only (ADR-0197). Versions 1 to 59 are
//     still read; they hold no entry of a share.
//   - 61: the block kind audio, a sound file of the item with a plain
//     caption, sealed with the body (ADR-0224).
//     Versions 1 to 60 are still read; their bodies play no sound.
//   - 62: photo data may carry OrientationManual, a picture turned by
//     hand, and the kind AttachmentTurned with attachment, sealed
//     (ADR-0231). Versions 1 to 61 are still
//     read; their pictures are shown as their files tell.
//   - 63: a table of contents may carry Level, the deepest level of the
//     headings it lists, and an embed View, text for its item's text
//     alone (ADR-0237). Versions 1 to 62
//     are still read; their tables of contents list every level and their
//     embeds show their items whole.
//   - 64: a mark may carry Value, and a table's cell the marks color, its
//     text in a tone, and size, its text in a size, sealed with the body
//     (ADR-0238). Versions 1 to 63
//     are still read; their cells' text has the text's own colour and size.
//   - 65: a list of child pages may carry Depth, how many levels of child
//     pages it shows, sealed with the body
//     (ADR-0239). Versions 1 to 64 are
//     still read; their lists show one level.
//   - 66: a body may carry Numbered, its headings numbered by their
//     levels, sealed with the body (ADR-0241).
//     Versions 1 to 65 are still read; their headings are not numbered.
//   - 67: a list of child pages may carry HideTypes, the types it leaves
//     out, sealed with the body (ADR-0240).
//     Versions 1 to 66 are still read; their lists show every type.
//   - 68: a paragraph may carry the marks color and size, as a table's
//     cell does since version 64, sealed with the body (ADR-0238).
//     Versions 1 to 67 are still read; their paragraphs have the text's
//     own colour and size.
//   - 69: a heading, a list item, a task, a quote and a panel may carry
//     the marks color and size too, sealed with the body (ADR-0238).
//     Versions 1 to 68 are still read; their text has the text's own
//     colour and size.
//   - 70: the block kind starmap, with the block fields Label, Search and
//     HideKinds and its Space, HideTypes and Depth, sealed with the body
//     (ADR-0252).
//     Versions 1 to 69 are still read; their bodies show no starmap.
//   - 71: the block kind slides, an album folder or collection in Ref
//     and a plain caption, sealed with the body
//     (ADR-0260).
//     Versions 1 to 70 are still read; their bodies show no slide deck.
//   - 72: the block field Files, the slides a slide deck keeps as files of
//     its item, sealed with the body (ADR-0260).
//     Versions 1 to 71 are still read; their slide decks keep no slides
//     and show their folder as it is.
//   - 73: the block kind search, with the block field Scope and its
//     Space and Ref, sealed with the body
//     (ADR-0264).
//     Versions 1 to 72 are still read; their bodies show no search field.
//   - 74: a search field may carry Label and ItemType, a label and a type
//     its hits carry, sealed with the body
//     (ADR-0264).
//     Versions 1 to 73 are still read; their search fields find every
//     label and type.
//   - 75: the kind ItemRetyped and the field fromType: an item changes
//     its type, the event naming the new type in typeName and
//     typeVersion, the properties the item holds from then on in props,
//     sealed content, and its state in to
//     (ADR-0267).
//     Versions 1 to 74 are still read; their items keep their types.
//   - 76: the block field Indent, the level of a list item or a task
//     below the first level of its list, sealed with the body
//     (ADR-0271).
//     Versions 1 to 75 are still read; their lists have one level.
//   - 77: the kinds SpaceRequested, SpaceRequestApproved,
//     SpaceRequestRejected and SpaceRequestWithdrawn and the field
//     request: a request for a room, its proposed key and name in space
//     and spaceName and its purpose in text, plaintext as an account
//     request's note is (ADR-0286).
//     Versions 1 to 76 are still read; they hold no requests.
//   - 78: the field purpose of SpaceCreated, the room of direct
//     messages being SpaceForConversations, and the kinds
//     ConversationInspected, ConversationHeld and ConversationReleased,
//     their reason in reason, plaintext; and the kinds
//     MessageReactionAdded and MessageReactionRemoved with the field
//     reaction, one of a fixed set, plaintext
//     (ADR-draft-direct-messages).
//     Versions 1 to 77 are still read; they hold no direct messages.
const CodecVersion = 78

// Sealer encrypts the content of events with a key per item, so that
// destroying the key makes the content unrecoverable (crypto-shredding,
// ADR-0026). aad binds a ciphertext to its event.
type Sealer interface {
	Seal(item ID, plaintext, aad []byte) ([]byte, error)
	// Open returns ErrKeyShredded when the item's key was destroyed.
	Open(item ID, ciphertext, aad []byte) ([]byte, error)
}

// ErrKeyShredded is returned by a Sealer for content whose key was
// destroyed. The decoder turns such an event into an erased one.
var ErrKeyShredded = errors.New("item key was shredded")

// EncodeBatch encodes the events of one command for the journal, with
// content in plaintext.
func EncodeBatch(batch []Event) ([]byte, error) { return EncodeBatchSealed(batch, nil) }

// EncodeBatchSealed encodes a batch; with a sealer, the content of each
// event is encrypted with its item's key.
func EncodeBatchSealed(batch []Event, sl Sealer) ([]byte, error) {
	wire := make([]wireEvent, len(batch))
	for i, e := range batch {
		w, err := toWire(e)
		if err == nil && sl != nil && e.HasContent() && !e.Erased {
			err = sealSecrets(&w, sl)
			if err == nil {
				err = seal(&w, sl)
			}
		}
		if err != nil {
			return nil, fmt.Errorf("event %d: %w", e.Seq, err)
		}
		wire[i] = w
	}
	return json.Marshal(wire)
}

// DecodeBatch decodes a batch with plaintext content.
func DecodeBatch(data []byte) ([]Event, error) { return DecodeBatchSealed(data, nil) }

// DecodeBatchSealed decodes a batch written by EncodeBatchSealed. Content
// whose key was shredded decodes as an erased event.
func DecodeBatchSealed(data []byte, sl Sealer) ([]Event, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var wire []wireEvent
	if err := dec.Decode(&wire); err != nil {
		return nil, err
	}
	if len(wire) == 0 {
		return nil, fmt.Errorf("empty batch")
	}
	batch := make([]Event, len(wire))
	for i, w := range wire {
		shredded := false
		if w.Sealed != nil {
			if sl == nil {
				return nil, fmt.Errorf("event %d: content is sealed and no keys are available", w.Seq)
			}
			var err error
			if shredded, err = unseal(&w, sl); err != nil {
				return nil, fmt.Errorf("event %d: %w", w.Seq, err)
			}
		}
		if w.Secrets != nil || w.SecretBlocks != nil {
			if sl == nil {
				return nil, fmt.Errorf("event %d: passages are sealed and no keys are available", w.Seq)
			}
			if !shredded {
				if err := unsealSecrets(&w, sl); err != nil {
					return nil, fmt.Errorf("event %d: %w", w.Seq, err)
				}
				if err := unsealSecretBlocks(&w, sl); err != nil {
					return nil, fmt.Errorf("event %d: %w", w.Seq, err)
				}
			}
			w.Secrets, w.SecretBlocks = nil, nil
		}
		e, err := fromWire(w)
		if shredded {
			e.erase()
		}
		if err != nil {
			return nil, fmt.Errorf("event %d: %w", w.Seq, err)
		}
		batch[i] = e
	}
	return batch, nil
}

// wireEvent is the persisted form of an Event. Fields are named explicitly
// so that renaming a Go field cannot silently change the format; nested
// structs (TypeDef, Doc, Relation, Restriction, Origin) are encoded with
// their Go field names, which the golden test in testdata pins.
type wireEvent struct {
	V            int                   `json:"v"`
	Seq          int                   `json:"seq"`
	At           time.Time             `json:"at"`
	Actor        string                `json:"actor,omitempty"`
	Kind         EventKind             `json:"kind"`
	Item         ID                    `json:"item,omitempty"`
	Batch        int                   `json:"batch,omitempty"`
	TypeDef      *TypeDef              `json:"typeDef,omitempty"`
	Space        string                `json:"space,omitempty"`
	SpaceName    string                `json:"spaceName,omitempty"`
	TypeName     string                `json:"typeName,omitempty"`
	TypeVersion  int                   `json:"typeVersion,omitempty"`
	FromType     string                `json:"fromType,omitempty"`
	Parent       ID                    `json:"parent,omitempty"`
	Order        []ID                  `json:"order,omitempty"`
	Title        string                `json:"title,omitempty"`
	Props        map[string]*wireValue `json:"props,omitempty"`
	Field        string                `json:"field,omitempty"`
	Value        *wireValue            `json:"value,omitempty"`
	Transition   string                `json:"transition,omitempty"`
	From         string                `json:"from,omitempty"`
	To           string                `json:"to,omitempty"`
	Body         *Doc                  `json:"body,omitempty"`
	Relation     *Relation             `json:"relation,omitempty"`
	Members      []ID                  `json:"members,omitempty"`
	Group        string                `json:"group,omitempty"`
	Principal    string                `json:"principal,omitempty"`
	Role         string                `json:"role,omitempty"`
	SystemRole   string                `json:"systemRole,omitempty"`
	Restriction  *Restriction          `json:"restriction,omitempty"`
	Reason       string                `json:"reason,omitempty"`
	Origin       *Origin               `json:"origin,omitempty"`
	Key          string                `json:"key,omitempty"`
	Managed      string                `json:"managed,omitempty"`
	Linked       string                `json:"linked,omitempty"`
	LinkedFields []string              `json:"linkedFields,omitempty"`
	Comment      ID                    `json:"comment,omitempty"`
	Text         string                `json:"text,omitempty"`
	Labels       []string              `json:"labels,omitempty"`
	Attachment   *Attachment           `json:"attachment,omitempty"`
	Anchor       *Anchor               `json:"anchor,omitempty"`
	Reply        ID                    `json:"reply,omitempty"`
	Hold         *Hold                 `json:"hold,omitempty"`
	Outcome      string                `json:"outcome,omitempty"`
	Kanban       *Kanban               `json:"kanban,omitempty"`
	Secret       *Secret               `json:"secret,omitempty"`
	Task         ID                    `json:"task,omitempty"`
	Template     *TemplateRef          `json:"template,omitempty"`
	Request      ID                    `json:"request,omitempty"`
	Purpose      string                `json:"purpose,omitempty"`
	Reaction     string                `json:"reaction,omitempty"`
	Erased       bool                  `json:"erased,omitempty"`
	// Sealed holds the encrypted content (wireContent) when a Sealer was
	// used; the plaintext content fields are then empty.
	Sealed []byte `json:"sealed,omitempty"`
	// Secrets hold, sealed with each passage's own key, the text of the
	// protected passages of a sealed body, whose places in it hold only
	// filler (ADR-0088).
	Secrets map[ID][]byte `json:"secrets,omitempty"`
	// SecretBlocks hold, sealed with each protection's own key, the
	// protected blocks of a sealed body, in the order of the body; their
	// places in it hold blocks that name only the protection (ADR-0160).
	SecretBlocks map[ID][]byte `json:"secretBlocks,omitempty"`
}

// wireContent is the part of an event that is sealed: everything
// Event.erase removes.
type wireContent struct {
	Title      string                `json:"title,omitempty"`
	Props      map[string]*wireValue `json:"props,omitempty"`
	Value      *wireValue            `json:"value,omitempty"`
	Body       *Doc                  `json:"body,omitempty"`
	Raw        string                `json:"raw,omitempty"`
	Text       string                `json:"text,omitempty"`
	Labels     []string              `json:"labels,omitempty"`
	Attachment *Attachment           `json:"attachment,omitempty"`
	Anchor     *Anchor               `json:"anchor,omitempty"`
	Hold       *Hold                 `json:"hold,omitempty"`
}

// The prefix binds the ciphertext to its purpose. It is part of the stored
// data and keeps the product's former name; changing it makes everything
// sealed before unreadable (ADR-0153, ADR-0155).
func aad(w *wireEvent) []byte {
	return []byte(fmt.Sprintf("wikiwikibangbang event %d %s %s", w.Seq, w.Kind, w.Item))
}

func seal(w *wireEvent, sl Sealer) error {
	c := wireContent{Title: w.Title, Props: w.Props, Value: w.Value, Body: w.Body, Text: w.Text, Labels: w.Labels, Attachment: w.Attachment, Anchor: w.Anchor, Hold: w.Hold}
	if w.Origin != nil {
		c.Raw = w.Origin.Raw
		o := *w.Origin
		o.Raw = ""
		w.Origin = &o
	}
	pt, err := json.Marshal(c)
	if err != nil {
		return err
	}
	ct, err := sl.Seal(w.Item, pt, aad(w))
	if err != nil {
		return err
	}
	w.Title, w.Props, w.Value, w.Body, w.Text, w.Labels, w.Attachment, w.Anchor, w.Hold, w.Sealed = "", nil, nil, nil, "", nil, nil, nil, nil, ct
	return nil
}

// unseal restores the content fields; it reports true when the key was
// shredded and the event must be erased.
func unseal(w *wireEvent, sl Sealer) (bool, error) {
	pt, err := sl.Open(w.Item, w.Sealed, aad(w))
	if errors.Is(err, ErrKeyShredded) {
		return true, nil
	}
	if err != nil {
		return false, err
	}
	dec := json.NewDecoder(bytes.NewReader(pt))
	dec.DisallowUnknownFields()
	var c wireContent
	if err := dec.Decode(&c); err != nil {
		return false, fmt.Errorf("sealed content: %w", err)
	}
	w.Title, w.Props, w.Value, w.Body, w.Text, w.Labels, w.Attachment, w.Anchor, w.Hold = c.Title, c.Props, c.Value, c.Body, c.Text, c.Labels, c.Attachment, c.Anchor, c.Hold
	if w.Origin != nil {
		o := *w.Origin
		o.Raw = c.Raw
		w.Origin = &o
	}
	return false, nil
}

// secretFiller stands in a sealed body for each character of a passage
// whose text is sealed apart; it keeps the marks' offsets.
const secretFiller = '▒'

func secretAAD(w *wireEvent, id ID) []byte {
	return append(aad(w), " passage "+string(id)...)
}

// sealSecrets takes the text of the protected passages out of a body,
// before the body is sealed with the item's key, and seals it with each
// passage's own key (ADR-0088): destroying that key erases the passage
// from every version and leaves the rest.
func sealSecrets(w *wireEvent, sl Sealer) error {
	if w.Body == nil {
		return nil
	}
	if err := sealSecretBlocks(w, sl); err != nil {
		return err
	}
	parts := map[ID][]string{}
	body := w.Body.clone()
	for i, b := range body.Blocks {
		if b.Secret != "" {
			continue
		}
		runes := []rune(b.Text)
		for _, m := range b.Marks {
			if m.Type != MarkSecret || m.End > len(runes) {
				continue
			}
			parts[m.Ref] = append(parts[m.Ref], string(runes[m.Start:m.End]))
			for j := m.Start; j < m.End; j++ {
				runes[j] = secretFiller
			}
		}
		b.Text = string(runes)
		body.Blocks[i] = b
	}
	if len(parts) == 0 {
		return nil
	}
	w.Secrets = map[ID][]byte{}
	for id, p := range parts {
		pt, err := json.Marshal(p)
		if err != nil {
			return err
		}
		ct, err := sl.Seal(SecretKey(w.Item, id), pt, secretAAD(w, id))
		if err != nil {
			return err
		}
		w.Secrets[id] = ct
	}
	w.Body = &body
	return nil
}

// unsealSecrets puts the passages' text back into a body. A passage whose
// key was destroyed keeps its filler: its text is gone.
func unsealSecrets(w *wireEvent, sl Sealer) error {
	if w.Body == nil {
		return nil
	}
	parts := map[ID][]string{}
	for id, ct := range w.Secrets {
		pt, err := sl.Open(SecretKey(w.Item, id), ct, secretAAD(w, id))
		if errors.Is(err, ErrKeyShredded) {
			continue
		}
		if err != nil {
			return err
		}
		var p []string
		if err := json.Unmarshal(pt, &p); err != nil {
			return fmt.Errorf("sealed passage: %w", err)
		}
		parts[id] = p
	}
	body := w.Body.clone()
	for i, b := range body.Blocks {
		runes := []rune(b.Text)
		var text []rune
		last := 0
		for _, m := range b.Marks {
			if m.Type != MarkSecret || m.End > len(runes) || m.Start < last {
				continue
			}
			p := parts[m.Ref]
			if len(p) == 0 || utf8.RuneCountInString(p[0]) != m.End-m.Start {
				continue // gone, or not this passage's: the filler stays
			}
			text = append(text, runes[last:m.Start]...)
			text = append(text, []rune(p[0])...)
			parts[m.Ref] = p[1:]
			last = m.End
		}
		if last > 0 {
			b.Text = string(append(text, runes[last:]...))
			body.Blocks[i] = b
		}
	}
	w.Body = &body
	return nil
}

// wireValue is a property value with its Go type, so that a replayed value
// is identical to the live one: an int stays an int, a date stays a time.
type wireValue struct {
	T string `json:"t"` // s(tring), i(nt), f(loat64), b(ool), t(ime), r(eference, an ID), l(ist of strings, as JSON)
	V string `json:"v"`
}

// Role names in the persisted format; the numeric values are not persisted,
// so the constants may be reordered.
var roleNames = map[Role]string{Viewer: "viewer", Editor: "editor", SpaceAdmin: "space-admin"}

func toWire(e Event) (wireEvent, error) {
	w := wireEvent{
		V: CodecVersion, Seq: e.Seq, At: e.At, Actor: e.Actor, Kind: e.Kind, Item: e.Item, Batch: e.Batch,
		TypeDef: e.TypeDef, Space: e.Space, SpaceName: e.SpaceName, TypeName: e.TypeName,
		TypeVersion: e.TypeVersion, FromType: e.FromType, Parent: e.Parent, Order: e.Order, Title: e.Title, Field: e.Field,
		Transition: e.Transition, From: e.From, To: e.To, Body: e.Body, Relation: e.Relation,
		Members: e.Members, Group: e.Group, Principal: e.Principal, SystemRole: e.SystemRole,
		Restriction: e.Restriction, Reason: e.Reason, Origin: e.Origin, Key: e.Key, Managed: e.Managed, Linked: e.Linked, LinkedFields: e.LinkedFields,
		Comment: e.Comment, Text: e.Text, Labels: e.Labels, Attachment: e.Attachment, Erased: e.Erased,
		Anchor: e.Anchor, Reply: e.Reply, Hold: e.Hold, Outcome: e.Outcome, Kanban: e.Kanban, Secret: e.Secret, Task: e.Task,
		Template: e.Template, Request: e.Request, Purpose: e.Purpose, Reaction: e.Reaction,
	}
	if e.Role != 0 {
		name, ok := roleNames[e.Role]
		if !ok {
			return w, fmt.Errorf("unknown role %d", e.Role)
		}
		w.Role = name
	}
	if e.Props != nil {
		w.Props = make(map[string]*wireValue, len(e.Props))
		for k, v := range e.Props {
			wv, err := encodeValue(v)
			if err != nil {
				return w, fmt.Errorf("property %q: %w", k, err)
			}
			w.Props[k] = wv
		}
	}
	wv, err := encodeValue(e.Value)
	if err != nil {
		return w, fmt.Errorf("value: %w", err)
	}
	w.Value = wv
	return w, nil
}

func fromWire(w wireEvent) (Event, error) {
	if w.V < 1 || w.V > CodecVersion {
		return Event{}, fmt.Errorf("format version %d is not supported (this build reads up to %d)", w.V, CodecVersion)
	}
	e := Event{
		Seq: w.Seq, At: w.At, Actor: w.Actor, Kind: w.Kind, Item: w.Item, Batch: w.Batch,
		TypeDef: w.TypeDef, Space: w.Space, SpaceName: w.SpaceName, TypeName: w.TypeName,
		TypeVersion: w.TypeVersion, FromType: w.FromType, Parent: w.Parent, Order: w.Order, Title: w.Title, Field: w.Field,
		Transition: w.Transition, From: w.From, To: w.To, Body: w.Body, Relation: w.Relation,
		Members: w.Members, Group: w.Group, Principal: w.Principal, SystemRole: w.SystemRole,
		Restriction: w.Restriction, Reason: w.Reason, Origin: w.Origin, Key: w.Key, Managed: w.Managed, Linked: w.Linked, LinkedFields: w.LinkedFields,
		Comment: w.Comment, Text: w.Text, Labels: w.Labels, Attachment: w.Attachment, Erased: w.Erased,
		Anchor: w.Anchor, Reply: w.Reply, Hold: w.Hold, Outcome: w.Outcome, Kanban: w.Kanban, Secret: w.Secret, Task: w.Task,
		Template: w.Template, Request: w.Request, Purpose: w.Purpose, Reaction: w.Reaction,
	}
	if w.Role != "" {
		for r, name := range roleNames {
			if name == w.Role {
				e.Role = r
			}
		}
		if e.Role == 0 {
			return e, fmt.Errorf("unknown role %q", w.Role)
		}
	}
	// References and lists came with version 55 (ADR-0202); an older
	// event holding one was not written by this program.
	newer := func(wv *wireValue) bool { return wv != nil && (wv.T == "r" || wv.T == "l") && w.V < 55 }
	if newer(w.Value) || slices.ContainsFunc(slices.Collect(maps.Values(w.Props)), newer) {
		return e, fmt.Errorf("a reference or a list is not a value of format version %d", w.V)
	}
	if w.Props != nil {
		e.Props = make(Props, len(w.Props))
		for k, wv := range w.Props {
			v, err := decodeValue(wv)
			if err != nil {
				return e, fmt.Errorf("property %q: %w", k, err)
			}
			e.Props[k] = v
		}
	}
	v, err := decodeValue(w.Value)
	if err != nil {
		return e, fmt.Errorf("value: %w", err)
	}
	e.Value = v
	return e, nil
}

func encodeValue(v any) (*wireValue, error) {
	switch x := v.(type) {
	case nil:
		return nil, nil
	case string:
		return &wireValue{"s", x}, nil
	case int:
		return &wireValue{"i", strconv.Itoa(x)}, nil
	case float64:
		if math.IsNaN(x) || math.IsInf(x, 0) {
			return nil, fmt.Errorf("number %v cannot be stored", x)
		}
		return &wireValue{"f", strconv.FormatFloat(x, 'g', -1, 64)}, nil
	case bool:
		return &wireValue{"b", strconv.FormatBool(x)}, nil
	case time.Time:
		return &wireValue{"t", x.UTC().Format(time.RFC3339Nano)}, nil
	case ID:
		return &wireValue{"r", string(x)}, nil
	case []string:
		list, err := json.Marshal(x)
		if err != nil {
			return nil, err
		}
		return &wireValue{"l", string(list)}, nil
	default:
		return nil, fmt.Errorf("value of type %T cannot be stored", v)
	}
}

func decodeValue(wv *wireValue) (any, error) {
	if wv == nil {
		return nil, nil
	}
	switch wv.T {
	case "s":
		return wv.V, nil
	case "i":
		return strconv.Atoi(wv.V)
	case "f":
		return strconv.ParseFloat(wv.V, 64)
	case "b":
		return strconv.ParseBool(wv.V)
	case "t":
		return time.Parse(time.RFC3339Nano, wv.V)
	case "r":
		return ID(wv.V), nil
	case "l":
		var list []string
		if err := json.Unmarshal([]byte(wv.V), &list); err != nil {
			return nil, err
		}
		return list, nil
	default:
		return nil, fmt.Errorf("unknown value type %q", wv.T)
	}
}

// normalize brings an event into the form it has after a round trip through
// the journal, so that live state and replayed state are identical: dates
// are UTC without a monotonic clock reading.
func (e *Event) normalize() {
	for k, v := range e.Props {
		if t, ok := v.(time.Time); ok {
			if t != t.UTC() || t.Location() != time.UTC {
				e.Props = maps.Clone(e.Props) // never change the caller's map
			}
			e.Props[k] = t.UTC()
		}
	}
	if t, ok := e.Value.(time.Time); ok {
		e.Value = t.UTC()
	}
}

func secretBlocksAAD(w *wireEvent, id ID) []byte {
	return append(aad(w), " blocks "+string(id)...)
}

// sealSecretBlocks takes the protected blocks out of a body, before the
// body is sealed with the item's key, and seals them with their
// protection's own key (ADR-0160). In their places the body keeps blocks
// that name only the protection, so destroying the key leaves nothing of
// them: not their kind, text, file or target.
func sealSecretBlocks(w *wireEvent, sl Sealer) error {
	parts := map[ID][]Block{}
	body := w.Body.clone()
	for i, b := range body.Blocks {
		if b.Secret == "" {
			continue
		}
		parts[b.Secret] = append(parts[b.Secret], b)
		body.Blocks[i] = Block{Kind: Paragraph, Secret: b.Secret}
	}
	if len(parts) == 0 {
		return nil
	}
	w.SecretBlocks = map[ID][]byte{}
	for id, p := range parts {
		pt, err := json.Marshal(p)
		if err != nil {
			return err
		}
		ct, err := sl.Seal(SecretKey(w.Item, id), pt, secretBlocksAAD(w, id))
		if err != nil {
			return err
		}
		w.SecretBlocks[id] = ct
	}
	w.Body = &body
	return nil
}

// unsealSecretBlocks puts the protected blocks back into a body. The
// blocks of a protection whose key was destroyed stay as they are: blocks
// that name only the protection, which every reader reads veiled.
func unsealSecretBlocks(w *wireEvent, sl Sealer) error {
	if w.Body == nil || len(w.SecretBlocks) == 0 {
		return nil
	}
	parts := map[ID][]Block{}
	for id, ct := range w.SecretBlocks {
		pt, err := sl.Open(SecretKey(w.Item, id), ct, secretBlocksAAD(w, id))
		if errors.Is(err, ErrKeyShredded) {
			continue
		}
		if err != nil {
			return err
		}
		dec := json.NewDecoder(bytes.NewReader(pt))
		dec.DisallowUnknownFields()
		var p []Block
		if err := dec.Decode(&p); err != nil {
			return fmt.Errorf("sealed blocks: %w", err)
		}
		parts[id] = p
	}
	body := w.Body.clone()
	for i, b := range body.Blocks {
		p := parts[b.Secret]
		if b.Secret == "" || len(p) == 0 || p[0].Secret != b.Secret {
			continue // gone with its key: the stand-in stays
		}
		body.Blocks[i] = p[0]
		parts[b.Secret] = p[1:]
	}
	w.Body = &body
	return nil
}
