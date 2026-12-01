// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/store/dua_publish.go

package store

import (
	"context"
	"database/sql"
	"errors"

	"github.com/lex0de/salafipedia/internal/catalog"
	"github.com/lex0de/salafipedia/internal/hadith"
	"github.com/lex0de/salafipedia/internal/ingest"
)

func duaDocument(edition, id string) string {
	return "dua-" + edition + "-" + ingest.Hash([]byte(id))[:24]
}

func compareDua(ctx context.Context, tx *sql.Tx, id string, source catalog.Source, report *HadithReport) error {
	edition := source.Dua.EditionID
	var previous string
	err := tx.QueryRowContext(ctx, query("import-active-specification"), edition).Scan(&previous)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	report.Diff.MetadataChanged = previous != "" && previous != mustJSON(source)
	rows, err := tx.QueryContext(ctx, `SELECT s.upstream_id,d.sha256,s.sha256 FROM staged_hadith s LEFT JOIN editions e ON e.id=? LEFT JOIN dua_entries d ON d.release_id=e.active_release_id AND d.upstream_id=s.upstream_id WHERE s.run_id=? ORDER BY s.position`, edition, id)
	if err != nil {
		return err
	}
	for rows.Next() {
		var key, hash string
		var old sql.NullString
		if err := rows.Scan(&key, &old, &hash); err != nil {
			return errors.Join(err, rows.Close())
		}
		switch {
		case !old.Valid:
			report.Diff.Added++
			if len(report.Diff.AddedKeys) < 100 {
				report.Diff.AddedKeys = append(report.Diff.AddedKeys, key)
			}
		case old.String != hash:
			report.Diff.ChangedText++
			if len(report.Diff.ChangedTextKeys) < 100 {
				report.Diff.ChangedTextKeys = append(report.Diff.ChangedTextKeys, key)
			}
		}
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return err
	}
	return tx.QueryRowContext(ctx, `SELECT count(*) FROM dua_entries d JOIN editions e ON e.active_release_id=d.release_id WHERE e.id=? AND NOT EXISTS(SELECT 1 FROM staged_hadith s WHERE s.run_id=? AND s.upstream_id=d.upstream_id)`, edition, id).Scan(&report.Diff.Removed)
}

func insertDuaComponent(ctx context.Context, tx *sql.Tx, id int64, c hadith.Component) error {
	var topic, origin string
	if d := c.Detail; d != nil {
		topic, origin = d.Topic, d.Origin
		if d.State == "verified-local" {
			if err := checkDuaTarget(ctx, tx, d.Locator, d.Target); err != nil {
				return err
			}
		}
	}
	// Store only evidence in this column. Original passage bytes already live in passages.
	c.Text = ""
	_, err := tx.ExecContext(ctx, `INSERT INTO dua_components VALUES(?,?,?,?,?,?,?,?,?)`, id, c.Role, c.Permissions["store"], c.Permissions["display"], c.Permissions["index"], c.Permissions["export"], nullable(topic), nullable(origin), mustJSON(c))
	return err
}
