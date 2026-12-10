package auth

import (
	"errors"
	"testing"

	"github.com/dbuchs7/orbithek/internal/budget"
)

// TestHiddenPicturesAreKeptPerUserAndSurviveReload: a picture is hidden
// and shown again with one record each, only for its user, apart from
// the favourites, and a reload of the journal gives the marks back
// (ADR-0292).
func TestHiddenPicturesAreKeptPerUserAndSurviveReload(t *testing.T) {
	a, j, _ := newAccounts(t)
	anna, err := a.CreateUser("anna", "anna's password")
	noErr(t, err)
	paul, err := a.CreateUser("paul", "paul's password")
	noErr(t, err)
	lake := PictureRef{Item: "id001", File: "00112233445566778899aabbccddeeff"}
	hill := PictureRef{Item: "id002", File: "ffeeddccbbaa99887766554433221100"}
	noErr(t, a.SetPictureHidden(anna.ID, lake, true))
	noErr(t, a.SetPictureHidden(anna.ID, hill, true))
	n := len(j.records)
	noErr(t, a.SetPictureHidden(anna.ID, lake, true))  // already: nothing recorded
	noErr(t, a.SetPictureHidden(paul.ID, lake, false)) // not hidden: nothing recorded
	// Moved to another item, the file is the same picture (ADR-0188).
	noErr(t, a.SetPictureHidden(anna.ID, PictureRef{Item: "id009", File: lake.File}, true))
	if len(j.records) != n {
		t.Error("an unchanged mark was recorded again")
	}
	if got := a.PicturesHidden(anna.ID); len(got) != 2 || !got[lake] || !got[hill] {
		t.Fatalf("anna's hidden pictures %v", got)
	}
	if got := a.PicturesHidden(paul.ID); len(got) != 0 {
		t.Fatalf("paul has anna's hidden pictures: %v", got)
	}
	if got := a.PictureFavourites(anna.ID); len(got) != 0 {
		t.Fatalf("hiding marked favourites: %v", got)
	}
	for _, bad := range []PictureRef{{}, {Item: "id001"}, {Item: "a/b", File: lake.File}, {Item: "id001", File: "XYZ"}} {
		if err := a.SetPictureHidden(anna.ID, bad, true); !errors.Is(err, ErrInvalid) {
			t.Errorf("%v: %v", bad, err)
		}
	}
	if err := a.SetPictureHidden("nobody", lake, true); !errors.Is(err, ErrNotFound) {
		t.Errorf("unknown user: %v", err)
	}
	if got := a.PicturesHidden("nobody"); len(got) != 0 {
		t.Errorf("unknown user's hidden pictures: %v", got)
	}

	b, err := New(j.records, j.append, WithIterations(1000))
	noErr(t, err)
	if got := b.PicturesHidden(anna.ID); len(got) != 2 || !got[lake] || !got[hill] {
		t.Fatalf("after reload: %v", got)
	}
	// Shown again in the item it moved to, it is shown as it was hidden.
	noErr(t, b.SetPictureHidden(anna.ID, PictureRef{Item: "id009", File: lake.File}, false))
	c, err := New(j.records, j.append, WithIterations(1000))
	noErr(t, err)
	if got := c.PicturesHidden(anna.ID); len(got) != 1 || !got[hill] {
		t.Fatalf("one shown again, after reload: %v", got)
	}
}

// TestHiddenPicturesAreBounded: a user hides at most PicturesHidden
// pictures; showing one again is always possible.
func TestHiddenPicturesAreBounded(t *testing.T) {
	b := budget.Default()
	b.PicturesHidden = 2
	budget.Set(b)
	t.Cleanup(func() { budget.Set(budget.Default()) })
	a, _, _ := newAccounts(t)
	u, err := a.CreateUser("anna", "anna's password")
	noErr(t, err)
	refs := []PictureRef{{"i1", "00000000000000000000000000000001"}, {"i1", "00000000000000000000000000000002"}, {"i1", "00000000000000000000000000000003"}}
	noErr(t, a.SetPictureHidden(u.ID, refs[0], true))
	noErr(t, a.SetPictureHidden(u.ID, refs[1], true))
	if err := a.SetPictureHidden(u.ID, refs[2], true); !errors.Is(err, ErrInvalid) {
		t.Errorf("past the bound: %v", err)
	}
	noErr(t, a.SetPictureHidden(u.ID, refs[0], false))
	noErr(t, a.SetPictureHidden(u.ID, refs[2], true))
}

