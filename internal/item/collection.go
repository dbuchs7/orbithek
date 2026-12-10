package item

import (
	"cmp"
	"slices"
	"strings"

	"github.com/dbuchs7/orbithek/internal/gazetteer"
)

// The album's collections (ADR-0175). A collection is an item of the type
// collection, placed in a space or a folder of the album as a folder is.
// It holds no pictures of its own: its rule names labels, and the album
// gathers under it the pictures of every room whose labels match, as far
// as the reader may read them. The rule is a set of properties, written
// through the type's validated fields (D3, D4); nothing new is persisted.
// A collection also keeps the folder its new pictures are kept in, for
// everyone who adds to it (ADR-0221).

// CollectionType names the type of the album's collections.
const CollectionType = "collection"

// The fields of a collection and the values of its enums.
const (
	fieldRule   = "rule"
	fieldMatch  = "match"
	fieldSource = "source"
	// fieldFolder is the folder a collection's new pictures are kept in
	// (ADR-0221). The type gains the field when a collection first keeps
	// a folder, so a type defined earlier needs nothing.
	fieldFolder = "folder"
	// fieldTowns are the towns a collection gathers the pictures of, by
	// their keys (ADR-draft-places-in-the-readers-language). The type
	// gains the field when a collection first names a town.
	fieldTowns = "towns"

	matchAny = "any"
	matchAll = "all"

	sourcePictures = "pictures"
	sourceItems    = "pictures and items"
)

// collectionType is the type the album defines when its first collection
// is made.
func collectionType() TypeDef {
	return TypeDef{Name: CollectionType, Fields: []FieldDef{
		{Name: fieldRule, Kind: KindText, Required: true},
		{Name: fieldMatch, Kind: KindEnum, Values: []string{matchAny, matchAll}, Required: true},
		{Name: fieldSource, Kind: KindEnum, Values: []string{sourcePictures, sourceItems}, Required: true},
	}}
}

// folderField is the field a collection's type gains, as its next version,
// when a collection first keeps a folder (ADR-0221).
func folderField() FieldDef {
	return FieldDef{Name: fieldFolder, Kind: KindItem, Targets: []string{FolderType}}
}

// townsField is the field a collection's type gains, as its next
// version, when a collection first names a town
// (ADR-draft-places-in-the-readers-language).
func townsField() FieldDef {
	return FieldDef{Name: fieldTowns, Kind: KindText}
}

// ruleFields are the fields every version of the collection's type has.
var ruleFields = []string{fieldRule, fieldMatch, fieldSource}

// isCollectionType reports whether a type is the album's collection: no
// body and no workflow, the fields of a rule in their kinds, and no other
// field one must fill.
func isCollectionType(td TypeDef) bool {
	if td.Body || td.Workflow != nil {
		return false
	}
	ours := collectionType()
	for _, name := range ruleFields {
		want, _ := ours.field(name)
		f, ok := td.field(name)
		if !ok || f.Kind != want.Kind || !slices.Equal(f.Values, want.Values) {
			return false
		}
	}
	// The folder field, which a type defined before ADR-0221 lacks, refers
	// to folders where it is.
	if f, ok := td.field(fieldFolder); ok && (f.Kind != KindItem || !slices.Equal(f.Targets, []string{FolderType})) {
		return false
	}
	// So is the towns field, which is text where it is.
	if f, ok := td.field(fieldTowns); ok && f.Kind != KindText {
		return false
	}
	return !slices.ContainsFunc(td.Fields, func(f FieldDef) bool {
		_, ours := collectionType().field(f.Name)
		return f.Required && !ours
	})
}

// CollectionRule says which pictures a collection gathers.
type CollectionRule struct {
	// Labels are the labels the rule names, normalised, sorted and unique.
	Labels []string
	// All: a picture must carry every label; else any one of them.
	All bool
	// Items: the labels of a picture's item count as the picture's own.
	// Else only the picture's own labels (ADR-0090) count.
	Items bool
	// Towns are the keys of the towns, as the gazetteer names them
	// (ADR-0293), a picture must have been taken in, one of them; none
	// asks nothing of the place (ADR-draft-places-in-the-readers-language).
	Towns []string
}

// maxRuleTowns bounds the towns of a rule; maxTownKey the length of a key.
const (
	maxRuleTowns = 50
	maxTownKey   = 300
)

// Matches reports whether a picture falls under the rule. A rule without
// labels gathers nothing.
func (r CollectionRule) Matches(p Picture) bool {
	if len(r.Labels) == 0 && len(r.Towns) == 0 {
		return false
	}
	if len(r.Towns) > 0 && !slices.Contains(r.Towns, townOf(p.Attachment.Photo)) {
		return false
	}
	if len(r.Labels) == 0 {
		return true
	}
	has := func(l string) bool {
		return slices.Contains(p.Attachment.Labels, l) || (r.Items && slices.Contains(p.Item.Labels, l))
	}
	if r.All {
		return !slices.ContainsFunc(r.Labels, func(l string) bool { return !has(l) })
	}
	return slices.ContainsFunc(r.Labels, has)
}

