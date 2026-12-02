// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/store/islamqa.go

package store

import (
	"context"
	"database/sql"
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/lex0de/salafipedia/internal/catalog"
)

//go:embed catalogue/islamqa.json
var islamqaCatalogue []byte

type islamqaSeed struct {
	catalog.IslamQAReference
	Topic, Description, Related string
}

func islamqaEntries() ([]islamqaSeed, error) {
	var entries []islamqaSeed
	if err := json.Unmarshal(islamqaCatalogue, &entries); err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	for _, e := range entries {
		if !e.Valid() || e.Language == "" || !catalog.ValidID(e.Topic) || strings.TrimSpace(e.Description) == "" || len(e.Description) > 512 || seen[e.Path()] || e.Related != "" && (e.Related == e.Language || e.Related != "ar" && e.Related != "en") {
			return nil, fmt.Errorf("invalid curated IslamQA metadata")
		}
		seen[e.Path()] = true
	}
	for _, e := range entries {
		if e.Related != "" && !seen[(catalog.IslamQAReference{Language: e.Related, Number: e.Number}).Path()] {
			return nil, fmt.Errorf("missing verified provider language destination")
		}
	}
	return entries, nil
}

func seedIslamQA(ctx context.Context, tx *sql.Tx, registry *catalog.Registry) error {
	entries, err := islamqaEntries()
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM external_resources WHERE source_id=?`, catalog.IslamQALinks); err != nil {
		return err
	}
	allowed := false
	for _, source := range registry.Sources {
		if source.ID == catalog.IslamQALinks && source.Status == "link-only" && source.Rights.Metadata == catalog.IslamQAMetadataScope {
			allowed = true
			break
		}
	}
	if !allowed {
		return nil
	}
	for _, e := range entries {
		id := "islamqa-" + e.Language + "-" + e.Number
		if _, err := tx.ExecContext(ctx, `INSERT INTO external_resources(id,source_id,agent_id,kind,url,language,published,description,verified_at,topic_id)
		SELECT ?,?,NULL,'fatwa',?,?,'',?,'2026-12-02',? WHERE EXISTS(SELECT 1 FROM sources WHERE id=? AND status='link-only')`,
			id, catalog.IslamQALinks, e.URL(), e.Language, e.Description, e.Topic, catalog.IslamQALinks); err != nil {
			return err
		}
	}
	return nil
}

// IslamQALink binds one verified external record to optional provider-linked languages.
type IslamQALink struct {
	ExternalResource
	Reference   catalog.IslamQAReference
	RelatedPath string
}

// IslamQAResults selects reviewed link-only metadata by exact language and number.
func (s *Store) IslamQAResults(ctx context.Context, ref catalog.IslamQAReference, topic string) ([]IslamQALink, error) {
	f := WritingFilter{Kind: "fatwa", Source: catalog.IslamQALinks, Language: ref.Language, Topic: topic}
	rows, err := s.ExternalResources(ctx, f, "")
	if err != nil {
		return nil, err
	}
	seeds, err := islamqaEntries()
	if err != nil {
		return nil, err
	}
	var result []IslamQALink
	for _, row := range rows {
		for _, seed := range seeds {
			if row.URL != seed.URL() || row.Language != seed.Language || ref.Number != "" && ref.Number != seed.Number {
				continue
			}
			link := IslamQALink{ExternalResource: row, Reference: seed.IslamQAReference}
			if seed.Related != "" {
				peer := catalog.IslamQAReference{Language: seed.Related, Number: seed.Number}
				// Backend permissions are rechecked by the destination route.
				link.RelatedPath = peer.Path()
			}
			result = append(result, link)
		}
	}
	return result, nil
}
