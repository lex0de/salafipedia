// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/store/dossier_search.go

package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/lex0de/salafipedia/internal/catalog"
	"github.com/lex0de/salafipedia/internal/dossiers"
	"github.com/lex0de/salafipedia/internal/hadith"
	"github.com/lex0de/salafipedia/internal/quran"
	"github.com/lex0de/salafipedia/internal/search"
)

// DossierFilter selects a bounded page of public editorial curation.
type DossierFilter struct {
	Term, Mode, Topic, Language, Source, Edition, Work, Author, Citation, Sort string
	Offset                                                                     int
}

// DossierCard contains editorial metadata and current dependency status.
type DossierCard struct {
	Slug, Digest, Title, Arabic, Language, Question, Author, Reviewer, ReviewedAt, PublishedAt string
	Number, Local, External                                                                    int
	Topics                                                                                     []string
	Synthetic, ReviewRequired                                                                  bool
}

// DossierAdminCard describes the latest working revision and a separate active publication.
type DossierAdminCard struct {
	Slug, Title, State, Created string
	Number, Published           int
	Synthetic                   bool
}

// DossierAdminList reads private working metadata for terminal administration.
func (s *Store) DossierAdminList(ctx context.Context) ([]DossierAdminCard, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT r.slug,json_extract(r.authoring,'$.title'),
	CASE WHEN EXISTS(SELECT 1 FROM dossier_current c WHERE c.slug=r.slug AND c.revision=r.number) THEN 'published'
		WHEN EXISTS(SELECT 1 FROM dossier_publications p WHERE p.slug=r.slug AND p.revision=r.number AND p.action='publish') THEN 'withdrawn'
		ELSE coalesce((SELECT CASE action WHEN 'submit' THEN 'awaiting-review' ELSE action END FROM dossier_reviews v WHERE v.slug=r.slug AND v.revision=r.number ORDER BY v.id DESC LIMIT 1),'draft') END,
	r.created_at,r.number,coalesce((SELECT p.revision FROM dossier_current p WHERE p.slug=r.slug),0),d.synthetic
	FROM dossier_revisions r JOIN dossiers d ON d.slug=r.slug
	WHERE r.number=(SELECT max(x.number) FROM dossier_revisions x WHERE x.slug=r.slug) ORDER BY r.slug LIMIT 501`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []DossierAdminCard
	for rows.Next() {
		var c DossierAdminCard
		if err := rows.Scan(&c.Slug, &c.Title, &c.State, &c.Created, &c.Number, &c.Published, &c.Synthetic); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// DossierCatalogue searches public editorial projections and currently permitted source metadata.
func (s *Store) DossierCatalogue(ctx context.Context, f DossierFilter) ([]DossierCard, bool, error) {
	if f.Offset < 0 || f.Offset > 2000 || f.Sort != "" && f.Sort != "title" && f.Sort != "recent" ||
		f.Language != "" && !slices.Contains([]string{"ar", "en", "mul"}, f.Language) {
		return nil, false, ErrCursor
	}
	for _, id := range []string{f.Topic, f.Source, f.Edition, f.Work, f.Author, f.Citation} {
		if id != "" && !catalog.ValidID(id) {
			return nil, false, ErrCursor
		}
	}
	var exists bool
	if err := s.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM dossier_current)`).Scan(&exists); err != nil {
		return nil, false, err
	}
	term := strings.TrimSpace(f.Term)
	var qr quran.Reference
	var hr hadith.Reference
	var er catalog.IslamQAReference
	fts, literal := "", ""
	qmode := f.Mode
	if f.Mode == "" || f.Mode == "reference" || f.Mode == "topic" {
		qmode = "normalized"
	}
	if term != "" {
		q, err := search.Compile(term, qmode)
		if err != nil {
			return nil, false, ErrCursor
		}
		if f.Mode != "reference" {
			fts = q.Expression
			if qmode == "exact" {
				fts = "original : " + fts
				literal = q.Original
			}
			if qmode == "expanded" {
				// Dossier FTS has no stored source-alias column.
				for _, alias := range search.Aliases(q.Original) {
					a, _ := search.Compile(alias, "normalized")
					fts += " OR " + a.Phrase
				}
			}
		}
		if r, ok, err := quran.Resolve(term); ok && err == nil {
			qr = r
		}
		if r, ok, err := hadith.Resolve(term); ok && err == nil {
			hr = r
			if r.Edition != "" {
				if f.Edition != "" && f.Edition != r.Edition {
					return nil, false, nil
				}
				f.Edition = r.Edition
			}
		}
		if r, ok, err := catalog.ParseIslamQAReference(search.Normalize(term)); ok && err == nil {
			er = r
		}
	}
	if !exists {
		return nil, false, nil
	}
	n := sql.Named
	args := []any{n("topic", f.Topic), n("lang", f.Language), n("source", f.Source), n("edition", f.Edition), n("work", f.Work), n("author", f.Author),
		n("citation", f.Citation), n("sort", f.Sort), n("limit", 21), n("offset", f.Offset), n("term", search.Normalize(term)), n("fts", fts), n("literal", literal),
		n("surah", qr.Surah), n("first", qr.First), n("last", qr.Last), n("collection", hr.Collection), n("scheme", hr.Scheme), n("number", hr.Number),
		n("external", er.Number), n("external_lang", er.Language), n("reference_only", f.Mode == "reference" || f.Mode == "exact")}
	rows, err := s.db.QueryContext(ctx, query("dossier-public-card")+query("dossier-public-matches"), args...)
	if err != nil {
		return nil, false, err
	}
	defer rows.Close()
	var out []DossierCard
	for rows.Next() {
		var c DossierCard
		var topics string
		if err := rows.Scan(&c.Slug, &c.Number, &c.Digest, &c.Title, &c.Arabic, &c.Language, &c.Question, &c.Author, &c.Reviewer, &c.ReviewedAt,
			&c.PublishedAt, &topics, &c.Synthetic, &c.Local, &c.External, &c.ReviewRequired); err != nil {
			return nil, false, err
		}
		if err := json.Unmarshal([]byte(topics), &c.Topics); err != nil {
			return nil, false, ErrIntegrity
		}
		out = append(out, c)
	}
	if err := rows.Err(); err != nil {
		return nil, false, err
	}
	more := len(out) > 20 && f.Offset < 2000
	if len(out) > 20 {
		out = out[:20]
	}
	return out, more, nil
}

