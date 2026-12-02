// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/store/dossier.go

package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/lex0de/salafipedia/internal/dossiers"
	"github.com/lex0de/salafipedia/internal/ingest"
)

// Dossier is an exact private or publicly authorized revision.
type Dossier struct {
	Context                                                                   []DossierContext
	ContextLimited                                                            bool
	Input                                                                     dossiers.Input
	Number                                                                    int
	Digest, State, Created, Reviewer, ReviewedAt, PublishedAt, ReviewFindings string
	Synthetic, ReviewRequired, CanPrint                                       bool
	Sections                                                                  [][]DossierEvidence
}

func dossierTime() string { return time.Now().UTC().Format(time.RFC3339Nano) }

func dossierDigest(raw string, links []dossierBinding) string {
	return ingest.Hash([]byte(raw + "\x00" + mustJSON(links)))
}

func dossierTargets(d dossiers.Input) []dossiers.Target {
	var targets []dossiers.Target
	for _, section := range d.Sections {
		for _, e := range section.Evidence {
			targets = append(targets, e.Target)
		}
	}
	return targets
}

// SaveDossier creates a private immutable revision. Revising never changes an active publication.
func (s *Store) SaveDossier(ctx context.Context, input dossiers.Input, revise bool) (Dossier, error) {
	var result Dossier
	if !s.write {
		return result, ingest.ErrPermission
	}
	raw, _, err := dossiers.Canonical(input)
	if err != nil {
		return result, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return result, err
	}
	defer tx.Rollback()
	var latest int
	var development bool
	if err := tx.QueryRowContext(ctx, `SELECT coalesce((SELECT max(number) FROM dossier_revisions WHERE slug=?),0),development FROM library_state WHERE id=1`, input.Slug).Scan(&latest, &development); err != nil {
		return result, err
	}
	if revise != (latest > 0) {
		return result, errors.New("use create for an unused slug and revise for an existing dossier")
	}
	resolved, err := resolveDossierTargets(ctx, tx, dossierTargets(input))
	if err != nil {
		return result, err
	}
	bindings, err := bindDossier(input, resolved, development)
	if err != nil {
		return result, err
	}
	result = Dossier{Input: input, Number: latest + 1, Digest: dossierDigest(string(raw), bindings), State: "draft", Created: dossierTime(), Synthetic: development}
	if latest == 0 {
		if _, err := tx.ExecContext(ctx, `INSERT INTO dossiers VALUES(?,?,?)`, input.Slug, result.Created, development); err != nil {
			return result, err
		}
	}
	for i, section := range input.Sections {
		if _, err := tx.ExecContext(ctx, `INSERT INTO dossier_sections VALUES(?,?,?,?)`, input.Slug, result.Number, section.ID, i+1); err != nil {
			return result, err
		}
	}
	for _, topic := range input.Topics {
		if _, err := tx.ExecContext(ctx, `INSERT INTO dossier_topics VALUES(?,?,?)`, input.Slug, result.Number, topic); err != nil {
			return result, err
		}
	}
	for _, b := range bindings {
		var passage any
		var release any
		if b.Passage != 0 {
			passage, release = b.Passage, b.Release
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO dossier_evidence VALUES(?,?,?,?,?,?,?,?,?,?,?)`,
			input.Slug, result.Number, b.Section, b.Position, passage, nullable(b.Citation), nullable(b.Version), nullable(b.External), nullable(b.URL), nullable(b.Stamp), release); err != nil {
			return result, err
		}
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO dossier_revisions VALUES(?,?,?,?,?)`, input.Slug, result.Number, result.Digest, result.Created, string(raw)); err != nil {
		return result, err
	}
	return result, tx.Commit()
}

func bindDossier(input dossiers.Input, targets []dossierTarget, synthetic bool) ([]dossierBinding, error) {
	bindings := make([]dossierBinding, 0, len(targets))
	quotationBytes := 0
	for _, section := range input.Sections {
		for i, e := range section.Evidence {
			t := targets[len(bindings)]
			if !t.Available || t.Passage != 0 && t.Document.Synthetic != synthetic {
				return nil, fmt.Errorf("%w: %s evidence %d is unavailable or belongs to another library mode", ingest.ErrPermission, section.ID, i+1)
			}
			quote, err := dossiers.Quote(t.Document.Original, e.Excerpt)
			if err != nil {
				return nil, err
			}
			if e.ContextRange != nil {
				if _, err := dossiers.Quote(t.Document.Original, e.ContextRange); err != nil {
					return nil, err
				}
			}
			quotationBytes += len(quote)
			if quotationBytes > 512<<10 {
				return nil, errors.New("dossier passages exceed the 512 KiB quotation limit; select smaller contiguous excerpts")
			}
			b := dossierBinding{Section: section.ID, Position: i + 1, Passage: t.Passage, Citation: t.Document.CitationID,
				Version: t.Document.Version, External: t.Link.ID, URL: t.Link.URL, Release: t.Release}
			if b.External != "" {
				b.Stamp = t.Stamp
			}
			bindings = append(bindings, b)
		}
	}
	return bindings, nil
}

// Dossier reads one exact revision. Public readers can reach only authorized publications.
func (s *Store) Dossier(ctx context.Context, slug string, number int, public bool) (Dossier, error) {
	if !dossiers.Slug(slug) || number < 0 {
		return Dossier{}, sql.ErrNoRows
	}
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: !s.write})
	if err != nil {
		return Dossier{}, err
	}
	defer tx.Rollback()
	d, err := readDossier(ctx, tx, slug, number, public)
	if err != nil {
		return Dossier{}, err
	}
	if !public {
		d.Context, d.ContextLimited, err = dossierContext(ctx, tx, d)
		if err != nil {
			return Dossier{}, err
		}
	}
	return d, tx.Commit()
}

