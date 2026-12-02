// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/store/writing_ingest.go

package store

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/lex0de/salafipedia/internal/catalog"
	"github.com/lex0de/salafipedia/internal/hadith"
	"github.com/lex0de/salafipedia/internal/ingest"
	"github.com/lex0de/salafipedia/internal/search"
)

func writingDocument(edition, id string) string {
	return "writing-" + edition + "-" + ingest.Hash([]byte(id))[:24]
}

func insertWritingContributors(ctx context.Context, tx *sql.Tx, spec *catalog.LocalSource) error {
	for _, c := range spec.WritingContributors {
		if _, err := tx.ExecContext(ctx, query("quran-agent"), c.ID, c.Name, false); err != nil {
			return err
		}
		if c.Kind != "person" {
			if _, err := tx.ExecContext(ctx, `INSERT INTO institutions VALUES(?,?,?,'',?) ON CONFLICT DO NOTHING`, c.ID, c.Kind, c.Arabic, c.Evidence); err != nil {
				return err
			}
		}
		var valid bool
		err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM agents a LEFT JOIN institutions i ON i.agent_id=a.id WHERE a.id=? AND a.name=? AND a.synthetic=0 AND coalesce(i.kind,'person')=?)`, c.ID, c.Name, c.Kind).Scan(&valid)
		if err != nil {
			return err
		}
		if !valid {
			return fmt.Errorf("%w: incompatible edition-specific contributor %q", ingest.ErrIntegrity, c.ID)
		}
	}
	return nil
}

func insertWriting(ctx context.Context, tx *sql.Tx, version, edition, release string, record hadith.Record, hash string, synthetic bool) error {
	w := record.Writing
	_, err := tx.ExecContext(ctx, `INSERT INTO writing_entries VALUES(?,?,?,?,?,?,?,?,?,?,?)`, version, release, edition, record.ID, record.Position, w.Type, search.Normalize(w.Number), w.Gregorian, bookLocator(record), mustJSON(record), hash)
	if err != nil {
		return err
	}
	for i, c := range w.Credits {
		var agentKind string
		err := tx.QueryRowContext(ctx, `SELECT coalesce(i.kind,'person') FROM agents a LEFT JOIN institutions i ON i.agent_id=a.id WHERE a.id=? AND a.synthetic=?`, c.Agent, synthetic).Scan(&agentKind)
		if err != nil || !validWritingCredit(c.Role, agentKind) {
			return fmt.Errorf("%w: contributor %q has the wrong identity or role", ingest.ErrIntegrity, c.Agent)
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO writing_credits VALUES(?,?,?,?)`, version, c.Agent, c.Role, i+1); err != nil {
			return err
		}
	}
	for _, topic := range w.Topics {
		if topic.Origin == "editorial" {
			var exists bool
			if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM writing_topics WHERE id=?)`, topic.ID).Scan(&exists); err != nil {
				return err
			}
			if !exists {
				return fmt.Errorf("%w: unknown editorial topic %q", ingest.ErrIntegrity, topic.ID)
			}
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO writing_subjects VALUES(?,?,?,?)`, version, topic.ID, topic.Origin, topic.Label); err != nil {
			return err
		}
	}
	return nil
}

func validWritingCredit(role, kind string) bool {
	switch role {
	case "institution":
		return kind == "committee" || kind == "institution" || kind == "foundation"
	case "publisher":
		return kind == "publisher" || kind == "institution" || kind == "foundation"
	case "operator":
		return kind == "operator" || kind == "institution" || kind == "foundation"
	default:
		return kind == "person"
	}
}

func insertWritingRelationships(ctx context.Context, tx *sql.Tx, version, release string, v hadith.Record) error {
	insert := func(ordinal int, kind, state string, target, external any, targetOrdinal *int, evidence string) error {
		_, err := tx.ExecContext(ctx, `INSERT INTO writing_relationships SELECT p.id,?,?,?,?,?,? FROM passages p WHERE p.version_id=? AND p.ordinal=?`, kind, state, target, external, targetOrdinal, evidence, version, ordinal)
		return err
	}
	for _, r := range v.Location.References {
		var target, external any
		switch r.State {
		case "verified-local":
			var valid bool
			err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM permitted_versions WHERE id=? AND kind=? UNION ALL SELECT 1 FROM writing_entries we JOIN editions e ON e.id=we.edition_id JOIN works w ON w.id=e.work_id WHERE we.version_id=? AND we.release_id=? AND w.kind=?)`, r.Target, r.Kind, r.Target, release, r.Kind).Scan(&valid)
			if err != nil {
				return err
			}
			if r.Kind == "hadith-grade" {
				err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM permitted_versions v JOIN permitted_passages p ON p.version_id=v.id JOIN grade_assertions g ON g.passage_id=p.id WHERE v.id=? AND v.kind='hadith' AND p.ordinal=? AND p.role='grade' AND g.verification='verified')`, r.Target, r.TargetOrdinal).Scan(&valid)
				if err != nil {
					return err
				}
			}
			if !valid || r.Target == version {
				return fmt.Errorf("%w: exact reference target is absent or has the wrong resource type", ingest.ErrIntegrity)
			}
			target = r.Target
		case "verified-external":
			external = r.Target
		}
		if err := insert(r.Ordinal, r.Kind, r.State, target, external, r.TargetOrdinal, r.Evidence); err != nil {
			return err
		}
	}
	for _, rel := range v.Relations {
		var valid bool
		err := tx.QueryRowContext(ctx, `SELECT EXISTS(
			SELECT 1 FROM document_versions dst JOIN editions de ON de.id=dst.edition_id
			JOIN document_versions src ON src.id=? JOIN editions se ON se.id=src.edition_id
			JOIN writing_entries dw ON dw.version_id=dst.id JOIN writing_entries sw ON sw.version_id=src.id
			WHERE dst.id=? AND src.id<>dst.id
			AND (dst.release_id=src.release_id OR EXISTS(SELECT 1 FROM permitted_versions WHERE id=dst.id))
			AND (?<>'translation' OR (de.language<>se.language AND de.work_id=se.work_id AND dw.resource_type=sw.resource_type))
			AND (?<>'revision' OR dst.document_id=src.document_id)
		)`, version, rel.TargetVersion, rel.Kind, rel.Kind).Scan(&valid)
		if err != nil {
			return err
		}
		if !valid {
			return fmt.Errorf("%w: absent or incompatible relationship target", ingest.ErrIntegrity)
		}
		if err := insert(0, rel.Kind, "verified-local", rel.TargetVersion, nil, nil, rel.Evidence); err != nil {
			return err
		}
	}
	return nil
}
