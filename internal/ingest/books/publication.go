// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/ingest/books/publication.go

package books

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"io"

	model "github.com/lex0de/shiapedia/internal/books"
	"github.com/lex0de/shiapedia/internal/catalog"
	"github.com/lex0de/shiapedia/internal/hadith"
)

// publication retains an exact qualified PDF. It does not extract quotations or
// claim generic PDF safety from signature checks. Real reference admission also
// requires the individually investigated exact artifact and source evidence.
func publication(ctx context.Context, r io.Reader, s catalog.Source, head func(hadith.Header) error, emit func(hadith.Record) error) error {
	spec := s.Book
	if spec == nil || spec.Document == nil || spec.Document.Validate() != nil {
		return fmt.Errorf("missing PDF inventory")
	}
	h := sha256.New()
	var prefix [8]byte
	if _, err := io.ReadFull(r, prefix[:]); err != nil {
		return err
	}
	if !bytes.HasPrefix(prefix[:], []byte("%PDF-1.")) && !bytes.HasPrefix(prefix[:], []byte("%PDF-2.")) {
		return fmt.Errorf("PDF signature missing")
	}
	h.Write(prefix[:])
	n, err := io.Copy(h, io.LimitReader(&cancelReader{ctx, r}, spec.MaxBytes+1-8))
	if err != nil {
		return err
	}
	if n+8 != spec.Bytes || fmt.Sprintf("%x", h.Sum(nil)) != spec.SHA256 {
		return fmt.Errorf("PDF differs from qualified original")
	}
	header := hadith.Header{Format: spec.Format, CollectionID: spec.CollectionID, EditionID: spec.EditionID, Language: spec.Language, Version: spec.Version, Book: &model.Header{Volumes: []string{"1"}}, Sections: []hadith.Section{{ID: "publication", Kind: "section", Position: 1, English: "Original electronic publication", Arabic: "النسخة الإلكترونية الأصلية"}}}
	if err := head(header); err != nil {
		return err
	}
	for i, e := range spec.Document.Entries {
		loc := &model.Location{Volume: "1", Basis: "digital", Page: fmt.Sprintf("file-%d", e.Page)}
		if e.Kind != "" {
			loc.Semantic = &model.SemanticLocator{Kind: e.Kind, Locator: e.Number, Evidence: e.Evidence}
		}
		rec := hadith.Record{ID: e.ID, Position: i + 1, Chapter: "publication", URL: s.URL, Location: loc, Passages: []hadith.Component{{Role: "editorial", Text: fmt.Sprintf("Original PDF navigation: %s. File page %d of %d. %s No structured quotation extraction is installed.", e.ID, e.Page, spec.Document.Pages, e.Evidence), Language: spec.Language, SourceID: s.ID, Permissions: s.Rights.Permissions}}}
		if err := emit(rec); err != nil {
			return err
		}
	}
	return ctx.Err()
}

type cancelReader struct {
	ctx context.Context
	r   io.Reader
}

func (r *cancelReader) Read(b []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.r.Read(b)
}
