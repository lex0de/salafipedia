// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/store/read.go

package store

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"

	"github.com/lex0de/salafipedia/internal/catalog"
	"github.com/lex0de/salafipedia/internal/search"
)

// ErrCursor means the cursor is malformed, stale or belongs to another query.
var ErrCursor = errors.New("invalid or stale page cursor; restart the search")

type scanner interface{ Scan(...any) error }

func scanDocument(row scanner) (catalog.Document, error) {
	return scanDocumentExtra(row)
}

func scanDocumentExtra(row scanner, extra ...any) (catalog.Document, error) {
	var d catalog.Document
	var author, translator sql.NullString
	columns := []any{&d.ID, &d.Version, &d.Title, &d.Work, &d.EditionID, &d.Edition, &d.EditionLanguage, &d.EditionStatement, &d.SourceID, &d.Locator, &d.SourceURL, &d.Synthetic, &author, &translator, &d.Original, &d.Language, &d.CitationID}
	err := row.Scan(append(columns, extra...)...)
	d.Author = author.String
	d.Translator = translator.String
	return d, err
}

// Document checks current publication and permission gates, including versions.
func (s *Store) Document(ctx context.Context, id, version string) (catalog.Document, error) {
	if !catalog.ValidID(id) || (version != "" && !catalog.ValidID(version)) {
		return catalog.Document{}, sql.ErrNoRows
	}
	d, err := scanDocument(s.db.QueryRowContext(ctx, query("document"), id, version, version))
	if err != nil {
		return d, err
	}
	rows, err := s.db.QueryContext(ctx, query("document-passages"), d.Version)
	if err != nil {
		return d, err
	}
	for rows.Next() {
		var p catalog.Passage
		if err := rows.Scan(&p.Original, &p.Language, &p.Role); err != nil {
			return d, errors.Join(err, rows.Close())
		}
		d.Passages = append(d.Passages, p)
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return d, err
	}
	err = s.db.QueryRowContext(ctx, query("document-export"), d.Version).Scan(&d.CanExport)
	if err == nil {
		err = s.db.QueryRowContext(ctx, query("document-details"), d.Version).Scan(&d.UpstreamVersion, &d.Notice, &d.FrontMatter)
	}
	if err == nil {
		var surah, ayah int
		var release string
		var translator string
		keyErr := s.db.QueryRowContext(ctx, query("document-quran-key"), d.Version).Scan(&surah, &ayah, &release, &translator)
		if keyErr == nil {
			d.Translator = translator
			d.QuranPath = fmt.Sprintf("/quran/%d/%d?%s", surah, ayah, url.Values{"edition": {d.EditionID}, "release": {release}}.Encode())
		} else if !errors.Is(keyErr, sql.ErrNoRows) {
			err = keyErr
		}
	}
	if err == nil && strings.HasPrefix(d.ID, "hadith-") {
		var collection string
		if keyErr := s.db.QueryRowContext(ctx, `SELECT h.collection_id,coalesce((SELECT group_concat(value,', ') FROM json_each(ir.specification,'$.authors')),''),coalesce((SELECT group_concat(value,', ') FROM json_each(ir.specification,'$.translators')),'') FROM hadith_entries h JOIN import_runs ir ON ir.release_id=h.release_id WHERE h.version_id=?`, d.Version).Scan(&collection, &d.Author, &d.Translator); keyErr != nil {
			return d, keyErr
		}
		d.HadithPath = "/hadith/" + collection + "/" + d.EditionID + "/reports/" + d.ID + "?" + url.Values{"version": {d.Version}}.Encode()
	}
	return d, err
}

// Citation resolves only a currently readable version. Blocked IDs return absent.
func (s *Store) Citation(ctx context.Context, id string) (catalog.Document, error) {
	if !catalog.ValidID(id) {
		return catalog.Document{}, sql.ErrNoRows
	}
	var document, version string
	if err := s.db.QueryRowContext(ctx, query("citation"), id).Scan(&document, &version); err != nil {
		return catalog.Document{}, err
	}
	return s.Document(ctx, document, version)
}

// Count returns only currently readable document versions.
func (s *Store) Count(ctx context.Context) (int, error) {
	var count int
	err := s.db.QueryRowContext(ctx, query("count-readable")).Scan(&count)
	return count, err
}

// Browse pages the admitted catalogue, never the raw documents table.
func (s *Store) Browse(ctx context.Context, cursor string) (catalog.Page, error) {
	return s.page(ctx, search.Query{}, cursor)
}

// Search executes a compiled literal query with bound parameters.
func (s *Store) Search(ctx context.Context, q search.Query, cursor string) (catalog.Page, error) {
	return s.page(ctx, q, cursor)
}

