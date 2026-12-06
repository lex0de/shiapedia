// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/store/search_rank.go

package store

import (
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/lex0de/shiapedia/internal/catalog"
	"github.com/lex0de/shiapedia/internal/ingest"
	"github.com/lex0de/shiapedia/internal/search"
)

type searchCursor struct {
	Generation int64
	Key        string
	Offset     int
}

const searchPageSize = 20
const maxSearchOffset = 2000

func (s *Store) rankedSearch(ctx context.Context, q search.Query, cursor string) (catalog.Page, error) {
	var result catalog.Page
	if err := q.Filters.Validate(); err != nil {
		return result, err
	}
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: !s.write})
	if err != nil {
		return result, err
	}
	defer tx.Rollback()
	var freshness string
	if err := tx.QueryRowContext(ctx, `SELECT generation,coalesce((SELECT group_concat(source_id||':'||version||':'||valid_until||':'||(valid_until>strftime('%Y-%m-%dT%H:%M:%SZ','now'))) FROM (SELECT * FROM source_checks ORDER BY source_id)),'') FROM library_state WHERE id=1`).Scan(&result.Generation, &freshness); err != nil {
		return result, err
	}
	expected := searchCursor{Generation: result.Generation, Key: ingest.Hash([]byte("rank-v2\x00" + search.DictionaryVersion + "\x00" + mustJSON(q) + "\x00" + freshness))}
	p := expected
	if cursor != "" {
		b, err := base64.RawURLEncoding.DecodeString(cursor)
		if len(cursor) > 512 || err != nil || json.Unmarshal(b, &p) != nil || p.Generation != expected.Generation || p.Key != expected.Key || p.Offset < searchPageSize || p.Offset > maxSearchOffset || p.Offset%searchPageSize != 0 {
			return result, ErrCursor
		}
	}
	ids, err := s.rankedIDs(ctx, tx, q, expected.Key, result.Generation)
	if err != nil {
		return result, err
	}
	more := len(ids) > p.Offset+searchPageSize
	start := min(p.Offset, len(ids))
	end := min(start+searchPageSize, len(ids))
	rows, err := tx.QueryContext(ctx, query("search-details"), sql.Named("ranked", rankedJSON(ids[start:end])))
	if err != nil {
		return result, err
	}
	for rows.Next() {
		var field, grades, kind, revision, work, collection, institutions, topics, authors, notice, grading string
		var tier int
		var canExport bool
		d, err := scanDocumentExtra(rows, &field, &grades, &kind, &revision, &canExport, &tier, &work, &collection, &institutions, &topics, &authors, &notice, &grading)
		if err != nil {
			return result, errors.Join(err, rows.Close())
		}
		d.Field, d.GradeSummary, d.Kind, d.UpstreamVersion, d.CanExport, d.MatchTier = field, grades, kind, revision, canExport, tier
		d.WorkID, d.CollectionID, d.Institutions, d.Classifications, d.AuthorIDs = work, collection, institutions, topics, authors
		d.Notice, d.GradingFacets = notice, grading
		d.MatchType = search.TierLabel(tier) + " · " + field
		if field == "note" && kind == "quran" {
			d.MatchType = search.TierLabel(tier) + " · Explanatory note"
		}
		if !q.Strict {
			switch kind {
			case "quran", "synthetic":
				d.MatchType = "Verse/text"
				if field == "note" {
					d.MatchType = "Explanatory note"
				}
			case "article", "fatwa":
				d.MatchType = "Writing " + field + " (" + q.Mode + ")"
			case "book":
				d.MatchType = "Book " + field + " (" + q.Mode + ")"
			case "hadith":
				d.MatchType = "Hadith " + field + " (" + q.Mode + ")"
			case "dua":
				d.MatchType = "Dua " + field + " (" + q.Mode + ")"
			}
		}
		result.Documents = append(result.Documents, d)
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return result, err
	}
	result.LimitReached = more && p.Offset >= maxSearchOffset
	if more {
		if p.Offset < maxSearchOffset {
			p.Offset += searchPageSize
			result.Next = base64.RawURLEncoding.EncodeToString([]byte(mustJSON(p)))
		}
	}
	return result, tx.Commit()
}

func rankStatement(q search.Query, offset int) (string, []any) {
	corpora := q.Corpora
	if len(corpora) == 0 {
		corpora = []string{}
		if q.Corpus != "" {
			corpora = append(corpora, q.Corpus)
		}
	}
	n := sql.Named
	args := []any{
		n("limit", maxSearchOffset+searchPageSize+1), n("terms", q.Expression), n("literal", q.Original), n("mode", q.Mode), n("match", q.Tier), n("legacy", !q.Strict), n("edition", q.Edition), n("corpora", mustJSON(corpora)), n("offset", offset),
		n("language", q.Language), n("collection", q.Collection), n("book", q.Book), n("chapter", q.Chapter), n("context", q.Context),
		n("narrator", q.Narrator), n("scholar", q.Scholar), n("grade", q.Grade), n("author", q.Author), n("work", q.Work),
		n("subject", q.Subject), n("volume", q.Volume), n("section", q.Section), n("source", q.Source), n("institution", q.Institution),
		n("resource", q.Resource), n("field", q.Field), n("comparative", q.Comparative),
	}
	hits := query("search-hit-exact")
	if q.Mode == "topic" {
		hits = query("search-hit-topic")
	} else if q.Mode != "exact" {
		hits = query("search-hit-normalized")
		args = append(args, n("phrase", q.Phrase), n("aliases", q.Expansion), n("single", len(strings.Fields(q.Original)) == 1))
	}
	return fmt.Sprintf("WITH hits AS MATERIALIZED (%s) %s", strings.TrimSuffix(strings.TrimSpace(hits), ";"), query("search-rank")), args
}
