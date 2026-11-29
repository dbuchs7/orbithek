package export

import (
	"fmt"
	"html"
	"io"
	"net/url"
	"strings"

	"github.com/dbuchs7/orbithek/internal/item"
)

// HTML writes the document as a page to print, the source of a PDF
// (ADR-0071). It has no script and no inline style: its look comes from
// /assets/export.css, and its pictures from the items' attachments, so the
// server's content security policy holds. lang is the reader's language.
func HTML(w io.Writer, d Document, lang string) error {
	h := &htmlBuilder{d: d}
	title := ""
	if len(d.Pages) > 0 {
		title = d.Pages[0].Title
	}
	h.printf(`<!doctype html><html lang="%s"><head><meta charset="utf-8"><title>%s</title>`+
		`<link rel="stylesheet" href="/assets/export.css"></head><body><article class="export">`, html.EscapeString(lang), html.EscapeString(title))
	for i, p := range d.Pages {
		if i == 0 {
			h.printf(`<h1 class="doc-title">%s</h1>`, html.EscapeString(p.Title))
			if d.Contents != "" && len(d.Pages) > 1 {
				h.printf(`<nav class="contents"><h2>%s</h2><ol>`, html.EscapeString(d.Contents))
				for _, c := range d.Pages[1:] {
					h.printf(`<li class="depth-%d"><a href="#p-%s">%s</a></li>`, min(c.Depth, 6), html.EscapeString(string(c.ID)), html.EscapeString(c.Title))
				}
				h.out.WriteString(`</ol></nav>`)
			}
		} else {
			h.printf(`<h%d id="p-%s" class="page-title depth-%d">%s</h%d>`, min(p.Depth+1, 6), html.EscapeString(string(p.ID)), min(p.Depth, 6), html.EscapeString(p.Title), min(p.Depth+1, 6))
		}
		h.page(p, p.Depth+1, map[item.ID]bool{p.ID: true}, 0)
	}
	h.out.WriteString(`</article></body></html>`)
	_, err := io.WriteString(w, h.out.String())
	return err
}

type htmlBuilder struct {
	d   Document
	out strings.Builder
	numberer
}

func (h *htmlBuilder) printf(format string, args ...any) { fmt.Fprintf(&h.out, format, args...) }

// page writes an item's facts and body; base is the heading level of its
// title, so its own headings come below it.
func (h *htmlBuilder) page(p Page, base int, path map[item.ID]bool, embedDepth int) {
	if len(p.Facts) > 0 {
		h.out.WriteString(`<table class="facts">`)
		for _, f := range p.Facts {
			h.printf(`<tr><th>%s</th><td>%s</td></tr>`, html.EscapeString(f[0]), html.EscapeString(f[1]))
		}
		h.out.WriteString(`</table>`)
	}
	// The model's list items are a flat row, each on a level
	// (ADR-draft-list-items-are-indented); they are written as lists
	// inside lists. open holds the lists open now, the outermost first;
	// each has an item open.
	var open []string
	shut := func(to int) {
		for len(open) > to {
			h.printf("</li></%s>", strings.Fields(open[len(open)-1])[0])
			open = open[:len(open)-1]
		}
	}
	defer h.open(h.d, p)()
	for _, bl := range p.Body {
		want := map[item.BlockKind]string{item.BulletItem: "ul", item.OrderedItem: "ol", item.TaskItem: "ul class=\"tasks\""}[bl.Kind]
		if want == "" {
			shut(0)
		} else {
			level := min(max(bl.Indent, 0), item.MaxListIndent)
			shut(level + 1)
			switch {
			case len(open) == level+1 && open[level] == want:
				h.out.WriteString("</li>") // the item before it, of the same list
			case len(open) == level+1:
				shut(level) // another kind of list begins on this level
			}
			// A level with no item of its own holds the list below it.
			for len(open) < level {
				h.printf(`<%s><li class="bare">`, want)
				open = append(open, want)
			}
			if len(open) == level {
				h.printf("<%s>", want)
				open = append(open, want)
			}
		}
		if bl.Kind == item.Embed {
			h.embed(bl, base, path, embedDepth)
			continue
		}
		h.block(bl, p, base, h.take(bl))
	}
	shut(0)
}

// embed writes an embedded item in a frame: its name, facts and body, or
// its name alone when it is too deep or already open around it. An embed
// of its text alone writes the body only, without a frame, as part of the
// text around it, and its name only where the body cannot be written.
func (h *htmlBuilder) embed(bl item.Block, base int, path map[item.ID]bool, embedDepth int) {
	id := bl.Ref
	e, ok := h.d.Embeds[id]
	if !ok {
		h.printf(`<div class="embed restricted"><p class="embed-title">↳ %s</p></div>`, html.EscapeString(h.d.Restricted))
		return
	}
	if textAlone(bl) && !path[id] && embedDepth < maxEmbedDepth {
		e.Facts = nil
		path[id] = true
		h.out.WriteString(`<div class="embed-text">`)
		h.weaving = true
		h.page(e, base, path, embedDepth+1)
		h.out.WriteString(`</div>`)
		delete(path, id)
		return
	}
	h.printf(`<div class="embed"><p class="embed-title">↳ %s</p>`, html.EscapeString(e.name()))
	if !path[id] && embedDepth < maxEmbedDepth {
		path[id] = true
		h.page(e, base+1, path, embedDepth+1)
		delete(path, id)
	}
	h.out.WriteString(`</div>`)
}

