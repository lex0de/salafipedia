// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/store/dua_reference.go

package store

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/lex0de/salafipedia/internal/catalog"
	"github.com/lex0de/salafipedia/internal/hadith"
	"github.com/lex0de/salafipedia/internal/ingest"
	"github.com/lex0de/salafipedia/internal/quran"
)

// checkDuaTarget checks the reviewed locator against the actual permitted version.
func checkDuaTarget(ctx context.Context, tx *sql.Tx, locator, target string) error {
	var valid bool
	if ref, ok, err := hadith.Resolve(locator); ok {
		if err != nil {
			return err
		}
		err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM permitted_versions v JOIN hadith_entries h ON h.version_id=v.id JOIN hadith_numbers n ON n.version_id=v.id WHERE v.id=? AND h.collection_id=? AND n.normalized=? AND (?='' OR v.edition_id=?) AND (?='' OR n.scheme=?))`, target, ref.Collection, ref.Number, ref.Edition, ref.Edition, ref.Scheme, ref.Scheme).Scan(&valid)
		if err != nil {
			return err
		}
	} else if ref, ok, err := quran.Resolve(locator); ok {
		if err != nil {
			return err
		}
		if ref.First != 0 && ref.First == ref.Last {
			if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM permitted_versions v JOIN quran_verses q ON q.version_id=v.id WHERE v.id=? AND q.surah=? AND q.ayah=?)`, target, ref.Surah, ref.First).Scan(&valid); err != nil {
				return err
			}
		}
	}
	if !valid {
		return fmt.Errorf("%w: reviewed locator does not identify that permitted version", ingest.ErrIntegrity)
	}
	return nil
}

// ReviewDuaReference appends a named, version-bound resolution without editing the source artifact.
func (s *Store) ReviewDuaReference(ctx context.Context, version string, ordinal int, locator, target, evidence, reviewer string) error {
	if !s.write || !catalog.ValidID(version) || !catalog.ValidID(target) || ordinal < 0 || ordinal >= 128 || strings.TrimSpace(evidence) == "" || len(evidence) > 2048 || strings.TrimSpace(reviewer) == "" || len(reviewer) > 160 || len(locator) > 1024 {
		return ingest.ErrPermission
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var pid int64
	if err := tx.QueryRowContext(ctx, `SELECT p.id FROM permitted_passages p JOIN permitted_versions v ON v.id=p.version_id JOIN dua_components c ON c.passage_id=p.id WHERE v.id=? AND p.ordinal=? AND c.role='reference'`, version, ordinal).Scan(&pid); err != nil {
		return err
	}
	if err := checkDuaTarget(ctx, tx, locator, target); err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO dua_reference_reviews(passage_id,target_version,locator,evidence,reviewer,reviewed_at) VALUES(?,?,?,?,?,?)`, pid, target, locator, evidence, reviewer, time.Now().UTC().Format(time.RFC3339))
	if err != nil {
		return err
	}
	return tx.Commit()
}
