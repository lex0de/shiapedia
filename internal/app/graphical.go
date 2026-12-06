// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/app/graphical.go

package app

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"crypto/subtle"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/lex0de/shiapedia/internal/catalog"
	"github.com/lex0de/shiapedia/internal/config"
	"github.com/lex0de/shiapedia/internal/ingest"
	"github.com/lex0de/shiapedia/internal/store"
)

//go:embed admin.html
var graphicalTemplate string

type graphicalAdmin struct {
	operations                  chan struct{}
	cfg                         config.Config
	registry                    *catalog.Registry
	host, secret, session, csrf string
	expires                     time.Time
	template                    *template.Template
}

type graphicalAcquisition struct {
	ID, Title, License  string
	Bytes               int64
	English, Devotional bool
}

type graphicalSource struct {
	Source                                                       catalog.Source
	State, Reason, Category                                      string
	Records                                                      int
	Acquired, AwaitingValidation, ParserBlocked, QualifiedReview bool
}

type graphicalPage struct {
	Login                                                       bool
	CSRF, DataDir, Message, Detail, Source, Run, Report, Status string
	Filter                                                      string
	Sources                                                     []catalog.Source
	Inventory                                                   []graphicalSource
	Plan                                                        []graphicalAcquisition
	PlanBytes                                                   int64
	Queue                                                       []store.ReviewItem
	CanReview                                                   bool
}

func adminSecret() (string, error) {
	var b [32]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(b[:]), nil
}
func equalSecret(a, b string) bool {
	return len(a) == 64 && len(b) == 64 && subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}

func newGraphicalAdmin(cfg config.Config, r *catalog.Registry, host string) (*graphicalAdmin, error) {
	a := &graphicalAdmin{cfg: cfg, registry: r, host: host, operations: make(chan struct{}, 1), expires: time.Now().Add(8 * time.Hour)}
	var err error
	for _, target := range []*string{&a.secret, &a.session, &a.csrf} {
		*target, err = adminSecret()
		if err != nil {
			return nil, err
		}
	}
	a.template, err = template.New("admin").Parse(graphicalTemplate)
	return a, err
}

