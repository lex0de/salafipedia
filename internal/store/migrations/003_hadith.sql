-- Salafipedia - Developed by lex0de (lex0de@tuta.com)
-- salafipedia/internal/store/migrations/003_hadith.sql

CREATE TABLE hadith_collections (
	id TEXT PRIMARY KEY, arabic TEXT NOT NULL, title TEXT NOT NULL, compiler TEXT NOT NULL, evidence TEXT NOT NULL
) STRICT;
CREATE TABLE hadith_editions (
	edition_id TEXT PRIMARY KEY REFERENCES editions(id), collection_id TEXT NOT NULL REFERENCES hadith_collections(id),
	conventions TEXT NOT NULL, UNIQUE(edition_id,collection_id)
) STRICT;
CREATE TABLE staged_hadith (
	run_id TEXT NOT NULL REFERENCES import_runs(id), upstream_id TEXT NOT NULL, position INTEGER NOT NULL CHECK(position>0),
	original TEXT NOT NULL, sha256 TEXT NOT NULL CHECK(length(sha256)=64), PRIMARY KEY(run_id,upstream_id), UNIQUE(run_id,position)
) STRICT;
CREATE TABLE hadith_release_details (
	release_id TEXT PRIMARY KEY REFERENCES edition_releases(id), original_header TEXT NOT NULL, sha256 TEXT NOT NULL CHECK(length(sha256)=64),
	notice TEXT NOT NULL, coverage TEXT NOT NULL CHECK(coverage IN('partial','complete')), inventory_evidence TEXT NOT NULL
) STRICT;
CREATE TABLE hadith_sections (
	release_id TEXT NOT NULL REFERENCES edition_releases(id), id TEXT NOT NULL, parent TEXT,
	kind TEXT NOT NULL CHECK(kind IN('book','chapter')), number TEXT NOT NULL, arabic TEXT NOT NULL, english TEXT NOT NULL,
	position INTEGER NOT NULL CHECK(position>0), PRIMARY KEY(release_id,id), UNIQUE(release_id,position),
	FOREIGN KEY(release_id,parent) REFERENCES hadith_sections(release_id,id)
) STRICT;
CREATE TABLE hadith_entries (
	version_id TEXT PRIMARY KEY REFERENCES document_versions(id), release_id TEXT NOT NULL REFERENCES edition_releases(id),
	collection_id TEXT NOT NULL REFERENCES hadith_collections(id), edition_id TEXT NOT NULL, upstream_id TEXT NOT NULL,
	book_id TEXT NOT NULL, chapter_id TEXT, position INTEGER NOT NULL CHECK(position>0), original_record TEXT NOT NULL,
	sha256 TEXT NOT NULL CHECK(length(sha256)=64), UNIQUE(release_id,upstream_id), UNIQUE(release_id,position),
	FOREIGN KEY(edition_id,collection_id) REFERENCES hadith_editions(edition_id,collection_id),
	FOREIGN KEY(release_id,edition_id) REFERENCES edition_releases(id,edition_id),
	FOREIGN KEY(release_id,book_id) REFERENCES hadith_sections(release_id,id),
	FOREIGN KEY(release_id,chapter_id) REFERENCES hadith_sections(release_id,id)
) STRICT;
CREATE INDEX hadith_book_order ON hadith_entries(release_id,book_id,position);
CREATE INDEX hadith_chapter_order ON hadith_entries(release_id,chapter_id,position);
CREATE TABLE hadith_numbers (
	version_id TEXT NOT NULL REFERENCES hadith_entries(version_id), scheme TEXT NOT NULL, original TEXT NOT NULL, normalized TEXT NOT NULL,
	PRIMARY KEY(version_id,scheme,original)
) STRICT;
CREATE INDEX hadith_number_lookup ON hadith_numbers(normalized,scheme,version_id);
CREATE TABLE hadith_components (
	passage_id INTEGER PRIMARY KEY REFERENCES passages(id), role TEXT NOT NULL CHECK(role IN('continuous','isnad','matn','narrator','note','grade')),
	source_id TEXT NOT NULL REFERENCES sources(id), store TEXT NOT NULL CHECK(store IN('allow','deny','unknown')),
	"index" TEXT NOT NULL CHECK("index" IN('allow','deny','unknown')), display TEXT NOT NULL CHECK(display IN('allow','deny','unknown')),
	export TEXT NOT NULL CHECK(export IN('allow','deny','unknown'))
) STRICT;
CREATE TABLE grade_assertions (
	passage_id INTEGER PRIMARY KEY REFERENCES hadith_components(passage_id), scholar TEXT NOT NULL, work TEXT NOT NULL,
	reference TEXT NOT NULL, assertion_revision TEXT NOT NULL, qualification TEXT NOT NULL,
	verification TEXT NOT NULL CHECK(verification IN('verified','unverified'))
) STRICT;
CREATE INDEX grade_scholar ON grade_assertions(scholar,passage_id);
CREATE TABLE hadith_relationships (
	version_id TEXT NOT NULL REFERENCES hadith_entries(version_id), target_version TEXT NOT NULL REFERENCES hadith_entries(version_id),
	relationship TEXT NOT NULL CHECK(relationship IN('translation','parallel','related','unresolved')),
	evidence TEXT NOT NULL CHECK(length(evidence)>0), verified INTEGER NOT NULL CHECK(verified IN(0,1)),
	PRIMARY KEY(version_id,target_version,relationship), CHECK(relationship!='translation' OR verified=1), CHECK(version_id!=target_version)
) STRICT;
CREATE TRIGGER hadith_entry_owner BEFORE INSERT ON hadith_entries
WHEN NOT EXISTS(SELECT 1 FROM document_versions v JOIN edition_releases r ON r.id=v.release_id WHERE v.id=NEW.version_id AND v.release_id=NEW.release_id AND v.edition_id=NEW.edition_id AND r.state='staged')
OR NOT EXISTS(SELECT 1 FROM hadith_sections b WHERE b.release_id=NEW.release_id AND b.id=NEW.book_id AND b.kind='book')
OR (NEW.chapter_id IS NOT NULL AND NOT EXISTS(SELECT 1 FROM hadith_sections c WHERE c.release_id=NEW.release_id AND c.id=NEW.chapter_id AND c.kind='chapter' AND c.parent=NEW.book_id))
BEGIN SELECT RAISE(ABORT,'hadith ownership mismatch'); END;
CREATE TRIGGER hadith_relation_owner BEFORE INSERT ON hadith_relationships
WHEN NOT EXISTS(SELECT 1 FROM hadith_entries a JOIN hadith_entries b ON b.version_id=NEW.target_version JOIN editions ae ON ae.id=a.edition_id JOIN editions be ON be.id=b.edition_id JOIN edition_releases r ON r.id=a.release_id WHERE a.version_id=NEW.version_id AND r.state='staged' AND a.collection_id=b.collection_id AND (NEW.relationship!='translation' OR (a.edition_id!=b.edition_id AND ae.language!=be.language)))
BEGIN SELECT RAISE(ABORT,'hadith relationship ownership mismatch'); END;
CREATE TRIGGER hadith_component_owner BEFORE INSERT ON hadith_components
WHEN NOT EXISTS(SELECT 1 FROM passages p JOIN document_versions v ON v.id=p.version_id JOIN editions e ON e.id=v.edition_id WHERE p.id=NEW.passage_id AND e.source_id=NEW.source_id)
BEGIN SELECT RAISE(ABORT,'hadith component ownership mismatch'); END;
CREATE TRIGGER hadith_grade_role BEFORE INSERT ON grade_assertions
WHEN NOT EXISTS(SELECT 1 FROM hadith_components c WHERE c.passage_id=NEW.passage_id AND c.role='grade')
BEGIN SELECT RAISE(ABORT,'grading assertion requires an identified grade passage'); END;
CREATE TRIGGER immutable_hadith_entry BEFORE UPDATE ON hadith_entries BEGIN SELECT RAISE(ABORT,'immutable hadith record'); END;
CREATE TRIGGER immutable_hadith_entry_delete BEFORE DELETE ON hadith_entries BEGIN SELECT RAISE(ABORT,'immutable hadith record'); END;
CREATE TRIGGER immutable_hadith_number BEFORE UPDATE ON hadith_numbers BEGIN SELECT RAISE(ABORT,'immutable hadith numbering'); END;
CREATE TRIGGER immutable_hadith_grade BEFORE UPDATE ON grade_assertions BEGIN SELECT RAISE(ABORT,'immutable grade assertion'); END;
CREATE TRIGGER immutable_hadith_relationship BEFORE UPDATE ON hadith_relationships BEGIN SELECT RAISE(ABORT,'immutable relationship'); END;
CREATE TRIGGER immutable_hadith_details BEFORE UPDATE ON hadith_release_details BEGIN SELECT RAISE(ABORT,'immutable hadith release'); END;
CREATE TRIGGER immutable_hadith_sections BEFORE UPDATE ON hadith_sections BEGIN SELECT RAISE(ABORT,'immutable hadith sections'); END;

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
			OR (w.kind='hadith' AND ir.parser_version='hadith-jsonl-v1' AND EXISTS(SELECT 1 FROM hadith_entries he WHERE he.version_id=v.id AND he.edition_id=e.id AND he.release_id=r.id))
		)
	)
);
CREATE VIEW readable_versions AS SELECT p.* FROM permitted_versions p JOIN editions e ON e.id=p.edition_id WHERE e.active_release_id=p.release_id;
CREATE VIEW permitted_passages AS
SELECT p.*,coalesce(h.role,pr.role,'verse') AS role,
	CASE WHEN h.passage_id IS NULL OR h.export='allow' THEN 1 ELSE 0 END AS component_export,
	CASE WHEN h.passage_id IS NULL OR h."index"='allow' THEN 1 ELSE 0 END AS component_index
