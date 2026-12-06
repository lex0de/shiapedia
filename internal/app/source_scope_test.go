// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/app/source_scope_test.go

package app

import (
	"testing"

	"github.com/lex0de/shiapedia/internal/catalog"
	"github.com/lex0de/shiapedia/internal/config"
)

func TestAcquisitionAndPublicationScopeFilters(t *testing.T) {
	for _, args := range [][]string{{"sources", "acquire-eligible", "--language", "en"}, {"sources", "references", "--corpus", "devotional"}, {"sources", "publish-references", "--language", "en", "--confirm", "local-reference"}} {
		if _, err := parse(args); err != nil {
			t.Fatal("implemented batch filter rejected", args, err)
		}
	}
	r, err := catalog.Load("")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		id   string
		opts options
		want bool
	}{
		{"oxford-nahj-qutbuddin-2024", options{language: "en"}, true},
		{"thaqalayn-kumayl-ar", options{language: "en"}, false},
		{"thaqalayn-kumayl-ar", options{corpus: "devotional"}, true},
		{"oxford-nahj-qutbuddin-2024", options{corpus: "devotional"}, false},
		{"oxford-nahj-qutbuddin-2024", options{corpus: "original-document"}, true},
		{"thaqalayn-kafi-volume1-en", options{corpus: "partial"}, true},
		{"oxford-nahj-qutbuddin-2024", options{corpus: "structured-text"}, false},
		{"thaqalayn-kafi-volume1-en", options{corpus: "structured-text"}, true},
		{"tanzil-qarai-en", options{corpus: "structured-text"}, true},
	} {
		source, err := sourceByID(r, tc.id)
		if err != nil {
			t.Fatal(err)
		}
		if got := sourceSelected(source, tc.opts); got != tc.want {
			t.Fatal(tc.id, tc.opts, got)
		}
	}
}

func TestSourceInventoryUsesTheSameCorpusSelection(t *testing.T) {
	r, err := catalog.Load("")
	if err != nil {
		t.Fatal(err)
	}
	for _, corpus := range []string{"structured-text", "original-document"} {
		view, err := readSourceInventory(t.Context(), config.Config{DataDir: t.TempDir()}, r, options{command: "sources inventory", corpus: corpus})
		if err != nil {
			t.Fatal(err)
		}
		seen := map[string]bool{}
		for _, row := range view.Entries {
			seen[row.Source.ID] = true
		}
		if corpus == "structured-text" && (!seen["openiti-imami-al-kafi"] || seen["oxford-nahj-qutbuddin-2024"]) || corpus == "original-document" && (!seen["oxford-nahj-qutbuddin-2024"] || seen["openiti-imami-al-kafi"]) {
			t.Fatal("inventory disagrees with acquisition selection", corpus, seen)
		}
	}
}
