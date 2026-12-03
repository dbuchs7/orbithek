package gazetteer

import (
	"bytes"
	"compress/gzip"
	"os"
	"strings"
	"testing"
)

// list is a small gazetteer around Bern and at the date line.
func list() List {
	return List{
		Date:    "2026-12-03",
		Regions: map[string]string{"CH.BE": "Bern", "FJ.03": "Northern", "FJ.01": "Central"},
		Entries: []Entry{
			{Name: "Bern", Lat: 4694798, Lon: 744744, Country: "CH", Region: "BE", Population: 121631},
			{Name: "Köniz", Lat: 4692448, Lon: 741773, Country: "CH", Region: "BE", Population: 37196},
			{Name: "Ostermundigen", Lat: 4695634, Lon: 748705, Country: "CH", Region: "BE", Population: 17000},
			{Name: "Naselesele", Lat: -1640000, Lon: 17990000, Country: "FJ", Region: "03", Population: 1200},
			{Name: "Lovonivonu", Lat: -1680000, Lon: -17996000, Country: "FJ", Region: "03", Population: 1100},
		},
	}
}

// TestATownIsNamedByTheTownItLiesIn: a point within a town's spread is
// named by the town with the most people whose spread reaches it, even
// where a smaller place lies nearer; a point outside every spread by the
// nearest place within reach; a point beyond reach, or no point, by none
// (ADR-0293).
func TestATownIsNamedByTheTownItLiesIn(t *testing.T) {
	x := newIndex(list())
	for _, c := range []struct {
		lat, lon float64
		want     string
	}{
		{46.948, 7.4474, "CH/BE/Bern"},
		// Nearer to Ostermundigen's point, but within Bern's spread.
		{46.952, 7.470, "CH/BE/Bern"},
		// Beyond every spread: the nearest place.
		{46.96, 7.52, "CH/BE/Ostermundigen"},
		{46.88, 7.40, "CH/BE/Köniz"},
		// Across the date line.
		{-16.42, -179.95, "FJ/03/Naselesele"},
		{-16.80, 179.99, "FJ/03/Lovonivonu"},
		// Beyond reach of every place, or no point; near the pole every
		// cell of the latitude is searched.
		{46.0, 9.5, ""},
		{89.5, 10, ""},
		{91, 0, ""},
		{0, 181, ""},
	} {
		got, ok := x.nearest(c.lat, c.lon)
		if ok != (c.want != "") || got.Key != c.want {
			t.Errorf("%v, %v: %+v %v, want %q", c.lat, c.lon, got, ok, c.want)
		}
	}
	got, _ := x.nearest(46.948, 7.4474)
	if got != (Town{Name: "Bern", Region: "Bern", Country: "CH", Key: "CH/BE/Bern"}) {
		t.Errorf("Bern: %+v", got)
	}
}

