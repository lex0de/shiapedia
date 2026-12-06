// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/store/evidence_read.go

package store

import (
	"context"
	"errors"
	"slices"

	"github.com/lex0de/shiapedia/internal/catalog"
)

// EvidenceCoverage describes searchable local editions and public availability.
type EvidenceCoverage struct {
	Unsearchable []EvidenceEdition
	Editions     []EvidenceEdition
	Pending      int
	Provider     ProviderStatus
}

// EvidenceEdition reports the current searchable count for an independent edition.
type EvidenceEdition struct {
	Tradition                                                  string
	ID, Title, Kind, Role, Language, Source, Revision, Release string
	Count                                                      int
	MetadataOnly                                               bool
}

// EvidenceAvailability summarizes eligible search records without exposing staging data.
func (s *Store) EvidenceAvailability(ctx context.Context, registry *catalog.Registry) (EvidenceCoverage, error) {
	result, err := getAvailability(ctx, s, &s.evidenceCache, registry.Hash, func(ctx context.Context) (EvidenceCoverage, error) {
		return s.readEvidenceAvailability(ctx, registry)
	})
	result.Editions = slices.Clone(result.Editions)
	result.Unsearchable = slices.Clone(result.Unsearchable)
	return result, err
}

func (s *Store) readEvidenceAvailability(ctx context.Context, registry *catalog.Registry) (EvidenceCoverage, error) {
	var result EvidenceCoverage
	rows, err := s.db.QueryContext(ctx, `SELECT v.edition_id,v.edition_title,v.kind,
		coalesce((SELECT qc.role FROM quran_edition_conventions qc WHERE qc.edition_id=v.edition_id),''),
		v.edition_language,v.source_id,rev.upstream_version,v.release_id,count(*),coalesce((SELECT tradition FROM source_traditions st WHERE st.source_id=v.source_id),'shared')
		FROM readable_versions v
		JOIN edition_releases r ON r.id=v.release_id JOIN source_revisions rev ON rev.id=r.revision_id
		WHERE v.source_index='allow' AND v.edition_index='allow'
		AND (v.kind='quran' OR EXISTS(SELECT 1 FROM permitted_passages p JOIN search_projections sp ON sp.passage_id=p.id
		WHERE p.version_id=v.id AND p.component_index=1 AND NOT EXISTS (
		SELECT 1 FROM hadith_components hc JOIN rights_grants hg ON hg.source_id=hc.source_id AND hg.edition_id IS NULL
		WHERE hc.passage_id=p.id AND hg."index"<>'allow')))
		GROUP BY v.edition_id ORDER BY v.kind,v.edition_title`)
	if err != nil {
		return result, err
	}
	for rows.Next() {
		var e EvidenceEdition
		if err := rows.Scan(&e.ID, &e.Title, &e.Kind, &e.Role, &e.Language, &e.Source, &e.Revision, &e.Release, &e.Count, &e.Tradition); err != nil {
			return result, errors.Join(err, rows.Close())
		}
		for _, source := range registry.Sources {
			if source.ID == e.Source {
				e.MetadataOnly = source.Book != nil && source.Book.Document != nil
				break
			}
		}
		result.Editions = append(result.Editions, e)
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return result, err
	}
	rows, err = s.db.QueryContext(ctx, `SELECT e.id,e.title,w.kind,e.language,s.id,rev.upstream_version FROM editions e
		JOIN works w ON w.id=e.work_id JOIN sources s ON s.id=e.source_id
		JOIN rights_grants sg ON sg.source_id=s.id AND sg.edition_id IS NULL JOIN rights_grants eg ON eg.edition_id=e.id
		JOIN edition_releases r ON r.id=e.active_release_id JOIN source_revisions rev ON rev.id=r.revision_id
		WHERE EXISTS(SELECT 1 FROM active_sources active WHERE active.id=s.id) AND r.state='published' AND s.enabled=1 AND s.status='approved' AND s.synthetic=0
		AND sg.store='allow' AND sg.display='allow' AND eg.store='allow' AND eg.display='allow' ORDER BY w.kind,e.title`)
	if err != nil {
		return result, err
	}
	for rows.Next() {
		var e EvidenceEdition
		if err := rows.Scan(&e.ID, &e.Title, &e.Kind, &e.Language, &e.Source, &e.Revision); err != nil {
			return result, errors.Join(err, rows.Close())
		}
		if !slices.ContainsFunc(result.Editions, func(x EvidenceEdition) bool { return x.ID == e.ID }) {
			result.Unsearchable = append(result.Unsearchable, e)
		}
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return result, err
	}
	if err := s.db.QueryRowContext(ctx, `SELECT count(DISTINCT i.edition_id) FROM import_runs i
		JOIN active_sources s ON s.id=i.source_id JOIN rights_grants g ON g.source_id=s.id AND g.edition_id IS NULL
		WHERE i.state IN('awaiting-review','approved') AND g.store='allow' AND s.status IN('conditional','approved')`).Scan(&result.Pending); err != nil {
		return result, err
	}
	for _, src := range registry.Sources {
		if src.EditoriallyEligible() && src.ID == "quranenc-hilali-khan" && src.Quran != nil && src.Quran.RequiresCurrent {
			result.Provider, err = s.providerStatus(ctx, src)
			break
		}
	}
	return result, err
}

// DuaReferenceChoice is one checked active locator, preserving edition ambiguity.
type DuaReferenceChoice struct{ ID, Version, Title, Locator, Edition, Language, Source string }

// DuaReference locates independently numbered supplications without guessing alignment.
func (s *Store) DuaReference(ctx context.Context, locator string) ([]DuaReferenceChoice, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT v.document_id,v.id,v.title,v.record_locator,v.edition_id,v.edition_language,v.source_id
	FROM dua_entries d JOIN readable_versions v ON v.id=d.version_id
	WHERE d.collection_id='hisn-al-muslim' AND (d.upstream_id=?1 OR v.record_locator=?1 OR EXISTS(
		SELECT 1 FROM json_each(d.original_record,'$.numbers') n WHERE json_extract(n.value,'$.value')=?1
	))
	ORDER BY v.edition_id,v.document_id LIMIT 40`, locator)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []DuaReferenceChoice
	for rows.Next() {
		var item DuaReferenceChoice
		if err := rows.Scan(&item.ID, &item.Version, &item.Title, &item.Locator, &item.Edition, &item.Language, &item.Source); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}
