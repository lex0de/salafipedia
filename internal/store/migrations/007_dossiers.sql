-- Salafipedia - Developed by lex0de (lex0de@tuta.com)
-- salafipedia/internal/store/migrations/007_dossiers.sql

CREATE TABLE dossiers (
	slug TEXT PRIMARY KEY,
	created_at TEXT NOT NULL,
	synthetic INTEGER NOT NULL CHECK(synthetic IN(0,1))
) STRICT;
CREATE TABLE dossier_revisions (
	slug TEXT NOT NULL REFERENCES dossiers(slug),
	number INTEGER NOT NULL CHECK(number>0),
	digest TEXT NOT NULL CHECK(length(digest)=64),
	created_at TEXT NOT NULL,
	authoring TEXT NOT NULL CHECK(json_valid(authoring)),
	PRIMARY KEY(slug,number),
	UNIQUE(slug,number,digest)
) STRICT;
CREATE TABLE dossier_sections (
	slug TEXT NOT NULL,
	revision INTEGER NOT NULL,
	id TEXT NOT NULL,
	position INTEGER NOT NULL CHECK(position>0),
	PRIMARY KEY(slug,revision,id),
	UNIQUE(slug,revision,position),
	FOREIGN KEY(slug,revision) REFERENCES dossier_revisions(slug,number) DEFERRABLE INITIALLY DEFERRED
) STRICT;
CREATE TABLE dossier_topics (
	slug TEXT NOT NULL,
	revision INTEGER NOT NULL,
	topic TEXT NOT NULL,
	PRIMARY KEY(slug,revision,topic),
	FOREIGN KEY(slug,revision) REFERENCES dossier_revisions(slug,number) DEFERRABLE INITIALLY DEFERRED
) STRICT;
CREATE INDEX dossiers_by_topic ON dossier_topics(topic,slug,revision);
CREATE TABLE dossier_evidence (
	slug TEXT NOT NULL,
	revision INTEGER NOT NULL,
	section TEXT NOT NULL,
	position INTEGER NOT NULL CHECK(position>0),
	passage INTEGER REFERENCES passages(id),
	citation TEXT REFERENCES citations(id),
	version TEXT REFERENCES document_versions(id),
	external TEXT,
	external_url TEXT,
	external_stamp TEXT,
	active_release TEXT,
	CHECK((passage IS NOT NULL AND citation IS NOT NULL AND version IS NOT NULL AND external IS NULL AND external_url IS NULL AND external_stamp IS NULL AND active_release IS NOT NULL)
		OR (passage IS NULL AND citation IS NULL AND version IS NULL AND external IS NOT NULL AND external_url IS NOT NULL AND length(external_stamp) BETWEEN 1 AND 8192 AND active_release IS NULL)),
	PRIMARY KEY(slug,revision,section,position),
	FOREIGN KEY(slug,revision,section) REFERENCES dossier_sections(slug,revision,id) DEFERRABLE INITIALLY DEFERRED
) STRICT;
CREATE INDEX dossier_source_dependencies ON dossier_evidence(version,slug,revision) WHERE version IS NOT NULL;
CREATE INDEX dossier_external_dependencies ON dossier_evidence(external,slug,revision) WHERE external IS NOT NULL;
CREATE TRIGGER dossier_exact_target BEFORE INSERT ON dossier_evidence
WHEN NEW.passage IS NOT NULL AND NOT EXISTS(
	SELECT 1 FROM passages p JOIN citations c ON c.version_id=p.version_id
	WHERE p.id=NEW.passage AND p.version_id=NEW.version AND c.id=NEW.citation)
BEGIN SELECT RAISE(ABORT,'dossier passage/citation ownership mismatch'); END;

CREATE TRIGGER dossier_exact_external BEFORE INSERT ON dossier_evidence
WHEN NEW.external IS NOT NULL AND NOT EXISTS(SELECT 1 FROM external_resources WHERE id=NEW.external AND url=NEW.external_url)
BEGIN SELECT RAISE(ABORT,'dossier external catalogue identity mismatch'); END;

CREATE TABLE dossier_reviews (
	id INTEGER PRIMARY KEY,
	slug TEXT NOT NULL,
	revision INTEGER NOT NULL,
	digest TEXT NOT NULL,
	action TEXT NOT NULL CHECK(action IN('submit','reviewed','changes-requested')),
	reviewer TEXT NOT NULL,
	findings TEXT NOT NULL,
	recorded_at TEXT NOT NULL,
	CHECK((action='submit' AND reviewer='' AND findings='') OR (action<>'submit' AND length(trim(reviewer))>0 AND length(trim(findings))>0)),
	FOREIGN KEY(slug,revision,digest) REFERENCES dossier_revisions(slug,number,digest)
) STRICT;
CREATE INDEX dossier_review_history ON dossier_reviews(slug,revision,id);
CREATE TABLE dossier_publications (
	id INTEGER PRIMARY KEY,
	slug TEXT NOT NULL,
	revision INTEGER NOT NULL,
	digest TEXT NOT NULL,
	action TEXT NOT NULL CHECK(action IN('publish','withdraw')),
	review INTEGER REFERENCES dossier_reviews(id),
	operator TEXT NOT NULL CHECK(length(trim(operator))>0),
	reason TEXT NOT NULL,
	recorded_at TEXT NOT NULL,
	CHECK((action='publish' AND review IS NOT NULL) OR (action='withdraw' AND review IS NULL AND length(trim(reason))>0)),
	FOREIGN KEY(slug,revision,digest) REFERENCES dossier_revisions(slug,number,digest)
) STRICT;
CREATE INDEX dossier_publication_history ON dossier_publications(slug,id);
CREATE UNIQUE INDEX dossier_published_revision ON dossier_publications(slug,revision) WHERE action='publish';
CREATE TRIGGER dossier_qualified_publication BEFORE INSERT ON dossier_publications
WHEN NEW.action='publish' AND NOT EXISTS(SELECT 1 FROM dossier_reviews r WHERE r.id=NEW.review AND r.slug=NEW.slug
	AND r.revision=NEW.revision AND r.digest=NEW.digest AND r.action='reviewed'
	AND r.id=(SELECT max(x.id) FROM dossier_reviews x WHERE x.slug=NEW.slug AND x.revision=NEW.revision))
