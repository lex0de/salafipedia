-- Salafipedia - Developed by lex0de (lex0de@tuta.com)
-- salafipedia/internal/store/migrations/002_quran.sql

CREATE TABLE quran_numbering (id TEXT PRIMARY KEY, evidence TEXT NOT NULL, metadata_sha256 TEXT NOT NULL) STRICT;
INSERT INTO quran_numbering VALUES('hafs-6236','https://tanzil.net/res/text/metadata/quran-data.xml','8867c1d88191472adec9db694b3cd9f135b1a2ef580574d32cf888dcb22c5c7a');
CREATE TABLE quran_surahs (
	scheme TEXT NOT NULL REFERENCES quran_numbering(id), number INTEGER NOT NULL CHECK(number BETWEEN 1 AND 114),
	expected INTEGER NOT NULL CHECK(expected>0), arabic TEXT NOT NULL, latin TEXT NOT NULL, english TEXT NOT NULL,
	classification TEXT NOT NULL, PRIMARY KEY(scheme,number)
) STRICT;
CREATE TABLE quran_edition_conventions (
	edition_id TEXT PRIMARY KEY REFERENCES editions(id), scheme TEXT NOT NULL REFERENCES quran_numbering(id),
	role TEXT NOT NULL CHECK(role IN('arabic','translation','transliteration')),
	conventions TEXT NOT NULL, notice TEXT NOT NULL, requires_current INTEGER NOT NULL CHECK(requires_current IN(0,1))
) STRICT;
CREATE TABLE import_runs (
	id TEXT PRIMARY KEY, source_id TEXT NOT NULL REFERENCES sources(id), edition_id TEXT NOT NULL,
	upstream_version TEXT NOT NULL, artifact_hash TEXT NOT NULL CHECK(length(artifact_hash)=64),
	artifact_bytes INTEGER NOT NULL CHECK(artifact_bytes>0), parser_version TEXT NOT NULL,
	registry_hash TEXT NOT NULL, specification TEXT NOT NULL,
	state TEXT NOT NULL CHECK(state IN('staging','dry-run','validation-failed','awaiting-review','approved','published')),
	created_at TEXT NOT NULL, report TEXT NOT NULL, report_hash TEXT NOT NULL,
	synthetic INTEGER NOT NULL CHECK(synthetic IN(0,1)), release_id TEXT REFERENCES edition_releases(id), front_matter TEXT NOT NULL DEFAULT ''
) STRICT;
CREATE TABLE staged_quran (
	run_id TEXT NOT NULL REFERENCES import_runs(id), surah INTEGER NOT NULL, ayah INTEGER NOT NULL,
	original TEXT NOT NULL, header TEXT NOT NULL, notes TEXT NOT NULL, upstream_id TEXT NOT NULL,
	record_hash TEXT NOT NULL CHECK(length(record_hash)=64), PRIMARY KEY(run_id,surah,ayah)
) STRICT;
CREATE TABLE import_reviews (
	id INTEGER PRIMARY KEY, run_id TEXT NOT NULL REFERENCES import_runs(id), report_hash TEXT NOT NULL,
	reviewer TEXT NOT NULL CHECK(length(reviewer)>0), reviewed_at TEXT NOT NULL,
	publication_authorized INTEGER NOT NULL CHECK(publication_authorized=1),
	synthetic INTEGER NOT NULL CHECK(synthetic IN(0,1)), attestation TEXT NOT NULL
) STRICT;
CREATE TRIGGER immutable_import_review_update BEFORE UPDATE ON import_reviews BEGIN SELECT RAISE(ABORT,'append-only import review'); END;
CREATE TRIGGER immutable_import_review_delete BEFORE DELETE ON import_reviews BEGIN SELECT RAISE(ABORT,'append-only import review'); END;
CREATE TABLE release_admissions (
	release_id TEXT PRIMARY KEY REFERENCES edition_releases(id), run_id TEXT NOT NULL UNIQUE REFERENCES import_runs(id),
	review_id INTEGER NOT NULL REFERENCES import_reviews(id), synthetic INTEGER NOT NULL CHECK(synthetic IN(0,1))
) STRICT;
CREATE TABLE source_checks (
	source_id TEXT PRIMARY KEY REFERENCES sources(id), version TEXT NOT NULL, checked_at TEXT NOT NULL, valid_until TEXT NOT NULL
) STRICT;
CREATE TABLE quran_verses (
	version_id TEXT PRIMARY KEY REFERENCES document_versions(id), release_id TEXT NOT NULL REFERENCES edition_releases(id),
	scheme TEXT NOT NULL, surah INTEGER NOT NULL, ayah INTEGER NOT NULL CHECK(ayah>0), upstream_id TEXT NOT NULL,
	FOREIGN KEY(scheme,surah) REFERENCES quran_surahs(scheme,number), UNIQUE(release_id,scheme,surah,ayah)
) STRICT;
CREATE INDEX quran_key ON quran_verses(scheme,surah,ayah,release_id);
CREATE TABLE quran_edition_links (
	edition_id TEXT NOT NULL REFERENCES editions(id), arabic_edition_id TEXT NOT NULL REFERENCES editions(id),
	relationship TEXT NOT NULL CHECK(relationship IN('translation','transliteration')),
	evidence TEXT NOT NULL, PRIMARY KEY(edition_id,arabic_edition_id)
) STRICT;
CREATE TRIGGER quran_verse_owner BEFORE INSERT ON quran_verses
WHEN (SELECT release_id FROM document_versions WHERE id=NEW.version_id)!=NEW.release_id
OR NEW.ayah>(SELECT expected FROM quran_surahs WHERE scheme=NEW.scheme AND number=NEW.surah)
BEGIN SELECT RAISE(ABORT,'Quran ownership or numbering mismatch'); END;
CREATE TRIGGER quran_verse_update BEFORE UPDATE ON quran_verses BEGIN SELECT RAISE(ABORT,'immutable Quran key'); END;
CREATE TABLE passage_roles (
	passage_id INTEGER PRIMARY KEY REFERENCES passages(id), role TEXT NOT NULL CHECK(role IN('verse','note'))
) STRICT;
CREATE TABLE quran_headers (
	release_id TEXT NOT NULL REFERENCES edition_releases(id), surah INTEGER NOT NULL,
	original TEXT NOT NULL, sha256 TEXT NOT NULL CHECK(length(sha256)=64), PRIMARY KEY(release_id,surah)
) STRICT;
CREATE TABLE quran_release_details (
	release_id TEXT PRIMARY KEY REFERENCES edition_releases(id), notice TEXT NOT NULL, front_matter TEXT NOT NULL, conventions TEXT NOT NULL
) STRICT;
CREATE TRIGGER immutable_quran_header_update BEFORE UPDATE ON quran_headers BEGIN SELECT RAISE(ABORT,'immutable original heading'); END;
CREATE TRIGGER immutable_quran_header_delete BEFORE DELETE ON quran_headers BEGIN SELECT RAISE(ABORT,'immutable original heading'); END;
CREATE TRIGGER staged_quran_header_insert BEFORE INSERT ON quran_headers
WHEN (SELECT state FROM edition_releases WHERE id=NEW.release_id)!='staged'
BEGIN SELECT RAISE(ABORT,'headings require a staged release'); END;
CREATE TRIGGER immutable_quran_details BEFORE UPDATE ON quran_release_details BEGIN SELECT RAISE(ABORT,'immutable release details'); END;
CREATE TRIGGER immutable_quran_admission_update BEFORE UPDATE ON release_admissions BEGIN SELECT RAISE(ABORT,'immutable admission'); END;
CREATE TRIGGER immutable_quran_admission_delete BEFORE DELETE ON release_admissions BEGIN SELECT RAISE(ABORT,'immutable admission'); END;

DROP VIEW readable_versions;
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
		JOIN quran_edition_conventions c ON c.edition_id=e.id JOIN source_revisions rev ON rev.id=r.revision_id
		WHERE a.release_id=r.id AND ir.release_id=r.id AND ir.state='published'
		AND ir.edition_id=e.id AND ir.source_id=s.id AND ir.report_hash=review.report_hash
		AND review.run_id=ir.id AND review.publication_authorized=1 AND review.synthetic=s.synthetic AND a.synthetic=s.synthetic
		AND (s.synthetic=0 OR ls.development=1)
		AND (c.requires_current=0 OR EXISTS(SELECT 1 FROM source_checks sc WHERE sc.source_id=s.id AND sc.version=rev.upstream_version AND sc.valid_until>strftime('%Y-%m-%dT%H:%M:%SZ','now')))
	)
);
CREATE VIEW readable_versions AS SELECT p.* FROM permitted_versions p JOIN editions e ON e.id=p.edition_id WHERE e.active_release_id=p.release_id;
