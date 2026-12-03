// Package gazetteer names the town, region and country nearest to a point
// on the earth, from a list of the world's towns and cities embedded in
// the binary (ADR-0293). It asks no service: a photo's
// place never leaves the server to be named.
//
// The list is drawn from the GeoNames gazetteer (https://www.geonames.org,
// CC BY 4.0): every place with at least 1000 inhabitants or the seat of
// an administrative division (cities1000), without sections of towns and
// places abandoned, historical or destroyed. Gen converts it into the
// compact form of places.gz; Write and Read are that form.
package gazetteer

import (
	"bufio"
	"bytes"
	"compress/gzip"
	_ "embed"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"regexp"
	"sort"
	"strings"
	"sync"
)

// Attribution is the credit the list's licence asks for, shown with the
// names it gives.
const Attribution = "Place names: GeoNames (geonames.org), CC BY 4.0"

// reachKm is how far a place may lie from a point and still name it; a
// point farther from every place, at sea or in a wilderness, has none.
const reachKm = 50

// spreadKm is how far a town reaches from its point per square root of
// its inhabitants: a town's area grows about with its people, so its
// radius with their root. 0.007 gives Paris about 10 km and New York 21 km,
// a village of 1000 a quarter of a kilometre.
const spreadKm = 0.007

// Town is a place as the gazetteer names a point: the town, the region it
// lies in (the first administrative division, empty when the list names
// none) and the country's ISO 3166 code. Key tells one town from another
// of the same name.
type Town struct {
	Name    string `json:"name"`
	Region  string `json:"region,omitempty"`
	Country string `json:"country"`
	Key     string `json:"key"`
}

// Entry is one place of the list as Gen reads it and Write writes it.
// Lat and Lon are in hundred-thousandths of a degree; Region is the code
// of the first administrative division within the country ("BE"), named
// by Regions; Population is how many live there, as far as the list
// tells.
type Entry struct {
	Name       string
	Lat, Lon   int32
	Country    string
	Region     string
	Population uint32
}

// List is the gazetteer: its places, the names of their regions,
// "CH.BE" → "Bern", and the day GeoNames' files were fetched,
// "2026-12-03", by which a release tells how old it is
// (ADR-draft-the-gazetteer-is-checked-at-every-release).
type List struct {
	Date    string
	Entries []Entry
	Regions map[string]string
}

//go:embed places.gz
var embedded []byte

var (
	once     sync.Once
	world    *index
	worldErr error
)

// Nearest names the place nearest to a point within reach, from the
// embedded list; ok is false when none lies within reach, or the point is
// no point on the earth.
func Nearest(lat, lon float64) (Town, bool) {
	once.Do(func() {
		var l List
		if l, worldErr = Read(bytes.NewReader(embedded)); worldErr == nil {
			world = newIndex(l)
		}
	})
	if worldErr != nil {
		return Town{}, false
	}
	return world.nearest(lat, lon)
}

// magic heads the compact form, before it is compressed.
const magic = "orbithek-gazetteer-3\n"

// Write writes a list in its compact form, compressed: its date, the
// regions, then the places ordered by latitude, each latitude as the
// difference to the one before.
func Write(w io.Writer, l List) error {
	if !dateRE.MatchString(l.Date) {
		return fmt.Errorf("the list's date %q is no day, YYYY-MM-DD", l.Date)
	}
	z, err := gzip.NewWriterLevel(w, gzip.BestCompression)
	if err != nil {
		return err
	}
	b := bufio.NewWriter(z)
	put := func(v uint64) {
		var buf [binary.MaxVarintLen64]byte
		b.Write(buf[:binary.PutUvarint(buf[:], v)])
	}
	putInt := func(v int64) {
		var buf [binary.MaxVarintLen64]byte
		b.Write(buf[:binary.PutVarint(buf[:], v)])
	}
	putText := func(s string) {
		put(uint64(len(s)))
		b.WriteString(s)
	}
	b.WriteString(magic)
	b.WriteString(l.Date)
	codes := make([]string, 0, len(l.Regions))
	for c := range l.Regions {
		codes = append(codes, c)
	}
	sort.Strings(codes)
	put(uint64(len(codes)))
	for _, c := range codes {
		putText(c)
		putText(l.Regions[c])
	}
	es := append([]Entry(nil), l.Entries...)
	sort.SliceStable(es, func(i, j int) bool {
		if es[i].Lat != es[j].Lat {
			return es[i].Lat < es[j].Lat
		}
		return es[i].Lon < es[j].Lon
	})
	put(uint64(len(es)))
	prev := int32(0)
	for _, e := range es {
		if len(e.Country) != 2 {
			return fmt.Errorf("place %q: country %q is no ISO 3166 code", e.Name, e.Country)
		}
		putInt(int64(e.Lat - prev))
		putInt(int64(e.Lon))
		prev = e.Lat
		b.WriteString(e.Country)
		putText(e.Region)
		putText(e.Name)
		put(uint64(e.Population))
	}
	if err := b.Flush(); err != nil {
		return err
	}
	return z.Close()
}

// dateRE is the form of a list's date.
var dateRE = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

// errForm refuses what is not the compact form.
var errForm = errors.New("gazetteer: not a list of places")

