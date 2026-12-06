// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/store/hadith_read.go

package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"

	"github.com/lex0de/shiapedia/internal/catalog"
	"github.com/lex0de/shiapedia/internal/hadith"
)

// HadithEdition reports actual readable records for one independent edition.
type HadithEdition struct {
	Collection, ID, Title, Language, Release, Version, Source, Coverage, Notice string
	Count                                                                       int
}

// HadithLink is a permission-filtered exact document version.
type HadithLink struct {
	ID, Version, Title, Locator string
	Position                    int
}

// HadithRelated never implies correspondence without its explicit relationship.
type HadithRelated struct {
	ID, Version, Title, Kind, Evidence string
	Verified                           bool
}

// HadithComponent keeps each independent export decision alongside its source.
type HadithComponent struct {
	hadith.Component
	CanExport bool
}

// HadithReader contains public fields only, not private staged JSON or evidence paths.
type HadithReader struct {
	Speaker                                        *hadith.Speaker
	Document                                       catalog.Document
	Collection, Release, UpstreamID, Book, Chapter string
	Position                                       int
	Numbers                                        []hadith.Number
	Components                                     []HadithComponent
	Relations                                      []HadithRelated
	Adjacent                                       []HadithLink
	Sections                                       []hadith.Section
	Notice                                         string
}

// HadithReferenceChoice makes edition/numbering ambiguity explicit.
type HadithReferenceChoice struct{ ID, Version, Edition, Title, Scheme, Number string }

// HadithEditions returns counts independently, without summing incompatible editions.
func (s *Store) HadithEditions(ctx context.Context) ([]HadithEdition, error) {
	return s.localEditions(ctx, "hadith-editions")
}
func (s *Store) localEditions(ctx context.Context, name string) ([]HadithEdition, error) {
	rows, err := s.db.QueryContext(ctx, query(name))
	if err != nil {
		return nil, err
	}
	var result []HadithEdition
	for rows.Next() {
		var e HadithEdition
		if err := rows.Scan(&e.Collection, &e.ID, &e.Title, &e.Language, &e.Release, &e.Version, &e.Source, &e.Coverage, &e.Notice, &e.Count); err != nil {
			return nil, errors.Join(err, rows.Close())
		}
		result = append(result, e)
	}
	return result, errors.Join(rows.Err(), rows.Close())
}

// HadithSections returns at most the validated 5,000 source-ordered sections.
func (s *Store) HadithSections(ctx context.Context, release string) ([]hadith.Section, error) {
	rows, err := s.db.QueryContext(ctx, query("hadith-sections"), release)
	if err != nil {
		return nil, err
	}
	var result []hadith.Section
	for rows.Next() {
		var v hadith.Section
		if err := rows.Scan(&v.ID, &v.Parent, &v.Kind, &v.Number, &v.Arabic, &v.English, &v.Position); err != nil {
			return nil, errors.Join(err, rows.Close())
		}
		result = append(result, v)
	}
	return result, errors.Join(rows.Err(), rows.Close())
}

// HadithBrowse uses bounded source-order pagination and explicit section ownership.
func (s *Store) HadithBrowse(ctx context.Context, collection, edition, book, chapter string, after int) ([]HadithLink, int, error) {
	if after < 0 || after > 100000 || !catalog.ValidID(collection) || !catalog.ValidID(edition) || (book != "" && !catalog.ValidID(book)) || (chapter != "" && !catalog.ValidID(chapter)) {
		return nil, 0, fmt.Errorf("invalid hadith browse filters")
	}
	name, args := hadithBrowseQuery(collection, edition, book, chapter, after)
	rows, err := s.db.QueryContext(ctx, query(name), args...)
	if err != nil {
		return nil, 0, err
	}
	var result []HadithLink
	for rows.Next() {
		var v HadithLink
		if err := rows.Scan(&v.ID, &v.Version, &v.Title, &v.Locator, &v.Position); err != nil {
			return nil, 0, errors.Join(err, rows.Close())
		}
		result = append(result, v)
	}
	next := 0
	if len(result) > 50 {
		result = result[:50]
		next = result[49].Position
	}
	return result, next, errors.Join(rows.Err(), rows.Close())
}

func hadithBrowseQuery(collection, edition, book, chapter string, after int) (string, []any) {
	if chapter != "" {
		return "hadith-browse-chapter", []any{edition, collection, book, chapter, after}
	}
	if book != "" {
		return "hadith-browse-book", []any{edition, collection, book, after}
	}
	return "hadith-browse", []any{edition, collection, after}
}

// HadithReference resolves every currently permitted numbering context, never a guessed default.
func (s *Store) HadithReference(ctx context.Context, r hadith.Reference) ([]HadithReferenceChoice, error) {
	if !hadith.ValidNumber(r.Number) || (r.Edition != "" && !catalog.ValidID(r.Edition)) || (r.Scheme != "" && !catalog.ValidID(r.Scheme)) {
		return nil, fmt.Errorf("invalid hadith reference")
	}
	rows, err := s.db.QueryContext(ctx, query("hadith-reference"), r.Collection, r.Number, r.Scheme, r.Scheme, r.Edition, r.Edition)
	if err != nil {
		return nil, err
	}
	var result []HadithReferenceChoice
	for rows.Next() {
		var v HadithReferenceChoice
		if err := rows.Scan(&v.ID, &v.Version, &v.Edition, &v.Title, &v.Scheme, &v.Number); err != nil {
			return nil, errors.Join(err, rows.Close())
		}
		result = append(result, v)
	}
	return result, errors.Join(rows.Err(), rows.Close())
}

