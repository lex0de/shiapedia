-- Shiapedia - Developed by lex0de (lex0de@tuta.com)
-- shiapedia/internal/store/dossiers.sql

-- name: dossier-local-targets
WITH targets AS MATERIALIZED (
	SELECT CAST(j.key AS INTEGER) n,c.id citation,v.*,p.id passage,p.ordinal,e.source_id,e.title edition,e.language edition_language,
		e.statement edition_statement,w.id work_id,w.title work,w.kind, r.upstream_version,s.synthetic,
		coalesce(e.active_release_id,'') active_release, s.status IN ('approved','conditional','link-only') metadata,
		EXISTS(SELECT 1 FROM permitted_versions pv WHERE pv.id=v.id) AND
		EXISTS(SELECT 1 FROM permitted_passages pp WHERE pp.id=p.id) AND NOT EXISTS(SELECT 1 FROM import_runs oi WHERE oi.release_id=v.release_id AND oi.parser_version='original-pdf-v1') visible
	FROM json_each(?) j
	JOIN citations c ON c.id=json_extract(j.value,'$.citation') AND c.version_id=json_extract(j.value,'$.version')
	JOIN document_versions v ON v.id=c.version_id
	JOIN passages p ON p.version_id=v.id AND p.ordinal=json_extract(j.value,'$.ordinal')
	JOIN editions e ON e.id=v.edition_id JOIN works w ON w.id=e.work_id
	JOIN source_revisions r ON r.id=v.revision_id JOIN sources s ON s.id=e.source_id
)
SELECT t.n,t.passage,t.citation,t.id,t.ordinal,t.active_release,t.visible,t.metadata,
	CASE WHEN t.metadata THEN t.document_id ELSE '' END,
	CASE WHEN t.metadata THEN t.edition_id ELSE '' END,CASE WHEN t.metadata THEN t.edition ELSE '' END,
	CASE WHEN t.metadata THEN t.edition_language ELSE '' END,CASE WHEN t.metadata THEN t.edition_statement ELSE '' END,
	CASE WHEN t.metadata THEN t.source_id ELSE '' END,CASE WHEN t.metadata THEN t.record_locator ELSE '' END,
	CASE WHEN t.metadata THEN t.work ELSE '' END,CASE WHEN t.metadata THEN t.kind ELSE '' END,
	CASE WHEN t.metadata THEN t.upstream_version ELSE '' END,t.synthetic,
	CASE WHEN t.visible THEN p.original ELSE '' END,CASE WHEN t.visible THEN p.language ELSE '' END,
	CASE WHEN NOT t.visible THEN '' WHEN t.kind='quran' AND t.ordinal=0 THEN
	coalesce((SELECT CASE role WHEN 'arabic' THEN 'Arabic original' WHEN 'translation' THEN 'Translation of meanings' ELSE 'Transliteration' END
	FROM quran_edition_conventions WHERE edition_id=t.edition_id),'Verse')
	ELSE coalesce((SELECT role FROM permitted_passages pp WHERE pp.id=t.passage),'') END,
	CASE WHEN t.visible THEN coalesce((SELECT can_export FROM permitted_versions pv WHERE pv.id=t.id),0)
		AND coalesce((SELECT component_export FROM permitted_passages pp WHERE pp.id=t.passage),0)
		AND NOT EXISTS(SELECT 1 FROM hadith_components hc JOIN rights_grants hg ON hg.source_id=hc.source_id AND hg.edition_id IS NULL WHERE hc.passage_id=t.passage AND hg.export<>'allow')
	ELSE 0 END,
	CASE WHEN t.visible THEN coalesce(
		(SELECT group_concat(a.name,', ') FROM writing_credits wc JOIN agents a ON a.id=wc.agent_id WHERE wc.version_id=t.id AND wc.role IN('author','institution','speaker')),
		(SELECT group_concat(a.name,', ') FROM work_contributors wc JOIN agents a ON a.id=wc.agent_id WHERE wc.work_id=t.work_id AND wc.role='author'),'') ELSE '' END,
	CASE WHEN t.visible THEN coalesce(
		(SELECT group_concat(a.name,', ') FROM writing_credits wc JOIN agents a ON a.id=wc.agent_id WHERE wc.version_id=t.id AND wc.role='translator'),
		(SELECT group_concat(a.name,', ') FROM edition_contributors ec JOIN agents a ON a.id=ec.agent_id WHERE ec.edition_id=t.edition_id AND ec.role='translator'),
		(SELECT group_concat(value,', ') FROM import_runs i, json_each(i.specification,'$.translators') WHERE i.release_id=t.release_id),'') ELSE '' END,
	CASE WHEN t.visible THEN coalesce(nullif(t.source_url,''),(SELECT json_extract(i.specification,'$.canonical_url') FROM import_runs i WHERE i.release_id=t.release_id),'') ELSE '' END,
	CASE WHEN t.visible THEN coalesce((SELECT notice FROM quran_release_details q WHERE q.release_id=t.release_id),'') ELSE '' END,
	CASE WHEN t.visible THEN coalesce((SELECT json_extract(i.specification,'$.rights.attribution') FROM import_runs i WHERE i.release_id=t.release_id),'') ELSE '' END,
	CASE WHEN t.visible THEN coalesce((SELECT g.scholar||' · '||g.work||' · '||g.reference||' · '||g.assertion_revision||' ('||g.verification||')' FROM grade_assertions g WHERE g.passage_id=t.passage),'') ELSE '' END,
	CASE WHEN t.visible THEN coalesce(
		(SELECT group_concat(a.name,', ') FROM edition_contributors ec JOIN agents a ON a.id=ec.agent_id WHERE ec.edition_id=t.edition_id AND ec.role='editor'),
		(SELECT group_concat(a.name,', ') FROM writing_credits wc JOIN agents a ON a.id=wc.agent_id WHERE wc.version_id=t.id AND wc.role='editor'),'') ELSE '' END
