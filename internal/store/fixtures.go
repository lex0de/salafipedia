// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/store/fixtures.go

package store

import (
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/lex0de/salafipedia/internal/catalog"
	"github.com/lex0de/salafipedia/internal/rights"
	"github.com/lex0de/salafipedia/internal/search"
)

//go:embed testdata/development.json
var developmentFixture []byte

type fixtureDocument struct{ ID, Source, Author, Edition, Language, Title, Locator, Original, Aliases string }

// SeedDevelopment is explicitly CLI-only and refuses nonempty content databases.
// It has no source URL input and cannot grant permissions to real datasets.
func (s *Store) SeedDevelopment(ctx context.Context) error {
	return s.publishDevelopment(ctx, developmentFixture)
}

func (s *Store) publishDevelopment(ctx context.Context, fixture []byte) error {
	if !s.write {
		return fmt.Errorf("maintenance mode required")
	}
	if err := s.CheckSchema(ctx); err != nil {
		return err
	}
	var payload struct {
		Notice    string
		Documents []fixtureDocument
	}
	if err := json.Unmarshal(fixture, &payload); err != nil {
		return err
	}
	if len(payload.Documents) == 0 || len(payload.Documents) > 64 {
		return fmt.Errorf("invalid fixture size")
	}
	for _, d := range payload.Documents {
		if !strings.HasPrefix(d.ID, "synthetic-") || !strings.HasPrefix(d.Edition, "synthetic-") || !strings.HasPrefix(d.Author, "synthetic-") || !catalog.ValidID(d.ID) || !catalog.ValidID(d.Edition) || !catalog.ValidID(d.Author) || !utf8.ValidString(d.Original) || len(d.Original) > 4096 {
			return fmt.Errorf("invalid synthetic fixture")
		}
		if d.Source != "synthetic-open" && d.Source != "synthetic-denied" && d.Source != "synthetic-unknown" {
			return fmt.Errorf("fixture cannot name a real source")
		}
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var count int
	if err := tx.QueryRowContext(ctx, query("fixture-empty")).Scan(&count); err != nil {
		return err
	}
	if count != 0 {
		return fmt.Errorf("fixtures require an empty initialized content database")
	}
	exec := func(name string, args ...any) error { _, err := tx.ExecContext(ctx, query(name), args...); return err }
	if err := exec("development-enable"); err != nil {
		return err
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	hash := fmt.Sprintf("%x", sha256.Sum256(fixture))
	for _, id := range []string{"synthetic-open", "synthetic-denied", "synthetic-unknown", "synthetic-unavailable"} {
		decision := "allow"
		if id == "synthetic-denied" {
			decision = "deny"
		}
		if id == "synthetic-unknown" || id == "synthetic-unavailable" {
			decision = "unknown"
		}
		p := rights.Permissions{"fetch": "allow", "store": "allow", "index": decision, "display": decision, "export": "deny", "redistribute": "deny"}
		public := catalog.PublicSource{ID: id, Title: "Synthetic fixture: " + id, Provider: "Salafipedia development fixtures (invented)", Kind: "synthetic", Status: "approved", Version: "fixture-v1", Attribution: "Invented engineering data; no religious source", Coverage: "Small synthetic demonstration only", Availability: "Synthetic development content", Languages: []string{"ar", "en", "ar-Latn"}, Permissions: p, License: "ISC for original synthetic prose"}
		if id == "synthetic-unavailable" {
			public.Availability = "Unavailable synthetic source; no documents"
		}
		if decision != "allow" && id != "synthetic-unavailable" {
			public.Availability = "Synthetic stored record; display and indexing " + decision
		}
		public.Verification = "Synthetic engineering fixture only; no scholarly review or source admission"
		seen := map[string]bool{}
		for _, document := range payload.Documents {
			if document.Source != id || seen[document.Edition] {
				continue
			}
			seen[document.Edition] = true
			statement := "Synthetic development edition 1"
			public.Editions = append(public.Editions, catalog.Edition{
				ID: document.Edition, Title: "Invented " + document.Edition,
				Language: document.Language, Statement: &statement,
				Authors:     []string{"Invented " + document.Author},
				Translators: []string{"Invented synthetic-translator"},
				Review:      "Synthetic engineering data only; no scholarly review",
			})
		}
		encoded, err := json.Marshal(public)
		if err != nil {
			return err
		}
		if err := exec("fixture-source", id, string(encoded)); err != nil {
			return err
		}
		if err := exec("grant-upsert", id, p["fetch"], p["store"], p["index"], p["display"], p["export"], p["redistribute"], "Synthetic fixture only"); err != nil {
			return err
		}
		if err := exec("fixture-revision", id+"-revision", id, hash, now); err != nil {
			return err
		}
		if err := exec("fixture-artifact", id+"-artifact", id+"-revision", hash, len(fixture)); err != nil {
			return err
		}
	}
	for _, id := range []string{"synthetic-editor-a", "synthetic-editor-b", "synthetic-translator"} {
		if err := exec("fixture-agent", id, "Invented "+id); err != nil {
			return err
		}
		if err := exec("fixture-alias", id, "shared-editor"); err != nil {
			return err
		}
		if err := exec("fixture-work", id+"-notebook", "Synthetic notebook by "+id); err != nil {
			return err
		}
		if err := exec("fixture-author", id+"-notebook", id); err != nil {
			return err
		}
	}
	editions := map[string]bool{}
	for _, d := range payload.Documents {
		decision := "allow"
		if d.Source == "synthetic-denied" {
			decision = "deny"
		}
		if d.Source == "synthetic-unknown" {
			decision = "unknown"
		}
		if !editions[d.Edition] {
			if err := exec("fixture-edition", d.Edition, d.Author+"-notebook", d.Source, "Invented "+d.Edition, d.Language); err != nil {
				return err
			}
			if err := exec("fixture-translator", d.Edition, "synthetic-translator"); err != nil {
				return err
			}
			if err := exec("fixture-edition-grant", d.Source, d.Edition, decision, decision); err != nil {
				return err
			}
			if err := exec("fixture-release", d.Edition+"-release", d.Edition, d.Source, d.Source+"-revision"); err != nil {
				return err
			}
			editions[d.Edition] = true
		}
		version := d.ID + "-v1"
		if err := exec("fixture-document", d.ID, d.Edition, d.ID); err != nil {
			return err
		}
		if err := exec("fixture-version", version, d.ID, d.Edition, d.Edition+"-release", d.Source+"-revision", d.Source+"-artifact", d.Title, "", d.Locator); err != nil {
			return err
		}
		var passage int64
		if err := tx.QueryRowContext(ctx, query("fixture-passage"), version, d.ID, d.Language, d.Original, fmt.Sprintf("%x", sha256.Sum256([]byte(d.Original)))).Scan(&passage); err != nil {
			return err
		}
		if err := exec("fixture-review", version, now); err != nil {
			return err
		}
		if err := exec("fixture-citation", "cite-"+d.ID, version, d.Locator); err != nil {
			return err
		}
		if decision == "allow" {
			normal, aliases := search.Normalize(d.Original), search.Normalize(d.Aliases)
			if err := exec("fixture-projection", passage, normal, aliases, search.NormalizerVersion); err != nil {
				return err
			}
			if err := exec("fixture-original-index", passage, d.Original); err != nil {
				return err
			}
			if err := exec("fixture-normal-index", passage, normal, aliases); err != nil {
				return err
			}
		}
	}
	for edition := range editions {
		if err := exec("fixture-publish", now, edition+"-release"); err != nil {
			return err
		}
		if err := exec("fixture-activate", edition+"-release", edition); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) verifyProjections(ctx context.Context) error {
	rows, err := s.db.QueryContext(ctx, query("projection-check"))
	if err != nil {
		return err
	}
	for rows.Next() {
		var original, normalized, version string
		if err := rows.Scan(&original, &normalized, &version); err != nil {
			return errors.Join(err, rows.Close())
		}
		if normalized != search.Normalize(original) || version != search.NormalizerVersion {
			return errors.Join(fmt.Errorf("%w: normalized projection", ErrIntegrity), rows.Close())
		}
	}
	return errors.Join(rows.Err(), rows.Close())
}
