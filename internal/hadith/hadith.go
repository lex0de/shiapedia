// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/hadith/hadith.go

// Package hadith represents edition-specific reports without inferred alignment.
package hadith

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/lex0de/shiapedia/internal/books"
	"github.com/lex0de/shiapedia/internal/dua"
	"github.com/lex0de/shiapedia/internal/rights"
	"github.com/lex0de/shiapedia/internal/search"
	"github.com/lex0de/shiapedia/internal/writing"
)

// Collection describes a work, not a universal numbering scheme.
type Collection struct {
	ID, Arabic, Title, Compiler string
	Aliases                     []string
}

// Collections includes the Four Books and explicitly comparative collections.
// Catalogue membership never establishes the authenticity of an individual report.
func Collections() []Collection {
	return append(PrimaryCollections(), ComparativeCollections()...)
}

// PrimaryCollections lists the Four Books of Imami hadith.
func PrimaryCollections() []Collection {
	return []Collection{
		{"al-kafi", "الكافي", "Al-Kafi", "Muhammad ibn Yaqub al-Kulayni", []string{"al-kafi", "al kafi", "kafi", "الكافي"}},
		{"al-faqih", "من لا يحضره الفقيه", "Man la Yahduruhu al-Faqih", "Muhammad ibn Ali al-Saduq", []string{"al-faqih", "man la yahduruhu al-faqih", "من لا يحضره الفقيه"}},
		{"tahdhib-al-ahkam", "تهذيب الأحكام", "Tahdhib al-Ahkam", "Muhammad ibn al-Hasan al-Tusi", []string{"tahdhib al-ahkam", "tahdhib", "تهذيب الأحكام"}},
		{"al-istibsar", "الاستبصار", "Al-Istibsar", "Muhammad ibn al-Hasan al-Tusi", []string{"al-istibsar", "istibsar", "الاستبصار"}},
	}
}

// ComparativeCollections preserves reference resolution for other traditions.
func ComparativeCollections() []Collection {
	return []Collection{
		{"bukhari", "صحيح البخاري", "Sahih al-Bukhari", "Muhammad ibn Isma'il al-Bukhari", []string{"bukhari", "sahih bukhari", "sahih al-bukhari", "البخاري", "صحيح البخاري"}},
		{"muslim", "صحيح مسلم", "Sahih Muslim", "Muslim ibn al-Hajjaj", []string{"muslim", "sahih muslim", "مسلم", "صحيح مسلم"}},
		{"abudawud", "سنن أبي داود", "Sunan Abi Dawud", "Abu Dawud Sulayman ibn al-Ash'ath", []string{"abu dawud", "abu dawood", "abudawud", "sunan abi dawud", "أبو داود", "أبي داود"}},
		{"tirmidhi", "جامع الترمذي", "Jami al-Tirmidhi", "Muhammad ibn Isa al-Tirmidhi", []string{"tirmidhi", "jami al-tirmidhi", "الترمذي"}},
		{"nasai", "سنن النسائي", "Sunan al-Nasa'i (al-Mujtaba)", "Ahmad ibn Shu'ayb al-Nasa'i", []string{"nasai", "nasa'i", "an-nasai", "النسائي"}},
		{"ibnmajah", "سنن ابن ماجه", "Sunan Ibn Majah", "Muhammad ibn Yazid Ibn Majah", []string{"ibn majah", "ibnmajah", "ابن ماجه"}},
	}
}

// Number preserves a source's textual identifier, including meaningful suffixes.
type Number struct {
	Scheme string `json:"scheme"`
	Value  string `json:"value"`
}

// Section preserves source order and bilingual titles only when actually supplied.
type Section struct {
	ID       string `json:"id"`
	Parent   string `json:"parent"`
	Kind     string `json:"kind"`
	Number   string `json:"number"`
	Arabic   string `json:"arabic"`
	English  string `json:"english"`
	Position int    `json:"position"`
}

