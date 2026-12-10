package item

import (
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestAConversationIsOpenedOnceForItsPeopleInAHiddenRoom(t *testing.T) {
	s := setup(t)
	anna := s.As("anna")
	c, created, err := anna.OpenConversation([]string{"ben"})
	noErr(t, err)
	if !created || !slices.Equal(c.Participants, []string{"anna", "ben"}) {
		t.Fatalf("opened %+v, created %v", c, created)
	}
	again, created, err := s.As("ben").OpenConversation([]string{"anna", "anna"})
	noErr(t, err)
	if created || again.ID != c.ID {
		t.Fatalf("ben opened %+v, created %v; want anna's conversation", again, created)
	}
	room := s.items[c.ID].Space
	if !s.IsConversationRoom(room) {
		t.Fatalf("the conversation is in %s, not the room of direct messages", room)
	}
	for _, who := range []string{"anna", "ben", "admin", "cleo"} {
		for _, sp := range s.As(who).Spaces() {
			if sp.Key == room {
				t.Errorf("%s lists the room of direct messages", who)
			}
		}
	}
	if got := anna.Conversations(); len(got) != 1 || got[0].ID != c.ID {
		t.Errorf("anna's conversations: %+v", got)
	}
	if got := s.As("cleo").Conversations(); len(got) != 0 {
		t.Errorf("cleo's conversations: %+v", got)
	}
	// The type of conversations is the room's own (ADR-0201): no other
	// room offers it for new items.
	if td, ok := s.latest(ConversationType); !ok || td.Space != room || td.UsableIn("PLAT") {
		t.Errorf("the type of conversations is %+v; want a type of %s alone", td, room)
	}
}

func TestAConversationNeedsSomeoneElseAndPeopleOnly(t *testing.T) {
	s := setup(t)
	anna := s.As("anna")
	for name, people := range map[string][]string{
		"alone":   {"anna"},
		"nobody":  {"", " "},
		"a group": {"ben", "@team"},
	} {
		if _, _, err := anna.OpenConversation(people); !errors.Is(err, ErrValidation) {
			t.Errorf("%s: %v, want a validation error", name, err)
		}
	}
	many := make([]string, MaxConversationParticipants)
	for i := range many {
		many[i] = "p" + string(rune('a'+i))
	}
	if _, _, err := anna.OpenConversation(many); !errors.Is(err, ErrValidation) {
		t.Errorf("%d others: %v, want a validation error", len(many), err)
	}
}

func TestOnlyTheParticipantsReadAConversationAdministratorsIncluded(t *testing.T) {
	s := setup(t)
	anna := s.As("anna")
	c, _, err := anna.OpenConversation([]string{"ben"})
	noErr(t, err)
	_, err = anna.Say(c.ID, "Hallo Ben")
	noErr(t, err)
	day := s.As("ben").Conversations()[0].Days[0]
	if msgs, err := s.As("ben").ConversationMessages(c.ID, day); err != nil || len(msgs) != 1 || msgs[0].Text != "Hallo Ben" || msgs[0].Author != "anna" {
		t.Fatalf("ben reads %+v, %v", msgs, err)
	}
	dayItem := s.conversationDays(c.ID)[0].ID
	for _, who := range []string{"admin", "cleo"} {
		x := s.As(who)
		if _, err := x.Get(c.ID); !errors.Is(err, ErrNotFound) {
			t.Errorf("%s gets the conversation: %v", who, err)
		}
		if _, err := x.Get(dayItem); !errors.Is(err, ErrNotFound) {
			t.Errorf("%s gets its day: %v", who, err)
		}
		if _, err := x.ConversationMessages(c.ID, day); !errors.Is(err, ErrNotFound) {
			t.Errorf("%s reads its messages: %v", who, err)
		}
		if _, err := x.Say(c.ID, "hi"); !errors.Is(err, ErrNotFound) {
			t.Errorf("%s writes into it: %v", who, err)
		}
		if hits, _ := x.Search("Hallo", Query{}); len(hits) != 0 {
			t.Errorf("%s finds it: %+v", who, hits)
		}
	}
	if hits, _ := s.As("ben").Search("Hallo", Query{}); len(hits) == 0 {
		t.Error("ben does not find the message")
	}
}

func TestAConversationIsChangedByItsOwnCommandsOnly(t *testing.T) {
	s := setup(t)
	anna := s.As("anna")
	c, _, err := anna.OpenConversation([]string{"ben"})
	noErr(t, err)
	_, err = anna.Say(c.ID, "eins")
	noErr(t, err)
	room := s.items[c.ID].Space
	if err := anna.Restrict(c.ID, Restriction{Read: []string{"anna"}}); !errors.Is(err, ErrForbidden) {
		t.Errorf("anna takes ben out: %v", err)
	}
	if err := anna.Trash(c.ID); err == nil {
		t.Error("anna trashes the conversation")
	}
	if err := anna.SetTitle(c.ID, "Geheim"); !errors.Is(err, ErrForbidden) {
		t.Errorf("anna renames it: %v", err)
	}
	if _, err := anna.Comment(c.ID, NewComment{Text: "neben"}); !errors.Is(err, ErrForbidden) {
		t.Errorf("anna comments beside the messages: %v", err)
	}
	if _, err := anna.Create(NewItem{Space: room, Type: ConversationType, Title: "x"}); err == nil {
		t.Error("anna creates an item in the room of direct messages")
	}
	if _, err := s.As("admin").Create(NewItem{Space: room, Type: ConversationType, Title: "x"}); err == nil {
		t.Error("an administrator creates an item in the room of direct messages")
	}
}

func TestMessagesOfADayShareItsItem(t *testing.T) {
	s := setup(t)
	anna, ben := s.As("anna"), s.As("ben")
	c, _, err := anna.OpenConversation([]string{"ben"})
	noErr(t, err)
	_, err = anna.Say(c.ID, "eins")
	noErr(t, err)
	_, err = ben.Say(c.ID, "zwei")
	noErr(t, err)
	if _, err := ben.Say(c.ID, "   "); !errors.Is(err, ErrValidation) {
		t.Errorf("an empty message: %v", err)
	}
	if days := s.conversationDays(c.ID); len(days) != 1 || len(days[0].Comments) != 2 {
		t.Fatalf("days %d, want one with both messages", len(days))
	}
	got, err := anna.Conversation(c.ID)
	noErr(t, err)
	if len(got.Days) != 1 {
		t.Errorf("days %v", got.Days)
	}
}

func TestSensitiveDataDoesNotShutAParticipantOut(t *testing.T) {
	s := setup(t)
	anna := s.As("anna")
	c, _, err := anna.OpenConversation([]string{"ben"})
	noErr(t, err)
	_, err = anna.Say(c.ID, "IBAN CH93 0076 2011 6238 5295 7")
	noErr(t, err)
	day := anna.Conversations()[0].Days[0]
	if msgs, err := s.As("ben").ConversationMessages(c.ID, day); err != nil || len(msgs) != 1 {
		t.Fatalf("ben reads %+v, %v", msgs, err)
	}
}

func TestAnInspectionNeedsTheRoleAndAReasonAndIsRecorded(t *testing.T) {
	s := setup(t)
	anna := s.As("anna")
	c, _, err := anna.OpenConversation([]string{"ben"})
	noErr(t, err)
	_, err = anna.Say(c.ID, "vertraulich")
	noErr(t, err)
	if _, _, err := s.As("admin").InspectConversation(c.ID, "Verdacht"); !errors.Is(err, ErrForbidden) {
		t.Errorf("an administrator inspects: %v", err)
	}
	noErr(t, s.GrantSystemRole("admin", "ines", RoleInspection))
	ines := s.As("ines")
	if _, _, err := ines.InspectConversation(c.ID, " "); !errors.Is(err, ErrValidation) {
		t.Errorf("without a reason: %v", err)
	}
	if _, _, err := ines.InspectConversation("nothing", "Verdacht"); !errors.Is(err, ErrNotFound) {
		t.Errorf("an unknown conversation: %v", err)
	}
	got, days, err := ines.InspectConversation(c.ID, "Untersuchung 2026-17")
	noErr(t, err)
	if got.ID != c.ID || len(days) != 1 || days[0].Messages[0].Text != "vertraulich" {
		t.Fatalf("inspected %+v %+v", got, days)
	}
	last := s.log[len(s.log)-1]
	if last.Kind != ConversationInspected || last.Item != c.ID || last.Reason != "Untersuchung 2026-17" || last.Actor != "ines" {
		t.Errorf("recorded %+v", last)
	}
	found, err := ines.FindConversationsOf("ben", "Untersuchung 2026-17")
	noErr(t, err)
	if len(found) != 1 || found[0].ID != c.ID {
		t.Errorf("found %+v", found)
	}
	if last := s.log[len(s.log)-1]; last.Kind != ConversationInspected || last.Principal != "ben" || last.Item != "" {
		t.Errorf("the search recorded %+v", last)
	}
	if _, err := ines.Get(c.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("an inspector reads the conversation outside an inspection: %v", err)
	}
}

func TestRetentionRemovesOldDaysAndOrphanedConversationsButNotHeldOnes(t *testing.T) {
	s := setup(t)
	anna := s.As("anna")
	kept, _, err := anna.OpenConversation([]string{"ben"})
	noErr(t, err)
	_, err = anna.Say(kept.ID, "behalten")
	noErr(t, err)
	old, _, err := anna.OpenConversation([]string{"cleo"})
	noErr(t, err)
	_, err = anna.Say(old.ID, "weg")
	noErr(t, err)
	orphan, _, err := s.As("dora").OpenConversation([]string{"emil"})
	noErr(t, err)
	_, err = s.As("dora").Say(orphan.ID, "verwaist")
	noErr(t, err)
	noErr(t, s.GrantSystemRole("admin", "ines", RoleInspection))
	noErr(t, s.As("ines").HoldConversation(kept.ID, "Verfahren 12"))

	future := time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)
	gone := map[string]bool{"dora": true, "emil": true}
	rules := ConversationExpiry{MessagesBefore: future, OrphanedBefore: future, Alive: func(p string) bool { return !gone[p] }}
	if days, convs := s.ExpiredConversations(rules); days != 1 || convs != 1 {
		t.Fatalf("expired %d days, %d conversations; want 1 and 1", days, convs)
	}
	oldDay := s.conversationDays(old.ID)[0].ID
	days, convs, err := s.ExpireConversations(rules, 100)
	noErr(t, err)
	if days != 1 || convs != 1 {
		t.Fatalf("removed %d days, %d conversations", days, convs)
	}
	if s.items[oldDay].Presence != Purged || s.items[orphan.ID].Presence != Purged {
		t.Errorf("not purged: day %s, orphan %s", s.items[oldDay].Presence, s.items[orphan.ID].Presence)
	}
	if s.items[old.ID].Presence != Live {
		t.Errorf("the conversation of an old day is %s; only the day goes", s.items[old.ID].Presence)
	}
	if got, err := anna.Conversation(kept.ID); err != nil || len(got.Days) != 1 {
		t.Errorf("the held conversation: %+v, %v", got, err)
	}
	noErr(t, s.As("ines").ReleaseConversation(kept.ID))
	if days, _ := s.ExpiredConversations(rules); days != 1 {
		t.Errorf("released, %d days expire; want 1", days)
	}
	if _, convs := s.ExpiredConversations(ConversationExpiry{MessagesBefore: future}); convs != 0 {
		t.Errorf("without a rule for orphans, %d conversations expire", convs)
	}
	if err := s.As("anna").HoldConversation(kept.ID, "x"); !errors.Is(err, ErrForbidden) {
		t.Errorf("anna holds: %v", err)
	}
}

