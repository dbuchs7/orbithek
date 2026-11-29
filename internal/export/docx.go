package export

import (
	"archive/zip"
	"bytes"
	"cmp"
	"fmt"
	"image"
	_ "image/gif" // the formats image.DecodeConfig reads for picture sizes
	_ "image/jpeg"
	_ "image/png"
	"io"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/dbuchs7/orbithek/internal/item"
	"github.com/dbuchs7/orbithek/internal/wordtemplate"
)

// Document is what an export writes: one page, or a page with the pages
// below it as a handbook (ADR-0071).
type Document struct {
	// Pages are in reading order; the first is the root, Depth 0.
	Pages []Page
	// Embeds are the items the bodies embed, by ID, as far as the reader
	// may read them; an embed missing here is shown as Restricted.
	Embeds     map[item.ID]Page
	Restricted string
	// Under names the left-out item a child page stands in place of in a
	// list of child pages, "under" when empty (ADR-0240).
	Under string
	// Contents, when set, heads a list of the pages at the start.
	Contents string
	// Figure and Table name an entry of a list of figures or of tables,
	// "Figure 1: caption" (ADR-0119); English when empty.
	Figure, Table string
	// Template, when set, is the Word template the document is written
	// into (ADR-0167): its styles, page, header, footer and cover, the
	// text where it marks it. Controls are the texts of its content
	// controls by tag; the facts of the root take their place.
	Template *wordtemplate.Template
	Controls map[string]string
}

// diagramName names what a bpmn, process, form, decision, architecture or
// start form block shows, for documents that do not draw it (ADR-0129,
// ADR-0144, ADR-0146, ADR-0148): "BPMN:" and the file, or the process,
// form or decision and its engine. An architecture sketch holds only its
// application's ID, so it is named by its caption, which the picker fills
// with the application's name, and its release or "newest release". A
// start form is named by the process it starts, or by its caption when
// the link was pasted without one; its link is a document's to keep out,
// since anyone who holds it starts the process.
func diagramName(bl item.Block, files map[item.ID]Image) string {
	switch bl.Kind {
	case item.Process:
		return "BPMN: " + bl.Process + " (" + bl.Engine + ")"
	case item.Form:
		return "Form: " + bl.Form + " (" + bl.Engine + ")"
	case item.Decision:
		return "Decision: " + bl.Decision + " (" + bl.Engine + ")"
	case item.Architecture:
		name := cmp.Or(strings.TrimSpace(bl.Text), bl.Application)
		if bl.Release == 0 {
			return "Architecture sketch: " + name + ", newest release (" + bl.Engine + ")"
		}
		return fmt.Sprintf("Architecture sketch: %s v%d (%s)", name, bl.Release, bl.Engine)
	case item.StartForm:
		return "Start form: " + cmp.Or(bl.Process, strings.TrimSpace(bl.Text), "public start link") + " (" + bl.Engine + ")"
	case item.ItemsView:
		return ViewName(bl)
	case item.StarmapBlock:
		return StarmapName(bl)
	case item.Slides:
		return SlidesName(bl)
	case item.SearchBlock:
		return SearchName(bl)
	}
	return "BPMN: " + files[bl.Ref].Name
}

// ViewName names a view of items in a document (ADR-0203): a document
// does not compute the view, it says what the view shows.
func ViewName(bl item.Block) string {
	name := "View: " + cmp.Or(bl.Layout, item.ViewTable) + " of " + cmp.Or(bl.ItemType, "every type") + " in " + cmp.Or(bl.Space, "every room")
	if bl.Query != "" {
		name += " where " + bl.Query
	}
	return name
}

// StarmapName names a starmap in a document
// (ADR-0252): a document does not draw the map, it
// says which map it is and how it is narrowed.
func StarmapName(bl item.Block) string {
	room := "the item's room"
	switch bl.Space {
	case "":
	case item.StarmapAllRooms:
		room = "every room"
	default:
		room = bl.Space
	}
	name := "Starmap of " + room
	if bl.Depth > 0 {
		name += fmt.Sprintf(" around this item, depth %d", bl.Depth)
	}
	if bl.Label != "" {
		name += ", label " + bl.Label
	}
	if bl.Search != "" {
		name += ", matching " + bl.Search
	}
	if hidden := slices.Concat(bl.HideTypes, bl.HideKinds); len(hidden) > 0 {
		name += ", without " + strings.Join(hidden, ", ")
	}
	return name
}

// SlidesName names a slide deck in a document
// (ADR-0260): a document does not show the
// slides; it says that a deck stands here, by its caption and the number
// of slides it keeps.
func SlidesName(bl item.Block) string {
	name := "Slide deck"
	if c := strings.TrimSpace(bl.Text); c != "" {
		name += ": " + c
	}
	switch n := len(bl.Files); n {
	case 0:
	case 1:
		name += " (1 slide)"
	default:
		name += fmt.Sprintf(" (%d slides)", n)
	}
	return name
}

// SearchName names a search field in a document
// (ADR-0264): a document
// cannot search, it says what the field searches and the label and type
// its hits carry. A page other than the item is not named by its title,
// which the document's reader may not read (D10).
func SearchName(bl item.Block) string {
	page := "this page"
	if bl.Ref != "" {
		page = "another page"
	}
	var name string
	switch bl.Scope {
	case item.ScopePage:
		name = "Search field: " + page
	case item.ScopeTree:
		name = "Search field: " + page + " and the pages below it"
	case item.ScopeBelow:
		name = "Search field: the pages below " + page
	default:
		name = "Search field: the item's room"
		if bl.Space != "" {
			name = "Search field: room " + bl.Space
		}
	}
	if bl.Label != "" {
		name += ", label " + bl.Label
	}
	if bl.ItemType != "" {
		name += ", type " + bl.ItemType
	}
	return name
}

// namedByCaption reports whether a block's name in a document is its
// caption, which is then not written again below it.
func namedByCaption(bl item.Block) bool {
	return bl.Kind == item.Architecture || bl.Kind == item.StartForm && bl.Process == "" || bl.Kind == item.Slides
}

// listing is what a list of figures (kind Figures) or of tables (Tables)
// shows for a body: each picture or table, numbered in the order of the
// body, with its caption or a table's header row (ADR-0119).
func listing(d Document, body []item.Block, kind item.BlockKind) []string {
	figure, table := cmp.Or(d.Figure, "Figure"), cmp.Or(d.Table, "Table")
	var out []string
	for _, b := range body {
		switch {
		case kind == item.Figures && b.Kind == item.Image:
			out = append(out, entry(fmt.Sprintf("%s %d", figure, len(out)+1), b.Text))
		case kind == item.Tables && b.Kind == item.Table:
			head, _, _ := strings.Cut(b.Text, "\n")
			var cells []string
			for _, c := range strings.Split(head, "\t") {
				if c = strings.TrimSpace(c); c != "" {
					cells = append(cells, c)
				}
			}
			out = append(out, entry(fmt.Sprintf("%s %d", table, len(out)+1), strings.Join(cells, ", ")))
		}
	}
	return out
}

