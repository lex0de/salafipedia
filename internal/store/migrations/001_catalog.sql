-- Salafipedia - Developed by lex0de (lex0de@tuta.com)
-- salafipedia/internal/store/migrations/001_catalog.sql

CREATE TABLE library_state (
	id INTEGER PRIMARY KEY CHECK (id=1),
	development INTEGER NOT NULL DEFAULT 0 CHECK (development IN (0,1)),
	generation INTEGER NOT NULL DEFAULT 0,
	registry_hash TEXT NOT NULL
) STRICT;
INSERT INTO library_state(id,registry_hash) VALUES(1,'');
CREATE TABLE registry_snapshots (
	sha256 TEXT PRIMARY KEY CHECK(length(sha256)=64),
	original BLOB NOT NULL
) STRICT;
CREATE TABLE sources (
	id TEXT PRIMARY KEY,
	status TEXT NOT NULL CHECK(status IN ('approved','conditional','unknown','link-only','rejected')),
	enabled INTEGER NOT NULL CHECK(enabled IN(0,1)),
	synthetic INTEGER NOT NULL DEFAULT 0 CHECK(synthetic IN(0,1)),
	public_metadata TEXT NOT NULL
) STRICT;
CREATE TABLE agents (id TEXT PRIMARY KEY, name TEXT NOT NULL, synthetic INTEGER NOT NULL CHECK(synthetic IN(0,1))) STRICT;
CREATE TABLE agent_aliases (agent_id TEXT NOT NULL REFERENCES agents(id), alias TEXT NOT NULL, PRIMARY KEY(agent_id,alias)) STRICT;
CREATE TABLE works (id TEXT PRIMARY KEY, title TEXT NOT NULL, kind TEXT NOT NULL) STRICT;
CREATE TABLE work_contributors (work_id TEXT NOT NULL REFERENCES works(id), agent_id TEXT NOT NULL REFERENCES agents(id), role TEXT NOT NULL CHECK(role IN('author','editor')), PRIMARY KEY(work_id,agent_id,role)) STRICT;
CREATE TABLE editions (
	id TEXT PRIMARY KEY,
	work_id TEXT NOT NULL REFERENCES works(id),
	source_id TEXT NOT NULL REFERENCES sources(id),
	title TEXT NOT NULL,
	language TEXT NOT NULL,
	statement TEXT NOT NULL,
	active_release_id TEXT,
	UNIQUE(id,source_id),
	FOREIGN KEY(active_release_id,id) REFERENCES edition_releases(id,edition_id) DEFERRABLE INITIALLY DEFERRED
) STRICT;
CREATE TABLE edition_contributors (edition_id TEXT NOT NULL REFERENCES editions(id), agent_id TEXT NOT NULL REFERENCES agents(id), role TEXT NOT NULL CHECK(role IN('translator','editor')), PRIMARY KEY(edition_id,agent_id,role)) STRICT;
CREATE TABLE rights_grants (
	id INTEGER PRIMARY KEY,
	source_id TEXT NOT NULL REFERENCES sources(id),
	edition_id TEXT,
	fetch TEXT NOT NULL CHECK(fetch IN('allow','deny','unknown')),
	store TEXT NOT NULL CHECK(store IN('allow','deny','unknown')),
	"index" TEXT NOT NULL CHECK("index" IN('allow','deny','unknown')),
	display TEXT NOT NULL CHECK(display IN('allow','deny','unknown')),
	export TEXT NOT NULL CHECK(export IN('allow','deny','unknown')),
	redistribute TEXT NOT NULL CHECK(redistribute IN('allow','deny','unknown')),
	evidence TEXT NOT NULL,
	FOREIGN KEY(edition_id,source_id) REFERENCES editions(id,source_id)
) STRICT;
CREATE UNIQUE INDEX source_grant ON rights_grants(source_id) WHERE edition_id IS NULL;
CREATE UNIQUE INDEX edition_grant ON rights_grants(edition_id) WHERE edition_id IS NOT NULL;
CREATE TABLE source_revisions (
	id TEXT PRIMARY KEY,
	source_id TEXT NOT NULL REFERENCES sources(id),
	upstream_version TEXT NOT NULL,
	manifest_hash TEXT NOT NULL CHECK(length(manifest_hash)=64),
	retrieved_at TEXT NOT NULL,
	UNIQUE(id,source_id)
) STRICT;
CREATE TABLE artifacts (
	id TEXT PRIMARY KEY,
	revision_id TEXT NOT NULL REFERENCES source_revisions(id),
	sha256 TEXT NOT NULL CHECK(length(sha256)=64),
	bytes INTEGER NOT NULL CHECK(bytes>=0),
	format TEXT NOT NULL,
	locator TEXT NOT NULL,
	parser_version TEXT NOT NULL,
	UNIQUE(id,revision_id)
) STRICT;
CREATE TABLE edition_releases (
	id TEXT PRIMARY KEY,
	edition_id TEXT NOT NULL,
	source_id TEXT NOT NULL,
	revision_id TEXT NOT NULL,
	state TEXT NOT NULL CHECK(state IN('staged','published','withdrawn')),
	published_at TEXT,
	UNIQUE(id,edition_id),
	UNIQUE(id,revision_id),
	FOREIGN KEY(edition_id,source_id) REFERENCES editions(id,source_id),
	FOREIGN KEY(revision_id,source_id) REFERENCES source_revisions(id,source_id)
) STRICT;
CREATE TABLE documents (
	id TEXT PRIMARY KEY,
	edition_id TEXT NOT NULL REFERENCES editions(id),
	upstream_key TEXT NOT NULL,
	UNIQUE(edition_id,upstream_key),
	UNIQUE(id,edition_id)
) STRICT;
CREATE TABLE document_versions (
	id TEXT PRIMARY KEY,
	document_id TEXT NOT NULL,
	edition_id TEXT NOT NULL,
	release_id TEXT NOT NULL,
	revision_id TEXT NOT NULL,
	artifact_id TEXT NOT NULL,
	title TEXT NOT NULL,
	source_url TEXT NOT NULL,
	record_locator TEXT NOT NULL,
	UNIQUE(document_id,release_id),
	FOREIGN KEY(document_id,edition_id) REFERENCES documents(id,edition_id),
	FOREIGN KEY(release_id,edition_id) REFERENCES edition_releases(id,edition_id),
	FOREIGN KEY(release_id,revision_id) REFERENCES edition_releases(id,revision_id),
	FOREIGN KEY(artifact_id,revision_id) REFERENCES artifacts(id,revision_id)
) STRICT;
CREATE TABLE passages (
	id INTEGER PRIMARY KEY,
	version_id TEXT NOT NULL REFERENCES document_versions(id),
	source_key TEXT NOT NULL,
	ordinal INTEGER NOT NULL CHECK(ordinal>=0),
	language TEXT NOT NULL,
	original TEXT NOT NULL,
	sha256 TEXT NOT NULL CHECK(length(sha256)=64),
	UNIQUE(version_id,source_key),
	UNIQUE(version_id,ordinal)
) STRICT;
CREATE TABLE editorial_reviews (
	id INTEGER PRIMARY KEY,
	version_id TEXT NOT NULL REFERENCES document_versions(id),
	reviewer TEXT NOT NULL,
	status TEXT NOT NULL CHECK(status IN('synthetic-reviewed','awaiting-review','rejected')),
	reviewed_at TEXT NOT NULL,
	note TEXT NOT NULL
) STRICT;
CREATE TABLE citations (id TEXT PRIMARY KEY, version_id TEXT NOT NULL UNIQUE REFERENCES document_versions(id), locator TEXT NOT NULL) STRICT;
CREATE TABLE search_projections (
	passage_id INTEGER PRIMARY KEY REFERENCES passages(id),
	normalized TEXT NOT NULL,
	aliases TEXT NOT NULL,
	normalizer_version TEXT NOT NULL
) STRICT;
CREATE VIEW indexed_originals AS SELECT p.id,p.original FROM passages p JOIN search_projections sp ON sp.passage_id=p.id;
CREATE VIRTUAL TABLE original_fts USING fts5(original, content='indexed_originals', content_rowid='id', tokenize="unicode61 remove_diacritics 0 categories 'L* N* Co Mn Mc Me'");
CREATE VIRTUAL TABLE normalized_fts USING fts5(normalized,aliases, content='search_projections', content_rowid='passage_id', tokenize="unicode61 remove_diacritics 0 categories 'L* N* Co Mn Mc Me'");