func TestAnInspectionIsNotInTheFeedOrHistoryOfTheParticipants(t *testing.T) {
	s := setup(t)
	anna := s.As("anna")
	c, _, err := anna.OpenConversation([]string{"ben"})
	noErr(t, err)
	_, err = anna.Say(c.ID, "eins")
	noErr(t, err)
	before := s.Seq()
	noErr(t, s.GrantSystemRole("admin", "ines", RoleInspection))
	ines := s.As("ines")
	_, _, err = ines.InspectConversation(c.ID, "Fall 3")
	noErr(t, err)
	noErr(t, ines.HoldConversation(c.ID, "Fall 3"))
	for _, who := range []string{"anna", "ben"} {
		if got, _ := s.As(who).Changes(before, 100); len(got) != 0 {
			t.Errorf("%s's feed shows %+v", who, got)
		}
	}
	h, err := anna.History(c.ID)
	noErr(t, err)
	for _, e := range h {
		if e.Kind == ConversationInspected || e.Kind == ConversationHeld {
			t.Errorf("the history shows %s", e.Kind)
		}
	}
}

func TestOnlyItsAuthorEditsOrDeletesAMessage(t *testing.T) {
	s := setup(t)
	anna, ben := s.As("anna"), s.As("ben")
	c, _, err := anna.OpenConversation([]string{"ben"})
	noErr(t, err)
	m, err := anna.Say(c.ID, "Treffen um 9")
	noErr(t, err)
	if _, err := ben.EditMessage(c.ID, m.ID, "Treffen um 10"); !errors.Is(err, ErrForbidden) {
		t.Errorf("ben edits anna's message: %v", err)
	}
	if err := ben.DeleteMessage(c.ID, m.ID); !errors.Is(err, ErrForbidden) {
		t.Errorf("ben deletes anna's message: %v", err)
	}
	if _, err := s.As("cleo").EditMessage(c.ID, m.ID, "x"); !errors.Is(err, ErrNotFound) {
		t.Errorf("cleo edits it: %v", err)
	}
	if _, err := anna.EditMessage(c.ID, m.ID, " "); !errors.Is(err, ErrValidation) {
		t.Errorf("an empty text: %v", err)
	}
	edited, err := anna.EditMessage(c.ID, m.ID, "Treffen um 10")
	noErr(t, err)
	if edited.Text != "Treffen um 10" || edited.Edited.IsZero() {
		t.Fatalf("edited %+v", edited)
	}
	noErr(t, anna.DeleteMessage(c.ID, m.ID))
	if err := anna.DeleteMessage(c.ID, m.ID); !errors.Is(err, ErrValidation) {
		t.Errorf("deleted twice: %v", err)
	}
	msgs, err := ben.ConversationMessages(c.ID, edited.At)
	noErr(t, err)
	if len(msgs) != 1 || !msgs[0].Deleted || msgs[0].Text != "" {
		t.Fatalf("ben reads %+v", msgs)
	}
}

