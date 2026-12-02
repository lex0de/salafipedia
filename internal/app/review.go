// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/app/review.go

package app

import (
	"bufio"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strconv"
	"strings"
	"unicode"

	"github.com/lex0de/salafipedia/internal/catalog"
	"github.com/lex0de/salafipedia/internal/config"
	"github.com/lex0de/salafipedia/internal/ingest"
	"github.com/lex0de/salafipedia/internal/store"
)

type terminal struct {
	ctx context.Context
	in  *bufio.Scanner
	out io.Writer
}

var errReviewCancelled = errors.New("review cancelled; no approval or publication recorded")

func (t terminal) ask(prompt string) (string, error) {
	if _, err := fmt.Fprint(t.out, prompt); err != nil {
		return "", err
	}
	type line struct {
		value string
		err   error
	}
	reply := make(chan line, 1)
	go func() {
		if t.in.Scan() {
			reply <- line{value: strings.TrimSpace(t.in.Text())}
			return
		}
		if err := t.in.Err(); err != nil {
			reply <- line{err: err}
			return
		}
		reply <- line{err: errReviewCancelled}
	}()
	select {
	case <-t.ctx.Done():
		return "", t.ctx.Err()
	case r := <-reply:
		return r.value, r.err
	}
}

func (t terminal) confirm(prompt, expected string) error {
	answer, err := t.ask(prompt + " Type " + expected + " to confirm: ")
	if err != nil {
		return err
	}
	if answer != expected {
		return errReviewCancelled
	}
	return nil
}

