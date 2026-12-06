// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/web/publication_test.go

package web

import (
	"crypto/sha256"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lex0de/shiapedia/internal/catalog"
	"github.com/lex0de/shiapedia/internal/ingest"
	parser "github.com/lex0de/shiapedia/internal/ingest/books"
	"github.com/lex0de/shiapedia/internal/store"
)

func TestOriginalPDFRoutesRecheckPublicationAndBoundPages(t *testing.T) {
	h, s, dir := hadithSiteLibrary(t)
	ctx := t.Context()
	source, _ := parser.Development("en", "", 1)
	source.ID = "synthetic-original-pdf-v1-web"
	spec := source.Book
	spec.EditionID = source.ID
	spec.Format = "original-pdf"
	spec.Volumes = 1
	spec.ExpectedChapters = 1
	raw := []byte("%PDF-1.7\nSYNTHETIC HTTP byte-delivery fixture only.\n%%EOF\n")
	spec.Bytes = int64(len(raw))
	spec.SHA256 = ingest.Hash(raw)
	spec.InventorySHA256 = fmt.Sprintf("%x", sha256.Sum256([]byte("publication\n")))
	spec.ChapterInventory = spec.InventorySHA256
	spec.Document = &catalog.OriginalPublication{Pages: 1, Evidence: "SYNTHETIC test inventory", Entries: []catalog.PublicationEntry{{ID: "publication", Page: 1, Evidence: "SYNTHETIC fixture"}}}
	file := filepath.Join(t.TempDir(), "original.pdf")
	if err := os.WriteFile(file, raw, 0600); err != nil {
		t.Fatal(err)
	}
	_, _, registry, err := s.State(ctx)
	if err != nil {
		t.Fatal(err)
	}
	a, err := ingest.Acquire(ctx, dir, source, file, false)
	if err != nil {
		t.Fatal(err)
	}
	run, err := s.StageImport(ctx, registry, source, a, false)
	if err != nil {
		t.Fatal(err)
	}
	path := "/books/" + spec.CollectionID + "/" + spec.EditionID + "/original"
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", path+"?version=private", nil))
	if w.Code != 404 {
		t.Fatal("unpublished bytes", w.Code)
	}
	if err := s.ApproveImport(ctx, run.ID, run.ReportSHA256, "SYNTHETIC workflow fixture", true, true, source, registry); err != nil {
		t.Fatal(err)
	}
	if err := s.PromoteImport(ctx, run.ID, source, registry); err != nil {
		t.Fatal(err)
	}
	readings, _, err := s.ReadBook(ctx, store.BookQuery{Work: spec.CollectionID, Edition: spec.EditionID})
	if err != nil || len(readings) != 1 {
		t.Fatal(err)
	}
	path += "?version=" + readings[0].Version
	w = httptest.NewRecorder()
	req := httptest.NewRequest("GET", path, nil)
	req.Header.Set("Range", "bytes=0-7")
	h.ServeHTTP(w, req)
	if w.Code != 206 || w.Body.String() != string(raw[:8]) || w.Header().Get("Cache-Control") != "no-store" || !strings.Contains(w.Header().Get("Content-Security-Policy"), "sandbox") {
		t.Fatal("PDF delivery boundary", w.Code, w.Header())
	}
	for _, p := range []string{path + "&page=0", path + "&page=2", path + "&page=bad"} {
		w = httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", p, nil))
		if w.Code != 400 {
			t.Fatal(p, w.Code)
		}
	}
	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", path+"&page=1", nil))
	if w.Code != 303 || !strings.HasSuffix(w.Header().Get("Location"), "#page=1") {
		t.Fatal("file page navigation", w.Code)
	}
	d, err := s.Document(ctx, readings[0].ID, readings[0].Version)
	if err != nil {
		t.Fatal(err)
	}
	choices, err := s.DossierChoices(ctx, d.CitationID, "", "")
	if err != nil || len(choices) != 0 {
		t.Fatal("PDF metadata offered as a religious quotation", err)
	}
	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/evidence?q=Original+PDF+navigation&corpus=book", nil))
	if w.Code != 200 || strings.Contains(w.Body.String(), "<blockquote") {
		t.Fatal("PDF metadata presented as original religious wording", w.Code)
	}
}
