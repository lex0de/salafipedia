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

	"github.com/lex0de/salafipedia/internal/catalog"
	"github.com/lex0de/salafipedia/internal/search"
)

// ErrCursor means the cursor is malformed, stale or belongs to another query.
var ErrCursor = errors.New("invalid or stale page cursor; restart the search")

type scanner interface{ Scan(...any) error }

func scanDocument(row scanner) (catalog.Document, error) {
	var d catalog.Document
	var author, translator sql.NullString
	err := row.Scan(&d.ID, &d.Version, &d.Title, &d.Work, &d.EditionID, &d.Edition, &d.EditionLanguage, &d.EditionStatement, &d.SourceID, &d.Locator, &d.SourceURL, &d.Synthetic, &author, &translator, &d.Original, &d.Language, &d.CitationID)
	d.Author = author.String
	d.Translator = translator.String
	return d, err
}

// Document checks current publication and permission gates, including versions.
func (s *Store) Document(ctx context.Context, id, version string) (catalog.Document, error) {
	if !catalog.ValidID(id) || (version != "" && !catalog.ValidID(version)) {
		return catalog.Document{}, sql.ErrNoRows
	}
	return scanDocument(s.db.QueryRowContext(ctx, query("document"), id, version, version))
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
	key := fmt.Sprintf("%x", sha256.Sum256([]byte(q.Mode+"\x00"+q.Original)))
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
		args = []any{q.Expression, p.After, 21}
	}
	if q.Mode == "exact" {
		name = "search-exact"
		args = []any{q.Expression, q.Original, p.After, 21}
	}
	rows, err := tx.QueryContext(ctx, query(name), args...)
	if err != nil {
		return page, err
	}
	for rows.Next() {
		d, err := scanDocument(rows)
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
