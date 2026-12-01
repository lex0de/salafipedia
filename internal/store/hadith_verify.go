// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/store/hadith_verify.go

package store

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/lex0de/salafipedia/internal/hadith"
	"github.com/lex0de/salafipedia/internal/ingest"
	parser "github.com/lex0de/salafipedia/internal/ingest/hadith"
)

func (s *Store) verifyHadith(ctx context.Context) error {
	rows, err := s.db.QueryContext(ctx, query("hadith-published-runs"))
	if err != nil {
		return err
	}
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return errors.Join(err, rows.Close())
		}
		ids = append(ids, id)
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return err
	}
	for _, id := range ids {
		run, err := s.ImportRun(ctx, id)
		if err != nil {
			return err
		}
		if ingest.Hash([]byte(run.Report)) != run.ReportSHA256 {
			return ingest.ErrIntegrity
		}
		var report HadithReport
		if err := json.Unmarshal([]byte(run.Report), &report); err != nil {
			return err
		}
		if !report.Valid || report.RunID != id || report.ParserVersion != parser.ParserVersion || report.ArtifactSHA256 != run.ArtifactSHA256 {
			return ingest.ErrIntegrity
		}
		a := ingest.Artifact{SHA256: run.ArtifactSHA256, Bytes: run.ArtifactBytes, Path: "artifacts/sha256/" + run.ArtifactSHA256}
		if err := ingest.VerifyArtifact(ctx, s.dir, a); err != nil {
			return err
		}
		var header, hash string
		if err := s.db.QueryRowContext(ctx, `SELECT original_header,sha256 FROM hadith_release_details WHERE release_id=?`, run.ReleaseID).Scan(&header, &hash); err != nil {
			return err
		}
		if header != run.FrontMatter || ingest.Hash([]byte(header)) != hash {
			return ingest.ErrIntegrity
		}
		rows, err := s.db.QueryContext(ctx, query("hadith-published-records"), run.ReleaseID)
		if err != nil {
			return err
		}
		digest := sha256.New()
		count := 0
		for rows.Next() {
			var body, hash, actual string
			if err := rows.Scan(&body, &hash, &actual); err != nil {
				return errors.Join(err, rows.Close())
			}
			var v hadith.Record
			if err := json.Unmarshal([]byte(body), &v); err != nil {
				return errors.Join(err, rows.Close())
			}
			if parser.Hash(v) != hash {
				return errors.Join(ingest.ErrIntegrity, rows.Close())
			}
			fmt.Fprintf(digest, "%s\x00%s\n", v.ID, hash)
			count++
			// Immutable passage bytes must match their artifact-bound ordered originals.
			var texts []string
			if err := json.Unmarshal([]byte(actual), &texts); err != nil {
				return errors.Join(err, rows.Close())
			}
			originals := make([]string, len(v.Passages))
			for i, c := range v.Passages {
				originals[i] = c.Text
			}
			if mustJSON(texts) != mustJSON(originals) {
				return errors.Join(ingest.ErrIntegrity, rows.Close())
			}
		}
		if err := errors.Join(rows.Err(), rows.Close()); err != nil {
			return err
		}
		if count != report.Records || fmt.Sprintf("%x", digest.Sum(nil)) != report.Hadith.DatasetSHA256 {
			return ingest.ErrIntegrity
		}
	}
	return nil
}
