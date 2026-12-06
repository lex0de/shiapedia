-- Shiapedia - Developed by lex0de (lex0de@tuta.com)
-- shiapedia/internal/store/migrations/012_release_eligibility.sql

-- Evaluate release-wide admission, rights and provider conditions once. Original
-- version rejection and component checks remain separate and mandatory.
CREATE VIEW permitted_releases AS
SELECT r.id AS release_id,e.id AS edition_id,e.title AS edition_title,e.language AS edition_language,
	e.statement AS edition_statement,e.work_id,e.source_id,w.title AS work_title,w.kind,s.synthetic,
	ls.development,sg."index" AS source_index,eg."index" AS edition_index,
	CASE WHEN sg.export='allow' AND eg.export='allow' THEN 1 ELSE 0 END AS can_export
FROM edition_releases r JOIN editions e ON e.id=r.edition_id JOIN works w ON w.id=e.work_id
JOIN sources s ON s.id=e.source_id JOIN library_state ls ON ls.id=1
JOIN rights_grants sg ON sg.source_id=s.id AND sg.edition_id IS NULL
JOIN rights_grants eg ON eg.edition_id=e.id
WHERE EXISTS(SELECT 1 FROM active_sources a WHERE a.id=s.id)
AND s.enabled=1 AND s.status='approved' AND r.state='published'
AND sg.store='allow' AND eg.store='allow' AND sg.display='allow' AND eg.display='allow'
AND ((s.synthetic=1 AND w.kind='synthetic' AND ls.development=1)
OR EXISTS(
	SELECT 1 FROM admitted_imports a JOIN import_runs ir ON ir.id=a.run_id
	JOIN source_revisions rev ON rev.id=r.revision_id
	WHERE a.release_id=r.id AND ir.release_id=r.id AND ir.state='published'
	AND ir.edition_id=e.id AND ir.source_id=s.id AND ir.report_hash=a.report_hash
	AND a.synthetic=s.synthetic AND ir.synthetic=s.synthetic AND (s.synthetic=0 OR ls.development=1)
	AND ((w.kind='quran' AND EXISTS(SELECT 1 FROM quran_edition_conventions c WHERE c.edition_id=e.id
		AND (c.requires_current=0 OR EXISTS(SELECT 1 FROM source_checks sc WHERE sc.source_id=s.id
		AND sc.version=rev.upstream_version AND NOT EXISTS(SELECT 1 FROM restore_provider_rechecks p WHERE p.source_id=s.id)
		AND sc.valid_until>strftime('%Y-%m-%dT%H:%M:%SZ','now')))))
	OR (w.kind IN('fatwa','article') AND ir.parser_version='writing-jsonl-v1')
	OR (w.kind='book' AND ir.parser_version IN('openiti-v1','openiti-v2','openiti-v3','openiti-v4','book-jsonl-v1','original-pdf-v1','thaqalayn-devotion-v1'))
	OR (w.kind='dua' AND ir.parser_version='dua-jsonl-v1')
	OR (w.kind='hadith' AND ir.parser_version IN('hadith-jsonl-v1','thaqalayn-html-v1','thaqalayn-volume-v1')))
));

DROP VIEW readable_versions;
DROP VIEW permitted_versions;
CREATE VIEW permitted_versions AS
WITH releases AS MATERIALIZED (SELECT * FROM permitted_releases)
SELECT v.*,r.edition_title,r.edition_language,r.edition_statement,r.work_id,r.source_id,
	r.work_title,r.kind,r.synthetic,r.source_index,r.edition_index,r.can_export
FROM releases r JOIN document_versions v ON v.release_id=r.release_id AND v.edition_id=r.edition_id
WHERE NOT EXISTS(SELECT 1 FROM editorial_reviews er WHERE er.version_id=v.id AND er.status='rejected')
AND ((r.synthetic=1 AND r.kind='synthetic' AND r.development=1
	AND EXISTS(SELECT 1 FROM editorial_reviews er WHERE er.version_id=v.id AND er.status='synthetic-reviewed'))
OR r.kind='quran'
OR (r.kind IN('fatwa','article') AND EXISTS(SELECT 1 FROM writing_entries we
	JOIN passages body ON body.version_id=we.version_id AND body.ordinal=0
	JOIN writing_components c ON c.passage_id=body.id WHERE we.version_id=v.id
	AND we.edition_id=v.edition_id AND we.release_id=v.release_id AND c.store='allow' AND c.display='allow'))
OR (r.kind='book' AND EXISTS(SELECT 1 FROM book_entries be
	JOIN passages body ON body.version_id=be.version_id AND body.ordinal=0
	JOIN book_components c ON c.passage_id=body.id WHERE be.version_id=v.id
	AND be.edition_id=v.edition_id AND be.release_id=v.release_id AND c.store='allow' AND c.display='allow'))
OR (r.kind='dua' AND EXISTS(SELECT 1 FROM dua_entries de
	JOIN passages body ON body.version_id=de.version_id AND body.ordinal=0
	JOIN dua_components c ON c.passage_id=body.id WHERE de.version_id=v.id
	AND de.edition_id=v.edition_id AND de.release_id=v.release_id AND c.store='allow' AND c.display='allow'))
OR (r.kind='hadith' AND EXISTS(SELECT 1 FROM hadith_entries he WHERE he.version_id=v.id
	AND he.edition_id=v.edition_id AND he.release_id=v.release_id)));
CREATE VIEW readable_versions AS SELECT p.* FROM permitted_versions p JOIN editions e ON e.id=p.edition_id
WHERE e.active_release_id=p.release_id;
