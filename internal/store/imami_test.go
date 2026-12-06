// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/store/imami_test.go

package store

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/lex0de/shiapedia/internal/books"
	"github.com/lex0de/shiapedia/internal/hadith"
	"github.com/lex0de/shiapedia/internal/ingest"
	parser "github.com/lex0de/shiapedia/internal/ingest/books"
	"github.com/lex0de/shiapedia/internal/search"
)

func TestImamiSourceLocatorPublicationAndWithdrawal(t *testing.T) {
	s, r, _ := newLibrary(t, true)
	ctx := t.Context()
	source, raw := parser.Development("ar", "", 4)
	lines := bytes.Split(raw, []byte("\n"))
	var record hadith.Record
	if err := json.Unmarshal(lines[1], &record); err != nil {
		t.Fatal(err)
	}
	record.Location.Semantic = &books.SemanticLocator{Kind: "tafsir", Locator: "112:1-4", FirstSurah: 112, FirstAyah: 1, LastSurah: 112, LastAyah: 4, Evidence: "SYNTHETIC navigation map, not an exegesis"}
	lines[1], _ = json.Marshal(record)
	raw = bytes.Join(lines, []byte("\n"))
	source.Book.Bytes = int64(len(raw))
	source.Book.SHA256 = ingest.Hash(raw)
	run, err := s.localBookFixture(ctx, source, raw, r.Hash)
	if err != nil {
		t.Fatal(err)
	}
	if cards, err := s.ScholarlyLocators(ctx, LocatorFilter{Kind: "tafsir", Surah: 112, Ayah: 1}); err != nil || len(cards) != 0 {
		t.Fatal("staged locator leaked", cards, err)
	}
	publishHadithTest(t, s, r, source, run)
	cards, err := s.ScholarlyLocators(ctx, LocatorFilter{Kind: "tafsir", Surah: 112, Ayah: 4})
	if err != nil || len(cards) != 1 {
		t.Fatal(cards, err)
	}
	version, document := cards[0].Version, cards[0].Document
	shelf, err := s.ReferenceBooks(ctx, []string{source.Book.CollectionID})
	if err != nil || len(shelf) != 1 || shelf[0].Records != 4 {
		t.Fatal("published reference inventory", shelf, err)
	}
	if _, err := s.db.Exec(`UPDATE book_components SET display='deny' WHERE role='body'`); err != nil {
		t.Fatal(err)
	}
	if shelf, err := s.ReferenceBooks(ctx, []string{source.Book.CollectionID}); err != nil || len(shelf) != 0 {
		t.Fatal("component-restricted shelf count leaked", shelf, err)
	}
	if cards, err := s.ScholarlyLocators(ctx, LocatorFilter{Kind: "tafsir", Surah: 112, Ayah: 1}); err != nil || len(cards) != 0 {
		t.Fatal("component-restricted locator leaked", cards, err)
	}
	if _, err := s.db.Exec(`UPDATE book_components SET display='allow' WHERE role='body'`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec(`UPDATE rights_grants SET display='deny' WHERE source_id=?`, source.ID); err != nil {
		t.Fatal(err)
	}
	if shelf, err := s.ReferenceBooks(ctx, []string{source.Book.CollectionID}); err != nil || len(shelf) != 0 {
		t.Fatal("source-restricted shelf count leaked", shelf, err)
	}
	if cards, err := s.ScholarlyLocators(ctx, LocatorFilter{Kind: "tafsir", Surah: 112, Ayah: 1}); err != nil || len(cards) != 0 {
		t.Fatal("source-restricted locator leaked", cards, err)
	}
	if _, err := s.db.Exec(`UPDATE rights_grants SET display='allow' WHERE source_id=?`, source.ID); err != nil {
		t.Fatal(err)
	}
	if cards, err := s.ScholarlyLocators(ctx, LocatorFilter{Kind: "tafsir", Language: "fa"}); err != nil || len(cards) != 0 {
		t.Fatal("exact reference ignored the requested edition language", cards, err)
	}
	if _, err := s.db.Exec(`UPDATE scholarly_locators SET locator='changed' WHERE version_id=?`, version); err == nil {
		t.Fatal("source locator changed without revision")
	}
	if _, err := s.db.Exec(`INSERT INTO source_traditions VALUES(?,'comparative','SYNTHETIC comparison test')`, source.ID); err != nil {
		t.Fatal(err)
	}
	// Synthetic development material remains explicitly exempt from editorial scope filtering.
	q, _ := search.Compile("بطاقة", "normalized")
	q.Comparative = true
	if _, err := s.Search(ctx, q, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec(`UPDATE rights_grants SET display='deny' WHERE source_id=?`, source.ID); err != nil {
		t.Fatal(err)
	}
	if cards, err := s.ScholarlyLocators(ctx, LocatorFilter{Kind: "tafsir", Surah: 112, Ayah: 1}); err != nil || len(cards) != 0 {
		t.Fatal("restricted tafsir leaked", cards, err)
	}
	if _, err := s.Document(ctx, document, version); err == nil {
		t.Fatal("invalid citation accepted")
	}
}

func TestImamiIdentityAndPersianSearch(t *testing.T) {
	s, _, _ := newLibrary(t, false)
	people, err := s.Scholars(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	imams, maraji := 0, 0
	for _, p := range people {
		for _, role := range p.Roles {
			if role == "imam" {
				imams++
				if p.ImamNumber < 1 || p.ImamNumber > 12 {
					t.Fatal(p)
				}
			}
			if role == "marja" {
				maraji++
			}
		}
	}
	if imams != 12 || maraji != 1 {
		t.Fatal(imams, maraji)
	}
	if err := (search.Filters{Language: "fa"}).Validate(); err != nil {
		t.Fatal(err)
	}
	if search.Normalize("ی ک") == search.Normalize("ي ك") {
		t.Fatal("Persian letters conflated with Arabic")
	}
}
