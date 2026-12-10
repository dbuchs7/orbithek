package gazetteer

import (
	"bytes"
	"compress/gzip"
	"fmt"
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
	if got.Name != "Bern" || got.Region != "Bern" || got.Country != "CH" || got.Key != "CH/BE/Bern" || got.RegionKey != "CH/BE" {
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
	if l.Entries[0].Name != "Lovonivonu" || !same(l.Entries[4], list().Entries[2]) {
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
	if len(l.Entries) != 2 || !same(l.Entries[0], Entry{Name: "Bern", Lat: 4694809, Lon: 744744, Country: "CH", Region: "BE", Population: 121631}) ||
		!same(l.Entries[1], Entry{Name: "Köniz", Lat: 4692448, Lon: 741773, Country: "CH", Region: "BE"}) {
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
// (ADR-0296).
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

// TestTownsAreNamedInTheReadersLanguage: names in other languages are
// written and read back with the list, a town and its region are named
// in a language of Languages, their own names where the list holds none,
// and every name is offered to the search; ReadNames takes the preferred
// name of a language, else the first that is neither colloquial nor
// historic (ADR-draft-places-in-the-readers-language).
func TestTownsAreNamedInTheReadersLanguage(t *testing.T) {
	cities := strings.Join([]string{
		strings.Join([]string{"2661552", "Bern", "", "", "46.94809", "7.44744", "P", "PPLC", "CH", "", "BE", "", "", "", "121631", "", "", "", ""}, "\t"),
		strings.Join([]string{"2660718", "Fribourg", "", "", "46.80237", "7.15128", "P", "PPLA", "CH", "", "FR", "", "", "", "38365", "", "", "", ""}, "\t"),
		strings.Join([]string{"7", "Hamlet", "", "", "46.9", "7.3", "P", "PPL", "CH", "", "BE", "", "", "", "1200", "", "", "", ""}, "\t"),
	}, "\n")
	regions := "CH.BE\tBern\tBern\t2661551\nCH.FR\tFribourg\tFribourg\t2660717\n"
	alternate := strings.Join([]string{
		"1\t2661552\tfr\tBerne\t1\t\t\t\t\t",
		"2\t2661552\tit\tBerna\t\t\t\t\t\t",
		"3\t2661552\tde\tBärn\t\t\t1\t\t\t",
		"4\t2661552\ten\tBern\t\t\t\t\t\t",
		"5\t2660718\tde\tFreiburg im Üechtland\t\t\t\t\t\t",
		"6\t2660718\tde\tFreiburg\t1\t1\t\t\t\t",
		"7\t2660718\tit\tFriborgo\t\t\t\t1\t\t",
		"8\t2660718\tes\tFriburgo\t\t\t\t\t\t",
		"9\t2660717\tde\tFreiburg\t\t\t\t\t\t",
		"10\t7\tde\tWeiler\t\t\t\t\t\t",
		"11\t2661552\tlink\thttps://en.wikipedia.org/wiki/Bern\t\t\t\t\t\t",
		"short",
	}, "\n")
	l, err := FromGeoNames(strings.NewReader(cities), strings.NewReader(regions))
	if err != nil {
		t.Fatal(err)
	}
	if err := l.ReadNames(strings.NewReader(alternate)); err != nil {
		t.Fatal(err)
	}
	l.Date = "2026-12-10"
	var buf bytes.Buffer
	if err := Write(&buf, l); err != nil {
		t.Fatal(err)
	}
	back, err := Read(bytes.NewReader(buf.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]map[string]string{}
	for _, e := range back.Entries {
		names[e.Name] = e.Names
	}
	if fmt.Sprint(names["Bern"]) != "map[fr:Berne it:Berna]" || fmt.Sprint(names["Fribourg"]) != "map[de:Freiburg]" || names["Hamlet"] != nil {
		t.Errorf("names %v", names)
	}
	if fmt.Sprint(back.RegionNames) != "map[CH.FR:map[de:Freiburg]]" {
		t.Errorf("region names %v", back.RegionNames)
	}
	x := newIndex(back)
	town, ok := x.nearest(46.8024, 7.1513)
	if !ok || town.Key != "CH/FR/Fribourg" {
		t.Fatalf("Fribourg: %+v", town)
	}
	if de := town.In("de"); de.Name != "Freiburg" || de.Region != "Freiburg" || de.Key != "CH/FR/Fribourg" {
		t.Errorf("in German %+v", de)
	}
	if fr := town.In("fr"); fr.Name != "Fribourg" || fr.Region != "Fribourg" {
		t.Errorf("in French %+v", fr)
	}
	if all := strings.Join(town.AllNames(), " "); !strings.Contains(all, "Freiburg") || !strings.Contains(all, "Fribourg") {
		t.Errorf("all names %q", all)
	}
	// A broken list of names is refused.
	if _, err := Read(bytes.NewReader(gzipped(magic + "2026-12-10\x01\x05CH.BE\x04Bern\x09"))); err == nil {
		t.Error("too many names were read")
	}
	if _, err := Read(bytes.NewReader(gzipped(magic + "2026-12-10\x01\x05CH.BE\x04Bern\x01\x09\x01x"))); err == nil {
		t.Error("a name of no language was read")
	}
}

// TestTheEmbeddedListTellsItsDate: the date is read from the list's head.
func TestTheEmbeddedListTellsItsDate(t *testing.T) {
	l, err := Read(bytes.NewReader(embedded))
	if err != nil {
		t.Fatal(err)
	}
	if d := Date(); d == "" || d != l.Date {
		t.Errorf("date %q, list %q", d, l.Date)
	}
}

func gzipped(s string) []byte {
	var b bytes.Buffer
	z := gzip.NewWriter(&b)
	z.Write([]byte(s))
	z.Close()
	return b.Bytes()
}

// same compares two places as the list writes them.
func same(a, b Entry) bool {
	return a.Name == b.Name && a.Lat == b.Lat && a.Lon == b.Lon && a.Country == b.Country && a.Region == b.Region && a.Population == b.Population && fmt.Sprint(a.Names) == fmt.Sprint(b.Names)
}
