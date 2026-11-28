package item

import (
	"errors"
	"strings"
	"testing"
)

// TestAKeyOneMayNotReadIsAKeyNobodyHas (D10): a key of an item the
// principal may not read is answered in the words of a key that is not
// there, and the answer does not carry the item's ID.
func TestAKeyOneMayNotReadIsAKeyNobodyHas(t *testing.T) {
	s := permFixture(t)
	anna, carl := s.As("anna"), s.As("carl")
	hidden := mustItem(t)(anna.Create(NewItem{Space: "PLAT", Type: "page", Title: "Hidden"}))
	if got, err := anna.ByKey(hidden.Key); err != nil || got.ID != hidden.ID {
		t.Fatalf("who may read it: %v %v", got, err)
	}
	_, unreadable := carl.ByKey(hidden.Key)
	_, missing := carl.ByKey("PLAT-9999")
	if !errors.Is(unreadable, ErrNotFound) || !errors.Is(missing, ErrNotFound) {
		t.Fatalf("unreadable: %v; missing: %v", unreadable, missing)
	}
	if strings.Contains(unreadable.Error(), string(hidden.ID)) {
		t.Errorf("the answer names the item's ID: %v", unreadable)
	}
	if strings.ReplaceAll(unreadable.Error(), hidden.Key, "K") != strings.ReplaceAll(missing.Error(), "PLAT-9999", "K") {
		t.Errorf("the two answers differ: %q and %q", unreadable, missing)
	}
}

// TestAQuerySaysNothingOfARoomsTypesToAnOutsider (D10, ADR-0201): a
// room's own types and their fields exist for who holds a role in the
// room. To anyone else a query answers their names as names nobody has.
func TestAQuerySaysNothingOfARoomsTypesToAnOutsider(t *testing.T) {
	s := permFixture(t)
	noErr(t, s.DefineType("admin", TypeDef{Name: "incident", Space: "PLAT", Body: true,
		Fields: []FieldDef{{Name: "severity", Kind: KindText}}}))
	anna, carl := s.As("anna"), s.As("carl")
	for _, q := range []string{`type = incident`, `severity = high`, `type = page ORDER BY severity`} {
		if _, err := anna.Select(Query{}, q, QueryEnv{}); err != nil {
			t.Errorf("who holds a role in the room asks %q: %v", q, err)
		}
	}
	for q, nobody := range map[string]string{
		`type = incident`:               `type = nosuchtype`,
		`severity = high`:               `nosuchfield = high`,
		`type = page ORDER BY severity`: `type = page ORDER BY nosuchfield`,
	} {
		_, foreign := carl.Select(Query{}, q, QueryEnv{})
		_, missing := carl.Select(Query{}, nobody, QueryEnv{})
		if foreign == nil || missing == nil {
			t.Errorf("%q: %v; %q: %v — both must be refused", q, foreign, nobody, missing)
			continue
		}
		same := strings.NewReplacer("incident", "N", "nosuchtype", "N", "severity", "N", "nosuchfield", "N")
		if same.Replace(foreign.Error()) != same.Replace(missing.Error()) {
			t.Errorf("an outsider is told a room's name apart from no name: %q and %q", foreign, missing)
		}
	}
}
