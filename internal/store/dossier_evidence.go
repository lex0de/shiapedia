// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/store/dossier_evidence.go

package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/lex0de/shiapedia/internal/catalog"
	"github.com/lex0de/shiapedia/internal/dossiers"
	"github.com/lex0de/shiapedia/internal/hadith"
	"github.com/lex0de/shiapedia/internal/quran"
	"github.com/lex0de/shiapedia/internal/search"
)

// DossierEvidence contains the current, rights-scoped rendition of one exact target.
type DossierEvidence struct {
	dossiers.Evidence
	Document                              catalog.Document
	Link                                  ExternalResource
	Quote, Status, Editor, Grade          string
	Available, Active, Metadata, CanPrint bool
	Bound                                 bool
}

type dossierBinding struct {
	Section                                          string
	Position                                         int
	Passage                                          int64
	Citation, Version, External, URL, Stamp, Release string
}

type dossierTarget struct {
	Target         dossiers.Target
	Passage        int64
	Release, Stamp string
	DossierEvidence
}

func resolveDossierTargets(ctx context.Context, tx *sql.Tx, targets []dossiers.Target) ([]dossierTarget, error) {
	out := make([]dossierTarget, len(targets))
	if len(targets) == 0 {
		return out, nil
	}
	hasLocal, hasExternal := false, false
	for i, target := range targets {
		out[i].Target = target
		hasLocal = hasLocal || target.Citation != ""
		hasExternal = hasExternal || target.External != ""
	}
	raw := mustJSON(targets)
	if hasLocal {
		if err := localDossierTargets(ctx, tx, raw, out); err != nil {
			return nil, err
		}
	}
	if hasExternal {
		if err := externalDossierTargets(ctx, tx, raw, out); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func localDossierTargets(ctx context.Context, tx *sql.Tx, raw string, out []dossierTarget) error {
	rows, err := tx.QueryContext(ctx, query("dossier-local-targets"), raw)
	if err != nil {
		return err
	}
	for rows.Next() {
		var i, ordinal int
		var p dossierTarget
		d := &p.Document
		var attribution string
		if err = rows.Scan(&i, &p.Passage, &d.CitationID, &d.Version, &ordinal, &p.Release, &p.Available, &p.Metadata,
			&d.ID, &d.EditionID, &d.Edition, &d.EditionLanguage, &d.EditionStatement, &d.SourceID, &d.Locator,
			&d.Work, &d.Kind, &d.UpstreamVersion, &d.Synthetic, &d.Original, &d.Language, &d.Field, &p.CanPrint,
			&d.Author, &d.Translator, &d.SourceURL, &d.Notice, &attribution, &p.Grade, &p.Editor); err != nil {
			return errors.Join(err, rows.Close())
		}
		d.Notice = strings.TrimSpace(d.Notice + " " + attribution)
		p.Target = out[i].Target
		out[i] = p
	}
	return errors.Join(rows.Err(), rows.Close())
}

func externalDossierTargets(ctx context.Context, tx *sql.Tx, raw string, out []dossierTarget) error {
	rows, err := tx.QueryContext(ctx, query("dossier-external-targets"), raw)
	if err != nil {
		return err
	}
	for rows.Next() {
		var i int
		var e ExternalResource
		var stamp string
		if err := rows.Scan(&i, &e.ID, &e.Source, &e.URL, &e.Language, &e.Description, &e.Verified, &e.Attribution, &e.Kind, &stamp); err != nil {
			return errors.Join(err, rows.Close())
		}
		if !catalog.SafeURL(e.URL) {
			continue
		}
		if e.Source == catalog.IslamQALinks {
			ref := catalog.IslamQAReference{Language: e.Language, Number: strings.TrimPrefix(e.ID, "islamqa-"+e.Language+"-")}
			if !ref.Valid() || ref.URL() != e.URL {
				continue
			}
			e.Attribution, e.Path, e.AnswerNumber = "IslamQA.info (publisher)", ref.Path(), ref.Number
		}
		out[i].Link, out[i].Stamp, out[i].Available, out[i].Active = e, stamp, true, true
	}
	return errors.Join(rows.Err(), rows.Close())
}

// DossierChoice lists a selectable passage without returning any original text.
type DossierChoice struct {
	dossiers.Target
	Edition, Source, Language, Locator, Revision, Role, Work string
}

// DossierChoices resolves Quran ranges, named hadith numbers, citation IDs and curated external IDs.
func (s *Store) DossierChoices(ctx context.Context, record, source, edition string) ([]DossierChoice, error) {
	if len(record) > 512 || (source != "" && !catalog.ValidID(source)) || (edition != "" && !catalog.ValidID(edition)) {
		return nil, ErrCursor
	}
	var stmt string
	var args []any
	const selectEx = ` SELECT c.id,v.id,p.ordinal,v.edition_title,v.source_id,p.language,v.record_locator,rev.upstream_version,p.role,v.work_title `
	const fromEx = ` JOIN permitted_passages p ON p.version_id=v.id JOIN citations c ON c.version_id=v.id JOIN source_revisions rev ON rev.id=v.revision_id WHERE NOT EXISTS(SELECT 1 FROM import_runs oi WHERE oi.release_id=v.release_id AND oi.parser_version='original-pdf-v1') AND (?='' OR v.source_id=?) AND (?='' OR v.edition_id=?) `
	args = []any{source, source, edition, edition}
	if ref, ok, err := quran.Resolve(record); ok {
		if err != nil {
			return nil, err
		}
		if ref.Surah == 0 || ref.First == 0 || ref.Last-ref.First >= 24 {
			return nil, errors.New("select a resolved Quran ayah or a range of at most 24 ayat")
		}
		stmt = selectEx + ` FROM readable_versions v JOIN quran_verses q ON q.version_id=v.id ` + fromEx + ` AND q.surah=? AND q.ayah BETWEEN ? AND ? ORDER BY v.edition_id,q.ayah,p.ordinal LIMIT 97`
		args = append(args, ref.Surah, ref.First, ref.Last)
	} else if ref, ok, err := hadith.Resolve(record); ok {
		if err != nil {
			return nil, err
		}
		if ref.Edition != "" {
			if edition != "" && edition != ref.Edition {
				return nil, errors.New("conflicting hadith edition selectors")
			}
			args[2], args[3] = ref.Edition, ref.Edition
		}
		stmt = selectEx + ` FROM readable_versions v JOIN hadith_entries h ON h.version_id=v.id ` + fromEx + ` AND h.collection_id=? AND EXISTS(
		SELECT 1 FROM hadith_numbers n WHERE n.version_id=v.id AND n.normalized=? AND (?='' OR n.scheme=?))
		ORDER BY v.edition_id,v.id,p.ordinal LIMIT 97`
		args = append(args, ref.Collection, ref.Number, ref.Scheme, ref.Scheme)
	} else if id := strings.TrimPrefix(record, "/citations/"); strings.HasPrefix(id, "cite-") && catalog.ValidID(id) {
		stmt = selectEx + ` FROM permitted_versions v ` + fromEx + ` AND c.id=? ORDER BY p.ordinal LIMIT 97`
		args = append(args, id)
	} else {
		tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: !s.write})
		if err != nil {
			return nil, err
		}
		defer tx.Rollback()
		targets := []dossiers.Target{{External: record}}
		if ref, ok, err := catalog.ParseIslamQAReference(search.Normalize(record)); ok {
			if err != nil {
				return nil, err
			}
			targets = targets[:0]
			for _, language := range []string{"ar", "en"} {
				if ref.Language == "" || language == ref.Language {
					targets = append(targets, dossiers.Target{External: "islamqa-" + language + "-" + ref.Number})
				}
			}
		}
		out, err := resolveDossierTargets(ctx, tx, targets)
		if err != nil {
			return nil, err
		}
		var choices []DossierChoice
		for _, item := range out {
			if !item.Available || source != "" && source != item.Link.Source || edition != "" {
				continue
			}
			e := item.Link
			choices = append(choices, DossierChoice{Target: item.Target, Source: e.Source, Language: e.Language, Locator: e.URL, Revision: e.Verified, Role: "external metadata", Work: e.Description})
		}
		return choices, tx.Commit()
	}
	rows, err := s.db.QueryContext(ctx, stmt, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []DossierChoice
	for rows.Next() {
		var d DossierChoice
		var n int
		if err := rows.Scan(&d.Citation, &d.Version, &n, &d.Edition, &d.Source, &d.Language, &d.Locator, &d.Revision, &d.Role, &d.Work); err != nil {
			return nil, err
		}
		d.Ordinal = &n
		result = append(result, d)
	}
	if len(result) > 96 {
		return nil, fmt.Errorf("more than 96 passages matched; narrow the edition or locator")
	}
	return result, rows.Err()
}

// DossierContext gives the operator the original fields of the selected source record.
type DossierContext struct {
	Version  string
	Passages []catalog.Passage
}

func dossierContext(ctx context.Context, tx *sql.Tx, d Dossier) ([]DossierContext, bool, error) {
	seen := map[string]bool{}
	var versions []string
	for _, section := range d.Sections {
		for _, e := range section {
			v := e.Document.Version
			if e.Available && v != "" && !seen[v] {
				versions = append(versions, v)
				seen[v] = true
			}
		}
	}
	if len(versions) == 0 {
		return nil, false, nil
	}
	rows, err := tx.QueryContext(ctx, `SELECT v.id,p.original,p.language,p.role
	FROM json_each(?) j JOIN permitted_versions v ON v.id=j.value
	JOIN permitted_passages p ON p.version_id=v.id ORDER BY CAST(j.key AS INTEGER),p.ordinal LIMIT 257`, mustJSON(versions))
	if err != nil {
		return nil, false, err
	}
	defer rows.Close()
	var out []DossierContext
	var bytes, parts int
	for rows.Next() {
		var version string
		var p catalog.Passage
		if err := rows.Scan(&version, &p.Original, &p.Language, &p.Role); err != nil {
			return nil, false, err
		}
		bytes += len(p.Original)
		parts++
		if bytes > 512<<10 || parts > 256 {
			return out, true, nil
		}
		if len(out) == 0 || out[len(out)-1].Version != version {
			out = append(out, DossierContext{Version: version})
		}
		i := len(out) - 1
		out[i].Passages = append(out[i].Passages, p)
	}
	return out, false, rows.Err()
}
