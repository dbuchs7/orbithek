package markdown

import (
	"strings"
	"testing"
	"time"
)

// TestAFileThatNestsDeeplyIsReadInItsLength: reading a file costs with
// the square of how deep its quotes and lists nest, so a few kilobytes of
// marks kept the server busy for seconds and a megabyte for minutes. The
// nesting is kept to maxNesting before the file is read; its text stays.
func TestAFileThatNestsDeeplyIsReadInItsLength(t *testing.T) {
	const deep = 50000
	lists := func() string {
		var b strings.Builder
		for i := range 2000 {
			b.WriteString(strings.Repeat(" ", 2*i) + "- step\n")
		}
		return b.String()
	}()
	for name, src := range map[string]string{
		"quotes":             strings.Repeat("> ", deep) + "the text\n",
		"quotes without gap": strings.Repeat(">", deep) + "the text\n",
		"bullets on a line":  strings.Repeat("- ", deep) + "the text\n",
		"numbers on a line":  strings.Repeat("1. ", deep) + "the text\n",
		"quotes and bullets": strings.Repeat("> - ", deep) + "the text\n",
		"lists by indent":    lists + "\nthe text\n",
	} {
		began := time.Now()
		d := Convert([]byte(src), Source{Name: "deep.md"})
		// Milliseconds as built; without the bound, seconds to minutes.
		if took := time.Since(began); took > 10*time.Second {
			t.Errorf("%s: %d bytes took %s", name, len(src), took)
		}
		var all strings.Builder
		for _, b := range d.Blocks {
			all.WriteString(b.Text + "\n")
		}
		if !strings.Contains(all.String(), "the text") {
			t.Errorf("%s: the text is lost: %d blocks", name, len(d.Blocks))
		}
	}
}

// TestNestingIsCutOnlyWhereItIsDeep: a file that nests no deeper than
// maxNesting is read as it stands, byte for byte; deeper marks are left
// out and the text behind them stays.
func TestNestingIsCutOnlyWhereItIsDeep(t *testing.T) {
	for _, src := range []string{
		"# Title\n\n> a quote\n> > inside\n\n- one\n  - two\n    1. three\n\n* * *\n\n*emphasis* and 2024. a year\n\n    code, indented\n",
		strings.Repeat("> ", maxNesting) + "as deep as it may be\n",
		"",
	} {
		if got := shallow([]byte(src)); string(got) != src {
			t.Errorf("a file within the depth was changed:\n%q\n%q", src, got)
		}
	}
	for src, want := range map[string]string{
		strings.Repeat(">", maxNesting+5) + " text\n":          strings.Repeat(">", maxNesting) + " text\n",
		strings.Repeat("- ", maxNesting+5) + "text\n":          strings.Repeat("- ", maxNesting) + strings.Repeat(" ", 5) + "text\n",
		strings.Repeat(" ", 4*maxNesting+40) + "code\nplain\n": strings.Repeat(" ", 4*maxNesting) + "code\nplain\n",
		strings.Repeat("7) ", maxNesting+1) + "*not a mark*\n": strings.Repeat("7) ", maxNesting) + " *not a mark*\n",
	} {
		if got := string(shallow([]byte(src))); got != want {
			t.Errorf("shallow(%.40q…) =\n%q, want\n%q", src, got, want)
		}
	}
}
