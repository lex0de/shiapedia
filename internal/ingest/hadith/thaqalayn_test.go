// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/ingest/hadith/thaqalayn_test.go

package hadith

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/lex0de/shiapedia/internal/catalog"
	model "github.com/lex0de/shiapedia/internal/hadith"
	"github.com/lex0de/shiapedia/internal/rights"
)

func publicTestPage(value any) []byte {
	b, _ := json.Marshal(value)
	push, _ := json.Marshal([]any{1, "a:" + string(b) + "\n"})
	return []byte("<script>self.__next_f.push(" + string(push) + ")</script>")
}

func testPublicSource(language, format string) catalog.Source {
	s := catalog.Source{ID: "test-public-cards", Kind: "hadith", Tradition: "imami"}
	s.Rights.Permissions = rights.Permissions{"fetch": "allow", "store": "allow", "index": "allow", "display": "allow", "export": "allow", "redistribute": "allow"}
	s.Hadith = &catalog.LocalSource{Format: format, EditionID: "test-public-cards-" + language, CollectionID: "al-kafi", Language: language, Version: "test-only-1", ExpectedRecords: 1, MaxBytes: 4 << 20, InventorySHA256: fmt.Sprintf("%x", sha256.Sum256([]byte("hadith-1\n"))), Coverage: "partial"}
	return s
}

func testPublicChapter(arabic any) map[string]any {
	return map[string]any{"hadiths": []any{map[string]any{"id": 1, "number": 1, "text_en": "SYNTHETIC filing card. Not religious material.", "text_ar": arabic, "footnotes": []any{}, "gradings": []any{}}}, "chapter": map[string]any{"number": 0, "name_en": "SYNTHETIC cards", "name_ar": "بطاقات اختبار", "book_section": map[string]any{"number": 1, "volume": map[string]any{"number": 1, "book": map[string]any{"number": 1}}}}}
}

func TestPublicChapterPreservesOriginalTextAndRejectsAmbiguity(t *testing.T) {
	s := testPublicSource("en", "thaqalayn-chapter-html")
	data := testPublicChapter("بطاقة اختبار")
	page := publicTestPage(data)
	var records []model.Record
	report, err := Chapter(t.Context(), bytes.NewReader(page), s, func(model.Header) error { return nil }, func(v model.Record) error { records = append(records, v); return nil })
	if err != nil || report.Records != 1 || records[0].Passages[0].Text != "SYNTHETIC filing card. Not religious material." || records[0].Numbers[0].Value != "1/1/1" {
		t.Fatal(report, err)
	}
	if _, err := Chapter(t.Context(), bytes.NewReader(publicTestPage([]any{data, data})), s, func(model.Header) error { return nil }, func(model.Record) error { return nil }); err == nil {
		t.Fatal("ambiguous public exports accepted")
	}
	data["hadiths"].([]any)[0].(map[string]any)["text_en"] = "$unknown"
	if _, err := Chapter(t.Context(), bytes.NewReader(publicTestPage(data)), s, func(model.Header) error { return nil }, func(model.Record) error { return nil }); err == nil {
		t.Fatal("missing string reference reconstructed")
	}
}

func publicTestBundle(t *testing.T, chapter map[string]any, unsafe bool) []byte {
	t.Helper()
	catalogue := map[string]any{"number": 1, "book_sections": []any{map[string]any{"number": 1, "name_en": "SYNTHETIC cards", "name_ar": "بطاقات اختبار", "chapters": []any{map[string]any{"number": 0, "name_en": "SYNTHETIC cards", "name_ar": "بطاقات اختبار", "num_hadiths": 1}}}}}
	entries := map[string][]byte{"catalogue.html": publicTestPage(catalogue), "chapter-1-1-0.html": publicTestPage(chapter)}
	manifest := struct {
		Format int
		Pages  []map[string]any
	}{Format: 1}
	var out bytes.Buffer
	z := zip.NewWriter(&out)
	for _, name := range []string{"catalogue.html", "chapter-1-1-0.html"} {
		url := "https://thaqalayn.com/book/1"
		if name != "catalogue.html" {
			url = "https://thaqalayn.com/chapter/1/1/0"
		}
		data := entries[name]
		manifest.Pages = append(manifest.Pages, map[string]any{"File": name, "URL": url, "SHA256": fmt.Sprintf("%x", sha256.Sum256(data)), "Bytes": len(data)})
		header := &zip.FileHeader{Name: name, Method: zip.Deflate}
		if unsafe && name != "catalogue.html" {
			header.SetMode(os.ModeSymlink | 0600)
		}
		f, err := z.CreateHeader(header)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := f.Write(data); err != nil {
			t.Fatal(err)
		}
	}
	f, err := z.Create("manifest.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.NewEncoder(f).Encode(manifest); err != nil {
		t.Fatal(err)
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

func TestPublicVolumeIndependentEnglishAndOriginalNotes(t *testing.T) {
	data := testPublicChapter(nil) // Missing Arabic must not block a present independent English edition.
	report := data["hadiths"].([]any)[0].(map[string]any)
	report["footnotes"] = []any{map[string]any{"text_en": "<script>TEST ONLY untrusted original note</script>", "text_ar": nil, "author": map[string]any{"name_en": "SYNTHETIC note author", "name_ar": "كاتب تجريبي"}}}
	raw := publicTestBundle(t, data, false)
	s := testPublicSource("en", "thaqalayn-volume-zip")
	var records []model.Record
	result, err := Volume(t.Context(), bytes.NewReader(raw), s, func(model.Header) error { return nil }, func(v model.Record) error { records = append(records, v); return nil })
	if err != nil || result.Records != 1 || result.Notes != 1 || records[0].Passages[1].Text != "<script>TEST ONLY untrusted original note</script>" || records[0].Passages[1].Scholar != "SYNTHETIC note author" || records[0].Numbers[0].Value != "1/1/0/1" {
		t.Fatal(result, err)
	}
	s.Hadith.Language = "ar"
	if _, err := Volume(t.Context(), bytes.NewReader(raw), s, func(model.Header) error { return nil }, func(model.Record) error { return nil }); err == nil || !strings.Contains(err.Error(), "source report IDs [1]") {
		t.Fatal("missing Arabic reconstruction", err)
	}
	if _, err := Volume(t.Context(), bytes.NewReader(publicTestBundle(t, data, true)), s, func(model.Header) error { return nil }, func(model.Record) error { return nil }); err == nil {
		t.Fatal("symlink bundle accepted")
	}
}

func FuzzPublicChapterFrames(f *testing.F) {
	f.Add(publicTestPage(testPublicChapter("بطاقة اختبار")))
	f.Add([]byte("<script>self.__next_f.push([1,\"a:Tffffffff,\"])</script>"))
	f.Fuzz(func(t *testing.T, b []byte) {
		if len(b) < 1<<16 {
			_, _ = publicObject(b, false)
		}
	})
}
