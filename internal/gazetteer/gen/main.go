// Gen converts the list of places GeoNames publishes into the compact
// form the gazetteer embeds (ADR-draft-places-by-town). Fetch
// cities1000.zip, unpacked, and admin1CodesASCII.txt from
// https://download.geonames.org/export/dump/, then:
//
//	go run ./internal/gazetteer/gen -cities cities1000.txt -admin1 admin1CodesASCII.txt -out internal/gazetteer/places.gz
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/dbuchs7/orbithek/internal/gazetteer"
)

func main() {
	cities := flag.String("cities", "cities1000.txt", "the places, from GeoNames")
	admin1 := flag.String("admin1", "admin1CodesASCII.txt", "the names of the regions, from GeoNames")
	out := flag.String("out", "places.gz", "where the compact form is written")
	flag.Parse()
	if err := run(*cities, *admin1, *out); err != nil {
		fmt.Fprintln(os.Stderr, "gen:", err)
		os.Exit(1)
	}
}

func run(cities, admin1, out string) error {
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
	f, err := os.Create(out)
	if err != nil {
		return err
	}
	if err := gazetteer.Write(f, l); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	fmt.Printf("%d places, %d regions\n", len(l.Entries), len(l.Regions))
	return nil
}
