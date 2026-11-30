// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/store/quran_read.go

package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/lex0de/salafipedia/internal/catalog"
	"github.com/lex0de/salafipedia/internal/quran"
)

// QuranEdition is a currently available independently versioned edition.
type QuranEdition struct {
	ID, Title, Language, Role, Version, ReleaseID, SourceID string
	RequiresCurrent                                         bool
	VerifiedAt, ValidUntil, Notice                          string
}

// QuranText groups original ordered fields and source attribution for one verse.
type QuranText struct {
	Surah, Ayah                                                                                int
	DocumentID, VersionID, EditionID, Title, Language, SourceID, SourceURL, ReleaseID, Locator string
	CanExport, Synthetic                                                                       bool
	Version, Role, Notice, FrontMatter, Conventions                                            string
	VerifiedAt, ValidUntil                                                                     string
	Translators                                                                                string
	Passages                                                                                   []catalog.Passage
	Header                                                                                     string
}

// QuranEditions never lists a blocked release as locally available.
func (s *Store) QuranEditions(ctx context.Context) ([]QuranEdition, error) {
	rows, err := s.db.QueryContext(ctx, query("quran-editions"))
	if err != nil {
		return nil, err
	}
	var editions []QuranEdition
	for rows.Next() {
		var e QuranEdition
		if err := rows.Scan(&e.ID, &e.Title, &e.Language, &e.Role, &e.Version, &e.ReleaseID, &e.SourceID, &e.RequiresCurrent, &e.VerifiedAt, &e.ValidUntil, &e.Notice); err != nil {
			return nil, errors.Join(err, rows.Close())
		}
		editions = append(editions, e)
	}
	return editions, errors.Join(rows.Err(), rows.Close())
}

// QuranEditionSelection preserves a requested historical release when still allowed.
func (s *Store) QuranEditionSelection(ctx context.Context, id, release string) (QuranEdition, error) {
	var e QuranEdition
	if release == "" {
		editions, err := s.QuranEditions(ctx)
		if err != nil {
			return e, err
		}
		for _, candidate := range editions {
			if candidate.ID == id {
				return candidate, nil
			}
		}
		return e, sql.ErrNoRows
	}
	if !catalog.ValidID(id) || !catalog.ValidID(release) {
		return e, sql.ErrNoRows
	}
	err := s.db.QueryRowContext(ctx, query("quran-edition-selection"), id, release).Scan(&e.ID, &e.Title, &e.Language, &e.Role, &e.Version, &e.ReleaseID, &e.SourceID, &e.RequiresCurrent, &e.VerifiedAt, &e.ValidUntil, &e.Notice)
	return e, err
}

// QuranRead selects explicit edition/release identities; no revision fallback occurs.
func (s *Store) QuranRead(ctx context.Context, surah, first, last int, edition, release string) ([]QuranText, error) {
	surahs, err := quran.Catalogue()
	if err != nil {
		return nil, err
	}
	if surah < 1 || surah > 114 || first < 1 || last < first || last > surahs[surah-1].Count || !catalog.ValidID(edition) || !catalog.ValidID(release) {
		return nil, fmt.Errorf("invalid Quran selection")
	}
	rows, err := s.db.QueryContext(ctx, query("quran-read"), surah, first, last, edition, release)
	if err != nil {
		return nil, err
	}
	var texts []QuranText
	for rows.Next() {
		var text QuranText
		var ordinal int
		var p catalog.Passage
		if err := rows.Scan(&text.Surah, &text.Ayah, &text.DocumentID, &text.VersionID, &text.EditionID, &text.Title, &text.Language, &text.SourceID, &text.SourceURL, &text.ReleaseID, &text.Locator, &text.CanExport, &text.Synthetic, &text.Version, &text.Role, &text.Notice, &text.FrontMatter, &text.Conventions, &ordinal, &p.Original, &p.Language, &p.Role, &text.Header, &text.Translators); err != nil {
			return nil, errors.Join(err, rows.Close())
		}
		if len(texts) == 0 || texts[len(texts)-1].Ayah != text.Ayah {
			texts = append(texts, text)
		}
		texts[len(texts)-1].Passages = append(texts[len(texts)-1].Passages, p)
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return nil, err
	}
	if len(texts) != last-first+1 {
		return nil, sql.ErrNoRows
	}
	return texts, nil
}

// RuntimeSources intersects registry metadata with actual database admission.
func (s *Store) RuntimeSources(ctx context.Context, r *catalog.Registry) ([]catalog.PublicSource, error) {
	result := make([]catalog.PublicSource, 0, len(r.Sources))
	lookup := map[string]int{}
	for _, source := range r.Sources {
		lookup[source.ID] = len(result)
		result = append(result, source.Public())
	}
	rows, err := s.db.QueryContext(ctx, query("source-runtime"))
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var id, status string
		var enabled bool
		var count int
		if err := rows.Scan(&id, &status, &enabled, &count); err != nil {
			return nil, errors.Join(err, rows.Close())
		}
		index, ok := lookup[id]
		if !ok {
			continue
		}
		if enabled {
			result[index].ReadableRecords = count
			result[index].Status = status
			result[index].Verification = "Exact-artifact operator approval recorded; availability remains subject to current permissions and provider conditions"
			if count > 0 {
				result[index].Availability = fmt.Sprintf("%d currently readable local records", count)
			} else {
				result[index].Availability = "Admitted release currently unavailable under its conditions"
			}
		}
	}
	return result, errors.Join(rows.Err(), rows.Close())
}

// QuranCopy includes every supplied explanatory field and required notices.
// Callers must obtain the text through QuranRead and recheck CanExport.
func QuranCopy(text QuranText) string {
	var parts []string
	if text.Header != "" {
		parts = append(parts, text.Header)
	}
	for _, p := range text.Passages {
		parts = append(parts, p.Original)
	}
	parts = append(parts, text.Notice, text.FrontMatter)
	return strings.Join(parts, "\n\n")
}
