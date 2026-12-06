// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/web/books.go

package web

import (
	"database/sql"
	"errors"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/lex0de/shiapedia/internal/books"
	"github.com/lex0de/shiapedia/internal/catalog"
	"github.com/lex0de/shiapedia/internal/citation"
	"github.com/lex0de/shiapedia/internal/search"
	"github.com/lex0de/shiapedia/internal/store"
)

type scholarlyView struct {
	Combined                      string
	WorkLinks                     []store.BookWorkLink
	Books                         []store.Book
	Scholars                      []store.Scholar
	Scholar                       *store.Scholar
	Relationships                 []store.ScholarRelationship
	Book                          *store.Book
	Editions                      []store.BookEdition
	Candidates                    []catalog.PublicSource
	Sections                      []store.BookSection
	Volumes                       []string
	Reading                       []bookCard
	ReaderEditions                []store.BookEdition
	Choices                       []scholarlyChoice
	Edition, Next, PrintURL, Mode string
	Print, Export, Resolved       bool
	ReviewedPair                  bool
}

type bookCard struct {
	store.BookReading
	Citation, Copy string
}

type scholarlyChoice struct{ Label, Path string }

func scholarlyParts(r *http.Request) ([]string, url.Values, bool) {
	p := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(p) > 7 {
		return nil, nil, false
	}
	for _, id := range p {
		if !catalog.ValidID(id) {
			return nil, nil, false
		}
	}
	values, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		return nil, nil, false
	}
	for _, v := range values {
		if len(v) != 1 {
			return nil, nil, false
		}
	}
	return p, values, true
}

func (s *site) scholarRoute(w http.ResponseWriter, r *http.Request) {
	parts, params, ok := scholarlyParts(r)
	if !ok || len(parts) > 2 {
		s.error(w, r, 404, "Unknown scholar location.")
		return
	}
	ctx := r.Context()
	all, err := s.store.Scholars(ctx)
	if err != nil {
		s.error(w, r, 503, "Scholar catalogue unavailable.")
		return
	}
	v := &scholarlyView{}
	p := page{Kind: "scholars", Title: "Scholars", Scholarly: v, Synthetic: s.synthetic}
	if len(parts) == 1 {
		name, period, region, language, specialization := params.Get("name"), params.Get("period"), params.Get("region"), params.Get("language"), params.Get("specialization")
		for _, sc := range all {
			if !s.synthetic && sc.Tradition != "imami" {
				continue
			}
			if store.MatchScholar(sc, name, false) && (period == "" || sc.Period == period) && (region == "" || sc.Region == region) && (language == "" || sc.Language == language) && (specialization == "" || slices.Contains(sc.Specializations, specialization)) && (params.Get("local") != "1" || sc.Local) {
				v.Scholars = append(v.Scholars, sc)
			}
		}
	} else {
		for _, sc := range all {
			if sc.ID == parts[1] {
				v.Scholar = &sc
				break
			}
		}
		if v.Scholar == nil {
			s.error(w, r, 404, "Scholar identity unavailable.")
			return
		}
		p.Title = v.Scholar.Name
		v.Relationships, err = s.store.ScholarRelationships(ctx, v.Scholar.ID)
		if err == nil {
			v.Books, err = s.store.Books(ctx, "", v.Scholar.ID)
		}
		if err != nil {
			s.error(w, r, 503, "Scholar profile unavailable.")
			return
		}
	}
	s.render(w, r, 200, p)
}

