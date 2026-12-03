-- Salafipedia - Developed by lex0de (lex0de@tuta.com)
-- salafipedia/internal/store/quran.sql

-- name: import-insert
INSERT INTO import_runs(id,source_id,edition_id,upstream_version,artifact_hash,artifact_bytes,parser_version,registry_hash,specification,state,created_at,report,report_hash,synthetic) VALUES(?,?,?,?,?,?,?,?,?,'staging',?,'','',?);
-- name: registry-current-snapshot
SELECT original FROM registry_snapshots WHERE sha256=?;
-- name: import-find-identity
SELECT id FROM import_runs WHERE source_id=? AND artifact_hash=? AND parser_version=? AND specification=? AND state IN('awaiting-review','approved','published') ORDER BY created_at LIMIT 1;
-- name: import-run
SELECT id,source_id,edition_id,upstream_version,artifact_hash,artifact_bytes,parser_version,registry_hash,specification,state,created_at,report,report_hash,synthetic,coalesce(release_id,''),front_matter FROM import_runs WHERE id=?;
-- name: import-list
SELECT id,state,source_id,report_hash FROM import_runs ORDER BY created_at DESC,id LIMIT 100;
-- name: import-active-specification
SELECT ir.specification FROM import_runs ir JOIN editions e ON e.active_release_id=ir.release_id WHERE ir.edition_id=? AND ir.state='published' LIMIT 1;
-- name: quran-synthetic-source
INSERT INTO sources(id,status,enabled,synthetic,public_metadata) VALUES(?,'approved',1,1,?) ON CONFLICT(id) DO NOTHING;
-- name: import-finish
UPDATE import_runs SET state=?,report=?,report_hash=?,front_matter=? WHERE id=? AND state='staging';
-- name: stage-insert
INSERT INTO staged_quran VALUES(?,?,?,?,?,?,?,?);
-- name: stage-read
SELECT surah,ayah,original,header,notes,upstream_id,record_hash FROM staged_quran WHERE run_id=? ORDER BY surah,ayah;
-- name: import-review
INSERT INTO import_reviews(run_id,report_hash,reviewer,reviewed_at,publication_authorized,synthetic,attestation) VALUES(?,?,?,?,1,?,?) RETURNING id;
-- name: import-approve
UPDATE import_runs SET state='approved' WHERE id=? AND state='awaiting-review';
-- name: import-approved
SELECT id FROM import_reviews WHERE run_id=? AND report_hash=? AND synthetic=? AND publication_authorized=1 ORDER BY id DESC LIMIT 1;
-- name: import-published
UPDATE import_runs SET state='published',release_id=? WHERE id=? AND state='approved';
-- name: admission-insert
INSERT INTO release_admissions VALUES(?,?,?,?);
-- name: source-publish
UPDATE sources SET status='approved',enabled=1 WHERE id=? AND synthetic=?;
-- name: source-check
INSERT INTO source_checks VALUES(?,?,?,?) ON CONFLICT(source_id) DO UPDATE SET version=excluded.version,checked_at=excluded.checked_at,valid_until=excluded.valid_until;
-- name: source-check-read
SELECT version,checked_at,valid_until FROM source_checks WHERE source_id=?;
-- name: quran-work
INSERT INTO works VALUES(?,?, 'quran') ON CONFLICT(id) DO NOTHING;
-- name: quran-edition
INSERT INTO editions(id,work_id,source_id,title,language,statement) VALUES(?,?,?,?,?,?) ON CONFLICT(id) DO NOTHING;
-- name: quran-conventions
INSERT INTO quran_edition_conventions VALUES(?,'hafs-6236',?,?,?,?) ON CONFLICT(edition_id) DO NOTHING;
-- name: quran-compatibility
SELECT e.source_id,e.language,c.role,c.scheme FROM editions e JOIN quran_edition_conventions c ON c.edition_id=e.id WHERE e.id=?;
-- name: quran-agent
INSERT INTO agents VALUES(?,?,?) ON CONFLICT(id) DO NOTHING;
-- name: quran-translator
INSERT INTO edition_contributors VALUES(?,?,'translator') ON CONFLICT DO NOTHING;
-- name: quran-verse-insert
INSERT INTO quran_verses VALUES(?,?,'hafs-6236',?,?,?);
-- name: quran-link-editions
INSERT INTO quran_edition_links SELECT c.edition_id,a.edition_id,c.role,'Independent complete Hafs keyspace validation; exact report approvals retained per release' FROM quran_edition_conventions c JOIN quran_edition_conventions a ON a.scheme=c.scheme AND a.role='arabic' JOIN editions ce ON ce.id=c.edition_id AND ce.active_release_id IS NOT NULL JOIN editions ae ON ae.id=a.edition_id AND ae.active_release_id IS NOT NULL WHERE c.role IN('translation','transliteration') ON CONFLICT DO NOTHING;
-- name: quran-edition-selection
SELECT e.id,e.title,e.language,c.role,rev.upstream_version,r.id,e.source_id,c.requires_current,coalesce(sc.checked_at,''),coalesce(sc.valid_until,''),d.notice FROM editions e JOIN quran_edition_conventions c ON c.edition_id=e.id JOIN edition_releases r ON r.edition_id=e.id JOIN quran_release_details d ON d.release_id=r.id JOIN source_revisions rev ON rev.id=r.revision_id LEFT JOIN source_checks sc ON sc.source_id=e.source_id WHERE e.id=? AND r.id=? AND EXISTS(SELECT 1 FROM permitted_versions v WHERE v.release_id=r.id);
-- name: quran-document
INSERT INTO documents VALUES(?,?,?) ON CONFLICT(id) DO NOTHING;
-- name: quran-artifact
INSERT INTO artifacts VALUES(?,?,?,?,?,?,?);
-- name: quran-revision
INSERT INTO source_revisions VALUES(?,?,?,?,?);
-- name: quran-grant-remove
DELETE FROM rights_grants WHERE edition_id=?;
-- name: quran-grant
INSERT INTO rights_grants(source_id,edition_id,fetch,store,"index",display,export,redistribute,evidence) VALUES(?,?,?,?,?,?,?,?,?);
-- name: quran-passage
INSERT INTO passages(version_id,source_key,ordinal,language,original,sha256) VALUES(?,?,?,?,?,?) RETURNING id;
-- name: quran-role
INSERT INTO passage_roles VALUES(?,?);
-- name: quran-header
INSERT INTO quran_headers VALUES(?,?,?,?);
-- name: quran-details
INSERT INTO quran_release_details VALUES(?,?,?,?);
-- name: generation-advance
UPDATE library_state SET generation=generation+1 WHERE id=1;
-- name: rebuild-original-clear
INSERT INTO original_fts(original_fts) VALUES('delete-all');
-- name: rebuild-normal-clear
INSERT INTO normalized_fts(normalized_fts) VALUES('delete-all');
-- name: rebuild-projection-clear
DELETE FROM search_projections;
-- name: rebuild-alias-save
CREATE TEMP TABLE rebuild_aliases AS SELECT passage_id,aliases FROM search_projections;
-- name: rebuild-alias-drop
DROP TABLE temp.rebuild_aliases;
-- name: rebuild-eligible
SELECT p.id,p.original,coalesce(sp.aliases,'') FROM permitted_passages p JOIN readable_versions v ON v.id=p.version_id LEFT JOIN temp.rebuild_aliases sp ON sp.passage_id=p.id WHERE v.source_index='allow' AND v.edition_index='allow' AND p.component_index=1
AND NOT EXISTS(SELECT 1 FROM hadith_components h JOIN rights_grants g ON g.source_id=h.source_id AND g.edition_id IS NULL
	WHERE h.passage_id=p.id AND g."index"<>'allow') ORDER BY p.id;
