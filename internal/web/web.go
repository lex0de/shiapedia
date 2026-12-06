// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/web/web.go

// Package web serves embedded, read-only catalogue and document pages.
package web

import (
	"bytes"
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"html/template"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/lex0de/shiapedia/internal/catalog"
	"github.com/lex0de/shiapedia/internal/citation"
	"github.com/lex0de/shiapedia/internal/config"
	"github.com/lex0de/shiapedia/internal/hadith"
	"github.com/lex0de/shiapedia/internal/quran"
	"github.com/lex0de/shiapedia/internal/search"
	"github.com/lex0de/shiapedia/internal/store"
)

//go:embed views/*.html static/*
var assets embed.FS

type site struct {
	cfg       config.Config
	store     *store.Store
	registry  *catalog.Registry
	templates *template.Template
	search    *search.Service
	log       *slog.Logger
	synthetic bool
}
type page struct {
	Imami                                             *imamiView
	Evidence                                          *evidenceView
	Dossier                                           *dossierView
	Dossiers                                          []store.DossierCard
	Scholarly                                         *scholarlyView
	Writings                                          *writingsView
	Availability                                      string
	Kind, Title, Query, Mode, Next, Citation, Message string
	Status, Count                                     int
	Synthetic                                         bool
	Sources                                           []catalog.PublicSource
	Source                                            catalog.PublicSource
	Document                                          catalog.Document
	Documents                                         []catalog.Document
	Quran                                             *quranView
	Editions                                          []store.QuranEdition
	Corpus, Edition                                   string
	Choices                                           []quran.Surah
	Dua                                               *duaView
	DuaEditions                                       []store.HadithEdition
	Hadith                                            *hadithView
	HadithEditions                                    []store.HadithEdition
}

// New verifies the explicit schema and permission snapshot before serving.
func New(ctx context.Context, cfg config.Config, s *store.Store, registry *catalog.Registry, logger *slog.Logger) (http.Handler, error) {
	if err := s.CheckSchema(ctx); err != nil {
		return nil, err
	}
	if err := s.CheckRegistry(ctx, registry); err != nil {
		return nil, err
	}
	if err := s.Verify(ctx); err != nil {
		return nil, err
	}
	development, _, _, err := s.State(ctx)
	if err != nil {
		return nil, err
	}
	referenceLabels := map[string]string{}
	for _, source := range registry.Sources {
		referenceLabels[source.ID] = store.ReferenceLabel(source)
	}
	functions := template.FuncMap{"referenceLabel": func(source string) string { return referenceLabels[source] }, "dossierPath": dossierPath, "topicLabel": topicLabel, "addOne": func(n int) int { return n + 1 },
		"dossierEvidenceCitation": func(e store.DossierEvidence) string {
			result := citation.Reference(cfg.BaseURL, e.Document)
			if e.Editor != "" {
				result += ". Source editor: " + e.Editor
			}
			if e.Grade != "" {
				result += ". Attributed grading: " + e.Grade
			}
			if e.Document.Notice != "" {
				result += "\n" + e.Document.Notice
			}
			return result
		}, "evidenceCorpora": func() any { return corpusOptions }, "evidenceTopics": func() []researchTopic { return researchTopics }, "knownResearchTopic": func(id string) bool {
			return slices.ContainsFunc(researchTopics, func(t researchTopic) bool { return t.ID == id })
		}, "selectedCorpus": func(q search.Query, id string) bool { return slices.Contains(q.Corpora, id) }, "corpusLabel": corpusLabel, "duaCount": duaCountLabel, "duaModes": func() []string { return []string{"combined", "arabic", "english", "persian"} }, "sizeOptions": func() []string { return []string{"small", "medium", "large", "extra"} }, "roleOptions": func() []string { return quranRoles }, "known": func(s string) string {
			if s == "" {
				return "Not recorded"
			}
			return s
		}, "safeURL": catalog.SafeURL, "join": strings.Join, "reportPath": reportPath, "gradeCitation": citation.Grade, "direction": func(lang string) string {
			if lang == "ar" || lang == "fa" {
				return "rtl"
			}
			return "auto"
		}}
	t, err := template.New("library").Funcs(functions).ParseFS(assets, "views/*.html")
	if err != nil {
		return nil, err
	}
	return &site{cfg: cfg, store: s, registry: registry, templates: t, search: search.New(s, cfg.Timeout), log: logger, synthetic: development}, nil
}