-- No real corpus can be admitted by this scaffold. Both source and edition grants
-- must allow storage/display; search additionally checks both index decisions.
CREATE VIEW readable_versions AS
SELECT v.*, e.title AS edition_title, e.language AS edition_language,
	e.statement AS edition_statement, e.work_id, e.source_id, w.title AS work_title,
	w.kind, s.synthetic, sg."index" AS source_index, eg."index" AS edition_index
FROM document_versions v
JOIN editions e ON e.id=v.edition_id
JOIN works w ON w.id=e.work_id
JOIN sources s ON s.id=e.source_id
JOIN edition_releases r ON r.id=v.release_id
JOIN rights_grants sg ON sg.source_id=s.id AND sg.edition_id IS NULL
JOIN rights_grants eg ON eg.edition_id=e.id
JOIN library_state ls ON ls.id=1
WHERE s.enabled=1 AND s.status='approved' AND s.synthetic=1 AND ls.development=1
AND r.state='published' AND e.active_release_id=r.id
AND sg.store='allow' AND eg.store='allow' AND sg.display='allow' AND eg.display='allow'
AND EXISTS(SELECT 1 FROM editorial_reviews er WHERE er.version_id=v.id AND er.status='synthetic-reviewed')
AND NOT EXISTS(SELECT 1 FROM editorial_reviews er WHERE er.version_id=v.id AND er.status='rejected');

CREATE TRIGGER immutable_versions_update BEFORE UPDATE ON document_versions BEGIN SELECT RAISE(ABORT,'immutable document version'); END;
CREATE TRIGGER immutable_versions_delete BEFORE DELETE ON document_versions BEGIN SELECT RAISE(ABORT,'immutable document version'); END;
CREATE TRIGGER immutable_passages_update BEFORE UPDATE ON passages BEGIN SELECT RAISE(ABORT,'immutable original'); END;
CREATE TRIGGER immutable_passages_delete BEFORE DELETE ON passages BEGIN SELECT RAISE(ABORT,'immutable original'); END;
CREATE TRIGGER immutable_reviews_update BEFORE UPDATE ON editorial_reviews BEGIN SELECT RAISE(ABORT,'append-only review'); END;
CREATE TRIGGER immutable_reviews_delete BEFORE DELETE ON editorial_reviews BEGIN SELECT RAISE(ABORT,'append-only review'); END;
CREATE TRIGGER published_versions_insert BEFORE INSERT ON document_versions
WHEN (SELECT state FROM edition_releases WHERE id=NEW.release_id)!='staged'
BEGIN SELECT RAISE(ABORT,'versions require a staged release'); END;
CREATE TRIGGER published_passages_insert BEFORE INSERT ON passages
WHEN (SELECT r.state FROM document_versions v JOIN edition_releases r ON r.id=v.release_id WHERE v.id=NEW.version_id)!='staged'
BEGIN SELECT RAISE(ABORT,'original passages require a staged release'); END;