func entry(label, text string) string {
	if text = strings.TrimSpace(text); text != "" {
		return label + ": " + text
	}
	return label
}

// TaskListKey is what a task list block lists its tasks by: its label,
// or its query (ADR-0151), told apart, as Page.Tasks keys them.
func TaskListKey(b item.Block) string {
	if b.Query != "" {
		return "?" + b.Query
	}
	return b.Text
}

// TaskListTitle is the line a task list starts with in a document: its
// label as a label is written, or its query.
func TaskListTitle(b item.Block) string {
	if b.Query != "" {
		return b.Query
	}
	return "# " + b.Text
}

// Page is an item as exported.
type Page struct {
	ID    item.ID
	Key   string
	Title string
	// Facts are label and value pairs shown under the title: the key, the
	// type, the state and the properties.
	Facts [][2]string
	Body  []item.Block
	// Images are the item's pictures by attachment ID; a picture block
	// whose file is missing or in a format the target cannot show keeps
	// only its caption.
	Images map[item.ID]Image
	// Children are, by ChildListKey, the child pages a list of child
	// pages shows, each with its own (ADR-0239, ADR-0240).
	Children map[string][]Child
	// Tasks are, by TaskListKey, the tasks a task list shows: key, title
	// and state, as a reader read them when the document was made
	// (ADR-0114, ADR-0151).
	Tasks map[string][]string
	// Depth is the page's level below the root.
	Depth int
	// Numbered numbers the body's headings, in the text and in its tables
	// of contents (ADR-0241).
	Numbered bool
}

// heading is an entry of a table of contents.
type heading struct {
	Level int // 1 to 3
	Text  string
	Num   string // its number, or none
}

// tocEntries are the entries of a table of contents of page p: the
// headings with text of its body as a reader reads it, the text of the
// embeds of their text alone woven in (ADR-0237), down to the block's
// level, numbered when the page is (ADR-0241).
func tocEntries(d Document, p Page, toc item.Block) []heading {
	blocks := woven(d, p)
	var nums []string
	if p.Numbered {
		nums = item.HeadingNumbers(item.Doc{Blocks: blocks, Numbered: true})
	}
	var out []heading
	for i, b := range blocks {
		if b.Kind != item.Heading || strings.TrimSpace(b.Text) == "" || (toc.Level != 0 && max(b.Level, 1) > toc.Level) {
			continue
		}
		e := heading{Level: min(max(b.Level, 1), 3), Text: b.Text}
		if nums != nil {
			e.Num = nums[i]
		}
		out = append(out, e)
	}
	return out
}

// numberer hands out the numbers of a numbered page's headings in the
// order they are written (ADR-0241). A page written as
// a page of its own, or embedded whole, has numbers of its own; the text
// of an embed of its text alone is woven into the page around it, as a
// reader reads it (ADR-0237), and takes that page's next numbers, so the
// text and its table of contents agree.
type numberer struct {
	cur     *headingNumbers
	weaving bool // the next page is woven into the current one
}

type headingNumbers struct {
	nums []string
	at   int
}

// open starts the numbers of page p, unless p is woven into the page
// around it; the returned function ends them.
func (n *numberer) open(d Document, p Page) func() {
	if n.weaving {
		n.weaving = false
		return func() {}
	}
	prev := n.cur
	n.cur = nil
	if p.Numbered {
		n.cur = &headingNumbers{}
		for _, num := range item.HeadingNumbers(item.Doc{Blocks: woven(d, p), Numbered: true}) {
			if num != "" {
				n.cur.nums = append(n.cur.nums, num)
			}
		}
	}
	return func() { n.cur = prev }
}

// take is the number of block b when it is a numbered heading, or none.
func (n *numberer) take(b item.Block) string {
	c := n.cur
	if c == nil || b.Kind != item.Heading || strings.TrimSpace(b.Text) == "" || c.at >= len(c.nums) {
		return ""
	}
	c.at++
	return c.nums[c.at-1]
}

// withNumber puts a heading's number before its text.
func withNumber(num, text string) string {
	if num == "" {
		return text
	}
	return num + " " + text
}

// Image is a picture file.
type Image struct {
	Name, Type string
	Data       []byte
}

// maxEmbedDepth bounds how deep embedded items are written inside each
// other; deeper ones, and an item inside itself, show by key and title.
const maxEmbedDepth = 3

// textAlone reports whether an embed shows its item's text alone, without
// its name and facts (ADR-0237).
func textAlone(embed item.Block) bool { return embed.View == item.ViewText }

// woven returns the body of page p as a reader reads it: the blocks of
// every embed of its text alone stand in its place, as if written there,
// so a table of contents and the lists of figures and tables count them
// as the page's own. An item the reader may not read, one already open
// around the place and one embedded too deep stay embeds, as the text
// shows them (ADR-0237).
func woven(d Document, p Page) []item.Block {
	var out []item.Block
	var walk func(body []item.Block, path map[item.ID]bool, depth int)
	walk = func(body []item.Block, path map[item.ID]bool, depth int) {
		for _, b := range body {
			e, ok := d.Embeds[b.Ref]
			if b.Kind != item.Embed || !textAlone(b) || !ok || path[b.Ref] || depth >= maxEmbedDepth {
				out = append(out, b)
				continue
			}
			path[b.Ref] = true
			walk(e.Body, path, depth+1)
			delete(path, b.Ref)
		}
	}
	walk(p.Body, map[item.ID]bool{p.ID: true}, 0)
	return out
}

// name names an item: key and title.
func (p Page) name() string { return strings.TrimSpace(p.Key + " " + p.Title) }

// textWidth is the width of the text column of an A4 page with margins of
// 2.5 cm, in EMU (English Metric Units, 914400 to the inch).
const textWidth = 5760000

// emuPerPixel converts pixels at 96 dpi.
const emuPerPixel = 9525

// panelShades are the background colours of the panel tones.
var panelShades = map[string]string{"info": "E8F0FE", "note": "F3EEFC", "warning": "FFF6E0", "tip": "E9F6EC", "error": "FDECEA"}