func (s *Store) page(ctx context.Context, q search.Query, cursor string) (catalog.Page, error) {
	var page catalog.Page
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: !s.write})
	if err != nil {
		return page, err
	}
	defer tx.Rollback()
	var development bool
	var registry string
	if err := tx.QueryRowContext(ctx, query("state")).Scan(&development, &page.Generation, &registry); err != nil {
		return page, err
	}
	type position struct {
		Generation       int64
		After, QueryHash string
	}
	key := fmt.Sprintf("%x", sha256.Sum256([]byte(q.Mode+"\x00"+q.Original+"\x00"+q.Edition+"\x00"+q.Corpus+"\x00"+mustJSON(q.Filters))))
	p := position{Generation: page.Generation, QueryHash: key}
	if cursor != "" {
		if len(cursor) > 1024 {
			return page, ErrCursor
		}
		b, err := base64.RawURLEncoding.DecodeString(cursor)
		if err != nil || json.Unmarshal(b, &p) != nil || p.Generation != page.Generation || p.QueryHash != key || !catalog.ValidID(p.After) {
			return page, ErrCursor
		}
	}
	name, args := "browse", []any{p.After, 21}
	if q.Mode == "normalized" {
		name = "search-normalized"
		args = []any{q.Expression, p.After, q.Edition, q.Edition, q.Corpus, q.Corpus}
	}
	if q.Mode == "exact" {
		name = "search-exact"
		args = []any{q.Expression, q.Original, p.After, q.Edition, q.Edition, q.Corpus, q.Corpus}
	}
	if q.Mode != "" {
		if err := q.Filters.Validate(); err != nil {
			return page, err
		}
		for i, value := range []string{q.Language, q.Collection, q.Book, q.Chapter, q.Context, q.Narrator, q.Scholar, q.Grade} {
			args = append(args, value, value)
			if i == 1 || i == 3 {
				args = append(args, value)
			}
		}
		for i, v := range []string{q.Author, q.Work, q.Subject, q.Volume, q.Section, q.Source, q.Institution, q.Resource, q.Field} {
			args = append(args, v, v)
			if i == 0 || i == 2 {
				args = append(args, v)
			}
		}
		args = append(args, 21)
	}
	rows, err := tx.QueryContext(ctx, query(name), args...)
	if err != nil {
		return page, err
	}
	for rows.Next() {
		var d catalog.Document
		var err error
		if q.Mode != "" {
			var ordinal int
			var role, grades string
			d, err = scanDocumentExtra(rows, &ordinal, &role, &grades)
			d.GradeSummary = grades
			d.MatchType = "Verse/text"
			if ordinal > 0 {
				d.MatchType = "Explanatory note"
			}
			if strings.HasPrefix(d.ID, "writing-") {
				d.MatchType = "Writing " + role + " (" + q.Mode + ")"
			}
			if strings.HasPrefix(d.ID, "book-") {
				d.MatchType = "Book " + role + " (" + q.Mode + ")"
			}
			if strings.HasPrefix(d.ID, "dua-") {
				d.MatchType = "Dua " + role + " (" + q.Mode + ")"
			}
			if strings.HasPrefix(d.ID, "hadith-") {
				d.MatchType = "Hadith " + role + " (" + q.Mode + ")"
			}
		} else {
			d, err = scanDocument(rows)
		}
		if err != nil {
			return page, errors.Join(err, rows.Close())
		}
		page.Documents = append(page.Documents, d)
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return page, err
	}
	if len(page.Documents) > 20 {
		page.Documents = page.Documents[:20]
		p.After = page.Documents[19].ID
		b, err := json.Marshal(p)
		if err != nil {
			return page, err
		}
		page.Next = base64.RawURLEncoding.EncodeToString(b)
	}
	return page, tx.Commit()
}

// FixtureSources exposes safe metadata only when development mode was explicit.
func (s *Store) FixtureSources(ctx context.Context) ([]catalog.PublicSource, error) {
	development, _, _, err := s.State(ctx)
	if err != nil || !development {
		return nil, err
	}
	rows, err := s.db.QueryContext(ctx, query("fixture-source-list"))
	if err != nil {
		return nil, err
	}
	var result []catalog.PublicSource
	for rows.Next() {
		var raw string
		var source catalog.PublicSource
		if err := rows.Scan(&raw); err != nil {
			return nil, errors.Join(err, rows.Close())
		}
		if err := json.Unmarshal([]byte(raw), &source); err != nil {
			return nil, errors.Join(err, rows.Close())
		}
		result = append(result, source)
	}
	return result, errors.Join(rows.Err(), rows.Close())
}
