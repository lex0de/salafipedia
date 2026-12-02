-- Salafipedia - Developed by lex0de (lex0de@tuta.com)
-- salafipedia/internal/store/migrations/006_writings.sql

CREATE TABLE institutions (
	agent_id TEXT PRIMARY KEY REFERENCES agents(id),
	kind TEXT NOT NULL CHECK(kind IN('committee','institution','foundation','publisher','operator')),
	arabic TEXT NOT NULL, homepage TEXT NOT NULL, evidence TEXT NOT NULL
) STRICT;
CREATE TABLE writing_topics (
	id TEXT PRIMARY KEY, english TEXT NOT NULL, arabic TEXT NOT NULL
) STRICT;
CREATE TABLE writing_entries (
	version_id TEXT PRIMARY KEY REFERENCES document_versions(id),
	release_id TEXT NOT NULL, edition_id TEXT NOT NULL,
	upstream_id TEXT NOT NULL, position INTEGER NOT NULL CHECK(position>0),
	resource_type TEXT NOT NULL CHECK(resource_type IN('fatwa','article','transcript','lesson-notes','letter','treatise','research')),
	number_key TEXT NOT NULL, gregorian TEXT NOT NULL, locator TEXT NOT NULL,
	original_record TEXT NOT NULL, sha256 TEXT NOT NULL CHECK(length(sha256)=64),
	FOREIGN KEY(release_id,edition_id) REFERENCES edition_releases(id,edition_id),
	UNIQUE(release_id,upstream_id), UNIQUE(release_id,position)
) STRICT;
CREATE INDEX writing_numbers ON writing_entries(number_key,release_id) WHERE number_key<>'';
CREATE INDEX writing_publication ON writing_entries(resource_type,gregorian,version_id);
CREATE TABLE writing_credits (
	version_id TEXT NOT NULL REFERENCES writing_entries(version_id),
	agent_id TEXT NOT NULL REFERENCES agents(id),
	role TEXT NOT NULL CHECK(role IN('author','institution','signatory','speaker','editor','translator','compiler','publisher','operator')),
	position INTEGER NOT NULL CHECK(position>0),
	PRIMARY KEY(version_id,position), UNIQUE(version_id,agent_id,role)
) STRICT;
CREATE INDEX writing_credits_agent ON writing_credits(agent_id,version_id,role);
CREATE TABLE writing_subjects (
	version_id TEXT NOT NULL REFERENCES writing_entries(version_id),
	topic_id TEXT NOT NULL, origin TEXT NOT NULL CHECK(origin IN('editorial','source')),
	label TEXT NOT NULL,
	PRIMARY KEY(version_id,topic_id,origin)
) STRICT;
CREATE INDEX writing_subjects_topic ON writing_subjects(topic_id,version_id);
CREATE TABLE writing_components (
	passage_id INTEGER PRIMARY KEY REFERENCES passages(id),
	role TEXT NOT NULL CHECK(role IN('question','answer','body','title','heading','note','reference','editorial')),
	store TEXT NOT NULL CHECK(store IN('allow','deny','unknown')),
	display TEXT NOT NULL CHECK(display IN('allow','deny','unknown')),
	"index" TEXT NOT NULL CHECK("index" IN('allow','deny','unknown')),
	export TEXT NOT NULL CHECK(export IN('allow','deny','unknown'))
) STRICT;
CREATE TABLE writing_relationships (
	passage_id INTEGER NOT NULL REFERENCES writing_components(passage_id),
	kind TEXT NOT NULL,
	state TEXT NOT NULL CHECK(state IN('verified-local','verified-external','ambiguous','unresolved')),
	target_version TEXT REFERENCES document_versions(id), external_url TEXT, target_ordinal INTEGER CHECK(target_ordinal BETWEEN 0 AND 63),
	evidence TEXT NOT NULL,
	CHECK((target_ordinal IS NOT NULL)=(kind='hadith-grade' AND state='verified-local')),
	CHECK((state='verified-local')=(target_version IS NOT NULL)),
	CHECK((state='verified-external')=(external_url IS NOT NULL)),
	CHECK(state NOT IN('verified-local','verified-external') OR length(evidence)>0),
	UNIQUE(passage_id,kind,state,target_version,external_url)
) STRICT;
CREATE INDEX writing_relationship_from ON writing_relationships(passage_id);
CREATE INDEX writing_relationship_to ON writing_relationships(target_version,kind);
CREATE TABLE external_resources (
	id TEXT PRIMARY KEY, source_id TEXT NOT NULL REFERENCES sources(id),
	agent_id TEXT REFERENCES agents(id), kind TEXT NOT NULL CHECK(kind IN('fatwa','article','catalogue','book','lesson')),
	url TEXT NOT NULL UNIQUE, language TEXT NOT NULL, published TEXT NOT NULL,
	description TEXT NOT NULL, verified_at TEXT NOT NULL, topic_id TEXT REFERENCES writing_topics(id)
) STRICT;
CREATE INDEX external_resources_source ON external_resources(source_id,kind);
CREATE TRIGGER enforce_writing_owner BEFORE INSERT ON writing_entries
WHEN NOT EXISTS(SELECT 1 FROM document_versions v JOIN edition_releases r ON r.id=v.release_id JOIN editions e ON e.id=v.edition_id JOIN works w ON w.id=e.work_id WHERE v.id=NEW.version_id AND v.release_id=NEW.release_id AND v.edition_id=NEW.edition_id AND r.state='staged' AND (w.kind='fatwa' AND NEW.resource_type='fatwa' OR w.kind='article' AND NEW.resource_type<>'fatwa'))
BEGIN SELECT RAISE(ABORT,'writing entry ownership mismatch'); END;
CREATE TRIGGER enforce_writing_component BEFORE INSERT ON writing_components
WHEN NOT EXISTS(SELECT 1 FROM passages p JOIN writing_entries b ON b.version_id=p.version_id JOIN edition_releases r ON r.id=b.release_id WHERE p.id=NEW.passage_id AND r.state='staged' AND (p.ordinal<>0 OR NEW.role=CASE WHEN b.resource_type='fatwa' THEN 'answer' ELSE 'body' END))
BEGIN SELECT RAISE(ABORT,'writing component ownership mismatch'); END;
CREATE TRIGGER enforce_writing_credit_owner BEFORE INSERT ON writing_credits
WHEN NOT EXISTS(SELECT 1 FROM writing_entries w JOIN edition_releases r ON r.id=w.release_id WHERE w.version_id=NEW.version_id AND r.state='staged')
BEGIN SELECT RAISE(ABORT,'writing credit ownership mismatch'); END;
CREATE TRIGGER enforce_writing_subject_owner BEFORE INSERT ON writing_subjects
WHEN NOT EXISTS(SELECT 1 FROM writing_entries w JOIN edition_releases r ON r.id=w.release_id WHERE w.version_id=NEW.version_id AND r.state='staged')
BEGIN SELECT RAISE(ABORT,'writing subject ownership mismatch'); END;
CREATE TRIGGER enforce_writing_relationship_owner BEFORE INSERT ON writing_relationships
WHEN NOT EXISTS(SELECT 1 FROM passages p JOIN writing_entries w ON w.version_id=p.version_id JOIN edition_releases r ON r.id=w.release_id WHERE p.id=NEW.passage_id AND r.state='staged')
BEGIN SELECT RAISE(ABORT,'writing relationship ownership mismatch'); END;
CREATE TRIGGER immutable_writing_entry_update BEFORE UPDATE ON writing_entries BEGIN SELECT RAISE(ABORT,'immutable writing provenance'); END;
CREATE TRIGGER immutable_writing_entry_delete BEFORE DELETE ON writing_entries BEGIN SELECT RAISE(ABORT,'immutable writing provenance'); END;
CREATE TRIGGER immutable_writing_credit_update BEFORE UPDATE ON writing_credits BEGIN SELECT RAISE(ABORT,'immutable writing provenance'); END;
CREATE TRIGGER immutable_writing_credit_delete BEFORE DELETE ON writing_credits BEGIN SELECT RAISE(ABORT,'immutable writing provenance'); END;
CREATE TRIGGER immutable_writing_subject_update BEFORE UPDATE ON writing_subjects BEGIN SELECT RAISE(ABORT,'immutable writing provenance'); END;
CREATE TRIGGER immutable_writing_subject_delete BEFORE DELETE ON writing_subjects BEGIN SELECT RAISE(ABORT,'immutable writing provenance'); END;
CREATE TRIGGER immutable_writing_component_update BEFORE UPDATE OF passage_id,role ON writing_components BEGIN SELECT RAISE(ABORT,'immutable writing provenance'); END;
CREATE TRIGGER immutable_writing_component_delete BEFORE DELETE ON writing_components BEGIN SELECT RAISE(ABORT,'immutable writing provenance'); END;
CREATE TRIGGER immutable_writing_relation_update BEFORE UPDATE ON writing_relationships BEGIN SELECT RAISE(ABORT,'immutable writing provenance'); END;
CREATE TRIGGER immutable_writing_relation_delete BEFORE DELETE ON writing_relationships BEGIN SELECT RAISE(ABORT,'immutable writing provenance'); END;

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
			OR (w.kind IN('fatwa','article') AND ir.parser_version='writing-jsonl-v1' AND EXISTS(SELECT 1 FROM writing_entries we JOIN passages body ON body.version_id=we.version_id AND body.ordinal=0 JOIN writing_components wc ON wc.passage_id=body.id WHERE we.version_id=v.id AND we.edition_id=e.id AND we.release_id=r.id AND wc.store='allow' AND wc.display='allow'))
			OR (w.kind='book' AND ir.parser_version IN('openiti-v1','book-jsonl-v1') AND EXISTS(SELECT 1 FROM book_entries be JOIN passages body ON body.version_id=be.version_id AND body.ordinal=0 JOIN book_components bc ON bc.passage_id=body.id WHERE be.version_id=v.id AND be.edition_id=e.id AND be.release_id=r.id AND bc.store='allow' AND bc.display='allow'))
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