// DOCX writes the document as an Office Open XML word-processing file.
func DOCX(w io.Writer, d Document) error {
	if d.Template != nil {
		return docxFromTemplate(w, d)
	}
	b := newBuilder(d)
	body := b.body()
	z := zip.NewWriter(w)
	files := []struct{ name, data string }{
		{"[Content_Types].xml", contentTypes},
		{"_rels/.rels", rootRels},
		{"docProps/core.xml", fmt.Sprintf(coreProps, esc(b.title()))},
		{"word/document.xml", documentHead + body + sectPr + "</w:body></w:document>"},
		{"word/styles.xml", styles},
		{"word/numbering.xml", b.numbering()},
		{"word/_rels/document.xml.rels", b.rels()},
	}
	for _, f := range files {
		fw, err := z.Create(f.name)
		if err != nil {
			return err
		}
		if _, err := io.WriteString(fw, f.data); err != nil {
			return err
		}
	}
	for _, m := range b.media {
		fw, err := z.Create("word/media/" + m.file)
		if err != nil {
			return err
		}
		if _, err := fw.Write(m.data); err != nil {
			return err
		}
	}
	return z.Close()
}

type media struct {
	id, file string
	data     []byte
}

type docxBuilder struct {
	numberer
	d       Document
	links   []string // targets of hyperlinks; rId is rel, "L" and the index
	media   []media
	ordered int // ordered lists so far; each gets its own numbering
	// orderedLevels is the level each ordered list stands on, in the
	// order of their numberings (ADR-draft-list-items-are-indented).
	orderedLevels []int
	shapes        int
	// rel starts the IDs of relationships, mediaPrefix the names of
	// pictures; numBase is the bullet list's numbering, the ordered lists'
	// follow it, and absBase the first abstract numbering; width is the
	// text column in EMU. A template sets them so nothing collides with
	// its own (ADR-0167).
	rel, mediaPrefix string
	numBase, absBase int
	width            int64
	// tpl is the template written into; style maps the export's style IDs
	// to its, adding what it lacks to added.
	tpl    *wordtemplate.Template
	styleN map[string]string
	added  []string
	lists  bool
}

func newBuilder(d Document) *docxBuilder {
	return &docxBuilder{d: d, rel: "r", numBase: 1, width: textWidth}
}

// s is the ID of one of the export's styles in the document written.
func (b *docxBuilder) s(id string) string {
	if b.tpl == nil {
		return id
	}
	if got, ok := b.styleN[id]; ok {
		return got
	}
	def := styleDefs[id]
	got := b.tpl.StyleID(def.typ, def.name)
	if got == "" {
		got = id
		for b.tpl.StyleIDTaken(got) {
			got = "Orbithek" + got
		}
		x := strings.Replace(def.xml, `w:styleId="`+id+`"`, `w:styleId="`+got+`"`, 1)
		normal := b.tpl.DefaultParagraphStyle()
		x = strings.ReplaceAll(x, `<w:basedOn w:val="Normal"/>`, `<w:basedOn w:val="`+normal+`"/>`)
		x = strings.ReplaceAll(x, `<w:next w:val="Normal"/>`, `<w:next w:val="`+normal+`"/>`)
		b.added = append(b.added, x)
	}
	b.styleN[id] = got
	return got
}

// pStyle is a paragraph's style property.
func (b *docxBuilder) pStyle(id string) string { return `<w:pStyle w:val="` + b.s(id) + `"/>` }

// bulletNum is the bullet list's numbering; an ordered list's is listNum.
func (b *docxBuilder) bulletNum() string { return b.bulletLevel(0) }

// bulletLevel is the bullet list's numbering at a level below its first,
// 0 to bulletLevels-1, deeper levels at the deepest: a nested list of
// child pages stands on the list's own levels, so a template's numbering
// and list styles apply to each (ADR-0239).
func (b *docxBuilder) bulletLevel(level int) string {
	b.lists = true
	return fmt.Sprintf(`<w:numPr><w:ilvl w:val="%d"/><w:numId w:val="%d"/></w:numPr>`, min(level, bulletLevels-1), b.numBase)
}

// bulletLevels is the number of levels a Word numbering defines; Word
// knows nine.
const bulletLevels = 9

func (b *docxBuilder) body() string {
	var out strings.Builder
	if len(b.d.Pages) == 0 {
		return ""
	}
	root := b.d.Pages[0]
	// A template with a control for the title shows it there.
	if b.tpl == nil || !b.tpl.HasControl("title") {
		out.WriteString(para(b.s("Title"), "", runs(b, root.Title, nil)))
	}
	if b.d.Contents != "" && len(b.d.Pages) > 1 {
		out.WriteString(para(b.s("TOCHeading"), "", run(b.d.Contents, "")))
		for _, p := range b.d.Pages[1:] {
			out.WriteString(paraPr(fmt.Sprintf(`<w:ind w:left="%d"/>`, (p.Depth-1)*360), run(p.Title, "")))
		}
	}
	for i, p := range b.d.Pages {
		if i > 0 {
			// A chapter starts on a new page; a section below it does not.
			pPr := b.pStyle(fmt.Sprintf("Heading%d", min(p.Depth, 6)))
			if p.Depth == 1 {
				pPr += `<w:pageBreakBefore/>`
			}
			out.WriteString(paraPr(pPr, runs(b, p.Title, nil)))
		}
		b.page(&out, p, p.Depth, map[item.ID]bool{p.ID: true}, 0)
	}
	return out.String()
}

// page writes an item's facts and body; base is the heading level of its
// title, so its own headings come below it.
func (b *docxBuilder) page(out *strings.Builder, p Page, base int, path map[item.ID]bool, embedDepth int) {
	// Under a template its controls show the facts (ADR-0167).
	if len(p.Facts) > 0 && b.tpl == nil {
		var rows [][]string
		for _, f := range p.Facts {
			rows = append(rows, []string{f[0], f[1]})
		}
		out.WriteString(b.table(rows, false))
		out.WriteString(para("", "", ""))
	}
	listNum := 0
	// seq is the numbering of the numbered list running on each level: a
	// numbered item goes on counting with the one before it on its level
	// while only deeper items stand between them
	// (ADR-draft-list-items-are-indented).
	var seq [item.MaxListIndent + 1]int
	defer b.open(b.d, p)()
	for _, bl := range p.Body {
		switch bl.Kind {
		case item.BulletItem, item.OrderedItem, item.TaskItem:
			level := min(max(bl.Indent, 0), item.MaxListIndent)
			for l := level + 1; l < len(seq); l++ {
				seq[l] = 0
			}
			if bl.Kind != item.OrderedItem {
				seq[level] = 0
				break
			}
			if seq[level] == 0 {
				b.ordered++
				b.orderedLevels = append(b.orderedLevels, level)
				seq[level] = b.numBase + b.ordered
			}
			listNum = seq[level]
		default:
			seq = [item.MaxListIndent + 1]int{}
		}
		if bl.Kind == item.Embed {
			b.embed(out, bl, base, path, embedDepth)
			continue
		}
		out.WriteString(b.block(bl, p, base, listNum, b.take(bl)))
	}
}

