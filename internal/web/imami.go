// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/web/imami.go

package web

import (
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"

	"github.com/lex0de/shiapedia/internal/quran"
	"github.com/lex0de/shiapedia/internal/search"
	"github.com/lex0de/shiapedia/internal/store"
)

type imamiView struct {
	People                                  []store.Scholar
	Person                                  *store.Scholar
	Cards                                   []store.LocatorCard
	ReferenceBooks                          []store.ReferenceBook
	Topics                                  []researchTopic
	Description, Kind, Selected, Next, Base string
	Kinds                                   []string
}

type specialReference struct {
	Kind, Locator, Work string
	Surah, Ayah         int
}

var specificLocator = regexp.MustCompile(`^(nahj al-balagha[h]?|sahifa sajjadiyya|sistani) +(sermon|letter|saying|ruling)? *([0-9]{1,9})$`)

func imamiReference(input string) (specialReference, bool) {
	v := strings.TrimSpace(search.Normalize(input))
	for _, work := range []string{"al-mizan", "al-tibyan"} {
		if strings.HasPrefix(v, work+" ") {
			ref, ok, err := quran.Resolve(strings.TrimPrefix(v, work+" "))
			return specialReference{Kind: "tafsir", Work: work, Surah: ref.Surah, Ayah: ref.First}, ok && err == nil && ref.First > 0 && ref.First == ref.Last
		}
	}
	m := specificLocator.FindStringSubmatch(v)
	if m == nil {
		return specialReference{}, false
	}
	kind := m[2]
	if m[1] == "sahifa sajjadiyya" {
		kind = "supplication"
	}
	if kind == "" {
		return specialReference{}, false
	}
	work := "nahj-al-balaghah"
	if kind == "supplication" {
		work = "sahifa-sajjadiyya"
	}
	if kind == "ruling" {
		work = "islamic-laws-sistani"
	}
	return specialReference{Kind: kind, Locator: m[3], Work: work}, true
}

