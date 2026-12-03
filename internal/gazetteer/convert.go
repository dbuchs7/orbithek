package gazetteer

import (
	"bufio"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
)

// leftOut are the GeoNames feature codes of populated places that name no
// town a photo was taken in: a section of a town (PPLX), and places
// abandoned, historical or destroyed (PPLQ, PPLH, PPLCH, PPLW).
var leftOut = map[string]bool{"PPLX": true, "PPLQ": true, "PPLH": true, "PPLCH": true, "PPLW": true}

// FromGeoNames reads the list as GeoNames publishes it: its places
// (cities1000.txt, one place per line in nineteen tab-separated columns,
// the population in the fifteenth)
// and the names of their regions (admin1CodesASCII.txt: code "CH.BE",
// name). A place without a name or a point, and one of leftOut, is left
// out.
func FromGeoNames(cities, admin1 io.Reader) (List, error) {
	l := List{Regions: map[string]string{}}
	rs := bufio.NewScanner(admin1)
	rs.Buffer(make([]byte, 64<<10), 1<<20)
	for rs.Scan() {
		f := strings.Split(rs.Text(), "\t")
		if len(f) >= 2 && f[0] != "" && strings.TrimSpace(f[1]) != "" {
			l.Regions[f[0]] = strings.TrimSpace(f[1])
		}
	}
	if err := rs.Err(); err != nil {
		return List{}, fmt.Errorf("regions: %w", err)
	}
	cs := bufio.NewScanner(cities)
	cs.Buffer(make([]byte, 64<<10), 16<<20)
	for cs.Scan() {
		f := strings.Split(cs.Text(), "\t")
		if len(f) < 15 || leftOut[f[7]] {
			continue
		}
		lat, errLat := strconv.ParseFloat(f[4], 64)
		lon, errLon := strconv.ParseFloat(f[5], 64)
		name := strings.TrimSpace(f[1])
		if errLat != nil || errLon != nil || name == "" || len(f[8]) != 2 || math.Abs(lat) > 90 || math.Abs(lon) > 180 {
			continue
		}
		pop, _ := strconv.ParseUint(f[14], 10, 32) // unknown counts as none
		l.Entries = append(l.Entries, Entry{Name: name, Lat: int32(math.Round(lat * 1e5)), Lon: int32(math.Round(lon * 1e5)), Country: strings.ToUpper(f[8]), Region: f[10], Population: uint32(pop)})
	}
	if err := cs.Err(); err != nil {
		return List{}, fmt.Errorf("places: %w", err)
	}
	return l, nil
}
