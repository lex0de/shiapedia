// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/store/hadith_test.go

package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/lex0de/shiapedia/internal/catalog"
	"github.com/lex0de/shiapedia/internal/hadith"
	"github.com/lex0de/shiapedia/internal/ingest"
	parser "github.com/lex0de/shiapedia/internal/ingest/hadith"
	"github.com/lex0de/shiapedia/internal/search"
)

func stageHadithTest(t testing.TB, s *Store, r *catalog.Registry, language, revision, target string) (catalog.Source, ImportRun) {
	t.Helper()
	source, body := parser.Development(language, revision, target)
	path := filepath.Join(t.TempDir(), "synthetic.jsonl")
	if err := os.WriteFile(path, body, 0600); err != nil {
		t.Fatal(err)
	}
	a, err := ingest.Acquire(context.Background(), s.dir, source, path, false)
	if err != nil {
		t.Fatal(err)
	}
	run, err := s.StageImport(context.Background(), r.Hash, source, a, false)
	if err != nil {
		t.Fatal(err)
	}
	return source, run
}
func publishHadithTest(t testing.TB, s *Store, r *catalog.Registry, source catalog.Source, run ImportRun) {
	t.Helper()
	ctx := context.Background()
	if err := s.ApproveImport(ctx, run.ID, run.ReportSHA256, "SYNTHETIC test reviewer", true, true, source, r.Hash); err != nil {
		t.Fatal(err)
	}
	if err := s.PromoteImport(ctx, run.ID, source, r.Hash); err != nil {
		t.Fatal(err)
	}
}