FROM targets t JOIN passages p ON p.id=t.passage ORDER BY t.n;

-- name: dossier-external-targets
SELECT CAST(j.key AS INTEGER),x.id,x.source_id,x.url,x.language,x.description,x.verified_at,coalesce(a.name,''),x.kind,json_array(x.source_id,x.url,x.language,x.description,x.verified_at,coalesce(a.name,''),x.kind)
FROM json_each(?) j JOIN external_resources x ON x.id=json_extract(j.value,'$.external')
JOIN active_sources s ON s.id=x.source_id LEFT JOIN agents a ON a.id=x.agent_id
WHERE s.synthetic=0 AND s.status IN('link-only','conditional','approved')
AND (x.source_id<>'islamqa-info-links' OR s.status='link-only')
ORDER BY CAST(j.key AS INTEGER);

-- name: dossier-revision
SELECT r.slug,r.number,r.digest,r.created_at,r.authoring,d.synthetic,
	coalesce((SELECT action FROM dossier_reviews WHERE slug=r.slug AND revision=r.number ORDER BY id DESC LIMIT 1),'draft'),
	coalesce((SELECT action FROM dossier_publications WHERE slug=r.slug ORDER BY id DESC LIMIT 1),''),
	coalesce((SELECT revision FROM dossier_publications WHERE slug=r.slug ORDER BY id DESC LIMIT 1),0),
	coalesce((SELECT action FROM dossier_publications WHERE slug=r.slug AND revision=r.number ORDER BY id DESC LIMIT 1),''),
	coalesce(rv.reviewer,(SELECT reviewer FROM dossier_reviews ar WHERE NOT ?3 AND ar.slug=r.slug AND ar.revision=r.number AND ar.action<>'submit' ORDER BY ar.id DESC LIMIT 1),''),
	coalesce(rv.recorded_at,(SELECT recorded_at FROM dossier_reviews ar WHERE NOT ?3 AND ar.slug=r.slug AND ar.revision=r.number AND ar.action<>'submit' ORDER BY ar.id DESC LIMIT 1),''),
	coalesce(p.recorded_at,''),coalesce((SELECT findings FROM dossier_reviews ar WHERE NOT ?3 AND ar.slug=r.slug AND ar.revision=r.number AND ar.action<>'submit' ORDER BY ar.id DESC LIMIT 1),'')