func (a *graphicalAdmin) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; form-action 'self'; frame-ancestors 'none'; base-uri 'none'")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	// Firefox needs same-origin referrer context to retain the Origin header on
	// native form POSTs. Cross-origin requests still disclose no referrer.
	w.Header().Set("Referrer-Policy", "same-origin")
	remote, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil || net.ParseIP(remote) == nil || !net.ParseIP(remote).IsLoopback() || r.Host != a.host || time.Now().After(a.expires) {
		http.Error(w, "Local administration session unavailable", 403)
		return
	}
	if r.Method != "GET" && r.Method != "POST" {
		http.Error(w, "Use GET or POST", 405)
		return
	}
	if r.URL.Path != "/" && r.URL.Path != "/action" && r.URL.Path != "/login" {
		http.NotFound(w, r)
		return
	}
	if r.Method == "POST" {
		if r.Header.Get("Origin") != "http://"+a.host || r.Header.Get("Content-Type") != "application/x-www-form-urlencoded" {
			http.Error(w, "Invalid local request origin or type", 403)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 16<<10)
		if err := r.ParseForm(); err != nil {
			http.Error(w, "Invalid or oversized form", 400)
			return
		}
		for _, v := range r.PostForm {
			if len(v) != 1 {
				http.Error(w, "Repeated form field", 400)
				return
			}
		}
	}
	cookie, err := r.Cookie("shiapedia-admin")
	authenticated := err == nil && equalSecret(cookie.Value, a.session)
	if r.URL.Path == "/login" && r.Method == "POST" {
		if !equalSecret(r.PostForm.Get("secret"), a.secret) {
			http.Error(w, "Invalid session secret", 403)
			return
		}
		http.SetCookie(w, &http.Cookie{Name: "shiapedia-admin", Value: a.session, Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode, MaxAge: 8 * 3600})
		http.Redirect(w, r, "/", 303)
		return
	}
	if !authenticated {
		a.render(w, graphicalPage{Login: true, DataDir: a.cfg.DataDir})
		return
	}
	if r.Method == "POST" && !equalSecret(r.PostForm.Get("csrf"), a.csrf) {
		http.Error(w, "Invalid CSRF token", 403)
		return
	}
	if r.Method == "GET" && r.URL.Path != "/" {
		http.Error(w, "Use an explicit form action", 405)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Minute)
	defer cancel()
	p := graphicalPage{CSRF: a.csrf, DataDir: a.cfg.DataDir, Filter: r.URL.Query().Get("filter")}
	for _, source := range a.registry.Sources {
		if _, err := ingest.ProviderURL(source); err == nil && source.Rights.Permissions.Allows("index", "display") {
			_, n, _ := source.ArtifactPins()
			license := ""
			if source.Rights.License != nil {
				license = *source.Rights.License
			}
			p.Plan = append(p.Plan, graphicalAcquisition{source.ID, source.Title, license, n, slices.Contains(source.Languages, "en"), sourceSelected(source, options{corpus: "devotional"})})
			p.PlanBytes += n
		}
		if source.CatalogueEligible() && p.Filter != "historical" || !source.CatalogueEligible() && p.Filter == "historical" {
			p.Sources = append(p.Sources, source)
		}
	}
	if r.Method == "POST" {
		select {
		case a.operations <- struct{}{}:
			defer func() { <-a.operations }()
		default:
			http.Error(w, "Another administration operation is active", 409)
			return
		}
		p.Message = a.action(ctx, r, &p)
	}
	referenceReady := map[string]bool{}
	var libraryStatus store.LibraryStatus
	s, err := store.Open(ctx, a.cfg.DataDir, false, false)
	if err != nil {
		p.Message += " Library unavailable: " + err.Error()
	} else {
		if err = s.CheckSchema(ctx); err == nil {
			err = s.CheckRegistry(ctx, a.registry)
		}
		if err == nil {
			p.Queue, err = s.ReviewQueue(ctx, "")
		}
		if err == nil {
			for _, item := range p.Queue {
				if item.State != "awaiting-review" && item.State != "approved" {
					continue
				}
				source, e := sourceByID(a.registry, item.Source)
				if e != nil {
					continue
				}
				run, e := s.ImportRun(ctx, item.ID)
				if e == nil {
					_, e = store.ReferenceBasis(run, source)
					referenceReady[item.Source] = e == nil
				}
			}
		}
		if err == nil {
			if status, e := s.Status(ctx, a.registry); e == nil {
				libraryStatus = status
				b, _ := json.MarshalIndent(status, "", "  ")
				p.Status = string(b)
			} else {
				err = e
			}
		}
		err = errors.Join(err, s.Close())
		if err != nil {
			p.Message += " " + err.Error()
		}
	}
	for _, source := range p.Sources {
		row := graphicalSource{Source: source, State: "rights-unresolved", Reason: strings.Join(source.Blockers, "; "), Category: "Qualified assessment required unless individual reference evidence exists"}
		if !source.CatalogueEligible() {
			row.State = "historical"
		} else if ingest.CheckSource(source) == nil {
			row.State = "available-for-acquisition"
			if !source.Rights.Permissions.Allows("index", "display") {
				row.State = "rights-unresolved"
			}
		}
		if source.Status == "link-only" && source.CatalogueEligible() {
			row.State = "external-only"
		}
		for _, item := range p.Queue {
			if item.Source != source.ID {
				continue
			}
			row.Acquired = true
			row.ParserBlocked = row.ParserBlocked || item.State == "validation-failed"
			row.QualifiedReview = row.QualifiedReview || item.State == "awaiting-review" && !referenceReady[source.ID]
			row.Records = item.Records
			row.State = item.State
			if item.State == "published" {
				row.State = "published"
			}
			// Eligibility is fully revalidated under the exclusive lock before publication.
			if source.EditoriallyEligible() && store.ReferenceLabel(source) != "" {
				row.Category = "Source-faithful reference; scholarly authentication not independently assessed"
				if referenceReady[source.ID] {
					row.State = "ready-to-publish"
				}
			}
		}
		if !row.Acquired && source.CanStage() {
			hash, _, _ := source.ArtifactPins()
			if info, e := os.Lstat(filepath.Join(a.cfg.DataDir, "artifacts", "sha256", hash)); e == nil && info.Mode().IsRegular() {
				row.Acquired, row.AwaitingValidation = true, true
				row.Reason = "Retained artifact path present; integrity and provenance must be validated before admission. " + row.Reason
			}
		}
		keep := p.Filter == "" || p.Filter == "historical" || p.Filter == row.State
		switch p.Filter {
		case "structured-text":
			keep = sourceCorpusSelected(source, "structured-text")
		case "original-document":
			keep = source.Book != nil && source.Book.Document != nil
		case "partial":
			keep = source.LocalEdition() != nil && source.LocalEdition().Coverage == "partial"
		case "book-reference-only":
			keep = source.Book != nil && slices.Contains([]string{"al-kafi", "al-faqih", "al-istibsar", "tahdhib-al-ahkam", "nahj-al-balaghah"}, source.Book.CollectionID) && source.Book.Format == "openiti-markdown"
		case "acquired":
			keep = row.Acquired
		case "awaiting-validation":
			keep = row.AwaitingValidation
		case "parser-blocked":
			keep = row.ParserBlocked
		case "qualified-review":
			keep = row.QualifiedReview
		}
		if p.Filter == "missing-english" || p.Filter == "missing-arabic" || p.Filter == "missing-persian" {
			language := "en"
			if p.Filter == "missing-arabic" {
				language = "ar"
			} else if p.Filter == "missing-persian" {
				language = "fa"
			}
			keep = source.Book != nil && !slices.Contains(source.Languages, language)
			for _, peer := range a.registry.Sources {
				if peer.EditoriallyEligible() && sourceWork(peer) == sourceWork(source) && slices.Contains(peer.Languages, language) && completeReadableCounterpart(peer, libraryStatus) {
					keep = false
				}
			}
		}
		if keep {
			p.Inventory = append(p.Inventory, row)
		}
	}
	queue := p.Queue
	p.Queue = nil
	for _, item := range queue {
		source, e := sourceByID(a.registry, item.Source)
		if e != nil {
			continue
		}
		if p.Filter == "historical" && !source.CatalogueEligible() || p.Filter != "historical" && source.CatalogueEligible() && (item.State != "published" || p.Filter == "published") {
			p.Queue = append(p.Queue, item)
		}
	}
	a.render(w, p)
}

