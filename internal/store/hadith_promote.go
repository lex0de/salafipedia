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
	if err := s.validateRun(ctx, run, current, registry); err != nil {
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
	isBook := current.Book != nil
	isWriting := current.Writing != nil
	documentID := hadithDocument
	if isDua {
		documentID = duaDocument
	}
	if isBook {
		documentID = bookDocument
	}
	if isWriting {
		documentID = writingDocument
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
	if !isDua && !isBook && !isWriting {
		if err := exec("hadith-collection", collection.ID, collection.Arabic, collection.Title, collection.Compiler, "Exact import specification: "+run.ReportSHA256); err != nil {
			return err
		}
	}
	work := "hadith-work-" + h.CollectionID
	if isWriting {
		work = "writing-work-" + h.CollectionID
		_, err = tx.ExecContext(ctx, `INSERT INTO works VALUES(?,?,?) ON CONFLICT(id) DO NOTHING`, work, current.Title, current.Kind)
	} else if isBook {
		work = h.CollectionID
		collection.Title = current.Title
		if _, err = tx.ExecContext(ctx, `INSERT INTO works VALUES(?,?,'book') ON CONFLICT(id) DO NOTHING`, work, collection.Title); err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, `INSERT INTO book_titles VALUES(?,?,?,?) ON CONFLICT DO NOTHING`, work, h.ArabicTitle, h.Subject, current.URL); err != nil {
			return err
		}
	} else if isDua {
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
	editionTitle := current.Title
	if isBook || isWriting {
		for _, edition := range current.Editions {
			if edition.ID == h.EditionID {
				editionTitle = edition.Title
			}
		}
	}
	if err := exec("quran-edition", h.EditionID, work, current.ID, editionTitle, h.Language, h.Conventions); err != nil {
		return err
	}
	if isBook || isWriting {
		var valid bool
		if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM editions e JOIN works w ON w.id=e.work_id WHERE e.id=? AND e.source_id=? AND e.language=? AND e.work_id=? AND w.kind=?)`, h.EditionID, current.ID, h.Language, work, current.Kind).Scan(&valid); err != nil {
			return err
		}
		if !valid {
			return ingest.ErrIntegrity
		}
	} else if isDua {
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
		if isWriting {
			break
		}
		if isBook {
			var linked bool
			if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM work_contributors wc JOIN agents a ON a.id=wc.agent_id WHERE wc.work_id=? AND wc.role='author' AND a.name=?)`, work, name).Scan(&linked); err != nil {
				return err
			}
			if linked {
				continue
			}
		}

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
	if (isBook || isWriting) && h.Editor != "" {
		agent := "book-editor-" + ingest.Hash([]byte(h.Editor))[:24]
		if err := exec("quran-agent", agent, h.Editor, run.Synthetic); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO edition_contributors VALUES(?,?,'editor') ON CONFLICT DO NOTHING`, h.EditionID, agent); err != nil {
			return err
		}
	}

	if isBook {
		if h.AuthorID != "" {
			if _, err := tx.ExecContext(ctx, `INSERT INTO work_contributors SELECT ?,agent_id,'author' FROM scholars WHERE agent_id=? ON CONFLICT DO NOTHING`, work, "scholar-"+h.AuthorID); err != nil {
				return err
			}
			var verified bool
			if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM work_contributors WHERE work_id=? AND agent_id=? AND role='author')`, work, "scholar-"+h.AuthorID).Scan(&verified); err != nil {
				return err
			}
			if !verified {
				return ingest.ErrIntegrity
			}
		}
		for _, relationship := range h.WorkLinks {
			if _, err := tx.ExecContext(ctx, `INSERT INTO book_work_links VALUES(?,?,?,?) ON CONFLICT DO NOTHING`, work, relationship.Target, relationship.Kind, relationship.Evidence); err != nil {
				return err
			}
		}
	}

	if isWriting && !run.Synthetic {
		if err := insertWritingContributors(ctx, tx, h); err != nil {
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
	if !isDua && !isBook && !isWriting {
		if err := exec("hadith-release-details", release, run.FrontMatter, ingest.Hash([]byte(run.FrontMatter)), h.Notice, h.Coverage, h.InventoryEvidence); err != nil {
			return err
		}
	}
	if isBook {
		if err := insertBookHeader(ctx, tx, release, header); err != nil {
			return err
		}
	}
	for _, section := range header.Sections {
		if isBook || isWriting {
			break
		}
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
		title := collection.Title
		if isWriting {
			if v.Writing.Number != "" {
				locator = v.Writing.Number + " · " + v.ID
			} else {
				locator = bookLocator(v)
			}
		}
		if isBook {
			locator = bookLocator(v)
		} else if len(v.Numbers) > 0 {
			locator = v.Numbers[0].Scheme + " " + v.Numbers[0].Value
		}
		sourceURL := v.URL
		if isWriting && sourceURL == "" {
			sourceURL = current.URL
		}
		if err := exec("fixture-version", version, document, h.EditionID, release, revision, artifact, title+" · "+locator, sourceURL, locator); err != nil {
			return errors.Join(err, rows.Close())
		}
		if isWriting {
			if err := insertWriting(ctx, tx, version, h.EditionID, release, v, hash, run.Synthetic); err != nil {
				return errors.Join(err, rows.Close())
			}
		} else if isBook {
			loc := v.Location
			_, err = tx.ExecContext(ctx, `INSERT INTO book_entries VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?)`, version, release, h.EditionID, loc.Volume, v.Chapter, v.Position, v.ID, loc.Basis, loc.Page, loc.FirstLine, loc.LastLine, mustJSON(v), hash)
			if err != nil {
				return errors.Join(err, rows.Close())
			}
		} else if isDua {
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
			if isDua || isBook || isWriting {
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
			if isWriting {
				p := c.Permissions
				if _, err := tx.ExecContext(ctx, `INSERT INTO writing_components VALUES(?,?,?,?,?,?)`, pid, c.Role, p["store"], p["display"], p["index"], p["export"]); err != nil {
					return errors.Join(err, rows.Close())
				}
				continue
			}
			if isBook {
				p := c.Permissions
				if _, err := tx.ExecContext(ctx, `INSERT INTO book_components VALUES(?,?,?,?,?,?)`, pid, c.Role, p["store"], p["display"], p["index"], p["export"]); err != nil {
					return errors.Join(err, rows.Close())
				}
				continue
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
		if isWriting {
			if err := insertWritingRelationships(ctx, tx, documentID(h.EditionID, v.ID)+"-"+id, release, v); err != nil {
				return errors.Join(err, rows.Close())
			}
			continue
		}
		if isBook {
			if err := insertBookReferences(ctx, tx, documentID(h.EditionID, v.ID)+"-"+id, v); err != nil {
				return errors.Join(err, rows.Close())
			}
			continue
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