func terminalText(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r == '\n' {
			b.WriteRune(r)
			continue
		}
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			fmt.Fprintf(&b, "[U+%04X]", r)
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

func printQueue(w io.Writer, items []store.ReviewItem) {
	if len(items) == 0 {
		fmt.Fprintln(w, "No matching import runs.")
		return
	}
	for i, v := range items {
		fmt.Fprintf(w, "%d. %s %s · %s · %d records\n   %s · %s\n", i+1, terminalText(v.Title), terminalText(v.Version), v.State, v.Records, v.Source, v.ID)
		if v.Surahs != 0 {
			fmt.Fprintf(w, "   %d surahs, %d original openings, %d note fields\n", v.Surahs, v.Openings, v.Notes)
		}
		if v.ProviderRequirement != "" {
			fmt.Fprintf(w, "   %s. Run sources refresh --source %s --online.\n", v.ProviderRequirement, v.Source)
		}

	}
}

func selectItem(items []store.ReviewItem, value string) (store.ReviewItem, error) {
	if position, err := strconv.Atoi(value); err == nil && position >= 1 && position <= len(items) {
		return items[position-1], nil
	}
	var found store.ReviewItem
	for _, item := range items {
		if item.ID == value {
			return item, nil
		}
		if item.Source == value {
			if found.ID != "" {
				return store.ReviewItem{}, fmt.Errorf("more than one run matches %s; select its queue number or exact run ID", value)
			}
			found = item
		}
	}
	if found.ID == "" {
		return found, fmt.Errorf("no matching import; use review list to check its state")
	}
	return found, nil
}

func runSource(r *catalog.Registry, run store.ImportRun) (catalog.Source, error) {
	if run.Synthetic {
		return run.Specification, nil
	}
	return sourceByID(r, run.SourceID)
}

func reviewCommand(ctx context.Context, t terminal, s *store.Store, r *catalog.Registry, cfg config.Config, o options) (int, error) {
	op, cancel := context.WithTimeout(ctx, cfg.Timeout)
	defer cancel()
	states := []string(nil)
	if o.command == "review approve" || o.command == "review approve-fidelity" {
		states = []string{"awaiting-review"}
	}
	if o.command == "review publish" {
		states = []string{"approved"}
	}
	if o.command == "review" {
		states = []string{"approved", "awaiting-review", "published"}
	}
	items, err := s.ReviewQueue(op, o.source, states...)
	if err != nil {
		return 0, err
	}
	if o.command == "review list" {
		if cfg.JSON {
			return output(t.out, items), nil
		}
		printQueue(t.out, items)
		return 0, nil
	}
	var id string
	if o.run != "" {
		id = o.run
	} else if o.source != "" {
		item, err := selectItem(items, o.source)
		if err != nil {
			return 0, err
		}
		id = item.ID
	} else {
		if cfg.JSON {
			return 0, fmt.Errorf("select an import with --source or --run for JSON output")
		}
		if o.command == "review" {
			fmt.Fprintln(t.out, "Salafipedia content review")
		}
		printQueue(t.out, items)
		if len(items) == 0 {
			return 0, nil
		}
		value, err := t.ask("Select a number, source ID or run ID, or type exit: ")
		if err != nil {
			return 0, err
		}
		if value == "exit" {
			fmt.Fprintln(t.out, "Review closed.")
			return 0, nil
		}
		item, err := selectItem(items, value)
		if err != nil {
			return 0, err
		}
		id = item.ID
	}
	cancel()
	runCtx, done := context.WithTimeout(ctx, cfg.Timeout)
	run, err := s.ImportRun(runCtx, id)
	done()
	if err != nil {
		return 0, err
	}
	source, err := runSource(r, run)
	if err != nil {
		return 0, err
	}
	if o.command == "review" {
		if err := showReview(t.out, cfg.DataDir, run, source); err != nil {
			return 0, err
		}
		prompt := "Choose inspect, approve, publish or exit: "
		if store.FidelityBasis(run, source) != "" && run.State == "awaiting-review" {
			prompt = "Choose inspect, approve-fidelity, approve, publish or exit: "
		}
		action, err := t.ask(prompt)
		if err != nil {
			return 0, err
		}
		if action == "exit" {
			fmt.Fprintln(t.out, "Review closed.")
			return 0, nil
		}
		o.command = "review " + action
	}
	switch o.command {
	case "review show":
		if cfg.JSON {
			run.FrontMatter = ""
			return output(t.out, run), nil
		}
		return 0, showReview(t.out, cfg.DataDir, run, source)
	case "review inspect":
		return inspectReview(ctx, t, s, r, cfg, o, run, source)
	case "review approve", "review approve-fidelity":
		return approveReview(ctx, t, s, r, cfg, o, run, source)
	case "review publish":
		return publishReview(ctx, t, s, r, cfg, o, run, source)
	default:
		return 0, fmt.Errorf("choose inspect, approve, approve-fidelity, publish or exit")
	}
}

func showReview(w io.Writer, dir string, run store.ImportRun, s catalog.Source) error {
	fmt.Fprintf(w, "\n%s · %s · %s\n%s (%s)\n", terminalText(s.Title), run.EditionID, terminalText(run.Version), run.State, run.ID)
	fmt.Fprintf(w, "Artifact: %s\nArtifact SHA-256: %s\nReport SHA-256: %s\nParser: %s\n", filepath.Join(dir, "artifacts/sha256", run.ArtifactSHA256), run.ArtifactSHA256, run.ReportSHA256, run.ParserVersion)
	fmt.Fprintln(w, "Source:", terminalText(s.URL))
	for _, v := range s.Authors {
		fmt.Fprintln(w, "Author:", terminalText(v))
	}
	for _, v := range s.Translators {
		fmt.Fprintln(w, "Translator:", terminalText(v))
	}
	if s.Rights.License != nil {
		fmt.Fprintln(w, "Licence:", terminalText(*s.Rights.License))
	}
	if s.Rights.Attribution != nil {
		fmt.Fprintln(w, "Attribution:", terminalText(*s.Rights.Attribution))
	}
	for _, v := range s.Rights.Conditions {
		fmt.Fprintln(w, "Condition:", terminalText(v))
	}
	printRights(w, s)
	if ingest.Hash([]byte(run.Report)) != run.ReportSHA256 {
		return ingest.ErrIntegrity
	}
	var report ingest.Report
	if err := json.Unmarshal([]byte(run.Report), &report); err != nil {
		return err
	}
	fmt.Fprintf(w, "Structure valid: %t · records %d · surahs %d · original openings %d · original notes %d\n", report.Valid, report.Records, report.Surahs, report.Headers, report.NoteBlocks)
	fmt.Fprintf(w, "Changes: %d added, %d removed, %d text, %d notes, %d openings, metadata changed=%t\n", report.Diff.Added, report.Diff.Removed, report.Diff.ChangedText, report.Diff.ChangedNotes, report.Diff.ChangedHeaders, report.Diff.MetadataChanged)
	if len(report.Counts) > 0 {
		fmt.Fprintln(w, "Verse inventory in surah order:", report.Counts)
	}
	for _, v := range report.Warnings {
		fmt.Fprintln(w, "Review:", terminalText(v))
	}
	if report.Error != "" {
		fmt.Fprintln(w, "Validation failure:", terminalText(report.Error))
	}
	if s.Quran != nil {
		fmt.Fprintln(w, "Edition conventions:", terminalText(s.Quran.Conventions))
		fmt.Fprintln(w, "Edition notice:", terminalText(s.Quran.Notice))
	} else if edition := s.LocalEdition(); edition != nil {
		fmt.Fprintln(w, "Edition conventions:", terminalText(edition.Conventions))
		if s.Rights.Attribution == nil || *s.Rights.Attribution != edition.Notice {
			fmt.Fprintln(w, "Edition notice:", terminalText(edition.Notice))
		}
	}
	if basis := store.FidelityBasis(run, s); basis != "" {
		fmt.Fprintf(w, "Digital fidelity basis: %s\n", terminalText(basis))
	}

	return nil
}

func inspectReview(ctx context.Context, t terminal, s *store.Store, r *catalog.Registry, cfg config.Config, o options, run store.ImportRun, source catalog.Source) (int, error) {
	initial, cancel := context.WithTimeout(ctx, cfg.Timeout)
	err := s.RevalidateImport(initial, run.ID, source, r.Hash)
	cancel()
	if err != nil {
		return 0, err
	}
	position := o.position
	key := o.record
	for {
		op, cancel := context.WithTimeout(ctx, cfg.Timeout)
		v, err := s.PreviewImport(op, run.ID, key, position, source, r.Hash)
		cancel()
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return 0, fmt.Errorf("no record or section at this selection")
			}
			return 0, err
		}
		if cfg.JSON {
			return output(t.out, v), nil
		}
		fmt.Fprintf(t.out, "\nRecord %s", terminalText(v.Locator))
		if v.Section != "" {
			fmt.Fprintf(t.out, " · section %s", terminalText(v.Section))
		}
		fmt.Fprintln(t.out)
		for _, p := range v.Parts {
			fmt.Fprintf(t.out, "[%s · %s]\n%s\n", terminalText(p.Role), terminalText(p.Language), terminalText(p.Text))
		}
		if len(v.Parts) == 0 {
			fmt.Fprintln(t.out, "No components permitted for preview.")
		}
		if o.record != "" || o.position > 1 {
			return 0, nil
		}
		value, err := t.ask("Enter next, previous, a record/section ID, or exit: ")
		if err != nil {
			return 0, err
		}
		switch value {
		case "exit":
			fmt.Fprintln(t.out, "Preview closed.")
			return 0, nil
		case "next":
			position = v.Position + 1
			key = ""
		case "previous":
			position = max(1, v.Position-1)
			key = ""
		default:
			key = value
		}
	}
}