func (s *site) bookRoute(w http.ResponseWriter, r *http.Request) {
	parts, params, ok := scholarlyParts(r)
	if !ok {
		s.error(w, r, 400, "Invalid book location.")
		return
	}
	ctx := r.Context()
	v := &scholarlyView{}
	p := page{Kind: "books", Title: "Classical books", Scholarly: v, Synthetic: s.synthetic}
	if len(parts) == 1 {
		all, err := s.store.Books(ctx, "", params.Get("author"))
		if err != nil {
			s.error(w, r, 503, "Book catalogue unavailable.")
			return
		}
		for _, b := range all {
			if !s.synthetic && !b.Imami {
				continue
			}
			term := search.Normalize(params.Get("title"))
			if (params.Get("subject") == "" || params.Get("subject") == b.Subject) && (term == "" || strings.Contains(search.Normalize(b.Title+" "+b.Arabic), term)) {
				v.Books = append(v.Books, b)
			}
		}
		s.render(w, r, 200, p)
		return
	}
	all, err := s.store.Books(ctx, parts[1], "")
	if err != nil {
		s.error(w, r, 503, "Book catalogue unavailable.")
		return
	}
	if len(all) != 1 {
		s.error(w, r, 404, "Unknown work.")
		return
	}
	v.Book = &all[0]
	p.Title = v.Book.Title
	for _, source := range s.registry.Sources {
		if source.CatalogueEligible() && (source.BookWork == v.Book.ID || slices.Contains(source.BookWorks, v.Book.ID) || source.Book != nil && source.Book.CollectionID == v.Book.ID) {
			v.Candidates = append(v.Candidates, source.Public())
		}
	}
	if len(parts) == 2 {
		v.Editions, err = s.store.BookEditions(ctx, v.Book.ID)
		if err == nil {
			v.WorkLinks, err = s.store.BookLinks(ctx, v.Book.ID)
		}
		if err != nil {
			s.error(w, r, 503, "Edition catalogue unavailable.")
			return
		}
		s.render(w, r, 200, p)
		return
	}
	v.Edition = parts[2]
	if len(parts) == 4 && parts[3] == "original" {
		s.publicationRoute(w, r, v.Book.ID, v.Edition, params.Get("version"))
		return
	}
	mode := params.Get("reading")
	if !slices.Contains([]string{"", "arabic", "english", "persian", "stacked", "side-by-side"}, mode) {
		s.error(w, r, 400, "Unknown reading layout.")
		return
	}
	v.Mode = mode
	if params.Get("parallel") == "1" && mode == "" && len(parts) == 5 && parts[3] == "passages" {
		v.Mode = "stacked"
	}
	q := store.BookQuery{Work: v.Book.ID, Edition: v.Edition, Parallel: v.Mode != ""}
	switch {
	case len(parts) == 3:
	case len(parts) == 5 && parts[3] == "volumes":
		q.Volume = parts[4]
	case len(parts) == 5 && parts[3] == "sections":
		q.Section = parts[4]
	case len(parts) == 6 && parts[3] == "pages":
		q.Volume, q.Page, q.Basis = parts[4], parts[5], "print"
	case len(parts) == 6 && parts[3] == "markers":
		q.Volume, q.Page, q.Basis = parts[4], parts[5], "digital"
	case len(parts) == 5 && parts[3] == "passages":
		q.Document, q.Version = parts[4], params.Get("version")
	default:
		s.error(w, r, 404, "Unknown book location.")
		return
	}
	if q.Version != "" && !catalog.ValidID(q.Version) {
		s.error(w, r, 400, "Invalid exact version.")
		return
	}
	if q.Parallel && q.Document == "" {
		s.error(w, r, 400, "Choose a specific passage for reviewed parallel reading.")
		return
	}
	if after := params.Get("after"); after != "" {
		q.After, err = strconv.Atoi(after)
		if err != nil || q.After < 0 || q.After > 100000 {
			s.error(w, r, 400, "Invalid reading page.")
			return
		}
	}
	if jump := params.Get("page"); jump != "" {
		volume := params.Get("volume")
		if !catalog.ValidID(jump) || !catalog.ValidID(volume) {
			s.error(w, r, 400, "Enter the printed volume and page.")
			return
		}
		http.Redirect(w, r, "/books/"+q.Work+"/"+q.Edition+"/pages/"+volume+"/"+jump, http.StatusSeeOther)
		return
	}
	records, next, err := s.store.ReadBook(ctx, q)
	if errors.Is(err, sql.ErrNoRows) || err == nil && len(records) == 0 {
		s.error(w, r, 404, "Edition, page or passage unavailable.")
		return
	}
	if err != nil {
		s.error(w, r, 503, "Book reading unavailable.")
		return
	}
	if q.Document == "" {
		v.Sections, v.Volumes, err = s.store.BookContents(ctx, q.Work, q.Edition)
		if err != nil {
			s.error(w, r, 503, "Edition outline unavailable.")
			return
		}
	}
	v.ReaderEditions, err = s.store.BookEditions(ctx, q.Work)
	if err != nil {
		s.error(w, r, 503, "Edition choices unavailable.")
		return
	}
	if q.Parallel {
		var arabic, translation bool
		for _, rec := range records {
			arabic = arabic || rec.Language == "ar"
			translation = translation || rec.Language == "en" || rec.Language == "fa"
		}
		v.ReviewedPair = arabic && translation
		if v.Mode == "english" || v.Mode == "arabic" || v.Mode == "persian" {
			language := map[string]string{"arabic": "ar", "english": "en", "persian": "fa"}[v.Mode]
			records = slices.DeleteFunc(records, func(v store.BookReading) bool { return v.Language != language })
			if len(records) == 0 {
				s.error(w, r, 404, "No currently permitted reviewed passage in that language.")
				return
			}
		} else if v.ReviewedPair {
			slices.SortStableFunc(records, func(a, b store.BookReading) int { return strings.Compare(a.Language, b.Language) })
		}
	}
	v.Export = true
	for _, record := range records {
		if v.Mode != "" {
			if record.Previous != "" {
				record.Previous += "&reading=" + v.Mode
			}
			if record.Next != "" {
				record.Next += "&reading=" + v.Mode
			}
		}
		card := bookCard{BookReading: record, Citation: citation.Book(s.cfg.BaseURL, record)}
		exportable := true
		var permitted []string
		for _, part := range record.Parts {
			if part.CanExport {
				permitted = append(permitted, part.Original)
			} else {
				exportable = false
			}
		}
		if exportable && record.Source.Book.Document == nil {
			card.Copy = strings.Join(permitted, "\n\n") + "\n\n" + card.Citation + "\n" + record.Source.Book.Notice
		}
		v.Export = v.Export && exportable
		v.Reading = append(v.Reading, card)
	}
	if q.Parallel && len(v.Reading) > 1 && v.Export {
		copies := make([]string, 0, len(v.Reading))
		for _, card := range v.Reading {
			copies = append(copies, card.Copy)
		}
		v.Combined = strings.Join(copies, "\n\n")
	}
	v.Print = params.Get("print") == "1"
	if v.Print && !v.Export {
		s.error(w, r, 403, "Printing this selection requires export permission.")
		return
	}
	print := url.Values{}
	for k, items := range params {
		print[k] = items
	}
	print.Set("print", "1")
	v.PrintURL = "?" + print.Encode()
	if next > 0 {
		params.Set("after", strconv.Itoa(next))
		v.Next = "?" + params.Encode()
	}
	s.render(w, r, 200, p)
}

