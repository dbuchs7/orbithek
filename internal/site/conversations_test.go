package site

import (
	"errors"
	"testing"
)

func TestConversationRetentionIsKeptAndReplayed(t *testing.T) {
	var records [][]byte
	j := func(r []byte) error { records = append(records, r); return nil }
	s, err := New(nil, j)
	if err != nil {
		t.Fatal(err)
	}
	if s.ConversationRetention().Removes() {
		t.Fatal("by default direct messages are kept")
	}
	for name, bad := range map[string]ConversationRetention{
		"negative": {Days: -1}, "too long": {Days: MaxConversationDays + 1}, "shorter than a week": {OrphanDays: MinConversationDays - 1},
	} {
		if err := s.SetConversationRetention("admin", bad); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: %v", name, err)
		}
	}
	want := ConversationRetention{Days: 365, OrphanDays: 90}
	if err := s.SetConversationRetention("admin", want); err != nil {
		t.Fatal(err)
	}
	if err := s.SetConversationRetention("admin", want); err != nil || len(records) != 1 {
		t.Fatalf("an unchanged rule is not journaled again: %v %d", err, len(records))
	}
	r, err := New(records, j)
	if err != nil || r.ConversationRetention() != want {
		t.Fatalf("replayed: %v %+v", err, r.ConversationRetention())
	}
	if _, err := New([][]byte{[]byte(`{"v":1,"kind":"ConversationRetentionSet"}`)}, j); err == nil {
		t.Error("an event without a rule is read")
	}
}