func (h *htmlBuilder) block(bl item.Block, p Page, base int, num string) {
	cls := ""
	if bl.Align != "" {
		cls = ` class="align-` + html.EscapeString(bl.Align) + `"`
	}
	text := inline(bl.Text, bl.Marks)
	switch bl.Kind {
	case item.Heading:
		level := min(base+min(max(bl.Level, 1), 3), 6)
		if num != "" {
			text = `<span class="num">` + html.EscapeString(num) + `</span> ` + text
		}
		h.printf("<h%d%s>%s</h%d>", level, cls, text, level)
	// A list item is left open: a list a level below it goes inside it,
	// and page closes it.
	case item.BulletItem, item.OrderedItem:
		h.printf("<li>%s", text)
	case item.TaskItem:
		box := "☐"
		if bl.Checked {
			box = "☑"
		}
		h.printf(`<li><span class="box">%s</span> %s`, box, text)
	case item.Quote:
		h.printf("<blockquote%s>%s</blockquote>", cls, text)
	case item.CodeBlock:
		h.printf("<pre><code>%s</code></pre>", html.EscapeString(bl.Text))
	case item.Panel:
		tone := bl.Tone
		if panelShades[tone] == "" {
			tone = "info"
		}
		h.printf(`<div class="panel tone-%s"><p>%s</p></div>`, tone, text)
	case item.Table:
		h.table(bl)
	case item.Divider:
		h.out.WriteString("<hr>")
	case item.Image:
		h.out.WriteString(`<figure class="` + imageClass(bl) + `">`)
		if img, ok := p.Images[bl.Ref]; ok {
			h.printf(`<img src="/api/items/%s/attachments/%s" alt="%s">`, url.PathEscape(string(p.ID)), url.PathEscape(string(bl.Ref)), html.EscapeString(img.Name))
		}
		if strings.TrimSpace(bl.Text) != "" {
			h.printf("<figcaption>%s</figcaption>", html.EscapeString(bl.Text))
		}
		h.out.WriteString("</figure>")
	case item.Video:
		h.out.WriteString(`<figure class="` + imageClass(bl) + `">`)
		if v, ok := p.Images[bl.Ref]; ok {
			h.printf(`<video controls preload="metadata" src="/api/items/%s/attachments/%s" title="%s"></video>`, url.PathEscape(string(p.ID)), url.PathEscape(string(bl.Ref)), html.EscapeString(v.Name))
		}
		if strings.TrimSpace(bl.Text) != "" {
			h.printf("<figcaption>%s</figcaption>", html.EscapeString(bl.Text))
		}
		h.out.WriteString("</figure>")
	case item.Audio:
		// A sound plays in the printed page's browser (ADR-0224).
		h.out.WriteString(`<figure class="audio">`)
		if a, ok := p.Images[bl.Ref]; ok {
			h.printf(`<audio controls preload="metadata" src="/api/items/%s/attachments/%s" title="%s"></audio>`, url.PathEscape(string(p.ID)), url.PathEscape(string(bl.Ref)), html.EscapeString(a.Name))
		}
		if strings.TrimSpace(bl.Text) != "" {
			h.printf("<figcaption>%s</figcaption>", html.EscapeString(bl.Text))
		}
		h.out.WriteString("</figure>")
	case item.BPMN, item.Process, item.Form, item.Decision, item.Architecture, item.StartForm, item.ItemsView, item.StarmapBlock, item.Slides, item.SearchBlock:
		// A printed page does not draw a diagram, a form, a decision or a
		// sketch; it names the file, the process, the form, the decision,
		// the sketch or the start form (ADR-0129, ADR-0144, ADR-0146,
		// ADR-0148).
		h.printf(`<figure class="diagram"><p>[%s]</p>`, html.EscapeString(diagramName(bl, p.Images)))
		if strings.TrimSpace(bl.Text) != "" && !namedByCaption(bl) {
			h.printf("<figcaption>%s</figcaption>", html.EscapeString(bl.Text))
		}
		h.out.WriteString("</figure>")
	case item.TOC:
		h.out.WriteString(`<ul class="toc">`)
		for _, x := range tocEntries(h.d, p, bl) {
			num := ""
			if x.Num != "" {
				num = `<span class="num">` + html.EscapeString(x.Num) + `</span> `
			}
			h.printf(`<li class="level-%d">%s%s</li>`, x.Level, num, html.EscapeString(x.Text))
		}
		h.out.WriteString("</ul>")
	case item.Figures, item.Tables:
		h.printf(`<ul class="%s">`, bl.Kind)
		for _, e := range listing(h.d, woven(h.d, p), bl.Kind) {
			h.printf("<li>%s</li>", html.EscapeString(e))
		}
		h.out.WriteString("</ul>")
	case item.Children:
		// Each deeper page is a list within its parent's entry.
		h.out.WriteString(`<ul class="children">`)
		level := 0
		lines := h.d.childLines(p.Children[ChildListKey(bl)])
		for i, c := range lines {
			switch {
			case i == 0:
			case c.Level > level:
				h.out.WriteString("<ul>")
			default:
				h.out.WriteString("</li>" + strings.Repeat("</ul></li>", level-c.Level))
			}
			level = c.Level
			h.printf("<li>%s", html.EscapeString(c.Title))
		}
		if len(lines) > 0 {
			h.out.WriteString("</li>" + strings.Repeat("</ul></li>", level))
		}
		h.out.WriteString("</ul>")
	case item.TaskList:
		h.printf(`<p class="tasklist-label">%s</p><ul class="tasklist">`, html.EscapeString(TaskListTitle(bl)))
		for _, c := range p.Tasks[TaskListKey(bl)] {
			h.printf("<li>%s</li>", html.EscapeString(c))
		}
		h.out.WriteString("</ul>")
	default:
		h.printf("<p%s>%s</p>", cls, text)
	}
}