func (s *site) scholarlyReference(r *http.Request, q, edition string) (*scholarlyView, error) {
	ctx := r.Context()
	v := &scholarlyView{}
	ref := books.ParseReference(q)
	if edition != "" {
		ref.Edition = edition
	}
	all, err := s.store.Books(ctx, "", "")
	if err != nil {
		return nil, err
	}
	for _, b := range all {
		if !s.synthetic && !b.Imami {
			continue
		}
		titles := append([]string{b.Arabic, b.Title}, books.Aliases(b.ID)...)
		if !slices.ContainsFunc(titles, func(t string) bool { return t != "" && books.TitleKey(t) == books.TitleKey(ref.Title) }) {
			continue
		}
		v.Resolved = true
		path := "/books/" + b.ID
		if ref.Volume != "" && ref.Page == "" && ref.Section == "" {
			eds, err := s.store.BookEditions(ctx, b.ID)
			if err != nil {
				return nil, err
			}
			for _, ed := range eds {
				if ref.Edition != "" && ed.ID != ref.Edition {
					continue
				}
				_, vols, err := s.store.BookContents(ctx, b.ID, ed.ID)
				if err != nil {
					return nil, err
				}
				if slices.Contains(vols, ref.Volume) {
					v.Choices = append(v.Choices, scholarlyChoice{b.Title + " · volume " + ref.Volume + " · " + ed.Title, path + "/" + ed.ID + "/volumes/" + ref.Volume})
				}
			}
			continue
		}
		if ref.Page == "" && ref.Section == "" {
			if ref.Edition != "" {
				path += "/" + url.PathEscape(ref.Edition)
			}
			label := b.Title
			if !b.Local {
				label += " · Catalogue only"
			}
			v.Choices = append(v.Choices, scholarlyChoice{label, path})
			continue
		}
		eds, err := s.store.LocateBook(ctx, b.ID, ref.Edition, ref.Volume, ref.Page, ref.Section)
		if err != nil {
			return nil, err
		}
		for _, ed := range eds {
			locator := "/pages/" + ref.Volume + "/" + ref.Page
			if ref.Section != "" {
				locator = "/sections/" + ref.Section
			}
			v.Choices = append(v.Choices, scholarlyChoice{b.Title + " · " + ed.Title, path + "/" + ed.ID + locator})
		}
	}
	if edition == "" && ref.Edition == "" && ref.Page == "" && ref.Section == "" {
		profiles, err := s.store.Scholars(ctx)
		if err != nil {
			return nil, err
		}
		for _, sc := range profiles {
			if !s.synthetic && sc.Tradition != "imami" {
				continue
			}
			if store.MatchScholar(sc, q, true) {
				v.Resolved = true
				v.Choices = append(v.Choices, scholarlyChoice{sc.Name, "/scholars/" + sc.ID})
			}
		}
	}
	return v, nil
}