func approveReview(ctx context.Context, t terminal, s *store.Store, r *catalog.Registry, cfg config.Config, o options, run store.ImportRun, source catalog.Source) (int, error) {
	if run.State != "awaiting-review" {
		return 0, fmt.Errorf("this run is %s; only awaiting-review runs can be approved", run.State)
	}
	op, cancel := context.WithTimeout(ctx, cfg.Timeout)
	err := s.RevalidateImport(op, run.ID, source, r.Hash)
	cancel()
	if err != nil {
		return 0, err
	}
	if !cfg.JSON {
		if err := showReview(t.out, cfg.DataDir, run, source); err != nil {
			return 0, err
		}
	}
	fidelity := o.command == "review approve-fidelity"
	if fidelity {
		basis := store.FidelityBasis(run, source)
		if basis == "" {
			return 0, fmt.Errorf("this exact provider artifact needs qualified editorial review")
		}
		if cfg.JSON || o.reviewer != "" {
			return 0, fmt.Errorf("fidelity approval requires interactive inspection and explicit acknowledgement")
		}
		fmt.Fprintln(t.out, "Digital fidelity evidence:", basis)
		fmt.Fprintln(t.out, "Confirm that you inspected the exact findings and acknowledge the warnings and source conditions.")
	}
	if o.reviewer == "" {
		if cfg.JSON {
			return 0, fmt.Errorf("JSON approval requires reviewer and both explicit review flags")
		}
		if !fidelity {
			fmt.Fprintln(t.out, "Use qualified editorial review for unresolved attribution, transformations, OCR, uncertain correspondence and substantive discrepancies. Attest only to checks actually performed.")
		}
		o.reviewer, err = t.ask("Actual reviewer's name: ")
		if err != nil {
			return 0, err
		}
		if o.reviewer == "" {
			return 0, fmt.Errorf("reviewer name is required")
		}
		prompt, token := "Have you completed the qualified editorial review?", "reviewed"
		if fidelity {
			prompt, token = "Have you inspected the findings and acknowledged the warnings?", "acknowledge"
		}
		if err = t.confirm(prompt, token); err != nil {
			return 0, err
		}
		if err = t.confirm("Do you authorize this edition for publication?", "authorize"); err != nil {
			return 0, err
		}
		o.attest, o.authorize = true, true
	}
	op, cancel = context.WithTimeout(ctx, cfg.Timeout)
	defer cancel()
	if fidelity {
		err = s.ApproveFidelity(op, run.ID, run.ReportSHA256, o.reviewer, o.attest, o.authorize, source, r.Hash)
	} else {
		err = s.ApproveImport(op, run.ID, run.ReportSHA256, o.reviewer, o.attest, o.authorize, source, r.Hash)
	}
	if err != nil {
		return 0, err
	}
	if cfg.JSON {
		return output(t.out, map[string]string{"state": "approved", "run": run.ID, "report_sha256": run.ReportSHA256}), nil
	}
	fmt.Fprintln(t.out, "Approval recorded. Use review publish when ready to activate this edition.")
	return 0, nil
}

