package photo

import (
	"bytes"
	"encoding/binary"
	"image/jpeg"
	"image/png"
	"testing"
)

// bare reports that a file tells nothing about itself beside its size.
func bare(t *testing.T, data []byte, kind string) {
	t.Helper()
	m := Read(bytes.NewReader(data), kind)
	if m.Lat != nil || m.Lon != nil || m.Taken != "" || m.Make != "" || m.Model != "" || m.Orientation > 1 {
		t.Errorf("%s still tells about itself: %+v", kind, m)
	}
	for _, left := range []string{"GPSLatitude", "Maker", "kept"} {
		if bytes.Contains(data, []byte(left)) {
			t.Errorf("%s still holds %q", kind, left)
		}
	}
}

// TestMetadataLeavesAPicture: a JPEG loses its Exif, XMP, IPTC and
// comments, a PNG its eXIf, text and time chunks, a WebP its EXIF and XMP
// chunks with their flags; each still decodes or tells its size, a time
// and a turn can be written into it again, and the input is not changed
// (ADR-0295).
func TestMetadataLeavesAPicture(t *testing.T) {
	in := jpegWith(encodeJPEG(t, testImage(32, 16)), exifAPP1(placeTIFF(binary.BigEndian)),
		segment(0xE1, append([]byte(xmpJPEG), xmpPacket...)), segment(0xED, []byte("Photoshop 3.0\x00kept")), segment(0xFE, []byte("kept")),
		segment(0xE2, []byte("ICC_PROFILE\x00colours")))
	keep := bytes.Clone(in)
	out := StripMetadata(in, "image/jpeg")
	if !bytes.Equal(in, keep) {
		t.Error("the input was changed")
	}
	bare(t, out, "image/jpeg")
	if !bytes.Contains(out, []byte("ICC_PROFILE\x00colours")) {
		t.Error("the colour profile was dropped")
	}
	if _, err := jpeg.Decode(bytes.NewReader(out)); err != nil {
		t.Errorf("the JPEG no longer decodes: %v", err)
	}
	again, ok := SetTaken(out, "image/jpeg", "2024-05-01T13:22:10", "")
	if !ok || Read(bytes.NewReader(again), "image/jpeg").Taken != "2024-05-01T13:22:10" {
		t.Error("the time could not be written into the bare JPEG")
	}
	if turned, ok := SetOrientation(again, "image/jpeg", 6); !ok || Read(bytes.NewReader(turned), "image/jpeg").Orientation != 6 {
		t.Error("the turn could not be written into the bare JPEG")
	}

	p := pngWith(encodePNG(t, testImage(8, 8)), false, chunk("eXIf", placeTIFF(binary.BigEndian)),
		chunk("iTXt", append([]byte(xmpPNG), append([]byte{0, 0, 0, 0}, xmpPacket...)...)), chunk("tEXt", []byte("Comment\x00kept")),
		chunk("tIME", []byte{7, 232, 5, 1, 13, 22, 10}))
	pout := StripMetadata(p, "image/png")
	bare(t, pout, "image/png")
	if _, err := png.Decode(bytes.NewReader(pout)); err != nil {
		t.Errorf("the PNG no longer decodes: %v", err)
	}

	head := vp8x(16, 8)
	head[0] |= 0x0C // EXIF and XMP follow
	w := webp(riffChunk("VP8X", head), riffChunk("VP8L", vp8l(16, 8)), riffChunk("EXIF", placeTIFF(binary.LittleEndian)), riffChunk("XMP ", []byte(xmpPacket)))
	wout := StripMetadata(w, "image/webp")
	bare(t, wout, "image/webp")
	if got := binary.LittleEndian.Uint32(wout[4:]); int(got) != len(wout)-8 {
		t.Errorf("the container says %d bytes, holds %d", got, len(wout)-8)
	}
	if wout[20]&0x0C != 0 {
		t.Error("the EXIF and XMP flags are still set")
	}
	if m := Read(bytes.NewReader(wout), "image/webp"); m.Width != 16 || m.Height != 8 {
		t.Errorf("size %dx%d", m.Width, m.Height)
	}
}

// TestStripMetadataLeavesWhatItCannotWalk: other formats and damaged files
// come back without a panic.
func TestStripMetadataLeavesWhatItCannotWalk(t *testing.T) {
	gif := encodeGIF(t, testImage(4, 4))
	if !bytes.Equal(StripMetadata(gif, "image/gif"), gif) {
		t.Error("a GIF changed")
	}
	plain := encodeJPEG(t, testImage(4, 4))
	if _, err := jpeg.Decode(bytes.NewReader(StripMetadata(plain, "image/jpeg"))); err != nil {
		t.Errorf("a plain JPEG no longer decodes: %v", err)
	}
	for _, bad := range [][]byte{nil, []byte("\xff\xd8"), []byte("\xff\xd8\xff\xe1\x00"), []byte("\xff\xd8\xff\xe1\xff\xff"), []byte("\x89PNG\r\n\x1a\n\x00\x00"),
		[]byte("\x89PNG\r\n\x1a\n\xff\xff\xff\xffeXIfabcdefgh"), []byte("RIFF\x00\x00\x00\x00WEBPEXIF\xff\xff\xff\x7f"), []byte("RIFF\x00\x00\x00\x00WEBP"), []byte("text")} {
		for _, kind := range []string{"image/jpeg", "image/png", "image/webp"} {
			StripMetadata(bad, kind)
		}
	}
}

func FuzzStripMetadata(f *testing.F) {
	f.Add([]byte("\xff\xd8\xff\xe1\x00\x08Exif\x00\x00\xff\xda"), "image/jpeg")
	f.Add([]byte("\x89PNG\r\n\x1a\n\x00\x00\x00\x00IEND\xae\x42\x60\x82"), "image/png")
	f.Add([]byte("RIFF\x04\x00\x00\x00WEBP"), "image/webp")
	f.Fuzz(func(t *testing.T, data []byte, kind string) {
		out := StripMetadata(data, kind)
		if len(out) > len(data) {
			t.Errorf("the bare file is larger: %d > %d", len(out), len(data))
		}
	})
}
