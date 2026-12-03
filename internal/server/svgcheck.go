package server

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"strings"
)

// An SVG picture of the design or of a space is a drawing and nothing
// else (ADR-0278): one
// that carries a script, an event handler, foreign content or a
// reference to something outside itself is refused when it is uploaded.
// The pictures are still served with a sandbox (ADR-0062); this check is
// the first of the two, not the only one.

// svgRefused are the elements a drawing has no need of: scripts, content
// of other languages, and the elements that load or embed something.
var svgRefused = map[string]bool{
	"script": true, "foreignobject": true, "iframe": true, "embed": true, "object": true,
	"handler": true, "listener": true, "audio": true, "video": true, "link": true, "meta": true,
}

// The namespaces a browser gives a meaning beyond SVG's: an element of
// HTML runs and loads as in a page, wherever it stands, and a document
// whose root is one is a page. Elements of other namespaces, such as an
// editor's metadata, are inert and stay.
const (
	svgNS    = "http://www.w3.org/2000/svg"
	xhtmlNS  = "http://www.w3.org/1999/xhtml"
	mathmlNS = "http://www.w3.org/1998/Math/MathML"
)

// checkSVG reports why an SVG is no mere drawing, or nil.
func checkSVG(data []byte) error {
	d := xml.NewDecoder(bytes.NewReader(data))
	d.Strict = true
	// No entity is defined beyond XML's own, and no other encoding read.
	d.CharsetReader = func(string, io.Reader) (io.Reader, error) {
		return nil, errors.New("an SVG is written in UTF-8")
	}
	root, style, sheet := true, 0, ""
	for {
		tok, err := d.Token()
		if err == io.EOF {
			if root {
				return errors.New("the file holds no svg element")
			}
			return nil
		}
		if err != nil {
			return fmt.Errorf("the SVG is not well-formed XML: %v", err)
		}
		switch t := tok.(type) {
		case xml.Directive:
			// A document type can define entities, which expand into
			// anything; a drawing needs none.
			return errors.New("an SVG with a document type declaration is not accepted")
		case xml.ProcInst:
			if t.Target != "xml" {
				return fmt.Errorf("an SVG with the processing instruction %q is not accepted", t.Target)
			}
		case xml.StartElement:
			name := strings.ToLower(t.Name.Local)
			if root {
				if name != "svg" {
					return fmt.Errorf("the root element is %s, not svg", t.Name.Local)
				}
				if t.Name.Space != svgNS {
					return errors.New("the root element is not in the SVG namespace (xmlns=\"" + svgNS + "\")")
				}
				root = false
			}
			if t.Name.Space == xhtmlNS || t.Name.Space == mathmlNS {
				return fmt.Errorf("an SVG with the element %s of another language is not accepted", t.Name.Local)
			}
			if svgRefused[name] {
				return fmt.Errorf("an SVG with a %s element is not accepted", t.Name.Local)
			}
			if name == "style" {
				style++
			}
			for _, a := range t.Attr {
				if err := checkSVGAttr(name, strings.ToLower(a.Name.Local), a.Value); err != nil {
					return err
				}
			}
		case xml.EndElement:
			if strings.ToLower(t.Name.Local) == "style" {
				// The sheet is checked whole: a comment or a CDATA
				// section inside it splits its text, not its meaning.
				if style--; style == 0 {
					if err := checkSVGStyle(sheet); err != nil {
						return err
					}
					sheet = ""
				}
			}
		case xml.CharData:
			if style > 0 {
				sheet += string(t)
			}
		}
	}
}

// checkSVGAttr checks one attribute of an element.
func checkSVGAttr(element, name, value string) error {
	v := strings.ToLower(strings.Join(strings.Fields(value), ""))
	switch {
	case strings.HasPrefix(name, "on"):
		return fmt.Errorf("an SVG with the event handler %s is not accepted", name)
	case name == "srcset" || name == "ping":
		return fmt.Errorf("an SVG that refers to something outside itself (%s) is not accepted", name)
	case strings.Contains(v, "\\"):
		// An escape spells a name this check looks for in another way.
		return fmt.Errorf("an SVG with an escape in the attribute %s is not accepted", name)
	case name == "href" || name == "src":
		// A reference stays inside the drawing, or is a picture carried
		// in it; an SVG carried so could hold what this check refuses.
		inside := strings.HasPrefix(v, "#")
		carried := strings.HasPrefix(v, "data:image/") && !strings.HasPrefix(v, "data:image/svg")
		if !inside && !(carried && element == "image") {
			return fmt.Errorf("an SVG that refers to something outside itself (%s) is not accepted", name)
		}
	case name == "style":
		return checkSVGStyle(value)
	case name == "attributename" && (v == "href" || strings.HasSuffix(v, ":href") || strings.HasPrefix(v, "on")):
		// An animation that sets a reference or a handler.
		return errors.New("an SVG that animates a reference is not accepted")
	}
	if strings.Contains(v, "image-set(") {
		return errors.New("an SVG that refers to something outside itself (image-set) is not accepted")
	}
	// A paint or a filter names something in the drawing: url(#id).
	return checkSVGURLs(v)
}

// checkSVGStyle checks a style sheet or a style attribute.
func checkSVGStyle(css string) error {
	v := strings.ToLower(strings.Join(strings.Fields(css), ""))
	if strings.Contains(v, "@import") || strings.Contains(v, "expression(") || strings.Contains(v, "javascript:") || strings.Contains(v, "\\") || strings.Contains(v, "image-set(") {
		return errors.New("an SVG whose style loads or runs something is not accepted")
	}
	return checkSVGURLs(v)
}

// checkSVGURLs refuses a url() that leaves the drawing.
func checkSVGURLs(v string) error {
	for rest := v; ; {
		i := strings.Index(rest, "url(")
		if i < 0 {
			return nil
		}
		rest = strings.TrimLeft(rest[i+4:], `'"`)
		if !strings.HasPrefix(rest, "#") {
			return errors.New("an SVG that refers to something outside itself (url) is not accepted")
		}
	}
}
