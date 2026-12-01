-- Salafipedia - Developed by lex0de (lex0de@tuta.com)
-- salafipedia/internal/store/migrations/004_dua.sql

CREATE TABLE dua_editions (
	edition_id TEXT PRIMARY KEY REFERENCES editions(id), collection_id TEXT NOT NULL,
	UNIQUE(edition_id,collection_id)
) STRICT;
CREATE TABLE dua_chapters (
	release_id TEXT NOT NULL REFERENCES edition_releases(id), id TEXT NOT NULL, position INTEGER NOT NULL CHECK(position>0),
	number TEXT NOT NULL, arabic TEXT NOT NULL, english TEXT NOT NULL, PRIMARY KEY(release_id,id), UNIQUE(release_id,position)
) STRICT;
CREATE TABLE dua_entries (
	version_id TEXT PRIMARY KEY REFERENCES document_versions(id), release_id TEXT NOT NULL, edition_id TEXT NOT NULL,
	collection_id TEXT NOT NULL, chapter_id TEXT NOT NULL, upstream_id TEXT NOT NULL, position INTEGER NOT NULL CHECK(position>0),
	original_record TEXT NOT NULL, sha256 TEXT NOT NULL CHECK(length(sha256)=64),
	FOREIGN KEY(edition_id,collection_id) REFERENCES dua_editions(edition_id,collection_id),
	FOREIGN KEY(release_id,edition_id) REFERENCES edition_releases(id,edition_id),
	FOREIGN KEY(release_id,chapter_id) REFERENCES dua_chapters(release_id,id),
	UNIQUE(release_id,position), UNIQUE(release_id,upstream_id)
) STRICT;
CREATE INDEX dua_chapter_order ON dua_entries(release_id,chapter_id,position);
CREATE TABLE dua_components (
	passage_id INTEGER PRIMARY KEY REFERENCES passages(id), role TEXT NOT NULL CHECK(role IN('arabic','translation','transliteration','reference','repetition','context','virtue','grade','note','chapter-title')),
	store TEXT NOT NULL CHECK(store IN('allow','deny','unknown')), display TEXT NOT NULL CHECK(display IN('allow','deny','unknown')),
	"index" TEXT NOT NULL CHECK("index" IN('allow','deny','unknown')), export TEXT NOT NULL CHECK(export IN('allow','deny','unknown')),
	topic TEXT, origin TEXT, evidence TEXT NOT NULL
) STRICT;
CREATE INDEX dua_topics ON dua_components(topic,role,passage_id);
CREATE TABLE dua_mappings (
	version_id TEXT NOT NULL REFERENCES dua_entries(version_id), target_version TEXT NOT NULL REFERENCES dua_entries(version_id),
	kind TEXT NOT NULL CHECK(kind IN('translation','transliteration')), evidence TEXT NOT NULL CHECK(length(evidence)>0),
	PRIMARY KEY(version_id,target_version)
) STRICT;
CREATE TRIGGER dua_mapping_owner BEFORE INSERT ON dua_mappings
WHEN NOT EXISTS(SELECT 1 FROM dua_entries a JOIN dua_entries b ON b.version_id=NEW.target_version JOIN editions ae ON ae.id=a.edition_id JOIN editions be ON be.id=b.edition_id JOIN edition_releases r ON r.id=a.release_id WHERE a.version_id=NEW.version_id AND r.state='staged' AND a.collection_id=b.collection_id AND be.language='ar' AND ((NEW.kind='translation' AND ae.language='en') OR (NEW.kind='transliteration' AND ae.language='ar-Latn')))
BEGIN SELECT RAISE(ABORT,'incompatible dua alignment'); END;
CREATE TRIGGER dua_entry_owner BEFORE INSERT ON dua_entries WHEN NOT EXISTS(
	SELECT 1 FROM document_versions v JOIN edition_releases r ON r.id=v.release_id WHERE v.id=NEW.version_id AND v.release_id=NEW.release_id AND v.edition_id=NEW.edition_id AND r.state='staged'
) BEGIN SELECT RAISE(ABORT,'dua ownership mismatch'); END;
CREATE TRIGGER dua_component_owner BEFORE INSERT ON dua_components WHEN NOT EXISTS(
	SELECT 1 FROM passages p JOIN dua_entries e ON e.version_id=p.version_id JOIN edition_releases r ON r.id=e.release_id WHERE p.id=NEW.passage_id AND r.state='staged'
) BEGIN SELECT RAISE(ABORT,'dua component ownership mismatch'); END;
CREATE TRIGGER immutable_dua_components_update BEFORE UPDATE OF passage_id,role,topic,origin,evidence ON dua_components BEGIN SELECT RAISE(ABORT,'immutable dua provenance'); END;
CREATE TRIGGER immutable_dua_components_delete BEFORE DELETE ON dua_components BEGIN SELECT RAISE(ABORT,'immutable dua provenance'); END;
CREATE TRIGGER immutable_dua_chapters_update BEFORE UPDATE ON dua_chapters BEGIN SELECT RAISE(ABORT,'immutable dua provenance'); END;
CREATE TRIGGER immutable_dua_chapters_delete BEFORE DELETE ON dua_chapters BEGIN SELECT RAISE(ABORT,'immutable dua provenance'); END;
CREATE TRIGGER immutable_dua_entries_update BEFORE UPDATE ON dua_entries BEGIN SELECT RAISE(ABORT,'immutable dua provenance'); END;
CREATE TRIGGER immutable_dua_entries_delete BEFORE DELETE ON dua_entries BEGIN SELECT RAISE(ABORT,'immutable dua provenance'); END;
CREATE TRIGGER immutable_dua_mappings_update BEFORE UPDATE ON dua_mappings BEGIN SELECT RAISE(ABORT,'immutable dua provenance'); END;
CREATE TRIGGER immutable_dua_mappings_delete BEFORE DELETE ON dua_mappings BEGIN SELECT RAISE(ABORT,'immutable dua provenance'); END;
CREATE TRIGGER immutable_dua_editions_update BEFORE UPDATE ON dua_editions BEGIN SELECT RAISE(ABORT,'immutable dua provenance'); END;
CREATE TRIGGER immutable_dua_editions_delete BEFORE DELETE ON dua_editions BEGIN SELECT RAISE(ABORT,'immutable dua provenance'); END;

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
			AND (c.requires_current=0 OR EXISTS(SELECT 1 FROM source_checks sc WHERE sc.source_id=s.id AND sc.version=rev.upstream_version AND sc.valid_until>strftime('%Y-%m-%dT%H:%M:%SZ','now')))))
			OR (w.kind='dua' AND ir.parser_version='dua-jsonl-v1' AND EXISTS(SELECT 1 FROM dua_entries de JOIN passages body ON body.version_id=de.version_id AND body.ordinal=0 JOIN dua_components dc ON dc.passage_id=body.id WHERE de.version_id=v.id AND de.edition_id=e.id AND de.release_id=r.id AND dc.store='allow' AND dc.display='allow'))
			OR (w.kind='hadith' AND ir.parser_version='hadith-jsonl-v1' AND EXISTS(SELECT 1 FROM hadith_entries he WHERE he.version_id=v.id AND he.edition_id=e.id AND he.release_id=r.id))
		)
	)
);
CREATE VIEW readable_versions AS SELECT p.* FROM permitted_versions p JOIN editions e ON e.id=p.edition_id WHERE e.active_release_id=p.release_id;
CREATE VIEW permitted_passages AS
SELECT p.*,coalesce(d.role,h.role,pr.role,'verse') AS role,
	CASE WHEN (d.passage_id IS NULL OR d.export='allow') AND (h.passage_id IS NULL OR h.export='allow') THEN 1 ELSE 0 END AS component_export,
	CASE WHEN (d.passage_id IS NULL OR d."index"='allow') AND (h.passage_id IS NULL OR h."index"='allow') THEN 1 ELSE 0 END AS component_index
