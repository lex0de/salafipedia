// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/app/operations_actions.go

package app

import (
	"context"
	"fmt"
	"io"

	"github.com/lex0de/salafipedia/internal/catalog"
	"github.com/lex0de/salafipedia/internal/config"
	"github.com/lex0de/salafipedia/internal/ingest"
	"github.com/lex0de/salafipedia/internal/store"
)

func printMaintenance(out io.Writer, m store.MaintenanceStatus) {
	fmt.Fprintf(out, "Salafipedia %s · schema %03d · %d pending migrations · SQLite %s\n", Version, m.Schema, m.PendingMigrations, m.SQLite)
	fmt.Fprintf(out, "Current SQLite quick check: %s · database %d bytes · WAL %d bytes · artifacts %d bytes\n", m.Integrity, m.DatabaseBytes, m.WALBytes, m.ArtifactBytes)
	fmt.Fprintf(out, "%d pages × %d bytes · %d free pages · plan for %d free bytes before vacuum\n", m.PageCount, m.PageSize, m.Freelist, m.VacuumSuggestedFreeBytes)
	fmt.Fprintf(out, "Ledger applied %d / current %d · %s · %d storage restrictions requiring disposition\n", m.Ledger.Sequence, m.LedgerCurrent, terminalText(m.Recovery), m.PendingRetention)
	fmt.Fprintf(out, "Registered backups: %d · %d payload bytes · last verified at creation %s\n", m.BackupCount, m.BackupBytes, m.LastVerifiedBackup)
	if m.Index != nil {
		printIndex(out, *m.Index)
	}
}

func printIndex(out io.Writer, v store.IndexStatus) {
	fmt.Fprintf(out, "Search: %d eligible → %d projected · %d missing · %d ineligible · %d dossier projections\n",
		v.Eligible, v.Projected, v.Missing, v.Ineligible, v.DossierProjected)
	fmt.Fprintf(out, "FTS bytes: %d original · %d normalized · %d dossier · normalizer %s · generation %d\n",
		v.OriginalBytes, v.NormalizedBytes, v.DossierBytes, v.Normalizer, v.Generation)
}

func operateIndex(ctx context.Context, o options, cfg config.Config, t terminal, s *store.Store) (int, error) {
	var v store.IndexStatus
	var err error
	switch o.command {
	case "index status":
		v, err = s.IndexStatus(ctx)
	case "index rebuild":
		if err := s.RebuildIndex(ctx); err != nil {
			return 0, err
		}
		fallthrough
	case "index verify":
		v, err = s.VerifyIndex(ctx)
	}
	if err != nil {
		return 0, err
	}
	if cfg.JSON {
		return output(t.out, v), nil
	}
	printIndex(t.out, v)
	return 0, nil
}

func operateReleases(ctx context.Context, o options, cfg config.Config, t terminal, s *store.Store) (int, error) {
	releases, err := s.Releases(ctx, o.edition, o.release)
	if err != nil {
		return 0, err
	}
	if len(releases) == 0 && o.release != "" {
		return 0, fmt.Errorf("no matching release for the specified edition")
	}
	if !cfg.JSON {
		for _, release := range releases {
			fmt.Fprintf(t.out, "%s · %s · version %s · %s · %d records · active %t\n",
				release.Edition, release.Release, terminalText(release.Version), release.State, release.Records, release.Active)
		}
	}
	if o.command != "releases rollback" {
		if cfg.JSON {
			return output(t.out, releases), nil
		}
		return 0, nil
	}
	fmtCheck(t, cfg, "Activate this previously reviewed release only if its artifact, approval, rights and provider version remain valid.")
	if err := operationalAuthorize(t, cfg, &o, o.release, true); err != nil {
		return 0, err
	}
	return opResult(t.out, cfg, o.command, s.RollbackRelease(ctx, o.edition, o.release, o.actor, o.reason))
}

