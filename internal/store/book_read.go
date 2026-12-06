// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/store/book_read.go

package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/lex0de/shiapedia/internal/catalog"
)

// Book describes a work independently of any edition's availability.
type Book struct {
	Imami                                        bool
	ID, Title, Arabic, Subject, Evidence, Author string
	Local                                        bool
}

// BookEdition identifies a currently admitted edition of a work.
type BookEdition struct {
	ID, Title, Language, SourceID, Revision string
	ReferenceLabel                          string
	Volumes, Records                        int
	Source                                  catalog.Source
}

// BookSection retains the original heading and the source hierarchy.
type BookSection struct {
	ID, Parent, Title string
	Depth             int
}

// BookPart carries permitted original wording and any separately reviewed link.
type BookPart struct {
	Original, Role, Kind, State, Link, Evidence string
	CanExport                                   bool
}

// BookReading is a bounded versioned reading unit and its permitted annotations.
type BookReading struct {
	WorkID, Work, EditionID, ID, Version, Edition, Language, SourceID, URL, Locator, Revision string
	Volume, Page, Basis, Section, SectionTitle                                                string
	Position, FirstLine, LastLine                                                             int
	Source                                                                                    catalog.Source
	Parts                                                                                     []BookPart
	Previous, Next                                                                            string
	ReferenceLabel                                                                            string
}

// Path returns the permanent version-specific reading route.
func (r BookReading) Path() string {
	return "/books/" + r.WorkID + "/" + r.EditionID + "/passages/" + r.ID + "?version=" + r.Version
}

// BookQuery identifies a version or a bounded source-ordered group.
type BookQuery struct {
	Work, Edition, Section, Volume, Page, Basis, Document, Version string
	After                                                          int
	Parallel                                                       bool
}

// Books lists candidate works and actual local availability.
func (s *Store) Books(ctx context.Context, id, author string) ([]Book, error) {
	key := ""
	if author != "" {
		key = "scholar-" + author
	}
	rows, err := s.db.QueryContext(ctx, query("book-catalogue"), id, id, key, key)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Book
	for rows.Next() {
		var w Book
		if err := rows.Scan(&w.ID, &w.Title, &w.Arabic, &w.Subject, &w.Evidence, &w.Author, &w.Local, &w.Imami); err != nil {
			return nil, err
		}
		out = append(out, w)
	}
	return out, rows.Err()
}

// BookEditions enumerates independently admitted editions of one work.
func (s *Store) BookEditions(ctx context.Context, work string) ([]BookEdition, error) {
	rows, err := s.db.QueryContext(ctx, query("book-editions"), work)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []BookEdition
	for rows.Next() {
		var e BookEdition
		var raw string
		if err := rows.Scan(&e.ID, &e.Title, &e.Language, &e.SourceID, &e.Revision, &e.Volumes, &e.Records, &raw); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(raw), &e.Source); err != nil {
			return nil, err
		}
		e.ReferenceLabel = ReferenceLabel(e.Source)
		out = append(out, e)
	}
	return out, rows.Err()
}

// BookContents returns ordered headings and volumes for a permitted active release.
func (s *Store) BookContents(ctx context.Context, work, edition string) ([]BookSection, []string, error) {
	var release string
	err := s.db.QueryRowContext(ctx, `SELECT e.active_release_id FROM editions e WHERE e.work_id=? AND e.id=? AND EXISTS(SELECT 1 FROM readable_versions v WHERE v.release_id=e.active_release_id AND v.kind='book')`, work, edition).Scan(&release)
	if err != nil {
		return nil, nil, err
	}
	rows, err := s.db.QueryContext(ctx, query("book-sections"), release)
	if err != nil {
		return nil, nil, err
	}
	var chapters []BookSection
	for rows.Next() {
		var c BookSection
		if err := rows.Scan(&c.ID, &c.Parent, &c.Title, &c.Depth); err != nil {
			rows.Close()
			return nil, nil, err
		}
		chapters = append(chapters, c)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, nil, err
	}
	if err := rows.Close(); err != nil {
		return nil, nil, err
	}
	rows, err = s.db.QueryContext(ctx, `SELECT label FROM book_volumes WHERE release_id=? ORDER BY position`, release)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	var volumes []string
	for rows.Next() {
		var v string
		if err := rows.Scan(&v); err != nil {
			return nil, nil, err
		}
		volumes = append(volumes, v)
	}
	return chapters, volumes, rows.Err()
}