FROM passages p LEFT JOIN passage_roles pr ON pr.passage_id=p.id LEFT JOIN hadith_components h ON h.passage_id=p.id
LEFT JOIN dua_components d ON d.passage_id=p.id
WHERE (d.passage_id IS NULL OR (d.store='allow' AND d.display='allow')) AND (h.passage_id IS NULL OR (h.store='allow' AND h.display='allow' AND EXISTS(
	SELECT 1 FROM sources s JOIN rights_grants g ON g.source_id=s.id AND g.edition_id IS NULL
	WHERE s.id=h.source_id AND s.enabled=1 AND s.status='approved' AND g.store='allow' AND g.display='allow'
)));

CREATE TABLE dua_reference_reviews (
	id INTEGER PRIMARY KEY, passage_id INTEGER NOT NULL REFERENCES dua_components(passage_id),
	target_version TEXT NOT NULL REFERENCES document_versions(id), locator TEXT NOT NULL,
	evidence TEXT NOT NULL, reviewer TEXT NOT NULL, reviewed_at TEXT NOT NULL
) STRICT;
CREATE INDEX dua_reference_latest ON dua_reference_reviews(passage_id,id DESC);
CREATE TRIGGER immutable_dua_reference_review BEFORE UPDATE ON dua_reference_reviews BEGIN SELECT RAISE(ABORT,'immutable reference review'); END;
CREATE TRIGGER immutable_dua_reference_review_delete BEFORE DELETE ON dua_reference_reviews BEGIN SELECT RAISE(ABORT,'immutable reference review'); END;
