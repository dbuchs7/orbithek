package auth

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/dbuchs7/orbithek/internal/budget"
)

// Album links (ADR-0295): an address with a secret that shows one album
// folder or collection, read-only, to whoever holds it, as its maker reads
// it. A link is a credential, kept here as tokens and calendar feeds are:
// its secret is shown once and kept only as its hash. It may carry a
// password, kept as a password's hash, ends by itself on its day, and is
// ended by its maker or an administrator. What it shows is the server's
// concern; this file keeps who made it, for what, and until when.

// LinkPrefix starts every album link's secret, so secret scanners find it.
const LinkPrefix = "otalb_"

// MaxLinkDays bounds how long a link lives; DefaultLinkDays is how long
// one lives when nothing is said.
const (
	MaxLinkDays     = 365
	DefaultLinkDays = 30
)

// maxLinkName bounds the name a link shows its holders; MinLinkPassword
// is the shortest password a link takes: it is a second lock beside a
// secret of 256 bits, and attempts at it are counted.
const (
	maxLinkName     = 120
	MinLinkPassword = 6
)

// ErrLinkPassword refuses a link's opening for want of its password, or
// for a wrong one.
var ErrLinkPassword = errors.New("this link needs its password")

// AlbumLink is a link as its maker and administrators see it. It never
// holds the secret.
type AlbumLink struct {
	ID string
	// Owner made it; the link shows what Owner reads.
	Owner UserID
	// Target is the ID of the album folder or collection it shows.
	Target string
	// Name is what the link's page is headed with.
	Name string
	// Originals says its holders may fetch the pictures' files.
	Originals bool
	// Password says it asks for a password.
	Password bool
	Created  time.Time
	Expires  time.Time
	// Opened is the day it was last opened, zero when never.
	Opened time.Time
}

// albumLink is a link with what opens it.
type albumLink struct {
	AlbumLink
	hash     string // of its secret
	password string // a password's hash, or empty
}

// linkRecord is a link as the journal holds it.
type linkRecord struct {
	ID        string    `json:"id"`
	Target    string    `json:"target,omitempty"`
	Name      string    `json:"name,omitempty"`
	Hash      string    `json:"hash,omitempty"`
	Password  string    `json:"password,omitempty"`
	Originals bool      `json:"originals,omitempty"`
	Expires   time.Time `json:"expires,omitzero"`
	Opened    time.Time `json:"opened,omitzero"`
}

