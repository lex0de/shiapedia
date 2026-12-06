// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/store/hadith_verify.go

package store

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/lex0de/shiapedia/internal/hadith"
	"github.com/lex0de/shiapedia/internal/ingest"
	parser "github.com/lex0de/shiapedia/internal/ingest/hadith"
)

func (s *Store) verifyHadith(ctx context.Context) error {
	rows, err := s.db.QueryContext(ctx, `SELECT id FROM import_runs WHERE parser_version IN('hadith-jsonl-v1','thaqalayn-html-v1','thaqalayn-volume-v1','original-pdf-v1','thaqalayn-devotion-v1','dua-jsonl-v1','book-jsonl-v1','openiti-v1','openiti-v2','openiti-v3','openiti-v4','writing-jsonl-v1') AND state='published'`)
	if err != nil {
		return err
	}
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return errors.Join(err, rows.Close())
		}
		ids = append(ids, id)
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return err
	}
	for _, id := range ids {
		run, err := s.ImportRun(ctx, id)
		if err != nil {
			return err
		}
		if ingest.Hash([]byte(run.Report)) != run.ReportSHA256 {
			return ingest.ErrIntegrity
		}
		var report HadithReport
		if err := json.Unmarshal([]byte(run.Report), &report); err != nil {
			return err
		}
		if !report.Valid || report.RunID != id || report.ParserVersion != run.Specification.LocalParser() || report.ArtifactSHA256 != run.ArtifactSHA256 {
			return ingest.ErrIntegrity
		}
		a := ingest.Artifact{SHA256: run.ArtifactSHA256, Bytes: run.ArtifactBytes, Path: "artifacts/sha256/" + run.ArtifactSHA256}
		if err := ingest.VerifyArtifact(ctx, s.dir, a); err != nil {
			return err
		}
		var header, hash string
		recordQuery := query("hadith-published-records")
		if run.Specification.Book != nil {
			header = run.FrontMatter
			hash = report.FrontMatterSHA256
			recordQuery = `SELECT h.original_record,h.sha256,coalesce((SELECT json_group_array(original) FROM (SELECT p.original FROM passages p WHERE p.version_id=h.version_id ORDER BY p.ordinal)),'[]') FROM book_entries h WHERE release_id=? ORDER BY position`
		} else if run.Specification.Writing != nil {
			header = run.FrontMatter
			hash = report.FrontMatterSHA256
			recordQuery = `SELECT h.original_record,h.sha256,coalesce((SELECT json_group_array(original) FROM (SELECT p.original FROM passages p WHERE p.version_id=h.version_id ORDER BY p.ordinal)),'[]') FROM writing_entries h WHERE release_id=? ORDER BY position`
		} else if run.Specification.Dua != nil {
			header = run.FrontMatter
			hash = report.FrontMatterSHA256
			recordQuery = `SELECT h.original_record,h.sha256,coalesce((SELECT json_group_array(original) FROM (SELECT p.original FROM passages p WHERE p.version_id=h.version_id ORDER BY p.ordinal)),'[]') FROM dua_entries h WHERE release_id=? ORDER BY position`
		} else if err := s.db.QueryRowContext(ctx, `SELECT original_header,sha256 FROM hadith_release_details WHERE release_id=?`, run.ReleaseID).Scan(&header, &hash); err != nil {
			return err
		}
		if header != run.FrontMatter || ingest.Hash([]byte(header)) != hash {
			return ingest.ErrIntegrity
		}
		rows, err := s.db.QueryContext(ctx, recordQuery, run.ReleaseID)
		if err != nil {
			return err
		}
		digest := sha256.New()
		count := 0
		for rows.Next() {
			var body, hash, actual string
			if err := rows.Scan(&body, &hash, &actual); err != nil {
				return errors.Join(err, rows.Close())
			}
			var v hadith.Record
			if err := json.Unmarshal([]byte(body), &v); err != nil {
				return errors.Join(err, rows.Close())
			}
			if parser.Hash(v) != hash {
				return errors.Join(ingest.ErrIntegrity, rows.Close())
			}
			fmt.Fprintf(digest, "%s\x00%s\n", v.ID, hash)
			count++
			// Immutable passage bytes must match their artifact-bound ordered originals.
			var texts []string
			if err := json.Unmarshal([]byte(actual), &texts); err != nil {
				return errors.Join(err, rows.Close())
			}
			originals := make([]string, len(v.Passages))
			for i, c := range v.Passages {
				originals[i] = c.Text
			}
			if mustJSON(texts) != mustJSON(originals) {
				return errors.Join(ingest.ErrIntegrity, rows.Close())
			}
		}
		if err := errors.Join(rows.Err(), rows.Close()); err != nil {
			return err
		}
		counts := report.Hadith
		if run.Specification.Dua != nil {
			counts = report.Dua
		}
		var expectedHash string
		if run.Specification.Book != nil && report.Book != nil {
			expectedHash = report.Book.DatasetSHA256
		} else if run.Specification.Writing != nil && report.Writing != nil {
			expectedHash = report.Writing.DatasetSHA256
		} else if counts != nil {
			expectedHash = counts.DatasetSHA256
		}
		if count != report.Records || fmt.Sprintf("%x", digest.Sum(nil)) != expectedHash {
			return ingest.ErrIntegrity
		}
	}
	return nil
}
