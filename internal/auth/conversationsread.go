package auth

import "fmt"

// SetConversationRead records up to which item event a user has read one
// of their conversations of direct messages (ADR-draft-conversations-read-and-unread). Unlike the mark of
// the notifications it moves either way: back to mark a conversation
// unread. One record per change, nothing when nothing changes. Whether the
// user takes part in the conversation is for the caller to check; the
// mark itself reveals nothing, since it is only ever told to its user.
func (a *Accounts) SetConversationRead(id UserID, conversation string, seq int) error {
	if !pictureItemRE.MatchString(conversation) || seq < 0 {
		return fmt.Errorf("%w: no such conversation", ErrInvalid)
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	u, ok := a.users[id]
	if !ok {
		return ErrNotFound
	}
	if cur, ok := u.conversationsRead[conversation]; ok && cur == seq {
		return nil
	}
	return a.record(event{Kind: conversationRead, User: id, Conversation: conversation, Seen: seq})
}

// ConversationsRead are the marks up to which a user has read their
// conversations, by conversation; a conversation without one is unread
// from its first message.
func (a *Accounts) ConversationsRead(id UserID) map[string]int {
	a.mu.Lock()
	defer a.mu.Unlock()
	out := map[string]int{}
	if u, ok := a.users[id]; ok {
		for c, seq := range u.conversationsRead {
			out[c] = seq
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
		u.conversationsRead = map[string]int{}
	}
	u.conversationsRead[e.Conversation] = e.Seen
	return nil
}
