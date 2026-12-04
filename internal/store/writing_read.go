// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/store/writing_read.go

package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/lex0de/shiapedia/internal/catalog"
	"github.com/lex0de/shiapedia/internal/search"
	"github.com/lex0de/shiapedia/internal/writing"
)

// WritingFilter scopes a contemporary catalogue to independently identified metadata.
type WritingFilter struct {
	PrimaryOnly                                    bool
	Kind, Source, Agent, Topic, Language, From, To string
	Number, Edition                                string
	After                                          int
}

// Validate bounds all catalogue and reference selectors.
func (f WritingFilter) Validate() error {
	if f.Kind != "" && f.Kind != "fatwa" && f.Kind != "article" || f.Language != "" && f.Language != "ar" && f.Language != "en" && f.Language != "fa" || f.After < 0 || f.After > 100000 || len(f.Number) > 120 {
		return fmt.Errorf("invalid contemporary catalogue filter")
	}
	for _, value := range []string{f.Source, f.Agent, f.Topic, f.Edition} {
		if value != "" && !catalog.ValidID(value) {
			return fmt.Errorf("invalid catalogue identifier")
		}
	}
	for _, date := range []string{f.From, f.To} {
		if date != "" {
			if _, err := time.Parse(time.DateOnly, date); err != nil {
				return fmt.Errorf("use Gregorian date format YYYY-MM-DD")
			}
		}
	}
	if f.From != "" && f.To != "" && f.From > f.To {
		return fmt.Errorf("invalid date range")
	}
	return nil
}

// WritingCard is a permission-checked catalogue result with no source body.
type WritingCard struct {
	ID, Version, Source, Edition, Language, Kind, Type, Title, Date, Locator, Authors string
	Count                                                                             int
}

func (c WritingCard) Path() string {
	return writingPath(c.Kind, c.Source, c.ID, c.Version)
}

func writingPath(kind, source, id, version string) string {
	section := "articles"
	if kind == "fatwa" {
		section = "fatawa"
	}
	return "/" + section + "/" + source + "/" + id + "?" + url.Values{"version": {version}}.Encode()
}

