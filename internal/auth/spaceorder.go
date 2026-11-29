package auth

import (
	"fmt"
	"slices"
)

// maxOrderedSpaces bounds how many spaces one user puts in an order of
// their own.
const maxOrderedSpaces = 1000

// SpaceOrder returns the keys of the spaces in the order a user put them
// in (ADR-draft-a-person-orders-their-rooms), or nil when the user keeps
// the order the spaces come in. Whether the user still holds a role in
// each is the caller's concern.
func (a *Accounts) SpaceOrder(id UserID) []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	if u, ok := a.users[id]; ok {
		return slices.Clone(u.spaceOrder)
	}
	return nil
}

// SetSpaceOrder keeps the order a user put spaces in: the keys, each
// once. An empty list goes back to the order the spaces come in. The
// same order again changes nothing.
func (a *Accounts) SetSpaceOrder(id UserID, spaces []string) error {
	if len(spaces) > maxOrderedSpaces {
		return fmt.Errorf("%w: at most %d spaces in an order", ErrInvalid, maxOrderedSpaces)
	}
	seen := map[string]bool{}
	for _, key := range spaces {
		if !favouriteKeyRE.MatchString(key) {
			return fmt.Errorf("%w: space key %q", ErrInvalid, key)
		}
		if seen[key] {
			return fmt.Errorf("%w: space %s is named twice", ErrInvalid, key)
		}
		seen[key] = true
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	u, ok := a.users[id]
	if !ok {
		return ErrNotFound
	}
	if slices.Equal(u.spaceOrder, spaces) {
		return nil
	}
	return a.record(event{Kind: spaceOrderSet, User: id, Spaces: slices.Clone(spaces)})
}
