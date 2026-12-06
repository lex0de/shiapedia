// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/web/evidence.go

package web

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/lex0de/shiapedia/internal/catalog"
	"github.com/lex0de/shiapedia/internal/citation"
	"github.com/lex0de/shiapedia/internal/dossiers"
	"github.com/lex0de/shiapedia/internal/search"
	"github.com/lex0de/shiapedia/internal/store"
)

type evidenceView struct {
	Notices       []evidenceNotice
	Search        search.Query
	Coverage      store.EvidenceCoverage
	Missing       []string
	Topics        []researchTopic
	Topic         *researchTopic
	External      []externalEvidence
	ExternalCount int
	References    evidenceReference
	Results       []evidenceCard
	Facets        []evidenceFacet
	Attempted     bool
	LimitReached  bool
}

type evidenceNotice struct{ ID, Text string }

type evidenceCard struct {
	catalog.Document
	search.Snippet
	Path, Citation string
	Tags           []string
}

type externalEvidence struct {
	store.ExternalResource
	Match string
	Tier  int
}

type researchTopic = dossiers.Topic

var researchTopics = dossiers.Topics()

var corpusOptions = []struct{ ID, Label string }{
	{"quran", "Quran"}, {"hadith", "Hadith"}, {"dua", "Duas and adhkar"}, {"book", "Books"}, {"article", "Articles and lessons"}, {"fatwa", "Fatawa"}, {"scholar", "Scholar profiles"}, {"dossier", "Research dossiers"}, {"synthetic", "Development records"},
}

func allowsCorpus(q search.Query, kind string) bool {
	return len(q.Corpora) == 0 || slices.Contains(q.Corpora, kind)
}

func evidenceRequest(values url.Values) (search.Query, string, error) {
	var q search.Query
	for key, list := range values {
		if key != "corpus" && len(list) != 1 {
			return q, "", fmt.Errorf("repeat only the corpus filter")
		}
	}
	q.Original, q.Mode, q.Edition = values.Get("q"), values.Get("mode"), values.Get("edition")
	if q.Mode == "" {
		q.Mode = "normalized"
	}
	switch q.Mode {
	case "reference", "normalized", "exact", "expanded":
	default:
		return q, "", fmt.Errorf("invalid research search mode")
	}
	var corpora []string
	for _, v := range values["corpus"] {
		if v == "" {
			continue
		}
		if !slices.ContainsFunc(corpusOptions, func(c struct{ ID, Label string }) bool { return c.ID == v }) {
			return q, "", fmt.Errorf("unknown corpus filter")
		}
		if !slices.Contains(corpora, v) {
			corpora = append(corpora, v)
		}
	}
	slices.Sort(corpora)
	if !utf8.ValidString(q.Original) || utf8.RuneCountInString(q.Original) > 256 ||
		(q.Edition != "" && !catalog.ValidID(q.Edition)) || len(values["corpus"]) > len(corpusOptions) ||
		strings.ContainsAny(q.Original, "\n\r\t\x00") {
		return q, "", fmt.Errorf("invalid query length, edition or corpus filter")
	}
	if q.Original = strings.TrimSpace(q.Original); q.Original != "" {
		mode := q.Mode
		if mode == "reference" {
			mode = "normalized"
		}
		prepared, err := search.Compile(q.Original, mode)
		if err != nil {
			return q, "", err
		}
		q.Expression, q.Phrase, q.Expansion = prepared.Expression, prepared.Phrase, prepared.Expansion
	}
	switch values.Get("match") {
	case "":
	case "exact":
		q.Tier = 1
	case "phrase":
		q.Tier = 2
	case "terms":
		q.Tier = 3
	case "alias":
		q.Tier = 4
	default:
		return q, "", fmt.Errorf("invalid match filter")
	}
	q.Corpora, q.Strict = corpora, true
	q.Filters = search.Filters{
		Comparative: false,
		Collection:  values.Get("collection"), Book: values.Get("book"), Chapter: values.Get("chapter"), Language: values.Get("language"),
		Narrator: values.Get("narrator"), Scholar: values.Get("scholar"), Grade: values.Get("grade"), Context: values.Get("context"),
		Author: values.Get("author"), Work: values.Get("work"), Subject: values.Get("subject"), Volume: values.Get("volume"), Section: values.Get("section"),
		Source: values.Get("source"), Institution: values.Get("institution"), Resource: values.Get("resource"), Field: values.Get("field"),
	}
	if err := q.Filters.Validate(); err != nil {
		return q, "", err
	}
	for _, id := range []string{q.Source, q.Subject, q.Author, q.Institution, q.Work, q.Collection} {
		if id != "" && !catalog.ValidID(id) {
			return q, "", fmt.Errorf("invalid research filter identifier")
		}
	}
	switch availability := values.Get("availability"); availability {
	case "", "local", "external":
		return q, availability, nil
	default:
		return q, "", fmt.Errorf("choose local or external availability")
	}
}

