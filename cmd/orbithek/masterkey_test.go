package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/dbuchs7/orbithek/internal/backup"
	"github.com/dbuchs7/orbithek/internal/item"
	"github.com/dbuchs7/orbithek/internal/storage"
)

// The commands read the master key from the environment: a data directory
// protected by one is checked with it and refused without it, and
// master-key prints a key the variables take
// (ADR-draft-a-master-key-protects-the-keys-file).
func TestCommandsReadTheMasterKey(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := run(context.Background(), []string{"master-key"}, &out, &errOut); code != 0 {
		t.Fatalf("master-key: exit %d, %s", code, errOut.String())
	}
	key := strings.TrimSpace(out.String())
	if _, err := storage.ParseMasterKey(key); err != nil {
		t.Fatalf("the key printed does not parse: %v", err)
	}

	dir := t.TempDir()
	t.Setenv(storage.MasterKeyVar, key)
	db, _, err := storage.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Write(func(s *item.Store) error {
		if err := s.DefineType("admin", item.TypeDef{Name: "page", Body: true}); err != nil {
			return err
		}
		if err := s.CreateSpace("admin", "PLAT", "Platform"); err != nil {
			return err
		}
		_, err := s.Create("anna", item.NewItem{Space: "PLAT", Type: "page", Title: "Protected"})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	out.Reset()
	if code := run(context.Background(), []string{"check", "-data-dir", dir}, &out, &errOut); code != 0 || !strings.HasPrefix(out.String(), "ok:") {
		t.Fatalf("check with the master key: exit %d, %s%s", code, out.String(), errOut.String())
	}
	t.Setenv(storage.MasterKeyVar, "")
	errOut.Reset()
	if code := run(context.Background(), []string{"check", "-data-dir", dir}, &out, &errOut); code != 1 || !strings.Contains(errOut.String(), storage.MasterKeyVar) {
		t.Fatalf("check without the master key: exit %d, %q", code, errOut.String())
	}
	t.Setenv(storage.MasterKeyVar, "not a key")
	errOut.Reset()
	if code := run(context.Background(), []string{"check", "-data-dir", dir}, &out, &errOut); code != 1 {
		t.Fatalf("check with an unusable master key: exit %d, %q", code, errOut.String())
	}
}

// A backup of a data directory under a master key holds the keys as the
// directory does: it restores with the passphrase, and what it restored
// opens with the master key and not without it
// (ADR-draft-a-master-key-protects-the-keys-file).
func TestABackupUnderAMasterKeyNeedsItToBeRead(t *testing.T) {
	backup.Iterations = 1000
	key, err := storage.NewMasterKey()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv(storage.MasterKeyVar, key)
	src := t.TempDir()
	db, _, err := storage.Open(src)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Write(func(s *item.Store) error {
		if err := s.DefineType("admin", item.TypeDef{Name: "page", Body: true}); err != nil {
			return err
		}
		if err := s.CreateSpace("admin", "PLAT", "Platform"); err != nil {
			return err
		}
		_, err := s.Create("anna", item.NewItem{Space: "PLAT", Type: "page", Title: "Kept under a master key"})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	files, err := db.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(t.TempDir(), "b.orbithek")
	out, err := os.Create(file)
	if err != nil {
		t.Fatal(err)
	}
	if err := backup.Write(out, "a long passphrase", files, "test", time.Now()); err != nil {
		t.Fatal(err)
	}
	out.Close()
	db.Close()

	t.Setenv("OT_BACKUP_PASSPHRASE", "a long passphrase")
	target := filepath.Join(t.TempDir(), "restored")
	if code, stdout, errOut := runCmd(t, context.Background(), "restore", "-from", file, "-data-dir", target); code != 0 {
		t.Fatalf("restore with the master key: exit %d, %q %q", code, stdout, errOut)
	}
	if code, stdout, errOut := runCmd(t, context.Background(), "check", "-data-dir", target); code != 0 || !strings.HasPrefix(stdout, "ok:") {
		t.Fatalf("the restored directory with the master key: exit %d, %q %q", code, stdout, errOut)
	}
	t.Setenv(storage.MasterKeyVar, "")
	if code, _, errOut := runCmd(t, context.Background(), "check", "-data-dir", target); code != 1 || !strings.Contains(errOut, storage.MasterKeyVar) {
		t.Fatalf("the restored directory without the master key: exit %d, %q", code, errOut)
	}
}