// Read reads a list Write wrote.
func Read(r io.Reader) (List, error) {
	z, err := gzip.NewReader(r)
	if err != nil {
		return List{}, err
	}
	defer z.Close()
	b := bufio.NewReader(z)
	head := make([]byte, len(magic))
	if _, err := io.ReadFull(b, head); err != nil || string(head) != magic {
		return List{}, errForm
	}
	var failed error
	get := func() uint64 {
		v, err := binary.ReadUvarint(b)
		if err != nil && failed == nil {
			failed = err
		}
		return v
	}
	getInt := func() int64 {
		v, err := binary.ReadVarint(b)
		if err != nil && failed == nil {
			failed = err
		}
		return v
	}
	getText := func(limit uint64) string {
		n := get()
		if n > limit {
			if failed == nil {
				failed = errForm
			}
			return ""
		}
		buf := make([]byte, n)
		if _, err := io.ReadFull(b, buf); err != nil && failed == nil {
			failed = err
		}
		return string(buf)
	}
	date := make([]byte, len("2006-01-02"))
	if _, err := io.ReadFull(b, date); err != nil || !dateRE.MatchString(string(date)) {
		return List{}, errForm
	}
	l := List{Date: string(date), Regions: map[string]string{}}
	for n := get(); n > 0 && failed == nil; n-- {
		code := getText(64)
		l.Regions[code] = getText(256)
	}
	n := get()
	if n > 1<<22 {
		return List{}, errForm
	}
	l.Entries = make([]Entry, 0, n)
	lat := int64(0)
	for ; n > 0 && failed == nil; n-- {
		lat += getInt()
		lon := getInt()
		cc := make([]byte, 2)
		if _, err := io.ReadFull(b, cc); err != nil && failed == nil {
			failed = err
		}
		region := getText(64)
		name := getText(256)
		pop := get()
		if pop > math.MaxUint32 {
			return List{}, errForm
		}
		if lat < -90e5 || lat > 90e5 || lon < -180e5 || lon > 180e5 {
			return List{}, errForm
		}
		l.Entries = append(l.Entries, Entry{Name: name, Lat: int32(lat), Lon: int32(lon), Country: string(cc), Region: region, Population: uint32(pop)})
	}
	if failed != nil {
		return List{}, fmt.Errorf("gazetteer: %w", failed)
	}
	return l, nil
}

// index finds the nearest place: the places grouped by the cell of one
// degree by one degree they lie in.
type index struct {
	list  List
	cells map[int32][]int32
}

func cellOf(lat, lon int32) int32 {
	return (floorDiv(lat, 1e5)+90)*360 + floorDiv(lon, 1e5) + 180
}

func floorDiv(a, b int32) int32 {
	q := a / b
	if a%b != 0 && (a < 0) != (b < 0) {
		q--
	}
	return q
}

func newIndex(l List) *index {
	x := &index{list: l, cells: map[int32][]int32{}}
	for i, e := range l.Entries {
		c := cellOf(e.Lat, e.Lon)
		x.cells[c] = append(x.cells[c], int32(i))
	}
	return x
}

// nearest names the town a point lies in: of the towns whose spread
// reaches it, the one with the most people, so a point in a city is named
// by the city rather than by a suburb nearer to it; else the place
// nearest to it within reach. Distances are measured on a plane laid at
// the point, which within reach differs from the great circle by far
// less than the list's places lie apart.
func (x *index) nearest(lat, lon float64) (Town, bool) {
	if math.IsNaN(lat) || math.IsNaN(lon) || math.Abs(lat) > 90 || math.Abs(lon) > 180 {
		return Town{}, false
	}
	la, lo := int32(math.Round(lat*1e5)), int32(math.Round(lon*1e5))
	scale := math.Cos(lat * math.Pi / 180)
	// Within reach lies at most one cell away in latitude; in longitude
	// the cells narrow towards the poles.
	span := int32(180)
	if scale > 0.2 {
		span = int32(math.Ceil(reachKm / (111.2 * scale)))
	}
	near, nearKm := int32(-1), math.Inf(1)
	big, bigPop := int32(-1), uint32(0)
	cLat, cLon := floorDiv(la, 1e5)+90, floorDiv(lo, 1e5)+180
	for dy := int32(-1); dy <= 1; dy++ {
		y := cLat + dy
		if y < 0 || y >= 180 {
			continue
		}
		for dx := -span; dx <= span && dx < 180; dx++ {
			xx := ((cLon+dx)%360 + 360) % 360
			for _, i := range x.cells[y*360+xx] {
				e := x.list.Entries[i]
				dLat := float64(e.Lat-la) / 1e5
				dLon := math.Remainder(float64(e.Lon-lo)/1e5, 360)
				km := 111.2 * math.Hypot(dLat, dLon*scale)
				if km < nearKm {
					near, nearKm = i, km
				}
				if km <= spreadKm*math.Sqrt(float64(e.Population)) && e.Population > bigPop {
					big, bigPop = i, e.Population
				}
			}
		}
	}
	best := big
	if best < 0 {
		if near < 0 || nearKm > reachKm {
			return Town{}, false
		}
		best = near
	}
	e := x.list.Entries[best]
	return Town{Name: e.Name, Region: x.list.Regions[e.Country+"."+e.Region], Country: e.Country, Key: KeyOf(e.Country, e.Region, e.Name)}, true
}

// KeyOf is the key of a town: its country, the code of its region and its
// name, so towns of one name in different regions are told apart and
// places of one name within a region count as one.
func KeyOf(country, region, name string) string {
	return country + "/" + region + "/" + strings.TrimSpace(name)
}
