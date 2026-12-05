-- Shiapedia - Developed by lex0de (lex0de@tuta.com)
-- shiapedia/internal/store/dua.sql

-- name: dua-editions
SELECT d.collection_id,e.id,e.title,e.language,e.active_release_id,r.upstream_version,e.source_id,
	json_extract(i.specification,'$.dua_ingestion.coverage'),json_extract(i.specification,'$.dua_ingestion.notice'),count(*)
FROM dua_editions d JOIN editions e ON e.id=d.edition_id JOIN readable_versions v ON v.edition_id=e.id
JOIN source_revisions r ON r.id=v.revision_id JOIN import_runs i ON i.release_id=v.release_id GROUP BY e.id ORDER BY e.language,e.id;
-- name: dua-contents
SELECT c.id,c.arabic,c.english,c.number FROM dua_chapters c JOIN editions e ON e.active_release_id=c.release_id
WHERE e.id=? AND EXISTS(SELECT 1 FROM readable_versions v WHERE v.release_id=c.release_id) ORDER BY c.position;
-- name: dua-topics
SELECT DISTINCT dc.topic FROM dua_components dc JOIN permitted_passages p ON p.id=dc.passage_id JOIN readable_versions v ON v.id=p.version_id
WHERE dc.role='context' ORDER BY dc.topic;
-- name: dua-root-chapter
SELECT version_id FROM dua_entries WHERE release_id=(SELECT active_release_id FROM editions WHERE id=:edition) AND chapter_id=:chapter
-- name: dua-root-record
SELECT id FROM document_versions WHERE document_id=:document AND (:version='' OR id=:version)
-- name: dua-root-topic
SELECT DISTINCT p.version_id FROM dua_components dc JOIN permitted_passages p ON p.id=dc.passage_id WHERE dc.topic=:topic AND dc.role='context' AND (:daily=0 OR dc.origin='source')
-- name: dua-root-daily
SELECT DISTINCT coalesce(ar.id,v.id)
FROM dua_components dc JOIN permitted_passages p ON p.id=dc.passage_id JOIN readable_versions v ON v.id=p.version_id
LEFT JOIN dua_mappings m ON m.version_id=v.id LEFT JOIN readable_versions ar ON ar.id=m.target_version
WHERE dc.topic=:topic AND dc.role='context' AND dc.origin='source'
-- name: dua-reading
, candidates AS MATERIALIZED (
	SELECT e.version_id,e.release_id,e.edition_id,e.position FROM selected CROSS JOIN dua_entries e ON e.version_id=selected.version_id CROSS JOIN permitted_versions v ON v.id=e.version_id
	WHERE (:collection='' OR e.collection_id=:collection) AND (:edition='' OR e.edition_id=:edition) AND (:chapter='' OR e.chapter_id=:chapter)
	AND (:document='' OR v.document_id=:document)
	AND ((:version='' AND v.release_id=(SELECT active_release_id FROM editions WHERE id=v.edition_id)) OR v.id=:version)
	AND (:include_links=1 OR :mode='combined' OR (:mode='arabic' AND v.edition_language='ar') OR (:mode='english' AND v.edition_language='en') OR (:mode='persian' AND v.edition_language='fa'))
	ORDER BY e.edition_id,e.position LIMIT (:page_limit+1) OFFSET :offset
), roots AS MATERIALIZED (SELECT * FROM candidates ORDER BY edition_id,position LIMIT :page_limit), links AS (
	SELECT version_id FROM roots
	UNION SELECT m.target_version FROM roots r JOIN dua_mappings m ON m.version_id=r.version_id WHERE :include_links=1
	UNION SELECT m.version_id FROM roots r JOIN dua_mappings m ON m.target_version=r.version_id WHERE :include_links=1
	UNION SELECT b.version_id FROM roots r JOIN dua_mappings a ON a.version_id=r.version_id JOIN permitted_versions ar ON ar.id=a.target_version JOIN dua_mappings b ON b.target_version=ar.id WHERE :include_links=1
)
SELECT v.document_id,v.id,v.edition_id,json_extract(i.specification,'$.title'),v.edition_language,v.source_id,v.record_locator,rev.upstream_version,
	c.id,c.arabic,c.english,e.position,json_extract(e.original_record,'$.attribution_kind'),
	json_extract(i.specification,'$.dua_ingestion.notice'),json_extract(i.specification,'$.provider'),
	coalesce((SELECT group_concat(value, ', ') FROM json_each(i.specification,'$.authors')),''),
	coalesce(json_extract(i.specification,'$.dua_ingestion.transliteration_credit'),(SELECT group_concat(value, ', ') FROM json_each(i.specification,'$.translators')),''),
	v.source_url,p.original,dc.evidence,p.component_export AND v.can_export,
	coalesce(target.document_id,''),coalesce(target.id,''),rr.id IS NOT NULL,
	coalesce(prev.document_id,''),coalesce(prev.id,''),coalesce(nxt.document_id,''),coalesce(nxt.id,''),
 EXISTS(SELECT 1 FROM candidates LIMIT 1 OFFSET :page_limit),e.collection_id
FROM links l JOIN permitted_versions v ON v.id=l.version_id JOIN dua_entries e ON e.version_id=v.id
JOIN dua_chapters c ON c.release_id=e.release_id AND c.id=e.chapter_id JOIN import_runs i ON i.release_id=e.release_id
JOIN source_revisions rev ON rev.id=v.revision_id JOIN permitted_passages p ON p.version_id=v.id JOIN dua_components dc ON dc.passage_id=p.id
LEFT JOIN dua_reference_reviews rr ON rr.id=(SELECT rr2.id FROM dua_reference_reviews rr2 WHERE rr2.passage_id=p.id ORDER BY rr2.id DESC LIMIT 1)
LEFT JOIN permitted_versions target ON target.id=coalesce(rr.target_version,json_extract(dc.evidence,'$.dua.target')) AND target.kind IN('quran','hadith')
LEFT JOIN dua_entries pe ON :document!='' AND pe.release_id=e.release_id AND pe.position=e.position-1 LEFT JOIN permitted_versions prev ON prev.id=pe.version_id
LEFT JOIN dua_entries ne ON :document!='' AND ne.release_id=e.release_id AND ne.position=e.position+1 LEFT JOIN permitted_versions nxt ON nxt.id=ne.version_id
WHERE (:daily=0 OR dc.role!='repetition' OR dc.topic=:topic) AND (:mode='combined' OR (:mode='arabic' AND v.edition_language='ar') OR (:mode='english' AND v.edition_language='en') OR (:mode='persian' AND v.edition_language='fa'))
ORDER BY e.position,CASE v.edition_language WHEN 'ar' THEN 0 WHEN 'ar-Latn' THEN 1 ELSE 2 END,v.edition_id,v.id,p.ordinal;