FROM dossier_revisions r JOIN dossiers d ON d.slug=r.slug
LEFT JOIN dossier_public_revisions p ON p.slug=r.slug AND p.revision=r.number
LEFT JOIN dossier_reviews rv ON rv.id=p.review
WHERE r.slug=?1 AND r.number=CASE WHEN ?2=0 THEN
	CASE WHEN ?3 THEN coalesce((SELECT revision FROM dossier_current WHERE slug=?1),0)
	ELSE (SELECT max(number) FROM dossier_revisions WHERE slug=?1) END ELSE ?2 END
AND (NOT ?3 OR p.id IS NOT NULL);

-- name: dossier-bindings
SELECT b.section,b.position,coalesce(b.passage,0),coalesce(b.citation,''),coalesce(b.version,''),
	coalesce(b.external,''),coalesce(b.external_url,''),coalesce(b.external_stamp,''),coalesce(b.active_release,'')
FROM dossier_evidence b JOIN dossier_sections s ON s.slug=b.slug AND s.revision=b.revision AND s.id=b.section
WHERE b.slug=? AND b.revision=? ORDER BY s.position,b.position;

-- name: dossier-review-state
SELECT coalesce((SELECT action FROM dossier_reviews WHERE slug=?1 AND revision=?2 ORDER BY id DESC LIMIT 1),'draft'),
	coalesce((SELECT id FROM dossier_reviews WHERE slug=?1 AND revision=?2 ORDER BY id DESC LIMIT 1),0),
	EXISTS(SELECT 1 FROM dossier_publications WHERE slug=?1 AND revision=?2 AND action='publish'),
	coalesce((SELECT max(number) FROM dossier_revisions WHERE slug=?1),0);

-- name: dossier-public-card
SELECT p.slug,p.revision,p.digest,json_extract(r.authoring,'$.title'),coalesce(json_extract(r.authoring,'$.arabic_title'),''),
	json_extract(r.authoring,'$.language'),json_extract(r.authoring,'$.question'),json_extract(r.authoring,'$.editorial_author'),
	rv.reviewer,rv.recorded_at,p.recorded_at,json_extract(r.authoring,'$.topics'),d.synthetic,
	(SELECT count(*) FROM dossier_evidence b WHERE b.slug=p.slug AND b.revision=p.revision AND b.passage IS NOT NULL),
	(SELECT count(*) FROM dossier_evidence b WHERE b.slug=p.slug AND b.revision=p.revision AND b.external IS NOT NULL),
	EXISTS(SELECT 1 FROM dossier_evidence b WHERE b.slug=p.slug AND b.revision=p.revision AND (
		(b.passage IS NOT NULL AND (
			NOT EXISTS(SELECT 1 FROM permitted_versions v JOIN editions e ON e.id=v.edition_id WHERE v.id=b.version AND coalesce(e.active_release_id,'')=b.active_release) OR
			NOT EXISTS(SELECT 1 FROM permitted_passages x WHERE x.id=b.passage)))
		OR (b.external IS NOT NULL AND NOT EXISTS(
			SELECT 1 FROM external_resources x JOIN active_sources s ON s.id=x.source_id LEFT JOIN agents a ON a.id=x.agent_id WHERE x.id=b.external AND x.url=b.external_url
			AND b.external_stamp=json_array(x.source_id,x.url,x.language,x.description,x.verified_at,coalesce(a.name,''),x.kind)
			AND s.synthetic=0 AND s.status IN('link-only','conditional','approved') AND (x.source_id<>'islamqa-info-links' OR s.status='link-only')
		))
	))
FROM dossier_current p JOIN dossier_revisions r ON r.slug=p.slug AND r.number=p.revision
JOIN dossiers d ON d.slug=p.slug JOIN dossier_reviews rv ON rv.id=p.review
WHERE (:topic='' OR EXISTS(SELECT 1 FROM dossier_topics t WHERE t.slug=p.slug AND t.revision=p.revision AND t.topic=:topic))
AND (:lang='' OR json_extract(r.authoring,'$.language')=:lang)

