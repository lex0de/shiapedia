// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/web/evidence_reference.go

package web

import (
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"

	"github.com/lex0de/shiapedia/internal/books"
	"github.com/lex0de/shiapedia/internal/catalog"
	"github.com/lex0de/shiapedia/internal/hadith"
	"github.com/lex0de/shiapedia/internal/quran"
	"github.com/lex0de/shiapedia/internal/search"
	"github.com/lex0de/shiapedia/internal/store"
)

var duaLocator = regexp.MustCompile(`^(?:hisn al-muslim|hisn al muslim|حصن المسلم|dua) +([a-z0-9][a-z0-9._-]{0,79})$`)

type evidenceReference struct {
	Recognized bool
	Choices    []scholarlyChoice
}

func versionPath(id, version string) string {
	return "/documents/" + url.PathEscape(id) + "/versions/" + url.PathEscape(version)
}

func (s *site) evidenceReferences(r *http.Request, q search.Query, available string, editions []store.EvidenceEdition) (evidenceReference, error) {
	ctx := r.Context()
	var result evidenceReference
	// Recognize historical provider syntax only to give an honest unavailable state.
	if _, ok, _ := catalog.ParseIslamQAReference(search.Normalize(q.Original)); ok {
		result.Recognized = true
		return result, nil
	}
	if ref := books.ParseReference(q.Original); ref.Volume != "" && ref.Page == "" && ref.Section == "" {
		for _, collection := range hadith.PrimaryCollections() {
			if !strings.EqualFold(books.TitleKey(ref.Title), books.TitleKey(collection.Title)) && !strings.EqualFold(books.TitleKey(ref.Title), books.TitleKey(collection.Arabic)) {
				continue
			}
			result.Recognized = true
			if ref.Edition != "" {
				if q.Edition != "" && q.Edition != ref.Edition {
					return result, nil
				}
				q.Edition = ref.Edition
			}
			if available == "external" || !simpleReference(q) || q.Author != "" || q.Collection != "" && q.Collection != collection.ID || q.Work != "" && q.Work != collection.ID {
				return result, nil
			}
			if allowsCorpus(q, "hadith") {
				eds, err := s.store.HadithVolumeEditions(ctx, collection.ID, ref.Volume)
				if err != nil {
					return result, err
				}
				for _, e := range eds {
					if matchesIdentity(q, e.ID, e.Language, e.Source) {
						result.Choices = append(result.Choices, scholarlyChoice{e.Title + " · source volume " + ref.Volume + " · " + e.Coverage + " collection coverage", "/hadith/" + e.Collection + "/" + e.ID})
					}
				}
			}
			if allowsCorpus(q, "book") {
				choices, err := s.scholarlyReference(r, q.Original, q.Edition)
				if err != nil {
					return result, err
				}
				for _, choice := range choices.Choices {
					parts := strings.Split(strings.TrimPrefix(choice.Path, "/books/"), "/")
					for _, e := range editions {
						if len(parts) > 1 && e.ID == parts[1] && matchesIdentity(q, e.ID, e.Language, e.Source) {
							result.Choices = append(result.Choices, choice)
							break
						}
					}
				}
			}
			return result, nil
		}
	}
	if ref, ok := imamiReference(q.Original); ok {
		result.Recognized = true
		if available == "external" || !allowsCorpus(q, "book") || !simpleReference(q) || q.Collection != "" || q.Work != "" && q.Work != ref.Work {
			return result, nil
		}
		cards, err := s.store.ScholarlyLocators(ctx, store.LocatorFilter{Kind: ref.Kind, Locator: ref.Locator, Edition: q.Edition, Work: ref.Work, Source: q.Source, Author: q.Author, Language: q.Language, Surah: ref.Surah, Ayah: ref.Ayah})
		for _, c := range cards {
			result.Choices = append(result.Choices, scholarlyChoice{c.Title + " · " + c.Edition, versionPath(c.Document, c.Version)})
		}
		return result, err
	}
	if ref, ok, err := quran.Resolve(q.Original); ok {
		result.Recognized = true
		if err != nil || available == "external" || !allowsCorpus(q, "quran") || !simpleReference(q) || q.Author != "" || q.Work != "" || q.Collection != "" {
			return result, nil
		}
		keys := []int{ref.Surah}
		if len(ref.Choices) > 0 {
			keys = keys[:0]
			for _, v := range ref.Choices {
				keys = append(keys, v.Number)
			}
		}
		for _, key := range keys {
			scoped := ref
			scoped.Surah = key
			for _, e := range editions {
				if e.Kind != "quran" || !matchesIdentity(q, e.ID, e.Language, e.Source) || len(result.Choices) >= 40 {
					continue
				}
				locator := fmt.Sprint(key)
				if ref.First != 0 {
					locator = fmt.Sprintf("%d:%d", key, ref.First)
					if ref.First != ref.Last {
						locator += fmt.Sprintf("–%d", ref.Last)
					}
				}
				path, _ := url.Parse(scoped.Path())
				values := path.Query()
				values.Set("edition", e.ID)
				values.Set("release", e.Release)
				path.RawQuery = values.Encode()
				result.Choices = append(result.Choices, scholarlyChoice{locator + " · " + e.Title, path.String()})
			}
		}
		return result, nil
	}
	if ref, ok, err := hadith.Resolve(q.Original); ok {
		result.Recognized = true
		if err != nil || available == "external" || !allowsCorpus(q, "hadith") || !simpleReference(q) || q.Collection != "" && q.Collection != ref.Collection || q.Work != "" || q.Author != "" {
			return result, nil
		}
		if q.Edition != "" {
			if ref.Edition != "" && ref.Edition != q.Edition {
				return result, nil
			}
			ref.Edition = q.Edition
		}
		matches, err := s.store.HadithReference(ctx, ref)
		if err != nil {
			return result, err
		}
		for _, m := range matches {
			for _, e := range editions {
				if e.ID == m.Edition && matchesIdentity(q, e.ID, e.Language, e.Source) {
					result.Choices = append(result.Choices, scholarlyChoice{m.Title + " · " + m.Scheme + " " + m.Number + " · " + e.Title, versionPath(m.ID, m.Version)})
					break
				}
			}
		}
		return result, nil
	}
	if match := duaLocator.FindStringSubmatch(search.Normalize(q.Original)); match != nil {
		result.Recognized = true
		if available == "external" || !allowsCorpus(q, "dua") || !simpleReference(q) || q.Collection != "" && q.Collection != "hisn-al-muslim" || q.Work != "" || q.Author != "" {
			return result, nil
		}
		matches, err := s.store.DuaReference(ctx, match[1])
		if err != nil {
			return result, err
		}
		for _, m := range matches {
			if !s.synthetic && !s.primarySource(m.Source) {
				continue
			}
			if matchesIdentity(q, m.Edition, m.Language, m.Source) {
				result.Choices = append(result.Choices, scholarlyChoice{m.Title + " · " + m.Locator + " · " + m.Edition, versionPath(m.ID, m.Version)})
			}
		}
		return result, nil
	}
	if number, ok := fatwaNumber(q.Original); ok {
		result.Recognized = true
		if available == "external" || !allowsCorpus(q, "fatwa") || !simpleReference(q) || q.Work != "" || q.Collection != "" {
			return result, nil
		}
		f := store.WritingFilter{PrimaryOnly: !s.synthetic, Kind: "fatwa", Number: number, Edition: q.Edition, Source: q.Source, Language: q.Language}
		if q.Author != "" {
			f.Agent = q.Author
			if !strings.HasPrefix(f.Agent, "scholar-") {
				f.Agent = "scholar-" + f.Agent
			}
		}
		if f.Validate() != nil {
			return result, nil
		}
		matches, err := s.store.Writings(ctx, f)
		if err != nil {
			return result, err
		}
		for _, m := range matches {
			result.Choices = append(result.Choices, scholarlyChoice{m.Title + " · " + m.Locator + " · " + m.Edition, m.Path()})
		}
		return result, nil
	}
	ref, err := s.scholarlyReference(r, q.Original, q.Edition)
	if err != nil {
		return result, err
	}
	if !ref.Resolved {
		return result, nil
	}
	result.Recognized = true
	for _, choice := range ref.Choices {
		if strings.HasPrefix(choice.Path, "/scholars/") {
			if available != "local" && (allowsCorpus(q, "scholar")) && simpleReference(q) && q.Edition == "" && (q.Author == "" || choice.Path == "/scholars/"+q.Author) {
				result.Choices = append(result.Choices, choice)
			}
		} else if available != "external" && allowsCorpus(q, "book") && simpleReference(q) {
			// The existing bibliographic resolver may return a catalogue entry for an unadmitted named work.
			parts := strings.Split(strings.TrimPrefix(choice.Path, "/books/"), "/")
			if q.Work != "" && parts[0] != q.Work {
				continue
			}
			if q.Edition != "" || q.Language != "" || q.Source != "" {
				if len(parts) < 2 {
					continue
				}
				eligible := false
				for _, e := range editions {
					eligible = eligible || parts[1] == e.ID && matchesIdentity(q, e.ID, e.Language, e.Source)
				}
				if !eligible {
					continue
				}
			}
			result.Choices = append(result.Choices, choice)
		}
	}
	return result, nil
}

func matchesIdentity(q search.Query, edition, language, source string) bool {
	return (q.Edition == "" || q.Edition == edition) && (q.Language == "" || q.Language == language) && (q.Source == "" || q.Source == source)
}

func simpleReference(q search.Query) bool {
	return q.Book == "" && q.Chapter == "" && q.Context == "" && q.Narrator == "" && q.Scholar == "" && q.Grade == "" &&
		q.Subject == "" && q.Volume == "" && q.Section == "" && q.Institution == "" && q.Resource == "" && q.Field == ""
}
