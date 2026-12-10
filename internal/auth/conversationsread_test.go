package auth

import (
	"errors"
	"testing"
)

// A conversation's read mark is kept per user, moves either way with one
// record per change and comes back after a reload (ADR-draft-conversations-read-and-unread).
func TestConversationReadMarksAreKeptPerUserAndSurviveReload(t *testing.T) {
	a, j, _ := newAccounts(t)
	anna, err := a.CreateUser("anna", "anna's password")
	noErr(t, err)
	paul, err := a.CreateUser("paul", "paul's password")
	noErr(t, err)
	noErr(t, a.SetConversationRead(anna.ID, "c1", 12))
	n := len(j.records)
	noErr(t, a.SetConversationRead(anna.ID, "c1", 12))
	if len(j.records) != n {
		t.Error("an unchanged mark was recorded again")
	}
	// Back, to mark it unread.
	noErr(t, a.SetConversationRead(anna.ID, "c1", 7))
	noErr(t, a.SetConversationRead(anna.ID, "c2", 0))
	for _, bad := range []string{"", "a/b"} {
		if err := a.SetConversationRead(anna.ID, bad, 1); !errors.Is(err, ErrInvalid) {
			t.Errorf("%q: %v", bad, err)
		}
	}
	if err := a.SetConversationRead(anna.ID, "c1", -1); !errors.Is(err, ErrInvalid) {
		t.Errorf("a negative mark: %v", err)
	}
	if err := a.SetConversationRead("nobody", "c1", 1); !errors.Is(err, ErrNotFound) {
		t.Errorf("unknown user: %v", err)
	}
	if got := a.ConversationsRead(paul.ID); len(got) != 0 {
		t.Errorf("paul has anna's marks: %v", got)
	}
	b, err := New(j.records, j.append, WithIterations(1000))
	noErr(t, err)
	if got := b.ConversationsRead(anna.ID); len(got) != 2 || got["c1"] != 7 || got["c2"] != 0 {
		t.Fatalf("after reload: %v", got)
	}
	if _, err := New([][]byte{[]byte(`{"v":1,"kind":"ConversationRead","user":"ghost","conversation":"c1","seen":3}`)}, func([]byte) error { return nil }, WithIterations(1000)); err == nil {
		t.Error("a mark of an unknown user was loaded")
	}
}
