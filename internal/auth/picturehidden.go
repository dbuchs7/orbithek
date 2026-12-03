package auth

import (
	"fmt"

	"github.com/dbuchs7/orbithek/internal/budget"
)

// PicturesHidden returns the pictures a user hid from the album's
// timeline, memories, map and people (ADR-draft-hidden-pictures).
// Whether the user may still read each is the caller's concern.
func (a *Accounts) PicturesHidden(id UserID) map[PictureRef]bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	out := map[PictureRef]bool{}
	if u, ok := a.users[id]; ok {
		for p := range u.hidden {
			out[p] = true
		}
	}
	return out
}

// SetPictureHidden hides a picture from a user's timeline, memories, map
// and people, or shows it there again. It names the picture as a
// favourite does (PictureRef) and is kept the same way: one record per
// change, nothing recorded when nothing changes, and a file moved to
// another item stays hidden by its ID (ADR-0188). Hiding is the user's
// own: nobody else's album changes.
func (a *Accounts) SetPictureHidden(id UserID, p PictureRef, on bool) error {
	if !pictureItemRE.MatchString(p.Item) || !pictureFileRE.MatchString(p.File) {
		return fmt.Errorf("%w: no such picture", ErrInvalid)
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	u, ok := a.users[id]
	if !ok {
		return ErrNotFound
	}
	for q := range u.hidden {
		if q.File == p.File && q != p {
			if on {
				return nil
			}
			p = q
			break
		}
	}
	if u.hidden[p] == on {
		return nil
	}
	if limit := budget.Get().PicturesHidden; on && len(u.hidden) >= limit {
		return fmt.Errorf("%w: at most %d hidden pictures", ErrInvalid, limit)
	}
	return a.record(event{Kind: pictureHiddenSet, User: id, Picture: &p, On: on})
}

// applyPictureHidden hides or shows one picture.
func (a *Accounts) applyPictureHidden(e event) error {
	u, ok := a.users[e.User]
	if !ok || e.Picture == nil {
		return fmt.Errorf("hidden picture of unknown user %s", e.User)
	}
	if !e.On {
		delete(u.hidden, *e.Picture)
		return nil
	}
	if u.hidden == nil {
		u.hidden = map[PictureRef]bool{}
	}
	u.hidden[*e.Picture] = true
	return nil
}
