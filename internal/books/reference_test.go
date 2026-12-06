// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/books/reference_test.go

package books

import "testing"

func TestExplicitVolumeReferenceIsNotAnInventedPage(t *testing.T) {
	for _, input := range []string{"Al-Kafi, volume 1", "Al-Kafi volume 1", "الكافي المجلد ١"} {
		r := ParseReference(input)
		if r.Volume != "1" || r.Page != "" || r.Section != "" {
			t.Fatal(input, r)
		}
	}
	r := ParseReference("Al-Kafi 1/25")
	if r.Volume != "1" || r.Page != "25" {
		t.Fatal(r)
	}
}
