package server

import (
	"errors"
	"sync"

	"github.com/dbuchs7/orbithek/internal/budget"
	"github.com/dbuchs7/orbithek/internal/item"
	"github.com/dbuchs7/orbithek/internal/storage"
)

// ConversationHub tells the people of a conversation, over their open
// streams, that it changed, so their pages fetch it again
// (ADR-draft-direct-messages). It carries no content: only which
// conversation changed. It is ephemeral, like live editing (ADR-0010).
type ConversationHub struct {
	mu   sync.Mutex
	seen int
	subs map[string]map[chan item.ID]struct{}
	n    int
}

// conversationStreamBuffer is how many changes wait for a stream that
// is slow; more are dropped, which costs a refetch at most.
const conversationStreamBuffer = 32

var errTooManyStreams = errors.New("too many open streams of direct messages")

// NewConversationHub returns a hub that tells of changes after seq.
func NewConversationHub(seq int) *ConversationHub {
	return &ConversationHub{seen: seq, subs: map[string]map[chan item.ID]struct{}{}}
}

// Subscribe opens a stream for a person; leave closes it.
func (h *ConversationHub) Subscribe(principal string) (c <-chan item.ID, leave func(), err error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	b := budget.Get()
	if h.n >= b.ConversationStreams || len(h.subs[principal]) >= b.ConversationStreamsPerPerson {
		return nil, nil, errTooManyStreams
	}
	ch := make(chan item.ID, conversationStreamBuffer)
	if h.subs[principal] == nil {
		h.subs[principal] = map[chan item.ID]struct{}{}
	}
	h.subs[principal][ch] = struct{}{}
	h.n++
	return ch, func() {
		h.mu.Lock()
		defer h.mu.Unlock()
		if _, ok := h.subs[principal][ch]; ok {
			delete(h.subs[principal], ch)
			if len(h.subs[principal]) == 0 {
				delete(h.subs, principal)
			}
			h.n--
		}
	}, nil
}

// Notice tells the people of every conversation changed since the last
// notice. Commands call it after they are durable; it reads the store under
// the read lock, outside the writer's.
func (h *ConversationHub) Notice(db *storage.DB) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.n == 0 {
		db.Read(func(s *item.Store) { h.seen = s.Seq() })
		return
	}
	var changed map[item.ID][]string
	db.Read(func(s *item.Store) { changed, h.seen = s.ConversationsChangedAfter(h.seen) })
	for conv, people := range changed {
		for _, p := range people {
			for ch := range h.subs[p] {
				select {
				case ch <- conv:
				default:
				}
			}
		}
	}
}

// Streams counts the open streams.
func (h *ConversationHub) Streams() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.n
}