func TestHadithPublicationAndRights(t *testing.T) {
	ctx := context.Background()
	s, r, _ := newLibrary(t, true)
	source, run := stageHadithTest(t, s, r, "ar", "1", "")
	if err := s.PromoteImport(ctx, run.ID, source, r.Hash); !errors.Is(err, ingest.ErrPermission) {
		t.Fatal("unapproved publication", err)
	}
	if err := s.ApproveImport(ctx, run.ID, strings.Repeat("0", 64), "SYNTHETIC test reviewer", true, true, source, r.Hash); !errors.Is(err, ingest.ErrIntegrity) {
		t.Fatal("wrong report accepted", err)
	}
	publishHadithTest(t, s, r, source, run)
	a, err := s.Hadith(ctx, hadithDocument(source.Hadith.EditionID, "sample-1"), "")
	if err != nil {
		t.Fatal(err)
	}
	if len(a.Components) != 4 || len(a.Numbers) != 2 || len(a.Relations) != 0 || !a.Document.CanExport || !strings.Contains(a.Document.Original, "نَصٌّ") {
		t.Fatalf("reader %+v", a)
	}
	english, enRun := stageHadithTest(t, s, r, "en", "1", a.Document.Version)
	publishHadithTest(t, s, r, english, enRun)
	a, err = s.Hadith(ctx, a.Document.ID, a.Document.Version)
	if err != nil || len(a.Relations) != 1 || a.Relations[0].Kind != "translation" {
		t.Fatal("explicit crosswalk lost", a.Relations, err)
	}
	for _, input := range []string{"Bukhari 1a", "البخاري ١b", "Bukhari 12/45", "Bukhari 9007199254740993"} {
		ref, ok, err := hadith.Resolve(input)
		if err != nil || !ok {
			t.Fatal(input, err)
		}
		choices, err := s.HadithReference(ctx, ref)
		if err != nil || len(choices) != 4 {
			t.Fatal("ambiguity not preserved", input, len(choices), err)
		}
	}
	for _, tc := range []struct {
		input, mode string
		f           search.Filters
		count       int
	}{
		{"نص تجريبي", "normalized", search.Filters{Language: "ar"}, 6},
		{"نَصٌّ تَجْرِيبِيٌّ", "exact", search.Filters{Language: "ar"}, 6},
		{"نص تجريبي", "exact", search.Filters{Language: "ar"}, 0},
		{"catalogue", "normalized", search.Filters{Language: "en", Book: "book-b", Chapter: "chapter-b"}, 3},
		{"forbiddencanary", "normalized", search.Filters{}, 0},
		{"SYNTHETIC", "normalized", search.Filters{Scholar: "SYNTHETIC reviewer A", Grade: "SYNTHETIC assessment A; not a religious grading"}, 2},
		{"SYNTHETIC", "normalized", search.Filters{Scholar: "UNKNOWN"}, 0},
		{"SYNTHETIC", "normalized", search.Filters{Narrator: "SYNTHETIC catalogue narrator"}, 2},
	} {
		q, err := search.Compile(tc.input, tc.mode)
		if err != nil {
			t.Fatal(err)
		}
		q.Corpus = "hadith"
		q.Filters = tc.f
		page, err := s.Search(ctx, q, "")
		if err != nil || len(page.Documents) != tc.count {
			t.Errorf("search %s %+v: count=%d err=%v", tc.input, tc.f, len(page.Documents), err)
		}
		for _, d := range page.Documents {
			if strings.Contains(d.Original, "forbiddencanary") {
				t.Fatal("restricted snippet")
			}
		}
	}
	if err := s.Verify(ctx); err != nil {
		t.Fatal(err)
	}
	sections, err := s.HadithSections(ctx, a.Release)
	if err != nil || len(sections) != 4 {
		t.Fatal(sections, err)
	}
	links, _, err := s.HadithBrowse(ctx, "bukhari", source.Hadith.EditionID, "book-a", "chapter-a", 0)
	if err != nil || len(links) != 3 {
		t.Fatal(links, err)
	}
	// Independent attachment revocation suppresses search, metadata and copy fields.
	if _, err := s.db.Exec(`UPDATE hadith_components SET display='deny',"index"='deny',export='deny' WHERE role='grade'`); err != nil {
		t.Fatal(err)
	}
	if err := s.RebuildIndex(ctx); err != nil {
		t.Fatal(err)
	}
	a, err = s.Hadith(ctx, a.Document.ID, a.Document.Version)
	if err != nil || len(a.Components) != 2 {
		t.Fatal("restricted grades exposed", len(a.Components), err)
	}
	if _, err := s.db.Exec(`UPDATE rights_grants SET display='deny',"index"='deny' WHERE source_id=?`, english.ID); err != nil {
		t.Fatal(err)
	}
	a, err = s.Hadith(ctx, a.Document.ID, a.Document.Version)
	if err != nil || len(a.Relations) != 0 {
		t.Fatal("restricted crosswalk target exposed", err)
	}
	if _, err := s.Document(ctx, hadithDocument(english.Hadith.EditionID, "sample-1"), ""); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("restricted document readable", err)
	}
	if _, err := s.Citation(ctx, "cite-"+hadithDocument(english.Hadith.EditionID, "sample-1")+"-"+enRun.ID); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("restricted citation", err)
	}
}