func readDossier(ctx context.Context, tx *sql.Tx, slug string, number int, public bool) (Dossier, error) {
	var d Dossier
	var raw, current, published string
	var currentNumber int
	err := tx.QueryRowContext(ctx, query("dossier-revision"), slug, number, public).Scan(&slug, &d.Number, &d.Digest, &d.Created, &raw, &d.Synthetic,
		&d.State, &current, &currentNumber, &published, &d.Reviewer, &d.ReviewedAt, &d.PublishedAt, &d.ReviewFindings)
	if err != nil {
		return d, err
	}
	if err := json.Unmarshal([]byte(raw), &d.Input); err != nil {
		return d, ErrIntegrity
	}
	bindings, err := readDossierBindings(ctx, tx, slug, d.Number)
	if err != nil {
		return d, err
	}
	if d.Input.Slug != slug || dossierDigest(raw, bindings) != d.Digest {
		return d, fmt.Errorf("%w: dossier digest", ErrIntegrity)
	}
	if d.State == "submit" {
		d.State = "awaiting-review"
	}
	if published == "publish" {
		switch {
		case current == "withdraw" || d.PublishedAt == "":
			d.State = "withdrawn"
		case currentNumber != d.Number:
			d.State = "superseded"
		default:
			d.State = "published"
		}
	}
	targets := dossierTargets(d.Input)
	resolved, err := resolveDossierTargets(ctx, tx, targets)
	if err != nil {
		return d, err
	}
	if len(bindings) != len(targets) {
		return d, ErrIntegrity
	}
	d.CanPrint = true
	var i int
	for _, section := range d.Input.Sections {
		var parts []DossierEvidence
		for pos, e := range section.Evidence {
			p, b := resolved[i], bindings[i]
			i++
			v := p.DossierEvidence
			v.Evidence = e
			if b.Section != section.ID || b.Position != pos+1 || b.Citation != e.Citation || b.Version != e.Version || b.External != e.External ||
				b.Passage != 0 && p.Passage != b.Passage {
				return d, ErrIntegrity
			}
			v.Active = b.Release == p.Release
			if b.External != "" {
				v.Available = p.Available && b.URL == p.Link.URL && b.Stamp == p.Stamp
				if v.Available {
					v.CanPrint = true
				} else {
					v.Link = ExternalResource{}
				}
			}
			if !v.Available {
				v.Status = "Cited evidence is currently unavailable."
				v.Document.Original = ""
			} else if !v.Active {
				v.Status = "The active edition changed. This quotation still identifies the exact cited version."
			}
			if v.Available && b.Passage != 0 {
				v.Quote, err = dossiers.Quote(v.Document.Original, e.Excerpt)
				if err != nil {
					return d, ErrIntegrity
				}
			}
			v.Bound = v.Available && v.Active
			d.ReviewRequired = d.ReviewRequired || !v.Bound
			d.CanPrint = d.CanPrint && v.Bound && v.CanPrint
			if public {
				v.Document.Original = ""
				if !v.Available {
					v.Reason, v.Context = "", ""
				}
			}
			parts = append(parts, v)
		}
		d.Sections = append(d.Sections, parts)
	}
	if d.ReviewRequired && d.State == "published" {
		d.State = "review-required"
	}
	if public {
		// Never serialize an input's internal evidence keys or unsupported claim notes on the web.
		for i := range d.Input.Sections {
			d.Input.Sections[i].Evidence = nil
		}
	}
	return d, nil
}