-- name: dossier-public-matches
AND (
	(:term='' AND :source='' AND :edition='' AND :work='' AND :author='' AND :citation='')
	OR (:source='' AND :edition='' AND :work='' AND :author='' AND :citation='' AND :fts<>''
		AND p.id IN (SELECT rowid FROM dossier_fts WHERE dossier_fts MATCH :fts
		AND (:literal='' OR instr(original,:literal)>0)))
	OR EXISTS(
		SELECT 1 FROM dossier_evidence b
		JOIN permitted_versions v ON v.id=b.version
		JOIN permitted_passages pp ON pp.id=b.passage
		LEFT JOIN quran_verses q ON q.version_id=v.id
		LEFT JOIN hadith_entries he ON he.version_id=v.id
		WHERE b.slug=p.slug AND b.revision=p.revision
		AND v.source_index='allow' AND v.edition_index='allow' AND pp.component_index=1
		AND NOT EXISTS(SELECT 1 FROM hadith_components hc JOIN rights_grants hg ON hg.source_id=hc.source_id AND hg.edition_id IS NULL WHERE hc.passage_id=pp.id AND hg."index"<>'allow')
		AND (:source='' OR v.source_id=:source) AND (:edition='' OR v.edition_id=:edition)
		AND (:work='' OR v.work_id=:work) AND (:citation='' OR b.citation=:citation)
		AND (:author='' OR EXISTS(SELECT 1 FROM work_contributors wc WHERE wc.work_id=v.work_id AND wc.agent_id IN(:author,'scholar-'||:author))
			OR EXISTS(SELECT 1 FROM writing_credits wc WHERE wc.version_id=v.id AND wc.agent_id IN(:author,'scholar-'||:author)))
		AND (:term='' OR (:surah>0 AND q.surah=:surah AND (:first=0 OR q.ayah BETWEEN :first AND :last))
			OR (:collection<>'' AND he.collection_id=:collection AND EXISTS(
				SELECT 1 FROM hadith_numbers hn WHERE hn.version_id=v.id AND hn.normalized=:number AND (:scheme='' OR hn.scheme=:scheme)))
			OR (:citation<>'' AND b.citation=:citation)
			OR (:reference_only=0 AND (
				instr(lower(v.work_title),:term)>0 OR instr(lower(v.record_locator),:term)>0
				OR EXISTS(SELECT 1 FROM work_contributors wc JOIN agents a ON a.id=wc.agent_id WHERE wc.work_id=v.work_id AND instr(lower(a.name),:term)>0)
				OR EXISTS(SELECT 1 FROM writing_credits wc JOIN agents a ON a.id=wc.agent_id WHERE wc.version_id=v.id AND instr(lower(a.name),:term)>0)
				OR EXISTS(SELECT 1 FROM work_contributors wc JOIN agent_aliases a ON a.agent_id=wc.agent_id WHERE wc.work_id=v.work_id AND instr(lower(a.alias),:term)>0)
			)))
	)
	OR (:edition='' AND :work='' AND :citation='' AND EXISTS(
		SELECT 1 FROM dossier_evidence b JOIN external_resources x ON x.id=b.external AND x.url=b.external_url
		JOIN active_sources sx ON sx.id=x.source_id LEFT JOIN agents ax ON ax.id=x.agent_id
		WHERE b.slug=p.slug AND b.revision=p.revision AND sx.synthetic=0 AND sx.status IN('link-only','conditional','approved')
		AND (x.source_id<>'islamqa-info-links' OR sx.status='link-only')
		AND b.external_stamp=json_array(x.source_id,x.url,x.language,x.description,x.verified_at,coalesce(ax.name,''),x.kind)
		AND (:source='' OR x.source_id=:source) AND (:author='' OR x.agent_id IN(:author,'scholar-'||:author))
		AND (:term='' OR (:external<>'' AND x.source_id='islamqa-info-links'
			AND (x.id='islamqa-en-'||:external OR x.id='islamqa-ar-'||:external)
			AND (:external_lang='' OR x.language=:external_lang))
			OR (:reference_only=0 AND (instr(lower(x.id),:term)>0 OR instr(lower(x.description),:term)>0 OR instr(lower(coalesce(ax.name,'')),:term)>0)))
	))
)
ORDER BY CASE WHEN :sort='title' THEN json_extract(r.authoring,'$.title') END COLLATE NOCASE,
	p.id DESC LIMIT :limit OFFSET :offset;
