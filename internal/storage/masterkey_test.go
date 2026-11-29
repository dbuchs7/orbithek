package storage

import (
	"bytes"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dbuchs7/orbithek/internal/item"
)

func masterOf(b byte) []byte { return bytes.Repeat([]byte{b}, 32) }

func openWith(t *testing.T, dir string, mk MasterKeys) (*DB, Recovery, error) {
	t.Helper()
	return OpenWith(dir, Options{Master: &mk})
}

// rawKeys are the item keys a data directory holds, read with the master
// keys given; in a test they tell whether a key stands in the file as it
// is.
func rawKeys(t *testing.T, dir string, mk MasterKeys) map[item.ID][]byte {
	t.Helper()
	kr, err := openKeyring(dir, mk)
	noErr(t, err)
	defer kr.close()
	return kr.keys
}

// The keys file comes under a master key at the next start, is read only
// with it, moves to another one and comes out from under it again
// (ADR-draft-a-master-key-protects-the-keys-file).
func TestAMasterKeyProtectsTheKeysFile(t *testing.T) {
	dir := t.TempDir()
	db, _ := mustOpen(t, dir)
	it := secretItem(t, db.Store)
	noErr(t, db.Close())
	keys := rawKeys(t, dir, MasterKeys{})
	key := keys[it.ID]
	if len(key) != 32 || !bytes.Contains(readFile(t, dir, KeysFile), []byte(base64.StdEncoding.EncodeToString(key))) {
		t.Fatal("without a master key the item's key stands in the file as it is")
	}
	title := func(db *DB) string {
		got, err := db.Store.Get(it.ID)
		noErr(t, err)
		return got.Title
	}

	k1, k2 := masterOf(1), masterOf(2)
	// The first start with a master key writes every key again under it.
	db, rec, err := openWith(t, dir, MasterKeys{Current: k1})
	noErr(t, err)
	if rec.Rewrapped != len(keys) || rec.MasterKey != masterID(k1) {
		t.Fatalf("recovery: %d keys written again under %q, want %d under %q", rec.Rewrapped, rec.MasterKey, len(keys), masterID(k1))
	}
	if !strings.Contains(title(db), secret) {
		t.Fatal("the content is not read under the master key")
	}
	// A key made from now on is stored under the master key too.
	more, err := db.Store.Create("anna", item.NewItem{Space: "PLAT", Type: "page", Title: "Later " + secret})
	noErr(t, err)
	noErr(t, db.Close())
	file := readFile(t, dir, KeysFile)
	for _, r := range keyRecords(t, dir) {
		if len(r.Add) > 0 || r.Master != masterID(k1) {
			t.Fatalf("a record holds keys in the clear or names another master key: %+v", r)
		}
	}
	if bytes.Contains(file, []byte(base64.StdEncoding.EncodeToString(key))) || bytes.Contains(file, key) || bytes.Contains(file, k1) {
		t.Fatal("the keys file holds an item's key or the master key as it is")
	}
	if _, err := os.Stat(filepath.Join(dir, KeysFile+".tmp")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the rewrite left its temporary file: %v", err)
	}

	// Without the master key, or with another, the directory does not open.
	for name, mk := range map[string]MasterKeys{"no key": {}, "another key": {Current: k2}, "only as the previous of nothing given": {Previous: k2}} {
		if _, _, err := openWith(t, dir, mk); !errors.Is(err, ErrMasterKey) {
			t.Errorf("%s: err = %v, want ErrMasterKey", name, err)
		}
	}
	// With it, nothing is written again.
	db, rec, err = openWith(t, dir, MasterKeys{Current: k1})
	noErr(t, err)
	if rec.Rewrapped != 0 {
		t.Errorf("an unchanged master key wrote %d keys again", rec.Rewrapped)
	}
	noErr(t, db.Close())

	// Another master key takes over when the old one is given beside it.
	db, rec, err = openWith(t, dir, MasterKeys{Current: k2, Previous: k1})
	noErr(t, err)
	if rec.Rewrapped != len(keys)+1 || rec.MasterKey != masterID(k2) || !strings.Contains(title(db), secret) {
		t.Fatalf("after the change: %+v", rec)
	}
	noErr(t, db.Close())
	if _, _, err := openWith(t, dir, MasterKeys{Current: k1}); !errors.Is(err, ErrMasterKey) {
		t.Errorf("the old master key still opens: %v", err)
	}
	// The old one may stay in the environment: nothing is written again.
	db, rec, err = openWith(t, dir, MasterKeys{Current: k2, Previous: k1})
	noErr(t, err)
	if rec.Rewrapped != 0 {
		t.Errorf("a finished change wrote %d keys again", rec.Rewrapped)
	}
	// Destroying a key works under a master key as without one (ADR-0026).
	noErr(t, db.Write(func(s *item.Store) error {
		if err := s.Trash("anna", more.ID); err != nil {
			return err
		}
		return s.Purge("anna", more.ID)
	}))
	noErr(t, db.Close())
	if _, has := rawKeys(t, dir, MasterKeys{Current: k2})[more.ID]; has {
		t.Fatal("the purged item's key is still in the file")
	}

	// Given as the previous key alone, the master key is taken off.
	db, rec, err = openWith(t, dir, MasterKeys{Previous: k2})
	noErr(t, err)
	if rec.Rewrapped == 0 || rec.MasterKey != "" || !strings.Contains(title(db), secret) {
		t.Fatalf("after taking the master key off: %+v", rec)
	}
	noErr(t, db.Close())
	db, _ = mustOpen(t, dir)
	if !strings.Contains(title(db), secret) {
		t.Fatal("without a master key the content is not read again")
	}
	noErr(t, db.Close())
}

