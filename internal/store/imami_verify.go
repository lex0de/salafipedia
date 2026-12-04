// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/store/imami_verify.go

package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"github.com/lex0de/shiapedia/internal/hadith"
)

// Derived semantic locators must reproduce their exact immutable source record.
func (s *Store) verifyScholarlyLocators(ctx context.Context) error {
	version, err := s.history(ctx)
	if err != nil || version < 9 {
		return err
	}
	rows, err := s.db.QueryContext(ctx, `SELECT b.original_record,l.kind,l.locator,l.first_surah,l.first_ayah,l.last_surah,l.last_ayah,l.occasions,l.classification,l.evidence FROM scholarly_locators l JOIN book_entries b ON b.version_id=l.version_id`)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var raw, kind, locator, occasions, classification, evidence string
		var fs, fa, ls, la sql.NullInt64
		if err := rows.Scan(&raw, &kind, &locator, &fs, &fa, &ls, &la, &occasions, &classification, &evidence); err != nil {
			return err
		}
		var record hadith.Record
		if err := json.Unmarshal([]byte(raw), &record); err != nil {
			return err
		}
		if record.Location == nil || record.Location.Semantic == nil {
			return ErrIntegrity
		}
		loc := record.Location.Semantic
		if err := loc.Validate(); err != nil {
			return errors.Join(ErrIntegrity, err)
		}
		if loc.Kind != kind || loc.Locator != locator || loc.Evidence != evidence || loc.Classification != classification || mustJSON(loc.Occasions) != occasions || int64(loc.FirstSurah) != fs.Int64 || int64(loc.FirstAyah) != fa.Int64 || int64(loc.LastSurah) != ls.Int64 || int64(loc.LastAyah) != la.Int64 {
			return ErrIntegrity
		}
	}
	return rows.Err()
}