func externalEligible(q search.Query) bool {
	return q.Edition == "" && q.Book == "" && q.Chapter == "" && q.Context == "" && q.Narrator == "" && q.Scholar == "" && q.Grade == "" && q.Volume == "" &&
		q.Section == "" && q.Resource == "" && q.Field == "" && q.Work == "" && q.Collection == "" && q.Language != "ar-Latn" && q.Language != "mul" && (q.Author == "" || q.Institution == "")
}

func (s *site) evidenceRoute(w http.ResponseWriter, r *http.Request) {
	values, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		s.error(w, r, 400, "Invalid research parameters.")
		return
	}
	q, availability, err := evidenceRequest(values)
	if err != nil {
		s.error(w, r, 400, err.Error())
		return
	}
	p := page{Kind: "evidence", Title: "Evidence Finder", Query: q.Original, Availability: availability, Synthetic: s.synthetic}
	view := &evidenceView{Search: q}
	p.Evidence = view
	if r.URL.Path == "/topics" {
		p.Kind, p.Title, view.Topics = "topics", "Research topics", researchTopics
	} else if r.URL.Path != "/evidence" {
		slug := strings.TrimPrefix(r.URL.Path, "/topics/")
		i := slices.IndexFunc(researchTopics, func(t researchTopic) bool { return t.ID == slug })
		if i < 0 {
			s.error(w, r, 404, "This research topic is unavailable.")
			return
		}
		view.Topic = &researchTopics[i]
		view.Search.Subject, view.Search.Mode, view.Search.Original = slug, "topic", ""
		p.Title = view.Topic.Title
	}
	ctx := r.Context()
	view.Coverage, err = s.store.EvidenceAvailability(ctx, s.registry)
	if err == nil {
		if !s.synthetic {
			view.Coverage.Editions = slices.DeleteFunc(view.Coverage.Editions, func(e store.EvidenceEdition) bool { return e.Tradition == "comparative" })
		}
		view.Missing = missingEvidence(view.Coverage)
		var links []store.ExternalResource
		links, err = s.store.ExternalResources(ctx, store.WritingFilter{}, "")
		if !s.synthetic {
			links = slices.DeleteFunc(links, func(e store.ExternalResource) bool {
				for _, src := range s.registry.Sources {
					if src.ID == e.Source {
						return src.Tradition != "imami" && src.Tradition != "shared"
					}
				}
				return true
			})
		}
		view.ExternalCount = len(links)
		if err == nil && p.Kind != "topics" {
			err = s.loadEvidence(r, values, links, &p)
		}
	}
	if err != nil {
		if errors.Is(err, store.ErrCursor) {
			s.error(w, r, 400, err.Error())
			return
		}
		s.log.Error("evidence retrieval failed")
		s.error(w, r, 503, "Evidence retrieval is temporarily unavailable.")
		return
	}
	s.render(w, r, http.StatusOK, p)
}

