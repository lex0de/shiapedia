-- Shiapedia - Developed by lex0de (lex0de@tuta.com)
-- shiapedia/internal/store/queries.sql

-- name: tables
SELECT name FROM sqlite_schema WHERE type='table' AND name NOT LIKE 'sqlite_%';
-- name: quran-surah-insert
INSERT INTO quran_surahs VALUES('hafs-6236',?,?,?,?,?,?) ON CONFLICT(scheme,number) DO NOTHING;
-- name: quran-check-initial
INSERT INTO source_checks VALUES(?,?,?,?) ON CONFLICT(source_id) DO NOTHING;
-- name: history-create
CREATE TABLE schema_migrations(version INTEGER PRIMARY KEY, sha256 TEXT NOT NULL CHECK(length(sha256)=64), applied_at TEXT NOT NULL, application_version TEXT NOT NULL) STRICT;
-- name: history
SELECT version,sha256 FROM schema_migrations ORDER BY version;
-- name: history-insert
INSERT INTO schema_migrations VALUES(?,?,?,?);
-- name: state
SELECT development,generation,registry_hash FROM library_state WHERE id=1;
-- name: registry-update
UPDATE library_state SET registry_hash=?,generation=generation+1 WHERE id=1;
-- name: registry-snapshot
INSERT INTO registry_snapshots(sha256,original) VALUES(?,?) ON CONFLICT(sha256) DO NOTHING;
-- name: source-upsert
INSERT INTO sources(id,status,enabled,synthetic,public_metadata) VALUES(?,?,0,0,?) ON CONFLICT(id) DO UPDATE SET status=excluded.status,enabled=0,public_metadata=excluded.public_metadata;
-- name: grant-upsert
INSERT INTO rights_grants(source_id,fetch,store,"index",display,export,redistribute,evidence) VALUES(?,?,?,?,?,?,?,?) ON CONFLICT(source_id) WHERE edition_id IS NULL DO UPDATE SET fetch=excluded.fetch,store=excluded.store,"index"=excluded."index",display=excluded.display,export=excluded.export,redistribute=excluded.redistribute,evidence=excluded.evidence;
-- name: registry-disable
UPDATE sources SET enabled=0,status='rejected' WHERE synthetic=0;
-- name: integrity
PRAGMA integrity_check;
-- name: foreign-keys
PRAGMA foreign_key_check;
-- name: wal-checkpoint
PRAGMA wal_checkpoint(TRUNCATE);
-- name: original-check
SELECT id,original,sha256 FROM passages ORDER BY id;
-- name: registry-check
SELECT sha256,original FROM registry_snapshots;
-- name: projection-check
SELECT p.original,sp.normalized,sp.normalizer_version FROM search_projections sp JOIN passages p ON p.id=sp.passage_id;
-- name: fts-check-original
INSERT INTO original_fts(original_fts,rank) VALUES('integrity-check',1);
-- name: fts-check-normalized
INSERT INTO normalized_fts(normalized_fts,rank) VALUES('integrity-check',1);
-- name: count-readable
SELECT count(*) FROM readable_versions;
-- name: fixture-empty
SELECT (SELECT count(*) FROM documents)+(SELECT count(*) FROM editions)+(SELECT count(*) FROM sources WHERE synthetic=1)+(SELECT count(*) FROM import_runs WHERE synthetic=0);
-- name: development-enable
UPDATE library_state SET development=1,generation=generation+1 WHERE id=1;
-- name: fixture-source
INSERT INTO sources(id,status,enabled,synthetic,public_metadata) VALUES(?,'approved',1,1,?);
-- name: fixture-agent
INSERT INTO agents VALUES(?,?,1);
-- name: fixture-alias
INSERT INTO agent_aliases VALUES(?,?);
-- name: fixture-work
INSERT INTO works VALUES(?,?,'synthetic');
-- name: fixture-author
INSERT INTO work_contributors VALUES(?,?,'author');
-- name: fixture-edition
INSERT INTO editions(id,work_id,source_id,title,language,statement) VALUES(?,?,?,?,?,'Synthetic development edition 1');
-- name: fixture-translator
INSERT INTO edition_contributors VALUES(?,?,'translator');
-- name: fixture-edition-grant
INSERT INTO rights_grants(source_id,edition_id,fetch,store,"index",display,export,redistribute,evidence) VALUES(?,?, 'allow','allow',?,?,'deny','deny','Invented fixture permissions; applies only to synthetic development content');
-- name: fixture-revision
INSERT INTO source_revisions VALUES(?,?,'fixture-v1',?,?);
-- name: fixture-artifact
INSERT INTO artifacts VALUES(?,?,?,?, 'embedded-json','embedded:synthetic-v1','fixture-v1');
-- name: fixture-release
INSERT INTO edition_releases(id,edition_id,source_id,revision_id,state) VALUES(?,?,?,?,'staged');
-- name: fixture-document
INSERT INTO documents VALUES(?,?,?);
-- name: fixture-version
INSERT INTO document_versions VALUES(?,?,?,?,?,?,?,?,?);
-- name: fixture-passage
INSERT INTO passages(version_id,source_key,ordinal,language,original,sha256) VALUES(?,?,0,?,?,?) RETURNING id;
-- name: fixture-review
INSERT INTO editorial_reviews(version_id,reviewer,status,reviewed_at,note) VALUES(?,'Synthetic fixture generator','synthetic-reviewed',?,'Engineering demonstration; no scholarly or religious assertion');
-- name: fixture-citation
INSERT INTO citations VALUES(?,?,?);
-- name: fixture-projection
INSERT INTO search_projections VALUES(?,?,?,?);
-- name: fixture-original-index
INSERT INTO original_fts(rowid,original) VALUES(?,?);
-- name: fixture-normal-index
INSERT INTO normalized_fts(rowid,normalized,aliases) VALUES(?,?,?);
-- name: fixture-publish
UPDATE edition_releases SET state='published',published_at=? WHERE id=?;
-- name: fixture-activate
UPDATE editions SET active_release_id=? WHERE id=?;