-- name: quran-active-records
SELECT q.surah,q.ayah,p.original,coalesce((SELECT group_concat(original,char(0)) FROM (SELECT original FROM passages p2 WHERE p2.version_id=v.id AND p2.ordinal>0 ORDER BY p2.ordinal)),''),coalesce(h.original,'') FROM quran_verses q JOIN document_versions v ON v.id=q.version_id JOIN editions e ON e.active_release_id=v.release_id JOIN passages p ON p.version_id=v.id AND p.ordinal=0 LEFT JOIN quran_headers h ON h.release_id=q.release_id AND h.surah=q.surah AND q.ayah=1 WHERE v.edition_id=? ORDER BY q.surah,q.ayah;
-- name: quran-editions
SELECT e.id,e.title,e.language,c.role,rev.upstream_version,r.id,e.source_id,c.requires_current,coalesce(sc.checked_at,''),coalesce(sc.valid_until,''),c.notice FROM editions e JOIN quran_edition_conventions c ON c.edition_id=e.id JOIN edition_releases r ON r.id=e.active_release_id JOIN source_revisions rev ON rev.id=r.revision_id LEFT JOIN source_checks sc ON sc.source_id=e.source_id
WHERE (c.requires_current=0 OR sc.version=rev.upstream_version
	AND sc.valid_until>strftime('%Y-%m-%dT%H:%M:%SZ','now')
	AND NOT EXISTS(SELECT 1 FROM restore_provider_rechecks pending WHERE pending.source_id=e.source_id))
	AND EXISTS(SELECT 1 FROM readable_versions v WHERE v.release_id=r.id) ORDER BY c.role,e.id;