func readDossierBindings(ctx context.Context, tx *sql.Tx, slug string, number int) ([]dossierBinding, error) {
	rows, err := tx.QueryContext(ctx, query("dossier-bindings"), slug, number)
	if err != nil {
		return nil, err
	}
	out := make([]dossierBinding, 0)
	for rows.Next() {
		var b dossierBinding
		if err := rows.Scan(&b.Section, &b.Position, &b.Passage, &b.Citation, &b.Version, &b.External, &b.URL, &b.Stamp, &b.Release); err != nil {
			return nil, errors.Join(err, rows.Close())
		}
		out = append(out, b)
	}
	return out, errors.Join(rows.Err(), rows.Close())
}

// ValidateDossier requires evidence, attribution for claims, and any declared counterposition coverage.
func ValidateDossier(d Dossier) error {
	if d.ReviewRequired {
		return fmt.Errorf("%w: exact evidence or its edition context changed; prepare a new revision", ingest.ErrPermission)
	}
	if d.Input.Author == dossiers.TemplateAuthor {
		return errors.New("replace the template author with actual editorial attribution")
	}
	total, claim := 0, 0
	counter := false
	for _, section := range d.Input.Sections {
		total += len(section.Evidence)
		if section.Kind == "claim" {
			claim += len(section.Evidence)
		}
		if section.Kind == "counterpositions" && (len(section.Evidence) > 0 || strings.TrimSpace(section.Editorial) != "") {
			counter = true
		}
	}
	if total == 0 || d.Input.Kind == "attributed-claim" && claim == 0 || d.Input.Contested && !counter {
		return errors.New("review requires evidence, a source in the attributed claim section and a counterpositions section for contested questions")
	}
	return nil
}

// DossierChange appends an exact-revision editorial or publication decision.
func (s *Store) DossierChange(ctx context.Context, slug string, number int, digest, action, actor, findings string) error {
	if !s.write || !dossiers.Slug(slug) || number < 1 {
		return ingest.ErrPermission
	}
	if action != "submit" && (!dossiers.Text(actor, 200, false) || (action != "publish" && !dossiers.Text(findings, 6000, false))) {
		return errors.New("a named operator and the required findings or reason must be recorded")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	d, err := readDossier(ctx, tx, slug, number, action == "withdraw")
	if err != nil {
		return err
	}
	if d.Digest != digest {
		return fmt.Errorf("%w: the exact revision shown to the operator changed", ErrIntegrity)
	}
	var state string
	var review, latest int
	var published bool
	if err := tx.QueryRowContext(ctx, query("dossier-review-state"), slug, number).Scan(&state, &review, &published, &latest); err != nil {
		return err
	}
	switch action {
	case "submit", "reviewed", "changes-requested", "publish":
		if latest != number || published {
			return errors.New("only the latest unpublished revision can proceed")
		}
		if action != "changes-requested" {
			if err := ValidateDossier(d); err != nil {
				return err
			}
		}
	case "withdraw":
		var current int
		if err := tx.QueryRowContext(ctx, `SELECT revision FROM dossier_current WHERE slug=?`, slug).Scan(&current); err != nil {
			return err
		}
		if current != number {
			return errors.New("only the current publication can be withdrawn")
		}
	default:
		return errors.New("unknown dossier action")
	}
	switch action {
	case "submit", "reviewed", "changes-requested":
		if action == "submit" && state != "draft" || action != "submit" && state != "submit" {
			return errors.New("dossier is not in the required review state")
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO dossier_reviews(slug,revision,digest,action,reviewer,findings,recorded_at) VALUES(?,?,?,?,?,?,?)`,
			slug, number, digest, action, actor, findings, dossierTime()); err != nil {
			return err
		}
	case "publish", "withdraw":
		var reviewID any
		if action == "publish" {
			if state != "reviewed" {
				return errors.New("qualified review of the exact revision is required")
			}
			reviewID = review
		}
		var id int64
		if err := tx.QueryRowContext(ctx, `INSERT INTO dossier_publications(slug,revision,digest,action,review,operator,reason,recorded_at)
			VALUES(?,?,?,?,?,?,?,?) RETURNING id`, slug, number, digest, action, reviewID, actor, findings, dossierTime()).Scan(&id); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM dossier_fts WHERE rowid IN(SELECT id FROM dossier_publications WHERE slug=?)`, slug); err != nil {
			return err
		}
		if action == "publish" {
			if err := putDossierProjection(ctx, tx, id, d.Input); err != nil {
				return err
			}
		}
		if _, err := tx.ExecContext(ctx, query("generation-advance")); err != nil {
			return err
		}
	}
	return tx.Commit()
}
