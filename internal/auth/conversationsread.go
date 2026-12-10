package auth

import "fmt"

// ConversationMark is where a user stands in one of their conversations
// (ADR-0303): Seen is the item event up to which they have read it, and
// Unread is set when they marked it unread where nobody else wrote a
// message to mark unread from, so it stays unread until they read it.
type ConversationMark struct {
	Seen   int
	Unread bool
}

// SetConversationRead records where a user stands in one of their
// conversations of direct messages (ADR-0303). Unlike the mark of the
// notifications it moves either way: back to mark a conversation unread.
// One record per change, nothing when nothing changes. Whether the user
// takes part in the conversation is for the caller to check; the mark
// itself reveals nothing, since it is only ever told to its user.
func (a *Accounts) SetConversationRead(id UserID, conversation string, mark ConversationMark) error {
	if !pictureItemRE.MatchString(conversation) || mark.Seen < 0 {
		return fmt.Errorf("%w: no such conversation", ErrInvalid)
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	u, ok := a.users[id]
	if !ok {
		return ErrNotFound
	}
	if cur, ok := u.conversationsRead[conversation]; ok && cur == mark {
		return nil
	}
	return a.record(event{Kind: conversationRead, User: id, Conversation: conversation, Seen: mark.Seen, Unread: mark.Unread})
}

// ConversationsRead are a user's marks of their conversations, by
// conversation; a conversation without one is unread from its first
// message.
func (a *Accounts) ConversationsRead(id UserID) map[string]ConversationMark {
	a.mu.Lock()
	defer a.mu.Unlock()
	out := map[string]ConversationMark{}
	if u, ok := a.users[id]; ok {
		for c, m := range u.conversationsRead {
			out[c] = m
		}
	}
	return out
}

// applyConversationRead sets one mark.
func (a *Accounts) applyConversationRead(e event) error {
	u, ok := a.users[e.User]
	if !ok || e.Conversation == "" {
		return fmt.Errorf("conversation read by unknown user %s", e.User)
	}
	if u.conversationsRead == nil {
		u.conversationsRead = map[string]ConversationMark{}
	}
	u.conversationsRead[e.Conversation] = ConversationMark{Seen: e.Seen, Unread: e.Unread}
	return nil
}
