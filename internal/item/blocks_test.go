package item

import (
	"errors"
	"testing"
)

func TestBlockKindsOfADR0042(t *testing.T) {
	s := setup(t)
	page := mustItem(t)(s.Create("anna", NewItem{Space: "PLAT", Type: "page", Title: "Runbook"}))
	good := []Block{
		{Kind: TOC},
		{Kind: TaskItem, Text: "Back up", Checked: true},
		{Kind: TaskItem, Text: ""},
		{Kind: Panel, Tone: "info", Text: "Read me", Marks: []Mark{{Type: MarkItalic, Start: 0, End: 4}}},
		{Kind: Table, Text: "a\tb\n1\t2\n\t"},
		{Kind: Table, Text: "single"},
		{Kind: Children},
	}
	noErr(t, s.CommitBody("anna", page.ID, Doc{Blocks: good}))
	bad := map[string]Block{
		"panel without tone":     {Kind: Panel, Text: "x"},
		"panel with a bad tone":  {Kind: Panel, Tone: "pink", Text: "x"},
		"tone on a paragraph":    {Kind: Paragraph, Tone: "info", Text: "x"},
		"checked paragraph":      {Kind: Paragraph, Checked: true, Text: "x"},
		"empty table":            {Kind: Table},
		"ragged table":           {Kind: Table, Text: "a\tb\n1"},
		"mark across two cells":  {Kind: Table, Text: "ab\tc", Marks: []Mark{{Type: MarkBold, Start: 1, End: 4}}},
		"text in a toc":          {Kind: TOC, Text: "x"},
		"text in children":       {Kind: Children, Text: "x"},
		"reference on a task":    {Kind: TaskItem, Text: "x", Ref: page.ID},
		"level on a panel":       {Kind: Panel, Tone: "note", Text: "x", Level: 2},
		"mentions in a children": {Kind: Children, Mentions: []ID{page.ID}},
	}
	for name, b := range bad {
		if err := s.CommitBody("anna", page.ID, Doc{Blocks: []Block{b}}); !errors.Is(err, ErrValidation) {
			t.Errorf("%s: err = %v, want ErrValidation", name, err)
		}
	}
	// Table cells are text: search finds them.
	noErr(t, s.GrantSystemRole("root", "root", RoleAdmin))
	hits, err := s.As("root").Search("primary", Query{})
	noErr(t, err)
	if len(hits) != 0 {
		t.Fatalf("found %d hits for a word not in the body", len(hits))
	}
	noErr(t, s.CommitBody("anna", page.ID, Doc{Blocks: []Block{{Kind: Table, Text: "Host\tRole\ndb1\tprimary"}}}))
	if hits, err = s.As("root").Search("primary", Query{}); err != nil || len(hits) != 1 {
		t.Fatalf("table cell not found: %v, %v", hits, err)
	}
}