// townOf is the key of the town a photo was taken in, as the session
// sees its place: a place kept from the reader names no town (ADR-0178).
func townOf(p *Photo) string {
	if !p.HasPlace() {
		return ""
	}
	t, _ := gazetteer.Nearest(*p.Lat, *p.Lon)
	return t.Key
}

// props is the rule as the collection's properties hold it.
func (r CollectionRule) props() Props {
	match, source := matchAny, sourcePictures
	if r.All {
		match = matchAll
	}
	if r.Items {
		source = sourceItems
	}
	props := Props{fieldRule: strings.Join(r.Labels, ", "), fieldMatch: match, fieldSource: source}
	if len(r.Towns) > 0 {
		props[fieldTowns] = strings.Join(r.Towns, "; ")
	}
	return props
}

// ruleOfProps reads a collection's rule from its properties. A label of
// the rule that is no label is passed over: the rule field is text, so
// it may have been typed on the item's own page.
func ruleOfProps(p Props) CollectionRule {
	var r CollectionRule
	text, _ := p[fieldRule].(string)
	for _, l := range strings.Split(text, ",") {
		if n, ok := NormalLabel(l); ok {
			r.Labels = append(r.Labels, n)
		}
	}
	slices.Sort(r.Labels)
	r.Labels = slices.Compact(r.Labels)
	r.All = p[fieldMatch] == matchAll
	r.Items = p[fieldSource] == sourceItems
	towns, _ := p[fieldTowns].(string)
	r.Towns = normalTowns(strings.Split(towns, ";"))
	return r
}