func publishReview(ctx context.Context, t terminal, s *store.Store, r *catalog.Registry, cfg config.Config, o options, run store.ImportRun, source catalog.Source) (int, error) {
	op, cancel := context.WithTimeout(ctx, cfg.Timeout)
	err := s.PublicationReady(op, run, source, r.Hash)
	if err != nil {
		cancel()
		return 0, err
	}
	previous, impact, err := s.ActivationImpact(op, run, source)
	cancel()
	if err != nil {
		return 0, err
	}
	if !cfg.JSON {
		if err := showReview(t.out, cfg.DataDir, run, source); err != nil {
			return 0, err
		}
		if previous == "" {
			fmt.Fprintln(t.out, "This becomes the first active release of this edition.")
		} else {
			fmt.Fprintln(t.out, "Current active release:", previous)
		}
		fmt.Fprintf(t.out, "Activation comparison: %d added, %d removed, %d text changes, %d note changes, %d opening changes, metadata changed=%t\n",
			impact.Added, impact.Removed, impact.ChangedText, impact.ChangedNotes, impact.ChangedHeaders, impact.MetadataChanged)
		fmt.Fprintln(t.out, "Publishing activates this exact revision and rebuilds the search index.")
	}
	if !o.authorize {
		if cfg.JSON {
			return 0, fmt.Errorf("JSON publication requires --authorize-publication")
		}
		if err := t.confirm("Activate this edition?", "publish"); err != nil {
			return 0, err
		}
	}
	op, cancel = context.WithTimeout(ctx, cfg.Timeout)
	defer cancel()
	fresh, err := s.ImportRun(op, run.ID)
	if err != nil {
		return 0, err
	}
	if fresh.ReportSHA256 != run.ReportSHA256 || fresh.State != "approved" {
		return 0, fmt.Errorf("%w: report or status changed", ingest.ErrIntegrity)
	}
	if err := s.PromoteImport(op, run.ID, source, r.Hash); err != nil {
		return 0, err
	}
	run, err = s.ImportRun(op, run.ID)
	if err != nil {
		return 0, fmt.Errorf("publication committed; reload status: %w", err)
	}
	report := ingest.Report{}
	if err := json.Unmarshal([]byte(run.Report), &report); err != nil {
		return 0, err
	}
	verifyErr := s.Verify(op)
	location := map[string]string{"quran": "/quran", "hadith": "/hadith", "dua": "/duas", "book": "/books", "fatwa": "/fatawa", "article": "/articles"}[source.Kind]
	if source.Quran != nil {
		location = "/quran"
	}
	status := "passed"
	if verifyErr != nil {
		status = verifyErr.Error()
	}
	if cfg.JSON {
		output(t.out, map[string]any{"state": run.State, "edition": run.EditionID, "release": run.ReleaseID, "records": report.Records, "reader": cfg.BaseURL + location, "conditions": source.Rights.Conditions, "verification": status})
	} else {
		fmt.Fprintf(t.out, "Published %s · %d records · active %s\nReader: %s%s\nVerification: %s\n", terminalText(source.Title), report.Records, run.ReleaseID, cfg.BaseURL, location, status)
	}
	if verifyErr != nil {
		return 0, fmt.Errorf("publication committed; post-publication verification needs attention: %w", verifyErr)
	}
	return 0, nil
}