func TestReactionsAreGivenAndTakenBackOncePerPerson(t *testing.T) {
	s := setup(t)
	anna, ben := s.As("anna"), s.As("ben")
	c, _, err := anna.OpenConversation([]string{"ben"})
	noErr(t, err)
	m, err := anna.Say(c.ID, "Fertig!")
	noErr(t, err)
	if _, err := ben.React(c.ID, m.ID, "🙈", true); !errors.Is(err, ErrValidation) {
		t.Errorf("a reaction outside the set: %v", err)
	}
	if _, err := s.As("cleo").React(c.ID, m.ID, "👍", true); !errors.Is(err, ErrNotFound) {
		t.Errorf("cleo reacts: %v", err)
	}
	_, err = ben.React(c.ID, m.ID, "🎉", true)
	noErr(t, err)
	_, err = ben.React(c.ID, m.ID, "🎉", true)
	noErr(t, err)
	got, err := anna.React(c.ID, m.ID, "👍", true)
	noErr(t, err)
	want := []Reaction{{Reaction: "👍", People: []string{"anna"}}, {Reaction: "🎉", People: []string{"ben"}}}
	if fmt.Sprint(got.Reactions) != fmt.Sprint(want) {
		t.Fatalf("reactions %+v, want %+v", got.Reactions, want)
	}
	got, err = ben.React(c.ID, m.ID, "🎉", false)
	noErr(t, err)
	if len(got.Reactions) != 1 {
		t.Errorf("taken back: %+v", got.Reactions)
	}
	if feed, _ := anna.Changes(0, 1000); slices.ContainsFunc(feed, func(ch Change) bool { return s.log[ch.Seq-1].Kind == MessageReactionAdded }) {
		t.Error("a reaction reaches the feed")
	}
	// A purged day takes its reactions with it.
	day := s.conversationDays(c.ID)[0].ID
	_, _, err = s.ExpireConversations(ConversationExpiry{MessagesBefore: time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)}, 10)
	noErr(t, err)
	if _, ok := s.messageReactions[day]; ok {
		t.Error("the reactions of a purged day are kept")
	}
}

