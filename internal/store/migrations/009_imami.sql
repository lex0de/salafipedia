-- Shiapedia - Developed by lex0de (lex0de@tuta.com)
-- shiapedia/internal/store/migrations/009_imami.sql

-- Editorial collection membership is separate from rights and source admission.
CREATE TABLE source_traditions (
	source_id TEXT PRIMARY KEY REFERENCES sources(id),
	tradition TEXT NOT NULL CHECK(tradition IN ('shared','imami','comparative')),
	evidence TEXT NOT NULL
) STRICT;

CREATE TABLE person_roles (
	agent_id TEXT NOT NULL REFERENCES agents(id),
	role TEXT NOT NULL CHECK(role IN ('prophet','ahl-al-bayt','imam','scholar','marja')),
	position INTEGER NOT NULL CHECK(position>=0),
	evidence TEXT NOT NULL,
	PRIMARY KEY(agent_id,role)
) STRICT;

-- Source-attested locators on immutable versions; no duplicated quotation bodies.
CREATE TABLE scholarly_locators (
	version_id TEXT PRIMARY KEY REFERENCES document_versions(id),
	kind TEXT NOT NULL CHECK(kind IN ('tafsir','sermon','letter','saying','supplication','ziyarat','ruling')),
	locator TEXT NOT NULL,
	first_surah INTEGER,
	first_ayah INTEGER,
	last_surah INTEGER,
	last_ayah INTEGER,
	occasions TEXT NOT NULL,
	classification TEXT NOT NULL,
	evidence TEXT NOT NULL,
	CHECK((kind='tafsir' AND first_surah BETWEEN 1 AND 114 AND last_surah BETWEEN first_surah AND 114 AND first_ayah>0 AND last_ayah>0) OR
		(kind<>'tafsir' AND first_surah IS NULL AND first_ayah IS NULL AND last_surah IS NULL AND last_ayah IS NULL))
) STRICT;
CREATE INDEX scholarly_locator_lookup ON scholarly_locators(kind,locator,version_id);
CREATE INDEX tafsir_range_lookup ON scholarly_locators(first_surah,last_surah);
CREATE TRIGGER scholarly_locators_no_update BEFORE UPDATE ON scholarly_locators BEGIN
	SELECT RAISE(ABORT,'source locators are immutable');
END;
CREATE TRIGGER scholarly_locators_no_delete BEFORE DELETE ON scholarly_locators BEGIN
	SELECT RAISE(ABORT,'source locators are immutable');
END;

-- Extend admission only for the separately pinned OpenITI v2 contract.
DROP VIEW permitted_passages;
DROP VIEW readable_versions;
DROP VIEW permitted_versions;
CREATE VIEW permitted_versions AS
SELECT v.*,e.title AS edition_title,e.language AS edition_language,e.statement AS edition_statement,e.work_id,e.source_id,
	w.title AS work_title,w.kind,s.synthetic,sg."index" AS source_index,eg."index" AS edition_index,
	CASE WHEN sg.export='allow' AND eg.export='allow' THEN 1 ELSE 0 END AS can_export