func TestHadithUpdatesRollbackAndIsolation(t *testing.T) {
	ctx := context.Background()
	s, r, _ := newLibrary(t, true)
	source, run := stageHadithTest(t, s, r, "en", "1", "")
	publishHadithTest(t, s, r, source, run)
	old, err := s.Hadith(ctx, hadithDocument(source.Hadith.EditionID, "sample-1"), "")
	if err != nil {
		t.Fatal(err)
	}
	_, same := stageHadithTest(t, s, r, "en", "1", "")
	if same.ID != run.ID {
		t.Fatal("reimport not idempotent")
	}
	source2, run2 := stageHadithTest(t, s, r, "en", "2", "")
	var report HadithReport
	if err := json.Unmarshal([]byte(run2.Report), &report); err != nil {
		t.Fatal(err)
	}
	if report.Diff.ChangedText != 6 || report.Diff.ChangedNotes != 0 || report.Changes.Grades != 1 {
		t.Fatal(report.Diff)
	}
	if err := s.ApproveImport(ctx, run2.ID, run2.ReportSHA256, "SYNTHETIC reviewer", true, true, source2, r.Hash); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec(`CREATE TRIGGER injected_publish_failure BEFORE UPDATE OF active_release_id ON editions BEGIN SELECT RAISE(ABORT,'synthetic failure'); END;`); err != nil {
		t.Fatal(err)
	}
	if err := s.PromoteImport(ctx, run2.ID, source2, r.Hash); err == nil {
		t.Fatal("failed transaction published")
	}
	current, err := s.Hadith(ctx, old.Document.ID, "")
	if err != nil || current.Document.Version != old.Document.Version {
		t.Fatal("failed publication changed active version", err)
	}
	if err := s.Verify(ctx); err != nil {
		t.Fatal("FTS rollback", err)
	}
	if _, err := s.db.Exec(`DROP TRIGGER injected_publish_failure`); err != nil {
		t.Fatal(err)
	}
	if err := s.PromoteImport(ctx, run2.ID, source2, r.Hash); err != nil {
		t.Fatal(err)
	}
	current, err = s.Hadith(ctx, old.Document.ID, "")
	if err != nil || current.Document.Version == old.Document.Version {
		t.Fatal("update missing", err)
	}
	history, err := s.Hadith(ctx, old.Document.ID, old.Document.Version)
	if err != nil || history.Document.Original != old.Document.Original {
		t.Fatal("historical version changed", err)
	}
	if _, err := s.db.Exec(`UPDATE import_runs SET report=report||' ' WHERE id=?`, run2.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.PromoteImport(ctx, run2.ID, source2, r.Hash); !errors.Is(err, ingest.ErrIntegrity) {
		t.Fatal("modified report accepted", err)
	}
	if err := os.Chmod(filepath.Join(s.dir, "artifacts/sha256", source.Hadith.SHA256), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(s.dir, "artifacts/sha256", source.Hadith.SHA256), []byte("tampered"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := s.PromoteImport(ctx, run.ID, source, r.Hash); !errors.Is(err, ingest.ErrIntegrity) {
		t.Fatal("modified artifact accepted", err)
	}
	prod, registry, _ := newLibrary(t, false)
	fixture, body := parser.Development("ar", "1", "")
	path := filepath.Join(t.TempDir(), "fixture")
	if err := os.WriteFile(path, body, 0600); err != nil {
		t.Fatal(err)
	}
	artifact, err := ingest.Acquire(ctx, prod.dir, fixture, path, false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := prod.StageImport(ctx, registry.Hash, fixture, artifact, false); !errors.Is(err, ingest.ErrPermission) {
		t.Fatal("production fixture isolation", err)
	}
}

func TestHadithConcurrencyAndRegistryCompatibility(t *testing.T) {
	ctx := context.Background()
	s, r, dir := newLibrary(t, true)
	if err := s.SeedHadithDevelopment(ctx); err != nil {
		t.Fatal(err)
	}
	if err := s.SeedHadithDevelopment(ctx); err != nil {
		t.Fatal("repeat fixtures", err)
	}
	source, run := stageHadithTest(t, s, r, "ar", "2", "")
	copyRegistry := *r
	copyRegistry.Scope += "; SYNTHETIC unrelated metadata test"
	raw, _ := json.Marshal(copyRegistry)
	revised, err := catalog.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Migrate(ctx, revised, "M3a-test"); err != nil {
		t.Fatal(err)
	}
	if err := s.ApproveImport(ctx, run.ID, run.ReportSHA256, "SYNTHETIC reviewer", true, true, source, revised.Hash); err != nil {
		t.Fatal("unrelated registry change invalidated unchanged source/report", err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	reader, err := Open(ctx, dir, false, false)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := reader.Hadith(ctx, hadithDocument("synthetic-hadith-ar", "sample-1"), ""); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
}

func TestUpgradeM2Catalogue(t *testing.T) {
	for _, seed := range []bool{false, true} {
		t.Run(fmt.Sprint(seed), func(t *testing.T) {
			s, r, _ := newLibrary(t, seed)
			ctx := context.Background()
			// Reconstitute exactly the predecessor schema using unchanged migration 002.
			// Only this test-owned database is changed; no retained review material is used.
			if _, err := s.db.Exec(`DROP VIEW permitted_releases; DROP INDEX document_version_release_edition; DROP VIEW admitted_imports; DROP VIEW active_sources; DROP TABLE reference_publications; DROP TABLE reference_validations; DROP TABLE editorial_sources; DROP TABLE editorial_policies; DROP TABLE scholarly_locators; DROP TABLE person_roles; DROP TABLE source_traditions; DROP VIEW restricted_artifact_hashes; DROP TRIGGER withdrawal_source_guard; DROP TRIGGER withdrawal_source_insert;
		DROP TRIGGER withdrawal_release_insert; DROP TRIGGER withdrawal_release_guard;
		DROP TRIGGER operational_mode_guard; DROP TABLE release_activations; DROP TABLE withdrawal_entries; DROP TABLE operation_state; DROP TABLE restore_provider_rechecks;
		DROP VIEW dossier_current; DROP VIEW dossier_public_revisions;
		DROP TABLE dossier_fts; DROP TABLE dossier_publications; DROP TABLE dossier_reviews; DROP TABLE dossier_evidence; DROP TABLE dossier_topics;
		DROP TABLE dossier_sections; DROP TABLE dossier_revisions; DROP TABLE dossiers;
		DROP VIEW permitted_passages; DROP VIEW readable_versions; DROP VIEW permitted_versions;
		DROP TABLE external_resources; DROP TABLE writing_relationships; DROP TABLE writing_components; DROP TABLE writing_subjects; DROP TABLE writing_credits; DROP TABLE writing_entries; DROP TABLE writing_topics; DROP TABLE institutions;
		DROP TABLE passage_relationships; DROP TABLE book_components; DROP TABLE book_entries; DROP TABLE book_sections; DROP TABLE book_volumes; DROP TABLE book_work_links; DROP TABLE book_titles; DROP TABLE scholar_relationships; DROP TABLE scholars;
 DROP TABLE dua_reference_reviews; DROP TABLE dua_mappings; DROP TABLE dua_components; DROP TABLE dua_entries; DROP TABLE dua_chapters; DROP TABLE dua_editions;
 DROP INDEX editorial_review_version; DROP INDEX import_release_identity;
		DROP TABLE hadith_relationships; DROP TABLE grade_assertions; DROP TABLE hadith_components; DROP TABLE hadith_numbers; DROP TABLE hadith_entries; DROP TABLE hadith_sections; DROP TABLE hadith_release_details; DROP TABLE staged_hadith; DROP TABLE hadith_editions; DROP TABLE hadith_collections;
		DELETE FROM schema_migrations WHERE version>=3;`); err != nil {
				t.Fatal(err)
			}
			sequence, err := migrations()
			if err != nil {
				t.Fatal(err)
			}
			_, views, ok := strings.Cut(sequence[1], "DROP VIEW readable_versions;")
			if !ok {
				t.Fatal("predecessor views missing")
			}
			if _, err := s.db.Exec(views); err != nil {
				t.Fatal(err)
			}
			if err := s.CheckSchema(ctx); !errors.Is(err, ErrIntegrity) {
				t.Fatal("pending migration accepted", err)
			}
			if err := s.Migrate(ctx, r, "M3a-test"); err != nil {
				t.Fatal(err)
			}
			if err := s.Verify(ctx); err != nil {
				t.Fatal(err)
			}
			if seed {
				d, err := s.Document(ctx, "synthetic-arabic", "")
				if err != nil || !strings.Contains(d.Original, "نَصٌّ") {
					t.Fatal("M2 development originals lost", err)
				}
			}
			var count int
			if err := s.db.QueryRow(`SELECT count(*) FROM schema_migrations`).Scan(&count); err != nil || count != 12 {
				t.Fatal(count, err)
			}
		})
	}
}
