// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/store/hadith_promote.go

package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/lex0de/salafipedia/internal/catalog"
	"github.com/lex0de/salafipedia/internal/hadith"
	"github.com/lex0de/salafipedia/internal/ingest"
	"github.com/lex0de/salafipedia/internal/search"
)

func hadithDocument(edition, id string) string {
	return "hadith-" + edition + "-" + ingest.Hash([]byte(id))[:24]
}

func (s *Store) promoteHadith(ctx context.Context, id string, current catalog.Source, registry string) error {
	run, err := s.ImportRun(ctx, id)
	if err != nil {
		return err
	}
	if err := s.validateHadithRun(ctx, run, current, registry); err != nil {
		return err
	}
	if !current.Rights.Permissions.Allows("store", "index", "display") {
		return ingest.ErrPermission
	}
	if run.State == "published" {
		return nil
	}
	if run.State != "approved" {
		return fmt.Errorf("%w: exact report approval required", ingest.ErrPermission)
	}
	var review int64
	if err := s.db.QueryRowContext(ctx, query("import-approved"), id, run.ReportSHA256, run.Synthetic).Scan(&review); err != nil {
		return ingest.ErrPermission
	}
	h := current.LocalEdition()
	isDua := current.Dua != nil
	documentID := hadithDocument
	if isDua {
		documentID = duaDocument
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	exec := func(name string, args ...any) error { _, err := tx.ExecContext(ctx, query(name), args...); return err }
	collection := hadith.Collection{ID: h.CollectionID, Title: current.Title, Compiler: strings.Join(current.Authors, ", ")}
	for _, c := range hadith.Collections() {
		if c.ID == h.CollectionID {
			collection = c
		}
	}
	if !isDua {
		if err := exec("hadith-collection", collection.ID, collection.Arabic, collection.Title, collection.Compiler, "Exact import specification: "+run.ReportSHA256); err != nil {
			return err
		}
	}
	work := "hadith-work-" + h.CollectionID
	if isDua {
		work = "dua-work-" + h.CollectionID
		collection.Title = "Hisn al-Muslim"
		if run.Synthetic {
			collection.Title = "SYNTHETIC supplication collection"
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO works VALUES(?,?,'dua') ON CONFLICT(id) DO NOTHING`, work, collection.Title)
	} else {
		err = exec("hadith-work", work, collection.Title)
	}
	if err != nil {
		return err
	}
	if err := exec("quran-edition", h.EditionID, work, current.ID, current.Title, h.Language, h.Conventions); err != nil {
		return err
	}
	if isDua {
		if _, err := tx.ExecContext(ctx, `INSERT INTO dua_editions VALUES(?,?) ON CONFLICT DO NOTHING`, h.EditionID, h.CollectionID); err != nil {
			return err
		}
		var compatible bool
		if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM dua_editions d JOIN editions e ON e.id=d.edition_id WHERE e.id=? AND d.collection_id=? AND e.language=? AND e.source_id=? AND e.work_id=?)`, h.EditionID, h.CollectionID, h.Language, current.ID, work).Scan(&compatible); err != nil {
			return err
		}
		if !compatible {
			return ingest.ErrIntegrity
		}
	} else {
		if err := exec("hadith-edition", h.EditionID, h.CollectionID, h.Conventions); err != nil {
			return err
		}
		var source, lang, cid string
		if err := tx.QueryRowContext(ctx, query("hadith-compatibility"), h.EditionID).Scan(&source, &lang, &cid); err != nil {
			return err
		}
		if source != current.ID || lang != h.Language || cid != h.CollectionID {
			return ingest.ErrIntegrity
		}
	}
	for _, name := range current.Authors {
		agent := "hadith-compiler-" + ingest.Hash([]byte(name))[:24]
		if err := exec("quran-agent", agent, name, run.Synthetic); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO work_contributors VALUES(?,?,'author') ON CONFLICT DO NOTHING`, work, agent); err != nil {
			return err
		}
	}
	for _, name := range current.Translators {
		agent := "hadith-translator-" + ingest.Hash([]byte(name))[:24]
		if err := exec("quran-agent", agent, name, run.Synthetic); err != nil {
			return err
		}
		if err := exec("quran-translator", h.EditionID, agent); err != nil {
			return err
		}
	}
	p := current.Rights.Permissions
	if err := exec("quran-grant-remove", h.EditionID); err != nil {
		return err
	}
	if err := exec("quran-grant", current.ID, h.EditionID, p["fetch"], p["store"], p["index"], p["display"], p["export"], p["redistribute"], "Exact reviewed report: "+run.ReportSHA256); err != nil {
		return err
	}
	revision, artifact, release := "revision-"+id, "artifact-"+id, "release-"+id
	if err := exec("quran-revision", revision, current.ID, h.Version, run.RegistrySHA256, run.CreatedAt); err != nil {
		return err
	}
	if err := exec("quran-artifact", artifact, revision, run.ArtifactSHA256, run.ArtifactBytes, h.Format, "artifacts/sha256/"+run.ArtifactSHA256, run.ParserVersion); err != nil {
		return err
	}
	if err := exec("fixture-release", release, h.EditionID, current.ID, revision); err != nil {
		return err
	}
	var header hadith.Header
	if err := json.Unmarshal([]byte(run.FrontMatter), &header); err != nil {
		return err
	}
	if !isDua {
		if err := exec("hadith-release-details", release, run.FrontMatter, ingest.Hash([]byte(run.FrontMatter)), h.Notice, h.Coverage, h.InventoryEvidence); err != nil {
			return err
		}
	}
	for _, section := range header.Sections {
		if isDua {
			if _, err := tx.ExecContext(ctx, `INSERT INTO dua_chapters VALUES(?,?,?,?,?,?)`, release, section.ID, section.Position, section.Number, section.Arabic, section.English); err != nil {
				return err
			}
			continue
		}
		if err := exec("hadith-section-insert", release, section.ID, nullable(section.Parent), section.Kind, section.Number, section.Arabic, section.English, section.Position); err != nil {
			return err
		}
	}
	rows, err := tx.QueryContext(ctx, query("hadith-stage-read"), id)
	if err != nil {
		return err
	}
	for rows.Next() {
		v, hash, err := scanHadith(rows)
		if err != nil {
			return errors.Join(err, rows.Close())
		}
		document := documentID(h.EditionID, v.ID)
		version := document + "-" + id
		if !catalog.ValidID(version) {
			return errors.Join(ingest.ErrIntegrity, rows.Close())
		}
		if err := exec("quran-document", document, h.EditionID, v.ID); err != nil {
			return errors.Join(err, rows.Close())
		}
		locator := v.ID
		if len(v.Numbers) > 0 {
			locator = v.Numbers[0].Scheme + " " + v.Numbers[0].Value
		}
		if err := exec("fixture-version", version, document, h.EditionID, release, revision, artifact, collection.Title+" · "+locator, v.URL, locator); err != nil {
			return errors.Join(err, rows.Close())
		}
		if isDua {
			_, err = tx.ExecContext(ctx, `INSERT INTO dua_entries VALUES(?,?,?,?,?,?,?,?,?)`, version, release, h.EditionID, h.CollectionID, v.Chapter, v.ID, v.Position, mustJSON(v), hash)
			if err != nil {
				return errors.Join(err, rows.Close())
			}
		} else if err := exec("hadith-entry-insert", version, release, h.CollectionID, h.EditionID, v.ID, v.Book, nullable(v.Chapter), v.Position, mustJSON(v), hash); err != nil {
			return errors.Join(err, rows.Close())
		}
		if err := exec("fixture-citation", "cite-"+version, version, locator); err != nil {
			return errors.Join(err, rows.Close())
		}
		for _, n := range v.Numbers {
			if isDua {
				break
			}
			if err := exec("hadith-number-insert", version, n.Scheme, n.Value, search.Normalize(n.Value)); err != nil {
				return errors.Join(err, rows.Close())
			}
		}
		for ordinal, c := range v.Passages {
			var pid int64
			if err := tx.QueryRowContext(ctx, query("quran-passage"), version, fmt.Sprintf("%s:%d", c.Role, ordinal), ordinal, c.Language, c.Text, ingest.Hash([]byte(c.Text))).Scan(&pid); err != nil {
				return errors.Join(err, rows.Close())
			}
			if isDua {
				if err := insertDuaComponent(ctx, tx, pid, c); err != nil {
					return errors.Join(err, rows.Close())
				}
				continue
			}
			if err := exec("hadith-component-insert", pid, c.Role, c.SourceID, c.Permissions["store"], c.Permissions["index"], c.Permissions["display"], c.Permissions["export"]); err != nil {
				return errors.Join(err, rows.Close())
			}
			if c.Role == "grade" {
				if err := exec("hadith-grade-insert", pid, c.Scholar, c.Work, c.Reference, c.Revision, c.Qualification, c.Verification); err != nil {
					return errors.Join(err, rows.Close())
				}
			}
		}
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return err
	}
	// Resolve explicit relationships after every report in this edition exists.
	rows, err = tx.QueryContext(ctx, query("hadith-stage-read"), id)
	if err != nil {
		return err
	}
	for rows.Next() {
		v, _, err := scanHadith(rows)
		if err != nil {
			return errors.Join(err, rows.Close())
		}
		for _, rel := range v.Relations {
			if isDua {
				if _, err := tx.ExecContext(ctx, `INSERT INTO dua_mappings VALUES(?,?,?,?)`, documentID(h.EditionID, v.ID)+"-"+id, rel.TargetVersion, rel.Kind, rel.Evidence); err != nil {
					return errors.Join(ingest.ErrIntegrity, err, rows.Close())
				}
				continue
			}
			if err := exec("hadith-relation-insert", documentID(h.EditionID, v.ID)+"-"+id, rel.TargetVersion, rel.Kind, rel.Evidence, rel.Verified); err != nil {
				return errors.Join(fmt.Errorf("%w: relationship target/ownership: %v", ingest.ErrIntegrity, err), rows.Close())
			}
		}
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return err
	}
	if err := exec("fixture-publish", time.Now().UTC().Format(time.RFC3339), release); err != nil {
		return err
	}
	if err := exec("fixture-activate", release, h.EditionID); err != nil {
		return err
	}
	if err := exec("import-published", release, id); err != nil {
		return err
	}
	if err := exec("admission-insert", release, id, review, run.Synthetic); err != nil {
		return err
	}
	if err := exec("source-publish", current.ID, run.Synthetic); err != nil {
		return err
	}
	if err := rebuild(ctx, tx); err != nil {
		return err
	}
	return tx.Commit()
}
func nullable(s string) any {
	if s == "" {
		return nil
	}
	return s
}