-- name: quran-read
SELECT q.surah,q.ayah,v.document_id,v.id,v.edition_id,v.edition_title,v.edition_language,v.source_id,v.source_url,v.release_id,v.record_locator,v.can_export,v.synthetic,rev.upstream_version,c.role,d.notice,d.front_matter,d.conventions,p.ordinal,p.original,p.language,coalesce(pr.role,'verse'),coalesce(h.original,''),coalesce((SELECT group_concat(value, ', ') FROM json_each((SELECT specification FROM import_runs WHERE id=(SELECT run_id FROM release_admissions WHERE release_id=v.release_id)),'$.translators')),'')
FROM quran_verses q JOIN permitted_versions v ON v.id=q.version_id JOIN source_revisions rev ON rev.id=v.revision_id JOIN quran_edition_conventions c ON c.edition_id=v.edition_id JOIN quran_release_details d ON d.release_id=v.release_id JOIN passages p ON p.version_id=v.id LEFT JOIN passage_roles pr ON pr.passage_id=p.id LEFT JOIN quran_headers h ON h.release_id=v.release_id AND h.surah=q.surah AND q.ayah=1
WHERE q.surah=? AND q.ayah BETWEEN ? AND ? AND v.edition_id=? AND v.release_id=? ORDER BY q.ayah,p.ordinal;
-- name: quran-find-release
SELECT r.id FROM edition_releases r WHERE r.id=? AND r.edition_id=? AND EXISTS(SELECT 1 FROM permitted_versions v WHERE v.release_id=r.id) LIMIT 1;
-- name: document-passages
SELECT p.original,p.language,p.role FROM permitted_passages p JOIN permitted_versions v ON v.id=p.version_id WHERE v.id=? ORDER BY p.ordinal;
-- name: document-export
SELECT v.can_export AND NOT EXISTS(SELECT 1 FROM permitted_passages p WHERE p.version_id=v.id AND p.component_export=0) FROM permitted_versions v WHERE id=?;
-- name: document-quran-key
SELECT q.surah,q.ayah,q.release_id,coalesce((SELECT group_concat(value, ', ') FROM json_each(ir.specification,'$.translators')),'') FROM quran_verses q JOIN import_runs ir ON ir.release_id=q.release_id WHERE q.version_id=?;
-- name: document-details
SELECT r.upstream_version,coalesce(d.notice,''),coalesce(d.front_matter,'') FROM document_versions v JOIN source_revisions r ON r.id=v.revision_id LEFT JOIN quran_release_details d ON d.release_id=v.release_id WHERE v.id=?;
-- name: source-runtime
WITH counts AS MATERIALIZED (SELECT source_id,count(*) AS total FROM readable_versions GROUP BY source_id)
SELECT s.id,s.status,s.enabled,coalesce(c.total,0) FROM sources s LEFT JOIN counts c ON c.source_id=s.id;
-- name: backup-artifacts
SELECT ir.artifact_hash,ir.artifact_bytes,g.store FROM import_runs ir JOIN rights_grants g ON g.source_id=ir.source_id AND g.edition_id IS NULL GROUP BY ir.artifact_hash,ir.artifact_bytes,g.store;
-- name: quran-verify-releases
SELECT ir.id,ir.state,ir.artifact_hash,ir.artifact_bytes,ir.report,ir.report_hash,ir.release_id FROM import_runs ir WHERE ir.state='published' AND ir.parser_version LIKE 'quran-%';
-- name: quran-verify-records
SELECT q.surah,q.ayah,p.original,coalesce(h.original,''),coalesce((SELECT json_group_array(original) FROM (SELECT original FROM passages p2 WHERE p2.version_id=q.version_id AND p2.ordinal>0 ORDER BY p2.ordinal)), '[]'),q.upstream_id
FROM quran_verses q JOIN passages p ON p.version_id=q.version_id AND p.ordinal=0 LEFT JOIN quran_headers h ON h.release_id=q.release_id AND h.surah=q.surah AND q.ayah=1 WHERE q.release_id=? ORDER BY q.surah,q.ayah;
-- name: quran-verify-headers
SELECT original,sha256 FROM quran_headers;
