// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/ingest/books/devotion.go

package books

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	model "github.com/lex0de/shiapedia/internal/books"
	"github.com/lex0de/shiapedia/internal/catalog"
	"github.com/lex0de/shiapedia/internal/hadith"
	parser "github.com/lex0de/shiapedia/internal/ingest/hadith"
)

func devotion(ctx context.Context, r io.Reader, s catalog.Source, head func(hadith.Header) error, emit func(hadith.Record) error) error {
	spec := s.Book
	if spec.Language != "ar" || spec.MaxBytes > 8<<20 {
		return fmt.Errorf("only individually qualified Arabic devotional snapshots are supported")
	}
	b, err := io.ReadAll(io.LimitReader(&cancelReader{ctx, r}, spec.MaxBytes+1))
	if err != nil || int64(len(b)) > spec.MaxBytes {
		return fmt.Errorf("devotional artifact exceeds bound")
	}
	raw, err := parser.PublicDevotion(b)
	if err != nil {
		return err
	}
	var d struct {
		ID      int
		Path    string
		English string `json:"name_en"`
		Arabic  string `json:"name_ar"`
		Lines   []struct {
			ID, Number int
			Arabic     string `json:"text_ar"`
		} `json:"DuaVerse"`
	}
	if err := json.Unmarshal(raw, &d); err != nil {
		return err
	}
	if !catalog.ValidID(d.Path) || len(d.Lines) < 1 || len(d.Lines) > 2000 || d.Arabic == "" || s.URL != "https://thaqalayn.com/duas/"+d.Path {
		return fmt.Errorf("devotional source identity differs")
	}
	h := hadith.Header{Format: spec.Format, CollectionID: spec.CollectionID, EditionID: spec.EditionID, Language: spec.Language, Version: spec.Version, Book: &model.Header{Volumes: []string{"1"}}, Sections: []hadith.Section{{ID: d.Path, Kind: "section", Arabic: d.Arabic, English: d.English, Position: 1}}}
	if err := head(h); err != nil {
		return err
	}
	seen := map[int]bool{}
	texts := make([]string, len(d.Lines))
	for i, l := range d.Lines {
		if l.Number != i+1 || l.ID < 1 || seen[l.ID] || l.Arabic == "" || strings.HasPrefix(l.Arabic, "$") {
			return fmt.Errorf("devotional source line inventory differs")
		}
		seen[l.ID] = true
		texts[i] = l.Arabic
	}
	kind := "supplication"
	if strings.HasPrefix(d.Path, "ziyarat-") || strings.HasPrefix(d.Path, "ziyrat-") {
		kind = "ziyarat"
	}
	rec := hadith.Record{ID: d.Path, Position: 1, Chapter: d.Path, URL: s.URL, Location: &model.Location{Volume: "1", Basis: "section", Semantic: &model.SemanticLocator{Kind: kind, Locator: d.Path, Evidence: fmt.Sprintf("Exact Thaqalayn public item %d; %d explicitly numbered source segments preserved in source order, joined only by newlines. No devotional occasion, repetition, rewards or authenticity inferred.", d.ID, len(d.Lines))}}, Passages: []hadith.Component{{Role: "body", Text: strings.Join(texts, "\n"), Language: "ar", SourceID: s.ID, Permissions: s.Rights.Permissions}}}
	return emit(rec)
}
