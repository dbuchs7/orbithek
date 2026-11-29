package export

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"io"
	"strings"
	"testing"

	"github.com/dbuchs7/orbithek/internal/item"
)

// A list with levels is written as lists inside lists, in every format
// (ADR-draft-list-items-are-indented).
func levelsDoc() Document {
	li := func(kind item.BlockKind, text string, indent int) item.Block {
		return item.Block{Kind: kind, Text: text, Indent: indent}
	}
	return Document{Pages: []Page{{ID: "root", Key: "OPS-1", Title: "Levels", Body: []item.Block{
		li(item.OrderedItem, "one", 0),
		li(item.BulletItem, "dot", 1),
		li(item.OrderedItem, "deep a", 2),
		li(item.OrderedItem, "deep b", 2),
		li(item.BulletItem, "dot two", 1),
		li(item.OrderedItem, "two", 0),
		{Kind: item.TaskItem, Text: "todo", Indent: 1, Checked: true},
		{Kind: item.Paragraph, Text: "between"},
		li(item.OrderedItem, "again", 0),
		li(item.BulletItem, "lone", 2),
	}}}}
}

func TestHTMLWritesListsInsideLists(t *testing.T) {
	var b bytes.Buffer
	if err := HTML(&b, levelsDoc(), "en"); err != nil {
		t.Fatal(err)
	}
	h := b.String()
	want := `<ol><li>one<ul><li>dot<ol><li>deep a</li><li>deep b</li></ol></li><li>dot two</li></ul></li>` +
		`<li>two<ul class="tasks"><li><span class="box">☑</span> todo</li></ul></li></ol>`
	if !strings.Contains(h, want) {
		t.Errorf("the HTML lacks the nested list:\n%s", h)
	}
	// An item two levels below one with nothing between hangs in a level
	// without an item of its own.
	if want := `<ol><li>again<ul><li class="bare"><ul><li>lone</li></ul></li></ul></li></ol>`; !strings.Contains(h, want) {
		t.Errorf("the HTML lacks the list with a skipped level:\n%s", h)
	}
	// Every list and item that opens also closes.
	for _, tag := range []string{"ul", "ol", "li"} {
		if open, shut := strings.Count(h, "<"+tag+">")+strings.Count(h, "<"+tag+" "), strings.Count(h, "</"+tag+">"); open != shut {
			t.Errorf("<%s> opens %d times and closes %d times", tag, open, shut)
		}
	}
	if err := xml.NewDecoder(strings.NewReader(h[strings.Index(h, "<ol><li>one"):strings.Index(h, "<p>between")])).Decode(new(struct{})); err != nil && err != io.EOF {
		t.Errorf("the list is not well-formed: %v", err)
	}
}

func TestMarkdownIndentsListLevels(t *testing.T) {
	var b bytes.Buffer
	if err := Markdown(&b, levelsDoc()); err != nil {
		t.Fatal(err)
	}
	want := strings.Join([]string{
		"1. one",
		"    - dot",
		"        1. deep a",
		"        2. deep b",
		"    - dot two",
		"2. two",
		"    - [x] todo",
		"",
		"between",
		"",
		"1. again",
		"        - lone",
	}, "\n")
	if !strings.Contains(b.String(), want) {
		t.Errorf("the Markdown lacks the indented list:\n%s", b.String())
	}
}

func TestWordWritesListLevels(t *testing.T) {
	var buf bytes.Buffer
	if err := DOCX(&buf, levelsDoc()); err != nil {
		t.Fatal(err)
	}
	zr, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if err != nil {
		t.Fatal(err)
	}
	parts := map[string]string{}
	for _, f := range zr.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		data, _ := io.ReadAll(rc)
		rc.Close()
		parts[f.Name] = string(data)
		if strings.HasSuffix(f.Name, ".xml") {
			if err := xml.Unmarshal(data, new(struct{})); err != nil {
				t.Errorf("%s is not well-formed: %v", f.Name, err)
			}
		}
	}
	doc, num := parts["word/document.xml"], parts["word/numbering.xml"]
	// The level of each numbered item, and how many numberings there are:
	// "one" and "two" count on together, the two deep ones together, and
	// "again" after the paragraph begins anew.
	for _, want := range []string{`<w:ilvl w:val="0"/>`, `<w:ilvl w:val="1"/>`, `<w:ilvl w:val="2"/>`} {
		if !strings.Contains(doc, want) {
			t.Errorf("the document lacks %s", want)
		}
	}
	if n := strings.Count(num, "<w:num "); n != 4 {
		t.Errorf("%d numberings, want the bullets' and three numbered lists'\n%s", n, num)
	}
	if !strings.Contains(num, `<w:lvlOverride w:ilvl="2"><w:startOverride w:val="1"/>`) {
		t.Errorf("the deep list does not begin at 1 on its level:\n%s", num)
	}
	if !strings.Contains(num, `<w:multiLevelType w:val="multilevel"/>`) || !strings.Contains(num, `<w:lvlText w:val="%3."/>`) {
		t.Errorf("the numbered list defines no levels:\n%s", num)
	}
	if !strings.Contains(doc, `<w:ind w:left="1440"/>`) {
		t.Error("the task below the first level is not indented")
	}
}