func dossierEditorial(d dossiers.Input) string {
	fields := []string{d.Title, d.Arabic, d.Author, d.Question, d.Attribution, d.Scope, d.Limitations}
	for _, topic := range dossiers.Topics() {
		if slices.Contains(d.Topics, topic.ID) {
			fields = append(fields, topic.Title, topic.Arabic)
		}
	}
	for _, section := range d.Sections {
		fields = append(fields, section.Title, section.Editorial)
	}
	return strings.Join(fields, "\n")
}

func putDossierProjection(ctx context.Context, tx *sql.Tx, id int64, d dossiers.Input) error {
	body := dossierEditorial(d)
	_, err := tx.ExecContext(ctx, `INSERT INTO dossier_fts(rowid,original,normalized) VALUES(?,?,?)`, id, body, search.Normalize(body))
	return err
}

// VerifyDossiers checks immutable revision and publication digests without requiring currently available evidence.
func (s *Store) verifyDossiers(ctx context.Context) error {
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: !s.write})
	if err != nil {
		return err
	}
	defer tx.Rollback()
	rows, err := tx.QueryContext(ctx, `SELECT slug,number,digest,authoring FROM dossier_revisions ORDER BY slug,number`)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var slug, digest, raw string
		var number int
		if err := rows.Scan(&slug, &number, &digest, &raw); err != nil {
			return err
		}
		bindings, err := readDossierBindings(ctx, tx, slug, number)
		if err != nil {
			return err
		}
		if dossierDigest(raw, bindings) != digest {
			return fmt.Errorf("%w: dossier digest mismatch", ErrIntegrity)
		}
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return err
	}
	rows, err = tx.QueryContext(ctx, `SELECT r.authoring,coalesce(f.original,''),coalesce(f.normalized,'')
	FROM dossier_current p JOIN dossier_revisions r ON r.slug=p.slug AND r.number=p.revision LEFT JOIN dossier_fts f ON f.rowid=p.id`)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var raw, original, normalized string
		if err := rows.Scan(&raw, &original, &normalized); err != nil {
			return err
		}
		var input dossiers.Input
		if json.Unmarshal([]byte(raw), &input) != nil || original != dossierEditorial(input) || normalized != search.Normalize(original) {
			return fmt.Errorf("%w: dossier search projection", ErrIntegrity)
		}
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return err
	}
	var extra bool
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM dossier_fts f WHERE NOT EXISTS(SELECT 1 FROM dossier_current d WHERE d.id=f.rowid))`).Scan(&extra); err != nil {
		return err
	}
	if extra {
		return fmt.Errorf("%w: nonpublic dossier search projection", ErrIntegrity)
	}
	if s.write {
		if _, err := tx.ExecContext(ctx, `INSERT INTO dossier_fts(dossier_fts) VALUES('integrity-check')`); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func rebuildDossierIndex(ctx context.Context, tx *sql.Tx) error {
	if _, err := tx.ExecContext(ctx, "DELETE FROM dossier_fts"); err != nil {
		return err
	}
	rows, err := tx.QueryContext(ctx, `SELECT p.id,r.authoring
	FROM dossier_current p JOIN dossier_revisions r ON r.slug=p.slug AND r.number=p.revision`)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		var raw string
		var d dossiers.Input
		if err := rows.Scan(&id, &raw); err != nil {
			return err
		}
		if err := json.Unmarshal([]byte(raw), &d); err != nil {
			return err
		}
		original := dossierEditorial(d)
		if _, err := tx.ExecContext(ctx, "INSERT INTO dossier_fts(rowid,original,normalized) VALUES(?,?,?)", id, original, search.Normalize(original)); err != nil {
			return err
		}
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, "INSERT INTO dossier_fts(dossier_fts) VALUES('integrity-check')")
	return err
}
