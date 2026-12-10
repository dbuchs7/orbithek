package server

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/dbuchs7/orbithek/internal/photo"
)

// withAlbumLinks turns the links to album folders on, as OT_ALBUM_LINKS=on
// does.
func withAlbumLinks(d *Deps) { d.AlbumLinks = true }

// secretOf is the secret in a link's address.
func secretOf(t *testing.T, made map[string]any) string {
	t.Helper()
	url, _ := made["url"].(string)
	i := strings.Index(url, "/s/otalb_")
	if i < 0 {
		t.Fatalf("no address with a secret: %v", made)
	}
	return url[i+3:]
}

// TestLinksAreOffUnlessTurnedOn: without OT_ALBUM_LINKS no link is made
// and no address opens anything, as an unknown one (ADR-0295).
func TestLinksAreOffUnlessTurnedOn(t *testing.T) {
	w := newPhotoWorld(t)
	w.bert.expect("POST", "/api/album/links", `{"target":"`+w.folder+`"}`, http.StatusForbidden)
	if a := w.bert.expect("GET", "/api/album/links", "", http.StatusOK); a["enabled"] != false {
		t.Errorf("links are on: %v", a)
	}
	anon := &client{t: t, h: w.admin.h}
	for _, p := range []string{"/s/otalb_x", "/api/public/album/otalb_x", "/api/public/album/otalb_x/00112233445566778899aabbccddeeff/thumbnail", "/api/public/album/otalb_x/00112233445566778899aabbccddeeff/original"} {
		if rec := anon.do("GET", p, ""); rec.Code != http.StatusNotFound {
			t.Errorf("%s: %d", p, rec.Code)
		}
	}
	anon.expect("POST", "/api/public/album/otalb_x/unlock", `{"password":"anything"}`, http.StatusNotFound)
}

