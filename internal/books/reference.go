// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/books/reference.go

package books

import (
	"regexp"
	"strings"

	"github.com/lex0de/shiapedia/internal/search"
)

var volumeOnly = regexp.MustCompile(`^(.+?),? +(volume|vol[.]?|المجلد|مجلد) +([0-9]{1,3})$`)

var numbered = regexp.MustCompile(`^(.+?) +([0-9]{1,9}) *[/:] *([0-9]{1,9}[a-z]?)$`)
var sectioned = regexp.MustCompile(`^(.+?) +section +([a-z0-9][a-z0-9-]{0,150})$`)

// QueryReference names an exact work and optional edition-specific locator.
type QueryReference struct {
	Title, Edition, Volume, Page, Section string
}

// ParseReference separates exact title aliases from print and section locators.
func ParseReference(input string) QueryReference {
	r := QueryReference{Title: strings.Join(strings.Fields(search.Normalize(input)), " ")}
	if m := volumeOnly.FindStringSubmatch(r.Title); m != nil {
		r.Title, r.Volume = strings.TrimSuffix(m[1], ","), m[3]
	}
	if m := numbered.FindStringSubmatch(r.Title); m != nil {
		r.Title, r.Volume, r.Page = m[1], m[2], m[3]
	}
	if m := sectioned.FindStringSubmatch(r.Title); m != nil {
		r.Title, r.Section = m[1], m[2]
	}
	if title, edition, ok := strings.Cut(r.Title, " ["); ok && strings.HasSuffix(edition, "]") {
		r.Title, r.Edition = title, strings.TrimSuffix(edition, "]")
	}
	return r
}

// TitleKey recognizes curated transliterations without fuzzy religious attribution.
func TitleKey(s string) string {
	s = search.Normalize(s)
	return strings.NewReplacer(" ", "", "-", "", "'", "").Replace(s)
}

// Aliases supplements Arabic and English catalogue titles with reviewed spellings.
func Aliases(id string) []string {
	switch id {
	case "majmu-al-fatawa":
		return []string{"Majmoo al-Fatawa", "Majmu al-Fatawa", "Majmūʿ al-Fatāwā"}
	case "al-aqidah-al-wasitiyyah":
		return []string{"Al-Aqida al-Wasitiyya", "Al-ʿAqīdah al-Wāsiṭiyyah", "Wasitiyyah", "الواسطية"}
	case "kitab-al-tawhid":
		return []string{"Kitab al-Tawheed", "Kitāb al-Tawḥīd"}
	}
	return nil
}
