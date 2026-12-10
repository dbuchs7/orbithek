package server

import (
	"fmt"
	"net/http"
	"testing"
)

func TestCommentsOnPicturesThroughTheAPI(t *testing.T) {
	w := newWorld(t)
	it := w.bert.expect("POST", "/api/items", `{"space":"PLAT","type":"task","title":"Deck","properties":{"priority":"low"}}`, http.StatusCreated)
	key, id := field(it, "item", "key").(string), field(it, "item", "id").(string)
	png := append([]byte("\x89PNG\r\n\x1a\n"), make([]byte, 40)...)
	v1 := w.bert.uploaded(id, "slide.png", png, "")
	v2 := w.bert.uploaded(id, "slide.png", append(png, 1), v1)

	path := "/api/items/" + key + "/comments"
	// A comment on an area of a slide names any version of it and is
	// answered on its first, with the version it was made on.
	c := w.bert.expect("POST", path, fmt.Sprintf(`{"text":"Old figures","anchor":{"quote":"","file":%q,"rects":[{"x":0.25,"y":0.5,"w":0.5,"h":0.25}]}}`, v2), http.StatusCreated)
	if field(c, "comment", "anchor", "file") != v1 || field(c, "comment", "anchor", "version") != v2 {
		t.Fatalf("created %v", c)
	}
	if rects := field(c, "comment", "anchor", "rects").([]any); len(rects) != 1 || rects[0].(map[string]any)["y"] != 0.5 {
		t.Fatalf("rects %v", rects)
	}
	// A comment on the whole picture names no area.
	whole := w.bert.expect("POST", path, fmt.Sprintf(`{"text":"Good slide","anchor":{"file":%q}}`, v1), http.StatusCreated)
	if a := field(whole, "comment", "anchor").(map[string]any); a["version"] != v1 || a["rects"] != nil {
		t.Fatalf("whole %v", a)
	}
	for name, anchor := range map[string]string{
		"no text":   fmt.Sprintf(`{"file":%q}`, v1),
		"a page":    fmt.Sprintf(`{"file":%q,"page":1}`, v1),
		"two areas": fmt.Sprintf(`{"file":%q,"rects":[{"x":0,"y":0,"w":0.1,"h":0.1},{"x":0.5,"y":0.5,"w":0.1,"h":0.1}]}`, v1),
	} {
		text := "?"
		if name == "no text" {
			text = " "
		}
		w.bert.expect("POST", path, fmt.Sprintf(`{"text":%q,"anchor":%s}`, text, anchor), http.StatusBadRequest)
	}
	list := w.vera.expect("GET", path, "", http.StatusOK)["comments"].([]any)
	if len(list) != 2 {
		t.Fatalf("listed %v", list)
	}
	// A viewer reads the comments on the picture and makes none.
	w.vera.expect("POST", path, fmt.Sprintf(`{"text":"?","anchor":{"file":%q}}`, v1), http.StatusForbidden)
}