// TestHiddenPicturesOfAnUnknownUserAreRefusedOnLoad: a journal that names
// no such user, or no picture, does not load.
func TestHiddenPicturesOfAnUnknownUserAreRefusedOnLoad(t *testing.T) {
	for _, rec := range []string{
		`{"v":1,"kind":"PictureHiddenSet","user":"ghost","picture":{"item":"i1","file":"00000000000000000000000000000001"},"on":true}`,
	} {
		if _, err := New([][]byte{[]byte(rec)}, func([]byte) error { return nil }, WithIterations(1000)); err == nil {
			t.Errorf("%s was loaded", rec)
		}
	}
}

// TestHiddenFoldersAreKeptPerUserAndSurviveReload: a folder is hidden and
// shown again with one record each, only for its user, within the budget
// FoldersHidden, and a reload gives the marks back
// (ADR-draft-folders-hidden-from-ones-own-timeline).
func TestHiddenFoldersAreKeptPerUserAndSurviveReload(t *testing.T) {
	b := budget.Default()
	b.FoldersHidden = 2
	budget.Set(b)
	t.Cleanup(func() { budget.Set(budget.Default()) })
	a, j, _ := newAccounts(t)
	anna, err := a.CreateUser("anna", "anna's password")
	noErr(t, err)
	paul, err := a.CreateUser("paul", "paul's password")
	noErr(t, err)
	noErr(t, a.SetFolderHidden(anna.ID, "f1", true))
	noErr(t, a.SetFolderHidden(anna.ID, "f2", true))
	n := len(j.records)
	noErr(t, a.SetFolderHidden(anna.ID, "f1", true))
	noErr(t, a.SetFolderHidden(paul.ID, "f1", false))
	if len(j.records) != n {
		t.Error("an unchanged mark was recorded again")
	}
	if err := a.SetFolderHidden(anna.ID, "f3", true); !errors.Is(err, ErrInvalid) {
		t.Errorf("past the bound: %v", err)
	}
	for _, bad := range []string{"", "a/b"} {
		if err := a.SetFolderHidden(anna.ID, bad, true); !errors.Is(err, ErrInvalid) {
			t.Errorf("%q: %v", bad, err)
		}
	}
	if err := a.SetFolderHidden("nobody", "f1", true); !errors.Is(err, ErrNotFound) {
		t.Errorf("unknown user: %v", err)
	}
	if got := a.FoldersHidden(paul.ID); len(got) != 0 {
		t.Errorf("paul has anna's folders: %v", got)
	}
	c, err := New(j.records, j.append, WithIterations(1000))
	noErr(t, err)
	if got := c.FoldersHidden(anna.ID); len(got) != 2 || !got["f1"] || !got["f2"] {
		t.Fatalf("after reload: %v", got)
	}
	noErr(t, c.SetFolderHidden(anna.ID, "f1", false))
	d, err := New(j.records, j.append, WithIterations(1000))
	noErr(t, err)
	if got := d.FoldersHidden(anna.ID); len(got) != 1 || !got["f2"] {
		t.Fatalf("one shown again: %v", got)
	}
	if _, err := New([][]byte{[]byte(`{"v":1,"kind":"FolderHiddenSet","user":"ghost","folder":"f1","on":true}`)}, func([]byte) error { return nil }, WithIterations(1000)); err == nil {
		t.Error("a hidden folder of an unknown user was loaded")
	}
}