// embed writes an embedded item where it is embedded: its name, facts and
// body, or its name alone when it is too deep or already open around it.
// An embed of its text alone writes the body only, as part of the text
// around it, and its name only where the body cannot be written.
func (b *docxBuilder) embed(out *strings.Builder, bl item.Block, base int, path map[item.ID]bool, embedDepth int) {
	id := bl.Ref
	e, ok := b.d.Embeds[id]
	if !ok {
		out.WriteString(para(b.s("EmbedTitle"), "", run("↳ "+b.d.Restricted, "")))
		return
	}
	open := !path[id] && embedDepth < maxEmbedDepth
	if textAlone(bl) && open {
		e.Facts = nil
		path[id] = true
		b.weaving = true
		b.page(out, e, base, path, embedDepth+1)
		delete(path, id)
		return
	}
	out.WriteString(para(b.s("EmbedTitle"), "", run("↳ "+e.name(), "")))
	if !open {
		return
	}
	path[id] = true
	b.page(out, e, base+1, path, embedDepth+1)
	delete(path, id)
	out.WriteString(paraPr(`<w:pBdr><w:bottom w:val="dotted" w:sz="4" w:space="1" w:color="BFBFBF"/></w:pBdr>`, ""))
}

func (b *docxBuilder) block(bl item.Block, p Page, base, listNum int, num string) string {
	jc := ""
	switch bl.Align {
	case "center", "right":
		jc = bl.Align
	case "justify":
		jc = "both"
	}
	text := runs(b, bl.Text, bl.Marks)
	switch bl.Kind {
	case item.Heading:
		level := min(base+min(max(bl.Level, 1), 3), 6)
		if num != "" {
			// The number is text of the heading, as Word's own table of
			// contents then lists it.
			text = run(num+" ", "") + text
		}
		return paraPr(b.pStyle(fmt.Sprintf("Heading%d", level))+align(jc), text)
	case item.BulletItem:
		return paraPr(b.pStyle("ListParagraph")+b.bulletLevel(bl.Indent), text)
	case item.OrderedItem:
		b.lists = true
		return paraPr(b.pStyle("ListParagraph")+fmt.Sprintf(`<w:numPr><w:ilvl w:val="%d"/><w:numId w:val="%d"/></w:numPr>`, min(max(bl.Indent, 0), bulletLevels-1), listNum), text)
	case item.TaskItem:
		box := "☐ "
		if bl.Checked {
			box = "☑ "
		}
		if bl.Indent > 0 {
			// A task below the first level stands in by half an inch a level, as a list item does.
			return paraPr(b.pStyle("ListParagraph")+fmt.Sprintf(`<w:ind w:left="%d"/>`, 720*(min(bl.Indent, item.MaxListIndent)+1)), run(box, "")+text)
		}
		return para(b.s("ListParagraph"), "", run(box, "")+text)
	case item.Quote:
		return paraPr(b.pStyle("Quote")+align(jc), text)
	case item.CodeBlock:
		return para(b.s("Code"), "", run(bl.Text, ""))
	case item.Panel:
		shade := panelShades[bl.Tone]
		if shade == "" {
			shade = panelShades["info"]
		}
		return paraPr(b.pStyle("Panel")+`<w:shd w:val="clear" w:color="auto" w:fill="`+shade+`"/>`+align(jc), text)
	case item.Table:
		return b.styledTable(bl)
	case item.Divider:
		return paraPr(`<w:pBdr><w:bottom w:val="single" w:sz="6" w:space="1" w:color="BFBFBF"/></w:pBdr>`, "")
	case item.Image:
		return b.picture(bl, p.Images)
	case item.Video:
		// A document does not play a video; it names it (ADR-0097).
		out := para("", "", run("[Video: "+p.Images[bl.Ref].Name+"]", ""))
		if strings.TrimSpace(bl.Text) != "" {
			out += para(b.s("Caption"), "", run(bl.Text, ""))
		}
		return out
	case item.Audio:
		// Nor does it play a sound (ADR-0224).
		out := para("", "", run("[Audio: "+p.Images[bl.Ref].Name+"]", ""))
		if strings.TrimSpace(bl.Text) != "" {
			out += para(b.s("Caption"), "", run(bl.Text, ""))
		}
		return out
	case item.BPMN, item.Process, item.Form, item.Decision, item.Architecture, item.StartForm, item.ItemsView, item.StarmapBlock, item.Slides, item.SearchBlock:
		// A document does not draw a diagram, a form, a decision or a
		// sketch; it names the file, the process, the form, the decision,
		// the sketch or the start form (ADR-0129, ADR-0144, ADR-0146,
		// ADR-0148).
		out := para("", "", run("["+diagramName(bl, p.Images)+"]", ""))
		if strings.TrimSpace(bl.Text) != "" && !namedByCaption(bl) {
			out += para(b.s("Caption"), "", run(bl.Text, ""))
		}
		return out
	case item.Figures, item.Tables:
		var out strings.Builder
		for _, e := range listing(b.d, woven(b.d, p), bl.Kind) {
			out.WriteString(para("", "", run(e, "")))
		}
		return out.String()
	case item.TOC:
		if b.tpl != nil {
			return b.tocField(bl, tocEntries(b.d, p, bl))
		}
		var out strings.Builder
		for _, h := range tocEntries(b.d, p, bl) {
			out.WriteString(paraPr(fmt.Sprintf(`<w:ind w:left="%d"/>`, (h.Level-1)*360), run(withNumber(h.Num, h.Text), "")))
		}
		return out.String()
	case item.TaskList:
		out := strings.Builder{}
		out.WriteString(para("", "", run(TaskListTitle(bl), "")))
		for _, c := range p.Tasks[TaskListKey(bl)] {
			out.WriteString(paraPr(b.pStyle("ListParagraph")+b.bulletNum(), run(c, "")))
		}
		return out.String()
	case item.Children:
		var out strings.Builder
		for _, c := range b.d.childLines(p.Children[ChildListKey(bl)]) {
			// A deeper page stands on the next level of the list.
			out.WriteString(paraPr(b.pStyle("ListParagraph")+b.bulletLevel(c.Level), run(c.Title, "")))
		}
		return out.String()
	default: // paragraph, and content an import could not convert
		return paraPr(align(jc), text)
	}
}