func (s *site) imamiRoute(w http.ResponseWriter, r *http.Request) {
	values, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		s.error(w, r, 400, "Invalid catalogue query.")
		return
	}
	for k, v := range values {
		if len(v) != 1 || !slices.Contains([]string{"q", "kind", "edition", "after", "surah", "ayah", "occasion", "imams", "date", "adjust", "marja"}, k) {
			s.error(w, r, 400, "Invalid catalogue filter.")
			return
		}
	}
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	v := &imamiView{Base: "/" + parts[0]}
	p := page{Kind: "imami", Title: "Shiapedia", Imami: v, Synthetic: s.synthetic}
	switch parts[0] {
	case "ahl-al-bayt", "maraji":
		if len(parts) > 2 {
			s.error(w, r, 404, "Unknown profile.")
			return
		}
		p.Title = "Ahl al-Bayt"
		v.Description = "The Prophet, Lady Fatimah and the Twelve Imams form the Fourteen Infallibles grouping in Twelver belief. These are attributed religious identities; candidate biographical metadata is distinct from reviewed historical evidence."
		if parts[0] == "maraji" {
			p.Title = "Marja'iyyah"
			v.Description = "Independent jurisprudential sources and official offices. A listed identity does not establish endorsement, current status or agreement among jurists. Al-Sistani is the preferred source when an independently qualified edition is available."
		}
		all, e := s.store.Scholars(r.Context())
		if e != nil {
			s.error(w, r, 503, "Profiles unavailable.")
			return
		}
		for _, person := range all {
			eligible := slices.Contains(person.Roles, "imam") || slices.Contains(person.Roles, "prophet") || slices.Contains(person.Roles, "ahl-al-bayt")
			if parts[0] == "maraji" {
				eligible = slices.Contains(person.Roles, "marja")
			}
			if !eligible || values.Get("imams") == "1" && !slices.Contains(person.Roles, "imam") {
				continue
			}
			if len(parts) == 2 && person.ID == parts[1] {
				v.Person = &person
				p.Title = person.Name
			}
			if store.MatchScholar(person, values.Get("q"), false) {
				v.People = append(v.People, person)
			}
		}
		slices.SortStableFunc(v.People, func(a, b store.Scholar) int {
			if a.ImamNumber != b.ImamNumber {
				return a.ImamNumber - b.ImamNumber
			}
			return strings.Compare(a.ID, b.ID)
		})
		if len(parts) == 2 && v.Person == nil {
			s.error(w, r, 404, "Unknown profile.")
			return
		}
	case "tafsir", "fiqh", "ziyarat", "devotions", "nahj-al-balaghah":
		if len(parts) != 1 {
			s.error(w, r, 404, "Unknown source locator.")
			return
		}
		p.Title = map[string]string{"tafsir": "Quran and Tafsir", "fiqh": "Ja'fari Jurisprudence", "ziyarat": "Ziyarat", "devotions": "Duas and Devotional Occasions", "nahj-al-balaghah": "Nahj al-Balaghah"}[parts[0]]
		works := map[string][]string{"devotions": {"sahifa-sajjadiyya", "sahifa-sajjadiyya-jamiah", "mafatih-al-jinan"}, "nahj-al-balaghah": {"nahj-al-balaghah"}, "tafsir": {"al-mizan", "majma-al-bayan", "al-tibyan"}, "fiqh": {"al-nihaya"}}[parts[0]]
		if values.Get("surah") == "" && values.Get("ayah") == "" {
			v.ReferenceBooks, err = s.store.ReferenceBooks(r.Context(), works)
			if err != nil {
				s.error(w, r, 503, "Reference editions unavailable.")
				return
			}
		}
		v.Kind = values.Get("kind")
		allowed := map[string][]string{"tafsir": {"tafsir"}, "fiqh": {"ruling"}, "ziyarat": {"ziyarat"}, "devotions": {"supplication", "ziyarat"}, "nahj-al-balaghah": {"sermon", "letter", "saying"}}[parts[0]]
		v.Kinds = allowed
		if v.Kind == "" {
			v.Kind = allowed[0]
		}
		if !slices.Contains(allowed, v.Kind) {
			s.error(w, r, 400, "Choose a source-specific reading category.")
			return
		}
		surah, ayah := 0, 0
		if values.Get("surah") != "" || values.Get("ayah") != "" {
			ref, ok, e := quran.Resolve(values.Get("surah") + ":" + values.Get("ayah"))
			if !ok || e != nil || ref.First == 0 || ref.First != ref.Last {
				s.error(w, r, 400, "Select a genuine Quran ayah.")
				return
			}
			surah, ayah = ref.Surah, ref.First
		}
		v.Cards, err = s.store.ScholarlyLocators(r.Context(), store.LocatorFilter{Kind: v.Kind, Edition: values.Get("edition"), Surah: surah, Ayah: ayah, After: values.Get("after"), Occasion: values.Get("occasion"), Author: values.Get("marja")})
		if err != nil {
			s.error(w, r, 503, "Source catalogue unavailable.")
			return
		}
		if len(v.Cards) == 40 {
			values.Set("after", v.Cards[39].Document)
			v.Next = "?" + values.Encode()
		}
		v.Description = "Only admitted editions with source-attested locators appear here. Printed pages, report numbering, translation correspondence and religious recommendations are never inferred."
		if parts[0] == "devotions" {
			v.Description += " Choose an occasion recorded by the source. Calculated calendar dates do not establish a binding lunar observation."
		}
	case "theology":
		p.Title = "Usul al-Din and Furu al-Din"
		v.Description = "Editorial navigation for mainstream Usuli Twelver study. Topic labels are retrieval aids, not generated religious definitions or judgments."
		for _, t := range researchTopics {
			if slices.Contains([]string{"tawhid", "adl", "nubuwwah", "imamah", "maad", "salah", "sawm", "zakah", "khums", "hajj", "jihad", "amr-bil-maruf", "nahy-an-al-munkar", "tawalla", "tabarra"}, t.ID) {
				v.Topics = append(v.Topics, t)
			}
		}

	default:
		s.error(w, r, 404, "Unknown catalogue.")
		return
	}
	if v.Person != nil {
		v.Selected = fmt.Sprintf("/evidence?author=scholar-%s", url.QueryEscape(v.Person.ID))
	}
	s.render(w, r, 200, p)
}

func (s *site) primarySource(id string) bool {
	if id == "tanzil-uthmani-hafs" {
		return true
	}
	for _, src := range s.registry.Sources {
		if src.ID == id {
			return src.Tradition == "imami" || src.Tradition == "shared"
		}
	}
	return false
}
