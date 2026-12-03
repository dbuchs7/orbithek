package server

import (
	"net/http"
	"testing"
)

// TestHiddenPicturesAreLeftOutWhereAskedAndForTheirHiderAlone: a reader
// hides a picture for themselves; hidden=off leaves it out of the album,
// its months and its places, hidden=only shows it alone, and without the
// parameter, as in a folder, it is listed and marked hidden. Nobody
// else's album changes, a new version stays hidden, and only a picture
// one may read is hidden (ADR-draft-hidden-pictures).
func TestHiddenPicturesAreLeftOutWhereAskedAndForTheirHiderAlone(t *testing.T) {
	w := newPhotoWorld(t)
	a := w.put(t, "lake.jpg", exifJPEG(t, "2024:05:01 13:22:10", 46.5584, 7.8352, 64))
	w.put(t, "hill.jpg", exifJPEG(t, "2023:05:02 13:22:10", 46.6, 7.9, 66))
	id := a["id"].(string)
	r := w.vera.expect("PUT", "/api/album/hidden", `{"item":"`+w.folder+`","file":"`+id+`","hidden":true}`, http.StatusOK)
	if r["first"] != id || r["hidden"] != true {
		t.Errorf("hidden %v", r)
	}
	if got := names(w.vera, "?order=taken&hidden=off"); len(got) != 1 || got[0] != "hill.jpg" {
		t.Errorf("vera's timeline %v", got)
	}
	if got := names(w.vera, "?order=taken&hidden=only"); len(got) != 1 || got[0] != "lake.jpg" {
		t.Errorf("vera's hidden pictures %v", got)
	}
	if got := names(w.bert, "?order=taken&hidden=off"); len(got) != 2 {
		t.Errorf("bert's timeline lost vera's hidden picture: %v", got)
	}
	if got := names(w.bert, "?hidden=only"); len(got) != 0 {
		t.Errorf("bert has vera's hidden pictures: %v", got)
	}
	// In the folder, the picture stays, marked as hidden.
	hidden := map[string]bool{}
	for _, p := range field(w.vera.expect("GET", "/api/album?folder="+w.folder, "", http.StatusOK), "pictures").([]any) {
		m := p.(map[string]any)
		hidden[m["attachment"].(map[string]any)["name"].(string)] = m["hidden"] == true
	}
	if len(hidden) != 2 || !hidden["lake.jpg"] || hidden["hill.jpg"] {
		t.Errorf("the folder %v", hidden)
	}
	// Months and places follow the album's narrowing.
	months := field(w.vera.expect("GET", "/api/album/months?hidden=off", "", http.StatusOK), "months").([]any)
	if len(months) != 1 || months[0].(map[string]any)["month"] != "2023-05" {
		t.Errorf("months %v", months)
	}
	places := field(w.vera.expect("GET", "/api/album/places?hidden=off", "", http.StatusOK), "places").([]any)
	if len(places) != 1 || places[0].(map[string]any)["name"] != "hill.jpg" {
		t.Errorf("places %v", places)
	}
	// A new version of the file stays hidden.
	r2 := w.bert.upload("/api/items/"+w.folder+"/attachments?name=lake.jpg&sourceItem="+w.folder+"&sourceAttachment="+id, "application/octet-stream", exifJPEG(t, "2024:05:01 13:22:11", 0, 0, 70))
	if r2.Code != http.StatusCreated {
		t.Fatalf("new version: %d %s", r2.Code, r2.Body)
	}
	if got := names(w.vera, "?hidden=only"); len(got) != 1 || got[0] != "lake.jpg" {
		t.Errorf("after a new version: %v", got)
	}
	w.vera.expect("PUT", "/api/album/hidden", `{"item":"`+w.folder+`","file":"`+id+`","hidden":false}`, http.StatusOK)
	if got := names(w.vera, "?order=taken&hidden=off"); len(got) != 2 {
		t.Errorf("shown again: %v", got)
	}
	w.carla.expect("PUT", "/api/album/hidden", `{"item":"`+w.folder+`","file":"`+id+`","hidden":true}`, http.StatusNotFound)
	w.vera.expect("PUT", "/api/album/hidden", `{"item":"`+w.folder+`","file":"nope","hidden":true}`, http.StatusNotFound)
	w.vera.expect("GET", "/api/album?hidden=yes", "", http.StatusBadRequest)
}
