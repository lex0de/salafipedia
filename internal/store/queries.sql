-- Salafipedia - Developed by lex0de (lex0de@tuta.com)
-- salafipedia/internal/store/queries.sql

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
UPDATE sources SET enabled=0 WHERE synthetic=0;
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
-- name: search-normalized
SELECT v.document_id,v.id,v.title,v.work_title,v.edition_id,v.edition_title,v.edition_language,v.edition_statement,v.source_id,v.record_locator,v.source_url,v.synthetic,
CASE WHEN v.kind IN('article','fatwa') THEN
	(SELECT group_concat(name,', ') FROM (SELECT a.name FROM writing_credits wc JOIN agents a ON a.id=wc.agent_id WHERE wc.version_id=v.id AND wc.role IN('author','institution','speaker') ORDER BY wc.position))
ELSE (SELECT group_concat(a.name,', ') FROM work_contributors wc JOIN agents a ON a.id=wc.agent_id WHERE wc.work_id=v.work_id AND wc.role='author') END,
(SELECT group_concat(a.name,', ') FROM edition_contributors ec JOIN agents a ON a.id=ec.agent_id WHERE ec.edition_id=v.edition_id AND ec.role='translator'),
p.original,p.language,c.id,min(p.ordinal),CASE WHEN v.kind='dua' AND p.role='context' THEN (SELECT dc.origin||' context' FROM dua_components dc WHERE dc.passage_id=p.id) WHEN v.kind IN('fatwa','article') THEN p.role||' · '||(SELECT we.resource_type FROM writing_entries we WHERE we.version_id=v.id)
ELSE p.role END,coalesce((SELECT group_concat(ga.scholar||': '||gp.original||' ['||ga.reference||'; '||ga.verification||']', '; ') FROM grade_assertions ga JOIN permitted_passages gp ON gp.id=ga.passage_id WHERE gp.version_id=v.id),'')
FROM normalized_fts JOIN permitted_passages p ON p.id=normalized_fts.rowid JOIN readable_versions v ON v.id=p.version_id JOIN citations c ON c.version_id=v.id
WHERE normalized_fts MATCH ? AND v.source_index='allow' AND v.edition_index='allow' AND v.document_id>?
AND (?='' OR v.edition_id=?) AND (?='' OR v.kind=?)
AND p.component_index=1
AND (?='' OR p.language=?)
AND (?='' OR EXISTS(SELECT 1 FROM hadith_entries he WHERE he.version_id=v.id AND he.collection_id=? UNION ALL SELECT 1 FROM dua_entries de WHERE de.version_id=v.id AND de.collection_id=?))
AND (?='' OR EXISTS(SELECT 1 FROM hadith_entries he WHERE he.version_id=v.id AND he.book_id=?))
AND (?='' OR EXISTS(SELECT 1 FROM hadith_entries he WHERE he.version_id=v.id AND he.chapter_id=? UNION ALL SELECT 1 FROM dua_entries de WHERE de.version_id=v.id AND de.chapter_id=?))
AND (?='' OR EXISTS(SELECT 1 FROM dua_components dc JOIN permitted_passages dp ON dp.id=dc.passage_id WHERE dp.version_id=v.id AND dc.role='context' AND dc.topic=? AND dp.component_index=1))
AND (?='' OR EXISTS(SELECT 1 FROM permitted_passages np WHERE np.version_id=v.id AND np.role='narrator' AND np.component_index=1 AND np.original=?))
AND (?='' OR EXISTS(SELECT 1 FROM grade_assertions ga JOIN permitted_passages gp ON gp.id=ga.passage_id WHERE gp.version_id=v.id AND ga.scholar=? AND ga.verification='verified' AND gp.component_index=1 AND (?='' OR gp.original=?)))
AND (?='' OR EXISTS(SELECT 1 FROM work_contributors wc WHERE wc.work_id=v.work_id AND wc.agent_id='scholar-'||? AND wc.role='author') OR EXISTS(SELECT 1 FROM writing_credits wc WHERE wc.version_id=v.id AND wc.agent_id='scholar-'||? AND wc.role IN('author','speaker')))
AND (?='' OR v.work_id=?)
AND (?='' OR EXISTS(SELECT 1 FROM book_titles bt WHERE bt.work_id=v.work_id AND bt.subject=?) OR EXISTS(SELECT 1 FROM writing_subjects t WHERE t.version_id=v.id AND t.topic_id=?))
AND (?='' OR EXISTS(SELECT 1 FROM book_entries b WHERE b.version_id=v.id AND b.volume=?))
AND (?='' OR EXISTS(SELECT 1 FROM book_entries b WHERE b.version_id=v.id AND b.section=?))
AND (?='' OR v.source_id=?)
AND (?='' OR EXISTS(SELECT 1 FROM writing_credits wc WHERE wc.version_id=v.id AND wc.agent_id=? AND wc.role='institution'))
AND (?='' OR EXISTS(SELECT 1 FROM writing_entries we WHERE we.version_id=v.id AND we.resource_type=?))
AND (?='' OR v.kind='fatwa' AND p.role=?)
GROUP BY v.document_id ORDER BY v.document_id LIMIT ?;
-- name: search-exact
SELECT v.document_id,v.id,v.title,v.work_title,v.edition_id,v.edition_title,v.edition_language,v.edition_statement,v.source_id,v.record_locator,v.source_url,v.synthetic,
CASE WHEN v.kind IN('article','fatwa') THEN
	(SELECT group_concat(name,', ') FROM (SELECT a.name FROM writing_credits wc JOIN agents a ON a.id=wc.agent_id WHERE wc.version_id=v.id AND wc.role IN('author','institution','speaker') ORDER BY wc.position))
