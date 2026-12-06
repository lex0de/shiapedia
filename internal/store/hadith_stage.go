// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/store/hadith_stage.go

package store

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/lex0de/shiapedia/internal/catalog"
	"github.com/lex0de/shiapedia/internal/hadith"
	"github.com/lex0de/shiapedia/internal/ingest"
	bookparser "github.com/lex0de/shiapedia/internal/ingest/books"
	parser "github.com/lex0de/shiapedia/internal/ingest/hadith"
)

// HadithReport extends shared evidence without changing existing Quran report bytes.
type HadithReport struct {
	ingest.Report
	Book    *bookparser.Report `json:",omitempty"`
	Writing *bookparser.Report `json:",omitempty"`
	Dua     *parser.Report     `json:",omitempty"`
	Hadith  *parser.Report     `json:",omitempty"`
	Changes HadithChanges
}

// HadithChanges separates original record changes from attribution/mapping changes.
type HadithChanges struct{ Bodies, Notes, Narrators, Grades, Numbers, Mappings, Ordering int }

func (s *Store) stageHadith(ctx context.Context, registry string, source catalog.Source, a ingest.Artifact, dry bool) (ImportRun, error) {
	var run ImportRun
	if err := s.checkImportSource(ctx, source, registry); err != nil {
		return run, err
	}
	h := source.LocalEdition()
	if a.SHA256 != h.SHA256 || a.Bytes != h.Bytes {
		return run, ingest.ErrIntegrity
	}
	if err := ingest.VerifyArtifact(ctx, s.dir, a); err != nil {
		return run, err
	}
	spec, _ := json.Marshal(source)
	if !dry {
		var id string
		err := s.db.QueryRowContext(ctx, query("import-find-identity"), source.ID, a.SHA256, source.LocalParser(), string(spec)).Scan(&id)
		if err == nil {
			return s.ImportRun(ctx, id)
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return run, err
		}
	}
	id, err := ingest.NewID()
	if err != nil {
		return run, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return run, err
	}
	defer tx.Rollback()
	if h.Synthetic {
		b, _ := json.Marshal(source.Public())
		if _, err := tx.ExecContext(ctx, query("quran-synthetic-source"), source.ID, string(b)); err != nil {
			return run, err
		}
		p := source.Rights.Permissions
		if _, err := tx.ExecContext(ctx, query("grant-upsert"), source.ID, p["fetch"], p["store"], p["index"], p["display"], p["export"], p["redistribute"], "Synthetic "+source.Kind+" engineering fixture only"); err != nil {
			return run, err
		}
	}
	if _, err := tx.ExecContext(ctx, query("import-insert"), id, source.ID, h.EditionID, h.Version, a.SHA256, a.Bytes, source.LocalParser(), registry, string(spec), time.Now().UTC().Format(time.RFC3339), h.Synthetic); err != nil {
		return run, err
	}
	report := HadithReport{Report: ingest.Report{RunID: id, SourceID: source.ID, EditionID: h.EditionID, Version: h.Version, ArtifactSHA256: a.SHA256, ArtifactBytes: a.Bytes, ParserVersion: source.LocalParser(), RegistrySHA256: registry}}
	f, err := ingest.OpenArtifact(s.dir, a)
	if err != nil {
		return run, err
	}
	var front string
	actual, validationErr := validateStructured(ctx, f, source, &report, func(header hadith.Header) error { front = mustJSON(header); return nil }, func(v hadith.Record) error {
		_, err := tx.ExecContext(ctx, query("hadith-stage-insert"), id, v.ID, v.Position, mustJSON(v), parser.Hash(v))
		return err
	})
	if err := f.Close(); err != nil {
		return run, err
	}
	report.Records = actual.Records
	report.DatasetSHA256 = actual.DatasetSHA256
	report.FrontMatterSHA256 = ingest.Hash([]byte(front))
	report.Valid = validationErr == nil
	report.Warnings = []string{"Structural inventory checks do not certify religious accuracy or hadith authenticity. Explicit exact-report review and publication authorization are required.", "Diff key lists are bounded to the first 100 keys; counts cover the entire artifact."}
	if source.Book != nil || source.Writing != nil {
		report.Warnings = []string{"Structural checks apply to this digital artifact. Review exact wording, omissions, citations and rights against identified source evidence before publication."}
	}
	if source.Dua != nil {
		report.Warnings = []string{"Review original text, edition correspondences, references and instructions against the identified edition."}
	}
	if source.LocalParser() == "thaqalayn-html-v1" || source.LocalParser() == "thaqalayn-volume-v1" {
		report.Warnings = []string{"Source-faithful reproduction does not authenticate narrations or independently verify attributed gradings. Exact technical-reference admission and publication authorization remain separate from human scholarly review.", source.LocalEdition().Conventions}
	}
	if source.Book != nil && source.Book.Document != nil {
		report.Warnings = []string{"Unchanged original publication; searchable records contain factual navigation metadata, not extracted religious quotations. Only an individually investigated exact PDF is eligible for technical reference admission; signature checks are not generic PDF safety validation.", "Viewing delivers original bytes and therefore requires current source, edition and component export permission. The publisher licence and third-party-material caveat remain applicable."}
	}
	state := "awaiting-review"
	if dry {
		state = "dry-run"
	}
	if validationErr != nil {
		state = "validation-failed"
		report.Error = validationErr.Error()
	} else if source.Book != nil || source.Writing != nil {
		if err := compareBook(ctx, tx, id, source, &report); err != nil {
			return run, err
		}
	} else if source.Dua != nil {
		if err := compareDua(ctx, tx, id, source, &report); err != nil {
			return run, err
		}
	} else if err := compareHadith(ctx, tx, id, source, &report); err != nil {
		return run, err
	}
	b, err := json.MarshalIndent(report, "", "\t")
	if err != nil {
		return run, err
	}
	b = append(b, '\n')
	if _, err := tx.ExecContext(ctx, query("import-finish"), state, string(b), ingest.Hash(b), front, id); err != nil {
		return run, err
	}
	if err := tx.Commit(); err != nil {
		return run, err
	}
	run, err = s.ImportRun(ctx, id)
	if err != nil {
		return run, err
	}
	if validationErr != nil {
		return run, fmt.Errorf("%w: %v", ingest.ErrIntegrity, validationErr)
	}
	return run, nil
}

