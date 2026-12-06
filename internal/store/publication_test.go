// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/store/publication_test.go

package store

import (
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/lex0de/shiapedia/internal/catalog"
	parser "github.com/lex0de/shiapedia/internal/ingest/books"
)

func TestOriginalPublicationRequiresAdmissionExactIdentityAndExport(t *testing.T) {
	s, r, dir := newLibrary(t, true)
	ctx := t.Context()
	source, _ := parser.Development("en", "", 1)
	source.ID = "synthetic-original-pdf-v1-en"
	spec := source.Book
	spec.EditionID = source.ID
	spec.Format = "original-pdf"
	spec.Volumes = 1
	spec.ExpectedChapters = 1
	// Invented pinned bytes test the admission boundary, not generic PDF parsing.
	raw := []byte("%PDF-1.7\nSYNTHETIC original-publication fixture, no religious text.\n%%EOF\n")
	spec.SHA256 = fmt.Sprintf("%x", sha256.Sum256(raw))
	spec.Bytes = int64(len(raw))
	spec.InventorySHA256 = fmt.Sprintf("%x", sha256.Sum256([]byte("publication\n")))
	spec.ChapterInventory = spec.InventorySHA256
	spec.Document = &catalog.OriginalPublication{Pages: 1, Evidence: "SYNTHETIC metadata only", Entries: []catalog.PublicationEntry{{ID: "publication", Page: 1, Evidence: "SYNTHETIC navigation fixture"}}}
	run, err := s.localBookFixture(ctx, source, raw, r.Hash)
	if err != nil {
		t.Fatal(err)
	}
	if f, _, err := s.OriginalPublication(ctx, spec.CollectionID, spec.EditionID, "not-published"); err == nil {
		f.Close()
		t.Fatal("private PDF exposed")
	}
	publishHadithTest(t, s, r, source, run)
	readings, _, err := s.ReadBook(ctx, BookQuery{Work: spec.CollectionID, Edition: spec.EditionID})
	if err != nil || len(readings) != 1 {
		t.Fatal(err)
	}
	version := readings[0].Version
	f, meta, err := s.OriginalPublication(ctx, spec.CollectionID, spec.EditionID, version)
	if err != nil {
		t.Fatal(err)
	}
	actual, err := io.ReadAll(f)
	closeErr := f.Close()
	if err != nil || closeErr != nil || string(actual) != string(raw) || meta.Pages != 1 {
		t.Fatal("original PDF changed", err, closeErr)
	}
	for _, args := range [][3]string{{"wrong-work", spec.EditionID, version}, {spec.CollectionID, "wrong-edition", version}, {spec.CollectionID, spec.EditionID, "wrong-version"}} {
		if f, _, err := s.OriginalPublication(ctx, args[0], args[1], args[2]); err == nil {
			f.Close()
			t.Fatal("cross-edition access")
		}
	}
	if _, err := s.db.Exec(`UPDATE book_components SET export='deny' WHERE passage_id IN(SELECT id FROM passages WHERE version_id=?)`, version); err != nil {
		t.Fatal(err)
	}
	if f, _, err := s.OriginalPublication(ctx, spec.CollectionID, spec.EditionID, version); err == nil {
		f.Close()
		t.Fatal("component export restriction bypassed")
	}
	if _, err := s.db.Exec(`UPDATE book_components SET export='allow' WHERE passage_id IN(SELECT id FROM passages WHERE version_id=?)`, version); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "unmanaged-test-link")
	if err := os.Link(filepath.Join(dir, "artifacts", "sha256", spec.SHA256), link); err != nil {
		t.Fatal(err)
	}
	if f, _, err := s.OriginalPublication(ctx, spec.CollectionID, spec.EditionID, version); err == nil {
		f.Close()
		t.Fatal("hard-linked original exposed")
	}
	if err := os.Remove(link); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec(`UPDATE rights_grants SET export='deny' WHERE source_id=?`, source.ID); err != nil {
		t.Fatal(err)
	}
	if f, _, err := s.OriginalPublication(ctx, spec.CollectionID, spec.EditionID, version); err == nil {
		f.Close()
		t.Fatal("source export restriction bypassed")
	}
}