-- name: browse
SELECT v.document_id,v.id,v.title,v.work_title,v.edition_id,v.edition_title,v.edition_language,v.edition_statement,v.source_id,v.record_locator,v.source_url,v.synthetic,
(SELECT group_concat(a.name,', ') FROM work_contributors wc JOIN agents a ON a.id=wc.agent_id WHERE wc.work_id=v.work_id AND wc.role='author'),
(SELECT group_concat(a.name,', ') FROM edition_contributors ec JOIN agents a ON a.id=ec.agent_id WHERE ec.edition_id=v.edition_id AND ec.role='translator'),
p.original,p.language,c.id
FROM readable_versions v JOIN permitted_passages p ON p.version_id=v.id AND p.ordinal=0 JOIN citations c ON c.version_id=v.id
WHERE v.document_id>? ORDER BY v.document_id LIMIT ?;
-- name: document
SELECT v.document_id,v.id,v.title,v.work_title,v.edition_id,v.edition_title,v.edition_language,v.edition_statement,v.source_id,v.record_locator,v.source_url,v.synthetic,
(SELECT group_concat(a.name,', ') FROM work_contributors wc JOIN agents a ON a.id=wc.agent_id WHERE wc.work_id=v.work_id AND wc.role='author'),
(SELECT group_concat(a.name,', ') FROM edition_contributors ec JOIN agents a ON a.id=ec.agent_id WHERE ec.edition_id=v.edition_id AND ec.role='translator'),
p.original,p.language,c.id
FROM permitted_versions v JOIN permitted_passages p ON p.version_id=v.id AND p.ordinal=0 JOIN citations c ON c.version_id=v.id
WHERE v.document_id=? AND ((?='' AND v.release_id=(SELECT active_release_id FROM editions WHERE id=v.edition_id)) OR v.id=?);
-- name: citation
SELECT v.document_id,v.id FROM citations c JOIN permitted_versions v ON v.id=c.version_id WHERE c.id=?;
-- name: search-hit-topic
SELECT p.id AS passage_id,0.0 AS score,5 AS tier
FROM book_titles bt JOIN editions e ON e.work_id=bt.work_id
JOIN document_versions v ON v.edition_id=e.id AND v.release_id=e.active_release_id
JOIN passages p ON p.version_id=v.id AND p.ordinal=0
WHERE :subject<>'' AND bt.subject=:subject
UNION
SELECT p.id,0.0,5 FROM writing_subjects ws JOIN passages p ON p.version_id=ws.version_id AND p.ordinal=0
WHERE :subject<>'' AND (ws.topic_id=:subject OR :subject='adab' AND ws.topic_id='etiquette')
UNION
SELECT p.id,0.0,5 FROM dua_components dc JOIN permitted_passages dp ON dp.id=dc.passage_id
JOIN passages p ON p.version_id=dp.version_id AND p.ordinal=0
WHERE :subject<>'' AND dc.role='context' AND dc.topic=:subject AND dp.component_index=1;
-- name: search-hit-exact
SELECT rowid AS passage_id,rank AS score,1 AS tier FROM original_fts WHERE original_fts MATCH :terms AND rank MATCH 'bm25(1.0)';
-- name: search-hit-normalized
SELECT f.rowid AS passage_id,f.rank AS score,
	CASE WHEN :single=1 OR f.rowid IN (SELECT rowid FROM normalized_fts WHERE normalized_fts MATCH :phrase) THEN 2 ELSE 3 END AS tier