// TestALinkShowsAFoldersPicturesAndNothingElse: who may edit a folder
// makes a link to it; whoever holds its address sees its pictures without
// signing in, made anew so they tell nothing about themselves, their
// files only where the link allows it and then without place and camera,
// and no name, key, label or place. Its maker and administrators end it,
// and it ends with its folder and with its maker's rights (ADR-0295).
func TestALinkShowsAFoldersPicturesAndNothingElse(t *testing.T) {
	w := newPhotoWorld(t, withAlbumLinks)
	lake := w.put(t, "lake-at-home.jpg", exifJPEG(t, "2024:05:01 13:22:10", 46.6863, 7.8632, 64))
	w.put(t, "hill.jpg", exifJPEG(t, "2024:05:02 13:22:10", 0, 0, 66))
	w.bert.expect("PUT", "/api/items/"+w.folder+"/attachments/"+lake["id"].(string)+"/labels", `{"labels":["family"]}`, http.StatusOK)

	// Only who may edit the folder makes a link, to a folder or collection.
	w.vera.expect("POST", "/api/album/links", `{"target":"`+w.folder+`"}`, http.StatusForbidden)
	w.carla.expect("POST", "/api/album/links", `{"target":"`+w.folder+`"}`, http.StatusNotFound)
	task := w.bert.expect("POST", "/api/items", `{"space":"PLAT","type":"task","title":"A task","properties":{"priority":"low"}}`, http.StatusCreated)
	w.bert.expect("POST", "/api/album/links", `{"target":"`+field(task, "item", "id").(string)+`"}`, http.StatusBadRequest)
	w.bert.expect("POST", "/api/album/links", `{"target":"`+w.folder+`","days":400}`, http.StatusBadRequest)

	made := w.bert.expect("POST", "/api/album/links", `{"target":"`+w.folder+`","originals":true}`, http.StatusCreated)
	secret := secretOf(t, made)
	link := made["link"].(map[string]any)
	if link["name"] != "Holidays" || link["mine"] != true || link["owner"] != "bert" || link["originals"] != true || link["password"] != false {
		t.Errorf("the link %v", link)
	}
	if strings.Contains(mustJSON(t, link), secret) {
		t.Error("the link tells its secret again")
	}

	anon := &client{t: t, h: w.admin.h}
	page := anon.do("GET", "/s/"+secret, "")
	if page.Code != http.StatusOK || !strings.Contains(page.Body.String(), "/assets/linkpage.js") || page.Header().Get("X-Robots-Tag") == "" {
		t.Fatalf("the page: %d %v", page.Code, page.Header())
	}
	rec := anon.do("GET", "/api/public/album/"+secret, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("the listing: %d %s", rec.Code, rec.Body)
	}
	for _, private := range []string{"lake-at-home", "hill.jpg", w.folderKey, w.folder, "family", "46.68", "bert", "2024-05"} {
		if strings.Contains(rec.Body.String(), private) {
			t.Errorf("the listing gives %q away: %s", private, rec.Body)
		}
	}
	var album struct {
		Name     string
		Total    int
		Pictures []struct {
			ID       string
			Original bool
		}
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &album)
	if album.Name != "Holidays" || album.Total != 2 || len(album.Pictures) != 2 || !album.Pictures[0].Original {
		t.Fatalf("the album %+v", album)
	}
	file := "/api/public/album/" + secret + "/" + lake["id"].(string)
	thumb := anon.do("GET", file+"/thumbnail", "")
	if thumb.Code != http.StatusOK || thumb.Header().Get("Content-Type") != "image/jpeg" || bytes.Contains(thumb.Body.Bytes(), []byte("Exif")) {
		t.Errorf("the thumbnail: %d %s", thumb.Code, thumb.Header().Get("Content-Type"))
	}
	anon.expect("GET", file+"/thumbnail?edge=7", "", http.StatusBadRequest)
	original := anon.do("GET", file+"/original", "")
	if original.Code != http.StatusOK {
		t.Fatalf("the original: %d %s", original.Code, original.Body)
	}
	if m := photo.Read(bytes.NewReader(original.Body.Bytes()), "image/jpeg"); m.Lat != nil || m.Lon != nil || m.Taken != "2024-05-01T13:22:10" {
		t.Errorf("the original tells %+v", m)
	}
	if d := original.Header().Get("Content-Disposition"); !strings.Contains(d, `filename="picture-`) || strings.Contains(d, "lake") {
		t.Errorf("the original is named %q", d)
	}
	// A file that is none of the link's, and an unknown link.
	anon.expect("GET", "/api/public/album/"+secret+"/00112233445566778899aabbccddeeff/thumbnail", "", http.StatusNotFound)
	anon.expect("GET", "/api/public/album/otalb_unknown", "", http.StatusNotFound)
	anon.expect("GET", "/api/public/album/"+secret+"?limit=0", "", http.StatusBadRequest)
	if next := field(anon.expect("GET", "/api/public/album/"+secret+"?limit=1", "", http.StatusOK), "next"); next != 1.0 {
		t.Errorf("paging: next %v", next)
	}

	// A link without originals gives none.
	plain := secretOf(t, w.bert.expect("POST", "/api/album/links", `{"target":"`+w.folder+`","name":"No files","days":3}`, http.StatusCreated))
	anon.expect("GET", "/api/public/album/"+plain+"/"+lake["id"].(string)+"/original", "", http.StatusNotFound)
	anon.expect("GET", "/api/public/album/"+plain+"/"+lake["id"].(string)+"/thumbnail", "", http.StatusOK)

	// Who sees which links.
	if own := field(w.bert.expect("GET", "/api/album/links", "", http.StatusOK), "links").([]any); len(own) != 2 {
		t.Errorf("bert's links %v", own)
	}
	if of := field(w.admin.expect("GET", "/api/album/links?target="+w.folder, "", http.StatusOK), "links").([]any); len(of) != 2 || of[0].(map[string]any)["mine"] != false {
		t.Errorf("the folder's links for another editor %v", of)
	}
	w.vera.expect("GET", "/api/album/links?target="+w.folder, "", http.StatusForbidden)
	w.bert.expect("GET", "/api/album/links?all=1", "", http.StatusForbidden)
	if all := field(w.admin.expect("GET", "/api/album/links?all=1", "", http.StatusOK), "links").([]any); len(all) != 2 {
		t.Errorf("every link %v", all)
	}
	if none := field(w.vera.expect("GET", "/api/album/links", "", http.StatusOK), "links").([]any); len(none) != 0 {
		t.Errorf("vera has links %v", none)
	}

	// Its maker ends it, administrators too, nobody else.
	id := link["id"].(string)
	w.vera.expect("DELETE", "/api/album/links/"+id, "", http.StatusNotFound)
	w.admin.expect("DELETE", "/api/album/links/"+id, "", http.StatusNoContent)
	anon.expect("GET", "/api/public/album/"+secret, "", http.StatusNotFound)
	if rec := anon.do("GET", "/s/"+secret, ""); rec.Code != http.StatusNotFound {
		t.Errorf("the page of an ended link: %d", rec.Code)
	}
	w.admin.expect("DELETE", "/api/album/links/"+id, "", http.StatusNotFound)

	// A link shows nothing once its maker no longer reads the folder, and
	// shows it again when they do.
	anon.expect("GET", "/api/public/album/"+plain, "", http.StatusOK)
	w.admin.expect("DELETE", "/api/spaces/PLAT/roles/"+w.ids["bert"], "", http.StatusNoContent)
	anon.expect("GET", "/api/public/album/"+plain, "", http.StatusNotFound)
	anon.expect("GET", "/api/public/album/"+plain+"/"+lake["id"].(string)+"/thumbnail", "", http.StatusNotFound)
	w.admin.expect("PUT", "/api/spaces/PLAT/roles/"+w.ids["bert"], `{"role":"editor"}`, http.StatusNoContent)
	anon.expect("GET", "/api/public/album/"+plain, "", http.StatusOK)

	// A folder in the trash ends its links, also once it is restored.
	w.bert.expect("POST", "/api/items/"+w.folder+"/trash", "", http.StatusOK)
	anon.expect("GET", "/api/public/album/"+plain, "", http.StatusNotFound)
	w.bert.expect("POST", "/api/items/"+w.folder+"/restore", "", http.StatusOK)
	anon.expect("GET", "/api/public/album/"+plain, "", http.StatusNotFound)
	if left := field(w.admin.expect("GET", "/api/album/links?all=1", "", http.StatusOK), "links").([]any); len(left) != 0 {
		t.Errorf("links after the folder was in the trash: %v", left)
	}
}

