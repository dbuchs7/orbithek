package storage

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/dbuchs7/orbithek/internal/item"
)

// A master key protects the keys file at rest
// (ADR-draft-a-master-key-protects-the-keys-file): every item's key is
// stored encrypted under it, so that someone who copies the data
// directory — a disk, a backup's files, a volume's snapshot — reads no
// content without a key that is kept elsewhere. The master key comes from
// the environment and is never written to the data directory.

// The variables a master key is read from.
const (
	// MasterKeyVar holds the master key itself: 32 random bytes, in
	// base64 or as 64 hexadecimal digits.
	MasterKeyVar = "OT_MASTER_KEY"
	// MasterKeyFileVar names a file whose first line holds the master
	// key, in the same forms; it is preferred over MasterKeyVar's value
	// being visible in a process list or a compose file.
	MasterKeyFileVar = "OT_MASTER_KEY_FILE"
	// PreviousMasterKeyVar and PreviousMasterKeyFileVar hold the master
	// key the keys file is protected with now, when it is to be replaced
	// by MasterKeyVar's, or taken off when no master key is set.
	PreviousMasterKeyVar     = "OT_MASTER_KEY_PREVIOUS"
	PreviousMasterKeyFileVar = "OT_MASTER_KEY_PREVIOUS_FILE"
)

// MasterKeys are the master key the keys file is protected with from now
// on (Current, nil for none) and the one it may still be protected with
// (Previous, nil for none).
type MasterKeys struct {
	Current, Previous []byte
}

// ErrMasterKey marks a data directory that cannot be opened for want of
// the right master key.
var ErrMasterKey = errors.New("master key")

// ParseMasterKey reads a master key: 32 bytes in base64, with or without
// padding, standard or URL-safe, or as 64 hexadecimal digits.
func ParseMasterKey(s string) ([]byte, error) {
	s = strings.TrimSpace(s)
	if len(s) == 64 {
		if k, err := hex.DecodeString(s); err == nil {
			return k, nil
		}
	}
	for _, enc := range []*base64.Encoding{base64.StdEncoding, base64.RawStdEncoding, base64.URLEncoding, base64.RawURLEncoding} {
		if k, err := enc.DecodeString(s); err == nil && len(k) == 32 {
			return k, nil
		}
	}
	return nil, fmt.Errorf("%w: a master key is 32 random bytes in base64 or as 64 hexadecimal digits", ErrMasterKey)
}

// NewMasterKey makes a master key and returns it in base64, as the
// variables take it.
func NewMasterKey() (string, error) {
	k := make([]byte, 32)
	if _, err := rand.Read(k); err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(k), nil
}

// MasterKeysFromEnv reads the master keys from the environment. A
// variable that is set but unusable is an error, never read as "no master
// key": a typing error must not leave the keys unprotected.
func MasterKeysFromEnv(getenv func(string) string) (MasterKeys, error) {
	read := func(value, file string) ([]byte, error) {
		if path := strings.TrimSpace(getenv(file)); path != "" {
			data, err := os.ReadFile(path)
			if err != nil {
				return nil, fmt.Errorf("%w: %s: %v", ErrMasterKey, file, err)
			}
			line, _, _ := strings.Cut(string(data), "\n")
			k, err := ParseMasterKey(line)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", file, err)
			}
			return k, nil
		}
		if v := strings.TrimSpace(getenv(value)); v != "" {
			k, err := ParseMasterKey(v)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", value, err)
			}
			return k, nil
		}
		return nil, nil
	}
	var mk MasterKeys
	var err error
	if mk.Current, err = read(MasterKeyVar, MasterKeyFileVar); err != nil {
		return MasterKeys{}, err
	}
	if mk.Previous, err = read(PreviousMasterKeyVar, PreviousMasterKeyFileVar); err != nil {
		return MasterKeys{}, err
	}
	return mk, nil
}

// masterID names a master key in the keys file without telling it: the
// first 8 bytes of a hash of the key. It lets a wrong key be told at
// once, and a rotation find which key a record was written with.
func masterID(k []byte) string {
	if k == nil {
		return ""
	}
	sum := sha256.Sum256(append([]byte("orbithek master key id\x00"), k...))
	return hex.EncodeToString(sum[:8])
}

// wrapAAD binds a wrapped key to the item it is the key of, so that a
// record cannot be given to another item.
func wrapAAD(id item.ID) []byte { return []byte("orbithek item key " + string(id)) }

// wrap encrypts an item's key under a master key, AES-256-GCM with a
// random nonce in front.
func wrap(master []byte, id item.ID, key []byte) ([]byte, error) {
	gcm, err := newGCM(master)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, gcm.NonceSize(), gcm.NonceSize()+len(key)+gcm.Overhead())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	return gcm.Seal(nonce, nonce, key, wrapAAD(id)), nil
}

// unwrap decrypts an item's key.
func unwrap(master []byte, id item.ID, ct []byte) ([]byte, error) {
	gcm, err := newGCM(master)
	if err != nil {
		return nil, err
	}
	if len(ct) < gcm.NonceSize() {
		return nil, fmt.Errorf("%w: the key of %s is too short", ErrMasterKey, id)
	}
	k, err := gcm.Open(nil, ct[:gcm.NonceSize()], ct[gcm.NonceSize():], wrapAAD(id))
	if err != nil || len(k) != 32 {
		return nil, fmt.Errorf("%w: the key of %s does not open with the master key given", ErrMasterKey, id)
	}
	return k, nil
}
