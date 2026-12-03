package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dbuchs7/orbithek/internal/gazetteer"
)

// TestGenWritesTheCompactForm: gen reads GeoNames' two files and writes
// the compact form the gazetteer reads; a file missing is an error.
func TestGenWritesTheCompactForm(t *testing.T) {
	dir := t.TempDir()
	cities := filepath.Join(dir, "cities1000.txt")
	admin1 := filepath.Join(dir, "admin1CodesASCII.txt")
	out := filepath.Join(dir, "places.gz")
	row := strings.Join([]string{"1", "Bern", "Bern", "", "46.94809", "7.44744", "P", "PPLC", "CH", "", "BE", "", "", "", "121631", "", "", "", ""}, "\t")
	os.WriteFile(cities, []byte(row+"\n"), 0o600)
	os.WriteFile(admin1, []byte("CH.BE\tBern\tBern\t1\n"), 0o600)
	if err := run(cities, admin1, out); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(out)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	l, err := gazetteer.Read(f)
	if err != nil || len(l.Entries) != 1 || l.Regions["CH.BE"] != "Bern" {
		t.Fatalf("%+v %v", l, err)
	}
	if err := run(filepath.Join(dir, "none"), admin1, out); err == nil {
		t.Error("a missing list was read")
	}
	if err := run(cities, filepath.Join(dir, "none"), out); err == nil {
		t.Error("missing regions were read")
	}
	if err := run(cities, admin1, filepath.Join(dir, "no", "such", "dir")); err == nil {
		t.Error("written where no directory is")
	}
}
