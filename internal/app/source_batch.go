// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/app/source_batch.go

package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/lex0de/shiapedia/internal/catalog"
	"github.com/lex0de/shiapedia/internal/config"
	"github.com/lex0de/shiapedia/internal/ingest"
	"github.com/lex0de/shiapedia/internal/store"
)

func batchIDs(value string) ([]string, error) {
	ids := strings.Split(value, ",")
	if len(ids) > 64 {
		return nil, fmt.Errorf("choose at most 64 source IDs per batch")
	}
	seen := map[string]bool{}
	for i, id := range ids {
		id = strings.TrimSpace(id)
		if !catalog.ValidID(id) || seen[id] {
			return nil, fmt.Errorf("supply unique exact source IDs separated by commas")
		}
		ids[i], seen[id] = id, true
	}
	return ids, nil
}

type sourceBatchEntry struct {
	source                           catalog.Source
	run                              store.ImportRun
	file                             string
	Source, Edition, Version, State  string
	Error, Report, Artifact, Release string
	Impact                           ingest.Diff
}

func sourceBatch(ctx context.Context, t terminal, cfg config.Config, r *catalog.Registry, o options) (int, error) {
	if o.command == "sources review-batch" {
		return reviewSourceBatch(ctx, t.out, cfg, r, o.source)
	}
	ids, err := batchIDs(o.source)
	if err != nil {
		return 0, err
	}
	if o.file != "" && len(ids) != 1 {
		return 0, fmt.Errorf("a local file must be assigned to exactly one source")
	}
	s, err := managerStore(ctx, cfg, r, true)
	if err != nil {
		return 0, err
	}
	defer s.Close()
	publish := o.command == "sources publish-batch"
	op, cancel := context.WithTimeout(ctx, cfg.Timeout)
	entries := planSourceBatch(op, s, r, ids, o, publish)
	cancel()
	if !cfg.JSON {
		showBatchPlan(t.out, entries, publish)
	}
	var ready []string
	var payloadBytes int64
	for i := range entries {
		e := &entries[i]
		if e.Error == "" {
			ready = append(ready, e.Source)
			_, n, _ := e.source.ArtifactPins()
			payloadBytes += n
		}
	}
	if len(ready) == 0 {
		return sourceBatchResult(t.out, cfg.JSON, entries), nil
	}
	if payloadBytes > 512<<20 {
		return 0, fmt.Errorf("select at most 512 MiB of pinned artifacts per batch")
	}
	if !publish && !cfg.JSON {
		fmt.Fprintf(t.out, "Selected originals: %d bytes. Planning estimate with staging and WAL: %d bytes.\n", payloadBytes, 4*payloadBytes+(64<<20))
		if o.dryRun {
			fmt.Fprintln(t.out, "Validation preview only. Originals and exact reports may be retained privately.")
		}
	}
	verb := "acquire"
	if publish {
		verb = "publish"
	}
	if o.typed != "" || cfg.JSON {
		if o.typed != strings.Join(ready, ",") {
			return 0, fmt.Errorf("--confirm must name the exact eligible source list in the displayed order: %s", strings.Join(ready, ","))
		}
	} else if err := t.confirm("Continue with this selected batch?", verb); err != nil {
		return 0, err
	}
	for i := range entries {
		e := &entries[i]
		if e.Error != "" {
			continue
		}
		if err := ctx.Err(); err != nil {
			e.State, e.Error = "pending", err.Error()
			continue
		}
		if !cfg.JSON {
			fmt.Fprintf(t.out, "%s %s (%d of %d)\n", verb, e.Source, i+1, len(entries))
		}
		op, cancel := context.WithTimeout(ctx, cfg.Timeout)
		var err error
		if publish {
			err = publishBatchEntry(op, s, r.Hash, e)
		} else {
			err = acquireBatchEntry(op, cfg, s, r.Hash, o, e)
		}
		cancel()
		if err != nil {
			e.Error = err.Error()
		}
	}
	if publish && ctx.Err() == nil {
		op, cancel := context.WithTimeout(ctx, cfg.Timeout)
		err := s.Verify(op)
		cancel()
		if err != nil {
			sourceBatchResult(t.out, cfg.JSON, entries)
			return 0, fmt.Errorf("check committed batch results before retrying; library verification requires attention: %w", err)
		}
	}
	return sourceBatchResult(t.out, cfg.JSON, entries), nil
}

