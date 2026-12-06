// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/catalog/acquisition_test.go

package catalog

import "testing"

func TestQualifiedPublicEditionURLsCannotBecomeAPIsOrArbitraryDownloads(t *testing.T) {
	r, err := Load("")
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"oxford-nahj-qutbuddin-2024", "thaqalayn-kafi-intelligence-ar", "thaqalayn-kumayl-ar"} {
		var source Source
		for _, s := range r.Sources {
			if s.ID == id {
				source = s
			}
		}
		if _, ok := source.QualifiedArtifactURL(); !ok {
			t.Fatal("qualified original missing", id)
		}
		for _, url := range []string{"http://127.0.0.1/private", "https://thaqalayn.com/api/books", "https://ora.ox.ac.uk/arbitrary-file", "https://evil.example/edition"} {
			changed := source
			changed.Acquisition.URL = &url
			changed.URL = url
			if _, ok := changed.QualifiedArtifactURL(); ok {
				t.Fatal("unqualified acquisition path accepted", id, url)
			}
		}
	}
}
