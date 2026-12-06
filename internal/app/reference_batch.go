// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/app/reference_batch.go

package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/lex0de/shiapedia/internal/catalog"
	"github.com/lex0de/shiapedia/internal/config"
	"github.com/lex0de/shiapedia/internal/ingest"
	"github.com/lex0de/shiapedia/internal/store"
)

type referenceResult struct {
	Source, Edition, State, Reason, Report string
	Records                                int
}

func referenceBatch(ctx context.Context, cfg config.Config, r *catalog.Registry, o options, out io.Writer) (int, error) {
	if o.source != "" {
		source, err := sourceByID(r, o.source)
		if err != nil {
			return 0, err
		}
		if !source.EditoriallyEligible() {
			return 0, fmt.Errorf("source %s is outside active editorial admission", source.ID)
		}
	}
	publish := o.command == "sources publish-references"
	if publish && o.typed != "local-reference" {
		return 0, fmt.Errorf("use --confirm local-reference to publish individually eligible editions under the recorded S2 policy; no human scholarly review is asserted")
	}
	s, err := managerStore(ctx, cfg, r, true)
	if err != nil {
		return 0, err
	}
	defer s.Close()
	op := ctx
	results := []referenceResult{}
	failed := false
	for _, source := range r.Sources {
		if !source.EditoriallyEligible() || (source.Book == nil && source.Quran == nil && source.Hadith == nil) || !sourceSelected(source, o) {
			continue
		}
		items, err := s.ReviewQueue(op, source.ID)
		if err != nil {
			return 0, err
		}
		if len(items) == 0 {
			result := referenceResult{Source: source.ID, State: "not-acquired", Reason: "Acquire and validate this pinned edition first"}
			if !source.Rights.Permissions.Allows("fetch", "store", "index", "display") {
				result.State, result.Reason = "rights-unresolved", "Reference admission blocked by current source permissions. "+strings.Join(source.Blockers, "; ")
			}
			results = append(results, result)
			continue
		}
		for _, item := range items {
			result := referenceResult{Source: source.ID, Edition: item.Edition, State: item.State, Records: item.Records}
			if !cfg.JSON {
				fmt.Fprintf(out, "Checking %s · %s · %d records\n", source.ID, item.State, item.Records)
			}
			runCtx, cancel := context.WithTimeout(op, cfg.Timeout)
			run, err := s.ImportRun(runCtx, item.ID)
			result.Report = run.ReportSHA256
			if err == nil && item.State == "published" && (!source.Rights.Permissions.Allows("store", "index", "display") || mustSourceJSON(source) != mustSourceJSON(run.Specification)) {
				result.State = "published-unavailable"
				result.Reason = "Historical publication retained; current rights or source specification do not permit this edition"
			}
			if err == nil && item.State != "published" {
				_, err = store.ReferenceBasis(run, source)
				if err == nil {
					err = s.RevalidateImport(runCtx, run.ID, source, r.Hash)
				}
				if err == nil {
					result.State = "ready-local-reference"
				}
				if err == nil && publish {
					err = s.AdmitReference(runCtx, run.ID, source, r.Hash)
					if err == nil {
						err = s.PromoteImport(runCtx, run.ID, source, r.Hash)
					}
					if err == nil {
						result.State = "published-local-reference"
					}
				}
			}
			if err != nil {
				result.State, result.Reason = "blocked", err.Error()
				if !errors.Is(err, ingest.ErrPermission) {
					failed = true
				}
			}
			cancel()
			results = append(results, result)
		}
	}
	if publish {
		verifyCtx, cancel := context.WithTimeout(op, cfg.Timeout)
		defer cancel()
		if err := s.Verify(verifyCtx); err != nil {
			return 0, err
		}
	}
	if cfg.JSON {
		code := output(out, results)
		if failed {
			return 1, nil
		}
		return code, nil
	}
	fmt.Fprintln(out, "Library:", cfg.DataDir)
	for _, e := range results {
		fmt.Fprintf(out, "%s · %s · %d reading units\n  %s\n", e.Source, e.State, e.Records, strings.TrimSpace(e.Reason))
	}
	fmt.Fprintln(out, "Category: source-faithful digital reference. Scholarly authentication: not independently assessed. Existing human reviews remain distinct.")
	if failed {
		return 1, nil
	}
	return 0, nil
}

func mustSourceJSON(source catalog.Source) string {
	body, _ := json.Marshal(source)
	return string(body)
}
