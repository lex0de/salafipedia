-- Salafipedia - Developed by lex0de (lex0de@tuta.com)
-- salafipedia/internal/qualification/schema.sql

-- Synthetic experiment only, not an application migration.
CREATE TABLE parents (
	id INTEGER PRIMARY KEY
);

CREATE TABLE documents (
	id INTEGER PRIMARY KEY,
	parent_id INTEGER NOT NULL REFERENCES parents(id),
	original TEXT NOT NULL,
	normalized TEXT NOT NULL,
	aliases TEXT NOT NULL
);

CREATE VIRTUAL TABLE original_fts USING fts5(
	original,
	content='documents',
	content_rowid='id',
	tokenize="unicode61 remove_diacritics 0 categories 'L* N* Co Mn Mc Me'"
);

CREATE VIRTUAL TABLE normalized_fts USING fts5(
	normalized,
	aliases,
	content='documents',
	content_rowid='id',
	tokenize="unicode61 remove_diacritics 0 categories 'L* N* Co Mn Mc Me'"
);

INSERT INTO parents(id) VALUES (1);
