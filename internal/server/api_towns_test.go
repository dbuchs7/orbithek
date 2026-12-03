package server

import (
	"net/http"
	"testing"
)

// TestPicturesAreGroupedByTheTownTheyWereTakenIn: the album's towns name
// the town of every picture with a place, from the gazetteer the server
// carries, count them and take the newest as cover; the album narrows to
// a town by its key and finds pictures by the town's name. A place its
// uploader keeps to themselves names no town for anyone else
// (ADR-0178, ADR-draft-places-by-town).
func TestPicturesAreGroupedByTheTownTheyWereTakenIn(t *testing.T) {
	w := newPhotoWorld(t)
	w.put(t, "harder.jpg", exifJPEG(t, "2024:05:01 13:22:10", 46.6863, 7.8632, 64))
	newest := w.put(t, "hoeheweg.jpg", exifJPEG(t, "2024:05:02 09:00:00", 46.6870, 7.8600, 66))
	w.put(t, "limmat.jpg", exifJPEG(t, "2023:08:01 10:00:00", 47.3769, 8.5417, 68))
	w.put(t, "atlantic.jpg", exifJPEG(t, "2023:08:02 10:00:00", 0.5, -30, 70))
	w.put(t, "nowhere.jpg", exifJPEG(t, "2023:08:03 10:00:00", 0, 0, 72))
	r := w.bert.upload("/api/items/"+w.folder+"/attachments?name=home.jpg&place=private", "application/octet-stream", exifJPEG(t, "2024:06:01 10:00:00", 47.3770, 8.5420, 74))
	if r.Code != http.StatusCreated {
		t.Fatalf("private upload: %d %s", r.Code, r.Body)
	}

	towns := func(c *client, query string) ([]any, float64) {
		t.Helper()
		a := c.expect("GET", "/api/album/towns"+query, "", http.StatusOK)
		if a["credit"] == "" {
			t.Error("the towns carry no credit")
		}
		return a["towns"].([]any), a["unnamed"].(float64)
	}
	list, unnamed := towns(w.vera, "")
	if len(list) != 2 || unnamed != 1 {
		t.Fatalf("vera's towns %v, unnamed %v", list, unnamed)
	}
	first := list[0].(map[string]any)
	if first["name"] != "Interlaken" || first["country"] != "CH" || first["region"] != "Bern" || first["pictures"] != 2.0 || first["key"] != "CH/BE/Interlaken" {
		t.Errorf("first town %v", first)
	}
	if field(first, "cover", "attachment", "id") != newest["id"] {
		t.Errorf("the cover is not the newest picture: %v", first["cover"])
	}
	if z := list[1].(map[string]any); z["name"] != "Zürich" || z["pictures"] != 1.0 {
		t.Errorf("second town %v", z)
	}
	// The uploader sees the place they keep to themselves.
	list, _ = towns(w.bert, "")
	if z := list[1].(map[string]any); z["name"] != "Zürich" || z["pictures"] != 2.0 {
		t.Errorf("bert's Zürich %v", z)
	}
	if list, _ := towns(w.carla, ""); len(list) != 0 {
		t.Errorf("carla reads no picture but has towns %v", list)
	}

	if got := names(w.vera, "?order=taken&town=CH/BE/Interlaken"); len(got) != 2 || got[0] != "hoeheweg.jpg" {
		t.Errorf("the town's pictures %v", got)
	}
	if got := names(w.vera, "?town=CH/ZH/Zürich"); len(got) != 1 || got[0] != "limmat.jpg" {
		t.Errorf("vera's Zürich %v", got)
	}
	if got := names(w.vera, "?q=interlaken"); len(got) != 2 {
		t.Errorf("found by the town's name: %v", got)
	}
	if got := names(w.vera, "?q=bern"); len(got) != 2 {
		t.Errorf("found by the region's name: %v", got)
	}
	// A picture listed carries its town.
	for _, p := range field(w.vera.expect("GET", "/api/album?town=CH/BE/Interlaken", "", http.StatusOK), "pictures").([]any) {
		if field(p.(map[string]any), "town", "name") != "Interlaken" {
			t.Errorf("listed without its town: %v", p)
		}
	}
	long := make([]byte, 401)
	for i := range long {
		long[i] = 'a'
	}
	w.vera.expect("GET", "/api/album?town="+string(long), "", http.StatusBadRequest)
}
