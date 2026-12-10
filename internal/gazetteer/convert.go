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
	l := List{Regions: map[string]string{}, regionIDs: map[string]string{}}
	rs := bufio.NewScanner(admin1)
	rs.Buffer(make([]byte, 64<<10), 1<<20)
	for rs.Scan() {
		f := strings.Split(rs.Text(), "\t")
		if len(f) >= 2 && f[0] != "" && strings.TrimSpace(f[1]) != "" {
			l.Regions[f[0]] = strings.TrimSpace(f[1])
			if len(f) >= 4 {
				l.regionIDs[f[0]] = f[3]
			}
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
		e := Entry{Name: name, Lat: int32(math.Round(lat * 1e5)), Lon: int32(math.Round(lon * 1e5)), Country: strings.ToUpper(f[8]), Region: f[10], Population: uint32(pop)}
		// Larger towns and seats are named in more languages
		// (ADR-draft-places-in-the-readers-language).
		if pop >= namedPopulation || named[f[7]] {
			e.id = f[0]
		}
		l.Entries = append(l.Entries, e)
	}
	if err := cs.Err(); err != nil {
		return List{}, fmt.Errorf("places: %w", err)
	}
	return l, nil
}

// namedPopulation is how many must live in a town for the list to name it
// in the languages of Languages; seats of a country or of its first
// division are named whatever their size (named).
const namedPopulation = 15000

var named = map[string]bool{"PPLC": true, "PPLA": true}

// ReadNames adds to a list read by FromGeoNames the names its larger towns
// and its regions have in the languages of Languages, from GeoNames'
// alternateNamesV2.txt (an id, the place's id, the language, the name,
// whether it is preferred, short, colloquial or historic). Per place and
// language it takes the preferred name, else the first that is neither
// colloquial nor historic, and keeps it where it differs from the list's
// own name.
func (l *List) ReadNames(alternate io.Reader) error {
	want := map[string]bool{}
	for _, lang := range Languages {
		want[lang] = true
	}
	places := map[string]int{}
	for i, e := range l.Entries {
		if e.id != "" {
			places[e.id] = i
		}
	}
	regions := map[string]string{}
	for code, id := range l.regionIDs {
		regions[id] = code
	}
	type choice struct {
		name      string
		preferred bool
	}
	chosen := map[string]map[string]choice{}
	sc := bufio.NewScanner(alternate)
	sc.Buffer(make([]byte, 64<<10), 16<<20)
	for sc.Scan() {
		f := strings.Split(sc.Text(), "\t")
		if len(f) < 8 || !want[f[2]] {
			continue
		}
		if _, ok := places[f[1]]; !ok {
			if _, ok := regions[f[1]]; !ok {
				continue
			}
		}
		name := strings.TrimSpace(f[3])
		preferred := f[4] == "1"
		if name == "" || f[6] == "1" || f[7] == "1" || strings.Contains(name, "://") {
			continue
		}
		byLang := chosen[f[1]]
		if byLang == nil {
			byLang = map[string]choice{}
			chosen[f[1]] = byLang
		}
		if was, ok := byLang[f[2]]; ok && (was.preferred || !preferred) {
			continue
		}
		byLang[f[2]] = choice{name, preferred}
	}
	if err := sc.Err(); err != nil {
		return fmt.Errorf("names: %w", err)
	}
	pick := func(id, own string) map[string]string {
		var out map[string]string
		for lang, c := range chosen[id] {
			if c.name == own {
				continue
			}
			if out == nil {
				out = map[string]string{}
			}
			out[lang] = c.name
		}
		return out
	}
	for id, i := range places {
		l.Entries[i].Names = pick(id, l.Entries[i].Name)
	}
	if l.RegionNames == nil {
		l.RegionNames = map[string]map[string]string{}
	}
	for id, code := range regions {
		if names := pick(id, l.Regions[code]); names != nil {
			l.RegionNames[code] = names
		}
	}
	return nil
}
