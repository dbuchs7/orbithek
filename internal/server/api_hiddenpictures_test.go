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
// one may read is hidden (ADR-0292).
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

// TestAHiddenFolderHidesWhatLiesBelowItForItsHiderAlone: a reader hides a
// folder for themselves; its pictures and those of its subfolders leave
// the album asked with hidden=off and come with hidden=only, marked as
// hidden with their folder; the folder listing says it is hidden and the
// list of hidden folders names it. Nobody else's album changes, only a
// readable folder is hidden, and shown again everything comes back
// (ADR-draft-folders-hidden-from-ones-own-timeline).
func TestAHiddenFolderHidesWhatLiesBelowItForItsHiderAlone(t *testing.T) {
	w := newPhotoWorld(t)
	w.put(t, "lake.jpg", exifJPEG(t, "2024:05:01 13:22:10", 0, 0, 64))
	sub := w.bert.expect("POST", "/api/album/folders", `{"parent":"`+w.folder+`","name":"Day two"}`, http.StatusCreated)
	subID := field(sub, "item", "id").(string)
	r := w.bert.upload("/api/items/"+subID+"/attachments?name=hill.jpg", "application/octet-stream", exifJPEG(t, "2024:05:02 13:22:10", 0, 0, 66))
	if r.Code != http.StatusCreated {
		t.Fatalf("upload into the subfolder: %d", r.Code)
	}
	other := w.bert.expect("POST", "/api/album/folders", `{"space":"PLAT","name":"Work"}`, http.StatusCreated)
	r = w.bert.upload("/api/items/"+field(other, "item", "id").(string)+"/attachments?name=desk.jpg", "application/octet-stream", exifJPEG(t, "2024:05:03 13:22:10", 0, 0, 68))
	if r.Code != http.StatusCreated {
		t.Fatalf("upload into the other folder: %d", r.Code)
	}

	got := w.vera.expect("PUT", "/api/album/folders/hidden", `{"folder":"`+w.folder+`","hidden":true}`, http.StatusOK)
	if got["hidden"] != true {
		t.Errorf("hidden %v", got)
	}
	if names := names(w.vera, "?order=taken&hidden=off"); len(names) != 1 || names[0] != "desk.jpg" {
		t.Errorf("vera's timeline %v", names)
	}
	only := field(w.vera.expect("GET", "/api/album?order=taken&hidden=only", "", http.StatusOK), "pictures").([]any)
	if len(only) != 2 || only[0].(map[string]any)["hiddenFolder"] != true || only[0].(map[string]any)["hidden"] != nil {
		t.Errorf("vera's hidden pictures %v", only)
	}
	if names := names(w.bert, "?order=taken&hidden=off"); len(names) != 3 {
		t.Errorf("bert's timeline lost vera's folder: %v", names)
	}
	folders := field(w.vera.expect("GET", "/api/album/folders?space=PLAT", "", http.StatusOK), "folders").([]any)
	marked := map[string]bool{}
	for _, f := range folders {
		marked[f.(map[string]any)["name"].(string)] = f.(map[string]any)["hidden"] == true
	}
	if !marked["Holidays"] || marked["Work"] {
		t.Errorf("the folder listing %v", marked)
	}
	list := field(w.vera.expect("GET", "/api/album/hidden/folders", "", http.StatusOK), "folders").([]any)
	if len(list) != 1 || list[0].(map[string]any)["name"] != "Holidays" {
		t.Errorf("hidden folders %v", list)
	}
	if list := field(w.bert.expect("GET", "/api/album/hidden/folders", "", http.StatusOK), "folders").([]any); len(list) != 0 {
		t.Errorf("bert has vera's hidden folders: %v", list)
	}
	// Only a readable folder, and only a folder.
	w.carla.expect("PUT", "/api/album/folders/hidden", `{"folder":"`+w.folder+`","hidden":true}`, http.StatusNotFound)
	page := w.bert.expect("POST", "/api/items", `{"space":"PLAT","type":"task","title":"A task","properties":{"priority":"low"}}`, http.StatusCreated)
	w.vera.expect("PUT", "/api/album/folders/hidden", `{"folder":"`+field(page, "item", "id").(string)+`","hidden":true}`, http.StatusBadRequest)

	w.vera.expect("PUT", "/api/album/folders/hidden", `{"folder":"`+w.folder+`","hidden":false}`, http.StatusOK)
	if names := names(w.vera, "?order=taken&hidden=off"); len(names) != 3 {
		t.Errorf("shown again: %v", names)
	}
}