func planSourceBatch(ctx context.Context, s *store.Store, r *catalog.Registry, ids []string, o options, publish bool) []sourceBatchEntry {
	entries := make([]sourceBatchEntry, 0, len(ids))
	for _, id := range ids {
		e := sourceBatchEntry{Source: id, State: "blocked"}
		source, err := sourceByID(r, id)
		if err == nil {
			e.source = source
			switch {
			case source.Quran != nil:
				e.Edition, e.Version = source.Quran.EditionID, source.Quran.Version
			case source.LocalEdition() != nil:
				e.Edition, e.Version = source.LocalEdition().EditionID, source.LocalEdition().Version
			}
		}
		if err == nil && publish {
			err = prepareBatchPublication(ctx, s, r, &e)
		} else if err == nil {
			err = ingest.CheckSource(source)
			if err == nil {
				err = s.CheckImportWithdrawal(ctx, source)
			}
			if err == nil {
				e.file, err = chooseBatchFile(source, o.file, o.from)
				if err == nil && e.file == "" {
					_, err = ingest.ProviderURL(source)
				}
			}
		}
		if err != nil {
			e.Error = err.Error()
		} else {
			e.State = "ready"
		}
		entries = append(entries, e)
	}
	return entries
}

func chooseBatchFile(s catalog.Source, path, dir string) (string, error) {
	if path != "" || dir == "" {
		return path, nil
	}
	name, _, _ := s.ArtifactPins()
	if s.Book != nil && s.Book.Format == "openiti-markdown" && catalog.ValidID(s.Book.CorpusURI) {
		path = filepath.Join(dir, s.Book.CorpusURI)
		if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
			return path, err
		}
	}
	path = filepath.Join(dir, name)
	_, err := os.Lstat(path)
	return path, err
}

func prepareBatchPublication(ctx context.Context, s *store.Store, r *catalog.Registry, e *sourceBatchEntry) error {
	items, err := s.ReviewQueue(ctx, e.Source, "approved")
	if err != nil {
		return err
	}
	if len(items) != 1 {
		return fmt.Errorf("need exactly one approved run; use review publish --run for an ambiguous selection")
	}
	e.run, err = s.ImportRun(ctx, items[0].ID)
	if err != nil {
		return err
	}
	if err := s.PublicationReady(ctx, e.run, e.source, r.Hash); err != nil {
		return err
	}
	e.Release, e.Impact, err = s.ActivationImpact(ctx, e.run, e.source)
	e.Report, e.Artifact = e.run.ReportSHA256, e.run.ArtifactSHA256
	return err
}

func showBatchPlan(out io.Writer, entries []sourceBatchEntry, publish bool) {
	for _, e := range entries {
		if e.Error != "" {
			fmt.Fprintf(out, "%s · blocked · %s\n", e.Source, terminalText(e.Error))
			for _, condition := range e.source.Blockers {
				fmt.Fprintln(out, "  Outstanding:", terminalText(condition))
			}
			continue
		}
		_, bytes, _ := e.source.ArtifactPins()
		fmt.Fprintf(out, "%s · %s · %s · %s · %d artifact bytes\n", e.Source, terminalText(e.source.Provider), e.Edition, terminalText(e.Version), bytes)
		if e.file != "" {
			fmt.Fprintln(out, "  Local original:", terminalText(e.file))
		}
		printRights(out, e.source)
		for _, condition := range e.source.Rights.Conditions {
			fmt.Fprintln(out, "  Condition:", terminalText(condition))
		}
		if publish {
			fmt.Fprintf(out, "  Approved run %s · exact report %s · active %s · proposed release-%s\n", e.run.ID, e.Report, e.Release, e.run.ID)
			fmt.Fprintf(out, "  %d added · %d removed · %d text changes · %d note changes · edition metadata changed=%t\n", e.Impact.Added, e.Impact.Removed, e.Impact.ChangedText, e.Impact.ChangedNotes, e.Impact.MetadataChanged)
		} else {
			fmt.Fprintln(out, "  Structural validation followed by explicit editorial approval and publication")
		}
	}
}

