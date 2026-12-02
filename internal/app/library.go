// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/app/library.go

package app

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/lex0de/salafipedia/internal/catalog"
	"github.com/lex0de/salafipedia/internal/config"
	"github.com/lex0de/salafipedia/internal/store"
)

func transferReview(ctx context.Context, t terminal, dest *store.Store, o options, cfg config.Config, r *catalog.Registry) (int, error) {
	op, cancel := context.WithTimeout(ctx, cfg.Timeout)
	defer cancel()
	archive, err := store.OpenStoppedArchive(op, o.from)
	if err != nil {
		return 0, err
	}
	defer archive.Close()
	id := o.run
	if id == "" {
		list, err := archive.ReviewQueue(op, o.source, "approved", "published")
		if err != nil {
			return 0, err
		}
		pick, err := selectItem(list, o.source)
		if err != nil {
			return 0, err
		}
		id = pick.ID
	}
	old, err := archive.ImportRun(op, id)
	if err != nil {
		return 0, err
	}
	source, err := sourceByID(r, old.SourceID)
	if err != nil {
		return 0, err
	}
	p, err := dest.PrepareReviewTransfer(op, archive, id, source, r.Hash)
	if err != nil {
		return 0, err
	}
	cancel()
	if p.Destination.State != "awaiting-review" {
		if cfg.JSON {
			return output(t.out, map[string]string{"state": p.Destination.State, "run": p.Destination.ID}), nil
		}
		fmt.Fprintf(t.out, "Destination already %s; prior evidence left intact.\n", p.Destination.State)
		return 0, nil
	}
	if !cfg.JSON {
		fmt.Fprintf(t.out, "Archive: %s\nPrior reviewer: %s · %s\nOriginal report SHA-256: %s\n", terminalText(o.from), terminalText(p.Reviewer), terminalText(p.ReviewedAt), p.Original.ReportSHA256)
		fmt.Fprintln(t.out, "Artifact, applicable source specification, parser, edition and parsed originals match. Review the destination changes below.")
		if err := showReview(t.out, cfg.DataDir, p.Destination, source); err != nil {
			return 0, err
		}
	}
	if o.reviewer == "" {
		if cfg.JSON {
			return 0, fmt.Errorf("JSON transfer requires --reviewer and --authorize-publication; destination remains staged")
		}
		o.reviewer, err = t.ask("Name of the operator authorizing reuse of the prior review: ")
		if err != nil {
			return 0, err
		}
		if strings.TrimSpace(o.reviewer) == "" {
			return 0, fmt.Errorf("operator name is required")
		}
		if err := t.confirm("Reuse the verified review and authorize this exact destination report for publication?", "reuse"); err != nil {
			return 0, err
		}
		o.authorize = true
	}
	op, cancel = context.WithTimeout(ctx, cfg.Timeout)
	defer cancel()
	if err := dest.AcceptReviewTransfer(op, archive, p, o.reviewer, o.authorize, source, r.Hash); err != nil {
		return 0, err
	}
	if cfg.JSON {
		return output(t.out, map[string]string{"state": "approved", "run": p.Destination.ID, "report_sha256": p.Destination.ReportSHA256}), nil
	}
	fmt.Fprintln(t.out, "Prior review linked to the exact destination report. Use review publish to activate this edition.")
	return 0, nil
}

func importRetained(ctx context.Context, s *store.Store, o options, cfg config.Config, r *catalog.Registry, out io.Writer) (int, error) {
	source, err := sourceByID(r, o.source)
	if err != nil {
		return 0, err
	}
	from, err := store.OpenStoppedArchive(ctx, o.from)
	if err != nil {
		return 0, err
	}
	defer from.Close()
	run, err := s.ImportRetained(ctx, from, source, r.Hash)
	if err != nil {
		return 0, err
	}
	if cfg.JSON {
		return output(out, map[string]string{"source": run.SourceID, "state": run.State, "run": run.ID}), nil
	}
	fmt.Fprintf(out, "%s · %s. The exact artifact is available in this library. Use review show --source %s.\n", terminalText(source.Title), run.State, run.SourceID)
	return 0, nil
}
