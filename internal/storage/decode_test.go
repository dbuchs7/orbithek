package storage

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dbuchs7/orbithek/internal/item"
	"github.com/dbuchs7/orbithek/internal/wal"
)

// manyRecords makes a data directory whose log has more records than one
// core decodes, and returns it with the titles written, in order.
func manyRecords(t testing.TB, n int) (string, []string) {
	t.Helper()
	dir := t.TempDir()
	db, _, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	err = db.Write(func(s *item.Store) error {
		if err := s.CreateSpace("a", "DOC", "Docs"); err != nil {
			return err
		}
		return s.DefineType("a", item.TypeDef{Name: "page", Body: true})
	})
	if err != nil {
		t.Fatal(err)
	}
	var titles []string
	for i := range n {
		title := fmt.Sprintf("Page %d", i)
		titles = append(titles, title)
		err := db.Write(func(s *item.Store) error {
			it, err := s.Create("a", item.NewItem{Space: "DOC", Type: "page", Title: title})
			if err != nil {
				return err
			}
			return s.CommitBody("a", it.ID, item.Doc{Blocks: []item.Block{{Kind: item.Paragraph, Text: "The text of " + title}}})
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	return dir, titles
}

// TestALogDecodedOnEveryCoreIsTheSameLog: a log with more records than one
// core is given comes back complete and in its order, with its content
// read under its items' keys
// (ADR-draft-a-start-decodes-the-log-on-every-core).
func TestALogDecodedOnEveryCoreIsTheSameLog(t *testing.T) {
	dir, titles := manyRecords(t, 4*decodeChunk)
	db, rec, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	// Two commands open the store, and each page is two more; a command
	// is a record of its own.
	if rec.Batches != 2*len(titles)+2 || rec.Events != 2*len(titles)+2 {
		t.Fatalf("recovered %d records and %d events", rec.Batches, rec.Events)
	}
	db.Read(func(s *item.Store) {
		log := s.Log()
		for i, e := range log {
			if e.Seq != i+1 {
				t.Fatalf("event %d has the sequence number %d", i+1, e.Seq)
			}
		}
		for i, title := range titles {
			created, body := log[2+2*i], log[3+2*i]
			if created.Title != title || len(body.Body.Blocks) != 1 || body.Body.Blocks[0].Text != "The text of "+title {
				t.Fatalf("page %d came back as %q with %+v", i, created.Title, body.Body)
			}
		}
	})
}

// TestTheFirstDamagedRecordIsTold: when records in the shares of several
// cores cannot be decoded, the error names the first of them in the log,
// as reading one after the other would.
func TestTheFirstDamagedRecordIsTold(t *testing.T) {
	dir, _ := manyRecords(t, 4*decodeChunk)
	sc, err := wal.Read(filepath.Join(dir, wal.FileName))
	if err != nil {
		t.Fatal(err)
	}
	kr, err := openKeyring(dir, MasterKeys{})
	if err != nil {
		t.Fatal(err)
	}
	n := len(sc.Records)
	for _, at := range [][]int{{n - 1}, {n / 2, n - 1}, {5, n / 2, n - 3}, {0}} {
		damaged := wal.Scan{Records: append([][]byte(nil), sc.Records...)}
		for _, i := range at {
			damaged.Records[i] = []byte(`{"not":"a batch"}`)
		}
		_, err := decode(damaged, kr)
		if want := fmt.Sprintf("storage: record %d:", at[0]+1); err == nil || !strings.HasPrefix(err.Error(), want) {
			t.Errorf("records %v damaged: %v, want %q", at, err, want)
		}
	}
	if log, err := decode(sc, kr); err != nil || len(log) != n {
		t.Fatalf("the whole log: %d events, %v", len(log), err)
	}
	if log, err := decode(wal.Scan{}, kr); err != nil || len(log) != 0 {
		t.Fatalf("an empty log: %d events, %v", len(log), err)
	}
}

// BenchmarkOpen measures a start: a log of a few thousand records, read,
// decoded and folded.
func BenchmarkOpen(b *testing.B) {
	dir, _ := manyRecords(b, 3000)
	b.ResetTimer()
	for range b.N {
		db, _, err := Open(dir)
		if err != nil {
			b.Fatal(err)
		}
		b.StopTimer()
		db.Close()
		b.StartTimer()
	}
}