// picture places an image of the item, sized as in the page.
func (b *docxBuilder) picture(bl item.Block, images map[item.ID]Image) string {
	caption := ""
	if strings.TrimSpace(bl.Text) != "" {
		caption = para(b.s("Caption"), "", run(bl.Text, ""))
	}
	img, ok := images[bl.Ref]
	if !ok {
		return caption
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(img.Data))
	if err != nil || cfg.Width == 0 || cfg.Height == 0 {
		return para("", "", run("["+img.Name+"]", "")) + caption
	}
	ext := map[string]string{"png": "png", "jpeg": "jpeg", "gif": "gif"}[format]
	cx := int64(cfg.Width) * emuPerPixel
	if bl.Width > 0 {
		cx = b.width * int64(bl.Width) / 100
	}
	cx = min(cx, b.width)
	cy := cx * int64(cfg.Height) / int64(cfg.Width)
	b.shapes++
	id := fmt.Sprintf("%sI%d", b.rel, b.shapes)
	b.media = append(b.media, media{id: id, file: fmt.Sprintf("%simage%d.%s", b.mediaPrefix, b.shapes, ext), data: img.Data})
	jc := `<w:jc w:val="center"/>`
	switch bl.Align {
	case "left", "right":
		jc = `<w:jc w:val="` + bl.Align + `"/>`
	}
	drawing := fmt.Sprintf(`<w:r><w:drawing><wp:inline distT="0" distB="0" distL="0" distR="0"><wp:extent cx="%d" cy="%d"/>`+
		`<wp:docPr id="%d" name="Picture %d" descr="%s"/><a:graphic xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main">`+
		`<a:graphicData uri="http://schemas.openxmlformats.org/drawingml/2006/picture"><pic:pic xmlns:pic="http://schemas.openxmlformats.org/drawingml/2006/picture">`+
		`<pic:nvPicPr><pic:cNvPr id="%d" name="%s"/><pic:cNvPicPr/></pic:nvPicPr><pic:blipFill><a:blip r:embed="%s"/><a:stretch><a:fillRect/></a:stretch></pic:blipFill>`+
		`<pic:spPr><a:xfrm><a:off x="0" y="0"/><a:ext cx="%d" cy="%d"/></a:xfrm><a:prstGeom prst="rect"><a:avLst/></a:prstGeom></pic:spPr></pic:pic></a:graphicData></a:graphic></wp:inline></w:drawing></w:r>`,
		cx, cy, b.shapes, b.shapes, esc(bl.Text), b.shapes, esc(img.Name), id, cx, cy)
	return paraPr(jc, drawing) + caption
}

// segment is a stretch of text with one set of marks.
type segment struct {
	text                                          string
	bold, italic, under, strike, code, high, link bool
	href                                          string
	// color is a tone of item.TableTones, size one of item.TextSizes
	// (ADR-0238).
	color, size string
}

// segments cuts a text at its marks' boundaries, counted in code points.
func segments(text string, marks []item.Mark) []segment {
	if text == "" {
		return nil
	}
	n := utf8.RuneCountInString(text)
	cuts := []int{0, n}
	for _, m := range marks {
		cuts = append(cuts, min(max(m.Start, 0), n), min(max(m.End, 0), n))
	}
	slices.Sort(cuts)
	cuts = slices.Compact(cuts)
	chars := []rune(text)
	var out []segment
	for i := 0; i+1 < len(cuts); i++ {
		from, to := cuts[i], cuts[i+1]
		if from >= to {
			continue
		}
		sg := segment{text: string(chars[from:to])}
		for _, m := range marks {
			if m.Start > from || m.End < to {
				continue
			}
			switch m.Type {
			case item.MarkBold:
				sg.bold = true
			case item.MarkItalic:
				sg.italic = true
			case item.MarkUnderline:
				sg.under = true
			case item.MarkStrike:
				sg.strike = true
			case item.MarkCode:
				sg.code = true
			case item.MarkHighlight:
				sg.high = true
			case item.MarkLink:
				sg.link, sg.href = safeLink(m.Href), m.Href
			case item.MarkColor:
				if _, ok := tableTones[m.Value]; ok {
					sg.color = m.Value
				}
			case item.MarkSize:
				if _, ok := textSizes[m.Value]; ok {
					sg.size = m.Value
				}
			}
		}
		out = append(out, sg)
	}
	return out
}

// runs writes a text with its marks as runs of equal formatting.
func runs(b *docxBuilder, text string, marks []item.Mark) string {
	var out strings.Builder
	for _, sg := range segments(text, marks) {
		var props string
		// The order of the run properties is the schema's.
		if sg.link {
			props += `<w:rStyle w:val="` + b.s("Hyperlink") + `"/>`
		} else if sg.code {
			props += `<w:rStyle w:val="` + b.s("CodeChar") + `"/>`
		}
		if sg.bold {
			props += "<w:b/>"
		}
		if sg.italic {
			props += "<w:i/>"
		}
		if sg.strike {
			props += "<w:strike/>"
		}
		if sg.color != "" {
			props += `<w:color w:val="` + tableTones[sg.color].strong + `"/>`
		}
		if pt := textSizes[sg.size]; pt > 0 {
			props += fmt.Sprintf(`<w:sz w:val="%d"/><w:szCs w:val="%d"/>`, pt*2, pt*2)
		}
		if sg.high {
			props += `<w:highlight w:val="yellow"/>`
		}
		if sg.under {
			props += `<w:u w:val="single"/>`
		}
		r := run(sg.text, props)
		if sg.link {
			b.links = append(b.links, sg.href)
			r = fmt.Sprintf(`<w:hyperlink r:id="%sL%d">%s</w:hyperlink>`, b.rel, len(b.links), r)
		}
		out.WriteString(r)
	}
	return out.String()
}

// safeLink admits the link targets a page admits (ADR-0014).
func safeLink(href string) bool {
	h := strings.ToLower(href)
	return strings.HasPrefix(h, "https://") || strings.HasPrefix(h, "http://") || strings.HasPrefix(h, "mailto:")
}

// run is one run of text; line breaks become breaks.
func run(text, props string) string {
	var out strings.Builder
	out.WriteString("<w:r>")
	if props != "" {
		out.WriteString("<w:rPr>" + props + "</w:rPr>")
	}
	for i, line := range strings.Split(text, "\n") {
		if i > 0 {
			out.WriteString("<w:br/>")
		}
		out.WriteString(`<w:t xml:space="preserve">` + esc(line) + "</w:t>")
	}
	out.WriteString("</w:r>")
	return out.String()
}