func compareHadith(ctx context.Context, tx *sql.Tx, id string, source catalog.Source, report *HadithReport) error {
	var previous string
	err := tx.QueryRowContext(ctx, query("import-active-specification"), source.LocalEdition().EditionID).Scan(&previous)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	current, _ := json.Marshal(source)
	report.Diff.MetadataChanged = previous != "" && previous != string(current)
	rows, err := tx.QueryContext(ctx, `SELECT s.upstream_id,s.original,coalesce(h.original_record,'') FROM staged_hadith s LEFT JOIN editions e ON e.id=? LEFT JOIN hadith_entries h ON h.release_id=e.active_release_id AND h.upstream_id=s.upstream_id WHERE s.run_id=? ORDER BY s.position`, source.LocalEdition().EditionID, id)
	if err != nil {
		return err
	}
	add := func(keys *[]string, key string) {
		if len(*keys) < 100 {
			*keys = append(*keys, key)
		}
	}
	for rows.Next() {
		var key, body, old string
		if err := rows.Scan(&key, &body, &old); err != nil {
			return errors.Join(err, rows.Close())
		}
		if old == "" {
			report.Diff.Added++
			add(&report.Diff.AddedKeys, key)
			continue
		}
		if old != body {
			var a, b hadith.Record
			if err := json.Unmarshal([]byte(old), &a); err != nil {
				return errors.Join(err, rows.Close())
			}
			if err := json.Unmarshal([]byte(body), &b); err != nil {
				return errors.Join(err, rows.Close())
			}
			components := func(v hadith.Record, role string) []hadith.Component {
				var p []hadith.Component
				for _, c := range v.Passages {
					if c.Role == role || role == "body" && (c.Role == "continuous" || c.Role == "isnad" || c.Role == "matn") {
						p = append(p, c)
					}
				}
				return p
			}
			if parser.Hash(components(a, "body")) != parser.Hash(components(b, "body")) {
				report.Changes.Bodies++
				report.Diff.ChangedText++
				add(&report.Diff.ChangedTextKeys, key)
			}
			if parser.Hash(components(a, "note")) != parser.Hash(components(b, "note")) {
				report.Changes.Notes++
				report.Diff.ChangedNotes++
				add(&report.Diff.ChangedNoteKeys, key)
			}
			if parser.Hash(components(a, "grade")) != parser.Hash(components(b, "grade")) {
				report.Changes.Grades++
			}
			if parser.Hash(components(a, "narrator")) != parser.Hash(components(b, "narrator")) {
				report.Changes.Narrators++
			}
			if parser.Hash(a.Numbers) != parser.Hash(b.Numbers) {
				report.Changes.Numbers++
			}
			if parser.Hash(a.Relations) != parser.Hash(b.Relations) {
				report.Changes.Mappings++
			}
			if a.Position != b.Position || a.Book != b.Book || a.Chapter != b.Chapter {
				report.Changes.Ordering++
			}
		}
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return err
	}
	return tx.QueryRowContext(ctx, `SELECT count(*) FROM hadith_entries h JOIN editions e ON e.active_release_id=h.release_id WHERE e.id=? AND NOT EXISTS(SELECT 1 FROM staged_hadith s WHERE s.run_id=? AND s.upstream_id=h.upstream_id)`, source.LocalEdition().EditionID, id).Scan(&report.Diff.Removed)
}