// TestALinkWithAPasswordAsksForIt: a link with a password answers 401
// until its password is given, then keeps the proof as a cookie of the
// link alone; wrong passwords are refused.
func TestALinkWithAPasswordAsksForIt(t *testing.T) {
	w := newPhotoWorld(t, withAlbumLinks)
	lake := w.put(t, "lake.jpg", exifJPEG(t, "2024:05:01 13:22:10", 0, 0, 64))
	w.bert.expect("POST", "/api/album/links", `{"target":"`+w.folder+`","password":"abc"}`, http.StatusBadRequest)
	made := w.bert.expect("POST", "/api/album/links", `{"target":"`+w.folder+`","password":"open sesame"}`, http.StatusCreated)
	secret := secretOf(t, made)
	if field(made, "link", "password") != true {
		t.Errorf("the link does not say it has a password: %v", made)
	}
	anon := &client{t: t, h: w.admin.h}
	if rec := anon.do("GET", "/s/"+secret, ""); rec.Code != http.StatusOK {
		t.Errorf("the page of a link with a password: %d", rec.Code)
	}
	if a := anon.expect("GET", "/api/public/album/"+secret, "", http.StatusUnauthorized); a["password"] != true {
		t.Errorf("without the password: %v", a)
	}
	thumb := "/api/public/album/" + secret + "/" + lake["id"].(string) + "/thumbnail"
	anon.expect("GET", thumb, "", http.StatusUnauthorized)
	anon.expect("POST", "/api/public/album/"+secret+"/unlock", `{"password":""}`, http.StatusBadRequest)
	anon.expect("POST", "/api/public/album/"+secret+"/unlock", `{"password":"wrong one"}`, http.StatusUnauthorized)
	rec := anon.do("POST", "/api/public/album/"+secret+"/unlock", `{"password":"open sesame"}`)
	if rec.Code != http.StatusNoContent || len(rec.Result().Cookies()) != 1 {
		t.Fatalf("the right password: %d %v", rec.Code, rec.Result().Cookies())
	}
	c := rec.Result().Cookies()[0]
	if !c.HttpOnly || c.SameSite != http.SameSiteStrictMode || c.Path != "/api/public/album/"+secret || c.MaxAge <= 0 {
		t.Errorf("the cookie %+v", c)
	}
	anon.cookie = c
	anon.expect("GET", "/api/public/album/"+secret, "", http.StatusOK)
	anon.expect("GET", thumb, "", http.StatusOK)
	// The proof of one link opens no other.
	other := secretOf(t, w.bert.expect("POST", "/api/album/links", `{"target":"`+w.folder+`","password":"another one"}`, http.StatusCreated))
	anon.expect("GET", "/api/public/album/"+other, "", http.StatusUnauthorized)
}

