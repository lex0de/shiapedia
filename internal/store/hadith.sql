-- Shiapedia - Developed by lex0de (lex0de@tuta.com)
-- shiapedia/internal/store/hadith.sql

-- name: hadith-stage-insert
INSERT INTO staged_hadith VALUES(?,?,?,?,?);
-- name: hadith-stage-read
SELECT original,sha256 FROM staged_hadith WHERE run_id=? ORDER BY position;
-- name: hadith-work
INSERT INTO works VALUES(?,?,'hadith') ON CONFLICT(id) DO NOTHING;
-- name: hadith-collection
INSERT INTO hadith_collections VALUES(?,?,?,?,?) ON CONFLICT(id) DO NOTHING;
-- name: hadith-edition
INSERT INTO hadith_editions VALUES(?,?,?) ON CONFLICT(edition_id) DO NOTHING;
-- name: hadith-compatibility
SELECT e.source_id,e.language,h.collection_id FROM editions e JOIN hadith_editions h ON h.edition_id=e.id WHERE e.id=?;
-- name: hadith-release-details
INSERT INTO hadith_release_details VALUES(?,?,?,?,?,?);
-- name: hadith-section-insert
INSERT INTO hadith_sections VALUES(?,?,?,?,?,?,?,?);
-- name: hadith-entry-insert
INSERT INTO hadith_entries VALUES(?,?,?,?,?,?,?,?,?,?);
-- name: hadith-number-insert
INSERT INTO hadith_numbers VALUES(?,?,?,?);
-- name: hadith-component-insert
INSERT INTO hadith_components VALUES(?,?,?,?,?,?,?);
-- name: hadith-grade-insert
INSERT INTO grade_assertions VALUES(?,?,?,?,?,?,?);
-- name: hadith-relation-insert
INSERT INTO hadith_relationships VALUES(?,?,?,?,?);
-- name: hadith-active-records
SELECT h.upstream_id,h.original_record FROM hadith_entries h JOIN editions e ON e.active_release_id=h.release_id WHERE h.edition_id=? ORDER BY h.position;
-- name: hadith-editions
SELECT h.collection_id,e.id,e.title,e.language,r.id,rev.upstream_version,e.source_id,d.coverage,d.notice,count(v.id)
FROM hadith_editions h JOIN editions e ON e.id=h.edition_id JOIN edition_releases r ON r.id=e.active_release_id JOIN source_revisions rev ON rev.id=r.revision_id JOIN hadith_release_details d ON d.release_id=r.id JOIN readable_versions v ON v.release_id=r.id
GROUP BY e.id ORDER BY h.collection_id,e.language,e.id;
-- name: hadith-sections
SELECT s.id,coalesce(s.parent,''),s.kind,s.number,s.arabic,s.english,s.position FROM hadith_sections s
WHERE s.release_id=? AND EXISTS(SELECT 1 FROM permitted_versions v WHERE v.release_id=s.release_id)
ORDER BY s.position LIMIT 5000;
-- name: hadith-browse
SELECT v.document_id,v.id,v.title,v.record_locator,h.position FROM hadith_entries h JOIN readable_versions v ON v.id=h.version_id
WHERE h.release_id=(SELECT e.active_release_id FROM editions e JOIN hadith_editions he ON he.edition_id=e.id WHERE e.id=? AND he.collection_id=?) AND h.position>?
ORDER BY h.position LIMIT 51;
-- name: hadith-browse-book
SELECT v.document_id,v.id,v.title,v.record_locator,h.position FROM hadith_entries h JOIN readable_versions v ON v.id=h.version_id
WHERE h.release_id=(SELECT e.active_release_id FROM editions e JOIN hadith_editions he ON he.edition_id=e.id WHERE e.id=? AND he.collection_id=?) AND h.book_id=? AND h.position>?
ORDER BY h.position LIMIT 51;
-- name: hadith-browse-chapter
SELECT v.document_id,v.id,v.title,v.record_locator,h.position FROM hadith_entries h JOIN readable_versions v ON v.id=h.version_id
WHERE h.release_id=(SELECT e.active_release_id FROM editions e JOIN hadith_editions he ON he.edition_id=e.id WHERE e.id=? AND he.collection_id=?) AND h.book_id=? AND h.chapter_id=? AND h.position>?
ORDER BY h.position LIMIT 51;
-- name: hadith-entry-key
SELECT h.collection_id,h.release_id,h.upstream_id,h.book_id,coalesce(h.chapter_id,''),h.position FROM hadith_entries h JOIN permitted_versions v ON v.id=h.version_id WHERE v.id=?;
-- name: hadith-numbers
SELECT scheme,original FROM hadith_numbers WHERE version_id=? ORDER BY scheme,original;
-- name: hadith-components
SELECT p.original,p.language,h.role,h.source_id,h.export='allow' AND v.can_export AND EXISTS (
	SELECT 1 FROM rights_grants hg WHERE hg.source_id=h.source_id AND hg.edition_id IS NULL AND hg.export='allow'
	),coalesce(g.scholar,json_extract(he.original_record,'$.passages['||p.ordinal||'].scholar'),''),coalesce(g.work,''),coalesce(g.reference,json_extract(he.original_record,'$.passages['||p.ordinal||'].reference'),''),coalesce(g.assertion_revision,''),coalesce(g.qualification,''),coalesce(g.verification,''),coalesce(json_extract(he.original_record,'$.passages['||p.ordinal||'].grading_edition'),'')
FROM permitted_passages p JOIN permitted_versions v ON v.id=p.version_id JOIN hadith_entries he ON he.version_id=v.id JOIN hadith_components h ON h.passage_id=p.id LEFT JOIN grade_assertions g ON g.passage_id=p.id
WHERE p.version_id=? ORDER BY p.ordinal;
-- name: hadith-related
SELECT v.document_id,v.id,v.title,r.relationship,r.evidence,r.verified FROM hadith_relationships r JOIN permitted_versions v ON v.id=r.target_version WHERE r.version_id=?
UNION ALL SELECT v.document_id,v.id,v.title,r.relationship,r.evidence,r.verified FROM hadith_relationships r JOIN permitted_versions v ON v.id=r.version_id WHERE r.target_version=? ORDER BY 2 LIMIT 128;
-- name: hadith-reference
SELECT DISTINCT v.document_id,v.id,v.edition_id,v.edition_title,n.scheme,n.original FROM hadith_numbers n JOIN hadith_entries h ON h.version_id=n.version_id JOIN readable_versions v ON v.id=h.version_id
WHERE h.collection_id=? AND n.normalized=? AND (?='' OR n.scheme=?) AND (?='' OR v.edition_id=?) ORDER BY v.edition_id,n.scheme LIMIT 100;
-- name: hadith-adjacent
SELECT v.document_id,v.id,h.position FROM hadith_entries h JOIN permitted_versions v ON v.id=h.version_id WHERE h.release_id=? AND h.position IN(?,?) ORDER BY h.position;
-- name: hadith-published-runs
SELECT id FROM import_runs WHERE parser_version='hadith-jsonl-v1' AND state='published';
-- name: hadith-published-records
SELECT h.original_record,h.sha256,coalesce((SELECT json_group_array(original) FROM (SELECT p.original FROM passages p WHERE p.version_id=h.version_id ORDER BY p.ordinal)),'[]') FROM hadith_entries h WHERE release_id=? ORDER BY position;
