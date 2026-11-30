package server

import "testing"

func TestAnSVGIsADrawingAndNothingElse(t *testing.T) {
	const ns = `xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink"`
	good := map[string]string{
		"shapes":     `<?xml version="1.0" encoding="UTF-8"?><svg ` + ns + ` viewBox="0 0 8 8"><g fill="none"><path d="M0 0h8v8z" style="stroke:#000"/></g></svg>`,
		"gradient":   `<svg ` + ns + `><defs><linearGradient id="g"><stop offset="0" stop-color="#fff"/></linearGradient></defs><rect width="8" height="8" fill="url(#g)"/></svg>`,
		"use":        `<svg ` + ns + `><defs><circle id="c" r="2"/></defs><use xlink:href="#c"/><use href="#c"/></svg>`,
		"style":      `<svg ` + ns + `><style>.a { fill: #06c; filter: url(#f) }</style><rect class="a" width="2" height="2"/></svg>`,
		"bitmap":     `<svg ` + ns + `><image href="data:image/png;base64,iVBORw0KGgo=" width="1" height="1"/></svg>`,
		"comment":    `<!-- made by hand --><svg ` + ns + `><title>Logo</title><text x="0" y="8">A &amp; B</text></svg>`,
		"animation":  `<svg ` + ns + `><circle r="2"><animate attributeName="r" from="1" to="2" dur="1s"/></circle></svg>`,
		"cdata text": `<svg ` + ns + `><text><![CDATA[<script>]]></text></svg>`,
		"metadata":   `<svg ` + ns + ` xmlns:dc="http://purl.org/dc/elements/1.1/" xmlns:ed="http://editor.example/ns"><ed:namedview pagecolor="#fff"/><metadata><dc:title>Logo</dc:title></metadata><rect width="1" height="1"/></svg>`,
		"two sheets": `<svg ` + ns + `><style>.a { fill: #06c }</style><style><![CDATA[.b { fill: url(#g) }]]></style></svg>`,
	}
	for name, svg := range good {
		if err := checkSVG([]byte(svg)); err != nil {
			t.Errorf("%s is refused: %v", name, err)
		}
	}
	bad := map[string]string{
		"script":            `<svg ` + ns + `><script>alert(1)</script></svg>`,
		"script, upper":     `<svg ` + ns + `><SCRIPT>alert(1)</SCRIPT></svg>`,
		"handler":           `<svg ` + ns + ` onload="alert(1)"/>`,
		"handler, deep":     `<svg ` + ns + `><g><rect onclick="x()"/></g></svg>`,
		"foreign content":   `<svg ` + ns + `><foreignObject><body xmlns="http://www.w3.org/1999/xhtml"/></foreignObject></svg>`,
		"link out":          `<svg ` + ns + `><a href="https://example.org/"><rect/></a></svg>`,
		"javascript link":   `<svg ` + ns + `><a xlink:href="java&#9;script:alert(1)"><rect/></a></svg>`,
		"picture from afar": `<svg ` + ns + `><image href="https://example.org/pixel.png"/></svg>`,
		"svg carried":       `<svg ` + ns + `><image href="data:image/svg+xml;base64,AAAA"/></svg>`,
		"data in a link":    `<svg ` + ns + `><a href="data:image/png;base64,AAAA"><rect/></a></svg>`,
		"use from afar":     `<svg ` + ns + `><use href="other.svg#c"/></svg>`,
		"paint from afar":   `<svg ` + ns + `><rect fill="url(https://example.org/g.svg#g)"/></svg>`,
		"second paint":      `<svg ` + ns + `><rect style="fill:url(#g);filter:url( 'https://example.org/f.svg#f' )"/></svg>`,
		"import":            `<svg ` + ns + `><style>@import url(https://example.org/a.css);</style></svg>`,
		"style escape":      `<svg ` + ns + `><style>.a { background: u\72l(https://example.org/) }</style></svg>`,
		"animated link":     `<svg ` + ns + `><a href="#x"><set attributeName="href" to="javascript:alert(1)"/></a></svg>`,
		"doctype":           `<!DOCTYPE svg [<!ENTITY x "y">]><svg ` + ns + `>&x;</svg>`,
		"stylesheet pi":     `<?xml-stylesheet href="a.css"?><svg ` + ns + `/>`,
		"not svg":           `<html><svg ` + ns + `/></html>`,
		"not well-formed":   `<svg ` + ns + `><g></svg>`,
		"unknown entity":    `<svg ` + ns + `>&nbsp;</svg>`,
		"other encoding":    `<?xml version="1.0" encoding="UTF-7"?><svg ` + ns + `/>`,
		"empty":             ``,
		"iframe":            `<svg ` + ns + `><iframe src="#"/></svg>`,
		// A page that calls its root svg, and HTML inside a drawing.
		"a page":           `<svg xmlns="http://www.w3.org/1999/xhtml"><body><form action="https://example.org/"><input name="password" type="password"/></form></body></svg>`,
		"no namespace":     `<svg><rect width="1" height="1"/></svg>`,
		"prefixed page":    `<h:svg xmlns:h="http://www.w3.org/1999/xhtml"><h:body/></h:svg>`,
		"html inside":      `<svg ` + ns + ` xmlns:h="http://www.w3.org/1999/xhtml"><h:img src="#"/></svg>`,
		"html by default":  `<svg ` + ns + `><g><div xmlns="http://www.w3.org/1999/xhtml">Sign in</div></g></svg>`,
		"mathml inside":    `<svg ` + ns + `><math xmlns="http://www.w3.org/1998/Math/MathML"/></svg>`,
		"import, split":    `<svg ` + ns + `><style>@im<!-- -->port "https://example.org/a.css";</style></svg>`,
		"import, cdata":    `<svg ` + ns + `><style>@im<![CDATA[port "https://example.org/a.css";]]></style></svg>`,
		"paint, escaped":   `<svg ` + ns + `><rect fill="u\72l(https://example.org/g.svg#g)"/></svg>`,
		"image set":        `<svg ` + ns + `><rect style="mask-image:image-set('https://example.org/x.png' 1x)"/></svg>`,
		"image set, paint": `<svg ` + ns + `><rect mask="image-set('https://example.org/x.png' 1x)"/></svg>`,
		"srcset":           `<svg ` + ns + `><image srcset="https://example.org/t.png 1x"/></svg>`,
		"ping":             `<svg ` + ns + `><a href="#x" ping="https://example.org/p"><rect/></a></svg>`,
		"animated, prefix": `<svg ` + ns + ` xmlns:x="http://www.w3.org/1999/xlink"><a href="#x"><set attributeName="x:href" to="javascript:alert(1)"/></a></svg>`,
	}
	for name, svg := range bad {
		if err := checkSVG([]byte(svg)); err == nil {
			t.Errorf("%s is accepted", name)
		}
	}
}
