-- Salafipedia - Developed by lex0de (lex0de@tuta.com)
-- salafipedia/internal/store/migrations/005_books.sql

CREATE TABLE scholars (
	agent_id TEXT PRIMARY KEY REFERENCES agents(id),
	metadata TEXT NOT NULL,
	status TEXT NOT NULL CHECK(status IN('candidate','approved')),
	reviewer TEXT,
	CHECK(status='candidate' OR length(reviewer)>0 AND reviewer IS NOT NULL)
) STRICT;
CREATE TABLE scholar_relationships (
	subject TEXT NOT NULL REFERENCES scholars(agent_id), object TEXT NOT NULL REFERENCES scholars(agent_id),
	kind TEXT NOT NULL CHECK(kind IN('teacher','student')),
	evidence TEXT NOT NULL CHECK(length(evidence)>0),
	PRIMARY KEY(subject,object,kind,evidence), CHECK(subject<>object)
) STRICT;

CREATE TABLE book_titles (
	work_id TEXT PRIMARY KEY REFERENCES works(id), arabic TEXT NOT NULL, subject TEXT NOT NULL,
	evidence TEXT NOT NULL
) STRICT;
CREATE TABLE book_work_links (
	work_id TEXT NOT NULL REFERENCES book_titles(work_id), target TEXT NOT NULL REFERENCES book_titles(work_id),
	kind TEXT NOT NULL CHECK(kind IN('commentary','abridgement','translation','related')),
	evidence TEXT NOT NULL CHECK(length(evidence)>0), PRIMARY KEY(work_id,target,kind), CHECK(work_id<>target)
) STRICT;
CREATE TABLE book_volumes (
	release_id TEXT NOT NULL REFERENCES edition_releases(id), label TEXT NOT NULL, position INTEGER NOT NULL CHECK(position>0),
	PRIMARY KEY(release_id,label), UNIQUE(release_id,position)
) STRICT;
CREATE TABLE book_sections (
	release_id TEXT NOT NULL REFERENCES edition_releases(id), id TEXT NOT NULL, parent TEXT,
	position INTEGER NOT NULL CHECK(position>0), title TEXT NOT NULL,
	PRIMARY KEY(release_id,id), UNIQUE(release_id,position), CHECK(parent IS NULL OR parent<>id),
	FOREIGN KEY(release_id,parent) REFERENCES book_sections(release_id,id)
) STRICT;
CREATE TABLE book_entries (
	version_id TEXT PRIMARY KEY REFERENCES document_versions(id), release_id TEXT NOT NULL,
	edition_id TEXT NOT NULL, volume TEXT NOT NULL, section TEXT NOT NULL,
	position INTEGER NOT NULL CHECK(position>0), upstream_id TEXT NOT NULL,
	basis TEXT NOT NULL CHECK(basis IN('print','digital','section')), page TEXT NOT NULL,
	first_line INTEGER NOT NULL CHECK(first_line>=0), last_line INTEGER NOT NULL CHECK(last_line>=first_line),
	original_record TEXT NOT NULL, sha256 TEXT NOT NULL CHECK(length(sha256)=64),
	UNIQUE(release_id,position), UNIQUE(release_id,upstream_id),
	FOREIGN KEY(release_id,edition_id) REFERENCES edition_releases(id,edition_id),
	FOREIGN KEY(release_id,volume) REFERENCES book_volumes(release_id,label),
	FOREIGN KEY(release_id,section) REFERENCES book_sections(release_id,id),
	CHECK((basis='section')=(page=''))
) STRICT;
CREATE INDEX book_volume_position ON book_entries(release_id,volume,position);
CREATE INDEX book_section_position ON book_entries(release_id,section,position);
CREATE INDEX book_print_page ON book_entries(release_id,volume,basis,page,position);
CREATE TABLE book_components (
	passage_id INTEGER PRIMARY KEY REFERENCES passages(id), role TEXT NOT NULL CHECK(role IN('body','heading','editorial','note','reference')),
	store TEXT NOT NULL CHECK(store IN('allow','deny','unknown')), display TEXT NOT NULL CHECK(display IN('allow','deny','unknown')),
	"index" TEXT NOT NULL CHECK("index" IN('allow','deny','unknown')), export TEXT NOT NULL CHECK(export IN('allow','deny','unknown'))
) STRICT;
CREATE TABLE passage_relationships (
	passage_id INTEGER NOT NULL REFERENCES book_components(passage_id),
	kind TEXT NOT NULL CHECK(kind IN('quran','hadith','dua','book','source','translation')),
	state TEXT NOT NULL CHECK(state IN('verified-local','verified-external','ambiguous','unresolved')),
	target_version TEXT REFERENCES document_versions(id), external_url TEXT, evidence TEXT NOT NULL,
	CHECK((state='verified-local')=(target_version IS NOT NULL)),
	CHECK((state='verified-external')=(external_url IS NOT NULL)),
	CHECK(state NOT IN('verified-local','verified-external') OR length(evidence)>0),
	UNIQUE(passage_id,kind,state,target_version,external_url)
) STRICT;
CREATE INDEX passage_relationship_from ON passage_relationships(passage_id);
CREATE INDEX passage_relationship_to ON passage_relationships(target_version,kind);
CREATE TRIGGER enforce_book_entry_owner BEFORE INSERT ON book_entries
WHEN NOT EXISTS(SELECT 1 FROM document_versions v JOIN edition_releases r ON r.id=v.release_id JOIN editions e ON e.id=v.edition_id JOIN book_titles b ON b.work_id=e.work_id WHERE v.id=NEW.version_id AND v.release_id=NEW.release_id AND v.edition_id=NEW.edition_id AND r.state='staged')
BEGIN SELECT RAISE(ABORT,'book entry ownership mismatch'); END;
CREATE TRIGGER enforce_book_component_owner BEFORE INSERT ON book_components
WHEN NOT EXISTS(SELECT 1 FROM passages p JOIN book_entries b ON b.version_id=p.version_id JOIN edition_releases r ON r.id=b.release_id WHERE p.id=NEW.passage_id AND r.state='staged')
BEGIN SELECT RAISE(ABORT,'book component ownership mismatch'); END;
CREATE TRIGGER immutable_book_volumes_update BEFORE UPDATE ON book_volumes BEGIN SELECT RAISE(ABORT,'immutable book provenance'); END;
CREATE TRIGGER immutable_book_volumes_delete BEFORE DELETE ON book_volumes BEGIN SELECT RAISE(ABORT,'immutable book provenance'); END;
CREATE TRIGGER immutable_book_sections_update BEFORE UPDATE ON book_sections BEGIN SELECT RAISE(ABORT,'immutable book provenance'); END;
CREATE TRIGGER immutable_book_sections_delete BEFORE DELETE ON book_sections BEGIN SELECT RAISE(ABORT,'immutable book provenance'); END;
CREATE TRIGGER immutable_book_entries_update BEFORE UPDATE ON book_entries BEGIN SELECT RAISE(ABORT,'immutable book provenance'); END;
CREATE TRIGGER immutable_book_entries_delete BEFORE DELETE ON book_entries BEGIN SELECT RAISE(ABORT,'immutable book provenance'); END;
CREATE TRIGGER immutable_book_components_update BEFORE UPDATE OF passage_id,role ON book_components BEGIN SELECT RAISE(ABORT,'immutable book provenance'); END;
CREATE TRIGGER immutable_book_components_delete BEFORE DELETE ON book_components BEGIN SELECT RAISE(ABORT,'immutable book provenance'); END;
CREATE TRIGGER immutable_passage_relationships_update BEFORE UPDATE ON passage_relationships BEGIN SELECT RAISE(ABORT,'immutable book provenance'); END;
CREATE TRIGGER immutable_passage_relationships_delete BEFORE DELETE ON passage_relationships BEGIN SELECT RAISE(ABORT,'immutable book provenance'); END;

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
			OR (w.kind='book' AND ir.parser_version IN('openiti-v1','book-jsonl-v1') AND EXISTS(SELECT 1 FROM book_entries be JOIN passages body ON body.version_id=be.version_id AND body.ordinal=0 JOIN book_components bc ON bc.passage_id=body.id WHERE be.version_id=v.id AND be.edition_id=e.id AND be.release_id=r.id AND bc.store='allow' AND bc.display='allow'))
			OR (w.kind='dua' AND ir.parser_version='dua-jsonl-v1' AND EXISTS(SELECT 1 FROM dua_entries de JOIN passages body ON body.version_id=de.version_id AND body.ordinal=0 JOIN dua_components dc ON dc.passage_id=body.id WHERE de.version_id=v.id AND de.edition_id=e.id AND de.release_id=r.id AND dc.store='allow' AND dc.display='allow'))
			OR (w.kind='hadith' AND ir.parser_version='hadith-jsonl-v1' AND EXISTS(SELECT 1 FROM hadith_entries he WHERE he.version_id=v.id AND he.edition_id=e.id AND he.release_id=r.id))
		)
	)
);
CREATE VIEW readable_versions AS SELECT p.* FROM permitted_versions p JOIN editions e ON e.id=p.edition_id WHERE e.active_release_id=p.release_id;
CREATE VIEW permitted_passages AS
SELECT p.*,coalesce(b.role,d.role,h.role,pr.role,'verse') AS role,
	CASE WHEN (b.passage_id IS NULL OR b.export='allow') AND (d.passage_id IS NULL OR d.export='allow') AND (h.passage_id IS NULL OR h.export='allow') THEN 1 ELSE 0 END AS component_export,
	CASE WHEN (b.passage_id IS NULL OR b."index"='allow') AND (d.passage_id IS NULL OR d."index"='allow') AND (h.passage_id IS NULL OR h."index"='allow') THEN 1 ELSE 0 END AS component_index
FROM passages p LEFT JOIN passage_roles pr ON pr.passage_id=p.id LEFT JOIN hadith_components h ON h.passage_id=p.id
LEFT JOIN dua_components d ON d.passage_id=p.id
LEFT JOIN book_components b ON b.passage_id=p.id
WHERE (b.passage_id IS NULL OR (b.store='allow' AND b.display='allow')) AND (d.passage_id IS NULL OR (d.store='allow' AND d.display='allow')) AND (h.passage_id IS NULL OR (h.store='allow' AND h.display='allow' AND EXISTS(
	SELECT 1 FROM sources s JOIN rights_grants g ON g.source_id=s.id AND g.edition_id IS NULL
	WHERE s.id=h.source_id AND s.enabled=1 AND s.status='approved' AND g.store='allow' AND g.display='allow'
)));

