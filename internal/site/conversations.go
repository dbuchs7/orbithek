package site

import "fmt"

// ConversationRetention is how long direct messages are kept
// (ADR-draft-direct-messages). Days removes, every day, the days of a
// conversation older than so many days; OrphanDays removes a whole
// conversation once none of its people has an account any more and its
// newest message is older than so many days. 0 keeps everything of its
// kind; until an administrator sets a rule, nothing is removed.
type ConversationRetention struct {
	Days       int `json:"days"`
	OrphanDays int `json:"orphanDays"`
}

// Bounds of the retention of direct messages: a period set is at least a
// week, so a conversation is not gone before someone back from a short
// absence reads it, and at most ten years.
const (
	MinConversationDays = 7
	MaxConversationDays = 3650
)

// Validate checks the periods: each 0, or within its bounds.
func (r ConversationRetention) Validate() error {
	for name, d := range map[string]int{"days": r.Days, "orphanDays": r.OrphanDays} {
		if d != 0 && (d < MinConversationDays || d > MaxConversationDays) {
			return fmt.Errorf("%w: %s is 0 or %d to %d", ErrInvalid, name, MinConversationDays, MaxConversationDays)
		}
	}
	return nil
}

// Removes reports whether the rule removes anything at all.
func (r ConversationRetention) Removes() bool { return r.Days > 0 || r.OrphanDays > 0 }

// ConversationRetention returns how long direct messages are kept.
func (s *Settings) ConversationRetention() ConversationRetention {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.conversationRetention
}

// SetConversationRetention replaces how long direct messages are kept.
func (s *Settings) SetConversationRetention(actor string, r ConversationRetention) error {
	if err := r.Validate(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.conversationRetention == r {
		return nil
	}
	return s.record(event{Kind: conversationRetentionSet, Actor: actor, ConversationRetention: &r})
}
