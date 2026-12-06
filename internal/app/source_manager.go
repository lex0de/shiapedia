// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/app/source_manager.go

package app

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/lex0de/shiapedia/internal/catalog"
	"github.com/lex0de/shiapedia/internal/config"
	"github.com/lex0de/shiapedia/internal/ingest"
	"github.com/lex0de/shiapedia/internal/search"
	"github.com/lex0de/shiapedia/internal/store"
)

func isSourceManager(command string) bool {
	switch command {
	case "sources audit", "sources missing-translations", "sources references", "sources publish-references", "sources acquire-eligible", "sources manage", "sources inventory", "sources acquire", "sources propose", "sources review-batch", "sources publish-batch":
		return true
	}
	return false
}

func validateSourceManagerOptions(o options) error {
	if o.identity != "" || o.edition != "" || o.revision != 0 || o.record != "" || o.position != 1 || o.recordVersion != "" || o.targetVersion != "" || o.locator != "" || o.evidence != "" || o.ordinal != -1 || o.run != "" || o.confirm || o.reportHash != "" || o.reviewer != "" || o.network || o.attest || o.authorize || o.online || o.label != "" || o.ledger != "" || o.head != "" || o.actor != "" || o.reason != "" || o.scopeKind != "" || o.retention != "" || o.release != "" {
		return fmt.Errorf("flags do not apply to this Source Manager command")
	}
	if o.command != "sources inventory" && o.command != "sources missing-translations" && o.command != "sources acquire-eligible" && o.command != "sources references" && o.command != "sources publish-references" && (o.corpus != "" || o.author != "" || o.work != "" || o.language != "") {
		return fmt.Errorf("coverage filters require sources inventory")
	}
	if o.command != "sources propose" && o.output != "" || o.command != "sources acquire" && (o.file != "" || o.from != "" || o.dryRun) || o.command != "sources acquire" && o.command != "sources publish-batch" && o.command != "sources publish-references" && o.command != "sources acquire-eligible" && o.typed != "" {
		return fmt.Errorf("file, preview, output or confirmation flags do not apply to this command")
	}
	if o.file != "" && o.from != "" {
		return fmt.Errorf("choose one local file or one batch directory")
	}
	if o.command == "sources acquire" || o.command == "sources publish-batch" {
		if _, err := batchIDs(o.source); err != nil {
			return err
		}
	}
	if o.command == "sources manage" || o.command == "sources propose" {
		if o.source != "" || o.flags["json"] == "true" {
			return fmt.Errorf("use this command interactively without --source or --json")
		}
	}
	return nil
}

type sourceInventory struct {
	Source       catalog.Source
	Class        string
	Acquisition  string
	Validation   string
	Work         string
	Counterparts []string
	Pending      []store.ReviewItem
	Published    []store.EditionStatus
	Checks       []store.ProviderStatus
	Withdrawals  []store.Withdrawal
}

type sourceInventoryView struct {
	DataDir, State string
	Revision       int
	Entries        []sourceInventory
}

func sourceWork(s catalog.Source) string {
	if spec := s.LocalEdition(); spec != nil {
		return spec.CollectionID
	}
	if strings.HasPrefix(s.Kind, "quran-") && s.Kind != "quran-tafsir" && s.Kind != "quran-mixed" {
		return "quran"
	}
	return s.BookWork
}

func inventoryRow(s catalog.Source) sourceInventory {
	row := sourceInventory{Source: s, Work: sourceWork(s), Class: "discovery candidate", Acquisition: "permissions or artifact qualification outstanding", Validation: "no supported qualified artifact"}
	switch {
	case s.Status == "link-only":
		row.Class, row.Acquisition = "external-only", "bodies unavailable"
	case s.Status == "rejected":
		row.Class, row.Acquisition = "rejected derivative", "blocked"
	case s.LocalEdition() != nil || s.Quran != nil:
		row.Class = "pinned digital edition"
	case len(s.Editions) > 0:
		row.Class = "edition lead"
	case s.ID == "openiti-release" || s.Kind == "scholarly-website" || s.Kind == "books-fatwa" || s.Kind == "books":
		row.Class = "provider or repository"
	}
	if ingest.CheckSource(s) == nil {
		row.Acquisition, row.Validation = "authorized local file", "exact artifact validation supported"
		if _, err := ingest.ProviderURL(s); err == nil {
			row.Acquisition = "qualified network or authorized local file"
		}
	} else if s.Acquisition.AcquiredAt != "" {
		row.Acquisition, row.Validation = "exact original retained privately", "format or qualified conversion outstanding"
	}
	if s.Book != nil && s.Book.Document != nil {
		row.Class = "original electronic publication"
		row.Validation = "Exact original PDF and factual navigation; no structured text extraction"
	}
	if !s.Rights.Permissions.Allows("index", "display") {
		row.Validation = "Indexing/display rights unresolved; no reference publication"
	}
	if !s.CatalogueEligible() {
		row.Class, row.Acquisition, row.Validation = s.EditorialClass(), "editorially excluded; preserved privately", "not eligible for active admission"
	}
	return row
}