func operateWithdrawal(ctx context.Context, o options, cfg config.Config, r *catalog.Registry, t terminal, s *store.Store) (int, error) {
	w := store.Withdrawal{Source: o.source, Edition: o.edition, Release: o.release}
	impact, err := s.WithdrawalImpact(ctx, r, w)
	if err != nil {
		return 0, err
	}
	if !cfg.JSON {
		printImpact(t.out, impact)
	}
	if o.command == "sources withdrawal-status" || o.command == "sources purge" && o.dryRun {
		if !cfg.JSON && o.command == "sources purge" {
			fmt.Fprintln(t.out, "Purge inventory only. Physical removal requires an independently verified reconstruction procedure.")
		}
		if cfg.JSON {
			return output(t.out, impact), nil
		}
		return 0, nil
	}
	confirm := o.source
	if o.edition != "" {
		confirm = o.edition
	}
	if o.release != "" {
		confirm = o.release
	}
	if o.command == "sources purge" {
		if o.typed != confirm {
			return 0, fmt.Errorf("%w: use --dry-run to inspect or --confirm %s to check removal availability", ingest.ErrPermission, confirm)
		}
		return 0, fmt.Errorf("%w: physical purge is unavailable; retained bytes, immutable evidence and backup copies require a verified reconstruction and storage decision", ingest.ErrPermission)
	}
	if o.scopeKind == "" && !cfg.JSON {
		o.scopeKind, err = t.ask("Kind (suspension, rights-withdrawal, edition-replacement, source-correction, permanent-prohibition): ")
		if err != nil {
			return 0, err
		}
	}
	if o.retention == "" && !cfg.JSON {
		o.retention, err = t.ask("Is private retention affirmatively allowed? Enter allow, deny or unknown: ")
		if err != nil {
			return 0, err
		}
	}
	if o.retention != "allow" && o.retention != "deny" && o.retention != "unknown" {
		return 0, fmt.Errorf("supply an explicit --retention allow, deny or unknown")
	}
	if err := operationalAuthorize(t, cfg, &o, confirm, true); err != nil {
		return 0, err
	}
	w.Kind, w.Retention, w.Actor, w.Reason = o.scopeKind, o.retention, o.actor, o.reason
	w, err = s.Withdraw(ctx, w)
	if err != nil {
		return 0, err
	}
	if cfg.JSON {
		return output(t.out, w), nil
	}
	fmt.Fprintf(t.out, "Withdrawal applied at ledger revision %d. Record head %s independently. Review affected backups with backup list.\n", w.Sequence, w.Hash)
	return 0, nil
}

func printImpact(out io.Writer, v store.WithdrawalImpact) {
	fmt.Fprintf(out, "Scope: %s %s %s\nPublished records: %d · historical versions: %d · original passages: %d · projections: %d\n",
		v.Scope.Source, v.Scope.Edition, v.Scope.Release, v.Published, v.Versions, v.Passages, v.Projections)
	fmt.Fprintf(out, "Import runs: %d · pending runs: %d · staged rows: %d · import reviews: %d · citations: %d · external links: %d\n", v.ImportRuns, v.PendingRuns, v.StagedRows, v.ImportReviews, v.Citations, v.ExternalLinks)
	for _, r := range v.Releases {
		fmt.Fprintf(out, "  %s / %s · %d records (%s)\n", r.Edition, r.Release, r.Records, r.State)
	}
	for _, d := range v.DependentDossiers {
		fmt.Fprintf(out, "  Dependent dossier: %s\n", d)
	}
	for _, hash := range v.Artifacts {
		fmt.Fprintf(out, "  Artifact identity: %s\n", hash)
	}
	for _, hash := range v.SharedArtifacts {
		fmt.Fprintf(out, "  Shared artifact, inspect all owners: %s\n", hash)
	}
	for _, b := range v.Backups {
		fmt.Fprintf(out, "  Backup: %s · %s\n", terminalText(b.Location), b.Eligibility)
	}
	for _, path := range v.Temporary {
		fmt.Fprintf(out, "  Staging path to inspect: %s\n", terminalText(path))
	}
	for _, entry := range v.History {
		fmt.Fprintf(out, "  Withdrawal %d · %s · %s · storage %s\n", entry.Sequence, entry.Effective, entry.Kind, entry.Retention)
	}
	fmt.Fprintln(out, "Source approvals and provenance remain in the private evidence record. Existing copies outside the inventory require separate operator inspection.")
}
