// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/store/dua_read.go

package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"github.com/lex0de/shiapedia/internal/hadith"
	"github.com/lex0de/shiapedia/internal/ingest"
)

// DuaSelection selects an individual version or a page of admitted records.
type DuaSelection struct {
	Collection                                       string
	Print                                            bool
	Edition, Chapter, Topic, Document, Version, Mode string
	Offset                                           int
	Daily                                            bool
}

// DuaText retains only currently permitted passage data.
type DuaText struct {
	hadith.Component
	CanExport bool
	Link      string
}

// DuaReading identifies one edition-specific record on a reading page.
type DuaReading struct {
	Collection                                                                                                                                                 string
	More                                                                                                                                                       bool
	ID, Version, Edition, Title, Language, Source, Locator, Revision, Chapter, ArabicChapter, EnglishChapter, Kind, Notice, Provider, Author, Contributor, URL string
	Position                                                                                                                                                   int
	Texts                                                                                                                                                      []DuaText
	Previous, Next                                                                                                                                             string
}

// Path returns the version-specific reader path.
func (r DuaReading) Path() string {
	collection := r.Collection
	if collection == "" {
		collection = "hisn-al-muslim"
	}
	return "/duas/" + collection + "/" + r.Edition + "/" + r.ID + "?version=" + r.Version
}

// DuaEditions counts independently admitted titles.
func (s *Store) DuaEditions(ctx context.Context) ([]HadithEdition, error) {
	return s.localEditions(ctx, "dua-editions")
}

// DuaChapters returns source-ordered chapter titles.
func (s *Store) DuaChapters(ctx context.Context, edition string) ([]hadith.Section, error) {
	rows, err := s.db.QueryContext(ctx, query("dua-contents"), edition)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []hadith.Section
	for rows.Next() {
		var c hadith.Section
		if err := rows.Scan(&c.ID, &c.Arabic, &c.English, &c.Number); err != nil {
			return nil, err
		}
		result = append(result, c)
	}
	return result, rows.Err()
}

// DuaTopics lists only currently visible classifications.
func (s *Store) DuaTopics(ctx context.Context) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, query("dua-topics"))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var topics []string
	for rows.Next() {
		var t string
		if err := rows.Scan(&t); err != nil {
			return nil, err
		}
		topics = append(topics, t)
	}
	return topics, rows.Err()
}

// DuaRead loads an ordered page, related versions and their rights in one snapshot.
func (s *Store) DuaRead(ctx context.Context, q DuaSelection) ([]DuaReading, error) {
	if q.Offset < 0 || q.Offset > 100000 || q.Mode != "combined" && q.Mode != "arabic" && q.Mode != "english" && q.Mode != "persian" {
		return nil, ErrCursor
	}
	limit := 20
	if q.Print {
		limit = 100000
	}
	root := "dua-root-topic"
	if q.Document != "" {
		root = "dua-root-record"
	} else if q.Chapter != "" {
		root = "dua-root-chapter"
	} else if q.Topic == "" {
		return nil, ErrCursor
	} else if q.Daily {
		root = "dua-root-daily"
	}
	statement := "WITH selected(version_id) AS MATERIALIZED (" + query(root) + ") " + query("dua-reading")
	rows, err := s.db.QueryContext(ctx, statement, sql.Named("page_limit", limit), sql.Named("collection", q.Collection), sql.Named("edition", q.Edition), sql.Named("chapter", q.Chapter), sql.Named("document", q.Document), sql.Named("version", q.Version), sql.Named("topic", q.Topic), sql.Named("daily", q.Daily), sql.Named("offset", q.Offset), sql.Named("mode", q.Mode), sql.Named("include_links", q.Document != "" || q.Chapter != "" || q.Daily))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []DuaReading
	size := 0
	for rows.Next() {
		var r DuaReading
		var reviewed bool
		var p DuaText
		var evidence, target, version, previous, pv, next, nv string
		if err := rows.Scan(&r.ID, &r.Version, &r.Edition, &r.Title, &r.Language, &r.Source, &r.Locator, &r.Revision, &r.Chapter, &r.ArabicChapter, &r.EnglishChapter, &r.Position, &r.Kind, &r.Notice, &r.Provider, &r.Author, &r.Contributor, &r.URL, &p.Text, &evidence, &p.CanExport, &target, &version, &reviewed, &previous, &pv, &next, &nv, &r.More, &r.Collection); err != nil {
			return nil, err
		}
		size += len(p.Text) + len(evidence)
		if size > 16<<20 {
			return nil, errors.New("reading page exceeds size limit")
		}
		original := p.Text
		if err := json.Unmarshal([]byte(evidence), &p.Component); err != nil {
			return nil, err
		}
		p.Text = original
		if d := p.Detail; d != nil && p.Role == "reference" {
			if reviewed {
				d.State = "verified-local"
			}
			switch d.State {
			case "verified-local":
				if target != "" {
					p.Link = "/documents/" + target + "/versions/" + version
				} else {
					d.State = "not-admitted"
				}
			case "verified-external":
				p.Link = d.Target
			}
		}
		if len(out) == 0 || out[len(out)-1].Version != r.Version {
			if previous != "" {
				r.Previous = "/documents/" + previous + "/versions/" + pv
			}
			if next != "" {
				r.Next = "/documents/" + next + "/versions/" + nv
			}
			out = append(out, r)
		}
		out[len(out)-1].Texts = append(out[len(out)-1].Texts, p)
	}
	return out, rows.Err()
}

// CheckDuaPrint requires export permission for every displayed original.
func CheckDuaPrint(records []DuaReading) error {
	for _, r := range records {
		for _, p := range r.Texts {
			if !p.CanExport {
				return ingest.ErrPermission
			}
		}
	}
	return nil
}