func sourceInCorpus(kind, corpus string) bool {
	return strings.EqualFold(kind, corpus) || strings.HasPrefix(kind, corpus+"-") || kind == corpus+"s"
}

func hasSourceWork(s catalog.Source, work string) bool {
	return work != "" && (sourceWork(s) == work || slices.Contains(s.BookWorks, work))
}

func readSourceInventory(ctx context.Context, cfg config.Config, r *catalog.Registry, o options) (sourceInventoryView, error) {
	v := sourceInventoryView{DataDir: cfg.DataDir, Revision: r.Revision, State: "no local library", Entries: []sourceInventory{}}
	var status store.LibraryStatus
	var withdrawals []store.Withdrawal
	if _, err := os.Lstat(filepath.Join(cfg.DataDir, "library.sqlite")); err == nil {
		s, err := store.Open(ctx, cfg.DataDir, false, false)
		if err != nil {
			return v, err
		}
		defer s.Close()
		status, err = s.Status(ctx, r)
		if err != nil {
			return v, err
		}
		v.State = "installed registry matches"
		if !status.RegistryMatches {
			v.State = fmt.Sprintf("installed registry revision %d; changes require explicit migrate before acquisition", status.InstalledRevision)
		}
		if path, err := s.OperationsLedgerPath(ctx); err == nil && path != "" {
			ledger, err := store.ReadWithdrawalLedger(ctx, path)
			if err != nil {
				return v, err
			}
			withdrawals = ledger.Entries
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return v, err
	}
	for _, s := range r.Sources {
		row := inventoryRow(s)
		if !s.CatalogueEligible() && o.source != s.ID && o.command != "sources audit" {
			continue
		}
		if o.source != "" && o.source != s.ID || o.corpus != "" && !sourceCorpusSelected(s, o.corpus) || o.command != "sources missing-translations" && o.language != "" && !slices.Contains(s.Languages, o.language) || o.work != "" && !hasSourceWork(s, o.work) && !matchesSourceFilter(s.Title, o.work) || o.author != "" && !slices.ContainsFunc(s.Authors, func(a string) bool { return matchesSourceFilter(a, o.author) }) && (s.LocalEdition() == nil || s.LocalEdition().AuthorID != o.author) {
			continue
		}
		if row.Work != "" {
			for _, peer := range r.Sources {
				if peer.EditoriallyEligible() && peer.ID != s.ID && (hasSourceWork(peer, row.Work) || hasSourceWork(s, sourceWork(peer))) && !slices.Equal(peer.Languages, s.Languages) {
					row.Counterparts = append(row.Counterparts, peer.ID+" ("+strings.Join(peer.Languages, ", ")+")")
				}
			}
		}
		if o.command == "sources missing-translations" {
			wanted := o.language
			if wanted == "" {
				wanted = "en"
			}
			if row.Work == "" || slices.Contains(s.Languages, wanted) {
				continue
			}
			found := false
			for _, peer := range r.Sources {
				if peer.EditoriallyEligible() && hasSourceWork(peer, row.Work) && slices.Contains(peer.Languages, wanted) && completeReadableCounterpart(peer, status) {
					found = true
				}
			}
			if found {
				continue
			}
			row.Validation = "No complete currently readable " + wanted + " counterpart; partial editions and qualified acquisition leads remain separate"
		}
		for _, e := range status.Editions {
			if e.Source == s.ID {
				row.Published = append(row.Published, e)
			}
		}
		for _, run := range status.Runs {
			if run.Source == s.ID {
				row.Pending = append(row.Pending, run)
			}
		}
		for _, p := range status.Checks {
			if p.Source == s.ID {
				row.Checks = append(row.Checks, p)
			}
		}
		for _, w := range withdrawals {
			if w.Source == s.ID {
				row.Withdrawals = append(row.Withdrawals, w)
				if w.Edition == "" {
					row.Acquisition = "blocked by source withdrawal"
				}
			}
		}
		v.Entries = append(v.Entries, row)
	}
	return v, nil
}

func matchesSourceFilter(value, prefix string) bool {
	normalized := search.Normalize(prefix)
	return normalized != "" && strings.Contains(search.Normalize(value), normalized)
}

func showSourceInventory(ctx context.Context, cfg config.Config, r *catalog.Registry, o options, out io.Writer) (int, error) {
	deadline, cancel := context.WithTimeout(ctx, cfg.Timeout)
	defer cancel()
	v, err := readSourceInventory(deadline, cfg, r, o)
	if err != nil {
		return 0, err
	}
	if cfg.JSON {
		return output(out, v), nil
	}
	fmt.Fprintf(out, "Library: %s\nRegistry revision %d (%s) · %d matching sources\n", terminalText(v.DataDir), v.Revision, v.State, len(v.Entries))
	for _, e := range v.Entries {
		s := e.Source
		fmt.Fprintf(out, "%s · %s · %s · %s\n  %s · %s · %s\n", s.ID, terminalText(s.Title), e.Class, strings.Join(s.Languages, ", "), s.Status, e.Acquisition, e.Validation)
		fmt.Fprintln(out, "  Editorial classification:", s.EditorialClass())
		if len(e.Counterparts) > 0 {
			fmt.Fprintln(out, "  Other language leads:", strings.Join(e.Counterparts, "; "))
		} else if e.Work != "" {
			fmt.Fprintln(out, "  Other language leads: none in this registry")
		}
		for _, p := range e.Published {
			fmt.Fprintf(out, "  Published %s · %d readable / %d published · %s\n", terminalText(p.Version), p.Readable, p.Published, p.Edition)
		}
		for _, item := range e.Pending {
			fmt.Fprintf(out, "  %s · %s · %d records\n", item.State, item.Edition, item.Records)
		}
		for _, p := range e.Checks {
			fmt.Fprintf(out, "  Provider check %s · pinned %s · recorded %s\n", p.State, terminalText(p.Pinned), terminalText(p.Recorded))
		}
		for _, w := range e.Withdrawals {
			fmt.Fprintf(out, "  Withdrawal %d · edition %s · release %s · retention %s\n", w.Sequence, w.Edition, w.Release, w.Retention)
		}
		if o.source != "" {
			_, _ = adminSources(options{command: "sources inspect", source: s.ID}, cfg, r, out)
			for _, edition := range s.Editions {
				fmt.Fprintf(out, "  Edition %s · %s · %s\n", edition.ID, terminalText(edition.Title), edition.Language)
				if edition.Relationship != "" {
					fmt.Fprintln(out, "  Work relationship:", edition.RelationshipLabel())
				}
				if len(edition.Translators) > 0 {
					fmt.Fprintln(out, "  Translation credit:", terminalText(strings.Join(edition.Translators, ", ")))
				}
			}
		}
	}
	return 0, nil
}

func runSourceManager(ctx context.Context, o options, cfg config.Config, r *catalog.Registry, in io.Reader, out io.Writer) (int, error) {
	t := terminal{ctx, bufio.NewScanner(in), out}
	if o.command == "sources manage" {
		return manageSources(ctx, t, cfg, r)
	}
	return sourceAction(ctx, t, cfg, r, o)
}

func sourceAction(ctx context.Context, t terminal, cfg config.Config, r *catalog.Registry, o options) (int, error) {
	switch o.command {
	case "sources references", "sources publish-references":
		return referenceBatch(ctx, cfg, r, o, t.out)
	case "sources acquire-eligible":
		var ids []string
		for _, source := range r.Sources {
			if sourceSelected(source, o) && ingest.CheckSource(source) == nil {
				if _, err := ingest.ProviderURL(source); err == nil && source.Rights.Permissions.Allows("index", "display") {
					ids = append(ids, source.ID)
				}
			}
		}
		if len(ids) == 0 {
			return 0, fmt.Errorf("no qualified network artifacts in the registry")
		}
		o.command, o.source = "sources acquire", strings.Join(ids, ",")
		return sourceBatch(ctx, t, cfg, r, o)
	case "sources acquire", "sources review-batch", "sources publish-batch":
		return sourceBatch(ctx, t, cfg, r, o)
	case "sources propose":
		return 0, proposeSource(t, cfg, r, o.output)
	case "review", "sources check":
		s, err := managerStore(ctx, cfg, r, true)
		if err != nil {
			return 0, err
		}
		defer s.Close()
		if o.command == "review" {
			return reviewCommand(ctx, t, s, r, cfg, o)
		}
		op, cancel := context.WithTimeout(ctx, cfg.Timeout)
		defer cancel()
		return runImportCommand(op, o, cfg, s, r, t.out)
	default:
		return showSourceInventory(ctx, cfg, r, o, t.out)
	}
}

func manageSources(ctx context.Context, t terminal, cfg config.Config, r *catalog.Registry) (int, error) {
	fmt.Fprintf(t.out, "Shiapedia Source Manager\nLibrary: %s\n", terminalText(cfg.DataDir))
	for {
		answer, err := t.ask("Choose list, corpus, scholar, work, language, inspect, propose, acquire, local, queue, review, publish, updates, references, publish-references, acquire-eligible, acquire-english, acquire-devotional or exit: ")
		if err != nil {
			return 0, err
		}
		o := options{command: "sources inventory", position: 1, ordinal: -1}
		switch answer {
		case "references", "publish-references":
			o.command = "sources " + answer
			if answer == "publish-references" {
				if err := t.confirm("Publish all independently eligible source-faithful reference editions?", "local-reference"); err != nil {
					return 0, err
				}
				o.typed = "local-reference"
			}
		case "acquire-eligible", "acquire-english", "acquire-devotional":
			o.command = "sources acquire-eligible"
			if answer == "acquire-english" {
				o.language = "en"
			}
			if answer == "acquire-devotional" {
				o.corpus = "devotional"
			}
		case "exit":
			return 0, nil
		case "list":
		case "corpus", "scholar", "work", "language", "inspect":
			v, err := t.ask("Filter value or exact source ID: ")
			if err != nil {
				return 0, err
			}
			switch answer {
			case "corpus":
				o.corpus = v
			case "scholar":
				o.author = v
			case "work":
				o.work = v
			case "language":
				o.language = v
			case "inspect":
				o.source = v
			}
		case "propose":
			o.command = "sources propose"
		case "queue":
			o.command = "sources review-batch"
		case "acquire", "local", "publish", "updates", "review":
			o.command = map[string]string{"acquire": "sources acquire", "local": "sources acquire", "publish": "sources publish-batch", "updates": "sources check", "review": "review"}[answer]
			o.source, err = t.ask("Source ID (comma-separated for a batch; blank selects the review queue): ")
			if err == nil && answer == "local" {
				o.file, err = t.ask("Path to the authorized original file: ")
				if err == nil && o.file == "" {
					err = fmt.Errorf("local acquisition needs a file path")
				}
			}
			if err == nil && answer == "updates" {
				if o.source != "tanzil-uthmani-hafs" {
					fmt.Fprintln(t.out, "No supported provider version lookup for this source. Compare the pinned edition with current provider documentation.")
					continue
				}
				err = t.confirm("Check the official provider online?", "check")
			}
			if err != nil {
				return 0, err
			}
		default:
			fmt.Fprintln(t.out, "Choose a listed action.")
			continue
		}
		code, err := sourceAction(ctx, t, cfg, r, o)
		if err != nil || code != 0 {
			return code, err
		}
	}
}

func managerStore(ctx context.Context, cfg config.Config, r *catalog.Registry, write bool) (*store.Store, error) {
	deadline, cancel := context.WithTimeout(ctx, cfg.Timeout)
	defer cancel()
	s, err := store.Open(deadline, cfg.DataDir, write, false)
	if err != nil {
		return nil, err
	}
	if err = s.CheckSchema(deadline); err == nil {
		err = s.CheckRegistry(deadline, r)
	}
	if err != nil {
		return nil, errors.Join(err, s.Close())
	}
	return s, nil
}

// sourceSelected applies explicit selection before any acquisition or publication.
func sourceSelected(s catalog.Source, o options) bool {
	if o.source != "" && o.source != s.ID || o.language != "" && !slices.Contains(s.Languages, o.language) || o.work != "" && !hasSourceWork(s, o.work) {
		return false
	}
	if o.author != "" && !slices.ContainsFunc(s.Authors, func(a string) bool { return matchesSourceFilter(a, o.author) }) {
		return false
	}
	return sourceCorpusSelected(s, o.corpus)
}

func sourceCorpusSelected(s catalog.Source, corpus string) bool {
	corpus = strings.ToLower(corpus)
	switch corpus {
	case "":
		return true
	case "devotional":
		return s.Dua != nil || s.Book != nil && s.Book.Subject == "worship"
	case "structured-text":
		return s.Quran != nil || s.LocalEdition() != nil && (s.Book == nil || s.Book.Document == nil)
	case "original-document":
		return s.Book != nil && s.Book.Document != nil
	case "partial":
		return s.LocalEdition() != nil && s.LocalEdition().Coverage == "partial"
	default:
		return sourceInCorpus(s.Kind, corpus)
	}
}

func completeReadableCounterpart(s catalog.Source, status store.LibraryStatus) bool {
	if ingest.CheckSource(s) != nil || s.LocalEdition() != nil && s.LocalEdition().Coverage != "complete" {
		return false
	}
	for _, e := range status.Editions {
		if e.Source == s.ID && e.Readable > 0 {
			return true
		}
	}
	return false
}
