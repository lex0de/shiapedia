// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/store/search_cache_test.go

package store

import (
	"context"
	"encoding/json"
	"strings"
	"sync"
	"testing"

	parser "github.com/lex0de/shiapedia/internal/ingest/books"
	"github.com/lex0de/shiapedia/internal/search"
)

func TestRankCachePreservesCompletePaginationAndCurrentPermissions(t *testing.T) {
	s, r, _ := newLibrary(t, true)
	ctx := t.Context()
	source, raw := parser.Development("en", "", 43)
	run, err := s.localBookFixture(ctx, source, raw, r.Hash)
	if err != nil {
		t.Fatal(err)
	}
	publishHadithTest(t, s, r, source, run)
	// Exercise the reader-only cache on this exclusively test-owned connection.
	// Production readers hold a shared lifetime lock; real writers cannot mutate it.
	s.write = false
	q, _ := search.Compile("blue", "normalized")
	q.Strict = true
	q.Work = source.Book.CollectionID
	seen := map[string]bool{}
	cursor := ""
	for i, want := range []int{20, 20, 3} {
		page, err := s.Search(ctx, q, cursor)
		if err != nil || len(page.Documents) != want {
			t.Fatal(i, len(page.Documents), err)
		}
		for _, d := range page.Documents {
			if seen[d.Version] {
				t.Fatal("repeated version across pages")
			}
			seen[d.Version] = true
		}
		cursor = page.Next
	}
	if cursor != "" || len(seen) != 43 || len(s.rankingCache.entries) != 1 || len(s.rankingCache.entries[0].ids) != 43 {
		t.Fatal("bounded page storage omitted eligible results")
	}
	data, _ := json.Marshal(s.rankingCache.entries[0].ids)
	if strings.Contains(string(data), "SYNTHETIC blue catalogue card") {
		t.Fatal("quotation persisted in identifier cache")
	}
	if _, err := s.db.Exec(`UPDATE book_components SET display='deny' WHERE passage_id IN(SELECT p.id FROM passages p JOIN document_versions v ON v.id=p.version_id WHERE v.edition_id=?)`, source.Book.EditionID); err != nil {
		t.Fatal(err)
	}
	page, err := s.Search(ctx, q, "")
	if err != nil || len(page.Documents) != 0 {
		t.Fatal("cached quotations bypassed current display rights", err)
	}
	if _, err := s.db.Exec(`UPDATE rights_grants SET "index"='deny' WHERE source_id=?`, source.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec(`UPDATE library_state SET generation=generation+1`); err != nil {
		t.Fatal(err)
	}
	page, err = s.Search(ctx, q, "")
	if err != nil || len(page.Documents) != 0 {
		t.Fatal("generation change reused ranking", err)
	}
}

func TestRankCacheConcurrentReadersAndCancelledWait(t *testing.T) {
	s, _, _ := newLibrary(t, true)
	s.write = false
	q, _ := search.Compile("blue", "normalized")
	q.Strict = true
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := s.Search(t.Context(), q, ""); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if len(s.rankingCache.entries) != 1 {
		t.Fatal("duplicate rank entries", len(s.rankingCache.entries))
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := s.Search(ctx, q, ""); err == nil {
		t.Fatal("cancelled search succeeded")
	}
}

func TestHadithVolumeRejectsUnboundedOrWildcardReferences(t *testing.T) {
	s := &Store{}
	for _, volume := range []string{"", "0", "01", "1000", "%", "1/_", "-1"} {
		if _, err := s.HadithVolumeEditions(t.Context(), "al-kafi", volume); err == nil {
			t.Fatal("invalid volume accepted", volume)
		}
	}
}