// Hadith reads historical versions through current rights, including every component.
func (s *Store) Hadith(ctx context.Context, id, version string) (HadithReader, error) {
	var result HadithReader
	d, err := s.Document(ctx, id, version)
	if err != nil {
		return result, err
	}
	result.Document = d
	var recordJSON string
	if err := s.db.QueryRowContext(ctx, `SELECT original_record FROM hadith_entries WHERE version_id=?`, d.Version).Scan(&recordJSON); err != nil {
		return result, err
	}
	var original hadith.Record
	if err := json.Unmarshal([]byte(recordJSON), &original); err != nil {
		return result, err
	}
	result.Speaker = original.Speaker
	if err := s.db.QueryRowContext(ctx, query("hadith-entry-key"), d.Version).Scan(&result.Collection, &result.Release, &result.UpstreamID, &result.Book, &result.Chapter, &result.Position); err != nil {
		return result, err
	}
	rows, err := s.db.QueryContext(ctx, query("hadith-numbers"), d.Version)
	if err != nil {
		return result, err
	}
	for rows.Next() {
		var n hadith.Number
		if err := rows.Scan(&n.Scheme, &n.Value); err != nil {
			return result, errors.Join(err, rows.Close())
		}
		result.Numbers = append(result.Numbers, n)
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return result, err
	}
	rows, err = s.db.QueryContext(ctx, query("hadith-components"), d.Version)
	if err != nil {
		return result, err
	}
	for rows.Next() {
		var c HadithComponent
		if err := rows.Scan(&c.Text, &c.Language, &c.Role, &c.SourceID, &c.CanExport, &c.Scholar, &c.Work, &c.Reference, &c.Revision, &c.Qualification, &c.Verification, &c.GradingEdition); err != nil {
			return result, errors.Join(err, rows.Close())
		}
		result.Components = append(result.Components, c)
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return result, err
	}
	rows, err = s.db.QueryContext(ctx, query("hadith-related"), d.Version, d.Version)
	if err != nil {
		return result, err
	}
	for rows.Next() {
		var rel HadithRelated
		if err := rows.Scan(&rel.ID, &rel.Version, &rel.Title, &rel.Kind, &rel.Evidence, &rel.Verified); err != nil {
			return result, errors.Join(err, rows.Close())
		}
		result.Relations = append(result.Relations, rel)
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return result, err
	}
	rows, err = s.db.QueryContext(ctx, query("hadith-adjacent"), result.Release, result.Position-1, result.Position+1)
	if err != nil {
		return result, err
	}
	for rows.Next() {
		var n HadithLink
		if err := rows.Scan(&n.ID, &n.Version, &n.Position); err != nil {
			return result, errors.Join(err, rows.Close())
		}
		if n.Position < result.Position {
			n.Title = "Previous report"
		} else {
			n.Title = "Next report"
		}
		result.Adjacent = append(result.Adjacent, n)
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return result, err
	}
	result.Sections, err = s.HadithSections(ctx, result.Release)
	if err != nil {
		return result, err
	}
	err = s.db.QueryRowContext(ctx, `SELECT notice FROM hadith_release_details WHERE release_id=?`, result.Release).Scan(&result.Notice)
	if len(result.Components) == 0 {
		return result, sql.ErrNoRows
	}
	return result, err
}

// HadithCollections includes canonical priorities and individually imported extensions.
func (s *Store) HadithCollections(ctx context.Context) ([]hadith.Collection, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id,arabic,title,compiler FROM hadith_collections ORDER BY CASE id WHEN 'bukhari' THEN 1 WHEN 'muslim' THEN 2 WHEN 'abudawud' THEN 3 WHEN 'tirmidhi' THEN 4 WHEN 'nasai' THEN 5 WHEN 'ibnmajah' THEN 6 ELSE 7 END,id`)
	if err != nil {
		return nil, err
	}
	var result []hadith.Collection
	for rows.Next() {
		var c hadith.Collection
		if err := rows.Scan(&c.ID, &c.Arabic, &c.Title, &c.Compiler); err != nil {
			return nil, errors.Join(err, rows.Close())
		}
		result = append(result, c)
	}
	return result, errors.Join(rows.Err(), rows.Close())
}

// HadithVolumeEditions recognizes a volume only in explicitly named hierarchical
// source schemes. Generic report identifiers never establish volume membership.
func (s *Store) HadithVolumeEditions(ctx context.Context, collection, volume string) ([]HadithEdition, error) {
	n, err := strconv.Atoi(volume)
	if !catalog.ValidID(collection) || err != nil || n < 1 || n > 999 || strconv.Itoa(n) != volume {
		return nil, fmt.Errorf("invalid source volume")
	}
	rows, err := s.db.QueryContext(ctx, `SELECT DISTINCT v.edition_id FROM readable_versions v JOIN hadith_entries h ON h.version_id=v.id JOIN hadith_numbers n ON n.version_id=v.id WHERE h.collection_id=? AND n.scheme IN('thaqalayn-volume-section-report','thaqalayn-volume-section-chapter-report') AND n.original LIKE ? ORDER BY v.edition_id LIMIT 40`, collection, volume+"/%")
	if err != nil {
		return nil, err
	}
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, errors.Join(err, rows.Close())
		}
		ids = append(ids, id)
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return nil, err
	}
	all, err := s.HadithEditions(ctx)
	if err != nil {
		return nil, err
	}
	var out []HadithEdition
	for _, e := range all {
		for _, id := range ids {
			if e.ID == id {
				out = append(out, e)
				break
			}
		}
	}
	return out, nil
}
