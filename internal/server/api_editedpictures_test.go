package server

import (
	"bytes"
	"encoding/json"
	"image"
	"image/png"
	"net/http"
	"testing"
)

// plainPNG is a picture as a browser's canvas saves it: no EXIF.
func plainPNG(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for i := range img.Pix {
		img.Pix[i] = byte(i * 13)
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// TestAnEditedPictureIsANewVersionThatKeepsItsPhotoData: a picture edited
// in the browser comes as a new version with edit=1 and takes the time,
// place and camera of the version it was edited from, kept as set by
// hand since its file tells none, with the size of the new file and no
// turn; a picture that is no JPEG, PNG or WebP of the item, a drawing,
// a copy into another item and a reader are refused
// (ADR-draft-pictures-edited-as-new-versions).
func TestAnEditedPictureIsANewVersionThatKeepsItsPhotoData(t *testing.T) {
	w := newPhotoWorld(t)
	lake := w.put(t, "lake.jpg", exifJPEG(t, "2024:05:01 13:22:10", 46.6863, 7.8632, 64))
	id := lake["id"].(string)
	base := "/api/items/" + w.folder + "/attachments"
	w.bert.expect("POST", base+"/"+id+"/turn", `{"by":1}`, http.StatusOK)

	edit := func(c *client, query string, content []byte) (int, map[string]any) {
		t.Helper()
		r := c.upload(base+"?name=lake.jpg&edit=1"+query, "application/octet-stream", content)
		out := map[string]any{}
		_ = json.Unmarshal(r.Body.Bytes(), &out)
		return r.Code, out
	}
	code, out := edit(w.bert, "&sourceItem="+w.folder+"&sourceAttachment="+id, plainPNG(t, 40, 30))
	if code != http.StatusCreated {
		t.Fatalf("edited: %d %v", code, out)
	}
	p := field(out, "attachment", "photo").(map[string]any)
	if p["taken"] != "2024-05-01T13:22:10" || p["takenManual"] != true || p["lat"] == nil || p["placeManual"] != true ||
		p["width"] != 40.0 || p["height"] != 30.0 || p["orientation"] != nil || p["orientationManual"] != nil {
		t.Errorf("photo data of the edited version: %v", p)
	}
	// It is the top of the picture's stack.
	page := field(w.vera.expect("GET", "/api/album?folder="+w.folder, "", http.StatusOK), "pictures").([]any)
	if len(page) != 1 || field(page[0].(map[string]any), "attachment", "id") != field(out, "attachment", "id") || len(page[0].(map[string]any)["versions"].([]any)) != 1 {
		t.Errorf("the stack: %v", page)
	}

	drawn := w.put(t, "sketch"+DrawingSuffix, plainPNG(t, 20, 20))
	other := w.bert.expect("POST", "/api/album/folders", `{"space":"PLAT","name":"Other"}`, http.StatusCreated)
	for name, c := range map[string]struct {
		who     *client
		query   string
		content []byte
		want    int
	}{
		"no source":      {w.bert, "", plainPNG(t, 4, 4), http.StatusBadRequest},
		"other item":     {w.bert, "&sourceItem=" + field(other, "item", "id").(string) + "&sourceAttachment=" + id, plainPNG(t, 4, 4), http.StatusBadRequest},
		"a drawing":      {w.bert, "&sourceItem=" + w.folder + "&sourceAttachment=" + drawn["id"].(string), plainPNG(t, 4, 4), http.StatusBadRequest},
		"no picture":     {w.bert, "&sourceItem=" + w.folder + "&sourceAttachment=" + id, []byte("plain text"), http.StatusBadRequest},
		"no such source": {w.bert, "&sourceItem=" + w.folder + "&sourceAttachment=00000000000000000000000000000000", plainPNG(t, 4, 4), http.StatusBadRequest},
		"a reader":       {w.vera, "&sourceItem=" + w.folder + "&sourceAttachment=" + id, plainPNG(t, 4, 4), http.StatusForbidden},
	} {
		if code, out := edit(c.who, c.query, c.content); code != c.want {
			t.Errorf("%s: %d %v", name, code, out)
		}
	}
}

// TestAnEditedPictureKeepsAPrivatePlaceOnlyForItsUploader: the uploader
// who keeps a place to themselves keeps it private on the edited version;
// another editor, who never sees that place, saves an edited version
// without it, so it is never given away (ADR-0178).
func TestAnEditedPictureKeepsAPrivatePlaceOnlyForItsUploader(t *testing.T) {
	w := newPhotoWorld(t)
	base := "/api/items/" + w.folder + "/attachments"
	r := w.bert.upload(base+"?name=home.jpg&place=private", "application/octet-stream", exifJPEG(t, "2024:06:01 10:00:00", 47.37, 8.54, 64))
	if r.Code != http.StatusCreated {
		t.Fatalf("upload: %d %s", r.Code, r.Body)
	}
	out := map[string]any{}
	_ = json.Unmarshal(r.Body.Bytes(), &out)
	id := field(out, "attachment", "id").(string)

	mine := w.bert.upload(base+"?name=home.jpg&edit=1&sourceItem="+w.folder+"&sourceAttachment="+id, "application/octet-stream", plainPNG(t, 8, 8))
	_ = json.Unmarshal(mine.Body.Bytes(), &out)
	v2 := field(out, "attachment", "id").(string)
	if p := field(out, "attachment", "photo").(map[string]any); mine.Code != http.StatusCreated || p["lat"] == nil || p["placePrivate"] != true {
		t.Fatalf("the uploader's edit: %d %v", mine.Code, out)
	}
	theirs := w.admin.upload(base+"?name=home.jpg&edit=1&sourceItem="+w.folder+"&sourceAttachment="+v2, "application/octet-stream", plainPNG(t, 6, 6))
	_ = json.Unmarshal(theirs.Body.Bytes(), &out)
	if p := field(out, "attachment", "photo").(map[string]any); theirs.Code != http.StatusCreated || p["lat"] != nil || p["placePrivate"] != nil || p["taken"] != "2024-06-01T10:00:00" {
		t.Fatalf("another editor's edit: %d %v", theirs.Code, out)
	}
}