func (s *site) loadEvidence(r *http.Request, values url.Values, links []store.ExternalResource, p *page) error {
	v := p.Evidence
	q := v.Search
	cursor := values.Get("cursor")
	v.Attempted = q.Original != "" || q.Mode == "topic"
	if !v.Attempted {
		if cursor != "" {
			return store.ErrCursor
		}
		return nil
	}
	if cursor == "" && p.Availability != "external" && allowsCorpus(q, "dossier") {
		var err error
		p.Dossiers, err = s.dossierMatches(r, q)
		if err != nil {
			return err
		}
	}
	if len(q.Corpora) == 1 && q.Corpora[0] == "dossier" {
		if cursor != "" {
			return store.ErrCursor
		}
		return nil
	}
	if q.Mode != "topic" {
		var err error
		v.References, err = s.evidenceReferences(r, q, p.Availability, v.Coverage.Editions)
		if err != nil {
			return err
		}
		if v.References.Recognized || q.Mode == "reference" {
			if cursor != "" {
				return store.ErrCursor
			}
			return nil
		}
	}
	if p.Availability != "external" {
		res, err := s.search.Retrieve(r.Context(), q, cursor)
		if err != nil {
			return err
		}
		v.LimitReached = res.LimitReached
		seenNotices := map[string]bool{}
		sourceNotices := map[string]string{}
		for _, source := range s.registry.Sources {
			if source.Rights.Attribution != nil {
				sourceNotices[source.ID] = *source.Rights.Attribution
			}
		}
		for _, d := range res.Documents {
			card := evidenceCard{Document: d, Snippet: search.Highlight(d.Original, q.Original, d.MatchTier), Path: versionPath(d.ID, d.Version)}
			card.Citation = citation.Reference(s.cfg.BaseURL, d)
			notice := strings.TrimSpace(strings.Join([]string{sourceNotices[d.SourceID], d.Notice}, " "))
			if notice != "" {
				key := d.SourceID + "|" + d.UpstreamVersion
				if !seenNotices[key] {
					v.Notices = append(v.Notices, evidenceNotice{d.SourceID, notice})
					seenNotices[key] = true
				}
				card.Citation += "\n" + notice
			}
			for field := range strings.SplitSeq(d.Classifications, ",") {
				if id, kind, ok := strings.Cut(field, "|"); ok {
					card.Tags = append(card.Tags, id+" ("+kind+")")
				}
			}
			v.Results = append(v.Results, card)
		}
		if res.Next != "" {
			values.Set("cursor", res.Next)
			p.Next = r.URL.Path + "?" + values.Encode()
		}
	} else if cursor != "" {
		return store.ErrCursor
	}
	if p.Availability != "local" && cursor == "" && externalEligible(q) {
		v.External = matchExternal(q, links)
	}
	v.Facets = evidenceFacets(v.Results, v.External, values, r.URL.Path)
	return nil
}

func matchExternal(q search.Query, links []store.ExternalResource) []externalEvidence {
	var out []externalEvidence
	for _, link := range links {
		if !allowsCorpus(q, link.Kind) && !((link.Kind == "catalogue" || link.Kind == "lesson") && allowsCorpus(q, "article")) ||
			q.Source != "" && q.Source != link.Source || q.Language != "" && q.Language != link.Language ||
			q.Subject != "" && !matchesTopic(q.Subject, link.Topic) || q.Institution != "" && q.Institution != link.Agent ||
			q.Author != "" && "scholar-"+q.Author != link.Agent && q.Author != link.Agent {
			continue
		}
		tier := 5
		if q.Mode != "topic" {
			tier = 0
			for _, field := range []string{link.Description, link.Attribution, link.Arabic, link.TopicEnglish, link.TopicArabic, link.Source} {
				match := search.MetadataTier(field, q.Original, q.Mode)
				if match > 0 && (tier == 0 || match < tier) {
					tier = match
				}
			}
		}
		if tier > 0 && (q.Tier == 0 || tier == q.Tier) {
			out = append(out, externalEvidence{link, search.TierLabel(tier), tier})
		}
	}
	slices.SortStableFunc(out, func(a, b externalEvidence) int { return a.Tier - b.Tier })
	return out
}

func matchesTopic(wanted, actual string) bool {
	return wanted == actual || wanted == "adab" && actual == "etiquette"
}

func missingEvidence(c store.EvidenceCoverage) []string {
	checks := []struct{ kind, role, name string }{
		{"quran", "arabic", "Quran Arabic"}, {"quran", "translation", "Quran English"}, {"quran", "transliteration", "Quran transliteration"},
		{"hadith", "", "Hadith collections"}, {"dua", "", "Duas and adhkar"}, {"book", "", "Books"}, {"article", "", "Articles and lessons"}, {"fatwa", "", "Fatawa"},
	}
	var out []string
	for _, item := range checks {
		if !slices.ContainsFunc(c.Editions, func(e store.EvidenceEdition) bool {
			return e.Kind == item.kind && (item.role == "" || item.role == e.Role && (item.role != "translation" || e.Language == "en"))
		}) {
			out = append(out, item.name)
		}
	}
	return out
}