// A reaction is the same with or without its variation selector: a
// browser, a keyboard or a proxy on the way may give or drop U+FE0F, and
// "\u2764" is the heart of the set all the same, kept in the set's form.
func TestAReactionIsTakenWithOrWithoutItsVariationSelector(t *testing.T) {
	s := setup(t)
	anna, ben := s.As("anna"), s.As("ben")
	c, _, err := anna.OpenConversation([]string{"ben"})
	noErr(t, err)
	m, err := anna.Say(c.ID, "Danke")
	noErr(t, err)
	got, err := ben.React(c.ID, m.ID, "\u2764", true)
	noErr(t, err)
	if want := []Reaction{{Reaction: "\u2764\ufe0f", People: []string{"ben"}}}; fmt.Sprint(got.Reactions) != fmt.Sprint(want) {
		t.Fatalf("reactions %+v, want %+v", got.Reactions, want)
	}
	got, err = anna.React(c.ID, m.ID, "\u2705\ufe0f", true)
	noErr(t, err)
	if len(got.Reactions) != 2 || got.Reactions[1].Reaction != "\u2705" {
		t.Fatalf("reactions %+v", got.Reactions)
	}
	got, err = ben.React(c.ID, m.ID, "\u2764\ufe0f", false)
	noErr(t, err)
	if len(got.Reactions) != 1 {
		t.Errorf("taken back: %+v", got.Reactions)
	}
	if _, err := ben.React(c.ID, m.ID, "\ufe0f", true); !errors.Is(err, ErrValidation) {
		t.Errorf("a variation selector alone: %v", err)
	}
}

