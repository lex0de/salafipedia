// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/store/status.go

package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/lex0de/shiapedia/internal/catalog"
)

// EditionStatus distinguishes committed records from currently readable records.
type EditionStatus struct {
	Source, Edition, Title, Kind, Version, Release string
	Published, Readable                            int
}

// ProviderStatus describes a required recorded check and automatic expiry.
type ProviderStatus struct {
	Source, Pinned, Recorded, CheckedAt, ValidUntil, State string
}

// LibraryStatus contains local administrative counts and actionable queue metadata.
type LibraryStatus struct {
	DataDir, RegistryHash                       string
	Development, RegistryMatches                bool
	Schema, RegistryRevision, InstalledRevision int
	Counts                                      map[string]int
	Editions                                    []EditionStatus
	Checks                                      []ProviderStatus
	Runs                                        []ReviewItem
	Restricted                                  []catalog.Source
}

// Status inspects local state without a migration or provider request.
func (s *Store) Status(ctx context.Context, r *catalog.Registry) (LibraryStatus, error) {
	out := LibraryStatus{DataDir: s.dir, RegistryRevision: r.Revision, Counts: map[string]int{}}
	var err error
	out.Schema, err = s.history(ctx)
	if err != nil {
		return out, err
	}
	out.Development, _, out.RegistryHash, err = s.State(ctx)
	if err != nil {
		return out, err
	}
	snapshot, err := s.checkedSnapshot(ctx, out.RegistryHash)
	if err != nil {
		return out, err
	}
	out.InstalledRevision = snapshot.Revision
	out.RegistryMatches = out.RegistryHash == r.Hash
	for _, src := range r.Sources {
		if len(src.Blockers) > 0 || !src.Rights.Permissions.Allows("fetch", "store", "index", "display") {
			out.Restricted = append(out.Restricted, src)
		}
		if src.EditoriallyEligible() && out.Schema >= 2 && src.Quran != nil && src.Quran.RequiresCurrent {
			check, err := s.providerStatus(ctx, src)
			if err != nil {
				return out, err
			}
			out.Checks = append(out.Checks, check)
		}
	}
	for _, kind := range []string{"quran", "hadith", "dua", "book", "article", "fatwa"} {
		out.Counts[kind] = 0
	}
	rows, err := s.db.QueryContext(ctx, `WITH readable AS (SELECT edition_id,count(*) AS n FROM readable_versions GROUP BY edition_id)
	SELECT s.id,e.id,e.title,w.kind,rev.upstream_version,er.id,
	(SELECT count(*) FROM document_versions v WHERE v.release_id=er.id),coalesce(readable.n,0)
	FROM editions e JOIN sources s ON s.id=e.source_id JOIN works w ON w.id=e.work_id
	JOIN edition_releases er ON er.id=e.active_release_id JOIN source_revisions rev ON rev.id=er.revision_id
	LEFT JOIN readable ON readable.edition_id=e.id WHERE er.state='published' ORDER BY w.kind,e.title`)
	if err != nil {
		return out, err
	}
	for rows.Next() {
		var e EditionStatus
		if err := rows.Scan(&e.Source, &e.Edition, &e.Title, &e.Kind, &e.Version, &e.Release, &e.Published, &e.Readable); err != nil {
			return out, errors.Join(err, rows.Close())
		}
		out.Editions = append(out.Editions, e)
		out.Counts[e.Kind] += e.Readable
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return out, err
	}
	if out.Schema >= 2 {
		var artifacts int
		if err := s.db.QueryRowContext(ctx, `SELECT count(DISTINCT artifact_hash) FROM import_runs`).Scan(&artifacts); err != nil {
			return out, err
		}
		out.Counts["artifacts"] = artifacts
		for _, state := range []string{"awaiting-review", "approved", "validation-failed"} {
			var n int
			if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM import_runs WHERE state=?`, state).Scan(&n); err != nil {
				return out, err
			}
			out.Counts[state] = n
		}
		out.Runs, err = s.ReviewQueue(ctx, "", "awaiting-review", "approved", "validation-failed")
		if err != nil {
			return out, err
		}
	}
	if out.Schema >= 5 {
		var all, approved int
		if err := s.db.QueryRowContext(ctx, `SELECT count(*),coalesce(sum(status='approved'),0) FROM scholars WHERE json_extract(metadata,'$.Tradition')='imami'`).Scan(&all, &approved); err != nil {
			return out, err
		}
		out.Counts["scholars"], out.Counts["approved-scholars"] = all, approved
	}
	if out.Schema >= 6 {
		var n int
		if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM external_resources x JOIN active_sources s ON s.id=x.source_id WHERE s.status IN('approved','conditional','link-only') AND s.synthetic=0`).Scan(&n); err != nil {
			return out, err
		}
		out.Counts["external-links"] = n
	}
	return out, nil
}

func (s *Store) providerStatus(ctx context.Context, src catalog.Source) (ProviderStatus, error) {
	p := ProviderStatus{Source: src.ID, Pinned: src.Quran.Version, State: "check required"}
	var err error
	p.Recorded, p.CheckedAt, p.ValidUntil, err = s.SourceCheck(ctx, src.ID)
	if errors.Is(err, sql.ErrNoRows) {
		return p, nil
	}
	if err != nil {
		return p, err
	}
	pending, err := s.restoreProviderPending(ctx, src.ID)
	if err != nil {
		return p, err
	}
	if pending {
		p.State = "operator refresh required after restore"
		return p, nil
	}
	until, err := time.Parse(time.RFC3339, p.ValidUntil)
	if err != nil {
		return p, fmt.Errorf("%w: invalid expiry for %s", ErrIntegrity, src.ID)
	}
	switch {
	case p.Recorded != p.Pinned:
		p.State = "provider version differs"
	case !until.After(time.Now()):
		p.State = "expired"
	case until.Before(time.Now().Add(4 * time.Hour)):
		p.State = "expires soon"
	default:
		p.State = "current"
	}
	return p, nil
}