func para(style, props, content string) string {
	if style != "" {
		props = `<w:pStyle w:val="` + style + `"/>` + props
	}
	return paraPr(props, content)
}

func paraPr(props, content string) string {
	if props != "" {
		props = "<w:pPr>" + props + "</w:pPr>"
	}
	return "<w:p>" + props + content + "</w:p>"
}

func align(jc string) string {
	if jc == "" {
		return ""
	}
	return `<w:jc w:val="` + jc + `"/>`
}

// table writes rows as a table with borders; the first row is a header
// when header is set.
func (b *docxBuilder) table(rows [][]string, header bool) string {
	if len(rows) == 0 {
		return ""
	}
	cols := 0
	for _, r := range rows {
		cols = max(cols, len(r))
	}
	var out strings.Builder
	out.WriteString(`<w:tbl><w:tblPr><w:tblStyle w:val="` + b.s("TableGrid") + `"/><w:tblW w:w="5000" w:type="pct"/></w:tblPr><w:tblGrid>`)
	for range cols {
		fmt.Fprintf(&out, `<w:gridCol w:w="%d"/>`, int(b.width/635)/cols)
	}
	out.WriteString("</w:tblGrid>")
	for i, r := range rows {
		head := header && i == 0
		out.WriteString("<w:tr>")
		if head {
			out.WriteString(`<w:trPr><w:tblHeader/></w:trPr>`)
		}
		for c := range cols {
			cell := ""
			if c < len(r) {
				cell = r[c]
			}
			props := ""
			cellPr := ""
			if head {
				props = "<w:b/>"
				cellPr = `<w:tcPr><w:shd w:val="clear" w:color="auto" w:fill="F2F2F2"/></w:tcPr>`
			}
			out.WriteString("<w:tc>" + cellPr + paraPr("", run(cell, props)) + "</w:tc>")
		}
		out.WriteString("</w:tr>")
	}
	out.WriteString("</w:tbl>")
	return out.String()
}

// twipsPerPixel converts CSS pixels, 96 to the inch, to twentieths of a
// point.
const twipsPerPixel = 15

// styledTable writes a table block with its formatted cells, its column
// widths, its rows' least heights and its coloured cells; the first row
// is the header (ADR-0042, ADR-0214).
func (b *docxBuilder) styledTable(bl item.Block) string {
	rows := styledRows(bl)
	if len(rows) == 0 {
		return ""
	}
	cols := len(rows[0])
	page := int(b.width / 635)
	widths := make([]int, cols)
	fixed, free := 0, 0
	for i := range widths {
		if w := sizeAt(bl.Widths, i); w > 0 {
			widths[i] = w * twipsPerPixel
			fixed += widths[i]
		} else {
			free++
		}
	}
	for i := range widths {
		if widths[i] == 0 {
			widths[i] = max((page-fixed)/free, 720)
		}
	}
	var out strings.Builder
	out.WriteString(`<w:tbl><w:tblPr><w:tblStyle w:val="` + b.s("TableGrid") + `"/>`)
	if bl.Widths != nil {
		total := 0
		for _, w := range widths {
			total += w
		}
		fmt.Fprintf(&out, `<w:tblW w:w="%d" w:type="dxa"/><w:tblLayout w:type="fixed"/>`, total)
	} else {
		out.WriteString(`<w:tblW w:w="5000" w:type="pct"/>`)
	}
	out.WriteString(`</w:tblPr><w:tblGrid>`)
	for _, w := range widths {
		fmt.Fprintf(&out, `<w:gridCol w:w="%d"/>`, w)
	}
	out.WriteString("</w:tblGrid>")
	for i, r := range rows {
		head := i == 0
		out.WriteString("<w:tr>")
		var trPr string
		if ht := sizeAt(bl.Heights, i); ht > 0 {
			trPr += fmt.Sprintf(`<w:trHeight w:val="%d" w:hRule="atLeast"/>`, ht*twipsPerPixel)
		}
		if head {
			trPr += `<w:tblHeader/>`
		}
		if trPr != "" {
			out.WriteString("<w:trPr>" + trPr + "</w:trPr>")
		}
		for j, c := range r {
			// The order of the cell properties is the schema's.
			tcPr := ""
			if bl.Widths != nil {
				tcPr += fmt.Sprintf(`<w:tcW w:w="%d" w:type="dxa"/>`, widths[j])
			}
			if t, ok := tableTones[c.Border]; ok {
				tcPr += "<w:tcBorders>"
				for _, side := range []string{"top", "left", "bottom", "right"} {
					tcPr += `<w:` + side + ` w:val="single" w:sz="12" w:space="0" w:color="` + t.strong + `"/>`
				}
				tcPr += "</w:tcBorders>"
			}
			if t, ok := tableTones[c.Fill]; ok {
				tcPr += `<w:shd w:val="clear" w:color="auto" w:fill="` + t.soft + `"/>`
			} else if head {
				tcPr += `<w:shd w:val="clear" w:color="auto" w:fill="F2F2F2"/>`
			}
			if tcPr != "" {
				tcPr = "<w:tcPr>" + tcPr + "</w:tcPr>"
			}
			marks := c.Marks
			if head {
				marks = append(slices.Clone(marks), item.Mark{Type: item.MarkBold, Start: 0, End: utf8.RuneCountInString(c.Text)})
			}
			out.WriteString("<w:tc>" + tcPr + paraPr("", runs(b, c.Text, marks)) + "</w:tc>")
		}
		out.WriteString("</w:tr>")
	}
	out.WriteString("</w:tbl>")
	return out.String()
}

func (b *docxBuilder) title() string {
	if len(b.d.Pages) == 0 {
		return ""
	}
	return b.d.Pages[0].Title
}

func (b *docxBuilder) rels() string {
	var out strings.Builder
	out.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
		`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
		`<Relationship Id="rS" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/styles" Target="styles.xml"/>` +
		`<Relationship Id="rN" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/numbering" Target="numbering.xml"/>`)
	for i, l := range b.links {
		fmt.Fprintf(&out, `<Relationship Id="rL%d" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/hyperlink" Target="%s" TargetMode="External"/>`, i+1, esc(l))
	}
	for _, m := range b.media {
		fmt.Fprintf(&out, `<Relationship Id="%s" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/image" Target="media/%s"/>`, m.id, m.file)
	}
	out.WriteString("</Relationships>")
	return out.String()
}

// numbering defines the bullet list (numBase) and one decimal list per
// ordered list of the page (numBase+1 and on), each starting at 1.
func (b *docxBuilder) numbering() string {
	abs, nums := b.numberingDefs()
	return `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
		`<w:numbering xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main">` +
		strings.Join(abs, "") + strings.Join(nums, "") + "</w:numbering>"
}

