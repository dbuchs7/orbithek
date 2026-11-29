package storage

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/dbuchs7/orbithek/internal/item"
	"github.com/dbuchs7/orbithek/internal/wal"
)

// KeysFile holds one AES-256 key per item (ADR-0026). It is kept apart from
// the event log, because it is the one file data must be able to leave:
// destroying an item's key here makes that item's content in the event log
// unrecoverable.
const KeysFile = "keys.wal"

// keyRecord is one record of the keys file: keys added, or items whose keys
// were destroyed. Destroyed IDs are kept (they are not secret) so that a
// missing key can be told apart from a lost one.
type keyRecord struct {
	Add      map[item.ID][]byte `json:"add,omitempty"`
	Shredded []item.ID          `json:"shredded,omitempty"`
	// Wrapped are keys added, each encrypted under the master key Master
	// names (ADR-0272); a record
	// holds keys in Add or in Wrapped, never both.
	Wrapped map[item.ID][]byte `json:"wrapped,omitempty"`
	Master  string             `json:"master,omitempty"`
}

// keyring is the item.Sealer of a data directory.
type keyring struct {
	dir      string
	log      *wal.Log
	keys     map[item.ID][]byte
	shredded map[item.ID]bool
	pending  map[item.ID][]byte // created for the batch being sealed, not yet durable
	unshred  []item.ID          // destroyed in memory, still to be removed from disk
	// master are the master keys the file is and may be protected with
	// (ADR-0272). stale counts the
	// keys the file holds otherwise than under master.Current: in the
	// clear, or under the previous master key.
	master MasterKeys
	stale  int
	// rewrapped counts the keys written again while opening.
	rewrapped int
}

// openKeyring opens the keys file. With a master key it reads the keys
// protected with it; keys the file still holds in the clear, or under the
// previous master key, are written again under the current one at once,
// and without a current master key in the clear — which takes the
// protection off, and happens only when the previous key is given.
func openKeyring(dir string, master MasterKeys) (*keyring, error) {
	l, sc, err := wal.OpenFile(dir, KeysFile)
	if err != nil {
		return nil, err
	}
	kr := &keyring{dir: dir, log: l, keys: map[item.ID][]byte{}, shredded: map[item.ID]bool{}, pending: map[item.ID][]byte{}, master: master}
	if err := kr.load(sc.Records); err != nil {
		l.Close()
		return nil, err
	}
	if kr.stale > 0 {
		kr.rewrapped = kr.stale
		if err := kr.rewrite(); err != nil {
			kr.log.Close()
			return nil, fmt.Errorf("storage: writing the keys file again: %w", err)
		}
	}
	return kr, nil
}

func (kr *keyring) load(records [][]byte) error {
	current, previous := masterID(kr.master.Current), masterID(kr.master.Previous)
	for i, data := range records {
		var r keyRecord
		if err := json.Unmarshal(data, &r); err != nil {
			return fmt.Errorf("storage: keys record %d: %w", i+1, err)
		}
		if len(r.Wrapped) > 0 {
			var with []byte
			switch {
			case r.Master == current && current != "":
				with = kr.master.Current
			case r.Master == previous && previous != "":
				with = kr.master.Previous
				kr.stale += len(r.Wrapped)
			case current == "" && previous == "":
				return fmt.Errorf("storage: %w: the keys file is protected by a master key (%s); set %s or %s", ErrMasterKey, r.Master, MasterKeyVar, MasterKeyFileVar)
			default:
				return fmt.Errorf("storage: %w: the keys file is protected by another master key (%s) than the one given; to replace it, give the old one in %s", ErrMasterKey, r.Master, PreviousMasterKeyVar)
			}
			for id, ct := range r.Wrapped {
				k, err := unwrap(with, id, ct)
				if err != nil {
					return fmt.Errorf("storage: keys record %d: %w", i+1, err)
				}
				kr.keys[id] = k
			}
		}
		if len(r.Add) > 0 && current != "" {
			kr.stale += len(r.Add)
		}
		for id, k := range r.Add {
			if len(k) != 32 {
				return fmt.Errorf("storage: keys record %d: key of %s has %d bytes", i+1, id, len(k))
			}
			kr.keys[id] = k
		}
		for _, id := range r.Shredded {
			delete(kr.keys, id)
			kr.shredded[id] = true
		}
	}
	return nil
}

func (kr *keyring) close() error { return kr.log.Close() }

func (kr *keyring) key(id item.ID) []byte {
	if k, ok := kr.keys[id]; ok {
		return k
	}
	return kr.pending[id]
}

// Seal encrypts with AES-256-GCM under the item's key, creating the key on
// the item's first content. The nonce is random and prefixed.
func (kr *keyring) Seal(id item.ID, pt, aad []byte) ([]byte, error) {
	if kr.shredded[id] {
		return nil, fmt.Errorf("storage: the key of %s was destroyed", id)
	}
	k := kr.key(id)
	if k == nil {
		k = make([]byte, 32)
		if _, err := rand.Read(k); err != nil {
			return nil, err
		}
		kr.pending[id] = k
	}
	gcm, err := newGCM(k)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, gcm.NonceSize(), gcm.NonceSize()+len(pt)+gcm.Overhead())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	return gcm.Seal(nonce, nonce, pt, aad), nil
}

