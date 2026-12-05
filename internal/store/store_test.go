// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/store/store_test.go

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
	"time"

	"github.com/lex0de/shiapedia/internal/catalog"
	"github.com/lex0de/shiapedia/internal/search"
)

func newLibrary(t *testing.T, seed bool) (*Store, *catalog.Registry, string) {
	t.Helper()
	ctx := context.Background()
	dir := filepath.Join(t.TempDir(), "library")
	r, err := catalog.Load("")
	if err != nil {
		t.Fatal(err)
	}
	s, err := Open(ctx, dir, true, true)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := s.Close(); err != nil {
			t.Error(err)
		}
	})
	if err := s.Migrate(ctx, r, "test"); err != nil {
		t.Fatal(err)
	}
	if seed {
		if err := s.SeedDevelopment(ctx); err != nil {
			t.Fatal(err)
		}
	}
	return s, r, dir
}

func TestMigrations(t *testing.T) {
	s, r, dir := newLibrary(t, false)
	ctx := context.Background()
	if err := s.Migrate(ctx, r, "test"); err != nil {
		t.Fatal(err)
	}
	if err := s.Verify(ctx); err != nil {
		t.Fatal(err)
	}
	var count int
	if err := s.db.QueryRow("SELECT count(*) FROM schema_migrations").Scan(&count); err != nil || count != 11 {
		t.Fatalf("count=%d err=%v", count, err)
	}
	if _, err := s.db.Exec("UPDATE schema_migrations SET sha256=?", strings.Repeat("0", 64)); err != nil {
		t.Fatal(err)
	}
	if err := s.Migrate(ctx, r, "test"); !errors.Is(err, ErrIntegrity) {
		t.Fatalf("modified migration accepted: %v", err)
	}
	if _, err := s.db.Exec("DELETE FROM schema_migrations WHERE version>1"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec("UPDATE schema_migrations SET sha256=?,version=99", migrationHash()); err != nil {
		t.Fatal(err)
	}
	if err := s.CheckSchema(ctx); !errors.Is(err, ErrIntegrity) {
		t.Fatal("newer migration accepted", err)
	}
	info, err := os.Stat(filepath.Join(dir, "library.sqlite"))
	if err != nil || info.Mode().Perm() != 0600 {
		t.Fatalf("private database: %v %v", info, err)
	}
}

func TestRegistryBackupAndRestore(t *testing.T) {
	s, r, dir := newLibrary(t, true)
	ctx := context.Background()
	copyRegistry := *r
	copyRegistry.Scope += "; test revision"
	revisedBytes, err := json.Marshal(copyRegistry)
	if err != nil {
		t.Fatal(err)
	}
	revised, err := catalog.Parse(revisedBytes)
	if err != nil {
		t.Fatal(err)
	}
	copyRegistry = *revised
	if err := s.CheckRegistry(ctx, &copyRegistry); !errors.Is(err, ErrIntegrity) {
		t.Fatal("stale snapshot accepted")
	}
	if err := s.Migrate(ctx, &copyRegistry, "test"); err != nil {
		t.Fatal(err)
	}
	files, err := filepath.Glob(filepath.Join(dir, "backups", "*.sqlite"))
	if err != nil || len(files) != 1 {
		t.Fatalf("backup %v %v", files, err)
	}
	b, err := os.ReadFile(files[0])
	if err != nil {
		t.Fatal(err)
	}
	restore := filepath.Join(t.TempDir(), "restored")
	if err := os.Mkdir(restore, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(restore, "library.sqlite"), b, 0600); err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(ctx, restore, true, false)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	if err := reopened.Verify(ctx); err != nil {
		t.Fatal(err)
	}
	if err := reopened.CheckRegistry(ctx, r); err != nil {
		t.Fatal(err)
	}
	d, err := reopened.Document(ctx, "synthetic-arabic", "")
	if err != nil || !strings.Contains(d.Original, "نَصٌّ") {
		t.Fatalf("restored: %+v %v", d, err)
	}
}

func TestAtomicFixturesAndConstraints(t *testing.T) {
	s, _, _ := newLibrary(t, false)
	ctx := context.Background()
	var payload struct {
		Notice    string
		Documents []fixtureDocument
	}
	if err := json.Unmarshal(developmentFixture, &payload); err != nil {
		t.Fatal(err)
	}
	payload.Documents = append(payload.Documents, payload.Documents[0])
	bad, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.publishDevelopment(ctx, bad); err == nil {
		t.Fatal("duplicate accepted")
	}
	development, _, _, err := s.State(ctx)
	if err != nil || development {
		t.Fatal("development marker escaped rollback")
	}
	var count int
	if err := s.db.QueryRow("SELECT count(*) FROM documents").Scan(&count); err != nil || count != 0 {
		t.Fatalf("partial publication %d %v", count, err)
	}
	if err := s.Verify(ctx); err != nil {
		t.Fatal(err)
	}
	if err := s.SeedDevelopment(ctx); err != nil {
		t.Fatal(err)
	}
	if err := s.SeedDevelopment(ctx); err == nil {
		t.Fatal("nonempty library reseeded")
	}
	for _, statement := range []string{
		"UPDATE passages SET original='changed'",
		"DELETE FROM passages",
		"UPDATE document_versions SET record_locator='fake'",
		"UPDATE editorial_reviews SET reviewer='invented'",
		"INSERT INTO documents VALUES('bad','absent','bad')",
		"UPDATE editions SET active_release_id='synthetic-ar-edition-release' WHERE id='synthetic-en-edition'",
		"UPDATE rights_grants SET display='yes'",
		"INSERT INTO passages(version_id,source_key,ordinal,language,original,sha256) SELECT version_id,'appended',99,language,original,sha256 FROM passages LIMIT 1",
	} {
		if _, err := s.db.Exec(statement); err == nil {
			t.Errorf("constraint accepted: %s", statement)
		}
	}
	if err := s.Verify(ctx); err != nil {
		t.Fatal(err)
	}
}

func TestIndependentCapabilities(t *testing.T) {
	s, _, _ := newLibrary(t, true)
	ctx := context.Background()
	if _, err := s.db.Exec("UPDATE rights_grants SET \"index\"='unknown' WHERE edition_id='synthetic-ar-edition'"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Document(ctx, "synthetic-arabic", ""); err != nil {
		t.Fatal("index denial incorrectly blocks permitted reader", err)
	}
	q, err := search.Compile("نص", "normalized")
	if err != nil {
		t.Fatal(err)
	}
	results, err := s.Search(ctx, q, "")
	if err != nil || len(results.Documents) != 0 {
		t.Fatal("unknown index permission did not fail closed", err)
	}
	if _, err := s.db.Exec("UPDATE rights_grants SET store='unknown' WHERE source_id='synthetic-open' AND edition_id IS NULL"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Citation(ctx, "cite-synthetic-arabic"); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("unknown storage grant leaked citation", err)
	}
	page, err := s.Browse(ctx, "")
	if err != nil || len(page.Documents) != 0 {
		t.Fatal("unknown source grant leaked browse records", err)
	}
}

func TestProductionSearchAndRights(t *testing.T) {
	s, _, _ := newLibrary(t, true)
	ctx := context.Background()
	for _, tc := range []struct {
		input, mode string
		count       int
	}{
		{"نَصٌّ تَجْرِيبِيٌّ", "exact", 1},
		{"نص تجريبي", "exact", 0},
		{"مكتبة", "normalized", 2}, {"نص تجريبي", "normalized", 1}, {"quiet room", "normalized", 1}, {"QUIET READING", "normalized", 1}, {"quiet reading room", "exact", 1}, {"Quiet reading room", "exact", 0}, {"quiet  reading room", "exact", 0}, {"Tawhid", "normalized", 1}, {"Tawheed", "normalized", 1}, {"١٢٣", "normalized", 2}, {"۱۲۳", "normalized", 2}, {"shared-editor", "normalized", 3}, {"privatebluebook", "normalized", 0}, {"SYNTHETIC_DENIED_BODY_SENTINEL", "exact", 0}, {`x" OR * NOT near()`, "normalized", 0}, {`' OR 1=1 --`, "exact", 0},
	} {
		t.Run(tc.input+tc.mode, func(t *testing.T) {
			q, err := search.Compile(tc.input, tc.mode)
			if err != nil {
				t.Fatal(err)
			}
			page, err := s.Search(ctx, q, "")
			if err != nil {
				t.Fatal(err)
			}
			if len(page.Documents) != tc.count {
				t.Fatalf("got %d want %d", len(page.Documents), tc.count)
			}
			for _, d := range page.Documents {
				if strings.Contains(d.Original, "BODY_SENTINEL") {
					t.Fatal("restricted snippet")
				}
			}
		})
	}
	for _, id := range []string{"synthetic-denied", "synthetic-unknown", "missing"} {
		if _, err := s.Document(ctx, id, ""); !errors.Is(err, sql.ErrNoRows) {
			t.Fatalf("restricted reader %s: %v", id, err)
		}
		if _, err := s.Citation(ctx, "cite-"+id); !errors.Is(err, sql.ErrNoRows) {
			t.Fatalf("restricted citation %s: %v", id, err)
		}
	}
	d, err := s.Citation(ctx, "cite-synthetic-arabic")
	if err != nil {
		t.Fatal(err)
	}
	original := d.Original
	if _, err := s.Document(ctx, d.ID, d.Version); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec("UPDATE rights_grants SET display='deny' WHERE edition_id='synthetic-ar-edition'"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Document(ctx, d.ID, d.Version); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("historical rights bypass", err)
	}
	q, err := search.Compile("نص", "normalized")
	if err != nil {
		t.Fatal(err)
	}
	page, err := s.Search(ctx, q, "")
	if err != nil || len(page.Documents) != 0 {
		t.Fatalf("index permission leak %+v %v", page, err)
	}
	var retained string
	if err := s.db.QueryRow("SELECT original FROM passages WHERE version_id=?", d.Version).Scan(&retained); err != nil || retained != original {
		t.Fatal("original modified", err)
	}
	if _, err := s.Browse(ctx, "invalid"); !errors.Is(err, ErrCursor) {
		t.Fatal("invalid cursor accepted")
	}
	if err := s.Verify(ctx); err != nil {
		t.Fatal(err)
	}
}

func TestConnectionsLockAndCancellation(t *testing.T) {
	s, r, dir := newLibrary(t, true)
	ctx := context.Background()
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	reader, err := Open(ctx, dir, false, false)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	if err := reader.CheckRegistry(ctx, r); err != nil {
		t.Fatal(err)
	}
	var held []*sql.Conn
	for range 4 {
		conn, err := reader.db.Conn(ctx)
		if err != nil {
			t.Fatal(err)
		}
		held = append(held, conn)
		for _, tc := range []struct {
			sql  string
			want int
		}{{"PRAGMA foreign_keys", 1}, {"PRAGMA trusted_schema", 0}, {"PRAGMA synchronous", 2}, {"PRAGMA query_only", 1}} {
			var actual int
			if err := conn.QueryRowContext(ctx, tc.sql).Scan(&actual); err != nil || actual != tc.want {
				t.Fatalf("%s %d %v", tc.sql, actual, err)
			}
		}
	}
	for _, conn := range held {
		if err := conn.Close(); err != nil {
			t.Fatal(err)
		}
	}
	locked, cancel := context.WithTimeout(ctx, 40*time.Millisecond)
	defer cancel()
	if other, err := Open(locked, dir, true, false); err == nil {
		other.Close()
		t.Fatal("writer bypassed shared service lock")
	}
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := reader.Browse(ctx, ""); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	canceled, cancelNow := context.WithCancel(ctx)
	cancelNow()
	if _, err := reader.Browse(canceled, ""); !errors.Is(err, context.Canceled) {
		t.Fatal("cancellation ignored", err)
	}
	if _, err := reader.db.Exec("DELETE FROM sources"); err == nil {
		t.Fatal("reader wrote database")
	}
	deadline, stop := context.WithTimeout(ctx, 10*time.Millisecond)
	defer stop()
	var n int
	err = reader.db.QueryRowContext(deadline, "WITH RECURSIVE x(n) AS(VALUES(1) UNION ALL SELECT n+1 FROM x WHERE n<100000000) SELECT sum(n) FROM x").Scan(&n)
	if err == nil || deadline.Err() == nil {
		t.Fatal("running query was not interrupted", err)
	}
}

func TestUnsafeFilesystem(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	if err := os.Chmod(dir, 0755); err != nil {
		t.Fatal(err)
	}
	if s, err := Open(ctx, dir, true, true); err == nil {
		s.Close()
		t.Fatal("public data dir accepted")
	}
	private := t.TempDir()
	if err := os.Chmod(private, 0700); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(t.TempDir(), "outside")
	if err := os.WriteFile(target, []byte("untouched"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(private, "library.sqlite")); err != nil {
		t.Fatal(err)
	}
	if s, err := Open(ctx, private, true, true); err == nil {
		s.Close()
		t.Fatal("database symlink accepted")
	}
}

func TestGenerationPagination(t *testing.T) {
	s, _, _ := newLibrary(t, false)
	var payload struct {
		Notice    string
		Documents []fixtureDocument
	}
	if err := json.Unmarshal(developmentFixture, &payload); err != nil {
		t.Fatal(err)
	}
	prototype := payload.Documents[1]
	payload.Documents = nil
	for i := range 25 {
		d := prototype
		d.ID = fmt.Sprintf("synthetic-page-%02d", i)
		payload.Documents = append(payload.Documents, d)
	}
	b, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if err := s.publishDevelopment(ctx, b); err != nil {
		t.Fatal(err)
	}
	first, err := s.Browse(ctx, "")
	if err != nil || len(first.Documents) != 20 || first.Next == "" {
		t.Fatalf("first=%+v err=%v", first, err)
	}
	second, err := s.Browse(ctx, first.Next)
	if err != nil || len(second.Documents) != 5 || second.Next != "" {
		t.Fatalf("second=%+v err=%v", second, err)
	}
	if first.Documents[19].ID >= second.Documents[0].ID {
		t.Fatal("pagination repeats or changes order")
	}
	q, err := search.Compile("quiet", "normalized")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Search(ctx, q, first.Next); !errors.Is(err, ErrCursor) {
		t.Fatal("cross-query cursor accepted")
	}
	if _, err := s.db.Exec("UPDATE library_state SET generation=generation+1"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Browse(ctx, first.Next); !errors.Is(err, ErrCursor) {
		t.Fatal("stale cursor accepted")
	}
}
