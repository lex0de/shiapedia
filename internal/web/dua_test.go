// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/web/dua_test.go

package web

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/lex0de/shiapedia/internal/catalog"
	"github.com/lex0de/shiapedia/internal/config"
	"github.com/lex0de/shiapedia/internal/ingest"
	parser "github.com/lex0de/shiapedia/internal/ingest/dua"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/lex0de/shiapedia/internal/store"
)

func TestDuaRoutes(t *testing.T) {
	h, s := hadithSite(t)
	ctx := context.Background()
	test := func(path string, status int, word string) {
		t.Helper()
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != status || !strings.Contains(w.Body.String(), word) || strings.Contains(w.Body.String(), "duaprivatecanary") {
			t.Fatalf("%s: %d, wanted %d containing %q", path, w.Code, status, word)
		}
	}
	test("/duas", 200, "No complete structured devotional collection is installed")
	test("/adhkar/waking", 200, "No admitted text")
	if err := s.SeedDuaDevelopment(ctx); err != nil {
		t.Fatal(err)
	}
	records, err := s.DuaRead(ctx, store.DuaSelection{Edition: "synthetic-dua-ar", Chapter: "cards", Mode: "arabic"})
	if err != nil || len(records) == 0 {
		t.Fatal(err)
	}
	path := records[0].Path()
	for _, p := range []string{"/duas", "/duas/hisn-al-muslim", "/duas/hisn-al-muslim/synthetic-dua-ar", "/duas/hisn-al-muslim/synthetic-dua-ar/chapters/cards", "/duas/topics/morning", "/adhkar/morning?print=1", "/adhkar/evening", "/adhkar/waking", "/adhkar/sleeping", "/adhkar/after-salah", path} {
		test(p, 200, "SYNTHETIC")
	}
	test(path+"&mode=english", 200, "invented reading card")
	test(path+"&print=1", 200, "Biṭāqah")
	test(path, 200, "https://library.example/duas/")
	test("/duas/hisn-al-muslim/synthetic-dua-ar/no-such", 404, "unavailable")
	test("/adhkar/morning?mode=x", 400, "Invalid")
	test("/search?corpus=dua&q=bitaqah&context=morning", 200, "Dua transliteration")
	test("/documents/"+records[0].ID+"/versions/"+records[0].Version, 303, "/duas/")
}

func TestDuaDeniedPrint(t *testing.T) {
	ctx := context.Background()
	source, body := parser.Development("en", nil)
	body = bytes.ReplaceAll(body, []byte(`"export":"allow"`), []byte(`"export":"deny"`))
	source.Dua.SHA256 = ingest.Hash(body)
	source.Dua.Bytes = int64(len(body))
	f := filepath.Join(t.TempDir(), "local.jsonl")
	if err := os.WriteFile(f, body, 0600); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	// Use the operator's data root: retained artifacts must be independently re-openable.
	cfg, err := catalog.Load("")
	if err != nil {
		t.Fatal(err)
	}
	dev, err := store.Open(ctx, filepath.Join(dir, "library"), true, true)
	if err != nil {
		t.Fatal(err)
	}
	defer dev.Close()
	if err := dev.Migrate(ctx, cfg, "test"); err != nil {
		t.Fatal(err)
	}
	if err := dev.SeedDevelopment(ctx); err != nil {
		t.Fatal(err)
	}
	a, err := ingest.Acquire(ctx, filepath.Join(dir, "library"), source, f, false)
	if err != nil {
		t.Fatal(err)
	}
	run, err := dev.StageImport(ctx, cfg.Hash, source, a, false)
	if err != nil {
		t.Fatal(err)
	}
	if err := dev.ApproveImport(ctx, run.ID, run.ReportSHA256, "Synthetic tester", true, true, source, cfg.Hash); err != nil {
		t.Fatal(err)
	}
	if err := dev.PromoteImport(ctx, run.ID, source, cfg.Hash); err != nil {
		t.Fatal(err)
	}
	settings, err := config.Load(map[string]string{"data-dir": filepath.Join(dir, "library")}, func(string) (string, bool) { return "", false })
	if err != nil {
		t.Fatal(err)
	}
	h, err := New(ctx, settings, dev, cfg, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	for _, route := range []string{"/adhkar/morning", "/duas/hisn-al-muslim/synthetic-dua-en/chapters/cards"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", route, nil))
		if w.Code != 200 || strings.Contains(w.Body.String(), "Copy edition text") {
			t.Fatal("copy permission", w.Code)
		}
		w = httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", route+"?print=1", nil))
		if w.Code != 403 || strings.Contains(w.Body.String(), "An invented reading card") {
			t.Fatal("print permission", w.Code)
		}
	}
}