FROM normalized_fts f WHERE normalized_fts MATCH :terms AND rank MATCH 'bm25(1.0, 0.25)'
UNION ALL
SELECT rowid,rank,4 FROM normalized_fts WHERE normalized_fts MATCH :aliases AND rank MATCH 'bm25(1.0, 0.25)';
-- name: search-rank
, eligible AS MATERIALIZED (
SELECT f.passage_id,p.version_id,v.document_id,v.work_id,v.kind,f.score,
	CASE WHEN f.tier IN (2,3) AND instr(p.original,:literal)>0 THEN 1 ELSE f.tier END AS tier,
	CASE p.role WHEN 'title' THEN 0 WHEN 'heading' THEN 1 WHEN 'number' THEN 1 WHEN 'reference' THEN 1
		WHEN 'note' THEN 3 WHEN 'editorial' THEN 3 ELSE 2 END AS field
FROM hits f JOIN permitted_passages p ON p.id=f.passage_id JOIN readable_versions v ON v.id=p.version_id
WHERE v.source_index='allow' AND v.edition_index='allow'
AND (:comparative=1 OR v.synthetic=1 OR NOT EXISTS(SELECT 1 FROM source_traditions st WHERE st.source_id=v.source_id AND st.tradition='comparative'))
AND (:mode<>'exact' OR instr(p.original,:literal)>0)
AND (f.tier<>4 OR :mode='expanded' OR v.synthetic=1 AND :legacy=1)
AND (:edition='' OR v.edition_id=:edition)
AND (:corpora='[]' OR v.kind IN (SELECT value FROM json_each(:corpora)))
AND p.component_index=1
AND NOT EXISTS (
	SELECT 1 FROM hadith_components hc JOIN rights_grants hg ON hg.source_id=hc.source_id AND hg.edition_id IS NULL
	WHERE hc.passage_id=p.id AND hg."index"<>'allow'
)
AND (:language='' OR p.language=:language)
AND (:collection='' OR EXISTS(SELECT 1 FROM hadith_entries he WHERE he.version_id=v.id AND he.collection_id=:collection UNION ALL SELECT 1 FROM dua_entries de WHERE de.version_id=v.id AND de.collection_id=:collection))
AND (:book='' OR EXISTS(SELECT 1 FROM hadith_entries he WHERE he.version_id=v.id AND he.book_id=:book))
AND (:chapter='' OR EXISTS(SELECT 1 FROM hadith_entries he WHERE he.version_id=v.id AND he.chapter_id=:chapter UNION ALL SELECT 1 FROM dua_entries de WHERE de.version_id=v.id AND de.chapter_id=:chapter))
AND (:context='' OR EXISTS(SELECT 1 FROM dua_components dc JOIN permitted_passages dp ON dp.id=dc.passage_id WHERE dp.version_id=v.id AND dc.role='context' AND dc.topic=:context AND dp.component_index=1))
AND (:narrator='' OR EXISTS(SELECT 1 FROM permitted_passages np WHERE np.version_id=v.id AND np.role='narrator' AND np.component_index=1 AND np.original=:narrator))
AND (:scholar='' OR EXISTS(SELECT 1 FROM grade_assertions ga JOIN permitted_passages gp ON gp.id=ga.passage_id WHERE gp.version_id=v.id AND ga.scholar=:scholar AND ga.verification='verified' AND gp.component_index=1 AND (:grade='' OR gp.original=:grade) AND EXISTS(SELECT 1 FROM hadith_components hc JOIN rights_grants hg ON hg.source_id=hc.source_id AND hg.edition_id IS NULL WHERE hc.passage_id=gp.id AND hg."index"='allow')))
AND (:author='' OR EXISTS(SELECT 1 FROM work_contributors wc WHERE wc.work_id=v.work_id AND wc.agent_id IN(:author,'scholar-'||:author) AND wc.role='author') OR EXISTS(SELECT 1 FROM writing_credits wc WHERE wc.version_id=v.id AND wc.agent_id IN(:author,'scholar-'||:author) AND wc.role IN('author','speaker')))
AND (:work='' OR v.work_id=:work)
AND (:subject='' OR EXISTS(SELECT 1 FROM book_titles bt WHERE bt.work_id=v.work_id AND bt.subject=:subject) OR EXISTS(SELECT 1 FROM writing_subjects t WHERE t.version_id=v.id AND (t.topic_id=:subject OR :subject='adab' AND t.topic_id='etiquette')) OR EXISTS(SELECT 1 FROM dua_components dc JOIN permitted_passages dp ON dp.id=dc.passage_id WHERE dp.version_id=v.id AND dc.role='context' AND dc.topic=:subject AND dp.component_index=1))
AND (:volume='' OR EXISTS(SELECT 1 FROM book_entries b WHERE b.version_id=v.id AND b.volume=:volume))
AND (:section='' OR EXISTS(SELECT 1 FROM book_entries b WHERE b.version_id=v.id AND b.section=:section))
AND (:source='' OR v.source_id=:source)
AND (:institution='' OR EXISTS(SELECT 1 FROM writing_credits wc WHERE wc.version_id=v.id AND wc.agent_id=:institution AND wc.role='institution'))
AND (:resource='' OR EXISTS(SELECT 1 FROM writing_entries we WHERE we.version_id=v.id AND we.resource_type=:resource))
AND (:field='' OR v.kind='fatwa' AND p.role=:field)
), grouped AS (
	SELECT *,row_number() OVER (PARTITION BY version_id ORDER BY tier,field,score,passage_id) AS best
	FROM eligible WHERE :match=0 OR tier=:match
), diversified AS (
	SELECT *,row_number() OVER (
		PARTITION BY tier,CASE WHEN kind='quran' THEN '' ELSE work_id END
		ORDER BY field,score,document_id,version_id) AS within_work
	FROM grouped WHERE best=1
), page AS MATERIALIZED (
	SELECT *,CASE WHEN kind='quran' THEN 0 ELSE (within_work-1)/3 END AS round
	FROM diversified ORDER BY tier,round,field,score,document_id,version_id LIMIT :limit OFFSET :offset
)
SELECT passage_id,version_id,document_id,tier,round,field,score FROM page ORDER BY tier,round,field,score,document_id,version_id;
-- name: search-details
WITH page AS (SELECT json_extract(value,'$[0]') passage_id,json_extract(value,'$[1]') version_id,json_extract(value,'$[2]') document_id,json_extract(value,'$[3]') tier,json_extract(value,'$[4]') round,json_extract(value,'$[5]') field,json_extract(value,'$[6]') score FROM json_each(:ranked))
SELECT v.document_id,v.id,v.title,v.work_title,v.edition_id,v.edition_title,v.edition_language,v.edition_statement,v.source_id,v.record_locator,
	coalesce(nullif(v.source_url,''),(SELECT json_extract(ir.specification,'$.canonical_url') FROM import_runs ir WHERE ir.release_id=v.release_id),''),v.synthetic,
