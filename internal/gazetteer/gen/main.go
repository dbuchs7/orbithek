// Gen converts the list of places GeoNames publishes into the compact
// form the gazetteer embeds (ADR-0293), and tells how old that list is
// (ADR-0296). The workflow
// Gazetteer fetches cities1000.zip, unpacked, and admin1CodesASCII.txt
// from https://download.geonames.org/export/dump/ and runs:
//
//	go run ./internal/gazetteer/gen -cities cities1000.txt -admin1 admin1CodesASCII.txt -alternate alternateNamesV2.txt -out internal/gazetteer/places.gz
//
// (alternateNamesV2.txt, from alternateNamesV2.zip, names larger towns and
// regions in more languages, ADR-draft-places-in-the-readers-language),
// which refuses a list much smaller than the one it replaces. Every
// release runs:
//
//	go run ./internal/gazetteer/gen -check internal/gazetteer/places.gz
//
// which names the list's date, warns when it is older than -warn days and
// fails when it is older than -fail days.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/dbuchs7/orbithek/internal/gazetteer"
)

// shrink is the share of the places of the list it replaces a new list
// must keep: GeoNames grows, so a list much smaller was cut short.
const shrink = 0.9

func main() {
	cities := flag.String("cities", "cities1000.txt", "the places, from GeoNames")
	admin1 := flag.String("admin1", "admin1CodesASCII.txt", "the names of the regions, from GeoNames")
	alternate := flag.String("alternate", "", "the names in other languages, from GeoNames' alternateNamesV2.txt; none when empty")
	out := flag.String("out", "places.gz", "where the compact form is written")
	date := flag.String("date", time.Now().UTC().Format(time.DateOnly), "the day GeoNames' files were fetched")
	check := flag.String("check", "", "tell how old this list is instead of converting one")
	warn := flag.Int("warn", 90, "with -check, warn when the list is older than this many days")
	fail := flag.Int("fail", 365, "with -check, fail when the list is older than this many days")
	flag.Parse()
	var err error
	if *check != "" {
		err = runCheck(os.Stdout, *check, time.Now().UTC(), *warn, *fail)
	} else {
		err = run(os.Stdout, *cities, *admin1, *alternate, *out, *date)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "gen:", err)
		os.Exit(1)
	}
}

func readList(path string) (gazetteer.List, error) {
	f, err := os.Open(path)
	if err != nil {
		return gazetteer.List{}, err
	}
	defer f.Close()
	return gazetteer.Read(f)
}

// run converts GeoNames' files into the compact form at out, dated date,
// with the names in other languages when alternate names a file. A list of fewer than shrink of the places of the list at out, if
// one is there, is refused and nothing is written.
func run(w io.Writer, cities, admin1, alternate, out, date string) error {
	c, err := os.Open(cities)
	if err != nil {
		return err
	}
	defer c.Close()
	a, err := os.Open(admin1)
	if err != nil {
		return err
	}
	defer a.Close()
	l, err := gazetteer.FromGeoNames(c, a)
	if err != nil {
		return err
	}
	l.Date = date
	if alternate != "" {
		n, err := os.Open(alternate)
		if err != nil {
			return err
		}
		err = l.ReadNames(n)
		n.Close()
		if err != nil {
			return err
		}
	}
	if old, err := readList(out); err == nil && float64(len(l.Entries)) < shrink*float64(len(old.Entries)) {
		return fmt.Errorf("the new list holds %d places, the one it would replace %d: the files were cut short", len(l.Entries), len(old.Entries))
	} else if err != nil && !errors.Is(err, os.ErrNotExist) {
		fmt.Fprintf(w, "the list at %s is not read (%v); it is replaced\n", out, err)
	}
	tmp := out + ".new"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	if err := gazetteer.Write(f, l); err != nil {
		f.Close()
		os.Remove(tmp)
		return err
	}
	if err := f.Close(); err != nil {
		os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, out); err != nil {
		return err
	}
	fmt.Fprintf(w, "%d places, %d regions, of %s\n", len(l.Entries), len(l.Regions), l.Date)
	return nil
}

// runCheck tells how old the list at path is on the day now: it names its
// date, warns in the form GitHub Actions shows when it is older than warn
// days, and fails when it is older than fail days.
func runCheck(w io.Writer, path string, now time.Time, warn, fail int) error {
	l, err := readList(path)
	if err != nil {
		return fmt.Errorf("the list of places at %s: %w", path, err)
	}
	day, err := time.Parse(time.DateOnly, l.Date)
	if err != nil {
		return fmt.Errorf("the list of places at %s has no date: %w", path, err)
	}
	age := int(now.Sub(day).Hours() / 24)
	fmt.Fprintf(w, "The list of places is of %s, %d days old: %d places, %d regions.\n", l.Date, age, len(l.Entries), len(l.Regions))
	renew := "Run the workflow Gazetteer on a branch and merge its pull request (ADR-0296)."
	switch {
	case age > fail:
		fmt.Fprintf(w, "::error title=List of places too old::The list of places is %d days old, more than %d. %s\n", age, fail, renew)
		return fmt.Errorf("the list of places is %d days old, more than %d", age, fail)
	case age > warn:
		fmt.Fprintf(w, "::warning title=List of places ageing::The list of places is %d days old, more than %d. %s\n", age, warn, renew)
	}
	return nil
}
