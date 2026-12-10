package auth

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/dbuchs7/orbithek/internal/budget"
)

// TestAnAlbumLinkOpensUntilItEnds: a link's secret is shown once and kept
// as its hash, opens the link until its day, notes the day it was opened
// once a day, and survives a reload; its maker ends it, an administrator
// ends anyone's, a suspended or deleted account's link opens nothing
// (ADR-0295).
func TestAnAlbumLinkOpensUntilItEnds(t *testing.T) {
	a, j, c := newAccounts(t)
	anna, err := a.CreateUser("anna", pw)
	noErr(t, err)
	paul, err := a.CreateUser("paul", pw)
	noErr(t, err)
	link, secret, err := a.NewAlbumLink(anna.ID, "folder1", "  Summer   2026 ", 0, true, "")
	noErr(t, err)
	if !strings.HasPrefix(secret, LinkPrefix) || len(secret) < len(LinkPrefix)+40 {
		t.Fatalf("secret %q", secret)
	}
	if link.Name != "Summer 2026" || link.Owner != anna.ID || link.Target != "folder1" || !link.Originals || link.Password ||
		!link.Expires.Equal(c.t.AddDate(0, 0, DefaultLinkDays)) {
		t.Fatalf("link %+v", link)
	}
	for _, r := range j.records {
		if strings.Contains(string(r), secret) {
			t.Fatal("the journal holds the secret")
		}
	}
	if !a.AlbumLinkKnown(secret) || a.AlbumLinkKnown(secret+"x") || a.AlbumLinkKnown("nothing") {
		t.Error("known")
	}
	n := len(j.records)
	got, err := a.OpenAlbumLink(secret, "", "", "10.0.0.1")
	noErr(t, err)
	if got.ID != link.ID || got.Opened.IsZero() {
		t.Errorf("opened %+v", got)
	}
	_, err = a.OpenAlbumLink(secret, "", "", "10.0.0.1")
	noErr(t, err)
	if len(j.records) != n+1 {
		t.Errorf("%d records for two openings on one day", len(j.records)-n)
	}
	if _, err := a.OpenAlbumLink("otalb_unknown", "", "", "10.0.0.1"); !errors.Is(err, ErrNotFound) {
		t.Errorf("an unknown secret: %v", err)
	}

	// A reload keeps the link and the day it was opened.
	b, err := New(j.records, j.append, WithClock(c.now), WithIterations(1000))
	noErr(t, err)
	if ls := b.AlbumLinks(anna.ID); len(ls) != 1 || ls[0].Opened.IsZero() || ls[0].Name != "Summer 2026" {
		t.Fatalf("after reload %+v", ls)
	}
	if ls := b.AlbumLinks(paul.ID); len(ls) != 0 {
		t.Errorf("paul has anna's links: %v", ls)
	}
	if ls := b.AlbumLinks(""); len(ls) != 1 {
		t.Errorf("all links %v", ls)
	}

	// Only its maker ends it, or an administrator.
	if _, err := b.RevokeAlbumLink(paul.ID, link.ID, false); !errors.Is(err, ErrNotFound) {
		t.Errorf("another's link: %v", err)
	}
	second, secret2, err := b.NewAlbumLink(anna.ID, "folder2", "Two", 7, false, "")
	noErr(t, err)
	if _, err := b.RevokeAlbumLink(paul.ID, second.ID, true); err != nil {
		t.Errorf("an administrator: %v", err)
	}
	if b.AlbumLinkKnown(secret2) {
		t.Error("an ended link opens")
	}
	// Its day ends it.
	c.t = c.t.AddDate(0, 0, DefaultLinkDays)
	if b.AlbumLinkKnown(secret) || len(b.AlbumLinks(anna.ID)) != 0 {
		t.Error("a link past its day opens")
	}
	c.t = c.t.AddDate(0, 0, -DefaultLinkDays)

	// A suspended account's link opens nothing; reactivated, it does.
	noErr(t, b.Suspend(anna.ID))
	if b.AlbumLinkKnown(secret) {
		t.Error("a suspended account's link opens")
	}
	if _, _, err := b.NewAlbumLink(anna.ID, "folder3", "Three", 1, false, ""); !errors.Is(err, ErrNotFound) {
		t.Errorf("a suspended account makes a link: %v", err)
	}
	noErr(t, b.Reactivate(anna.ID))
	if !b.AlbumLinkKnown(secret) {
		t.Error("a reactivated account's link does not open")
	}
	// Links to a folder end with it; a deleted account's with the account.
	if n, err := b.RevokeAlbumLinksTo(paul.ID, "folderX", "folder1"); err != nil || n != 1 || b.AlbumLinkKnown(secret) {
		t.Errorf("links to a folder: %d %v", n, err)
	}
	_, secret3, err := b.NewAlbumLink(anna.ID, "folder1", "Again", 1, false, "")
	noErr(t, err)
	noErr(t, b.Delete(anna.ID))
	if b.AlbumLinkKnown(secret3) || len(b.AlbumLinks("")) != 0 {
		t.Error("a deleted account's link stays")
	}
	if _, err := New(j.records, j.append, WithClock(c.now), WithIterations(1000)); err != nil {
		t.Errorf("the journal no longer loads: %v", err)
	}
}