func (s *Store) validateHadithEvidence(ctx context.Context, run ImportRun, current catalog.Source) error {
	h := current.LocalEdition()
	a, b := mustJSON(run.Specification), mustJSON(current)
	if a != b || run.SourceID != current.ID || run.Synthetic != h.Synthetic || run.EditionID != h.EditionID || run.Version != h.Version || run.ArtifactSHA256 != h.SHA256 || run.ArtifactBytes != h.Bytes || run.ParserVersion != current.LocalParser() || ingest.Hash([]byte(run.Report)) != run.ReportSHA256 {
		return ingest.ErrIntegrity
	}
	var expected HadithReport
	if err := json.Unmarshal([]byte(run.Report), &expected); err != nil {
		return err
	}
	if !expected.Valid || expected.RunID != run.ID || expected.SourceID != run.SourceID || expected.EditionID != run.EditionID || expected.ArtifactSHA256 != run.ArtifactSHA256 || expected.RegistrySHA256 != run.RegistrySHA256 || expected.ParserVersion != run.ParserVersion {
		return ingest.ErrIntegrity
	}
	artifact := ingest.Artifact{SHA256: run.ArtifactSHA256, Bytes: run.ArtifactBytes, Path: "artifacts/sha256/" + run.ArtifactSHA256}
	if err := ingest.VerifyArtifact(ctx, s.dir, artifact); err != nil {
		return err
	}
	f, err := ingest.OpenArtifact(s.dir, artifact)
	if err != nil {
		return err
	}
	var checked HadithReport
	actual, parseErr := validateStructured(ctx, f, current, &checked, func(header hadith.Header) error {
		if mustJSON(header) != run.FrontMatter {
			return ingest.ErrIntegrity
		}
		return nil
	}, func(hadith.Record) error { return nil })
	if err := errors.Join(parseErr, f.Close()); err != nil {
		return fmt.Errorf("%w: %v", ingest.ErrIntegrity, err)
	}
	counts := expected.Hadith
	if current.Dua != nil {
		counts = expected.Dua
	}
	if current.Book != nil {
		if expected.Book == nil || checked.Book == nil || mustJSON(expected.Book) != mustJSON(checked.Book) {
			return ingest.ErrIntegrity
		}
	} else if current.Writing != nil {
		if expected.Writing == nil || checked.Writing == nil || mustJSON(expected.Writing) != mustJSON(checked.Writing) {
			return ingest.ErrIntegrity
		}
	} else if counts == nil || actual != *counts {
		return ingest.ErrIntegrity
	}
	if expected.DatasetSHA256 != actual.DatasetSHA256 || expected.FrontMatterSHA256 != ingest.Hash([]byte(run.FrontMatter)) {
		return ingest.ErrIntegrity
	}
	rows, err := s.db.QueryContext(ctx, query("hadith-stage-read"), run.ID)
	if err != nil {
		return err
	}
	digest := sha256.New()
	count := 0
	for rows.Next() {
		v, hash, err := scanHadith(rows)
		if err != nil {
			return errors.Join(err, rows.Close())
		}
		fmt.Fprintf(digest, "%s\x00%s\n", v.ID, hash)
		count++
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return err
	}
	if count != actual.Records || fmt.Sprintf("%x", digest.Sum(nil)) != actual.DatasetSHA256 {
		return ingest.ErrIntegrity
	}
	return nil
}
func mustJSON(v any) string { b, _ := json.Marshal(v); return string(b) }
func scanHadith(row scanner) (hadith.Record, string, error) {
	var body, hash string
	var v hadith.Record
	if err := row.Scan(&body, &hash); err != nil {
		return v, hash, err
	}
	if err := json.Unmarshal([]byte(body), &v); err != nil {
		return v, hash, err
	}
	if parser.Hash(v) != hash {
		return v, hash, ingest.ErrIntegrity
	}
	return v, hash, nil
}

func validateStructured(ctx context.Context, f io.Reader, source catalog.Source, report *HadithReport, header func(hadith.Header) error, record func(hadith.Record) error) (parser.Report, error) {
	if source.Book != nil || source.Writing != nil {
		b, err := bookparser.Validate(ctx, f, source, header, record)
		if source.Writing != nil {
			report.Writing = &b
		} else {
			report.Book = &b
		}
		return parser.Report{Records: b.Records, DatasetSHA256: b.DatasetSHA256}, err
	}
	var result parser.Report
	var err error
	if source.Hadith != nil && source.Hadith.Format == "thaqalayn-volume-zip" {
		result, err = parser.Volume(ctx, f, source, header, record)
	} else if source.Hadith != nil && source.Hadith.Format == "thaqalayn-chapter-html" {
		result, err = parser.Chapter(ctx, f, source, header, record)
	} else {
		result, err = parser.Validate(ctx, f, source.LocalEdition(), source.ID, header, record)
	}
	if source.Dua != nil {
		report.Dua = &result
	} else {
		report.Hadith = &result
	}
	return result, err
}