BEGIN SELECT RAISE(ABORT,'exact qualified dossier review required'); END;
CREATE VIEW dossier_public_revisions AS
SELECT p.* FROM dossier_publications p JOIN dossiers d ON d.slug=p.slug JOIN library_state ls ON ls.id=1
WHERE p.action='publish' AND (d.synthetic=0 OR ls.development=1)
AND NOT EXISTS(SELECT 1 FROM dossier_publications x WHERE x.slug=p.slug AND x.id>p.id AND x.action='withdraw');
CREATE VIEW dossier_current AS
SELECT p.* FROM dossier_public_revisions p WHERE p.id=(SELECT max(x.id) FROM dossier_publications x WHERE x.slug=p.slug);
CREATE VIRTUAL TABLE dossier_fts USING fts5(original,normalized,tokenize="unicode61 remove_diacritics 0 categories 'L* N* Co Mn Mc Me'");

CREATE TRIGGER dossier_sealed_sections BEFORE INSERT ON dossier_sections
WHEN EXISTS(SELECT 1 FROM dossier_revisions WHERE slug=NEW.slug AND number=NEW.revision)
BEGIN SELECT RAISE(ABORT,'sealed dossier revision'); END;
CREATE TRIGGER dossier_sealed_topics BEFORE INSERT ON dossier_topics
WHEN EXISTS(SELECT 1 FROM dossier_revisions WHERE slug=NEW.slug AND number=NEW.revision)
BEGIN SELECT RAISE(ABORT,'sealed dossier revision'); END;
CREATE TRIGGER dossier_sealed_evidence BEFORE INSERT ON dossier_evidence
WHEN EXISTS(SELECT 1 FROM dossier_revisions WHERE slug=NEW.slug AND number=NEW.revision)
BEGIN SELECT RAISE(ABORT,'sealed dossier revision'); END;
CREATE TRIGGER immutable_dossiers_update BEFORE UPDATE ON dossiers BEGIN SELECT RAISE(ABORT,'immutable dossier history'); END;
CREATE TRIGGER immutable_dossiers_delete BEFORE DELETE ON dossiers BEGIN SELECT RAISE(ABORT,'immutable dossier history'); END;
CREATE TRIGGER immutable_dossier_revisions_update BEFORE UPDATE ON dossier_revisions BEGIN SELECT RAISE(ABORT,'immutable dossier history'); END;
CREATE TRIGGER immutable_dossier_revisions_delete BEFORE DELETE ON dossier_revisions BEGIN SELECT RAISE(ABORT,'immutable dossier history'); END;
CREATE TRIGGER immutable_dossier_sections_update BEFORE UPDATE ON dossier_sections BEGIN SELECT RAISE(ABORT,'immutable dossier history'); END;
CREATE TRIGGER immutable_dossier_sections_delete BEFORE DELETE ON dossier_sections BEGIN SELECT RAISE(ABORT,'immutable dossier history'); END;
CREATE TRIGGER immutable_dossier_topics_update BEFORE UPDATE ON dossier_topics BEGIN SELECT RAISE(ABORT,'immutable dossier history'); END;
CREATE TRIGGER immutable_dossier_topics_delete BEFORE DELETE ON dossier_topics BEGIN SELECT RAISE(ABORT,'immutable dossier history'); END;
CREATE TRIGGER immutable_dossier_evidence_update BEFORE UPDATE ON dossier_evidence BEGIN SELECT RAISE(ABORT,'immutable dossier history'); END;
CREATE TRIGGER immutable_dossier_evidence_delete BEFORE DELETE ON dossier_evidence BEGIN SELECT RAISE(ABORT,'immutable dossier history'); END;
CREATE TRIGGER immutable_dossier_reviews_update BEFORE UPDATE ON dossier_reviews BEGIN SELECT RAISE(ABORT,'immutable dossier history'); END;
CREATE TRIGGER immutable_dossier_reviews_delete BEFORE DELETE ON dossier_reviews BEGIN SELECT RAISE(ABORT,'immutable dossier history'); END;
CREATE TRIGGER immutable_dossier_publications_update BEFORE UPDATE ON dossier_publications BEGIN SELECT RAISE(ABORT,'immutable dossier history'); END;
CREATE TRIGGER immutable_dossier_publications_delete BEFORE DELETE ON dossier_publications BEGIN SELECT RAISE(ABORT,'immutable dossier history'); END;