// Open decrypts. A destroyed key is item.ErrKeyShredded; a key that is
// missing without having been destroyed is damage, not erasure, and fails.
func (kr *keyring) Open(id item.ID, ct, aad []byte) ([]byte, error) {
	k := kr.key(id)
	if k == nil {
		if kr.shredded[id] {
			return nil, item.ErrKeyShredded
		}
		return nil, fmt.Errorf("storage: no key for %s, and it was never destroyed: the keys file is incomplete", id)
	}
	gcm, err := newGCM(k)
	if err != nil {
		return nil, err
	}
	if len(ct) < gcm.NonceSize() {
		return nil, errors.New("storage: sealed content is too short")
	}
	pt, err := gcm.Open(nil, ct[:gcm.NonceSize()], ct[gcm.NonceSize():], aad)
	if err != nil {
		return nil, fmt.Errorf("storage: content of %s does not authenticate: %w", id, err)
	}
	return pt, nil
}

func newGCM(k []byte) (cipher.AEAD, error) {
	b, err := aes.NewCipher(k)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(b)
}

// persistPending makes the keys created while sealing a batch durable. It
// runs before the batch is appended, so no event on disk can lack its key.
func (kr *keyring) persistPending() error {
	if len(kr.pending) == 0 {
		return nil
	}
	rec, err := kr.record(kr.pending, nil)
	var data []byte
	if err == nil {
		data, err = json.Marshal(rec)
	}
	if err == nil {
		err = kr.log.Append(data)
	}
	if err != nil {
		kr.pending = map[item.ID][]byte{}
		return err
	}
	maps.Copy(kr.keys, kr.pending)
	kr.pending = map[item.ID][]byte{}
	return nil
}

// passagesOf returns the keys of the protected passages of items
// (ADR-0088).
func (kr *keyring) passagesOf(items []item.ID) []item.ID {
	if len(items) == 0 {
		return nil
	}
	gone := map[item.ID]bool{}
	for _, id := range items {
		gone[id] = true
	}
	var out []item.ID
	for id := range kr.keys {
		if of, ok := item.SecretKeyItem(id); ok && gone[of] {
			out = append(out, id)
		}
	}
	return out
}

// shred destroys the keys of ids: at once in memory, and on disk by
// rewriting the keys file without them. If the rewrite fails, the IDs are
// remembered and the next shred, or the next start, retries.
func (kr *keyring) shred(ids ...item.ID) error {
	for _, id := range ids {
		if _, ok := kr.keys[id]; ok || !kr.shredded[id] {
			delete(kr.keys, id)
			kr.shredded[id] = true
			kr.unshred = append(kr.unshred, id)
		}
	}
	if len(kr.unshred) == 0 {
		return nil
	}
	return kr.rewrite()
}

// record is a record of the keys file holding keys and the IDs of
// destroyed ones: the keys under the current master key, or in the clear
// without one.
func (kr *keyring) record(keys map[item.ID][]byte, shredded []item.ID) (keyRecord, error) {
	if kr.master.Current == nil {
		return keyRecord{Add: keys, Shredded: shredded}, nil
	}
	rec := keyRecord{Shredded: shredded, Master: masterID(kr.master.Current)}
	if len(keys) > 0 {
		rec.Wrapped = make(map[item.ID][]byte, len(keys))
	}
	for id, k := range keys {
		ct, err := wrap(kr.master.Current, id, k)
		if err != nil {
			return keyRecord{}, err
		}
		rec.Wrapped[id] = ct
	}
	return rec, nil
}

// plain is the keys file as it would read without a master key: one
// record holding every key as it is and the IDs of the destroyed ones. A
// backup takes it along in place of the file, inside its own encryption
// (ADR-draft-a-backup-is-read-with-its-passphrase). Keys made for a batch
// not yet durable are left out, as they are from the file.
func (kr *keyring) plain() ([]byte, error) {
	data, err := json.Marshal(keyRecord{Add: kr.keys, Shredded: slices.Sorted(maps.Keys(kr.shredded))})
	if err != nil {
		return nil, err
	}
	return wal.Bytes([][]byte{data})
}

// rewrite writes the keys file anew as one record: the keys it holds,
// under the current master key or in the clear, and the IDs of the
// destroyed ones. It is how a key leaves the file (ADR-0026) and how the
// file comes under a master key, under another one, or out from under one.
func (kr *keyring) rewrite() error {
	rec, err := kr.record(kr.keys, slices.Sorted(maps.Keys(kr.shredded)))
	if err != nil {
		return err
	}
	data, err := json.Marshal(rec)
	if err != nil {
		return err
	}
	if err := kr.log.Close(); err != nil {
		return err
	}
	rerr := wal.Rewrite(kr.dir, KeysFile, [][]byte{data})
	l, _, err := wal.OpenFile(kr.dir, KeysFile)
	if err != nil {
		return errors.Join(rerr, err) // the keyring cannot write until reopened
	}
	kr.log = l
	if rerr != nil {
		return rerr
	}
	kr.unshred = nil
	kr.stale = 0
	return nil
}