// TestALinkNeverShowsAProtectedPicture: a link to a collection shows the
// labelled pictures its maker reads, but never one a protection covers,
// though its maker reads that too (ADR-0160, ADR-0295).
func TestALinkNeverShowsAProtectedPicture(t *testing.T) {
	w := newPhotoWorld(t, withAlbumLinks)
	open := w.put(t, "open.jpg", exifJPEG(t, "2024:05:01 13:22:10", 0, 0, 64))
	w.bert.expect("PUT", "/api/items/"+w.folder+"/attachments/"+open["id"].(string)+"/labels", `{"labels":["show"]}`, http.StatusOK)
	it := w.bert.expect("POST", "/api/items", `{"space":"PLAT","type":"task","title":"Budget","properties":{"priority":"low"}}`, http.StatusCreated)
	path := "/api/items/" + field(it, "item", "key").(string)
	rec := w.bert.upload(path+"/attachments?name=plan.jpg", "application/octet-stream", exifJPEG(t, "2024:05:03 13:22:10", 0, 0, 70))
	if rec.Code != http.StatusCreated {
		t.Fatalf("upload: %d %s", rec.Code, rec.Body)
	}
	var up struct{ Attachment attachmentJSON }
	_ = json.Unmarshal(rec.Body.Bytes(), &up)
	plan := string(up.Attachment.ID)
	w.bert.expect("PUT", path+"/attachments/"+plan+"/labels", `{"labels":["show"]}`, http.StatusOK)
	w.bert.expect("PUT", path+"/body", fmt.Sprintf(`{"blocks":[{"kind":"heading","level":1,"text":"Plan"},{"kind":"image","ref":%q,"text":"The plan"},{"kind":"paragraph","text":"Open to all."}]}`, plan), http.StatusOK)

	c := w.bert.expect("POST", "/api/album/collections", `{"space":"PLAT","name":"To show","labels":["show"]}`, http.StatusCreated)
	secret := secretOf(t, w.bert.expect("POST", "/api/album/links", `{"target":"`+field(c, "item", "id").(string)+`","originals":true}`, http.StatusCreated))
	anon := &client{t: t, h: w.admin.h}
	if n := field(anon.expect("GET", "/api/public/album/"+secret, "", http.StatusOK), "total"); n != 2.0 {
		t.Fatalf("before the protection: %v pictures", n)
	}
	w.bert.expect("POST", path+"/secrets", `{"fromBlock":0,"toBlock":1}`, http.StatusOK)
	// bert still reads it in the album, the link shows it to nobody.
	if got := names(w.bert, "?collection="+field(c, "item", "id").(string)); len(got) != 2 {
		t.Fatalf("bert's collection %v", got)
	}
	a := anon.expect("GET", "/api/public/album/"+secret, "", http.StatusOK)
	if a["total"] != 1.0 || strings.Contains(mustJSON(t, a), plan) {
		t.Errorf("the link shows a protected picture: %v", a)
	}
	anon.expect("GET", "/api/public/album/"+secret+"/"+plan+"/thumbnail", "", http.StatusNotFound)
	anon.expect("GET", "/api/public/album/"+secret+"/"+plan+"/original", "", http.StatusNotFound)
}