// bulletAbstract is the bullet list's abstract numbering: a level for
// each depth of a nested list, each further in by half an inch, with a
// round, a hollow and a square bullet in turn (ADR-0239).
func bulletAbstract(id int) string {
	var lvls strings.Builder
	for l := range bulletLevels {
		fmt.Fprintf(&lvls, `<w:lvl w:ilvl="%d"><w:start w:val="1"/><w:numFmt w:val="bullet"/><w:lvlText w:val="%s"/><w:lvlJc w:val="left"/><w:pPr><w:ind w:left="%d" w:hanging="360"/></w:pPr></w:lvl>`,
			l, []string{"•", "◦", "▪"}[l%3], 720*(l+1))
	}
	return fmt.Sprintf(`<w:abstractNum w:abstractNumId="%d"><w:multiLevelType w:val="hybridMultilevel"/>%s</w:abstractNum>`, id, lvls.String())
}

// orderedAbstract is the numbered list's abstract numbering: a level for
// each depth, each further in by half an inch and counting on its own
// (ADR-draft-list-items-are-indented). The first level is as a list of
// one level was before.
func orderedAbstract(id int) string {
	var lvls strings.Builder
	for l := range bulletLevels {
		fmt.Fprintf(&lvls, `<w:lvl w:ilvl="%d"><w:start w:val="1"/><w:numFmt w:val="decimal"/><w:lvlText w:val="%%%d."/><w:lvlJc w:val="left"/><w:pPr><w:ind w:left="%d" w:hanging="360"/></w:pPr></w:lvl>`,
			l, l+1, 720*(l+1))
	}
	return fmt.Sprintf(`<w:abstractNum w:abstractNumId="%d"><w:multiLevelType w:val="multilevel"/>%s</w:abstractNum>`, id, lvls.String())
}

// numberingDefs are the abstract numberings and the numberings of the
// document's lists.
func (b *docxBuilder) numberingDefs() (abs, nums []string) {
	abs = []string{
		bulletAbstract(b.absBase),
		orderedAbstract(b.absBase + 1),
	}
	nums = []string{fmt.Sprintf(`<w:num w:numId="%d"><w:abstractNumId w:val="%d"/></w:num>`, b.numBase, b.absBase)}
	for i := 1; i <= b.ordered; i++ {
		level := 0
		if i-1 < len(b.orderedLevels) {
			level = b.orderedLevels[i-1]
		}
		nums = append(nums, fmt.Sprintf(`<w:num w:numId="%d"><w:abstractNumId w:val="%d"/><w:lvlOverride w:ilvl="%d"><w:startOverride w:val="1"/></w:lvlOverride></w:num>`, b.numBase+i, b.absBase+1, level))
	}
	return abs, nums
}

// esc escapes text for XML and drops the characters XML cannot hold.
func esc(s string) string {
	var out strings.Builder
	for _, r := range s {
		switch {
		case r == '&':
			out.WriteString("&amp;")
		case r == '<':
			out.WriteString("&lt;")
		case r == '>':
			out.WriteString("&gt;")
		case r == '"':
			out.WriteString("&quot;")
		case r == '\t' || r == '\n' || r == '\r' || (r >= 0x20 && r <= 0xD7FF) || (r >= 0xE000 && r <= 0xFFFD) || r >= 0x10000:
			out.WriteRune(r)
		}
	}
	return out.String()
}

const contentTypes = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
	`<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">` +
	`<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>` +
	`<Default Extension="xml" ContentType="application/xml"/>` +
	`<Default Extension="png" ContentType="image/png"/><Default Extension="jpeg" ContentType="image/jpeg"/><Default Extension="gif" ContentType="image/gif"/>` +
	`<Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/>` +
	`<Override PartName="/word/styles.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.styles+xml"/>` +
	`<Override PartName="/word/numbering.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.numbering+xml"/>` +
	`<Override PartName="/docProps/core.xml" ContentType="application/vnd.openxmlformats-package.core-properties+xml"/>` +
	`</Types>`

const rootRels = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
	`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
	`<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="word/document.xml"/>` +
	`<Relationship Id="rId2" Type="http://schemas.openxmlformats.org/package/2006/relationships/metadata/core-properties" Target="docProps/core.xml"/>` +
	`</Relationships>`

const coreProps = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
	`<cp:coreProperties xmlns:cp="http://schemas.openxmlformats.org/package/2006/metadata/core-properties" xmlns:dc="http://purl.org/dc/elements/1.1/">` +
	`<dc:title>%s</dc:title><dc:creator>Orbithek</dc:creator></cp:coreProperties>`

const documentHead = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
	`<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main" ` +
	`xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships" ` +
	`xmlns:wp="http://schemas.openxmlformats.org/drawingml/2006/wordprocessingDrawing"><w:body>`

// sectPr is an A4 page with margins of 2.5 cm.
const sectPr = `<w:sectPr><w:pgSz w:w="11906" w:h="16838"/><w:pgMar w:top="1417" w:right="1417" w:bottom="1134" w:left="1417" w:header="708" w:footer="708" w:gutter="0"/></w:sectPr>`

