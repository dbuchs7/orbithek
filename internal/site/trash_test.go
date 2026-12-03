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

// A room's own period is kept, replayed and wins over the site's.
func TestARoomsTrashPeriodIsKeptAndReplayed(t *testing.T) {
	var records [][]byte
	j := func(b []byte) error { records = append(records, b); return nil }
	s, err := New(nil, j)
	if err != nil {
		t.Fatal(err)
	}
	for name, bad := range map[string]SpaceTrash{
		"no room": {Mode: TrashKeeps}, "short": {Space: "A", Mode: TrashOwnDays, Days: 3},
		"days with keep": {Space: "A", Mode: TrashKeeps, Days: 30}, "unknown": {Space: "A", Mode: "x"},
	} {
		if err := s.SetSpaceTrash("admin", bad); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: %v", name, err)
		}
	}
	// Following the site, set again, writes nothing.
	if err := s.SetSpaceTrash("admin", SpaceTrash{Space: "A", Mode: TrashAsSite}); err != nil || len(records) != 0 {
		t.Fatalf("as the site: %v, %d records", err, len(records))
	}
	if err := s.SetTrashRetention("admin", TrashRetention{Automatic: false, Days: 30}); err != nil {
		t.Fatal(err)
	}
	if err := s.SetSpaceTrash("admin", SpaceTrash{Space: "A", Mode: TrashOwnDays, Days: 10}); err != nil {
		t.Fatal(err)
	}
	if err := s.SetSpaceTrash("admin", SpaceTrash{Space: "B", Mode: TrashKeeps}); err != nil {
		t.Fatal(err)
	}
	r, err := New(records, j)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		space string
		asked bool
		want  int
	}{{"A", false, 10}, {"A", true, 10}, {"B", true, 0}, {"C", false, 0}, {"C", true, 30}} {
		if got := r.TrashDays(c.space, c.asked); got != c.want {
			t.Errorf("TrashDays(%s, %v) = %d, want %d", c.space, c.asked, got, c.want)
		}
	}
	if err := r.SetSpaceTrash("admin", SpaceTrash{Space: "A", Mode: TrashAsSite}); err != nil || len(r.SpaceTrashes()) != 1 {
		t.Fatalf("back with the site: %v, %v", err, r.SpaceTrashes())
	}
	if TrashWarnDays(7) != 3 || TrashWarnDays(30) != 7 || TrashWarnDays(0) != 0 {
		t.Error("TrashWarnDays")
	}
}
