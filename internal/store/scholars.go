// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/store/scholars.go

package store

import (
	"context"
	"database/sql"
	_ "embed"
	"encoding/json"
	"errors"
	"strings"

	"github.com/lex0de/shiapedia/internal/catalog"
	"github.com/lex0de/shiapedia/internal/ingest"
	"github.com/lex0de/shiapedia/internal/search"
)

//go:embed catalogue/scholars.json
var scholarCatalogue []byte

//go:embed catalogue/books.json
var bookCatalogue []byte

// ScholarFact is an attributed statement. Conflicting statements can coexist.
type ScholarFact struct {
	Label, Value, Source string
}

// Scholar holds candidate identity metadata, independently of edition admission.
type Scholar struct {
	Tradition                                                   string
	Roles                                                       []string
	ImamNumber                                                  int
	ID, Name, Arabic, Period, Language, Region, Status, Website string
	Sources, Aliases, Specializations                           []string
	Relationships                                               []ScholarRelationship
	Facts                                                       []ScholarFact
	Local                                                       bool
}

// ScholarRelationship describes an explicitly attributed teacher or student.
type ScholarRelationship struct {
	ID, Name, Kind, Evidence string
}

func seedScholars(ctx context.Context, tx *sql.Tx) error {
	var entries []Scholar
	if err := json.Unmarshal(scholarCatalogue, &entries); err != nil {
		return err
	}
	for _, s := range entries {
		id := "scholar-" + s.ID
		if !catalog.ValidID(id) || s.Name == "" || s.Arabic == "" || s.Status != "candidate" {
			return ingest.ErrIntegrity
		}
		if _, err := tx.ExecContext(ctx, query("quran-agent"), id, s.Name, false); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO scholars(agent_id,metadata,status) VALUES(?,?,'candidate') ON CONFLICT(agent_id) DO NOTHING`, id, mustJSON(s)); err != nil {
			return err
		}
		for _, a := range append([]string{s.Name, s.Arabic}, s.Aliases...) {
			if _, err := tx.ExecContext(ctx, `INSERT INTO agent_aliases VALUES(?,?) ON CONFLICT DO NOTHING`, id, a); err != nil {
				return err
			}
		}
	}
	for _, s := range entries {
		for _, r := range s.Relationships {
			if !catalog.ValidID(r.ID) || !catalog.SafeURL(r.Evidence) {
				return ingest.ErrIntegrity
			}
			if _, err := tx.ExecContext(ctx, `INSERT INTO scholar_relationships VALUES(?,?,?,?) ON CONFLICT DO NOTHING`, "scholar-"+s.ID, "scholar-"+r.ID, r.Kind, r.Evidence); err != nil {
				return err
			}
		}
	}

	var works [][]string
	if err := json.Unmarshal(bookCatalogue, &works); err != nil {
		return err
	}
	for _, w := range works {
		if len(w) != 5 {
			return ingest.ErrIntegrity
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO works VALUES(?,?,'book') ON CONFLICT DO NOTHING`, w[0], w[1]); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO book_titles VALUES(?,?,?,'Owner discovery queue') ON CONFLICT DO NOTHING`, w[0], w[2], w[4]); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO work_contributors VALUES(?,?,'author') ON CONFLICT DO NOTHING`, w[0], "scholar-"+w[3]); err != nil {
			return err
		}
	}
	return nil
}

// Scholars returns approved and visibly marked candidate identities.
func (s *Store) Scholars(ctx context.Context) ([]Scholar, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT sc.metadata,sc.status,EXISTS(SELECT 1 FROM work_contributors wc JOIN readable_versions v ON v.work_id=wc.work_id WHERE wc.agent_id=sc.agent_id AND wc.role='author' AND v.kind='book') OR EXISTS(SELECT 1 FROM writing_credits wc JOIN readable_versions v ON v.id=wc.version_id WHERE wc.agent_id=sc.agent_id AND wc.role IN('author','speaker')) FROM scholars sc JOIN agents a ON a.id=sc.agent_id WHERE json_extract(sc.metadata,'$.Tradition')='imami' ORDER BY a.name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Scholar
	for rows.Next() {
		var raw, status string
		var local bool
		if err := rows.Scan(&raw, &status, &local); err != nil {
			return nil, err
		}
		var row Scholar
		if err := json.Unmarshal([]byte(raw), &row); err != nil {
			return nil, err
		}
		row.Status, row.Local = status, local
		out = append(out, row)
	}
	return out, rows.Err()
}

// MatchScholar matches whole normalized aliases or snippets for catalogue filtering.
func MatchScholar(s Scholar, query string, exact bool) bool {
	query = search.Normalize(strings.TrimSpace(query))
	if query == "" {
		return !exact
	}
	for _, n := range append([]string{s.Name, s.Arabic}, s.Aliases...) {
		n = search.Normalize(n)
		if query == n || !exact && strings.Contains(n, query) {
			return true
		}
	}
	return false
}

// ScholarRelationships returns documented identity links only.
func (s *Store) ScholarRelationships(ctx context.Context, id string) ([]ScholarRelationship, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT substr(a.id,9),a.name,r.kind,r.evidence FROM scholar_relationships r JOIN agents a ON a.id=r.object WHERE r.subject=? ORDER BY r.kind,a.name`, "scholar-"+id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []ScholarRelationship
	for rows.Next() {
		var r ScholarRelationship
		if err := rows.Scan(&r.ID, &r.Name, &r.Kind, &r.Evidence); err != nil {
			return nil, err
		}
		result = append(result, r)
	}
	return result, rows.Err()
}

// ApproveScholar records an explicit identity review without admitting any works.
func (s *Store) ApproveScholar(ctx context.Context, id, reviewer string) error {
	if !s.write || !catalog.ValidID(id) || strings.TrimSpace(reviewer) == "" || len(reviewer) > 160 {
		return ingest.ErrPermission
	}
	result, err := s.db.ExecContext(ctx, `UPDATE scholars SET status='approved',reviewer=? WHERE agent_id=? AND status='candidate'`, reviewer, "scholar-"+id)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return errors.New("identity absent or already approved")
	}
	return nil
}