func TestTablesAreFormattedSizedAndColoured(t *testing.T) {
	s := setup(t)
	page := mustItem(t)(s.Create("anna", NewItem{Space: "PLAT", Type: "page", Title: "Hosts"}))
	table := Block{Kind: Table, Text: "Host\tRole\ndb1\tprimary",
		Marks:  []Mark{{Type: MarkBold, Start: 0, End: 4}, {Type: MarkItalic, Start: 14, End: 21}, {Type: MarkLink, Start: 10, End: 13, Href: "https://db1.example.org"}},
		Widths: []int{0, 240}, Heights: []int{40, 0},
		Cells: []Cell{{Row: 0, Col: 1, Fill: "blue"}, {Row: 1, Col: 0, Border: "red"}, {Row: 1, Col: 1, Fill: "gray", Border: "teal"}}}
	noErr(t, s.CommitBody("anna", page.ID, Doc{Blocks: []Block{table}}))
	got := mustItem(t)(s.Get(page.ID)).Body.Blocks[0]
	if len(got.Marks) != 3 || len(got.Cells) != 3 || got.Widths[1] != 240 || got.Heights[0] != 40 {
		t.Fatalf("table = %+v", got)
	}
	cells := TableCells(got)
	if cells[1][1].Text != "primary" || len(cells[1][1].Marks) != 1 || cells[1][1].Marks[0] != (Mark{Type: MarkItalic, Start: 0, End: 7}) {
		t.Fatalf("cell 1,1 = %+v", cells[1][1])
	}
	if len(cells[0][0].Marks) != 1 || len(cells[0][1].Marks) != 0 || cells[1][0].Marks[0].Href != "https://db1.example.org" {
		t.Fatalf("cells = %+v", cells)
	}

	with := func(f func(*Block)) Block {
		b := table
		b.Marks = nil
		b.Widths, b.Heights, b.Cells = nil, nil, nil
		f(&b)
		return b
	}
	bad := map[string]Block{
		"a mention in a cell": with(func(b *Block) {
			b.Mentions = []ID{page.ID}
			b.Marks = []Mark{{Type: MarkMention, Start: 0, End: 4, Ref: page.ID}}
		}),
		"a secret in a cell":        with(func(b *Block) { b.Marks = []Mark{{Type: MarkSecret, Start: 0, End: 4, Ref: "s1"}} }),
		"a mark over a line break":  with(func(b *Block) { b.Marks = []Mark{{Type: MarkBold, Start: 5, End: 12}} }),
		"too few widths":            with(func(b *Block) { b.Widths = []int{100} }),
		"too many heights":          with(func(b *Block) { b.Heights = []int{20, 20, 20} }),
		"every width 0":             with(func(b *Block) { b.Widths = []int{0, 0} }),
		"a width too small":         with(func(b *Block) { b.Widths = []int{10, 0} }),
		"a width too large":         with(func(b *Block) { b.Widths = []int{2001, 0} }),
		"a height too small":        with(func(b *Block) { b.Heights = []int{0, 8} }),
		"a negative height":         with(func(b *Block) { b.Heights = []int{-20, 0} }),
		"a cell outside":            with(func(b *Block) { b.Cells = []Cell{{Row: 2, Col: 0, Fill: "blue"}} }),
		"a cell twice":              with(func(b *Block) { b.Cells = []Cell{{Row: 0, Col: 0, Fill: "blue"}, {Row: 0, Col: 0, Border: "red"}} }),
		"cells out of order":        with(func(b *Block) { b.Cells = []Cell{{Row: 1, Col: 0, Fill: "blue"}, {Row: 0, Col: 1, Fill: "red"}} }),
		"a cell without colour":     with(func(b *Block) { b.Cells = []Cell{{Row: 0, Col: 0}} }),
		"a colour not a tone":       with(func(b *Block) { b.Cells = []Cell{{Row: 0, Col: 0, Fill: "#ff0000"}} }),
		"an empty list of cells":    with(func(b *Block) { b.Cells = []Cell{} }),
		"widths on a paragraph":     {Kind: Paragraph, Text: "x", Widths: []int{100}},
		"coloured cells on a panel": {Kind: Panel, Tone: "info", Text: "x", Cells: []Cell{{Fill: "blue"}}},
	}
	for name, b := range bad {
		if err := s.CommitBody("anna", page.ID, Doc{Blocks: []Block{b}}); !errors.Is(err, ErrValidation) {
			t.Errorf("%s: err = %v, want ErrValidation", name, err)
		}
	}
}

