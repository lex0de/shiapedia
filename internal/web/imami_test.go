// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/web/imami_test.go

package web

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestImamiCataloguesAndHonestUnavailableStates(t *testing.T) {
	h, _, _, _ := testSite(t, false)
	for _, tc := range []struct{ path, want, absent string }{
		{"/", "Twelver Shia digital library", "Athari aqidah"},
		{"/ahl-al-bayt", "Fourteen Infallibles", "<img"},
		{"/ahl-al-bayt/ali-ibn-abi-talib", "علي بن أبي طالب", "Source biography quotation"},
		{"/ahl-al-bayt?imams=1", "Imam 12", "/ahl-al-bayt/fatimah-al-zahra"},
		{"/maraji/al-sistani", "https://www.sistani.org/english/", "All maraji agree"},
		{"/hadith", "Al-Kafi", "Sahih al-Bukhari"},
		{"/hadith?comparative=1", "Al-Kafi", "Sahih al-Bukhari"},
		{"/books", "Al-Itiqadat", "Al-Aqidah al-Wasitiyyah"},
		{"/books?comparative=1", "Al-Itiqadat", "Al-Aqidah al-Wasitiyyah"},
		{"/theology", "العدل", ""},
		{"/tafsir?surah=112&ayah=1", "No admitted units", "Automatically authenticated"},
		{"/fiqh", "Marja", "Generated ruling"},
		{"/ziyarat", "No admitted units", "Guaranteed reward"},
		{"/duas", "Duas and Ziyarat", "Sa'id ibn Ali"},
		{"/devotions", "Source-attested occasion", "Guaranteed reward"},
		{"/research", "Research Library", "Published religious refutation"},
		{"/evidence?q=IslamQA+49030", "No verified, currently available reference", "/fatawa/islamqa/en/49030"},
		{"/evidence?q=IslamQA+49030&comparative=1", "No verified, currently available reference", "/fatawa/islamqa/en/49030"},
	} {
		t.Run(tc.path, func(t *testing.T) {
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest("GET", tc.path, nil))
			body := w.Body.String()
			if w.Code != 200 || !strings.Contains(body, tc.want) || tc.absent != "" && strings.Contains(body, tc.absent) {
				t.Fatalf("%s: %d; missing %q or contains %q", tc.path, w.Code, tc.want, tc.absent)
			}
		})
	}
	for _, path := range []string{"/tafsir?surah=112&ayah=5", "/tafsir?surah=112&surah=113", "/fiqh?kind=tafsir"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 400 {
			t.Fatal(path, w.Code)
		}
	}
}

func TestImamiReferenceWorkOwnership(t *testing.T) {
	for _, tc := range []struct{ input, kind, work string }{
		{"Nahj al-Balaghah sermon 1", "sermon", "nahj-al-balaghah"},
		{"Nahj al-Balaghah letter 53", "letter", "nahj-al-balaghah"},
		{"Sahifa Sajjadiyya 20", "supplication", "sahifa-sajjadiyya"},
		{"Al-Mizan 2:255", "tafsir", "al-mizan"},
		{"Al-Tibyan 2:255", "tafsir", "al-tibyan"},
		{"Sistani ruling 1", "ruling", "islamic-laws-sistani"},
	} {
		r, ok := imamiReference(tc.input)
		if !ok || r.Kind != tc.kind || r.Work != tc.work {
			t.Fatal(tc, r, ok)
		}
	}
}