// normalTowns trims town keys, leaves out empty ones and sorts them, each
// once.
func normalTowns(keys []string) []string {
	var out []string
	for _, k := range keys {
		if k = strings.TrimSpace(k); k != "" {
			out = append(out, k)
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// normal checks and normalises a rule given by a person: at least one
// label and at most as many as a picture may carry.
func (r CollectionRule) normal() (CollectionRule, error) {
	out := CollectionRule{All: r.All, Items: r.Items, Towns: normalTowns(r.Towns)}
	for _, k := range out.Towns {
		if len(k) > maxTownKey || strings.ContainsAny(k, ";\n") {
			return CollectionRule{}, invalid("town %q is no key of a town", k)
		}
	}
	if len(out.Towns) > maxRuleTowns {
		return CollectionRule{}, invalid("a collection names at most %d towns", maxRuleTowns)
	}
	for _, l := range r.Labels {
		n, ok := NormalLabel(l)
		if !ok {
			return CollectionRule{}, invalid("label %q: use letters and digits, joined by -, _ or ., up to 64 characters", l)
		}
		out.Labels = append(out.Labels, n)
	}
	slices.Sort(out.Labels)
	out.Labels = slices.Compact(out.Labels)
	switch {
	case len(out.Labels) == 0 && len(out.Towns) == 0:
		return CollectionRule{}, invalid("a collection names at least one label or town")
	case len(out.Labels) > maxPictureLabels:
		return CollectionRule{}, invalid("a collection names at most %d labels", maxPictureLabels)
	}
	return out, nil
}

// CreateCollection makes a collection of the album in a space, or in a
// folder of it. Who may create there may.
func (x *Session) CreateCollection(space string, parent ID, name string, rule CollectionRule) (Item, error) {
	rule, err := rule.normal()
	if err != nil {
		return Item{}, err
	}
	if parent != "" {
		p, err := x.readable(parent)
		if err != nil {
			return Item{}, err
		}
		if p.Type != FolderType {
			return Item{}, invalid("%s is no folder of the album", p.Key)
		}
		space = p.Space
	}
	if err := x.canCreateIn(space, parent); err != nil {
		return Item{}, err
	}
	// The collection's type is not defined for a collection that is
	// refused.
	if err := x.s.refusesNew(); err != nil {
		return Item{}, err
	}
	switch td, ok := x.s.latest(CollectionType); {
	case !ok:
		if err := x.s.DefineType(x.who, collectionType()); err != nil {
			return Item{}, err
		}
	case !isCollectionType(td):
		return Item{}, invalid("the type %s is in use for something else than the album's collections", CollectionType)
	}
	if len(rule.Towns) > 0 {
		if err := x.townsFieldDefined(); err != nil {
			return Item{}, err
		}
	}
	return x.Create(NewItem{Space: space, Type: CollectionType, Title: name, Parent: parent, Properties: rule.props()})
}

// Collection returns a live collection the principal may read, with its
// rule.
func (x *Session) Collection(id ID) (Item, CollectionRule, error) {
	it, err := x.readable(id)
	if err != nil {
		return Item{}, CollectionRule{}, err
	}
	if it.Presence != Live || it.Type != CollectionType {
		return Item{}, CollectionRule{}, notFound("collection %s", id)
	}
	return Item{ID: it.ID, Key: it.Key, Title: it.Title, Space: it.Space, Type: it.Type, Parent: it.Parent}, ruleOfProps(it.Properties), nil
}

// SetCollectionFolder keeps the folder a collection's new pictures go into,
// for everyone who adds to it (ADR-0221); an empty folder forgets it. Who
// may edit the collection may, naming a live folder they may read. A
// collection's type made before the field existed gains it as its next
// version.
func (x *Session) SetCollectionFolder(id, folder ID) error {
	it, err := x.editable(id)
	if err != nil {
		return err
	}
	if it.Presence != Live || it.Type != CollectionType {
		return notFound("collection %s", id)
	}
	var value any
	if folder != "" {
		f, err := x.readable(folder)
		if err != nil {
			return err
		}
		if f.Presence != Live || f.Type != FolderType {
			return invalid("%s is no folder of the album", f.Key)
		}
		value = f.ID
	}
	if now, _ := it.Properties[fieldFolder].(ID); now == folder {
		return nil
	}
	td, _ := x.s.latest(CollectionType)
	if _, ok := td.field(fieldFolder); !ok {
		if value == nil {
			return nil
		}
		next := td
		next.Fields = append(slices.Clone(td.Fields), folderField())
		if err := x.s.DefineType(x.who, next); err != nil {
			return err
		}
	}
	return x.SetProperty(id, fieldFolder, value)
}

// folderOf is the folder a collection keeps for new pictures, if the
// principal may read it: a folder they may not read does not exist for
// them (D10).
func (x *Session) folderOf(it *Item) ID {
	f, _ := it.Properties[fieldFolder].(ID)
	if f == "" {
		return ""
	}
	target, ok := x.s.items[f]
	if !ok || target.Presence != Live || !x.s.canRead(x.who, target) {
		return ""
	}
	return f
}

// SetCollectionRule replaces the rule of a collection the principal may
// edit. Each changed part is written as the property it is (D3).
func (x *Session) SetCollectionRule(id ID, rule CollectionRule) error {
	rule, err := rule.normal()
	if err != nil {
		return err
	}
	it, err := x.editable(id)
	if err != nil {
		return err
	}
	if it.Presence != Live || it.Type != CollectionType {
		return notFound("collection %s", id)
	}
	now := it.Properties
	want := rule.props()
	for _, f := range []string{fieldRule, fieldMatch, fieldSource} {
		if now[f] == want[f] {
			continue
		}
		if err := x.SetProperty(id, f, want[f]); err != nil {
			return err
		}
	}
	// The towns, written where they changed; none clears them
	// (ADR-draft-places-in-the-readers-language).
	nowTowns, _ := now[fieldTowns].(string)
	wantTowns, _ := want[fieldTowns].(string)
	if nowTowns == wantTowns {
		return nil
	}
	if wantTowns == "" {
		return x.SetProperty(id, fieldTowns, nil)
	}
	if err := x.townsFieldDefined(); err != nil {
		return err
	}
	return x.SetProperty(id, fieldTowns, wantTowns)
}

// townsFieldDefined gives the collection's type the towns field, as its
// next version, where it lacks it.
func (x *Session) townsFieldDefined() error {
	td, _ := x.s.latest(CollectionType)
	if _, ok := td.field(fieldTowns); ok {
		return nil
	}
	next := td
	next.Fields = append(slices.Clone(td.Fields), townsField())
	return x.s.DefineType(x.who, next)
}

// AlbumCollection is a collection as the album lists it.
type AlbumCollection struct {
	Item     Item
	Rule     CollectionRule
	Editable bool
	// Folder is the folder new pictures of the collection go into, when
	// one is kept and the principal may read it (ADR-0221).
	Folder ID
}

// Collections lists the album's collections the principal may read in a
// space (every space when empty) right below parent (the top when empty),
// by name.
func (x *Session) Collections(space string, parent ID) []AlbumCollection {
	var out []AlbumCollection
	for _, it := range x.s.items {
		if it.Presence != Live || it.Type != CollectionType || it.Parent != parent || (space != "" && it.Space != space) || !x.s.canRead(x.who, it) {
			continue
		}
		out = append(out, AlbumCollection{
			Item:     Item{ID: it.ID, Key: it.Key, Title: it.Title, Space: it.Space, Type: it.Type, Parent: it.Parent},
			Rule:     ruleOfProps(it.Properties),
			Editable: x.s.canEdit(x.who, it) && it.Managed == "",
			Folder:   x.folderOf(it),
		})
	}
	slices.SortFunc(out, func(a, b AlbumCollection) int {
		if c := cmp.Compare(strings.ToLower(a.Item.Title), strings.ToLower(b.Item.Title)); c != 0 {
			return c
		}
		return cmp.Compare(a.Item.Key, b.Item.Key)
	})
	return out
}