const styles = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
	`<w:styles xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main">` +
	`<w:docDefaults><w:rPrDefault><w:rPr><w:rFonts w:ascii="Calibri" w:hAnsi="Calibri" w:eastAsia="Calibri" w:cs="Calibri"/><w:sz w:val="22"/><w:szCs w:val="22"/><w:lang w:val="de-CH"/></w:rPr></w:rPrDefault>` +
	`<w:pPrDefault><w:pPr><w:spacing w:after="120" w:line="276" w:lineRule="auto"/></w:pPr></w:pPrDefault></w:docDefaults>` +
	`<w:style w:type="paragraph" w:default="1" w:styleId="Normal"><w:name w:val="Normal"/><w:qFormat/></w:style>` +
	`<w:style w:type="paragraph" w:styleId="Title"><w:name w:val="Title"/><w:basedOn w:val="Normal"/><w:next w:val="Normal"/><w:qFormat/><w:pPr><w:spacing w:after="240"/></w:pPr><w:rPr><w:b/><w:sz w:val="40"/><w:szCs w:val="40"/></w:rPr></w:style>` +
	`<w:style w:type="paragraph" w:styleId="Heading1"><w:name w:val="heading 1"/><w:basedOn w:val="Normal"/><w:next w:val="Normal"/><w:qFormat/><w:pPr><w:keepNext/><w:spacing w:before="360" w:after="120"/><w:outlineLvl w:val="0"/></w:pPr><w:rPr><w:b/><w:sz w:val="32"/><w:szCs w:val="32"/></w:rPr></w:style>` +
	`<w:style w:type="paragraph" w:styleId="Heading2"><w:name w:val="heading 2"/><w:basedOn w:val="Normal"/><w:next w:val="Normal"/><w:qFormat/><w:pPr><w:keepNext/><w:spacing w:before="240" w:after="120"/><w:outlineLvl w:val="1"/></w:pPr><w:rPr><w:b/><w:sz w:val="28"/><w:szCs w:val="28"/></w:rPr></w:style>` +
	`<w:style w:type="paragraph" w:styleId="Heading3"><w:name w:val="heading 3"/><w:basedOn w:val="Normal"/><w:next w:val="Normal"/><w:qFormat/><w:pPr><w:keepNext/><w:spacing w:before="200" w:after="80"/><w:outlineLvl w:val="2"/></w:pPr><w:rPr><w:b/><w:sz w:val="24"/><w:szCs w:val="24"/></w:rPr></w:style>` +
	`<w:style w:type="paragraph" w:styleId="Heading4"><w:name w:val="heading 4"/><w:basedOn w:val="Normal"/><w:next w:val="Normal"/><w:qFormat/><w:pPr><w:keepNext/><w:spacing w:before="160" w:after="60"/><w:outlineLvl w:val="3"/></w:pPr><w:rPr><w:b/><w:sz w:val="22"/><w:szCs w:val="22"/></w:rPr></w:style>` +
	`<w:style w:type="paragraph" w:styleId="Heading5"><w:name w:val="heading 5"/><w:basedOn w:val="Normal"/><w:next w:val="Normal"/><w:qFormat/><w:pPr><w:keepNext/><w:spacing w:before="120" w:after="60"/><w:outlineLvl w:val="4"/></w:pPr><w:rPr><w:b/><w:i/><w:sz w:val="22"/><w:szCs w:val="22"/></w:rPr></w:style>` +
	`<w:style w:type="paragraph" w:styleId="Heading6"><w:name w:val="heading 6"/><w:basedOn w:val="Normal"/><w:next w:val="Normal"/><w:qFormat/><w:pPr><w:keepNext/><w:spacing w:before="120" w:after="40"/><w:outlineLvl w:val="5"/></w:pPr><w:rPr><w:i/><w:sz w:val="22"/><w:szCs w:val="22"/></w:rPr></w:style>` +
	`<w:style w:type="paragraph" w:styleId="TOCHeading"><w:name w:val="TOC Heading"/><w:basedOn w:val="Normal"/><w:next w:val="Normal"/><w:pPr><w:spacing w:before="240" w:after="120"/></w:pPr><w:rPr><w:b/><w:sz w:val="26"/><w:szCs w:val="26"/></w:rPr></w:style>` +
	`<w:style w:type="paragraph" w:styleId="EmbedTitle"><w:name w:val="Embedded item"/><w:basedOn w:val="Normal"/><w:pPr><w:keepNext/><w:pBdr><w:top w:val="dotted" w:sz="4" w:space="1" w:color="BFBFBF"/></w:pBdr><w:spacing w:before="160" w:after="80"/></w:pPr><w:rPr><w:b/><w:color w:val="404040"/></w:rPr></w:style>` +
	`<w:style w:type="paragraph" w:styleId="ListParagraph"><w:name w:val="List Paragraph"/><w:basedOn w:val="Normal"/><w:qFormat/><w:pPr><w:spacing w:after="60"/><w:ind w:left="720"/></w:pPr></w:style>` +
	`<w:style w:type="paragraph" w:styleId="Quote"><w:name w:val="Quote"/><w:basedOn w:val="Normal"/><w:qFormat/><w:pPr><w:pBdr><w:left w:val="single" w:sz="18" w:space="8" w:color="BFBFBF"/></w:pBdr><w:ind w:left="360"/></w:pPr><w:rPr><w:i/><w:color w:val="595959"/></w:rPr></w:style>` +
	`<w:style w:type="paragraph" w:styleId="Code"><w:name w:val="Code"/><w:basedOn w:val="Normal"/><w:pPr><w:shd w:val="clear" w:color="auto" w:fill="F4F5F7"/><w:spacing w:after="120" w:line="240" w:lineRule="auto"/></w:pPr><w:rPr><w:rFonts w:ascii="Consolas" w:hAnsi="Consolas" w:cs="Consolas"/><w:sz w:val="19"/><w:szCs w:val="19"/></w:rPr></w:style>` +
	`<w:style w:type="paragraph" w:styleId="Panel"><w:name w:val="Panel"/><w:basedOn w:val="Normal"/><w:pPr><w:pBdr><w:left w:val="single" w:sz="24" w:space="8" w:color="8C8C8C"/></w:pBdr><w:ind w:left="240" w:right="120"/></w:pPr></w:style>` +
	`<w:style w:type="paragraph" w:styleId="Caption"><w:name w:val="caption"/><w:basedOn w:val="Normal"/><w:pPr><w:jc w:val="center"/></w:pPr><w:rPr><w:i/><w:color w:val="595959"/><w:sz w:val="18"/><w:szCs w:val="18"/></w:rPr></w:style>` +
	`<w:style w:type="character" w:styleId="Hyperlink"><w:name w:val="Hyperlink"/><w:rPr><w:color w:val="0563C1"/><w:u w:val="single"/></w:rPr></w:style>` +
	`<w:style w:type="character" w:styleId="CodeChar"><w:name w:val="Code Char"/><w:rPr><w:rFonts w:ascii="Consolas" w:hAnsi="Consolas" w:cs="Consolas"/><w:shd w:val="clear" w:color="auto" w:fill="F4F5F7"/></w:rPr></w:style>` +
	`<w:style w:type="table" w:styleId="TableGrid"><w:name w:val="Table Grid"/><w:tblPr><w:tblBorders>` +
	`<w:top w:val="single" w:sz="4" w:space="0" w:color="BFBFBF"/><w:left w:val="single" w:sz="4" w:space="0" w:color="BFBFBF"/><w:bottom w:val="single" w:sz="4" w:space="0" w:color="BFBFBF"/>` +
	`<w:right w:val="single" w:sz="4" w:space="0" w:color="BFBFBF"/><w:insideH w:val="single" w:sz="4" w:space="0" w:color="BFBFBF"/><w:insideV w:val="single" w:sz="4" w:space="0" w:color="BFBFBF"/>` +
	`</w:tblBorders><w:tblCellMar><w:left w:w="100" w:type="dxa"/><w:right w:w="100" w:type="dxa"/></w:tblCellMar></w:tblPr></w:style>` +
	`</w:styles>`
