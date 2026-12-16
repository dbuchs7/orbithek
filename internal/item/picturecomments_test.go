package item

import (
	"errors"
	"math"
	"strings"
	"testing"
)

const (
	picV1  = ID("0000000000000000000000000000b001")
	picV2  = ID("0000000000000000000000000000b002")
	clipF  = ID("0000000000000000000000000000b003")
	otherF = ID("0000000000000000000000000000b004")
)

// picturePage makes a page with a picture in two versions, a video and a
// text file.
func picturePage(t *testing.T, s *Store) Item {
	t.Helper()
	page := mustItem(t)(s.Create("anna", NewItem{Space: "PLAT", Type: "page", Title: "Slides"}))
	for _, a := range []Attachment{
		{ID: picV1, Name: "slide-1.png", Type: "image/png", Size: 3, SHA256: strings.Repeat("ab", 32)},
		{ID: picV2, Name: "slide-1.png", Type: "image/png", Size: 3, SHA256: strings.Repeat("cd", 32), Source: &Source{Item: page.ID, Attachment: picV1}},
		{ID: clipF, Name: "clip.mp4", Type: "video/mp4", Size: 3, SHA256: strings.Repeat("ef", 32)},
		{ID: otherF, Name: "notes.txt", Type: "text/plain", Size: 3, SHA256: strings.Repeat("aa", 32)},
	} {
		if _, err := s.AddAttachment("anna", page.ID, a); err != nil {
			t.Fatal(err)
		}
	}
	return page
}

func TestACommentOnAPictureIsAThreadOnTheWholePictureOrOneArea(t *testing.T) {
	s := permFixture(t)
	page := picturePage(t, s)
	whole := mustComment(t)(s.Comment("anna", page.ID, NewComment{Text: "Too much text on this slide", Anchor: &Anchor{File: picV1}}))
	if whole.Anchor == nil || whole.Anchor.File != picV1 || whole.Anchor.Version != "" || whole.Anchor.Rects != nil {
		t.Fatalf("anchor = %+v", whole.Anchor)
	}
	area := Anchor{File: picV1, Version: picV2, Rects: []Rect{{X: 0.5, Y: 0.25, W: 0.5, H: 0.75}}}
	c := mustComment(t)(s.Comment("anna", page.ID, NewComment{Text: "This chart is from 2024", Anchor: &area}))
	if c.Anchor.Version != picV2 || len(c.Anchor.Rects) != 1 || c.Anchor.Rects[0].X != 0.5 {
		t.Fatalf("anchor = %+v", c.Anchor)
	}
	// The area is the comment's own: changing the request afterwards
	// changes nothing.
	area.Rects[0].X = 0.1
	// A comment on a picture is a thread like any other.
	r := mustComment(t)(s.Comment("bert", page.ID, NewComment{Text: "Updated.", Reply: c.ID}))
	if r.Reply != c.ID {
		t.Errorf("reply = %+v", r)
	}
	noErr(t, s.ResolveComment("anna", page.ID, c.ID, true))
	// A drawing is a picture too, and a task without a body has pictures.
	task := mustItem(t)(s.Create("anna", NewItem{Space: "PLAT", Type: "task", Title: "Review", Properties: Props{"priority": "low"}}))
	const taskPic = ID("0000000000000000000000000000b005")
	if _, err := s.AddAttachment("anna", task.ID, Attachment{ID: taskPic, Name: "flow.drawing.png", Type: "image/png", Size: 3, SHA256: strings.Repeat("bb", 32)}); err != nil {
		t.Fatal(err)
	}
	mustComment(t)(s.Comment("anna", task.ID, NewComment{Text: "Missing a step", Anchor: &Anchor{File: taskPic}}))
	// The comments survive the journal (permFixture replays it).
	got, err := s.As("anna").Comments(page.ID)
	noErr(t, err)
	if len(got) != 3 || got[1].Anchor == nil || got[1].Anchor.Rects[0].X != 0.5 || !got[1].Resolved {
		t.Errorf("comments = %+v", got)
	}
}

func TestACommentOnAPictureSaysSomethingAndMarksAtMostOneArea(t *testing.T) {
	s := setup(t)
	page := picturePage(t, s)
	ok := func() Anchor {
		return Anchor{File: picV1, Version: picV2, Rects: []Rect{{X: 0, Y: 0, W: 1, H: 1}}}
	}
	for name, change := range map[string]func(*Anchor){
		"a later version":      func(a *Anchor) { a.File = picV2 },
		"no file of the item":  func(a *Anchor) { a.File = "0000000000000000000000000000ffff" },
		"a version of another": func(a *Anchor) { a.Version = clipF },
		"a video":              func(a *Anchor) { a.File, a.Version = clipF, "" },
		"a text file":          func(a *Anchor) { a.File, a.Version = otherF, "" },
		"a page":               func(a *Anchor) { a.Page = 1 },
		"a colour":             func(a *Anchor) { a.Color = "yellow" },
		"a quote":              func(a *Anchor) { a.Quote = "text" },
		"a prefix":             func(a *Anchor) { a.Prefix = "text" },
		"two areas":            func(a *Anchor) { a.Rects = append(a.Rects, Rect{X: 0, Y: 0, W: 0.5, H: 0.5}) },
		"off the picture":      func(a *Anchor) { a.Rects = []Rect{{X: 0.6, Y: 0, W: 0.5, H: 0.1}} },
		"no height":            func(a *Anchor) { a.Rects = []Rect{{X: 0, Y: 0, W: 0.5, H: 0}} },
		"not a number":         func(a *Anchor) { a.Rects = []Rect{{X: 0, Y: math.Inf(1), W: 0.1, H: 0.1}} },
		"also a drawing":       func(a *Anchor) { a.Drawing = picV1 },
		"also an element":      func(a *Anchor) { a.Element = "el" },
		"a suffix":             func(a *Anchor) { a.Suffix = "x" },
	} {
		a := ok()
		change(&a)
		if _, err := s.Comment("anna", page.ID, NewComment{Text: "?", Anchor: &a}); !errors.Is(err, ErrValidation) {
			t.Errorf("%s: %v", name, err)
		}
	}
	// Unlike a highlight in a PDF, a comment on a picture says something.
	a := ok()
	if _, err := s.Comment("anna", page.ID, NewComment{Text: "  ", Anchor: &a}); !errors.Is(err, ErrValidation) {
		t.Errorf("an empty comment on a picture: %v", err)
	}
	// A deleted picture takes no new comments.
	noErr(t, s.DeleteAttachment("anna", page.ID, picV1))
	noErr(t, s.DeleteAttachment("anna", page.ID, picV2))
	a = ok()
	if _, err := s.Comment("anna", page.ID, NewComment{Text: "?", Anchor: &a}); !errors.Is(err, ErrValidation) {
		t.Errorf("a deleted picture: %v", err)
	}
}