// NewAlbumLink makes a link to an album folder or collection for a user,
// living days (DefaultLinkDays when 0, at most MaxLinkDays), and answers
// it with its secret, which is shown once. Whether the user may share the
// target is the caller's concern.
func (a *Accounts) NewAlbumLink(owner UserID, target, name string, days int, originals bool, password string) (AlbumLink, string, error) {
	name = strings.Join(strings.Fields(name), " ")
	switch {
	case !pictureItemRE.MatchString(target):
		return AlbumLink{}, "", fmt.Errorf("%w: no such folder", ErrInvalid)
	case days < 0 || days > MaxLinkDays:
		return AlbumLink{}, "", fmt.Errorf("%w: a link lives 1 to %d days", ErrInvalid, MaxLinkDays)
	case name == "" || utf8.RuneCountInString(name) > maxLinkName || strings.IndexFunc(name, unicode.IsControl) >= 0:
		return AlbumLink{}, "", fmt.Errorf("%w: a link's name is 1 to %d characters", ErrInvalid, maxLinkName)
	case password != "" && utf8.RuneCountInString(password) < MinLinkPassword:
		return AlbumLink{}, "", fmt.Errorf("%w: a link's password has at least %d characters", ErrInvalid, MinLinkPassword)
	}
	if days == 0 {
		days = DefaultLinkDays
	}
	id, err := a.newID(16)
	if err != nil {
		return AlbumLink{}, "", err
	}
	raw, err := a.newID(32)
	if err != nil {
		return AlbumLink{}, "", err
	}
	secret := LinkPrefix + raw
	hash := ""
	if password != "" {
		// Hashing takes time; it is done before the lock is taken.
		if hash, err = hashPassword(password, a.iter, a.random); err != nil {
			return AlbumLink{}, "", err
		}
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if _, ok := a.users[owner]; !ok || !a.active(owner) {
		return AlbumLink{}, "", ErrNotFound
	}
	now := a.now().UTC()
	b := budget.Get()
	mine, live := 0, 0
	for _, l := range a.links {
		if l.Expires.After(now) {
			live++
			if l.Owner == owner {
				mine++
			}
		}
	}
	switch {
	case mine >= b.AlbumLinks:
		return AlbumLink{}, "", fmt.Errorf("%w: at most %d links per person; end one first", ErrInvalid, b.AlbumLinks)
	case live >= b.AlbumLinksTotal:
		return AlbumLink{}, "", fmt.Errorf("%w: the installation keeps at most %d links", ErrInvalid, b.AlbumLinksTotal)
	}
	rec := &linkRecord{ID: id, Target: target, Name: name, Hash: hashSecret(secret), Password: hash, Originals: originals, Expires: now.AddDate(0, 0, days)}
	if err := a.record(event{Kind: albumLinkCreated, User: owner, Link: rec}); err != nil {
		return AlbumLink{}, "", err
	}
	return a.links[id].AlbumLink, secret, nil
}

// AlbumLinks lists the links that are not ended, newest first: those of
// one user, or of everyone when owner is empty.
func (a *Accounts) AlbumLinks(owner UserID) []AlbumLink {
	a.mu.Lock()
	defer a.mu.Unlock()
	now := a.now()
	var out []AlbumLink
	for _, l := range a.links {
		if (owner == "" || l.Owner == owner) && l.Expires.After(now) {
			out = append(out, l.AlbumLink)
		}
	}
	slices.SortFunc(out, func(x, y AlbumLink) int {
		if c := y.Created.Compare(x.Created); c != 0 {
			return c
		}
		return strings.Compare(x.ID, y.ID)
	})
	return out
}

// RevokeAlbumLink ends a link: its maker may, and anyone when any says so
// (an administrator). An unknown link, or another's, is not found.
func (a *Accounts) RevokeAlbumLink(actor UserID, id string, any bool) (AlbumLink, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	l, ok := a.links[id]
	if !ok || (!any && l.Owner != actor) {
		return AlbumLink{}, ErrNotFound
	}
	was := l.AlbumLink
	if err := a.record(event{Kind: albumLinkRevoked, User: actor, Link: &linkRecord{ID: id}}); err != nil {
		return AlbumLink{}, err
	}
	return was, nil
}

// RevokeAlbumLinksTo ends every link to one of the targets, as when a
// folder goes to the trash, and answers how many ended.
func (a *Accounts) RevokeAlbumLinksTo(actor UserID, targets ...string) (int, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	var ids []string
	for id, l := range a.links {
		if slices.Contains(targets, l.Target) {
			ids = append(ids, id)
		}
	}
	slices.Sort(ids)
	for _, id := range ids {
		if err := a.record(event{Kind: albumLinkRevoked, User: actor, Link: &linkRecord{ID: id}}); err != nil {
			return 0, err
		}
	}
	return len(ids), nil
}

// AlbumLinkKnown reports whether a secret opens a link now, without
// asking for its password: for deciding that there is anything to show.
func (a *Accounts) AlbumLinkKnown(secret string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	_, ok := a.linkOf(secret)
	return ok
}

// linkOf finds the link a secret opens now: not ended, of an account that
// is neither suspended nor deleted. Callers hold a.mu.
func (a *Accounts) linkOf(secret string) (*albumLink, bool) {
	if !strings.HasPrefix(secret, LinkPrefix) {
		return nil, false
	}
	l, ok := a.links[a.linkHashes[hashSecret(secret)]]
	if !ok || !l.Expires.After(a.now()) || !a.active(l.Owner) {
		return nil, false
	}
	return l, true
}

// OpenAlbumLink answers the link a secret opens. A link with a password
// opens with the password, or with proof, the value LinkProof answered
// when the password was last given; attempts are counted per client
// address and link as failed logins are, so a password cannot be tried
// without limit. An unknown or ended link is not found; a link that wants
// its password answers ErrLinkPassword. The day a link is opened is
// recorded, once a day.
func (a *Accounts) OpenAlbumLink(secret, password, proof, addr string) (AlbumLink, error) {
	a.mu.Lock()
	l, ok := a.linkOf(secret)
	if !ok {
		a.mu.Unlock()
		return AlbumLink{}, ErrNotFound
	}
	link, hash := l.AlbumLink, l.password
	if hash != "" && !(proof != "" && equalStrings(proof, linkProof(secret, hash))) {
		if password == "" {
			a.mu.Unlock()
			return AlbumLink{}, ErrLinkPassword
		}
		now := a.now()
		keys := []string{"addr:" + addr, "link:" + link.ID}
		if wait := a.throttle.charge(now, keys...); wait > 0 {
			a.mu.Unlock()
			return AlbumLink{}, &ThrottledError{Wait: wait}
		}
		a.mu.Unlock()
		if !checkPassword(hash, password) {
			return AlbumLink{}, ErrLinkPassword // the attempt stays charged
		}
		a.mu.Lock()
		a.throttle.refund(now, keys[0])
		a.throttle.refund(now, keys[1])
		if l, ok = a.linkOf(secret); !ok {
			a.mu.Unlock()
			return AlbumLink{}, ErrNotFound
		}
	}
	defer a.mu.Unlock()
	today := a.now().UTC().Truncate(24 * time.Hour)
	if l.Opened.Before(today) {
		// Not being able to note the day is no reason to refuse the link.
		_ = a.record(event{Kind: albumLinkOpened, User: l.Owner, Link: &linkRecord{ID: l.ID, Opened: today}})
	}
	return l.AlbumLink, nil
}

// LinkProof is what a browser keeps once a link's password was given, so
// its pictures need not carry the password: a hash of the secret and the
// password's hash, which only someone who gave the password was answered.
// It is empty for a link without a password, or one that opens nothing.
func (a *Accounts) LinkProof(secret string) string {
	a.mu.Lock()
	defer a.mu.Unlock()
	l, ok := a.linkOf(secret)
	if !ok || l.password == "" {
		return ""
	}
	return linkProof(secret, l.password)
}

func linkProof(secret, passwordHash string) string {
	return hashSecret("album-link-proof\x00" + secret + "\x00" + passwordHash)
}

// applyAlbumLink applies the events of a link; it runs live and on load.
func (a *Accounts) applyAlbumLink(e event) error {
	if e.Link == nil || e.Link.ID == "" {
		return fmt.Errorf("%s without a link", e.Kind)
	}
	r := e.Link
	switch e.Kind {
	case albumLinkCreated:
		if _, ok := a.users[e.User]; !ok {
			return fmt.Errorf("album link of unknown user %s", e.User)
		}
		a.links[r.ID] = &albumLink{AlbumLink: AlbumLink{ID: r.ID, Owner: e.User, Target: r.Target, Name: r.Name, Originals: r.Originals, Password: r.Password != "",
			Created: e.At, Expires: r.Expires}, hash: r.Hash, password: r.Password}
		a.linkHashes[r.Hash] = r.ID
	case albumLinkRevoked:
		// A link already gone, as with its deleted account, is ended.
		if l, ok := a.links[r.ID]; ok {
			delete(a.linkHashes, l.hash)
			delete(a.links, r.ID)
		}
	case albumLinkOpened:
		if l, ok := a.links[r.ID]; ok && r.Opened.After(l.Opened) {
			l.Opened = r.Opened
		}
	}
	return nil
}