// TestAnAlbumLinkWithAPasswordAsksForIt: a link with a password opens
// with the password or with the proof answered for it, never without;
// wrong passwords are counted and at last refused for a while, the right
// one included.
func TestAnAlbumLinkWithAPasswordAsksForIt(t *testing.T) {
	a, j, c := newAccounts(t)
	anna, err := a.CreateUser("anna", pw)
	noErr(t, err)
	link, secret, err := a.NewAlbumLink(anna.ID, "folder1", "Locked", 3, false, "open sesame")
	noErr(t, err)
	if !link.Password {
		t.Error("the link does not say it has a password")
	}
	for _, r := range j.records {
		if strings.Contains(string(r), "open sesame") {
			t.Fatal("the journal holds the password")
		}
	}
	if _, err := a.OpenAlbumLink(secret, "", "", "10.0.0.1"); !errors.Is(err, ErrLinkPassword) {
		t.Errorf("without a password: %v", err)
	}
	if _, err := a.OpenAlbumLink(secret, "wrong one", "", "10.0.0.1"); !errors.Is(err, ErrLinkPassword) {
		t.Errorf("a wrong password: %v", err)
	}
	if _, err := a.OpenAlbumLink(secret, "open sesame", "", "10.0.0.1"); err != nil {
		t.Fatalf("the right password: %v", err)
	}
	proof := a.LinkProof(secret)
	if proof == "" || a.LinkProof("otalb_unknown") != "" {
		t.Fatal("proof")
	}
	if _, err := a.OpenAlbumLink(secret, "", proof, "10.0.0.9"); err != nil {
		t.Errorf("with its proof: %v", err)
	}
	if _, err := a.OpenAlbumLink(secret, "", proof+"0", "10.0.0.9"); !errors.Is(err, ErrLinkPassword) {
		t.Errorf("with a wrong proof: %v", err)
	}
	plain, plainSecret, err := a.NewAlbumLink(anna.ID, "folder2", "Open", 3, false, "")
	noErr(t, err)
	if a.LinkProof(plainSecret) != "" || plain.Password {
		t.Error("a link without a password has a proof")
	}
	// Wrong passwords are counted per address and link.
	for i := 0; i < MaxFailures; i++ {
		_, _ = a.OpenAlbumLink(secret, "guess", "", "10.0.0.2")
	}
	var throttled *ThrottledError
	if _, err := a.OpenAlbumLink(secret, "open sesame", "", "10.0.0.2"); !errors.As(err, &throttled) {
		t.Errorf("after %d wrong passwords: %v", MaxFailures, err)
	}
	// The proof still opens it, and so does the password once the wait is over.
	if _, err := a.OpenAlbumLink(secret, "", proof, "10.0.0.2"); err != nil {
		t.Errorf("the proof during the wait: %v", err)
	}
	c.t = c.t.Add(FailureWindow + time.Second)
	if _, err := a.OpenAlbumLink(secret, "open sesame", "", "10.0.0.2"); err != nil {
		t.Errorf("after the wait: %v", err)
	}
}