// ReadBook loads original permitted text and relationships in a single bounded query.
func (s *Store) ReadBook(ctx context.Context, q BookQuery) ([]BookReading, int, error) {
	var work string
	if err := s.db.QueryRowContext(ctx, `SELECT work_id FROM editions WHERE id=?`, q.Edition).Scan(&work); err != nil {
		return nil, 0, err
	}
	if work != q.Work {
		return nil, 0, sql.ErrNoRows
	}
	root := "book-root-edition"
	switch {
	case q.Document != "":
		root = "book-root-passage"
	case q.Page != "":
		root = "book-root-page"
	case q.Section != "":
		root = "book-root-section"
	case q.Volume != "":
		root = "book-root-volume"
	}
	statement := "WITH roots AS MATERIALIZED (" + query(root) + ") " + query("book-reading")
	rows, err := s.db.QueryContext(ctx, statement, sql.Named("edition", q.Edition), sql.Named("document", q.Document), sql.Named("version", q.Version), sql.Named("section", q.Section), sql.Named("volume", q.Volume), sql.Named("page", q.Page), sql.Named("basis", q.Basis), sql.Named("after", q.After), sql.Named("parallel", q.Parallel && q.Document != ""))
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var result []BookReading
	size, next := 0, 0
	for rows.Next() {
		var r BookReading
		var p BookPart
		var raw, target, external string
		var ordinal, last int
		var more bool
		err := rows.Scan(&r.WorkID, &r.Work, &r.EditionID, &r.ID, &r.Version, &r.Edition, &r.Language, &r.SourceID, &r.URL, &r.Locator,
			&r.Revision, &r.Volume, &r.Page, &r.Basis, &r.Section, &r.SectionTitle, &r.Position, &r.FirstLine, &r.LastLine, &raw,
			&ordinal, &p.Original, &p.Role, &p.CanExport, &p.Kind, &p.State, &target, &external, &p.Evidence, &last, &more, &r.Previous, &r.Next)
		if err != nil {
			return nil, 0, err
		}
		size += len(p.Original) + len(raw) + len(p.Evidence)
		if size > 12<<20 || len(result) > 100 {
			return nil, 0, fmt.Errorf("reading exceeds response budget")
		}
		if more {
			next = last
		}
		if target != "" {
			p.Link = target
		} else if p.State == "verified-local" {
			p.State = "target unavailable"
		} else if catalog.SafeURL(external) {
			p.Link = external
		}
		if len(result) == 0 || result[len(result)-1].Version != r.Version {
			if err := json.Unmarshal([]byte(raw), &r.Source); err != nil {
				return nil, 0, err
			}
			if r.URL == "" {
				r.URL = r.Source.URL
			}
			r.ReferenceLabel = ReferenceLabel(r.Source)
			result = append(result, r)
		}
		result[len(result)-1].Parts = append(result[len(result)-1].Parts, p)
	}
	return result, next, rows.Err()
}

// LocateBook returns edition choices with an actual admitted printed page or section.
func (s *Store) LocateBook(ctx context.Context, work, edition, volume, page, section string) ([]BookEdition, error) {
	name, args := "book-page-editions", []any{work, edition, edition, volume, page}
	if section != "" {
		name, args = "book-section-editions", []any{work, edition, edition, section}
	}
	rows, err := s.db.QueryContext(ctx, query(name), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []BookEdition
	for rows.Next() {
		var e BookEdition
		if err := rows.Scan(&e.ID, &e.Title, &e.Language); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// BookPath resolves an already permitted shared document to its dedicated reader.
func (s *Store) BookPath(ctx context.Context, doc catalog.Document) (string, error) {
	var work string
	if err := s.db.QueryRowContext(ctx, `SELECT e.work_id FROM book_entries b JOIN editions e ON e.id=b.edition_id WHERE b.version_id=?`, doc.Version).Scan(&work); err != nil {
		return "", err
	}
	return (BookReading{WorkID: work, EditionID: doc.EditionID, Version: doc.Version, ID: doc.ID}).Path(), nil
}

// BookContributors returns version-pinned credits rather than mutable display metadata.
func BookContributors(r BookReading) string {
	return strings.Join(r.Source.Authors, ", ")
}

// BookWorkLink is a curated relationship between independently identified works.
type BookWorkLink struct {
	Target, Title, Kind, Evidence string
}

// BookLinks returns explicit relationships recorded during reviewed publication.
func (s *Store) BookLinks(ctx context.Context, work string) ([]BookWorkLink, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT l.target,w.title,l.kind,l.evidence FROM book_work_links l JOIN works w ON w.id=l.target WHERE l.work_id=? ORDER BY l.kind,w.title`, work)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var links []BookWorkLink
	for rows.Next() {
		var link BookWorkLink
		if err := rows.Scan(&link.Target, &link.Title, &link.Kind, &link.Evidence); err != nil {
			return nil, err
		}
		links = append(links, link)
	}
	return links, rows.Err()
}

// ReferenceBook is a permitted whole-book edition without inferred narration numbering.
type ReferenceBook struct {
	Work, Title, Edition, Language string
	Records                        int
}

// ReferenceBooks returns a bounded shelf with one permission-aware grouped query.
func (s *Store) ReferenceBooks(ctx context.Context, works []string) ([]ReferenceBook, error) {
	if len(works) == 0 {
		return nil, nil
	}
	if len(works) > 24 {
		return nil, fmt.Errorf("too many shelf works")
	}
	// Resolve the requested active releases before counting permitted versions.
	rows, err := s.db.QueryContext(ctx, `WITH selected AS MATERIALIZED (SELECT id,active_release_id FROM editions WHERE work_id IN(SELECT value FROM json_each(?)))
	SELECT v.work_id,v.edition_title,v.edition_id,v.edition_language,count(*)
	FROM selected e CROSS JOIN readable_versions v ON v.edition_id=e.id AND v.release_id=e.active_release_id
	WHERE v.kind='book' GROUP BY v.edition_id ORDER BY v.work_id,v.edition_id LIMIT 48`, mustJSON(works))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ReferenceBook
	for rows.Next() {
		var e ReferenceBook
		if err := rows.Scan(&e.Work, &e.Title, &e.Edition, &e.Language, &e.Records); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}
