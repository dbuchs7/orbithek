package item

import (
	"cmp"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// Direct messages (ADR-0302). A conversation between two
// or more people is an item like any other (D1), of the ready-made type
// ConversationType, in one room set apart for them: the room of direct
// messages, a room whose purpose is SpaceForConversations. That room is in
// nobody's list of rooms; everyone signed in is an editor there and nobody
// an administrator, the installation's administrators included. A
// conversation is restricted, read and edit, to its participants in the
// batch that opens it (ADR-0078), so only they read it (D9, D10).
//
// The messages are comments (ADR-0035), not on the conversation itself
// but on a child item per day, so that the cost of a message stays that of
// one day's messages and so that the retention rules erase a day as a
// whole by purging its item, which destroys its key (ADR-0026).
//
// A conversation's participants, title and place stay as opened: no
// generic command edits an item of the room (Store.canEdit). Holders of
// the system role RoleInspection read a conversation they take no part
// in, each time with a reason that the log keeps (ConversationInspected),
// and keep one from the retention rules (ConversationHeld).

// SpaceForConversations is the purpose of the room of direct messages.
const SpaceForConversations = "conversations"

// ConversationType is the ready-made type of conversations and of their
// days.
const ConversationType = "conversation"

// ConversationField is the date field holding the day of a conversation's
// day; a conversation itself has none.
const ConversationField = "date"

// ConversationActor makes the room of direct messages and its type when
// the first conversation needs them, and removes what the retention rules
// remove.
const ConversationActor = "conversations"

// conversationRoomKey is the key the room of direct messages takes, or
// the first of conversationRoomKey2, …3 that is free.
const conversationRoomKey = "DM"

// Bounds of direct messages.
const (
	// MaxConversationParticipants bounds the people of one conversation.
	MaxConversationParticipants = 20
	// MaxMessageRunes bounds one message.
	MaxMessageRunes = 4000
	// MaxInspectionReason bounds the reason given for an inspection or a
	// hold.
	MaxInspectionReason = 500
)

// Conversation is a conversation as its participants, or an inspector,
// see it.
type Conversation struct {
	ID           ID
	Key          string
	Participants []string
	Created      time.Time
	// Days are the days with messages, oldest first.
	Days []time.Time
	// Held is set while the conversation is kept from the retention
	// rules; HoldReason says why. Both are told to inspectors only.
	Held       bool   `json:",omitempty"`
	HoldReason string `json:",omitempty"`
	// Unread counts the messages others wrote that the principal has not
	// read yet, deleted ones left out (ADR-0303); told to participants
	// only.
	Unread int `json:",omitempty"`
	// MarkedUnread is set while the principal keeps the conversation
	// unread by hand, where nobody else wrote a message to mark unread
	// from (ADR-0303); told to participants only.
	MarkedUnread bool `json:",omitempty"`
}

// Message is one message of a conversation.
type Message struct {
	ID     ID
	Author string
	At     time.Time
	// Edited is when its author last changed the text, or zero.
	Edited  time.Time `json:",omitempty"`
	Text    string
	Deleted bool `json:",omitempty"`
	// Reactions are the reactions given to it, in the order of Reactions.
	Reactions []Reaction `json:",omitempty"`
}

// Reaction is one kind of reaction to a message and who gave it, in the
// order given.
type Reaction struct {
	Reaction string
	People   []string
}

// Reactions are the reactions a message can be given: a fixed set, so a
// reaction carries no content of its own and stays plaintext in the log.
var Reactions = []string{"👍", "❤️", "😂", "😮", "😢", "🎉", "✅", "👀"}

// ReactionNames are the names of Reactions, in the same order: plain
// ASCII, so a reaction travels in a URL unchanged whatever a keyboard, a
// browser or a proxy does to an emoji on the way.
var ReactionNames = []string{"thumbsup", "heart", "laughing", "surprised", "sad", "party", "check", "eyes"}

// knownReaction answers the reaction of the set that r stands for, in
// the set's own form. r is a reaction's name (case ignored) or its emoji.
// Variation selectors (U+FE0E, U+FE0F) do not count: whether an emoji
// carries one depends on the keyboard, the browser or a proxy on the way,
// and "\u2764" is the heart "\u2764\ufe0f" all the same. An emoji that
// arrives percent-encoded once more, or whose UTF-8 bytes were read as
// Latin-1, is taken as well; each step only ever yields a reaction of
// the set, so nothing else gets in.
func knownReaction(r string) (string, bool) {
	for i, name := range ReactionNames {
		if strings.EqualFold(r, name) {
			return Reactions[i], true
		}
	}
	if known, ok := knownEmoji(r); ok {
		return known, true
	}
	if strings.Contains(r, "%") {
		if u, err := url.PathUnescape(r); err == nil {
			if known, ok := knownEmoji(u); ok {
				return known, true
			}
		}
	}
	if b, ok := latin1Bytes(r); ok && utf8.Valid(b) {
		return knownEmoji(string(b))
	}
	return "", false
}

// knownEmoji answers the reaction of the set whose emoji r is, variation
// selectors aside.
func knownEmoji(r string) (string, bool) {
	bare := func(s string) string {
		return strings.Map(func(c rune) rune {
			if c == '\ufe0e' || c == '\ufe0f' {
				return -1
			}
			return c
		}, s)
	}
	want := bare(r)
	if want == "" {
		return "", false
	}
	for _, known := range Reactions {
		if bare(known) == want {
			return known, true
		}
	}
	return "", false
}

// latin1Bytes answers the bytes s stands for when each of its runes is a
// byte read as Latin-1; ok is false when a rune lies beyond that range.
func latin1Bytes(s string) ([]byte, bool) {
	b := make([]byte, 0, len(s))
	for _, c := range s {
		if c > 0xff {
			return nil, false
		}
		b = append(b, byte(c))
	}
	return b, true
}

// ConversationDay is the messages of one day of a conversation.
type ConversationDay struct {
	Day      time.Time
	Messages []Message
}

func (s *Store) isConversationRoom(space string) bool {
	sp := s.spaces[space]
	return sp != nil && sp.purpose == SpaceForConversations
}

// IsConversationRoom reports whether a room is the room of direct
// messages.
func (s *Store) IsConversationRoom(space string) bool { return s.isConversationRoom(space) }

func (s *Store) inConversationRoom(id ID) bool {
	it := s.items[id]
	return it != nil && s.isConversationRoom(it.Space)
}

// conversationRoom is the key of the room of direct messages, if there
// is one.
func (s *Store) conversationRoom() (string, bool) {
	for k, sp := range s.spaces {
		if sp.purpose == SpaceForConversations && sp.state == "" {
			return k, true
		}
	}
	return "", false
}

// freeConversationRoomKey is the first key of DM, DM2, DM3, … that no
// room has had (D7: a deleted room's key is not used again).
func (s *Store) freeConversationRoomKey() string {
	key := conversationRoomKey
	for n := 2; s.spaces[key] != nil; n++ {
		key = conversationRoomKey + strconv.Itoa(n)
	}
	return key
}

func conversationTemplate() TypeDef {
	return TypeDef{Name: ConversationType, Fields: []FieldDef{{Name: ConversationField, Kind: KindDate}}}
}

// holdsConversations reports whether items of a type can be
// conversations: a date field ConversationField and no required field.
func holdsConversations(td TypeDef) bool {
	if f, ok := td.field(ConversationField); !ok || f.Kind != KindDate {
		return false
	}
	return !slices.ContainsFunc(td.Fields, func(f FieldDef) bool { return f.Required })
}

// conversationType chooses the type of conversations: the one named
// ConversationType when it holds them and may be used in room, or the
// ready-made one to be defined in the same batch (define) as a type of
// room alone.
func (s *Store) conversationType(room string) (td TypeDef, define bool, err error) {
	if cur, ok := s.latest(ConversationType); ok {
		if !holdsConversations(cur) || !cur.UsableIn(room) {
			return TypeDef{}, false, invalid("the type %s cannot hold conversations: it needs a date field %q, no required field and use in the room of direct messages; an administrator changes it", ConversationType, ConversationField)
		}
		return cur, false, nil
	}
	td = conversationTemplate()
	// A type of the room of direct messages (ADR-0201), so no other room
	// offers it for new items.
	td.Space = room
	td.Version = len(s.types[td.Name]) + 1
	return td, true, nil
}

// isConversation reports whether an item is a conversation: in the room
// of direct messages, at its top.
func (s *Store) isConversation(it *Item) bool {
	return it != nil && it.Parent == "" && s.isConversationRoom(it.Space)
}

// participants are the people of a conversation, sorted.
func participantsOf(it *Item) []string {
	out := slices.Clone(it.Restriction.Read)
	slices.Sort(out)
	return out
}

// conversationDays are the live days of a conversation, oldest first.
func (s *Store) conversationDays(conv ID) []*Item {
	var out []*Item
	for _, it := range s.items {
		if it.Parent == conv && it.Presence == Live {
			if _, ok := DayOf(it.Properties[ConversationField]); ok {
				out = append(out, it)
			}
		}
	}
	slices.SortFunc(out, func(a, b *Item) int {
		da, _ := DayOf(a.Properties[ConversationField])
		db, _ := DayOf(b.Properties[ConversationField])
		return cmp.Or(da.Compare(db), cmp.Compare(a.created, b.created))
	})
	return out
}

func (s *Store) conversationOf(it *Item, withHold bool) Conversation {
	c := Conversation{ID: it.ID, Key: it.Key, Participants: participantsOf(it), Created: s.log[it.created-1].At}
	for _, d := range s.conversationDays(it.ID) {
		day, _ := DayOf(d.Properties[ConversationField])
		if !slices.ContainsFunc(c.Days, day.Equal) {
			c.Days = append(c.Days, day)
		}
	}
	if withHold {
		c.HoldReason, c.Held = s.conversationHolds[it.ID]
	}
	return c
}

func (s *Store) messagesOf(it *Item) []Message {
	out := make([]Message, 0, len(it.Comments))
	for _, c := range it.Comments {
		out = append(out, s.messageOf(it.ID, c))
	}
	return out
}

func (s *Store) messageOf(day ID, c Comment) Message {
	m := Message{ID: c.ID, Author: c.Author, At: c.Created, Edited: c.Edited, Deleted: c.Deleted}
	if c.Deleted {
		return m
	}
	m.Text = c.Text
	given := s.messageReactions[day][c.ID]
	for _, r := range Reactions {
		if people := given[r]; len(people) > 0 {
			m.Reactions = append(m.Reactions, Reaction{Reaction: r, People: slices.Clone(people)})
		}
	}
	return m
}

// normalParticipants adds the caller to the people named, drops
// duplicates and sorts them; a conversation has two people at least.
func normalParticipants(who string, named []string) ([]string, error) {
	out := []string{who}
	for _, p := range named {
		p = strings.TrimSpace(p)
		switch {
		case p == "":
			continue
		case strings.HasPrefix(p, "@"):
			return nil, invalid("a conversation is between people, not with the group %s", p)
		}
		if !slices.Contains(out, p) {
			out = append(out, p)
		}
	}
	switch {
	case len(out) < 2:
		return nil, invalid("a conversation needs someone else")
	case len(out) > MaxConversationParticipants:
		return nil, invalid("a conversation has at most %d people", MaxConversationParticipants)
	}
	slices.Sort(out)
	return out, nil
}

// conversationWith is the live conversation of exactly these people.
func (s *Store) conversationWith(people []string) *Item {
	var found *Item
	for _, it := range s.items {
		if it.Presence == Live && s.isConversation(it) && slices.Equal(participantsOf(it), people) {
			if found == nil || it.created < found.created {
				found = it
			}
		}
	}
	return found
}

// Conversations lists the principal's conversations, the most recently
// opened first.
func (x *Session) Conversations() []Conversation {
	var items []*Item
	for _, it := range x.s.items {
		if it.Presence == Live && x.s.isConversation(it) && x.s.canRead(x.who, it) {
			items = append(items, it)
		}
	}
	slices.SortFunc(items, func(a, b *Item) int { return cmp.Compare(b.created, a.created) })
	out := make([]Conversation, len(items))
	for i, it := range items {
		out[i] = x.s.conversationOf(it, false)
		r := x.reading(it)
		out[i].Unread, out[i].MarkedUnread = r.unread, r.marked
	}
	return out
}

// reading is where the principal stands in a conversation they take part
// in (ADR-0303).
type reading struct {
	// unread counts the messages by others after the principal's mark,
	// deleted ones left out.
	unread int
	// last is the event that added the newest message, by anyone;
	// lastOther that of the newest by someone else, deleted ones left out
	// of both. Zero when there is none.
	last, lastOther int
	// marked is set while the principal keeps the conversation unread by
	// hand.
	marked bool
}

// reading reads the messages of a conversation from the events that added
// them, so each message has its place in the log to compare the
// principal's mark with.
func (x *Session) reading(conv *Item) reading {
	mark := x.read[conv.ID]
	r := reading{marked: mark.Unread}
	for _, d := range x.s.conversationDays(conv.ID) {
		for _, i := range x.s.touching[d.ID] {
			e := x.s.log[i]
			if e.Kind != CommentAdded || e.Item != d.ID {
				continue
			}
			if c, ok := d.comment(e.Comment); !ok || c.Deleted {
				continue
			}
			r.last = max(r.last, e.Seq)
			if e.Actor == x.who {
				continue
			}
			r.lastOther = max(r.lastOther, e.Seq)
			if e.Seq > mark.Seen {
				r.unread++
			}
		}
	}
	return r
}

// UnreadConversations counts the principal's conversations with messages
// they have not read or kept unread by hand, and those messages
// (ADR-0303).
func (x *Session) UnreadConversations() (conversations, messages int) {
	for _, it := range x.s.items {
		if it.Presence == Live && x.s.isConversation(it) && x.s.canRead(x.who, it) {
			if r := x.reading(it); r.unread > 0 || r.marked {
				conversations++
				messages += r.unread
			}
		}
	}
	return conversations, messages
}

// ConversationReadMark is the mark that makes one of the principal's
// conversations read up to its newest message, or, with unread, unread
// from the newest message someone else wrote, as a mail is marked unread
// (ADR-0303). Where nobody else wrote, unread keeps the conversation read
// up to its newest message but marked unread by hand, until it is read
// again. The mark is kept in the accounts, so it is the caller's to
// record; changed is false when the conversation holds nothing to mark.
// A conversation without any message cannot be unread.
func (x *Session) ConversationReadMark(id ID, unread bool) (mark ReadMark, changed bool, err error) {
	it, err := x.readableConversation(id)
	if err != nil {
		return ReadMark{}, false, err
	}
	r := x.reading(it)
	if unread {
		switch {
		case r.lastOther > 0:
			return ReadMark{Seen: r.lastOther - 1}, true, nil
		case r.last > 0:
			return ReadMark{Seen: r.last, Unread: true}, true, nil
		}
		return ReadMark{}, false, invalid("conversation %s holds no message to mark unread", id)
	}
	if r.last == 0 && !r.marked {
		return ReadMark{}, false, nil
	}
	return ReadMark{Seen: r.last}, true, nil
}

// OpenConversation returns the principal's conversation with the people
// named, or opens it when there is none (created). The principal is one
// of its people whether named or not. Opening makes the room of direct
// messages and the type of conversations in the same batch when the
// installation has neither; the single writer runs it as one command, so
// two requests at once open one conversation. Whether the people named
// have accounts is for the caller to check.
func (x *Session) OpenConversation(people []string) (Conversation, bool, error) {
	if x.who == "" {
		return Conversation{}, false, forbidden("only someone signed in opens a conversation")
	}
	people, err := normalParticipants(x.who, people)
	if err != nil {
		return Conversation{}, false, err
	}
	if it := x.s.conversationWith(people); it != nil {
		return x.s.conversationOf(it, false), false, nil
	}
	var events []Event
	room, ok := x.s.conversationRoom()
	if !ok {
		room = x.s.freeConversationRoomKey()
		events = append(events, Event{Kind: SpaceCreated, Space: room, SpaceName: "Direct messages", Purpose: SpaceForConversations, Actor: ConversationActor})
	}
	td, define, err := x.s.conversationType(room)
	if err != nil {
		return Conversation{}, false, err
	}
	if define {
		events = append(events, Event{Kind: TypeDefined, TypeDef: &td, Actor: ConversationActor})
	}
	id := x.s.newID()
	events = append(events,
		Event{Kind: ItemCreated, Item: id, Space: room, TypeName: td.Name, TypeVersion: td.Version, Title: "Conversation"},
		Event{Kind: RestrictionSet, Item: id, Restriction: &Restriction{Read: people, Edit: slices.Clone(people)}})
	for _, p := range people {
		events = append(events, Event{Kind: Watched, Item: id, Principal: p})
	}
	if err := x.s.recordBatch(x.who, events...); err != nil {
		return Conversation{}, false, err
	}
	return x.s.conversationOf(x.s.items[id], false), true, nil
}

// readableConversation is a live conversation the principal takes part
// in; any other item is answered as one that does not exist (D10).
func (x *Session) readableConversation(id ID) (*Item, error) {
	it := x.s.items[id]
	if !x.s.isConversation(it) || it.Presence != Live || !x.s.canRead(x.who, it) {
		return nil, notFound("conversation %s", id)
	}
	return it, nil
}

// Conversation returns one of the principal's conversations.
func (x *Session) Conversation(id ID) (Conversation, error) {
	it, err := x.readableConversation(id)
	if err != nil {
		return Conversation{}, err
	}
	c := x.s.conversationOf(it, false)
	r := x.reading(it)
	c.Unread, c.MarkedUnread = r.unread, r.marked
	return c, nil
}

// ConversationMessages returns the messages of one day of one of the
// principal's conversations, in the order written; none for a day without
// messages.
func (x *Session) ConversationMessages(id ID, day time.Time) ([]Message, error) {
	it, err := x.readableConversation(id)
	if err != nil {
		return nil, err
	}
	day, _ = DayOf(day)
	var out []Message
	for _, d := range x.s.conversationDays(it.ID) {
		if dd, _ := DayOf(d.Properties[ConversationField]); dd.Equal(day) {
			out = append(out, x.s.messagesOf(d)...)
		}
	}
	return out, nil
}

// Say adds a message to one of the principal's conversations, on the
// item of the day it is written, which it makes in the same batch when
// it is the day's first.
func (x *Session) Say(id ID, text string) (Message, error) {
	it, err := x.readableConversation(id)
	if err != nil {
		return Message{}, err
	}
	text = strings.TrimSpace(text)
	switch {
	case text == "":
		return Message{}, invalid("a message says something")
	case utf8.RuneCountInString(text) > MaxMessageRunes:
		return Message{}, invalid("a message has at most %d characters", MaxMessageRunes)
	}
	today, _ := DayOf(x.s.now())
	var day *Item
	for _, d := range x.s.conversationDays(it.ID) {
		if dd, _ := DayOf(d.Properties[ConversationField]); dd.Equal(today) {
			day = d
		}
	}
	cid := x.s.newID()
	var events []Event
	dayID := ID("")
	if day != nil {
		dayID = day.ID
	} else {
		td, ok := x.s.latest(it.Type)
		if !ok || !holdsConversations(td) {
			return Message{}, invalid("the type %s cannot hold conversations", it.Type)
		}
		dayID = x.s.newID()
		events = append(events, Event{Kind: ItemCreated, Item: dayID, Space: it.Space, Parent: it.ID, TypeName: td.Name, TypeVersion: td.Version,
			Title: today.Format(time.DateOnly), Props: Props{ConversationField: today}})
		for _, p := range participantsOf(it) {
			events = append(events, Event{Kind: Watched, Item: dayID, Principal: p})
		}
	}
	events = append(events, Event{Kind: CommentAdded, Item: dayID, Comment: cid, Text: text})
	if err := x.s.recordBatch(x.who, events...); err != nil {
		return Message{}, err
	}
	c, _ := x.s.items[dayID].comment(cid)
	return x.s.messageOf(dayID, *c), nil
}

// message finds a message of a conversation: the item of its day and the
// message.
func (s *Store) message(conv, id ID) (*Item, *Comment, error) {
	for _, d := range s.conversationDays(conv) {
		if c, ok := d.comment(id); ok {
			return d, c, nil
		}
	}
	return nil, nil, notFound("message %s", id)
}

// ownMessage is a message of one of the principal's conversations that the
// principal wrote and has not deleted.
func (x *Session) ownMessage(conv, id ID) (*Item, *Comment, error) {
	if _, err := x.readableConversation(conv); err != nil {
		return nil, nil, err
	}
	d, c, err := x.s.message(conv, id)
	if err != nil {
		return nil, nil, err
	}
	switch {
	case c.Author != x.who:
		return nil, nil, forbidden("only its author changes a message")
	case c.Deleted:
		return nil, nil, invalid("message %s is deleted", id)
	}
	return d, c, nil
}

// EditMessage replaces the text of one of the principal's own messages.
// The earlier text stays in the encrypted log until its day is erased
// (ADR-0035).
func (x *Session) EditMessage(conv, id ID, text string) (Message, error) {
	d, c, err := x.ownMessage(conv, id)
	if err != nil {
		return Message{}, err
	}
	text = strings.TrimSpace(text)
	switch {
	case text == "":
		return Message{}, invalid("a message says something; delete it instead")
	case utf8.RuneCountInString(text) > MaxMessageRunes:
		return Message{}, invalid("a message has at most %d characters", MaxMessageRunes)
	case text == c.Text:
		return x.s.messageOf(d.ID, *c), nil
	}
	if err := x.s.record(x.who, Event{Kind: CommentEdited, Item: d.ID, Comment: id, Text: text}); err != nil {
		return Message{}, err
	}
	c, _ = x.s.items[d.ID].comment(id)
	return x.s.messageOf(d.ID, *c), nil
}

// DeleteMessage hides one of the principal's own messages from everyone;
// it stays in its place, without text and reactions.
func (x *Session) DeleteMessage(conv, id ID) error {
	d, _, err := x.ownMessage(conv, id)
	if err != nil {
		return err
	}
	return x.s.record(x.who, Event{Kind: CommentDeleted, Item: d.ID, Comment: id})
}

// React gives (on) or takes back the principal's reaction to a message of
// one of their conversations; giving one given already, or taking back one
// not given, changes nothing.
func (x *Session) React(conv, id ID, reaction string, on bool) (Message, error) {
	reaction, ok := knownReaction(reaction)
	if !ok {
		return Message{}, invalid("a reaction is one of %s", strings.Join(Reactions, " "))
	}
	if _, err := x.readableConversation(conv); err != nil {
		return Message{}, err
	}
	d, c, err := x.s.message(conv, id)
	if err != nil {
		return Message{}, err
	}
	if c.Deleted {
		return Message{}, invalid("message %s is deleted", id)
	}
	given := slices.Contains(x.s.messageReactions[d.ID][id][reaction], x.who)
	if given != on {
		kind := MessageReactionAdded
		if !on {
			kind = MessageReactionRemoved
		}
		if err := x.s.record(x.who, Event{Kind: kind, Item: d.ID, Comment: id, Reaction: reaction}); err != nil {
			return Message{}, err
		}
	}
	c, _ = x.s.items[d.ID].comment(id)
	return x.s.messageOf(d.ID, *c), nil
}

// ConversationOf names the conversation an item of the room of direct
// messages belongs to — the conversation itself or one of its days — and
// its people; ok is false for any other item. It is for the server's live
// delivery, which tells each participant that their conversation changed.
func (s *Store) ConversationOf(id ID) (conv ID, people []string, ok bool) {
	it := s.items[id]
	if it == nil || !s.isConversationRoom(it.Space) {
		return "", nil, false
	}
	if it.Parent != "" {
		it = s.items[it.Parent]
	}
	if it == nil || !s.isConversation(it) {
		return "", nil, false
	}
	return it.ID, participantsOf(it), true
}

// ConversationsChangedAfter names the conversations that events after seq
// changed — a message written, edited or deleted, a reaction, a day
// removed — each with its people, and the newest sequence number. An
// inspection or a hold is no change its people are told of.
func (s *Store) ConversationsChangedAfter(seq int) (changed map[ID][]string, last int) {
	last = s.Seq()
	if seq < 0 {
		seq = 0
	}
	for _, e := range s.log[min(seq, len(s.log)):] {
		if e.Item == "" || e.Kind == ConversationInspected || e.Kind == ConversationHeld || e.Kind == ConversationReleased {
			continue
		}
		ids := []ID{e.Item}
		if e.Kind == ItemPurged || e.Kind == ItemTrashed {
			ids = append(ids, e.Members...)
		}
		for _, id := range ids {
			if conv, people, ok := s.ConversationOf(id); ok {
				if changed == nil {
					changed = map[ID][]string{}
				}
				changed[conv] = people
			}
		}
	}
	return changed, last
}

// --- inspection ---------------------------------------------------------------

func (x *Session) inspector(reason string) (string, error) {
	if !x.s.hasSystemRole(x.who, RoleInspection) {
		return "", forbidden("%s may not inspect conversations", x.who)
	}
	reason = strings.TrimSpace(reason)
	switch {
	case reason == "":
		return "", invalid("an inspection needs a reason")
	case utf8.RuneCountInString(reason) > MaxInspectionReason:
		return "", invalid("a reason has at most %d characters", MaxInspectionReason)
	}
	return reason, nil
}

// conversationToInspect is a live conversation, for an inspector; any
// other item is answered as one that does not exist.
func (s *Store) conversationToInspect(id ID) (*Item, error) {
	it := s.items[id]
	if !s.isConversation(it) || it.Presence != Live {
		return nil, notFound("conversation %s", id)
	}
	return it, nil
}

// FindConversationsOf lists, for a holder of RoleInspection, the
// conversations a person takes part in, without their messages. The
// search is recorded with its reason (ConversationInspected naming the
// person in Principal), before anything is answered.
func (x *Session) FindConversationsOf(person, reason string) ([]Conversation, error) {
	reason, err := x.inspector(reason)
	if err != nil {
		return nil, err
	}
	if person = strings.TrimSpace(person); person == "" {
		return nil, invalid("name the person whose conversations are looked for")
	}
	if err := x.s.record(x.who, Event{Kind: ConversationInspected, Principal: person, Reason: reason}); err != nil {
		return nil, err
	}
	var items []*Item
	for _, it := range x.s.items {
		if it.Presence == Live && x.s.isConversation(it) && slices.Contains(it.Restriction.Read, person) {
			items = append(items, it)
		}
	}
	slices.SortFunc(items, func(a, b *Item) int { return cmp.Compare(a.created, b.created) })
	out := make([]Conversation, len(items))
	for i, it := range items {
		out[i] = x.s.conversationOf(it, true)
	}
	return out, nil
}

// InspectConversation returns, for a holder of RoleInspection, a
// conversation and every message it still holds, day by day. The
// inspection is recorded with its reason before anything is answered.
func (x *Session) InspectConversation(id ID, reason string) (Conversation, []ConversationDay, error) {
	reason, err := x.inspector(reason)
	if err != nil {
		return Conversation{}, nil, err
	}
	it, err := x.s.conversationToInspect(id)
	if err != nil {
		return Conversation{}, nil, err
	}
	if err := x.s.record(x.who, Event{Kind: ConversationInspected, Item: id, Reason: reason}); err != nil {
		return Conversation{}, nil, err
	}
	var days []ConversationDay
	for _, d := range x.s.conversationDays(it.ID) {
		day, _ := DayOf(d.Properties[ConversationField])
		if n := len(days); n > 0 && days[n-1].Day.Equal(day) {
			days[n-1].Messages = append(days[n-1].Messages, x.s.messagesOf(d)...)
			continue
		}
		days = append(days, ConversationDay{Day: day, Messages: x.s.messagesOf(d)})
	}
	return x.s.conversationOf(it, true), days, nil
}

// HoldConversation keeps a conversation from the retention rules, for a
// holder of RoleInspection, with a reason; holding a held conversation
// again replaces the reason.
func (x *Session) HoldConversation(id ID, reason string) error {
	reason, err := x.inspector(reason)
	if err != nil {
		return err
	}
	if _, err := x.s.conversationToInspect(id); err != nil {
		return err
	}
	if cur, ok := x.s.conversationHolds[id]; ok && cur == reason {
		return nil
	}
	return x.s.record(x.who, Event{Kind: ConversationHeld, Item: id, Reason: reason})
}

// ReleaseConversation lets the retention rules apply to a held
// conversation again, for a holder of RoleInspection.
func (x *Session) ReleaseConversation(id ID) error {
	if !x.s.hasSystemRole(x.who, RoleInspection) {
		return forbidden("%s may not release conversations", x.who)
	}
	if _, ok := x.s.conversationHolds[id]; !ok {
		if _, err := x.s.conversationToInspect(id); err != nil {
			return err
		}
		return nil
	}
	return x.s.record(x.who, Event{Kind: ConversationReleased, Item: id})
}

func (s *Store) applyConversation(e Event) {
	switch e.Kind {
	case ConversationHeld:
		if s.conversationHolds == nil {
			s.conversationHolds = map[ID]string{}
		}
		s.conversationHolds[e.Item] = e.Reason
	case ConversationReleased:
		delete(s.conversationHolds, e.Item)
	case MessageReactionAdded, MessageReactionRemoved:
		if s.messageReactions == nil {
			s.messageReactions = map[ID]map[ID]map[string][]string{}
		}
		day := s.messageReactions[e.Item]
		if day == nil {
			day = map[ID]map[string][]string{}
			s.messageReactions[e.Item] = day
		}
		msg := day[e.Comment]
		if msg == nil {
			msg = map[string][]string{}
			day[e.Comment] = msg
		}
		people := slices.DeleteFunc(msg[e.Reaction], func(p string) bool { return p == e.Actor })
		if e.Kind == MessageReactionAdded {
			people = append(people, e.Actor)
		}
		if len(people) == 0 {
			delete(msg, e.Reaction)
		} else {
			msg[e.Reaction] = people
		}
	}
	// ConversationInspected changes nothing: the log keeps it.
}

// --- retention ---------------------------------------------------------------

// ConversationExpiry says what the retention rules remove: the days of a
// conversation older than MessagesBefore, and whole conversations none of
// whose people has an account any more (Alive) and whose newest day, or
// opening when they have none, is older than OrphanedBefore. A zero time
// removes nothing of its kind.
type ConversationExpiry struct {
	MessagesBefore time.Time
	OrphanedBefore time.Time
	Alive          func(principal string) bool
}

// ExpiredConversations counts what the rules would remove now: days of
// messages, and whole conversations. It changes nothing.
func (s *Store) ExpiredConversations(r ConversationExpiry) (days, conversations int) {
	for _, x := range s.expired(r) {
		if s.isConversation(s.items[x]) {
			conversations++
		} else {
			days++
		}
	}
	return days, conversations
}

// expired lists what the rules remove, oldest first: whole conversations,
// then days of the others. A held conversation and what is referenced from
// outside it (D8) stay.
func (s *Store) expired(r ConversationExpiry) []ID {
	var whole, days []*Item
	gone := map[ID]bool{}
	for _, it := range s.items {
		if it.Presence != Live || !s.isConversation(it) {
			continue
		}
		if _, held := s.conversationHolds[it.ID]; held {
			continue
		}
		ds := s.conversationDays(it.ID)
		if !r.OrphanedBefore.IsZero() && r.Alive != nil && !slices.ContainsFunc(participantsOf(it), r.Alive) {
			last := s.log[it.created-1].At
			if n := len(ds); n > 0 {
				last, _ = DayOf(ds[n-1].Properties[ConversationField])
			}
			if last.Before(r.OrphanedBefore) && len(s.referrers(it.ID)) == 0 {
				whole = append(whole, it)
				gone[it.ID] = true
				continue
			}
		}
		if r.MessagesBefore.IsZero() {
			continue
		}
		for _, d := range ds {
			if day, _ := DayOf(d.Properties[ConversationField]); day.Before(r.MessagesBefore) && len(s.referrers(d.ID)) == 0 {
				days = append(days, d)
			}
		}
	}
	byAge := func(a, b *Item) int { return cmp.Compare(a.created, b.created) }
	slices.SortFunc(whole, byAge)
	slices.SortFunc(days, byAge)
	out := make([]ID, 0, len(whole)+len(days))
	for _, it := range whole {
		out = append(out, it.ID)
	}
	for _, d := range days {
		out = append(out, d.ID)
	}
	return out
}

// ExpireConversations removes for good what the rules remove, at most
// limit entries, oldest first, as the actor ConversationActor. Each entry —
// a day, or a whole conversation with its days — is one batch that
// trashes and purges it, so its key is destroyed and its messages can no
// longer be read, from the log either (ADR-0026).
func (s *Store) ExpireConversations(r ConversationExpiry, limit int) (days, conversations int, err error) {
	for _, id := range s.expired(r) {
		if days+conversations >= limit {
			break
		}
		var members []ID
		for _, m := range s.subtree(id) {
			if s.items[m].Presence == Live {
				members = append(members, m)
			}
		}
		if err := s.recordBatch(ConversationActor,
			Event{Kind: ItemTrashed, Item: id, Members: members},
			Event{Kind: ItemPurged, Item: id, Members: slices.Clone(members)}); err != nil {
			return days, conversations, err
		}
		if s.items[id].Parent == "" {
			conversations++
		} else {
			days++
		}
	}
	return days, conversations, nil
}
