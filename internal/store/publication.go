// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/store/publication.go

package store

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/lex0de/shiapedia/internal/catalog"
	"github.com/lex0de/shiapedia/internal/ingest"
)

// OriginalPublication opens only a published, currently permitted exact source
// artifact. PDF viewing delivers reusable bytes, so export permission is required
// even when the browser presents an inline viewer rather than a download button.
func (s *Store) OriginalPublication(ctx context.Context, work, edition, version string) (*os.File, *catalog.OriginalPublication, error) {
	var raw, hash string
	var size int64
	err := s.db.QueryRowContext(ctx, `SELECT ir.specification,ir.artifact_hash,ir.artifact_bytes
	FROM permitted_versions v JOIN import_runs ir ON ir.release_id=v.release_id
	WHERE v.work_id=? AND v.edition_id=? AND v.id=? AND v.can_export=1 AND ir.state='published'
	AND ir.parser_version='original-pdf-v1' AND NOT EXISTS(SELECT 1 FROM passages p JOIN book_components c ON c.passage_id=p.id WHERE p.version_id=v.id AND c.export<>'allow') LIMIT 1`, work, edition, version).Scan(&raw, &hash, &size)
	if err != nil {
		return nil, nil, err
	}
	var source catalog.Source
	if err := json.Unmarshal([]byte(raw), &source); err != nil {
		return nil, nil, err
	}
	if source.Book == nil || source.Book.Document == nil || source.Book.Document.Validate() != nil {
		return nil, nil, sql.ErrNoRows
	}
	f, err := ingest.OpenArtifact(s.dir, ingest.Artifact{SHA256: hash, Bytes: size, Path: "artifacts/sha256/" + hash})
	if err != nil {
		return nil, nil, err
	}
	info, statErr := f.Stat()
	if statErr != nil || !privateSingleLink(info) {
		return nil, nil, errors.Join(fmt.Errorf("original publication must be a private single-link file"), statErr, f.Close())
	}
	h := sha256.New()
	n, err := io.Copy(h, io.LimitReader(&publicationReader{ctx, f}, size+1))
	if err != nil || n != size || fmt.Sprintf("%x", h.Sum(nil)) != hash {
		return nil, nil, errors.Join(ingest.ErrIntegrity, err, f.Close())
	}
	if _, err = f.Seek(0, io.SeekStart); err != nil {
		return nil, nil, errors.Join(err, f.Close())
	}
	return f, source.Book.Document, nil
}

type publicationReader struct {
	ctx context.Context
	r   io.Reader
}

func (r *publicationReader) Read(b []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.r.Read(b)
}