func publishBatchEntry(ctx context.Context, s *store.Store, registry string, e *sourceBatchEntry) error {
	fresh, err := s.ImportRun(ctx, e.run.ID)
	if err != nil {
		return err
	}
	if fresh.ReportSHA256 != e.Report || fresh.State != "approved" {
		return fmt.Errorf("%w: batch approval changed", ingest.ErrIntegrity)
	}
	if err := s.PromoteImport(ctx, fresh.ID, e.source, registry); err != nil {
		return err
	}
	e.State, e.Release = "published", "release-"+fresh.ID
	return nil
}

func acquireBatchEntry(ctx context.Context, cfg config.Config, s *store.Store, registry string, o options, e *sourceBatchEntry) error {
	file := e.file
	var run store.ImportRun
	var err error
	if _, immutable := e.source.QualifiedArtifactURL(); immutable && file == "" {
		hash, size, _ := e.source.ArtifactPins()
		a := ingest.Artifact{SHA256: hash, Bytes: size, Path: "artifacts/sha256/" + hash}
		if err = s.CheckImportWithdrawal(ctx, e.source); err != nil {
			return err
		}
		if err = ingest.VerifyArtifact(ctx, cfg.DataDir, a); err == nil {
			run, err = s.StageImport(ctx, registry, e.source, a, o.dryRun)
		} else if !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	if run.ID == "" && (err == nil || errors.Is(err, os.ErrNotExist)) {
		run, err = acquireAndStage(ctx, s, cfg.DataDir, registry, e.source, file, file == "", o.dryRun)
	}
	if run.ID != "" {
		e.State, e.Report, e.Artifact, e.run = run.State, run.ReportSHA256, run.ArtifactSHA256, run
	}
	return err
}

func sourceBatchResult(out io.Writer, structured bool, entries []sourceBatchEntry) int {
	code := 0
	for i := range entries {
		e := &entries[i]
		if e.Error != "" {
			code = 3
			if e.State == "ready" {
				e.State = "pending"
			}
		}
		if !structured {
			fmt.Fprintf(out, "%s · %s · %s\n", e.Source, e.State, terminalText(e.Error))
			if e.Report != "" {
				fmt.Fprintf(out, "  Artifact %s · exact report %s\n", e.Artifact, e.Report)
			}
		}
	}
	if structured && output(out, entries) != 0 {
		return 1
	}
	return code
}

func reviewSourceBatch(ctx context.Context, out io.Writer, cfg config.Config, r *catalog.Registry, filter string) (int, error) {
	s, err := managerStore(ctx, cfg, r, false)
	if err != nil {
		return 0, err
	}
	defer s.Close()
	op, cancel := context.WithTimeout(ctx, cfg.Timeout)
	defer cancel()
	items, err := s.ReviewQueue(op, filter, "awaiting-review", "approved", "validation-failed")
	if err != nil {
		return 0, err
	}
	if cfg.JSON {
		return output(out, items), nil
	}
	for _, item := range items {
		run, err := s.ImportRun(op, item.ID)
		if err != nil {
			return 0, err
		}
		source, err := runSource(r, run)
		if err != nil {
			return 0, err
		}
		var report ingest.Report
		if err := json.Unmarshal([]byte(run.Report), &report); err != nil {
			return 0, err
		}
		if err := showReview(out, cfg.DataDir, run, source); err != nil {
			return 0, err
		}
		fmt.Fprintf(out, "Records: %d · retained original: %s\n", report.Records, filepath.Join(cfg.DataDir, "artifacts", "sha256", run.ArtifactSHA256))
		for _, peer := range r.Sources {
			if sourceWork(source) != "" && sourceWork(peer) == sourceWork(source) && source.ID != peer.ID {
				fmt.Fprintf(out, "  Counterpart candidate %s · %s\n", peer.ID, strings.Join(peer.Languages, ", "))
			}
		}
	}
	if len(items) == 0 {
		fmt.Fprintln(out, "No sources awaiting review or publication.")
	}
	return 0, nil
}
