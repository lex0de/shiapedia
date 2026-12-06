// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/store/reference_admission_test.go

package store

import (
	"bytes"
	"encoding/json"
	"errors"
	"testing"

	"github.com/lex0de/shiapedia/internal/catalog"
	"github.com/lex0de/shiapedia/internal/ingest"
	parser "github.com/lex0de/shiapedia/internal/ingest/books"
	"github.com/lex0de/shiapedia/internal/search"
)

func TestReferenceAdmissionRecordsTechnicalEvidenceWithoutHumanReview(t *testing.T) {
	// Invented filing cards exercise the production path in a disposable library.
	// No religious quotation or real scholarly assessment is created.
	s, r, _ := newLibrary(t, false)
	ctx := t.Context()
	source, raw := parser.Development("en", "", 2)
	raw = bytes.ReplaceAll(raw, []byte(source.ID), []byte("test-reference-cards"))
	source.ID, source.Tradition = "test-reference-cards", "imami"
	source.Book.EditionID = "test-reference-cards"
	source.Book.Synthetic = false
	source.URL = "https://example.org/invented-test-edition"
	source.Formats = []string{"jsonl"}
	source.Blockers = []string{}
	source.Rights.Conditions = []string{}
	source.Verification.Date = "2026-12-05"
	source.Editions = []catalog.Edition{{ID: source.Book.EditionID, Title: "TEST ONLY filing cards", Language: "en", Authors: source.Authors, Translators: source.Translators}}
	source.Book.SHA256, source.Book.Bytes = ingest.Hash(raw), int64(len(raw))
	source.Acquisition.Hash = &source.Book.SHA256
	source.Rights.Evidence = []string{"https://example.org/invented-test-permission"}
	source.Acquisition.Parser = new(string)
	*source.Acquisition.Parser = source.LocalParser()
	current := *r
	current.Sources = append(current.Sources, source)
	data, _ := json.Marshal(current)
	r, err := catalog.Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Migrate(ctx, r, "test"); err != nil {
		t.Fatal(err)
	}
	run, err := s.localBookFixture(ctx, source, raw, r.Hash)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.AdmitReference(ctx, run.ID, source, r.Hash); !errors.Is(err, ingest.ErrPermission) {
		t.Fatal("missing individual evidence admitted", err)
	}
	var report HadithReport
	if err := json.Unmarshal([]byte(run.Report), &report); err != nil {
		t.Fatal(err)
	}
	e := ReferenceEvidence{Source: source.ID, Artifact: run.ArtifactSHA256, Parser: run.ParserVersion, Dataset: report.DatasetSHA256, Inventory: report.Book.InventorySHA256, Header: report.FrontMatterSHA256, Records: 2, SpecificationSHA256: ingest.Hash([]byte(mustJSON(source))), Metadata: "Invented engineering provenance", MetadataSHA256: ingest.Hash([]byte("Invented engineering provenance")), Limitations: "Invented filing cards only"}
	previous := referenceEvidence
	referenceEvidence = []byte(mustJSON([]ReferenceEvidence{e}))
	t.Cleanup(func() { referenceEvidence = previous })
	denied := source
	denied.Rights.Permissions = map[string]string{"fetch": "allow", "store": "allow", "index": "deny", "display": "allow", "export": "deny", "redistribute": "deny"}
	if _, err := ReferenceBasis(run, denied); !errors.Is(err, ingest.ErrPermission) {
		t.Fatal("denied indexing accepted", err)
	}
	changed := source
	changed.Title = "Different edition identity"
	if _, err := ReferenceBasis(run, changed); err == nil {
		t.Fatal("changed specification reused fidelity evidence")
	}
	if err := s.AdmitReference(ctx, run.ID, source, r.Hash); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec(`UPDATE reference_validations SET assessment='not-independently-assessed'`); err == nil {
		t.Fatal("immutable technical evidence changed")
	}
	if _, err := s.db.Exec(`UPDATE editorial_policies SET decision='Invented owner permission'`); err == nil {
		t.Fatal("owner decision changed")
	}
	if err := s.PromoteImport(ctx, run.ID, source, r.Hash); err != nil {
		t.Fatal(err)
	}
	if err := s.Verify(ctx); err != nil {
		t.Fatal(err)
	}
	var reviews, technical int
	if err := s.db.QueryRow(`SELECT (SELECT count(*) FROM import_reviews),(SELECT count(*) FROM reference_validations)`).Scan(&reviews, &technical); err != nil || reviews != 0 || technical != 1 {
		t.Fatal("fabricated human review", reviews, technical, err)
	}
	q, _ := search.Compile("blue", "normalized")
	q.Corpus = "book"
	page, err := s.Search(ctx, q, "")
	if err != nil || len(page.Documents) == 0 {
		t.Fatal("reference not readable", err)
	}
	d := page.Documents[0]
	if _, err := s.db.Exec(`UPDATE editorial_sources SET included=0 WHERE source_id=?`, source.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Document(ctx, d.ID, d.Version); err == nil {
		t.Fatal("excluded historical body readable")
	}
	if _, err := s.Citation(ctx, d.CitationID); err == nil {
		t.Fatal("excluded citation readable")
	}
	if page, err := s.Search(ctx, q, ""); err != nil || len(page.Documents) != 0 {
		t.Fatal("excluded index leaked", err)
	}
	if err := s.RebuildIndex(ctx); err != nil {
		t.Fatal(err)
	}
	if err := s.Verify(ctx); err != nil {
		t.Fatal(err)
	}
	var retained int
	if err := s.db.QueryRow(`SELECT count(*) FROM document_versions WHERE edition_id=?`, source.Book.EditionID).Scan(&retained); err != nil || retained != 2 {
		t.Fatal("exclusion erased immutable history", retained, err)
	}
}

func TestInvestigatedReferenceSpecificationsRemainExact(t *testing.T) {
	r, err := catalog.Load("")
	if err != nil {
		t.Fatal(err)
	}
	var evidence []ReferenceEvidence
	if err := json.Unmarshal(referenceEvidence, &evidence); err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	var scholars []struct{ ID string }
	if err := json.Unmarshal(imamiCatalogue, &scholars); err != nil {
		t.Fatal(err)
	}
	knownAuthors := map[string]bool{}
	for _, scholar := range scholars {
		knownAuthors[scholar.ID] = true
	}
	for _, e := range evidence {
		if seen[e.Source] || e.Records < 1 || ingest.Hash([]byte(e.Metadata)) != e.MetadataSHA256 {
			t.Fatal("invalid edition evidence", e.Source)
		}
		seen[e.Source] = true
		found := false
		for _, source := range r.Sources {
			if source.ID == e.Source {
				found = true
				if source.Book != nil && source.Book.AuthorID != "" && !knownAuthors[source.Book.AuthorID] {
					t.Fatal("reference author identity is absent from the established registry", e.Source, source.Book.AuthorID)
				}
				if !source.EditoriallyEligible() || !source.Rights.Permissions.Allows("fetch", "store", "index", "display") || ingest.Hash([]byte(mustJSON(source))) != e.SpecificationSHA256 {
					t.Fatal("source changed without individual fidelity qualification", e.Source)
				}
			}
		}
		if !found {
			t.Fatal("orphaned edition evidence", e.Source)
		}
	}
	if seen["openiti-imami-sahifa-sajjadiyya"] || seen["openiti-imami-tahdhib-al-ahkam"] {
		t.Fatal("withheld uncleaned edition reference-qualified")
	}
}