// Writings lists active permitted records in a bounded catalogue window.
func (s *Store) Writings(ctx context.Context, f WritingFilter) ([]WritingCard, error) {
	if err := f.Validate(); err != nil {
		return nil, err
	}
	rows, err := s.db.QueryContext(ctx, `WITH matched AS (
		SELECT v.document_id,v.id,v.source_id,v.edition_title,v.edition_language,v.kind,e.resource_type,
		v.title,e.gregorian,v.record_locator,count(*) OVER() AS matching
		FROM writing_entries e JOIN readable_versions v ON v.id=e.version_id
		WHERE (?1='' OR v.kind=?1) AND (?2='' OR v.source_id=?2) AND (?3='' OR v.edition_language=?3)
		AND (?4='' OR EXISTS(SELECT 1 FROM writing_credits c WHERE c.version_id=v.id AND c.agent_id=?4 AND c.role IN('author','speaker','institution')))
		AND (?5='' OR EXISTS(SELECT 1 FROM writing_subjects sub WHERE sub.version_id=v.id AND sub.topic_id=?5))
		AND (?6='' OR e.gregorian>=?6) AND (?7='' OR e.gregorian<>'' AND e.gregorian<=?7)
		AND (?8='' OR e.number_key=?8) AND (?9='' OR v.edition_id=?9)
		AND (?11=0 OR v.synthetic=1 OR NOT EXISTS(SELECT 1 FROM source_traditions st WHERE st.source_id=v.source_id AND st.tradition='comparative'))
		ORDER BY v.title,v.document_id LIMIT 21 OFFSET ?10
	)
	SELECT document_id,id,source_id,edition_title,edition_language,kind,resource_type,
	coalesce((SELECT original FROM permitted_passages WHERE version_id=m.id AND role='title' ORDER BY ordinal LIMIT 1),m.title),
	gregorian,record_locator,
	coalesce((SELECT group_concat(name,', ') FROM (SELECT a.name FROM writing_credits c JOIN agents a ON a.id=c.agent_id WHERE c.version_id=m.id AND c.role IN('author','institution','speaker') ORDER BY c.position)), ''),
	matching FROM matched m ORDER BY m.title,m.document_id`,
		f.Kind, f.Source, f.Language, f.Agent, f.Topic, f.From, f.To, search.Normalize(f.Number), f.Edition, f.After, f.PrimaryOnly)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []WritingCard
	for rows.Next() {
		var r WritingCard
		if err := rows.Scan(&r.ID, &r.Version, &r.Source, &r.Edition, &r.Language, &r.Kind, &r.Type, &r.Title, &r.Date, &r.Locator, &r.Authors, &r.Count); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// WritingPassage retains the permission and source role of an original component.
type WritingPassage struct {
	Original, Language, Role string
	Ordinal                  int
	CanExport                bool
}

// WritingLink identifies a permitted exact reference or labels its unresolved state.
type WritingLink struct {
	Kind, State, URL, Label, Language string
	Ordinal                           int
}

// WritingReading presents a specific admitted edition and exact revision.
type WritingReading struct {
	catalog.Document
	Kind, Path, Editor string
	Metadata           writing.Metadata
	Credits, Topics    []WritingOption
	Parts              []WritingPassage
	Links              []WritingLink
}

// ReadWriting retrieves a single active or exact historical version with current rights.
func (s *Store) ReadWriting(ctx context.Context, kind, source, id, version string) (WritingReading, error) {
	var out WritingReading
	if kind != "fatwa" && kind != "article" || !catalog.ValidID(source) || !catalog.ValidID(id) || version != "" && !catalog.ValidID(version) {
		return out, sql.ErrNoRows
	}
	var raw string
	err := s.db.QueryRowContext(ctx, `SELECT v.document_id,v.id,v.title,v.work_title,v.edition_id,v.edition_title,
	v.edition_language,v.edition_statement,v.source_id,v.record_locator,v.source_url,v.synthetic,c.id, rev.upstream_version,
	coalesce(json_extract(ir.specification,'$.writing_ingestion.notice'),''),json_extract(we.original_record,'$.writing'),
	coalesce(json_extract(ir.specification,'$.writing_ingestion.editor'),'')
	FROM permitted_versions v JOIN writing_entries we ON we.version_id=v.id
	JOIN citations c ON c.version_id=v.id JOIN editions e ON e.id=v.edition_id
	JOIN source_revisions rev ON rev.id=v.revision_id JOIN import_runs ir ON ir.release_id=v.release_id
	WHERE v.kind=?1 AND v.source_id=?2 AND v.document_id=?3
	AND (v.id=?4 OR (?4='' AND e.active_release_id=v.release_id))
	LIMIT 1`, kind, source, id, version).Scan(&out.ID, &out.Version, &out.Title, &out.Work, &out.EditionID, &out.Edition, &out.EditionLanguage, &out.EditionStatement, &out.SourceID,
		&out.Locator, &out.SourceURL, &out.Synthetic, &out.CitationID, &out.UpstreamVersion, &out.Notice, &raw, &out.Editor)
	if err != nil {
		return out, err
	}
	if err := json.Unmarshal([]byte(raw), &out.Metadata); err != nil {
		return out, err
	}
	out.Kind, out.Path = kind, writingPath(kind, source, out.ID, out.Version)
	if err := s.loadWritingParts(ctx, &out); err != nil {
		return out, err
	}
	if err := s.loadWritingAttribution(ctx, &out); err != nil {
		return out, err
	}
	return out, s.loadWritingLinks(ctx, &out)
}

func (s *Store) loadWritingParts(ctx context.Context, out *WritingReading) error {
	rows, err := s.db.QueryContext(ctx, `SELECT p.original,p.language,p.role,p.ordinal,v.can_export AND p.component_export
	FROM permitted_passages p JOIN permitted_versions v ON v.id=p.version_id
	WHERE p.version_id=? ORDER BY CASE p.role WHEN 'title' THEN 0 WHEN 'question' THEN 1 WHEN 'answer' THEN 2 ELSE 3 END,p.ordinal`, out.Version)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var p WritingPassage
		if err := rows.Scan(&p.Original, &p.Language, &p.Role, &p.Ordinal, &p.CanExport); err != nil {
			return err
		}
		if p.Role == "title" {
			out.Title = p.Original
		}
		out.Parts = append(out.Parts, p)
	}
	return rows.Err()
}

func (s *Store) loadWritingAttribution(ctx context.Context, out *WritingReading) error {
	rows, err := s.db.QueryContext(ctx, `SELECT c.agent_id,a.name,c.role,c.position FROM writing_credits c JOIN agents a ON a.id=c.agent_id WHERE c.version_id=?
	UNION ALL SELECT t.topic_id,CASE WHEN t.origin='editorial' THEN wt.english ELSE t.label END,t.origin,100 AS position
	FROM writing_subjects t LEFT JOIN writing_topics wt ON wt.id=t.topic_id WHERE t.version_id=? ORDER BY 4,1`, out.Version, out.Version)
	if err != nil {
		return err
	}
	defer rows.Close()
	var authors, translators []string
	for rows.Next() {
		var c WritingOption
		var position int
		if err := rows.Scan(&c.ID, &c.Name, &c.Kind, &position); err != nil {
			return err
		}
		switch c.Kind {
		case "author", "institution", "speaker":
			authors = append(authors, c.Name)
		case "translator":
			translators = append(translators, c.Name)
		}
		if c.Kind == "editorial" || c.Kind == "source" {
			out.Topics = append(out.Topics, c)
		} else {
			out.Credits = append(out.Credits, c)
		}
	}
	out.Author, out.Translator = strings.Join(authors, ", "), strings.Join(translators, ", ")
	return rows.Err()
}

func (s *Store) loadWritingLinks(ctx context.Context, out *WritingReading) error {
	rows, err := s.db.QueryContext(ctx, `SELECT r.kind,r.state,p.ordinal,coalesce(r.external_url,''),coalesce(dst.document_id,''),coalesce(dst.id,''),coalesce(dst.title,''),coalesce(de.language,'')
	FROM writing_relationships r JOIN permitted_passages p ON p.id=r.passage_id
	LEFT JOIN document_versions dst ON dst.id=r.target_version
	AND EXISTS(SELECT 1 FROM permitted_versions pv WHERE pv.id=dst.id)
	AND (r.target_ordinal IS NULL OR EXISTS(SELECT 1 FROM permitted_passages gp JOIN grade_assertions ga ON ga.passage_id=gp.id WHERE gp.version_id=dst.id AND gp.ordinal=r.target_ordinal AND ga.verification='verified'))
	LEFT JOIN editions de ON de.id=dst.edition_id
	WHERE p.version_id=? AND (r.state<>'verified-local' OR dst.id IS NOT NULL OR p.role='reference')
	UNION ALL
	SELECT 'translation','verified-local',0,'',src.document_id,src.id,src.title,se.language
	FROM writing_relationships r JOIN permitted_passages p ON p.id=r.passage_id
	JOIN document_versions src ON src.id=p.version_id JOIN editions se ON se.id=src.edition_id
	WHERE r.target_version=? AND r.kind='translation' AND EXISTS(SELECT 1 FROM permitted_versions pv WHERE pv.id=src.id)
	AND NOT EXISTS(SELECT 1 FROM writing_relationships reverse JOIN passages rp ON rp.id=reverse.passage_id
		WHERE rp.version_id=? AND reverse.kind='translation' AND reverse.target_version=src.id)
	ORDER BY 3,1,6,4`, out.Version, out.Version, out.Version)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var r WritingLink
		var doc, version string
		if err := rows.Scan(&r.Kind, &r.State, &r.Ordinal, &r.URL, &doc, &version, &r.Label, &r.Language); err != nil {
			return err
		}
		if doc != "" {
			r.URL = "/documents/" + doc + "/versions/" + version
		} else if r.State == "verified-local" {
			r.State = "target unavailable"
		} else if !catalog.SafeURL(r.URL) {
			r.URL = ""
		}
		out.Links = append(out.Links, r)
	}
	return rows.Err()
}

// WritingKind identifies a permitted version's catalogue for shared citation links.
func (s *Store) WritingKind(ctx context.Context, version string) (string, error) {
	var kind string
	err := s.db.QueryRowContext(ctx, `SELECT v.kind FROM permitted_versions v JOIN writing_entries e ON e.version_id=v.id WHERE v.id=?`, version).Scan(&kind)
	return kind, err
}