// Every reaction is taken by its name as well as by its emoji, and by an
// emoji that a proxy encoded twice or read as Latin-1 on the way; each is
// recorded in the set's own form.
func TestEveryReactionIsTakenByItsNameAndByAMangledEmoji(t *testing.T) {
	s := setup(t)
	anna := s.As("anna")
	c, _, err := anna.OpenConversation([]string{"ben"})
	noErr(t, err)
	m, err := anna.Say(c.ID, "Danke")
	noErr(t, err)
	if len(ReactionNames) != len(Reactions) {
		t.Fatalf("%d names for %d reactions", len(ReactionNames), len(Reactions))
	}
	latin1 := func(s string) string {
		var b strings.Builder
		for _, c := range []byte(s) {
			b.WriteRune(rune(c))
		}
		return b.String()
	}
	for i, r := range Reactions {
		name := ReactionNames[i]
		for _, given := range []string{name, strings.ToUpper(name), r, url.PathEscape(r), latin1(r)} {
			got, err := anna.React(c.ID, m.ID, given, true)
			if err != nil {
				t.Fatalf("%q for %s: %v", given, r, err)
			}
			if len(got.Reactions) != 1 || got.Reactions[0].Reaction != r {
				t.Fatalf("%q for %s: %+v", given, r, got.Reactions)
			}
			got, err = anna.React(c.ID, m.ID, given, false)
			noErr(t, err)
			if len(got.Reactions) != 0 {
				t.Fatalf("%q for %s not taken back: %+v", given, r, got.Reactions)
			}
		}
	}
	for _, bad := range []string{"", "🙈", "heart2", "%", "%F0%9F", "0"} {
		if _, err := anna.React(c.ID, m.ID, bad, true); !errors.Is(err, ErrValidation) {
			t.Errorf("%q: %v", bad, err)
		}
	}
}

