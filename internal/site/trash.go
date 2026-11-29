package site

import "fmt"

// TrashRetention is how long the trash keeps what is put in it
// (ADR-draft-the-trash-keeps-items-for-a-time): with Automatic, the server
// removes for good, every day, what has lain in a space's trash for Days
// days; without, the trash keeps everything until someone purges it.
type TrashRetention struct {
	Automatic bool `json:"automatic"`
	Days      int  `json:"days"`
}

// MinTrashDays and MaxTrashDays bound the trash's retention period: at
// least a week, so that what was trashed by mistake before a holiday is
// still there after it, and at most ten years.
const (
	MinTrashDays = 7
	MaxTrashDays = 3650
)

// Validate checks a retention period: Days within its bounds while it is
// automatic, and never negative.
func (r TrashRetention) Validate() error {
	switch {
	case r.Days < 0 || r.Days > MaxTrashDays:
		return fmt.Errorf("%w: days is 0 to %d", ErrInvalid, MaxTrashDays)
	case r.Automatic && r.Days < MinTrashDays:
		return fmt.Errorf("%w: the trash keeps items for at least %d days", ErrInvalid, MinTrashDays)
	}
	return nil
}

// TrashRetention returns the trash's retention period; until an
// administrator sets one, the trash keeps everything.
func (s *Settings) TrashRetention() TrashRetention {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.trashRetention
}

// SetTrashRetention replaces the trash's retention period.
func (s *Settings) SetTrashRetention(actor string, r TrashRetention) error {
	if err := r.Validate(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.trashRetention == r {
		return nil
	}
	return s.record(event{Kind: trashRetentionSet, Actor: actor, TrashRetention: &r})
}