func (s *site) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self'; font-src 'self'; connect-src 'none'; object-src 'none'; frame-src 'none'; base-uri 'none'; frame-ancestors 'none'; form-action 'self'")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=(), payment=()")
	w.Header().Set("Cache-Control", "no-store")
	if r.Method != "GET" && r.Method != "HEAD" {
		w.Header().Set("Allow", "GET, HEAD")
		s.error(w, r, 405, "This library has no web administration or write routes.")
		return
	}
	if len(r.RequestURI) > 8192 || len(r.URL.RawQuery) > 4096 {
		s.error(w, r, 414, "The request is too long.")
		return
	}
	if r.ContentLength != 0 {
		s.error(w, r, 413, "Request bodies are not accepted.")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), s.cfg.Timeout)
	defer cancel()
	r = r.WithContext(ctx)
	if r.URL.Path == "/healthz" {
		s.plain(w, r, 200, "ok\n")
		return
	}
	if r.URL.Path == "/readyz" {
		if err := s.store.Ping(ctx); err != nil {
			s.plain(w, r, 503, "not ready\n")
			return
		}
		if err := s.store.CheckSchema(ctx); err != nil {
			s.plain(w, r, 503, "not ready\n")
			return
		}
		s.plain(w, r, 200, "ready\n")
		return
	}
	if strings.HasPrefix(r.URL.Path, "/static/") {
		name := strings.TrimPrefix(r.URL.Path, "/")
		if name != "static/favicon.svg" && name != "static/dossiers.css" && name != "static/evidence.css" && name != "static/books.css" && name != "static/dua.css" && name != "static/style.css" && name != "static/quran.css" && name != "static/hadith.css" && name != "static/citation.js" && name != "static/reader.js" {
			s.error(w, r, 404, "This asset is not available.")
			return
		}
		b, err := assets.ReadFile(name)
		if err != nil {
			s.error(w, r, 500, "The page could not be loaded.")
			return
		}
		mime := "text/css; charset=utf-8"
		if strings.HasSuffix(name, ".svg") {
			mime = "image/svg+xml"
		}
		if strings.HasSuffix(name, ".js") {
			mime = "text/javascript; charset=utf-8"
		}
		w.Header().Set("Content-Type", mime)
		if r.Method != "HEAD" {
			if _, err := w.Write(b); err != nil {
				s.log.Debug("asset response interrupted")
			}
		}
		return
	}
	if r.URL.Path == "/comparative" || strings.HasPrefix(r.URL.Path, "/comparative/") || r.URL.Path == "/fatawa/islamqa" || strings.HasPrefix(r.URL.Path, "/fatawa/islamqa/") {
		s.error(w, r, http.StatusNotFound, "This resource is outside the active Twelver library.")
		return
	}
	if slices.Contains([]string{"/ahl-al-bayt", "/maraji", "/tafsir", "/fiqh", "/ziyarat", "/devotions", "/nahj-al-balaghah", "/theology"}, r.URL.Path) || strings.HasPrefix(r.URL.Path, "/ahl-al-bayt/") || strings.HasPrefix(r.URL.Path, "/maraji/") {
		s.imamiRoute(w, r)
		return
	}
	if r.URL.Path == "/research" || strings.HasPrefix(r.URL.Path, "/research/") {
		copy := r.Clone(r.Context())
		u := *r.URL
		u.Path = "/refutations" + strings.TrimPrefix(u.Path, "/research")
		copy.URL = &u
		s.dossierRoute(w, copy)
		return
	}
	if r.URL.Path == "/refutations" || strings.HasPrefix(r.URL.Path, "/refutations/") {
		s.dossierRoute(w, r)
		return
	}
	if r.URL.Path == "/evidence" || r.URL.Path == "/topics" || strings.HasPrefix(r.URL.Path, "/topics/") {
		s.evidenceRoute(w, r)
		return
	}
	if r.URL.Path == "/fatawa" || strings.HasPrefix(r.URL.Path, "/fatawa/") || r.URL.Path == "/articles" || strings.HasPrefix(r.URL.Path, "/articles/") ||
		strings.HasPrefix(r.URL.Path, "/scholars/") && strings.Count(r.URL.Path, "/") == 3 && (strings.HasSuffix(r.URL.Path, "/articles") || strings.HasSuffix(r.URL.Path, "/fatawa")) {
		s.writingsRoute(w, r)
		return
	}
	if r.URL.Path == "/books" || strings.HasPrefix(r.URL.Path, "/books/") {
		s.bookRoute(w, r)
		return
	}
	if r.URL.Path == "/scholars" || strings.HasPrefix(r.URL.Path, "/scholars/") {
		s.scholarRoute(w, r)
		return
	}
	if r.URL.Path == "/duas" || strings.HasPrefix(r.URL.Path, "/duas/") || strings.HasPrefix(r.URL.Path, "/adhkar/") {
		s.duaRoute(w, r)
		return
	}
	if r.URL.Path == "/quran" || strings.HasPrefix(r.URL.Path, "/quran/") {
		s.quranRoute(w, r)
		return
	}
	if r.URL.Path == "/hadith" || strings.HasPrefix(r.URL.Path, "/hadith/") {
		s.hadithRoute(w, r)
		return
	}
	p := page{Synthetic: s.synthetic, Mode: "normalized"}
	var err error
	switch r.URL.Path {
	case "/":
		p.Kind, p.Title = "home", "A library built around its sources"
		p.Count, err = s.store.Count(ctx)
		if err == nil {
			p.Sources, err = s.sources(ctx)
		}
		if err == nil {
			p.Editions, err = s.store.QuranEditions(ctx)
		}
		if err == nil {
			p.HadithEditions, err = s.store.HadithEditions(ctx)
		}
	case "/sources":
		p.Kind, p.Title = "sources", "Sources & availability"
		p.Sources, err = s.sources(ctx)
	case "/library":
		p.Kind, p.Title = "library", "Available library"
		var results catalog.Page
		results, err = s.store.Browse(ctx, r.URL.Query().Get("cursor"))
		p.Documents = results.Documents
		if results.Next != "" {
			p.Next = "/library?cursor=" + url.QueryEscape(results.Next)
		}
	case "/search":
		values, parseErr := url.ParseQuery(r.URL.RawQuery)
		if parseErr != nil {
			s.error(w, r, 400, "Invalid search parameters.")
			return
		}
		for _, items := range values {
			if len(items) != 1 {
				s.error(w, r, 400, "Search parameters must not be repeated.")
				return
			}
		}
		p.Kind, p.Title, p.Query = "search", "Search the library", values.Get("q")
		p.Corpus, p.Edition = values.Get("corpus"), values.Get("edition")
		p.Availability = values.Get("availability")
		if p.Availability != "" && p.Availability != "external" && p.Availability != "local" {
			s.error(w, r, 400, "Choose local or external availability.")
			return
		}
		if p.Corpus != "" && p.Corpus != "quran" && p.Corpus != "hadith" && p.Corpus != "dua" && p.Corpus != "book" && p.Corpus != "fatwa" && p.Corpus != "article" && p.Corpus != "dossier" || p.Edition != "" && !catalog.ValidID(p.Edition) {
			s.error(w, r, 400, "Invalid search filter.")
			return
		}
		p.Editions, err = s.store.QuranEditions(ctx)
		if err != nil {
			s.error(w, r, 503, "Available editions could not be loaded.")
			return
		}
		p.HadithEditions, err = s.store.HadithEditions(ctx)
		if err != nil {
			s.error(w, r, 503, "Available hadith editions could not be loaded.")
			return
		}
		p.DuaEditions, err = s.store.DuaEditions(ctx)
		if err != nil {
			s.error(w, r, 503, "Dua editions unavailable.")
			return
		}
		if mode := values.Get("mode"); mode != "" {
			p.Mode = mode
		}
		if p.Mode != "normalized" && p.Mode != "exact" {
			s.error(w, r, 400, "Choose normalized words or a literal exact phrase.")
			return
		}
		if p.Query != "" {
			if p.Availability != "external" && (p.Corpus == "" || p.Corpus == "dossier") && values.Get("cursor") == "" {
				q, availability, parseErr := evidenceRequest(values)
				if parseErr == nil && availability != "external" {
					p.Dossiers, err = s.dossierMatches(r, q)
					if err != nil {
						break
					}
					if p.Corpus == "dossier" {
						break
					}
					if len(p.Dossiers) > 0 {
						_, quranReference, _ := quran.Resolve(q.Original)
						_, hadithReference, _ := hadith.Resolve(q.Original)
						_, externalReference, _ := catalog.ParseIslamQAReference(search.Normalize(q.Original))
						_, fatwaReference := fatwaNumber(q.Original)
						if quranReference || hadithReference || externalReference || fatwaReference {
							http.Redirect(w, r, "/evidence?"+values.Encode(), 303)
							return
						}
					}
				}
			}
			if number, direct := fatwaNumber(p.Query); p.Availability != "external" && direct && (p.Corpus == "" || p.Corpus == "fatwa") {
				f := store.WritingFilter{PrimaryOnly: !s.synthetic, Kind: "fatwa", Number: number, Edition: p.Edition, Source: values.Get("source")}
				if f.Validate() != nil {
					s.error(w, r, 400, "Invalid fatwa reference filters.")
					return
				}
				cards, readErr := s.store.Writings(ctx, f)
				if readErr != nil {
					s.error(w, r, 503, "Fatwa references unavailable.")
					return
				}
				if len(cards) == 1 {
					http.Redirect(w, r, cards[0].Path(), 303)
					return
				}
				p.Writings = &writingsView{Cards: cards, ReferenceSearch: true}
				break
			}
			if p.Availability != "external" && (p.Corpus == "" || p.Corpus == "book") && values.Get("work") == "" && values.Get("author") == "" {
				matches, matchErr := s.scholarlyReference(r, p.Query, p.Edition)
				if matchErr != nil {
					s.error(w, r, 503, "Scholarly references unavailable.")
					return
				}
				if matches.Resolved {
					if len(matches.Choices) == 1 && len(p.Dossiers) == 0 {
						http.Redirect(w, r, matches.Choices[0].Path, 303)
						return
					}
					p.Scholarly = matches
					break
				}
			}
			if ref, recognized, refErr := hadith.Resolve(p.Query); recognized && p.Availability != "external" && p.Corpus != "quran" && p.Corpus != "dua" && p.Corpus != "book" && p.Corpus != "fatwa" && p.Corpus != "article" {
				if refErr != nil {
					s.error(w, r, 400, refErr.Error())
					return
				}
				if p.Edition != "" {
					ref.Edition = p.Edition
				}
				choices, resolveErr := s.store.HadithReference(ctx, ref)
				if resolveErr != nil {
					s.error(w, r, 400, "Invalid hadith reference.")
					return
				}
				if len(choices) == 1 {
					d, readErr := s.store.Document(ctx, choices[0].ID, choices[0].Version)
					if readErr != nil {
						s.error(w, r, 404, "This reference is unavailable.")
						return
					}
					http.Redirect(w, r, d.HadithPath, 303)
					return
				}
				p.Hadith = &hadithView{Choices: choices}
				break
			}
			ref, recognized, resolveErr := quran.Resolve(p.Query)
			if recognized && p.Availability != "external" && p.Corpus != "hadith" && p.Corpus != "dua" && p.Corpus != "book" && p.Corpus != "fatwa" && p.Corpus != "article" {
				if resolveErr != nil {
					s.error(w, r, 400, resolveErr.Error())
					return
				}
				if len(ref.Choices) > 0 {
					p.Choices = ref.Choices
					break
				}
				target := ref.Path()
				if p.Edition != "" {
					var selected *store.QuranEdition
					for _, e := range p.Editions {
						if e.ID == p.Edition {
							copy := e
							selected = &copy
							break
						}
					}
					if selected == nil {
						s.error(w, r, 404, "Requested edition is unavailable.")
						return
					}
					separator := "?"
					if strings.Contains(target, "?") {
						separator = "&"
					}
					target += separator + url.Values{"edition": {selected.ID}, "release": {selected.ReleaseID}}.Encode()
				}
				http.Redirect(w, r, target, 303)
				return
			}
			if _, compileErr := search.Compile(p.Query, p.Mode); compileErr != nil {
				s.error(w, r, 400, compileErr.Error())
				return
			}
			var results catalog.Page
			filters := search.Filters{Comparative: false, Source: values.Get("source"), Institution: values.Get("institution"), Resource: values.Get("resource"), Field: values.Get("field"), Author: values.Get("author"), Work: values.Get("work"), Subject: values.Get("subject"), Volume: values.Get("volume"), Section: values.Get("section"), Context: values.Get("context"), Collection: values.Get("collection"), Book: values.Get("book"), Chapter: values.Get("chapter"), Language: values.Get("language"), Narrator: values.Get("narrator"), Scholar: values.Get("scholar"), Grade: values.Get("grade")}
			if validateErr := filters.Validate(); validateErr != nil {
				s.error(w, r, 400, validateErr.Error())
				return
			}
			p.Hadith = &hadithView{Filters: filters}
			if p.Availability != "external" {
				results, err = s.search.FindWithFilters(ctx, p.Query, p.Mode, values.Get("cursor"), p.Edition, p.Corpus, filters)
			}
			p.Documents = results.Documents
			if err == nil && p.Availability != "local" && (p.Corpus == "" || p.Corpus == "fatwa" || p.Corpus == "article") && filters.Field == "" && (values.Get("cursor") == "") && filters.Resource == "" && p.Edition == "" {
				agent := filters.Institution
				if filters.Author != "" && agent == "" {
					agent = "scholar-" + filters.Author
				}
				var links []store.ExternalResource
				links, err = s.store.ExternalResources(ctx, store.WritingFilter{Kind: p.Corpus, Agent: agent, Source: filters.Source, Language: filters.Language, Topic: filters.Subject}, p.Query)
				if !filters.Comparative && !s.synthetic {
					links = slices.DeleteFunc(links, func(e store.ExternalResource) bool { return !s.primarySource(e.Source) })
				}
				p.Writings = &writingsView{External: links, Filter: store.WritingFilter{Source: filters.Source}}
			}
			if results.Next != "" {
				values.Set("cursor", results.Next)
				p.Next = "/search?" + values.Encode()
			}
		}
	default:
		parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
		if len(parts) == 2 && parts[0] == "sources" {
			p.Kind = "source"
			all, loadErr := s.sources(ctx)
			err = loadErr
			found := false
			for _, source := range all {
				if source.ID == parts[1] {
					p.Source = source
					p.Title = source.Title
					found = true
					break
				}
			}
			if err == nil && !found {
				err = sql.ErrNoRows
			}
		} else if (len(parts) == 2 || len(parts) == 4 && parts[2] == "versions") && parts[0] == "documents" {
			version := ""
			if len(parts) == 4 {
				version = parts[3]
			}
			p.Kind = "document"
			p.Document, err = s.store.Document(ctx, parts[1], version)
			if err == nil && p.Document.QuranPath != "" {
				http.Redirect(w, r, p.Document.QuranPath, 303)
				return
			}
			if err == nil && strings.HasPrefix(p.Document.ID, "dua-") {
				http.Redirect(w, r, "/duas/hisn-al-muslim/"+p.Document.EditionID+"/"+p.Document.ID+"?version="+p.Document.Version, 303)
				return
			}
			if err == nil && p.Document.HadithPath != "" {
				http.Redirect(w, r, p.Document.HadithPath, 303)
				return
			}
			if err == nil && strings.HasPrefix(p.Document.ID, "book-") {
				var path string
				path, err = s.store.BookPath(ctx, p.Document)
				if err == nil {
					http.Redirect(w, r, path, 303)
					return
				}
			}
			if err == nil && strings.HasPrefix(p.Document.ID, "writing-") {
				section := "articles"
				var kind string
				kind, err = s.store.WritingKind(ctx, p.Document.Version)
				if err == nil {
					if kind == "fatwa" {
						section = "fatawa"
					}
					http.Redirect(w, r, "/"+section+"/"+p.Document.SourceID+"/"+p.Document.ID+"?version="+p.Document.Version, 303)
					return
				}
			}
			p.Title = p.Document.Title
			p.Citation = citation.Reference(s.cfg.BaseURL, p.Document)
		} else if len(parts) == 2 && parts[0] == "citations" {
			var d catalog.Document
			d, err = s.store.Citation(ctx, parts[1])
			if err == nil {
				http.Redirect(w, r, "/documents/"+d.ID+"/versions/"+d.Version, 303)
				return
			}
		} else {
			err = sql.ErrNoRows
		}
	}
	if err != nil {
		switch {
		case errors.Is(err, sql.ErrNoRows):
			s.error(w, r, 404, "This record is unavailable or is not admitted for display.")
		case errors.Is(err, store.ErrCursor):
			s.error(w, r, 400, err.Error())
		case errors.Is(err, context.DeadlineExceeded), errors.Is(err, context.Canceled):
			s.error(w, r, 503, "The library is busy. Please try again.")
		default:
			s.log.Error("library read failed")
			s.error(w, r, 500, "The library could not complete this request.")
		}
		return
	}
	s.render(w, r, 200, p)
}