func TestConversationOfNamesTheConversationOfADay(t *testing.T) {
	s := setup(t)
	anna := s.As("anna")
	c, _, err := anna.OpenConversation([]string{"ben"})
	noErr(t, err)
	_, err = anna.Say(c.ID, "eins")
	noErr(t, err)
	day := s.conversationDays(c.ID)[0].ID
	for _, id := range []ID{c.ID, day} {
		if conv, people, ok := s.ConversationOf(id); !ok || conv != c.ID || !slices.Equal(people, []string{"anna", "ben"}) {
			t.Errorf("ConversationOf(%s) = %s %v %v", id, conv, people, ok)
		}
	}
	page := mustItem(t)(s.Create("admin", NewItem{Space: "PLAT", Type: "page", Title: "Seite"}))
	if _, _, ok := s.ConversationOf(page.ID); ok {
		t.Error("a page is a conversation")
	}
}

// A message by someone else is unread until the mark of its reader passes
// it; one's own messages and deleted ones never are, and marking a
// conversation unread makes its newest message by someone else unread
// again (ADR-0303).
func TestMessagesAreUnreadUntilTheReadersMarkPassesThem(t *testing.T) {
	s := setup(t)
	anna, ben := s.As("anna"), s.As("ben")
	c, _, err := anna.OpenConversation([]string{"ben"})
	noErr(t, err)
	if mark, changed, err := ben.ConversationReadMark(c.ID, false); err != nil || changed || mark != (ReadMark{}) {
		t.Errorf("an empty conversation marked read: %+v %v %v", mark, changed, err)
	}
	if _, _, err := ben.ConversationReadMark(c.ID, true); !errors.Is(err, ErrValidation) {
		t.Errorf("an empty conversation marked unread: %v", err)
	}
	_, err = anna.Say(c.ID, "eins")
	noErr(t, err)
	two, err := anna.Say(c.ID, "zwei")
	noErr(t, err)
	_, err = ben.Say(c.ID, "drei")
	noErr(t, err)
	unread := func(x *Session) int {
		t.Helper()
		got, err := x.Conversation(c.ID)
		noErr(t, err)
		return got.Unread
	}
	if n := unread(ben); n != 2 {
		t.Errorf("ben has %d unread, want anna's two", n)
	}
	if n := unread(anna); n != 1 {
		t.Errorf("anna has %d unread, want ben's one", n)
	}
	if n, m := ben.UnreadConversations(); n != 1 || m != 2 {
		t.Errorf("ben's unread conversations %d with %d messages", n, m)
	}
	mark, changed, err := ben.ConversationReadMark(c.ID, false)
	noErr(t, err)
	if !changed || mark != (ReadMark{Seen: s.Seq()}) {
		t.Fatalf("read mark %+v (%v), want the newest message %d", mark, changed, s.Seq())
	}
	read := ben.ReadConversations(map[ID]ReadMark{c.ID: mark})
	if n := unread(read); n != 0 {
		t.Errorf("ben has %d unread after reading", n)
	}
	if n, m := read.UnreadConversations(); n != 0 || m != 0 {
		t.Errorf("ben's unread conversations after reading %d with %d messages", n, m)
	}
	if got := read.Conversations(); len(got) != 1 || got[0].Unread != 0 {
		t.Errorf("ben's list after reading %+v", got)
	}
	// Marked unread: anna's newest message is unread again, not the one
	// ben wrote after it.
	back, changed, err := ben.ConversationReadMark(c.ID, true)
	noErr(t, err)
	if !changed || unread(ben.ReadConversations(map[ID]ReadMark{c.ID: back})) != 1 {
		t.Errorf("marked unread at %+v: %d unread, want one", back, unread(ben.ReadConversations(map[ID]ReadMark{c.ID: back})))
	}
	// A deleted message is not waiting to be read.
	noErr(t, anna.DeleteMessage(c.ID, two.ID))
	if n := unread(ben); n != 1 {
		t.Errorf("ben has %d unread after anna deleted one, want one", n)
	}
	// Only participants have a mark to make.
	if _, _, err := s.As("cleo").ConversationReadMark(c.ID, false); !errors.Is(err, ErrNotFound) {
		t.Errorf("cleo marks a conversation she takes no part in: %v", err)
	}
}