// A wrapped key belongs to its item: put under another item's ID it does
// not open.
func TestAWrappedKeyIsBoundToItsItem(t *testing.T) {
	k := masterOf(7)
	ct, err := wrap(k, "item-a", masterOf(9))
	noErr(t, err)
	if got, err := unwrap(k, "item-a", ct); err != nil || !bytes.Equal(got, masterOf(9)) {
		t.Fatalf("unwrap: %v", err)
	}
	if _, err := unwrap(k, "item-b", ct); !errors.Is(err, ErrMasterKey) {
		t.Errorf("under another item's ID: %v", err)
	}
	if _, err := unwrap(masterOf(8), "item-a", ct); !errors.Is(err, ErrMasterKey) {
		t.Errorf("with another master key: %v", err)
	}
	ct[len(ct)-1] ^= 1
	if _, err := unwrap(k, "item-a", ct); !errors.Is(err, ErrMasterKey) {
		t.Errorf("changed: %v", err)
	}
}

func TestMasterKeysFromEnv(t *testing.T) {
	k := masterOf(3)
	b64, hx := base64.StdEncoding.EncodeToString(k), hex.EncodeToString(k)
	file := filepath.Join(t.TempDir(), "master.key")
	noErr(t, os.WriteFile(file, []byte(b64+"\nnot read\n"), 0o600))
	env := func(m map[string]string) func(string) string { return func(k string) string { return m[k] } }

	for name, m := range map[string]map[string]string{
		"base64": {MasterKeyVar: b64}, "hexadecimal": {MasterKeyVar: " " + hx + "\n"}, "without padding": {MasterKeyVar: strings.TrimRight(b64, "=")},
		"a file": {MasterKeyFileVar: file}, "a file before the value": {MasterKeyFileVar: file, MasterKeyVar: "ignored"},
	} {
		mk, err := MasterKeysFromEnv(env(m))
		if err != nil || !bytes.Equal(mk.Current, k) || mk.Previous != nil {
			t.Errorf("%s: %v %x", name, err, mk.Current)
		}
	}
	if mk, err := MasterKeysFromEnv(env(nil)); err != nil || mk.Current != nil || mk.Previous != nil {
		t.Errorf("nothing set: %v %+v", err, mk)
	}
	if mk, err := MasterKeysFromEnv(env(map[string]string{PreviousMasterKeyVar: hx})); err != nil || mk.Current != nil || !bytes.Equal(mk.Previous, k) {
		t.Errorf("the previous key alone: %v", err)
	}
	// What is set and unusable is an error, never "no master key".
	for name, m := range map[string]map[string]string{
		"too short": {MasterKeyVar: "c2hvcnQ="}, "not a key": {MasterKeyVar: "correct horse battery staple"},
		"a missing file": {MasterKeyFileVar: file + ".gone"}, "a bad previous key": {MasterKeyVar: b64, PreviousMasterKeyVar: "x"},
	} {
		if _, err := MasterKeysFromEnv(env(m)); !errors.Is(err, ErrMasterKey) {
			t.Errorf("%s: err = %v", name, err)
		}
	}
	made, err := NewMasterKey()
	noErr(t, err)
	if got, err := ParseMasterKey(made); err != nil || len(got) != 32 {
		t.Errorf("a new master key does not parse: %v", err)
	}
}
