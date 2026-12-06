// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/web/dua.go

package web

import (
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/lex0de/shiapedia/internal/catalog"
	"github.com/lex0de/shiapedia/internal/citation"
	"github.com/lex0de/shiapedia/internal/hadith"
	"github.com/lex0de/shiapedia/internal/store"
)

type duaCard struct {
	store.DuaReading
	Citation, Copy string
}
type duaView struct {
	References                     []store.LocatorCard
	Editions                       []store.HadithEdition
	Chapters                       []hadith.Section
	Topics, Daily                  []string
	Cards                          []duaCard
	Selection                      store.DuaSelection
	PrintURL, Size, Combined, Next string
	Reading, Printable             bool
}

func (s *site) duaRoute(w http.ResponseWriter, r *http.Request) {
	params, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		s.error(w, r, 400, "Invalid reading parameters.")
		return
	}
	for _, v := range params {
		if len(v) != 1 {
			s.error(w, r, 400, "Repeated reading parameter.")
			return
		}
	}
	view := &duaView{Daily: []string{"morning", "evening", "waking", "sleeping", "after-salah"}, Size: params.Get("size")}
	q := &view.Selection
	q.Print = params.Get("print") == "1"
	q.Mode = params.Get("mode")
	if q.Mode == "" {
		q.Mode = "combined"
	}
	if view.Size == "" {
		view.Size = "medium"
	}
	if !slices.Contains([]string{"small", "medium", "large", "extra"}, view.Size) || !slices.Contains([]string{"combined", "arabic", "english", "persian"}, q.Mode) {
		s.error(w, r, 400, "Invalid reading mode or text size.")
		return
	}
	q.Version = params.Get("version")
	if q.Version != "" && !catalog.ValidID(q.Version) {
		s.error(w, r, 400, "Invalid version.")
		return
	}
	if params.Has("print") && params.Get("print") != "1" {
		s.error(w, r, 400, "Invalid print mode.")
		return
	}
	if n := params.Get("offset"); n != "" {
		q.Offset, err = strconv.Atoi(n)
		if err != nil || q.Offset < 0 || q.Offset > 100000 {
			s.error(w, r, 400, "Invalid reading offset.")
			return
		}
	}
	p := page{Kind: "dua", Title: "Duas and adhkar", Dua: view, Synthetic: s.synthetic}
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	for _, part := range parts {
		if !catalog.ValidID(part) {
			s.error(w, r, 404, "Unknown reading location.")
			return
		}
	}
	ctx := r.Context()
	switch {
	case len(parts) == 2 && parts[0] == "adhkar" && slices.Contains(view.Daily, parts[1]):
		q.Topic, q.Daily = parts[1], true
		view.Reading = true
		p.Title = "Daily adhkar · " + strings.ReplaceAll(q.Topic, "-", " ")
	case len(parts) == 3 && parts[0] == "duas" && parts[1] == "topics":
		q.Topic = parts[2]
		view.Reading = true
		p.Title = "Context · " + q.Topic
	case parts[0] == "duas":
		p.Title = "Duas and Ziyarat"
		if len(parts) > 1 {
			q.Collection = parts[1]
			p.Title = strings.ReplaceAll(q.Collection, "-", " ")
		}
		switch len(parts) {
		case 1, 2:
			view.Editions, err = s.store.DuaEditions(ctx)
			view.Editions = slices.DeleteFunc(view.Editions, func(e store.HadithEdition) bool {
				return q.Collection != "" && e.Collection != q.Collection || q.Collection == "" && !s.synthetic && !s.primarySource(e.Source)
			})
			if err == nil {
				view.Topics, err = s.store.DuaTopics(ctx)
			}
			if err == nil && len(parts) == 1 {
				view.References, err = s.store.ScholarlyLocators(ctx, store.LocatorFilter{Kind: "supplication"})
			}
		case 3, 5:
			q.Edition = parts[2]
			all, e := s.store.DuaEditions(ctx)
			if e != nil {
				err = e
				break
			}
			if !slices.ContainsFunc(all, func(e store.HadithEdition) bool { return e.ID == q.Edition && e.Collection == q.Collection }) {
				s.error(w, r, 404, "Edition belongs to another collection or is unavailable.")
				return
			}
			view.Chapters, err = s.store.DuaChapters(ctx, q.Edition)
			if err == nil && len(view.Chapters) == 0 {
				s.error(w, r, 404, "Edition unavailable.")
				return
			}
			if len(parts) == 5 {
				q.Chapter = parts[4]
				if parts[3] != "chapters" || !slices.ContainsFunc(view.Chapters, func(c hadith.Section) bool { return c.ID == q.Chapter }) {
					s.error(w, r, 404, "Chapter unavailable.")
					return
				}
				view.Reading = true
			}
		case 4:
			q.Edition, q.Document = parts[2], parts[3]
			view.Reading = true
		default:
			s.error(w, r, 404, "Unknown collection location.")
			return
		}
	default:
		s.error(w, r, 404, "Unknown dua or daily routine.")
		return
	}
	if q.Version != "" && q.Document == "" {
		s.error(w, r, 400, "Select an individual record for a versioned citation.")
		return
	}
	if err == nil && view.Reading {
		var records []store.DuaReading
		records, err = s.store.DuaRead(ctx, *q)
		if err == nil && q.Document != "" && len(records) == 0 {
			if q.Mode != "combined" {
				check := *q
				check.Mode = "combined"
				available, e := s.store.DuaRead(ctx, check)
				if e != nil {
					err = e
				} else if len(available) == 0 {
					s.error(w, r, 404, "Record version unavailable.")
					return
				}
			} else {
				s.error(w, r, 404, "Record version unavailable.")
				return
			}
		}
		view.Printable = store.CheckDuaPrint(records) == nil
		if params.Get("print") == "1" && !view.Printable {
			s.error(w, r, 403, "Export permission is unavailable for this reading selection.")
			return
		}
		var copies []string
		for _, record := range records {
			c := duaCard{DuaReading: record}
			var texts []string
			for _, part := range record.Texts {
				texts = append(texts, part.Text)
			}
			work := record.Title
			if s.synthetic {
				work = "SYNTHETIC reading cards"
			}
			c.Citation = citation.Dua(s.cfg.BaseURL, work, record)
			if store.CheckDuaPrint([]store.DuaReading{record}) == nil {
				c.Copy = strings.Join(texts, "\n") + "\n" + c.Citation + "\n" + record.Notice
				copies = append(copies, c.Copy)
			}
			view.Cards = append(view.Cards, c)
		}
		if q.Document != "" && view.Printable && len(copies) > 1 {
			view.Combined = strings.Join(copies, "\n\n")
		}
		if !q.Print && q.Document == "" && len(records) > 0 && records[0].More {
			params.Set("offset", strconv.Itoa(q.Offset+20))
			view.Next = "?" + params.Encode()
		}
		params.Del("offset")
		params.Set("print", "1")
		view.PrintURL = "?" + params.Encode()
	}
	if err != nil {
		s.log.Error("dua catalogue read", "error", err)
		s.error(w, r, 503, "Reading data could not be loaded.")
		return
	}
	s.render(w, r, 200, p)
}

func duaCountLabel(n *int) string {
	if n == nil {
		return ""
	}
	return fmt.Sprint(*n)
}