// TestAlbumLinksAreCheckedAndBounded: a link needs a target, a name, a
// life within MaxLinkDays and a password long enough; a person keeps at
// most AlbumLinks, the installation AlbumLinksTotal, ended ones aside;
// a journal that names no link or an unknown user does not load.
func TestAlbumLinksAreCheckedAndBounded(t *testing.T) {
	b := budget.Default()
	b.AlbumLinks, b.AlbumLinksTotal = 2, 3
	budget.Set(b)
	t.Cleanup(func() { budget.Set(budget.Default()) })
	a, _, _ := newAccounts(t)
	anna, err := a.CreateUser("anna", pw)
	noErr(t, err)
	paul, err := a.CreateUser("paul", pw)
	noErr(t, err)
	for name, f := range map[string]func() error{
		"no target": func() error { _, _, err := a.NewAlbumLink(anna.ID, "a/b", "N", 1, false, ""); return err },
		"no name":   func() error { _, _, err := a.NewAlbumLink(anna.ID, "f", "  ", 1, false, ""); return err },
		"a long name": func() error {
			_, _, err := a.NewAlbumLink(anna.ID, "f", strings.Repeat("n", maxLinkName+1), 1, false, "")
			return err
		},
		"a control char": func() error { _, _, err := a.NewAlbumLink(anna.ID, "f", "a\x07b", 1, false, ""); return err },
		"too long":       func() error { _, _, err := a.NewAlbumLink(anna.ID, "f", "N", MaxLinkDays+1, false, ""); return err },
		"negative":       func() error { _, _, err := a.NewAlbumLink(anna.ID, "f", "N", -1, false, ""); return err },
		"short password": func() error { _, _, err := a.NewAlbumLink(anna.ID, "f", "N", 1, false, "abc"); return err },
	} {
		if err := f(); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if _, _, err := a.NewAlbumLink("nobody", "f", "N", 1, false, ""); !errors.Is(err, ErrNotFound) {
		t.Errorf("unknown user: %v", err)
	}
	first, _, err := a.NewAlbumLink(anna.ID, "f1", "One", MaxLinkDays, false, "")
	noErr(t, err)
	_, _, err = a.NewAlbumLink(anna.ID, "f2", "Two", 1, false, "")
	noErr(t, err)
	if _, _, err := a.NewAlbumLink(anna.ID, "f3", "Three", 1, false, ""); !errors.Is(err, ErrInvalid) {
		t.Errorf("past a person's bound: %v", err)
	}
	_, _, err = a.NewAlbumLink(paul.ID, "f3", "Three", 1, false, "")
	noErr(t, err)
	if _, _, err := a.NewAlbumLink(paul.ID, "f4", "Four", 1, false, ""); !errors.Is(err, ErrInvalid) {
		t.Errorf("past the installation's bound: %v", err)
	}
	if _, err := a.RevokeAlbumLink(anna.ID, first.ID, false); err != nil {
		t.Fatal(err)
	}
	if _, _, err := a.NewAlbumLink(paul.ID, "f4", "Four", 1, false, ""); err != nil {
		t.Errorf("after one ended: %v", err)
	}
	if _, err := a.RevokeAlbumLink(anna.ID, "nothing", true); !errors.Is(err, ErrNotFound) {
		t.Errorf("an unknown link: %v", err)
	}
	for _, rec := range []string{
		`{"v":1,"kind":"AlbumLinkCreated","user":"ghost","link":{"id":"l1","target":"f","hash":"h"}}`,
		`{"v":1,"kind":"AlbumLinkCreated","user":"ghost"}`,
		`{"v":1,"kind":"AlbumLinkRevoked","link":{"id":""}}`,
	} {
		if _, err := New([][]byte{[]byte(rec)}, func([]byte) error { return nil }, WithIterations(1000)); err == nil {
			t.Errorf("%s was loaded", rec)
		}
	}
	// A link revoked or opened that is gone is no reason not to load.
	if _, err := New([][]byte{[]byte(`{"v":1,"kind":"AlbumLinkRevoked","link":{"id":"gone"}}`), []byte(`{"v":1,"kind":"AlbumLinkOpened","link":{"id":"gone"}}`)},
		func([]byte) error { return nil }, WithIterations(1000)); err != nil {
		t.Errorf("events of a link that is gone: %v", err)
	}
}