ELSE (SELECT group_concat(a.name,', ') FROM work_contributors wc JOIN agents a ON a.id=wc.agent_id WHERE wc.work_id=v.work_id AND wc.role='author') END,
(SELECT group_concat(a.name,', ') FROM edition_contributors ec JOIN agents a ON a.id=ec.agent_id WHERE ec.edition_id=v.edition_id AND ec.role='translator'),
p.original,p.language,c.id,min(p.ordinal),CASE WHEN v.kind='dua' AND p.role='context' THEN (SELECT dc.origin||' context' FROM dua_components dc WHERE dc.passage_id=p.id) WHEN v.kind IN('fatwa','article') THEN p.role||' · '||(SELECT we.resource_type FROM writing_entries we WHERE we.version_id=v.id)
ELSE p.role END,coalesce((SELECT group_concat(ga.scholar||': '||gp.original||' ['||ga.reference||'; '||ga.verification||']', '; ') FROM grade_assertions ga JOIN permitted_passages gp ON gp.id=ga.passage_id WHERE gp.version_id=v.id),'')
FROM original_fts JOIN permitted_passages p ON p.id=original_fts.rowid JOIN readable_versions v ON v.id=p.version_id JOIN citations c ON c.version_id=v.id
WHERE original_fts MATCH ? AND instr(p.original,?)>0 AND v.source_index='allow' AND v.edition_index='allow' AND v.document_id>?
AND (?='' OR v.edition_id=?) AND (?='' OR v.kind=?)
AND p.component_index=1
AND (?='' OR p.language=?)
AND (?='' OR EXISTS(SELECT 1 FROM hadith_entries he WHERE he.version_id=v.id AND he.collection_id=? UNION ALL SELECT 1 FROM dua_entries de WHERE de.version_id=v.id AND de.collection_id=?))
AND (?='' OR EXISTS(SELECT 1 FROM hadith_entries he WHERE he.version_id=v.id AND he.book_id=?))
AND (?='' OR EXISTS(SELECT 1 FROM hadith_entries he WHERE he.version_id=v.id AND he.chapter_id=? UNION ALL SELECT 1 FROM dua_entries de WHERE de.version_id=v.id AND de.chapter_id=?))
AND (?='' OR EXISTS(SELECT 1 FROM dua_components dc JOIN permitted_passages dp ON dp.id=dc.passage_id WHERE dp.version_id=v.id AND dc.role='context' AND dc.topic=? AND dp.component_index=1))
AND (?='' OR EXISTS(SELECT 1 FROM permitted_passages np WHERE np.version_id=v.id AND np.role='narrator' AND np.component_index=1 AND np.original=?))
AND (?='' OR EXISTS(SELECT 1 FROM grade_assertions ga JOIN permitted_passages gp ON gp.id=ga.passage_id WHERE gp.version_id=v.id AND ga.scholar=? AND ga.verification='verified' AND gp.component_index=1 AND (?='' OR gp.original=?)))
AND (?='' OR EXISTS(SELECT 1 FROM work_contributors wc WHERE wc.work_id=v.work_id AND wc.agent_id='scholar-'||? AND wc.role='author') OR EXISTS(SELECT 1 FROM writing_credits wc WHERE wc.version_id=v.id AND wc.agent_id='scholar-'||? AND wc.role IN('author','speaker')))
AND (?='' OR v.work_id=?)
AND (?='' OR EXISTS(SELECT 1 FROM book_titles bt WHERE bt.work_id=v.work_id AND bt.subject=?) OR EXISTS(SELECT 1 FROM writing_subjects t WHERE t.version_id=v.id AND t.topic_id=?))
AND (?='' OR EXISTS(SELECT 1 FROM book_entries b WHERE b.version_id=v.id AND b.volume=?))
AND (?='' OR EXISTS(SELECT 1 FROM book_entries b WHERE b.version_id=v.id AND b.section=?))
AND (?='' OR v.source_id=?)
AND (?='' OR EXISTS(SELECT 1 FROM writing_credits wc WHERE wc.version_id=v.id AND wc.agent_id=? AND wc.role='institution'))
AND (?='' OR EXISTS(SELECT 1 FROM writing_entries we WHERE we.version_id=v.id AND we.resource_type=?))
AND (?='' OR v.kind='fatwa' AND p.role=?)
GROUP BY v.document_id ORDER BY v.document_id LIMIT ?;
-- name: fixture-source-list
SELECT public_metadata FROM sources WHERE synthetic=1 ORDER BY id;
