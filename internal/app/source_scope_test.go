// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/app/source_scope_test.go

package app

import (
	"testing"

	"github.com/lex0de/shiapedia/internal/catalog"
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