func (s *site) sources(ctx context.Context) ([]catalog.PublicSource, error) {
	result, err := s.store.RuntimeSources(ctx, s.registry)
	if err != nil {
		return nil, err
	}
	fixtures, err := s.store.FixtureSources(ctx)
	return append(result, fixtures...), err
}
func (s *site) error(w http.ResponseWriter, r *http.Request, status int, message string) {
	s.render(w, r, status, page{Kind: "error", Title: http.StatusText(status), Status: status, Message: message, Synthetic: s.synthetic})
}
func (s *site) render(w http.ResponseWriter, r *http.Request, status int, p page) {
	var b bytes.Buffer
	if err := s.templates.ExecuteTemplate(&b, "layout", p); err != nil {
		s.log.Error("template rendering failed")
		http.Error(w, "Page unavailable", 500)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if r.Method != "HEAD" {
		if _, err := w.Write(b.Bytes()); err != nil {
			s.log.Debug("page response interrupted")
		}
	}
}
func (s *site) plain(w http.ResponseWriter, r *http.Request, status int, body string) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(status)
	if r.Method != "HEAD" {
		if _, err := fmt.Fprint(w, body); err != nil {
			s.log.Debug("health response interrupted")
		}
	}
}

// Serve bounds connections and shuts down active requests on operator signals.
func Serve(ctx context.Context, cfg config.Config, s *store.Store, registry *catalog.Registry, logger *slog.Logger) error {
	// Whole-library integrity checks scale with corpus size, unlike a reader query.
	// Keep request deadlines unchanged and retain bounded, cancellable startup.
	startup, cancel := context.WithTimeout(ctx, 5*time.Minute)
	logger.Info("verifying library before opening the reading server")
	handler, err := New(startup, cfg, s, registry, logger)
	cancel()
	if err != nil {
		return err
	}
	listener, err := net.Listen("tcp", cfg.Listen)
	if err != nil {
		return err
	}
	server := &http.Server{Handler: handler, ReadTimeout: cfg.ReadTimeout, WriteTimeout: cfg.WriteTimeout, ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 16 << 10, BaseContext: func(net.Listener) context.Context { return ctx }}
	done := make(chan error, 1)
	go func() { done <- server.Serve(listener) }()
	logger.Info("library listening", "address", listener.Addr().String(), "synthetic", handler.(*site).synthetic)
	select {
	case err := <-done:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		err := server.Shutdown(shutdown)
		if err != nil {
			err = errors.Join(err, server.Close())
		}
		serveErr := <-done
		if errors.Is(serveErr, http.ErrServerClosed) {
			serveErr = nil
		}
		logger.Info("library stopped")
		return errors.Join(err, serveErr)
	}
}