CASE WHEN v.kind IN('article','fatwa') THEN
	(SELECT group_concat(name,', ') FROM (SELECT a.name FROM writing_credits wc JOIN agents a ON a.id=wc.agent_id WHERE wc.version_id=v.id AND wc.role IN('author','institution','speaker') ORDER BY wc.position))
ELSE (SELECT group_concat(a.name,', ') FROM work_contributors wc JOIN agents a ON a.id=wc.agent_id WHERE wc.work_id=v.work_id AND wc.role='author') END,
coalesce((SELECT group_concat(name,', ') FROM (SELECT a.name FROM writing_credits wc JOIN agents a ON a.id=wc.agent_id WHERE wc.version_id=v.id AND wc.role='translator' ORDER BY wc.position)),
	(SELECT group_concat(a.name,', ') FROM edition_contributors ec JOIN agents a ON a.id=ec.agent_id WHERE ec.edition_id=v.edition_id AND ec.role='translator'),
	(SELECT group_concat(value,', ') FROM import_runs ir JOIN json_each(ir.specification,'$.translators') WHERE ir.release_id=v.release_id)),
CASE WHEN hit.tier=5 OR EXISTS(SELECT 1 FROM import_runs oi WHERE oi.release_id=v.release_id AND oi.parser_version='original-pdf-v1') THEN '' ELSE p.original END,p.language,c.id,
	CASE WHEN EXISTS(SELECT 1 FROM import_runs oi WHERE oi.release_id=v.release_id AND oi.parser_version='original-pdf-v1') THEN 'original publication metadata'
	WHEN v.kind='dua' AND p.role='context' THEN (SELECT dc.origin||' context' FROM dua_components dc WHERE dc.passage_id=p.id)
	WHEN v.kind IN('fatwa','article') THEN p.role||' · '||(SELECT we.resource_type FROM writing_entries we WHERE we.version_id=v.id)
	ELSE p.role END,
	coalesce((SELECT group_concat(ga.scholar||': '||gp.original||' ['||ga.reference||'; '||ga.verification||']', '; ') FROM grade_assertions ga JOIN permitted_passages gp ON gp.id=ga.passage_id WHERE gp.version_id=v.id),''),
	v.kind,rev.upstream_version,v.can_export AND p.component_export AND NOT EXISTS (
	SELECT 1 FROM hadith_components hc JOIN rights_grants hg ON hg.source_id=hc.source_id AND hg.edition_id IS NULL
	WHERE hc.passage_id=p.id AND hg.export<>'allow'
	), hit.tier,
	v.work_id, coalesce((SELECT he.collection_id FROM hadith_entries he WHERE he.version_id=v.id),(SELECT de.collection_id FROM dua_entries de WHERE de.version_id=v.id),''),
	coalesce((SELECT group_concat(DISTINCT wc.agent_id) FROM writing_credits wc WHERE wc.version_id=v.id AND wc.role='institution'),''),
	coalesce((SELECT group_concat(topic) FROM (
		SELECT t.topic_id||'|'||t.origin AS topic FROM writing_subjects t WHERE t.version_id=v.id
		UNION SELECT bt.subject||'|editorial' FROM book_titles bt WHERE bt.work_id=v.work_id AND bt.subject<>''
		UNION SELECT dc.topic||'|'||dc.origin FROM dua_components dc JOIN permitted_passages dp ON dp.id=dc.passage_id WHERE dp.version_id=v.id AND dc.role='context' AND dc.topic<>'' AND dp.component_index=1
	)), ''),
	coalesce((SELECT group_concat(agent) FROM (
		SELECT wc.agent_id AS agent FROM work_contributors wc WHERE wc.work_id=v.work_id AND wc.role='author'
		UNION SELECT wc.agent_id FROM writing_credits wc WHERE wc.version_id=v.id AND wc.role IN('author','speaker')
	)), ''),
	coalesce((SELECT notice FROM quran_release_details WHERE release_id=v.release_id),''),
	CASE WHEN v.kind='hadith' THEN (SELECT json_group_array(json_object('Scholar',ga.scholar,'Grade',gp.original))
	FROM grade_assertions ga JOIN permitted_passages gp ON gp.id=ga.passage_id
	JOIN hadith_components hc ON hc.passage_id=gp.id
	JOIN rights_grants hg ON hg.source_id=hc.source_id AND hg.edition_id IS NULL
	WHERE gp.version_id=v.id AND ga.verification='verified' AND gp.component_index=1 AND hg."index"='allow' AND ga.scholar<>'') ELSE '' END
FROM page hit JOIN permitted_passages p ON p.id=hit.passage_id JOIN readable_versions v ON v.id=hit.version_id
JOIN citations c ON c.version_id=v.id JOIN edition_releases er ON er.id=v.release_id JOIN source_revisions rev ON rev.id=er.revision_id
WHERE v.source_index='allow' AND v.edition_index='allow' AND p.component_index=1
AND NOT EXISTS(SELECT 1 FROM hadith_components hc JOIN rights_grants hg ON hg.source_id=hc.source_id AND hg.edition_id IS NULL WHERE hc.passage_id=p.id AND hg."index"<>'allow')
ORDER BY hit.tier,hit.round,hit.field,hit.score,hit.document_id,hit.version_id;
-- name: fixture-source-list
SELECT public_metadata FROM sources WHERE synthetic=1 ORDER BY id;
