// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/ingest/books/openiti_v4_test.go

package books

import (
	"bufio"
	"strings"
	"testing"

	"github.com/lex0de/shiapedia/internal/hadith"
)

func TestOpenITIV4UnpaginatedSectionsAndExplicitVerseRanges(t *testing.T) {
	s, _ := Development("ar", "", 1)
	s.Book.OpenITIProfile = "imami-2026-v4"
	input := "######OpenITI#\n#META#Header#End#\n### | SYNTHETIC commentary-file label\n### || [112.1-4]\n# SYNTHETIC filing card, not religious text.\n### || Unmapped source heading\n# Another SYNTHETIC card.\n"
	var records []hadith.Record
	err := openITI(t.Context(), bufio.NewScanner(strings.NewReader(input)), s, func(hadith.Header) error { return nil }, func(v hadith.Record) error { records = append(records, v); return nil })
	if err != nil {
		t.Fatal(err)
	}
	var mapped, unmapped bool
	for _, v := range records {
		if strings.HasPrefix(v.Passages[0].Text, "SYNTHETIC filing") {
			mapped = v.Location.Semantic != nil && v.Location.Semantic.Locator == "112:1-4"
		}
		if strings.HasPrefix(v.Passages[0].Text, "Another") {
			unmapped = v.Location.Semantic == nil
		}
		if v.Location.Basis != "section" || v.Location.Page != "" {
			t.Fatal("invented pagination")
		}
	}
	if !mapped || !unmapped {
		t.Fatal("source range membership lost")
	}
	for _, title := range []string{"[2.255]", "[112.1-4]"} {
		if sourceVerseRange(title, "test-uri", 1) == nil {
			t.Fatal(title)
		}
	}
	for _, title := range []string{"2:255", "[2.999]", "[112.4-1]", "[0.1]", "[115.1]", "[2.255] extra"} {
		if sourceVerseRange(title, "test-uri", 1) != nil {
			t.Fatal("inferred range", title)
		}
	}
	if err := openITI(t.Context(), bufio.NewScanner(strings.NewReader(input+"PageV01P001\n")), s, func(hadith.Header) error { return nil }, func(hadith.Record) error { return nil }); err == nil {
		t.Fatal("paginated artifact accepted by unpaginated profile")
	}
}