func TestAPictureWithCommentsStaysWithThem(t *testing.T) {
	s := permFixture(t)
	page := picturePage(t, s)
	dst := mustItem(t)(s.Create("anna", NewItem{Space: "PLAT", Type: "page", Title: "Archive"}))
	mustComment(t)(s.Comment("anna", page.ID, NewComment{Text: "Keep this", Anchor: &Anchor{File: picV1}}))
	if _, _, _, err := s.As("anna").planMove(page.ID, picV2, dst.ID); !errors.Is(err, ErrReferenced) {
		t.Errorf("a picture with comments moves: %v", err)
	}
}

// The album counts the open threads on a picture (ADR-0308): by its
// first version, whatever version they were made on; replies, resolved,
// deleted threads, highlights and comments on another file do not count.
func TestTheOpenThreadsOnAPictureAreCounted(t *testing.T) {
	s := permFixture(t)
	page := picturePage(t, s)
	anna := s.As("anna")
	if n := anna.OpenPictureComments(page.ID, picV1); n != 0 {
		t.Fatalf("without comments: %d", n)
	}
	a := mustComment(t)(anna.Comment(page.ID, NewComment{Text: "Whole", Anchor: &Anchor{File: picV1}}))
	mustComment(t)(anna.Comment(page.ID, NewComment{Text: "Area", Anchor: &Anchor{File: picV1, Version: picV2, Rects: []Rect{{X: 0, Y: 0, W: 0.5, H: 0.5}}}}))
	resolved := mustComment(t)(anna.Comment(page.ID, NewComment{Text: "Done", Anchor: &Anchor{File: picV1}}))
	deleted := mustComment(t)(anna.Comment(page.ID, NewComment{Text: "Oops", Anchor: &Anchor{File: picV1}}))
	mustComment(t)(anna.Comment(page.ID, NewComment{Text: "A reply", Reply: a.ID}))
	mustComment(t)(anna.AddComment(page.ID, "On the page"))
	noErr(t, anna.ResolveComment(page.ID, resolved.ID, true))
	noErr(t, anna.DeleteComment(page.ID, deleted.ID))
	if n := anna.OpenPictureComments(page.ID, picV1); n != 2 {
		t.Errorf("open threads = %d, want 2", n)
	}
	if n := s.As("ben").OpenPictureComments(page.ID, picV1); n != 2 {
		t.Errorf("a reader counts %d, want 2", n)
	}
	if n := s.As("carl").OpenPictureComments(page.ID, picV1); n != 0 {
		t.Errorf("one who may not read the item counts %d", n)
	}
	if n := anna.OpenPictureComments(page.ID, otherF); n != 0 {
		t.Errorf("another file counts %d", n)
	}
}

// A thread on a picture of a protected block is counted for the block's
// readers only (ADR-0210, ADR-0308).
func TestTheCountOfAProtectedPictureIsItsReadersOnly(t *testing.T) {
	s, page, _, _, _ := blockFixture(t)
	mustComment(t)(s.As("anna").Comment(page.ID, NewComment{Text: "Too high", Anchor: &Anchor{File: planV1}}))
	if n := s.As("ben").OpenPictureComments(page.ID, planV1); n != 0 {
		t.Errorf("ben counts %d on a protected picture", n)
	}
	if n := s.As("hanna").OpenPictureComments(page.ID, planV1); n != 1 {
		t.Errorf("hanna counts %d, want 1", n)
	}
}

// A comment on a picture that names someone by @username tells them, as
// every comment does (ADR-0084, ADR-0306), whether or not they watch the
// item; so does a reply in its thread.
func TestAMentionInACommentOnAPictureIsANotification(t *testing.T) {
	s := permFixture(t)
	page := picturePage(t, s)
	anna, ben := s.As("anna"), s.As("ben").Named("ben")
	root := mustComment(t)(anna.Comment(page.ID, NewComment{Text: "@ben is this the latest chart?", Anchor: &Anchor{File: picV1, Version: picV2, Rects: []Rect{{X: 0.1, Y: 0.1, W: 0.2, H: 0.2}}}}))
	mustComment(t)(anna.Comment(page.ID, NewComment{Text: "@ben and the colours?", Reply: root.ID}))
	got, _ := ben.Notifications(0, 10)
	if len(got) != 2 || !got[0].Mentioned || !got[1].Mentioned || got[0].Kind != CommentAdded || got[0].Item != page.ID || ben.Unread(0, 10) != 2 {
		t.Fatalf("ben is told %+v", got)
	}
}