// imageClass sizes and places a picture with classes, not inline style:
// its width in steps of ten percent, and its alignment.
func imageClass(bl item.Block) string {
	cls := "image"
	if bl.Width > 0 {
		cls += fmt.Sprintf(" w-%d", min(max((bl.Width+5)/10*10, 10), 100))
	}
	if bl.Align == "left" || bl.Align == "right" {
		cls += " align-" + bl.Align
	}
	return cls
}

// table writes a table with its formatted cells, its column widths and
// row heights as attributes and its colours as classes of the export's
// stylesheet, since the export's policy refuses styles of the page's own
// (ADR-0042, ADR-0214).
func (h *htmlBuilder) table(bl item.Block) {
	rows := styledRows(bl)
	if len(rows) == 0 {
		return
	}
	h.out.WriteString("<table>")
	if bl.Widths != nil {
		h.out.WriteString("<colgroup>")
		for i := range rows[0] {
			if w := sizeAt(bl.Widths, i); w > 0 {
				h.printf(`<col width="%d">`, w)
			} else {
				h.out.WriteString("<col>")
			}
		}
		h.out.WriteString("</colgroup>")
	}
	for i, r := range rows {
		if i == 0 {
			h.out.WriteString("<thead>")
		} else if i == 1 {
			h.out.WriteString("<tbody>")
		}
		if ht := sizeAt(bl.Heights, i); ht > 0 {
			h.printf(`<tr height="%d">`, ht)
		} else {
			h.out.WriteString("<tr>")
		}
		tag := "td"
		if i == 0 {
			tag = "th"
		}
		for _, c := range r {
			var cls []string
			if c.Fill != "" {
				cls = append(cls, "fill-"+c.Fill)
			}
			if c.Border != "" {
				cls = append(cls, "border-"+c.Border)
			}
			if len(cls) > 0 {
				h.printf(`<%s class="%s">%s</%s>`, tag, strings.Join(cls, " "), inline(c.Text, c.Marks), tag)
			} else {
				h.printf("<%s>%s</%s>", tag, inline(c.Text, c.Marks), tag)
			}
		}
		h.out.WriteString("</tr>")
		if i == 0 {
			h.out.WriteString("</thead>")
		}
	}
	if len(rows) > 1 {
		h.out.WriteString("</tbody>")
	}
	h.out.WriteString("</table>")
}

// inline writes a text with its marks as HTML, escaped.
func inline(text string, marks []item.Mark) string {
	var out strings.Builder
	for _, sg := range segments(text, marks) {
		s := strings.ReplaceAll(html.EscapeString(sg.text), "\n", "<br>")
		wrap := func(tag string) { s = "<" + tag + ">" + s + "</" + tag + ">" }
		if sg.code {
			wrap("code")
		}
		if sg.bold {
			wrap("strong")
		}
		if sg.italic {
			wrap("em")
		}
		if sg.under {
			wrap("u")
		}
		if sg.strike {
			wrap("s")
		}
		if sg.high {
			wrap("mark")
		}
		// A colour and a size are classes of the export's stylesheet, as
		// its policy refuses styles of the page's own.
		var cls []string
		if sg.color != "" {
			cls = append(cls, "text-"+sg.color)
		}
		if sg.size != "" {
			cls = append(cls, "size-"+sg.size)
		}
		if len(cls) > 0 {
			s = `<span class="` + strings.Join(cls, " ") + `">` + s + "</span>"
		}
		if sg.link {
			s = `<a href="` + html.EscapeString(sg.href) + `">` + s + "</a>"
		}
		out.WriteString(s)
	}
	return out.String()
}