// A conversation in which nobody else wrote is marked unread by hand: it
// stays read up to its newest message, counts as an unread conversation
// without an unread message, and is read again once it is opened
// (ADR-0303).
func TestAConversationWithOnlyOnesOwnMessagesIsMarkedUnreadByHand(t *testing.T) {
	s := setup(t)
	anna := s.As("anna")
	c, _, err := anna.OpenConversation([]string{"ben"})
	noErr(t, err)
	_, err = anna.Say(c.ID, "Hallo Ben")
	noErr(t, err)
	mark, changed, err := anna.ConversationReadMark(c.ID, true)
	noErr(t, err)
	if !changed || mark != (ReadMark{Seen: s.Seq(), Unread: true}) {
		t.Fatalf("marked unread: %+v (%v), want read up to %d and marked", mark, changed, s.Seq())
	}
	marked := anna.ReadConversations(map[ID]ReadMark{c.ID: mark})
	got, err := marked.Conversation(c.ID)
	noErr(t, err)
	if !got.MarkedUnread || got.Unread != 0 {
		t.Errorf("conversation %+v, want marked unread without an unread message", got)
	}
	if list := marked.Conversations(); len(list) != 1 || !list[0].MarkedUnread {
		t.Errorf("list %+v, want the conversation marked unread", list)
	}
	if n, m := marked.UnreadConversations(); n != 1 || m != 0 {
		t.Errorf("unread conversations %d with %d messages, want one with none", n, m)
	}
	// Reading clears it, at the same event.
	read, changed, err := marked.ConversationReadMark(c.ID, false)
	noErr(t, err)
	if !changed || read != (ReadMark{Seen: s.Seq()}) {
		t.Errorf("read again: %+v (%v)", read, changed)
	}
	if n, _ := anna.ReadConversations(map[ID]ReadMark{c.ID: read}).UnreadConversations(); n != 0 {
		t.Errorf("%d unread conversations after reading", n)
	}
	// A message by someone else is still marked unread from itself.
	_, err = s.As("ben").Say(c.ID, "Hallo Anna")
	noErr(t, err)
	back, _, err := anna.ConversationReadMark(c.ID, true)
	noErr(t, err)
	if back != (ReadMark{Seen: s.Seq() - 1}) {
		t.Errorf("marked unread after ben wrote: %+v, want just before his message", back)
	}
}

// A message is told in the bell, naming its conversation; opening the
// conversation and its day is not, and a message read in its conversation
// no longer counts as unread there (ADR-0303).
func TestAMessageIsANotificationSeenOnceItsConversationIsRead(t *testing.T) {
	s := setup(t)
	anna, ben := s.As("anna"), s.As("ben")
	c, _, err := anna.OpenConversation([]string{"ben"})
	noErr(t, err)
	_, err = anna.Say(c.ID, "Hallo Ben")
	noErr(t, err)
	_, err = anna.Say(c.ID, "Bist du da?")
	noErr(t, err)
	list, _ := ben.Notifications(0, 10)
	if len(list) != 2 {
		t.Fatalf("ben is told %+v, want the two messages alone", list)
	}
	for _, n := range list {
		if n.Kind != CommentAdded || n.Conversation != c.ID {
			t.Errorf("notification %+v, want a message of %s", n, c.ID)
		}
	}
	if n := ben.Unread(0, 100); n != 2 {
		t.Errorf("ben has %d unread notifications, want two", n)
	}
	mark, _, err := ben.ConversationReadMark(c.ID, false)
	noErr(t, err)
	read := ben.ReadConversations(map[ID]ReadMark{c.ID: mark})
	if n := read.Unread(0, 100); n != 0 {
		t.Errorf("ben has %d unread notifications after reading the conversation", n)
	}
	if !read.IsSeen(list[0], 0) || ben.IsSeen(list[0], 0) {
		t.Error("a message is seen without its conversation read, or not seen with it")
	}
	if got, _ := anna.Notifications(0, 10); len(got) != 0 {
		t.Errorf("anna is told of her own messages: %+v", got)
	}
}
