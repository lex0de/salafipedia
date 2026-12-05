// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/store/writing_catalogue.go

package store

import (
	"context"
	"database/sql"
	_ "embed"
	"encoding/json"
	"slices"
	"strings"

	"github.com/lex0de/shiapedia/internal/catalog"
	"github.com/lex0de/shiapedia/internal/ingest"
	"github.com/lex0de/shiapedia/internal/search"
)

//go:embed catalogue/writings.json
var writingCatalogue []byte

func seedWritingCatalogue(ctx context.Context, tx *sql.Tx) error {
	var data struct {
		Scholars                    []Scholar
		Institutions, Topics, Links [][]string
	}
	if err := json.Unmarshal(writingCatalogue, &data); err != nil {
		return err
	}
	for _, s := range data.Scholars {
		id := "scholar-" + s.ID
		if !catalog.ValidID(id) || s.Name == "" || s.Arabic == "" || s.Status != "candidate" || len(s.Sources) == 0 {
			return ingest.ErrIntegrity
		}
		if _, err := tx.ExecContext(ctx, query("quran-agent"), id, s.Name, false); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO scholars(agent_id,metadata,status) VALUES(?,?,'candidate') ON CONFLICT DO NOTHING`, id, mustJSON(s)); err != nil {
			return err
		}
		for _, alias := range []string{s.Name, s.Arabic} {
			if _, err := tx.ExecContext(ctx, `INSERT INTO agent_aliases VALUES(?,?) ON CONFLICT DO NOTHING`, id, alias); err != nil {
				return err
			}
		}
	}
	for _, i := range data.Institutions {
		if len(i) != 5 || !catalog.ValidID(i[0]) || !catalog.SafeURL(i[4]) {
			return ingest.ErrIntegrity
		}
		if _, err := tx.ExecContext(ctx, query("quran-agent"), i[0], i[1], false); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO institutions VALUES(?,?,?,?,?) ON CONFLICT DO NOTHING`, i[0], i[3], i[2], i[4], i[4]); err != nil {
			return err
		}
	}
	for _, t := range data.Topics {
		if len(t) != 3 || !catalog.ValidID(t[0]) {
			return ingest.ErrIntegrity
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO writing_topics VALUES(?,?,?) ON CONFLICT DO NOTHING`, t[0], t[1], t[2]); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO writing_topics VALUES('fiqh','Islamic jurisprudence','الفقه') ON CONFLICT DO NOTHING`); err != nil {
		return err
	}
	for _, l := range data.Links {
		if len(l) != 9 || !catalog.ValidID(l[0]) || !catalog.SafeURL(l[4]) || l[6] == "" {
			return ingest.ErrIntegrity
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO external_resources SELECT ?,?,?,?,?,?,?,?,'2026-12-01',? WHERE EXISTS(SELECT 1 FROM sources WHERE id=?) ON CONFLICT DO NOTHING`, l[0], l[1], l[2], l[3], l[4], l[5], l[7], l[6], nullable(l[8]), l[1]); err != nil {
			return err
		}
	}
	return nil
}

// ExternalResource contains independently authored catalogue metadata and a source URL.
type ExternalResource struct {
	ID, Source, Agent, Kind, URL, Language, Date, Description, Verified, Topic, Attribution, Arabic string
	TopicEnglish, TopicArabic, Path, AnswerNumber, RelatedPath                                      string
}

// ExternalResources exposes catalogue leads independently of full-text search.
func (s *Store) ExternalResources(ctx context.Context, f WritingFilter, term string) ([]ExternalResource, error) {
	all, err := s.db.QueryContext(ctx, `SELECT x.id,x.source_id,coalesce(x.agent_id,''),x.kind,x.url,x.language,x.published,x.description,x.verified_at,coalesce(x.topic_id,''),coalesce(a.name,''),coalesce(i.arabic,json_extract(sc.metadata,'$.Arabic'),''),coalesce(wt.english,''),coalesce(wt.arabic,'')
	FROM external_resources x JOIN active_sources s ON s.id=x.source_id
	LEFT JOIN agents a ON a.id=x.agent_id LEFT JOIN institutions i ON i.agent_id=a.id LEFT JOIN scholars sc ON sc.agent_id=a.id
	LEFT JOIN writing_topics wt ON wt.id=x.topic_id
	WHERE s.synthetic=0 AND s.status IN('link-only','conditional','approved')
	AND (x.source_id<>'islamqa-info-links' OR s.status='link-only')
	AND (?=0 OR NOT EXISTS(SELECT 1 FROM source_traditions st WHERE st.source_id=s.id AND st.tradition='comparative'))
	AND (?='' OR x.kind=? OR x.kind IN('catalogue','book') AND ?='article')
	AND (?='' OR x.source_id=?) AND (?='' OR x.agent_id=?) AND (?='' OR x.language=?)
	AND (?='' OR x.topic_id=?) AND (?='' OR x.published>=?) AND (?='' OR x.published<>'' AND x.published<=?)
	ORDER BY x.source_id,x.id LIMIT 100`, f.PrimaryOnly, f.Kind, f.Kind, f.Kind, f.Source, f.Source, f.Agent, f.Agent, f.Language, f.Language,
		f.Topic, f.Topic, f.From, f.From, f.To, f.To)
	if err != nil {
		return nil, err
	}
	defer all.Close()
	var out []ExternalResource
	var qa []islamqaSeed
	words := strings.Fields(search.Normalize(term))
	for all.Next() {
		var r ExternalResource
		if err := all.Scan(&r.ID, &r.Source, &r.Agent, &r.Kind, &r.URL, &r.Language, &r.Date, &r.Description, &r.Verified, &r.Topic, &r.Attribution, &r.Arabic, &r.TopicEnglish, &r.TopicArabic); err != nil {
			return nil, err
		}
		if r.Source == catalog.IslamQALinks {
			ref := catalog.IslamQAReference{Language: r.Language, Number: strings.TrimPrefix(r.ID, "islamqa-"+r.Language+"-")}
			if !ref.Valid() || ref.URL() != r.URL {
				continue
			}
			if qa == nil {
				qa, err = islamqaEntries()
				if err != nil {
					return nil, err
				}
			}
			index := slices.IndexFunc(qa, func(seed islamqaSeed) bool { return seed.IslamQAReference == ref })
			if index < 0 {
				continue
			}
			r.Path, r.AnswerNumber, r.Attribution, r.Arabic = ref.Path(), ref.Number, "IslamQA.info (publisher)", "الإسلام سؤال وجواب"
			if peer := qa[index].Related; peer != "" {
				r.RelatedPath = (catalog.IslamQAReference{Language: peer, Number: ref.Number}).Path()
			}
		}
		text := search.Normalize(strings.Join([]string{r.Description, r.Attribution, r.Arabic, r.Topic, r.TopicEnglish, r.TopicArabic, r.Source}, " "))
		if catalog.SafeURL(r.URL) && !slices.ContainsFunc(words, func(word string) bool { return !strings.Contains(text, word) }) {
			out = append(out, r)
		}
	}
	return out, all.Err()
}

// WritingOption is a browsable institutional, individual or topical identity.
type WritingOption struct {
	ID, Name, Arabic, Kind, URL string
}

// WritingOptions returns candidate institutions, attributed contributors and editorial topics.
func (s *Store) WritingOptions(ctx context.Context) ([]WritingOption, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT a.id,a.name,i.arabic,'institution',i.homepage FROM institutions i JOIN agents a ON a.id=i.agent_id WHERE EXISTS(SELECT 1 FROM external_resources x JOIN active_sources src ON src.id=x.source_id WHERE x.agent_id=a.id)
	UNION ALL SELECT id,english,arabic,'topic','' FROM writing_topics
	UNION ALL SELECT a.id,a.name,coalesce(json_extract(sc.metadata,'$.Arabic'),''),'scholar','' FROM agents a LEFT JOIN scholars sc ON sc.agent_id=a.id
	WHERE EXISTS(SELECT 1 FROM external_resources x JOIN active_sources src ON src.id=x.source_id WHERE x.agent_id=a.id AND src.status IN('link-only','conditional','approved'))
	OR EXISTS(SELECT 1 FROM writing_credits c JOIN readable_versions v ON v.id=c.version_id WHERE c.agent_id=a.id AND c.role IN('author','speaker'))
	EXCEPT SELECT a.id,a.name,coalesce(json_extract(sc.metadata,'$.Arabic'),''),'scholar','' FROM institutions i JOIN agents a ON a.id=i.agent_id LEFT JOIN scholars sc ON sc.agent_id=a.id
	ORDER BY 4,2`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []WritingOption
	for rows.Next() {
		var item WritingOption
		if err := rows.Scan(&item.ID, &item.Name, &item.Arabic, &item.Kind, &item.URL); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}
