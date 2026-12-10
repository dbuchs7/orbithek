package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/dbuchs7/orbithek/internal/gazetteer"
)

// geonames writes GeoNames' two files with n places into dir.
func geonames(t *testing.T, dir string, n int) (cities, admin1 string) {
	t.Helper()
	var rows []string
	for i := range n {
		rows = append(rows, strings.Join([]string{"1", "Town" + string(rune('A'+i%26)), "", "", "46.9", "7.4", "P", "PPL", "CH", "", "BE", "", "", "", "1000", "", "", "", ""}, "\t"))
	}
	cities = filepath.Join(dir, "cities1000.txt")
	admin1 = filepath.Join(dir, "admin1CodesASCII.txt")
	os.WriteFile(cities, []byte(strings.Join(rows, "\n")+"\n"), 0o600)
	os.WriteFile(admin1, []byte("CH.BE\tBern\tBern\t1\n"), 0o600)
	return cities, admin1
}

// TestGenWritesTheCompactForm: gen reads GeoNames' two files and writes
// the compact form, dated, which the gazetteer reads; a file missing is an
// error, and a list much smaller than the one it would replace is refused
// with the old one left as it was.
func TestGenWritesTheCompactForm(t *testing.T) {
	dir := t.TempDir()
	cities, admin1 := geonames(t, dir, 20)
	out := filepath.Join(dir, "places.gz")
	var log bytes.Buffer
	if err := run(&log, cities, admin1, "", out, "2026-12-03"); err != nil {
		t.Fatal(err)
	}
	l, err := readList(out)
	if err != nil || len(l.Entries) != 20 || l.Regions["CH.BE"] != "Bern" || l.Date != "2026-12-03" {
		t.Fatalf("%+v %v", l, err)
	}
	if !strings.Contains(log.String(), "20 places, 1 regions, of 2026-12-03") {
		t.Errorf("log %q", log.String())
	}
	// Cut short: refused, the list stays.
	short, shortAdmin := geonames(t, t.TempDir(), 10)
	if err := run(&log, short, shortAdmin, "", out, "2026-12-04"); err == nil || !strings.Contains(err.Error(), "cut short") {
		t.Errorf("a list cut short: %v", err)
	}
	if l, _ := readList(out); len(l.Entries) != 20 || l.Date != "2026-12-03" {
		t.Errorf("the list was replaced: %+v", l)
	}
	// A list that cannot be read is replaced, and said so.
	os.WriteFile(out, []byte("not a list"), 0o600)
	log.Reset()
	if err := run(&log, short, shortAdmin, "", out, "2026-12-04"); err != nil || !strings.Contains(log.String(), "is not read") {
		t.Errorf("an unreadable list: %v %q", err, log.String())
	}
	if err := run(&log, cities, admin1, "", out, "someday"); err == nil {
		t.Error("a list without a day was written")
	}
	if err := run(&log, filepath.Join(dir, "none"), admin1, "", out, "2026-12-03"); err == nil {
		t.Error("a missing list was read")
	}
	if err := run(&log, cities, filepath.Join(dir, "none"), "", out, "2026-12-03"); err == nil {
		t.Error("missing regions were read")
	}
	if err := run(&log, cities, admin1, "", filepath.Join(dir, "no", "such", "dir"), "2026-12-03"); err == nil {
		t.Error("written where no directory is")
	}
	if err := run(&log, cities, admin1, filepath.Join(dir, "none"), out, "2026-12-03"); err == nil {
		t.Error("missing names were read")
	}
	// With names in other languages.
	alt := filepath.Join(dir, "alternateNamesV2.txt")
	os.WriteFile(alt, []byte("9\t1\tde\tBärn\t1\t\t\t\t\t\n"), 0o600)
	big, bigAdmin := geonames(t, t.TempDir(), 20)
	if err := run(&log, big, bigAdmin, alt, out, "2026-12-05"); err != nil {
		t.Fatal(err)
	}
}

// TestTheCheckTellsHowOldTheListIs: the check names the list's date and
// age, warns past -warn days in the form GitHub Actions shows and fails
// past -fail days; a list it cannot read fails.
func TestTheCheckTellsHowOldTheListIs(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "places.gz")
	f, _ := os.Create(out)
	gazetteer.Write(f, gazetteer.List{Date: "2026-01-01", Entries: []gazetteer.Entry{{Name: "Bern", Country: "CH", Region: "BE"}}})
	f.Close()
	day := func(s string) time.Time { d, _ := time.Parse(time.DateOnly, s); return d }
	for _, c := range []struct {
		today, want string
		fails       bool
	}{
		{"2026-02-01", "of 2026-01-01, 31 days old: 1 places", false},
		{"2026-05-01", "::warning title=List of places ageing::The list of places is 120 days old, more than 90.", false},
		{"2027-02-01", "::error title=List of places too old::The list of places is 396 days old, more than 365.", true},
	} {
		var log bytes.Buffer
		err := runCheck(&log, out, day(c.today), 90, 365)
		if (err != nil) != c.fails || !strings.Contains(log.String(), c.want) {
			t.Errorf("%s: %v %q", c.today, err, log.String())
		}
	}
	if err := runCheck(&bytes.Buffer{}, filepath.Join(dir, "none"), day("2026-02-01"), 90, 365); err == nil {
		t.Error("a missing list passed")
	}
	// The embedded list itself is checked by every release.
	if err := runCheck(&bytes.Buffer{}, "../places.gz", time.Now().UTC(), 100000, 100000); err != nil {
		t.Errorf("the embedded list: %v", err)
	}
}