// Component has its own fail-closed rights intersected with its source and edition.
type Component struct {
	Detail         *dua.Detail        `json:"dua,omitempty"`
	Role           string             `json:"role"`
	Text           string             `json:"text"`
	Language       string             `json:"language"`
	SourceID       string             `json:"source_id"`
	Permissions    rights.Permissions `json:"permissions"`
	Scholar        string             `json:"scholar,omitempty"`
	Work           string             `json:"work,omitempty"`
	GradingEdition string             `json:"grading_edition,omitempty"`
	Reference      string             `json:"reference,omitempty"`
	Revision       string             `json:"revision,omitempty"`
	Qualification  string             `json:"qualification,omitempty"`
	Verification   string             `json:"verification,omitempty"`
}

// Relation names an exact target version and independently documented evidence.
type Relation struct {
	TargetVersion string `json:"target_version"`
	Kind          string `json:"kind"`
	Evidence      string `json:"evidence"`
	Verified      bool   `json:"verified"`
}

// Speaker preserves source attribution, not an independently authenticated identity.
type Speaker struct {
	Name      string `json:"name"`
	AgentID   string `json:"agent_id,omitempty"`
	Reference string `json:"reference"`
}

// Record binds explicit numbers and source order to unchanged original passages.
type Record struct {
	Speaker     *Speaker          `json:"reported_speaker,omitempty"`
	Writing     *writing.Metadata `json:"writing,omitempty"`
	Location    *books.Location   `json:"book_location,omitempty"`
	Attribution string            `json:"attribution_kind,omitempty"`
	ID          string            `json:"id"`
	Position    int               `json:"position"`
	Book        string            `json:"book"`
	Chapter     string            `json:"chapter"`
	Numbers     []Number          `json:"numbers"`
	Passages    []Component       `json:"passages"`
	Relations   []Relation        `json:"relations,omitempty"`
	URL         string            `json:"url"`
}

// Header identifies the export edition independently of record positions.
type Header struct {
	Book         *books.Header `json:"book,omitempty"`
	Format       string        `json:"format"`
	CollectionID string        `json:"collection_id"`
	EditionID    string        `json:"edition_id"`
	Language     string        `json:"language"`
	Version      string        `json:"version"`
	Sections     []Section     `json:"sections"`
}

var number = regexp.MustCompile(`^[0-9]+[a-zA-Z]*(/[0-9]+[a-zA-Z]*){0,3}$`)

// ValidNumber accepts bounded textual report numbers without floating-point conversion.
func ValidNumber(s string) bool { return len(s) <= 64 && number.MatchString(s) }

// Reference preserves a potentially ambiguous collection/edition/numbering request.
type Reference struct{ Collection, Edition, Scheme, Number string }

// Resolve recognizes curated aliases only. Optional [edition;scheme] selects context.
func Resolve(input string) (Reference, bool, error) {
	var r Reference
	if len(input) > 1024 {
		return r, false, nil
	}
	v := strings.Fields(search.Normalize(input))
	if len(v) < 2 {
		return r, false, nil
	}
	n := v[len(v)-1]
	alias := strings.Join(v[:len(v)-1], " ")
	if len(v) >= 5 && (v[len(v)-4] == "book" || v[len(v)-4] == "كتاب") && (v[len(v)-2] == "hadith" || v[len(v)-2] == "حديث") {
		book := v[len(v)-3]
		if !ValidNumber(book) {
			return r, true, fmt.Errorf("invalid book number")
		}
		r.Scheme = "in-book-" + book
		alias = strings.Join(v[:len(v)-4], " ")
	}
	if i := strings.Index(alias, " ["); i >= 0 && strings.HasSuffix(alias, "]") {
		parts := strings.Split(strings.TrimSuffix(alias[i+2:], "]"), ";")
		if len(parts) != 2 {
			return r, true, fmt.Errorf("use [edition;scheme]")
		}
		r.Edition, r.Scheme = parts[0], parts[1]
		alias = alias[:i]
	}
	for _, c := range Collections() {
		for _, a := range c.Aliases {
			if alias == search.Normalize(a) {
				r.Collection = c.ID
				r.Number = n
				if !ValidNumber(n) {
					return r, true, fmt.Errorf("invalid hadith number")
				}
				return r, true, nil
			}
		}
	}
	return r, false, nil
}
