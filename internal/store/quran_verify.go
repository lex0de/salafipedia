// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/store/quran_verify.go

package store

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"unicode/utf8"

	"github.com/lex0de/salafipedia/internal/ingest"
	"github.com/lex0de/salafipedia/internal/quran"
)

func (s *Store) verifyQuran(ctx context.Context) error {
	rows, err := s.db.QueryContext(ctx, query("quran-verify-releases"))
	if err != nil {
		return err
	}
	type release struct {
		id, report, reportHash, release string
		artifact                        ingest.Artifact
	}
	var releases []release
	for rows.Next() {
		var r release
		var state string
		if err := rows.Scan(&r.id, &state, &r.artifact.SHA256, &r.artifact.Bytes, &r.report, &r.reportHash, &r.release); err != nil {
			return errors.Join(err, rows.Close())
		}
		releases = append(releases, r)
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return err
	}
	surahs, err := quran.Catalogue()
	if err != nil {
		return err
	}
	for _, r := range releases {
		if ingest.Hash([]byte(r.report)) != r.reportHash {
			return fmt.Errorf("%w: published report hash", ErrIntegrity)
		}
		var report ingest.Report
		if err := json.Unmarshal([]byte(r.report), &report); err != nil {
			return err
		}
		if !report.Valid || report.Records != 6236 || report.Surahs != 114 || report.RunID != r.id || report.ArtifactSHA256 != r.artifact.SHA256 {
			return fmt.Errorf("%w: published report identity", ErrIntegrity)
		}
		r.artifact.Path = "artifacts/sha256/" + r.artifact.SHA256
		if err := ingest.VerifyArtifact(ctx, s.dir, r.artifact); err != nil {
			return err
		}
		rows, err := s.db.QueryContext(ctx, query("quran-verify-records"), r.release)
		if err != nil {
			return err
		}
		digest := sha256.New()
		count := 0
		counts := make([]int, 114)
		for rows.Next() {
			var v quran.Verse
			var notes string
			if err := rows.Scan(&v.Surah, &v.Ayah, &v.Text, &v.Header, &notes, &v.UpstreamID); err != nil {
				return errors.Join(err, rows.Close())
			}
			if err := json.Unmarshal([]byte(notes), &v.Notes); err != nil {
				return errors.Join(err, rows.Close())
			}
			if len(v.Notes) == 0 {
				v.Notes = nil
			}
			if v.Surah < 1 || v.Surah > 114 || v.Ayah != counts[v.Surah-1]+1 || v.Ayah > surahs[v.Surah-1].Count {
				return errors.Join(fmt.Errorf("%w: Quran keyspace", ErrIntegrity), rows.Close())
			}
			counts[v.Surah-1]++
			count++
			if _, err := io.WriteString(digest, v.Key()+"\x00"+ingest.RecordHash(v)+"\n"); err != nil {
				return errors.Join(err, rows.Close())
			}
		}
		if err := errors.Join(rows.Err(), rows.Close()); err != nil {
			return err
		}
		for i, surah := range surahs {
			if counts[i] != surah.Count {
				return fmt.Errorf("%w: incomplete published Quran surah", ErrIntegrity)
			}
		}
		if count != 6236 || fmt.Sprintf("%x", digest.Sum(nil)) != report.DatasetSHA256 {
			return fmt.Errorf("%w: published Quran dataset hash", ErrIntegrity)
		}
	}
	rows, err = s.db.QueryContext(ctx, query("quran-verify-headers"))
	if err != nil {
		return err
	}
	for rows.Next() {
		var original, hash string
		if err := rows.Scan(&original, &hash); err != nil {
			return errors.Join(err, rows.Close())
		}
		if !utf8.ValidString(original) || ingest.Hash([]byte(original)) != hash {
			return errors.Join(fmt.Errorf("%w: original Quran heading hash", ErrIntegrity), rows.Close())
		}
	}
	return errors.Join(rows.Err(), rows.Close())
}
