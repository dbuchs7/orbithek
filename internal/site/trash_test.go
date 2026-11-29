package site

import (
	"errors"
	"testing"
)

func TestTrashRetentionIsKeptAndReplayed(t *testing.T) {
	var records [][]byte
	j := func(r []byte) error { records = append(records, r); return nil }
	s, err := New(nil, j)
	if err != nil {
		t.Fatal(err)
	}
	if s.TrashRetention() != (TrashRetention{}) {
		t.Fatal("by default the trash keeps everything")
	}
	for name, bad := range map[string]TrashRetention{
		"negative": {Days: -1}, "too long": {Days: MaxTrashDays + 1}, "automatic without a period": {Automatic: true}, "shorter than a week": {Automatic: true, Days: MinTrashDays - 1},
	} {
		if err := s.SetTrashRetention("admin", bad); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: %v", name, err)
		}
	}
	want := TrashRetention{Automatic: true, Days: 30}
	if err := s.SetTrashRetention("admin", want); err != nil {
		t.Fatal(err)
	}
	if err := s.SetTrashRetention("admin", want); err != nil || len(records) != 1 {
		t.Fatalf("an unchanged period is not journaled again: %v %d", err, len(records))
	}
	r, err := New(records, j)
	if err != nil || r.TrashRetention() != want {
		t.Fatalf("replayed: %v %+v", err, r.TrashRetention())
	}
	if _, err := New([][]byte{[]byte(`{"v":1,"kind":"TrashRetentionSet"}`)}, j); err == nil {
		t.Error("an event without a period is read")
	}
}
