-- Shiapedia - Developed by lex0de (lex0de@tuta.com)
-- shiapedia/internal/store/books.sql

-- name: book-catalogue
SELECT w.id,w.title,b.arabic,b.subject,b.evidence,
	coalesce((SELECT group_concat(DISTINCT a.name) FROM work_contributors wc JOIN agents a ON a.id=wc.agent_id WHERE wc.work_id=w.id AND wc.role='author'),''),
	EXISTS(SELECT 1 FROM readable_versions v WHERE v.work_id=w.id AND v.kind='book'),
	EXISTS(SELECT 1 FROM work_contributors wc JOIN person_roles pr ON pr.agent_id=wc.agent_id WHERE wc.work_id=w.id)
FROM book_titles b JOIN works w ON w.id=b.work_id
WHERE (EXISTS(SELECT 1 FROM work_contributors wc JOIN person_roles pr ON pr.agent_id=wc.agent_id WHERE wc.work_id=w.id) OR EXISTS(SELECT 1 FROM readable_versions v WHERE v.work_id=w.id)) AND (?='' OR w.id=?) AND (?='' OR EXISTS(SELECT 1 FROM work_contributors wc WHERE wc.work_id=w.id AND wc.agent_id=? AND wc.role='author'))
ORDER BY w.title LIMIT 500;
-- name: book-editions
SELECT e.id,e.title,e.language,e.source_id,r.upstream_version,
	(SELECT count(*) FROM book_volumes WHERE release_id=e.active_release_id),
	(SELECT count(*) FROM readable_versions v WHERE v.release_id=e.active_release_id),
	ir.specification
FROM editions e JOIN edition_releases er ON er.id=e.active_release_id
JOIN source_revisions r ON r.id=er.revision_id JOIN import_runs ir ON ir.release_id=er.id
WHERE e.work_id=? AND EXISTS(SELECT 1 FROM readable_versions v WHERE v.release_id=e.active_release_id AND v.kind='book')
ORDER BY e.language,e.title;
-- name: book-sections
WITH RECURSIVE outline(id,parent,title,position,depth) AS (
	SELECT id,parent,title,position,0 FROM book_sections WHERE release_id=?1 AND parent IS NULL
	UNION ALL
	SELECT s.id,s.parent,s.title,s.position,o.depth+1 FROM book_sections s JOIN outline o ON s.parent=o.id WHERE s.release_id=?1 AND o.depth<16
)
SELECT id,coalesce(parent,''),title,depth FROM outline ORDER BY position;
-- name: book-root-edition
SELECT b.version_id,b.position FROM book_entries b JOIN permitted_versions v ON v.id=b.version_id
WHERE b.release_id=(SELECT active_release_id FROM editions WHERE id=:edition) AND b.position>:after ORDER BY b.position LIMIT 21
-- name: book-root-volume
SELECT b.version_id,b.position FROM book_entries b JOIN permitted_versions v ON v.id=b.version_id
WHERE b.release_id=(SELECT active_release_id FROM editions WHERE id=:edition) AND b.volume=:volume AND b.position>:after ORDER BY b.position LIMIT 21
-- name: book-root-section
SELECT b.version_id,b.position FROM book_entries b JOIN permitted_versions v ON v.id=b.version_id
WHERE b.release_id=(SELECT active_release_id FROM editions WHERE id=:edition) AND b.section=:section AND b.position>:after ORDER BY b.position LIMIT 21
-- name: book-root-page
SELECT b.version_id,b.position FROM book_entries b JOIN permitted_versions v ON v.id=b.version_id
WHERE b.release_id=(SELECT active_release_id FROM editions WHERE id=:edition) AND b.volume=:volume AND b.basis=:basis AND b.page=:page AND b.position>:after ORDER BY b.position LIMIT 21
-- name: book-root-passage
SELECT b.version_id,b.position FROM document_versions v JOIN book_entries b ON b.version_id=v.id JOIN permitted_versions pv ON pv.id=v.id
WHERE v.document_id=:document AND v.edition_id=:edition
AND ((:version='' AND v.release_id=(SELECT active_release_id FROM editions WHERE id=:edition)) OR v.id=:version)
-- name: book-reading
, chosen AS (SELECT version_id,position FROM roots ORDER BY position LIMIT 20), links AS (
	SELECT version_id,position,0 AS parallel FROM chosen
	UNION
	SELECT pr.target_version,c.position,1 FROM chosen c JOIN permitted_passages p ON p.version_id=c.version_id
	JOIN passage_relationships pr ON pr.passage_id=p.id AND pr.kind='translation' WHERE :parallel=1
	UNION
	SELECT v.id,c.position,1 FROM chosen c JOIN passage_relationships pr ON pr.target_version=c.version_id AND pr.kind='translation'
	JOIN permitted_passages p ON p.id=pr.passage_id JOIN permitted_versions v ON v.id=p.version_id WHERE :parallel=1
)
SELECT v.work_id,v.work_title,v.edition_id,v.document_id,v.id,v.edition_title,v.edition_language,v.source_id,v.source_url,v.record_locator,
	r.upstream_version,b.volume,b.page,b.basis,b.section,cs.title,b.position,b.first_line,b.last_line,
	ir.specification,p.ordinal,p.original,p.role,p.component_export AND v.can_export,
	coalesce(pr.kind,''),coalesce(pr.state,''),
	coalesce((SELECT '/documents/'||target.document_id||'/versions/'||target.id FROM permitted_versions target WHERE target.id=pr.target_version),''),
	coalesce(pr.external_url,''),coalesce(pr.evidence,''),
	(SELECT max(position) FROM chosen), (SELECT count(*) FROM roots)>20,
	coalesce((SELECT '/books/'||adj.work_id||'/'||adj.edition_id||'/passages/'||adj.document_id||'?version='||adj.id FROM book_entries neighbor CROSS JOIN permitted_versions adj ON adj.id=neighbor.version_id WHERE :document<>'' AND neighbor.release_id=b.release_id AND neighbor.position=b.position-1),''),
	coalesce((SELECT '/books/'||adj.work_id||'/'||adj.edition_id||'/passages/'||adj.document_id||'?version='||adj.id FROM book_entries neighbor CROSS JOIN permitted_versions adj ON adj.id=neighbor.version_id WHERE :document<>'' AND neighbor.release_id=b.release_id AND neighbor.position=b.position+1),'')
FROM links l CROSS JOIN permitted_versions v ON v.id=l.version_id
JOIN book_entries b ON b.version_id=v.id JOIN book_sections cs ON cs.release_id=b.release_id AND cs.id=b.section
JOIN import_runs ir ON ir.release_id=b.release_id JOIN source_revisions r ON r.id=v.revision_id
JOIN permitted_passages p ON p.version_id=v.id
LEFT JOIN passage_relationships pr ON pr.passage_id=p.id AND pr.kind<>'translation'

ORDER BY l.position,l.parallel,v.id,p.ordinal;
-- name: book-page-editions
SELECT DISTINCT v.edition_id,v.edition_title,v.edition_language
FROM book_entries b JOIN readable_versions v ON v.id=b.version_id
WHERE v.work_id=? AND (?='' OR v.edition_id=?) AND b.volume=? AND b.page=? AND b.basis='print'
ORDER BY v.edition_title LIMIT 100;
-- name: book-section-editions
SELECT DISTINCT v.edition_id,v.edition_title,v.edition_language
FROM book_entries b JOIN readable_versions v ON v.id=b.version_id
WHERE v.work_id=? AND (?='' OR v.edition_id=?) AND b.section=?
ORDER BY v.edition_title LIMIT 100;
