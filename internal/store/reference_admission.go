// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/store/reference_admission.go

package store

import (
	"context"
	"database/sql"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/lex0de/shiapedia/internal/catalog"
	"github.com/lex0de/shiapedia/internal/ingest"
)

//go:embed catalogue/reference-evidence.json
var referenceEvidence []byte

// ReferenceEvidence pins an individually investigated digital edition, not its religious authenticity.
type ReferenceEvidence struct {
	SpecificationSHA256                                  string
	Source, Artifact, Parser, Dataset, Inventory, Header string
	MetadataSHA256, Metadata, MetadataURL, Limitations   string
	Records                                              int
}

// ReferenceBasis checks edition-specific evidence. It never grants rights or creates a human review.
func ReferenceBasis(run ImportRun, source catalog.Source) (ReferenceEvidence, error) {
	var out ReferenceEvidence
	if run.Synthetic || !source.EditoriallyEligible() || source.Tradition != "imami" || (source.Book == nil && source.Quran == nil && source.Hadith == nil) ||
		!source.Rights.Permissions.Allows("fetch", "store", "index", "display") || !source.CanStage() ||
		run.SourceID != source.ID || mustJSON(run.Specification) != mustJSON(source) || ingest.Hash([]byte(run.Report)) != run.ReportSHA256 {
		return out, fmt.Errorf("%w: exact Twelver edition, rights and source-fidelity evidence required", ingest.ErrPermission)
	}
	var entries []ReferenceEvidence
	if err := json.Unmarshal(referenceEvidence, &entries); err != nil {
		return out, err
	}
	var report HadithReport
	if err := json.Unmarshal([]byte(run.Report), &report); err != nil {
		return out, err
	}
	for _, e := range entries {
		if e.Source != source.ID {
			continue
		}
		if ingest.Hash([]byte(mustJSON(source))) != e.SpecificationSHA256 || !report.Valid || (source.Book != nil && (report.Book == nil || report.Book.InventorySHA256 != e.Inventory)) || source.Hadith != nil && (report.Hadith == nil || report.Hadith.InventorySHA256 != e.Inventory) || report.Records != e.Records || run.ArtifactSHA256 != e.Artifact || run.ParserVersion != e.Parser ||
			report.DatasetSHA256 != e.Dataset || report.FrontMatterSHA256 != e.Header ||
			ingest.Hash([]byte(e.Metadata)) != e.MetadataSHA256 || e.Limitations == "" {
			return out, fmt.Errorf("%w: edition differs from the pinned source-fidelity evidence", ingest.ErrIntegrity)
		}
		return e, nil
	}
	return out, fmt.Errorf("%w: no investigated fidelity evidence for this exact edition; qualified review remains available", ingest.ErrPermission)
}

// AdmitReference records actual automated checks under the owner's S2 policy authorization.
// Original reports and any existing human approvals remain unchanged.
func (s *Store) AdmitReference(ctx context.Context, id string, source catalog.Source, registry string) error {
	run, err := s.ImportRun(ctx, id)
	if err != nil {
		return err
	}
	if run.State == "published" {
		return s.validateRun(ctx, run, source, registry)
	}
	if run.State != "awaiting-review" && run.State != "approved" {
		return ingest.ErrPermission
	}
	evidence, err := ReferenceBasis(run, source)
	if err != nil {
		return err
	}
	// Reparse every retained byte and compare ordered persisted originals and inventories.
	if err := s.validateRun(ctx, run, source, registry); err != nil {
		return err
	}
	body := mustJSON(evidence)
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var unchanged bool
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM import_runs WHERE id=? AND report_hash=? AND state IN('awaiting-review','approved'))`, id, run.ReportSHA256).Scan(&unchanged); err != nil {
		return err
	}
	if !unchanged {
		return ingest.ErrIntegrity
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO reference_validations VALUES(?,?,?,?,?,?, 'not-independently-assessed') ON CONFLICT DO NOTHING`, id, catalog.EditorialPolicy, run.ReportSHA256, body, ingest.Hash([]byte(body)), time.Now().UTC().Format(time.RFC3339Nano)); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, query("import-approve"), id); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) importApproval(ctx context.Context, run ImportRun, source catalog.Source) (int64, error) {
	var review int64
	err := s.db.QueryRowContext(ctx, query("import-approved"), run.ID, run.ReportSHA256, run.Synthetic).Scan(&review)
	if err == nil {
		return review, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return 0, err
	}
	evidence, err := ReferenceBasis(run, source)
	if err != nil {
		return 0, err
	}
	body := mustJSON(evidence)
	var valid bool
	err = s.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM reference_validations WHERE run_id=? AND report_hash=? AND policy_id=? AND evidence=? AND evidence_hash=? AND assessment='not-independently-assessed')`, run.ID, run.ReportSHA256, catalog.EditorialPolicy, body, ingest.Hash([]byte(body))).Scan(&valid)
	if err != nil {
		return 0, err
	}
	if !valid {
		return 0, fmt.Errorf("%w: exact technical validation and owner-policy admission not recorded", ingest.ErrPermission)
	}
	return 0, nil
}

func insertAdmission(ctx context.Context, tx *sql.Tx, release string, run ImportRun, review int64) error {
	if review != 0 {
		_, err := tx.ExecContext(ctx, query("admission-insert"), release, run.ID, review, run.Synthetic)
		return err
	}
	_, err := tx.ExecContext(ctx, `INSERT INTO reference_publications VALUES(?,?)`, release, run.ID)
	return err
}

// ReferenceLabel discloses known limits without asserting a human authentication.
func ReferenceLabel(source catalog.Source) string {
	var entries []ReferenceEvidence
	if json.Unmarshal(referenceEvidence, &entries) != nil {
		return ""
	}
	for _, e := range entries {
		hash, _, _ := source.ArtifactPins()
		if e.Source == source.ID && e.Artifact == hash {
			if source.Book != nil && source.Book.Document != nil {
				return "Unchanged original electronic reference. Exact artifact checksum and navigation validated. No structured quotation extraction. Scholarly authentication: not independently assessed. " + e.Limitations
			}
			return "Source-faithful digital reference. Text reproduction: structurally validated. Scholarly authentication: not independently assessed. " + e.Limitations
		}
	}
	return ""
}