FROM passages p LEFT JOIN passage_roles pr ON pr.passage_id=p.id LEFT JOIN hadith_components h ON h.passage_id=p.id
WHERE h.passage_id IS NULL OR (h.store='allow' AND h.display='allow' AND EXISTS(
	SELECT 1 FROM sources s JOIN rights_grants g ON g.source_id=s.id AND g.edition_id IS NULL
	WHERE s.id=h.source_id AND s.enabled=1 AND s.status='approved' AND g.store='allow' AND g.display='allow'
));
CREATE TRIGGER immutable_hadith_number_delete BEFORE DELETE ON hadith_numbers BEGIN SELECT RAISE(ABORT,'immutable hadith numbering'); END;
CREATE TRIGGER immutable_hadith_grade_delete BEFORE DELETE ON grade_assertions BEGIN SELECT RAISE(ABORT,'immutable grade assertion'); END;
CREATE TRIGGER immutable_hadith_relationship_delete BEFORE DELETE ON hadith_relationships BEGIN SELECT RAISE(ABORT,'immutable relationship'); END;
CREATE TRIGGER immutable_hadith_details_delete BEFORE DELETE ON hadith_release_details BEGIN SELECT RAISE(ABORT,'immutable hadith release'); END;
CREATE TRIGGER immutable_hadith_sections_delete BEFORE DELETE ON hadith_sections BEGIN SELECT RAISE(ABORT,'immutable hadith sections'); END;
CREATE TRIGGER immutable_hadith_component_identity BEFORE UPDATE OF passage_id,role,source_id ON hadith_components BEGIN SELECT RAISE(ABORT,'immutable component identity'); END;
CREATE TRIGGER immutable_hadith_component_delete BEFORE DELETE ON hadith_components BEGIN SELECT RAISE(ABORT,'immutable component identity'); END;
CREATE INDEX editorial_review_version ON editorial_reviews(version_id,status);
CREATE UNIQUE INDEX import_release_identity ON import_runs(release_id) WHERE release_id IS NOT NULL;