func (a *graphicalAdmin) render(w http.ResponseWriter, p graphicalPage) {
	var b bytes.Buffer
	if err := a.template.Execute(&b, p); err != nil {
		http.Error(w, "Administration rendering failed", 500)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(b.Bytes())
}

func (a *graphicalAdmin) action(ctx context.Context, r *http.Request, p *graphicalPage) string {
	action := r.PostForm.Get("action")
	if action == "publish-references" || action == "acquire-eligible" {
		required := "local-reference"
		if action == "acquire-eligible" {
			required = "acquire"
		}
		if r.PostForm.Get("confirm") != required {
			return "Type " + required + " to confirm the displayed batch policy."
		}
		var out bytes.Buffer
		t := terminal{ctx, bufio.NewScanner(strings.NewReader(required + "\n")), &out}
		o := options{command: "sources " + action, position: 1, ordinal: -1}
		if action == "acquire-eligible" {
			switch r.PostForm.Get("batch-scope") {
			case "", "all":
			case "english":
				o.language = "en"
			case "devotional":
				o.corpus = "devotional"
			default:
				return "Choose a displayed acquisition scope."
			}
		}
		if action == "publish-references" {
			o.typed = required
		}
		code, err := sourceAction(ctx, t, a.cfg, a.registry, o)
		if err != nil {
			return out.String() + " " + err.Error()
		}
		return fmt.Sprintf("Batch exit %d. %s", code, out.String())
	}
	sourceID := r.PostForm.Get("source")
	var source catalog.Source
	for _, s := range a.registry.Sources {
		if s.ID == sourceID {
			source = s
			break
		}
	}
	if source.ID == "" {
		return "Choose a known source."
	}
	p.Source = source.ID
	if !source.CatalogueEligible() {
		return "Historical excluded source: active acquisition, preview and publication are unavailable."
	}
	if action == "acquire" {
		if r.PostForm.Get("confirm") != "acquire" {
			return "Type acquire to authorize this exact qualified artifact."
		}
		if !source.CanStage() {
			return "Source acquisition is not permission-qualified."
		}
		args := []string{"import", "--source", source.ID, "--data-dir", a.cfg.DataDir, "--timeout", "5m"}
		if a.cfg.Manifest != "" {
			args = append(args, "--manifest", a.cfg.Manifest)
		}
		if file := r.PostForm.Get("file"); file != "" {
			args = append(args, "--file", file)
		} else {
			args = append(args, "--network")
		}
		var out, fail bytes.Buffer
		code := Run(ctx, args, &out, &fail, os.LookupEnv)
		return fmt.Sprintf("Acquisition exit %d. %s%s", code, out.String(), fail.String())
	}
	s, err := store.Open(ctx, a.cfg.DataDir, true, false)
	if err != nil {
		return err.Error()
	}
	defer s.Close()
	if err = s.CheckSchema(ctx); err == nil {
		err = s.CheckRegistry(ctx, a.registry)
	}
	if err != nil {
		return err.Error()
	}
	run, err := s.ImportRun(ctx, r.PostForm.Get("run"))
	if err != nil || run.SourceID != source.ID {
		return "Choose an import belonging to this source."
	}
	p.Run, p.Report = run.ID, run.ReportSHA256
	if err = s.RevalidateImport(ctx, run.ID, source, a.registry.Hash); err != nil {
		return "Revalidation: " + err.Error()
	}
	switch action {
	case "inspect":
		position, _ := strconv.Atoi(r.PostForm.Get("position"))
		if position < 1 {
			position = 1
		}
		preview, e := s.PreviewImport(ctx, run.ID, r.PostForm.Get("record"), position, source, a.registry.Hash)
		if e != nil {
			return e.Error()
		}
		b, e := json.MarshalIndent(struct {
			Source  catalog.Source
			Run     store.ImportRun
			Preview store.ReviewPreview
		}{source, run, preview}, "", "  ")
		if e != nil {
			return e.Error()
		}
		p.Detail = string(b)
		p.CanReview = true
		return "Inspect the exact report, source notices and original text before recording an attestation. Qualified review remains necessary for unresolved religious attribution and transformed text."
	case "approve":
		if r.PostForm.Get("report") != run.ReportSHA256 {
			return "The report changed. Inspect it again; no approval recorded."
		}
		if r.PostForm.Get("attest") != "reviewed" || r.PostForm.Get("authorize") != "authorized" || r.PostForm.Get("confirm") != "approve" {
			return "Explicit editorial review, publication authorization and typed approval are required."
		}
		err = s.ApproveImport(ctx, run.ID, run.ReportSHA256, r.PostForm.Get("reviewer"), true, true, source, a.registry.Hash)
	case "publish":
		if r.PostForm.Get("confirm") != "publish" {
			return "Type publish to activate this individually approved edition."
		}
		if err = s.PublicationReady(ctx, run, source, a.registry.Hash); err == nil {
			err = s.PromoteImport(ctx, run.ID, source, a.registry.Hash)
		}
	default:
		return "Unknown administration action."
	}
	if err != nil {
		return err.Error()
	}
	return "Operation completed with the existing exact-report permission and review gates."
}

func runGraphical(ctx context.Context, cfg config.Config, r *catalog.Registry, out io.Writer) error {
	host, _, err := net.SplitHostPort(cfg.Listen)
	ip := net.ParseIP(host)
	if err != nil || ip == nil || !ip.IsLoopback() {
		return fmt.Errorf("admin requires an explicit loopback IP, for example --listen 127.0.0.1:8091")
	}
	listener, err := net.Listen("tcp", cfg.Listen)
	if err != nil {
		return err
	}
	a, err := newGraphicalAdmin(cfg, r, listener.Addr().String())
	if err != nil {
		listener.Close()
		return err
	}
	fmt.Fprintf(out, "Private Shiapedia administrator: http://%s\nLibrary: %s\nSession secret (enter only in the local login form): %s\nStop the reading server before maintenance. Session expires in eight hours.\n", a.host, cfg.DataDir, a.secret)
	server := &http.Server{Handler: a, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 5 * time.Minute, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 16 << 10}
	done := make(chan error, 1)
	go func() { done <- server.Serve(listener) }()
	select {
	case err := <-done:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		stop, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return server.Shutdown(stop)
	}
}
