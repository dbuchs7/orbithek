package site

import (
	"fmt"
	"maps"
)

// TrashRetention is how long the trash keeps what is put in it
// (ADR-0270): with Automatic, the server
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

// The ways a room's trash relates to the site's period
// (ADR-draft-a-rooms-trash-keeps-its-own-time).
const (
	// TrashAsSite follows the site's period; it is what a room does until
	// its administrators say otherwise.
	TrashAsSite = "site"
	// TrashOwnDays removes what has lain in the room's trash for the room's
	// own number of days, whether the site has a period or not.
	TrashOwnDays = "days"
	// TrashKeeps removes nothing from the room's trash by itself.
	TrashKeeps = "keep"
)

// SpaceTrash is how long the trash of one room keeps what is put in it.
type SpaceTrash struct {
	Space string `json:"space"`
	Mode  string `json:"mode"`
	// Days is the room's own period, with TrashOwnDays.
	Days int `json:"days,omitempty"`
}

// Validate checks a room's period.
func (t SpaceTrash) Validate() error {
	switch {
	case t.Space == "":
		return fmt.Errorf("%w: a room's period names its room", ErrInvalid)
	case t.Mode == TrashAsSite || t.Mode == TrashKeeps:
		if t.Days != 0 {
			return fmt.Errorf("%w: days go with the mode %q only", ErrInvalid, TrashOwnDays)
		}
	case t.Mode == TrashOwnDays:
		if t.Days < MinTrashDays || t.Days > MaxTrashDays {
			return fmt.Errorf("%w: days is %d to %d", ErrInvalid, MinTrashDays, MaxTrashDays)
		}
	default:
		return fmt.Errorf("%w: mode is %s, %s or %s", ErrInvalid, TrashAsSite, TrashOwnDays, TrashKeeps)
	}
	return nil
}

// SpaceTrash returns how a room's trash keeps items: as the site does,
// until its administrators set otherwise.
func (s *Settings) SpaceTrash(space string) SpaceTrash {
	s.mu.Lock()
	defer s.mu.Unlock()
	if t, ok := s.spaceTrash[space]; ok {
		return t
	}
	return SpaceTrash{Space: space, Mode: TrashAsSite}
}

// SpaceTrashes returns the rooms whose trash does not follow the site.
func (s *Settings) SpaceTrashes() map[string]SpaceTrash {
	s.mu.Lock()
	defer s.mu.Unlock()
	return maps.Clone(s.spaceTrash)
}

// SetSpaceTrash replaces how a room's trash keeps items.
func (s *Settings) SetSpaceTrash(actor string, t SpaceTrash) error {
	if err := t.Validate(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	cur, ok := s.spaceTrash[t.Space]
	if (ok && cur == t) || (!ok && t.Mode == TrashAsSite) {
		return nil
	}
	return s.record(event{Kind: spaceTrashSet, Actor: actor, SpaceTrash: &t})
}

// TrashDays is for how many days the trash of a room keeps an item before
// the server removes it for good; 0 when it removes nothing by itself. A
// room's own setting wins over the site's. The site's period counts while
// it is automatic, or, with asked, whenever one is set: an administrator
// who asks for a run gets it without the nightly one.
func (s *Settings) TrashDays(space string, asked bool) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return trashDays(s.trashRetention, s.spaceTrash[space], asked)
}

func trashDays(r TrashRetention, t SpaceTrash, asked bool) int {
	switch t.Mode {
	case TrashOwnDays:
		return t.Days
	case TrashKeeps:
		return 0
	}
	if r.Days >= MinTrashDays && (r.Automatic || asked) {
		return r.Days
	}
	return 0
}

// TrashDaysWith is TrashDays as it would be were the site's period r.
func (s *Settings) TrashDaysWith(r TrashRetention, space string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return trashDays(r, s.spaceTrash[space], true)
}

// TrashWarnDays is how many days before an item leaves the trash for good
// the room says so: a week, and with a short period half of it.
func TrashWarnDays(days int) int { return min(7, days/2) }