// TestTheTextOfACellTakesAColourAndASize: the text of a cell, a paragraph,
// a heading, a list item, a task, a quote or a panel is coloured in a tone
// and sized in a named size, inside one cell, and nowhere else: not in a
// code block (ADR-0238).
func TestTheTextOfACellTakesAColourAndASize(t *testing.T) {
	s := setup(t)
	page := mustItem(t)(s.Create("anna", NewItem{Space: "PLAT", Type: "page", Title: "Hosts"}))
	table := Block{Kind: Table, Text: "Host\tRole\ndb1\tprimary", Marks: []Mark{{Type: MarkColor, Start: 0, End: 4, Value: "red"},
		{Type: MarkSize, Start: 0, End: 4, Value: "larger"}, {Type: MarkSize, Start: 14, End: 21, Value: "small"}}}
	// A paragraph's text takes them too.
	para := Block{Kind: Paragraph, Text: "Stop the writers.", Marks: []Mark{{Type: MarkColor, Start: 0, End: 4, Value: "orange"}, {Type: MarkSize, Start: 5, End: 8, Value: "large"}}}
	// So do a heading's, a list item's and a task's.
	heading := Block{Kind: Heading, Level: 1, Text: "Big", Marks: []Mark{{Type: MarkSize, Start: 0, End: 3, Value: "larger"}}}
	bullet := Block{Kind: BulletItem, Text: "red", Marks: []Mark{{Type: MarkColor, Start: 0, End: 3, Value: "red"}}}
	ordered := Block{Kind: OrderedItem, Text: "one", Marks: []Mark{{Type: MarkColor, Start: 0, End: 3, Value: "blue"}}}
	task := Block{Kind: TaskItem, Text: "do", Marks: []Mark{{Type: MarkSize, Start: 0, End: 2, Value: "small"}}}
	quote := Block{Kind: Quote, Text: "said", Marks: []Mark{{Type: MarkColor, Start: 0, End: 4, Value: "gray"}}}
	panel := Block{Kind: Panel, Tone: "warning", Text: "Stop", Marks: []Mark{{Type: MarkSize, Start: 0, End: 4, Value: "large"}}}
	noErr(t, s.CommitBody("anna", page.ID, Doc{Blocks: []Block{table, para, heading, bullet, ordered, task, quote, panel}}))
	if got := mustItem(t)(s.Get(page.ID)).Body.Blocks[1].Marks; len(got) != 2 || got[0].Value != "orange" || got[1].Value != "large" {
		t.Fatalf("paragraph marks = %+v", got)
	}
	cells := TableCells(mustItem(t)(s.Get(page.ID)).Body.Blocks[0])
	if len(cells[0][0].Marks) != 2 || cells[1][1].Marks[0] != (Mark{Type: MarkSize, Start: 0, End: 7, Value: "small"}) {
		t.Fatalf("cells = %+v", cells)
	}
	bad := map[string]Block{
		"a colour not a tone":             {Kind: Table, Text: "a\tb", Marks: []Mark{{Type: MarkColor, Start: 0, End: 1, Value: "#ff0000"}}},
		"a size not named":                {Kind: Table, Text: "a\tb", Marks: []Mark{{Type: MarkSize, Start: 0, End: 1, Value: "14pt"}}},
		"a colour without a tone":         {Kind: Table, Text: "a\tb", Marks: []Mark{{Type: MarkColor, Start: 0, End: 1}}},
		"a colour across two cells":       {Kind: Table, Text: "a\tb", Marks: []Mark{{Type: MarkColor, Start: 0, End: 3, Value: "red"}}},
		"a colour with a target":          {Kind: Table, Text: "a\tb", Marks: []Mark{{Type: MarkColor, Start: 0, End: 1, Value: "red", Href: "https://x.org"}}},
		"a value on a bold mark":          {Kind: Table, Text: "a\tb", Marks: []Mark{{Type: MarkBold, Start: 0, End: 1, Value: "red"}}},
		"a colour in a code block":        {Kind: CodeBlock, Text: "red", Marks: []Mark{{Type: MarkColor, Start: 0, End: 3, Value: "red"}}},
		"a size not named in a paragraph": {Kind: Paragraph, Text: "big", Marks: []Mark{{Type: MarkSize, Start: 0, End: 3, Value: "huge"}}},
	}
	for name, b := range bad {
		if err := s.CommitBody("anna", page.ID, Doc{Blocks: []Block{b}}); !errors.Is(err, ErrValidation) {
			t.Errorf("%s: err = %v, want ErrValidation", name, err)
		}
	}
}

// A list item and a task are indented up to MaxListIndent levels; other
// blocks are not (ADR-draft-list-items-are-indented).
func TestListItemsAreIndented(t *testing.T) {
	s := setup(t)
	page := mustItem(t)(s.Create("anna", NewItem{Space: "PLAT", Type: "page", Title: "p"}))
	ok := Doc{Blocks: []Block{
		{Kind: BulletItem, Text: "a"}, {Kind: BulletItem, Text: "b", Indent: 1}, {Kind: OrderedItem, Text: "c", Indent: 2},
		{Kind: TaskItem, Text: "d", Indent: MaxListIndent}, {Kind: BulletItem, Text: "e", Indent: 3},
	}}
	noErr(t, s.CommitBody("anna", page.ID, ok))
	got := mustItem(t)(s.Get(page.ID)).Body.Blocks
	for i, want := range []int{0, 1, 2, MaxListIndent, 3} {
		if got[i].Indent != want {
			t.Errorf("block %d: indent %d, want %d", i, got[i].Indent, want)
		}
	}
	for name, b := range map[string]Block{
		"a paragraph":  {Kind: Paragraph, Text: "x", Indent: 1},
		"a heading":    {Kind: Heading, Text: "x", Indent: 1},
		"too deep":     {Kind: BulletItem, Text: "x", Indent: MaxListIndent + 1},
		"below nought": {Kind: OrderedItem, Text: "x", Indent: -1},
	} {
		if err := s.CommitBody("anna", page.ID, Doc{Blocks: []Block{b}}); !errors.Is(err, ErrValidation) {
			t.Errorf("%s: err = %v", name, err)
		}
	}
}