FROM document_versions v JOIN editions e ON e.id=v.edition_id JOIN works w ON w.id=e.work_id
JOIN sources s ON s.id=e.source_id JOIN edition_releases r ON r.id=v.release_id
JOIN rights_grants sg ON sg.source_id=s.id AND sg.edition_id IS NULL JOIN rights_grants eg ON eg.edition_id=e.id
JOIN library_state ls ON ls.id=1
WHERE s.enabled=1 AND s.status='approved' AND r.state='published'
AND sg.store='allow' AND eg.store='allow' AND sg.display='allow' AND eg.display='allow'
AND NOT EXISTS(SELECT 1 FROM editorial_reviews er WHERE er.version_id=v.id AND er.status='rejected')
AND (
	(s.synthetic=1 AND w.kind='synthetic' AND ls.development=1 AND EXISTS(SELECT 1 FROM editorial_reviews er WHERE er.version_id=v.id AND er.status='synthetic-reviewed'))
	OR EXISTS(
		SELECT 1 FROM release_admissions a JOIN import_runs ir ON ir.id=a.run_id JOIN import_reviews review ON review.id=a.review_id
		JOIN source_revisions rev ON rev.id=r.revision_id
		WHERE a.release_id=r.id AND ir.release_id=r.id AND ir.state='published'
		AND ir.edition_id=e.id AND ir.source_id=s.id AND ir.report_hash=review.report_hash
		AND review.run_id=ir.id AND review.publication_authorized=1 AND review.synthetic=s.synthetic AND a.synthetic=s.synthetic AND ir.synthetic=s.synthetic
		AND (s.synthetic=0 OR ls.development=1)
		AND (
			(w.kind='quran' AND EXISTS(SELECT 1 FROM quran_edition_conventions c WHERE c.edition_id=e.id
			AND (c.requires_current=0 OR EXISTS(SELECT 1 FROM source_checks sc WHERE sc.source_id=s.id AND sc.version=rev.upstream_version AND NOT EXISTS(SELECT 1 FROM restore_provider_rechecks verify_provider WHERE verify_provider.source_id=s.id) AND sc.valid_until>strftime('%Y-%m-%dT%H:%M:%SZ','now')))))
			OR (w.kind IN('fatwa','article') AND ir.parser_version='writing-jsonl-v1' AND EXISTS(SELECT 1 FROM writing_entries we JOIN passages body ON body.version_id=we.version_id AND body.ordinal=0 JOIN writing_components wc ON wc.passage_id=body.id WHERE we.version_id=v.id AND we.edition_id=e.id AND we.release_id=r.id AND wc.store='allow' AND wc.display='allow'))
			OR (w.kind='book' AND ir.parser_version IN('openiti-v1','openiti-v2','book-jsonl-v1') AND EXISTS(SELECT 1 FROM book_entries be JOIN passages body ON body.version_id=be.version_id AND body.ordinal=0 JOIN book_components bc ON bc.passage_id=body.id WHERE be.version_id=v.id AND be.edition_id=e.id AND be.release_id=r.id AND bc.store='allow' AND bc.display='allow'))
			OR (w.kind='dua' AND ir.parser_version='dua-jsonl-v1' AND EXISTS(SELECT 1 FROM dua_entries de JOIN passages body ON body.version_id=de.version_id AND body.ordinal=0 JOIN dua_components dc ON dc.passage_id=body.id WHERE de.version_id=v.id AND de.edition_id=e.id AND de.release_id=r.id AND dc.store='allow' AND dc.display='allow'))
			OR (w.kind='hadith' AND ir.parser_version='hadith-jsonl-v1' AND EXISTS(SELECT 1 FROM hadith_entries he WHERE he.version_id=v.id AND he.edition_id=e.id AND he.release_id=r.id))
		)
	)
);
CREATE VIEW readable_versions AS SELECT p.* FROM permitted_versions p JOIN editions e ON e.id=p.edition_id WHERE e.active_release_id=p.release_id;
CREATE VIEW permitted_passages AS
SELECT p.*,coalesce(wc.role,b.role,d.role,h.role,pr.role,'verse') AS role,
	CASE WHEN (wc.passage_id IS NULL OR wc.export='allow') AND (b.passage_id IS NULL OR b.export='allow') AND (d.passage_id IS NULL OR d.export='allow') AND (h.passage_id IS NULL OR h.export='allow') THEN 1 ELSE 0 END AS component_export,
	CASE WHEN (wc.passage_id IS NULL OR wc."index"='allow') AND (b.passage_id IS NULL OR b."index"='allow') AND (d.passage_id IS NULL OR d."index"='allow') AND (h.passage_id IS NULL OR h."index"='allow') THEN 1 ELSE 0 END AS component_index
FROM passages p LEFT JOIN passage_roles pr ON pr.passage_id=p.id LEFT JOIN hadith_components h ON h.passage_id=p.id
LEFT JOIN dua_components d ON d.passage_id=p.id
LEFT JOIN book_components b ON b.passage_id=p.id
LEFT JOIN writing_components wc ON wc.passage_id=p.id
WHERE (wc.passage_id IS NULL OR (wc.store='allow' AND wc.display='allow')) AND (b.passage_id IS NULL OR (b.store='allow' AND b.display='allow')) AND (d.passage_id IS NULL OR (d.store='allow' AND d.display='allow')) AND (h.passage_id IS NULL OR (h.store='allow' AND h.display='allow' AND EXISTS(
	SELECT 1 FROM sources s JOIN rights_grants g ON g.source_id=s.id AND g.edition_id IS NULL
	WHERE s.id=h.source_id AND s.enabled=1 AND s.status='approved' AND g.store='allow' AND g.display='allow'
)));