// TestTheCompactFormKeepsTheList: what Write writes Read reads back, the
// places ordered by latitude; what is not the compact form is refused.
func TestTheCompactFormKeepsTheList(t *testing.T) {
	var buf bytes.Buffer
	if err := Write(&buf, list()); err != nil {
		t.Fatal(err)
	}
	l, err := Read(bytes.NewReader(buf.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	if len(l.Entries) != 5 || len(l.Regions) != 3 || l.Regions["CH.BE"] != "Bern" || l.Date != "2026-12-03" {
		t.Fatalf("read %+v", l)
	}
	if l.Entries[0].Name != "Lovonivonu" || l.Entries[4] != list().Entries[2] {
		t.Errorf("order %+v", l.Entries)
	}
	if err := Write(&bytes.Buffer{}, List{Date: "2026-12-03", Entries: []Entry{{Name: "Nowhere", Country: "X"}}}); err == nil {
		t.Error("a country of one letter was written")
	}
	for _, d := range []string{"", "3.12.2026", "2026-12-3"} {
		if err := Write(&bytes.Buffer{}, List{Date: d}); err == nil {
			t.Errorf("a list dated %q was written", d)
		}
	}
	gz := func(s string) []byte {
		var b bytes.Buffer
		z := gzip.NewWriter(&b)
		z.Write([]byte(s))
		z.Close()
		return b.Bytes()
	}
	for name, bad := range map[string][]byte{
		"no gzip":   []byte("plain"),
		"no magic":  gz("something else entirely"),
		"truncated": buf.Bytes()[:buf.Len()/2],
		"no date":   gz(magic + "yesterday!\x00\x00"),
		"too many":  gz(magic + "2026-12-03\x00\xff\xff\xff\xff\x0f"),
		"no point":  gz(magic + "2026-12-03\x00\x01\x80\xd0\xac\xf3\x0e\x00CH\x00\x01A\x00"),
		"long name": gz(magic + "2026-12-03\x00\x01\x00\x00CH\x00\xff\x7f"),
	} {
		if _, err := Read(bytes.NewReader(bad)); err == nil {
			t.Errorf("%s was read", name)
		}
	}
}

// TestGeoNamesListsAreConverted: places are read from the columns of
// GeoNames' list, sections of towns and abandoned places are left out,
// and regions are named.
func TestGeoNamesListsAreConverted(t *testing.T) {
	row := func(name, lat, lon, code, cc, admin1, pop string) string {
		return strings.Join([]string{"1", name, name, "", lat, lon, "P", code, cc, "", admin1, "", "", "", pop, "", "500", "Europe/Zurich", "2026-01-01"}, "\t")
	}
	cities := strings.Join([]string{
		row("Bern", "46.94809", "7.44744", "PPLC", "CH", "BE", "121631"),
		row("Bern (Länggasse)", "46.95", "7.43", "PPLX", "CH", "BE", "10000"),
		row("Old Mill", "46.9", "7.4", "PPLQ", "CH", "BE", "0"),
		row("", "46.9", "7.4", "PPL", "CH", "BE", "0"),
		row("Nowhere", "x", "7.4", "PPL", "CH", "BE", "0"),
		row("Far", "95", "7.4", "PPL", "CH", "BE", "0"),
		row("Mystery", "46.9", "7.4", "PPL", "CHE", "BE", "0"),
		"too\tfew\tcolumns",
		row("Köniz", "46.92448", "7.41773", "PPLA3", "ch", "BE", "unknown"),
	}, "\n")
	regions := "CH.BE\tBern\tBern\t2661551\nCH.ZH\t  \tZurich\t1\n"
	l, err := FromGeoNames(strings.NewReader(cities), strings.NewReader(regions))
	if err != nil {
		t.Fatal(err)
	}
	if len(l.Entries) != 2 || l.Entries[0] != (Entry{Name: "Bern", Lat: 4694809, Lon: 744744, Country: "CH", Region: "BE", Population: 121631}) ||
		l.Entries[1] != (Entry{Name: "Köniz", Lat: 4692448, Lon: 741773, Country: "CH", Region: "BE"}) {
		t.Errorf("places %+v", l.Entries)
	}
	if len(l.Regions) != 1 || l.Regions["CH.BE"] != "Bern" {
		t.Errorf("regions %v", l.Regions)
	}
}

// TestTheEmbeddedListNamesTowns: the list the binary carries names the
// towns of a few well-known points, cities rather than their suburbs, and
// nothing at sea.
func TestTheEmbeddedListNamesTowns(t *testing.T) {
	for _, c := range []struct {
		lat, lon      float64
		name, country string
	}{
		{47.3769, 8.5417, "Zürich", "CH"},
		{46.6863, 7.8632, "Interlaken", "CH"},
		{48.8584, 2.2945, "Paris", "FR"},
		{40.7580, -73.9855, "New York City", "US"},
		{51.5007, -0.1246, "London", "GB"},
		{0, -30, "", ""},
	} {
		got, ok := Nearest(c.lat, c.lon)
		if ok != (c.name != "") || got.Name != c.name || got.Country != c.country {
			t.Errorf("%v, %v: %+v %v", c.lat, c.lon, got, ok)
		}
	}
}

// TestTheNoticeNamesTheEmbeddedListsDate: THIRD_PARTY_NOTICES.md names the
// day the embedded list was fetched from GeoNames, as its licence asks to
// say which data are used; the workflow Gazetteer changes both together
// (ADR-draft-the-gazetteer-is-checked-at-every-release).
func TestTheNoticeNamesTheEmbeddedListsDate(t *testing.T) {
	l, err := Read(bytes.NewReader(embedded))
	if err != nil {
		t.Fatal(err)
	}
	notice, err := os.ReadFile("../../THIRD_PARTY_NOTICES.md")
	if err != nil {
		t.Fatal(err)
	}
	if want := "`admin1CodesASCII.txt` of " + l.Date + ","; !strings.Contains(string(notice), want) {
		t.Errorf("THIRD_PARTY_NOTICES.md does not name the list's date: want %q", want)
	}
}
