// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/app/admin.go

package app

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/lex0de/shiapedia/internal/catalog"
	"github.com/lex0de/shiapedia/internal/config"
	"github.com/lex0de/shiapedia/internal/store"
)

func isAdmin(command string) bool {
	return command == "status" || command == "review" || strings.HasPrefix(command, "review ") || strings.HasPrefix(command, "library ") ||
		command == "sources status" || command == "sources pending" || command == "sources inspect"
}

func runAdmin(ctx context.Context, o options, cfg config.Config, r *catalog.Registry, in io.Reader, out io.Writer) (int, error) {
	t := terminal{ctx, bufio.NewScanner(in), out}
	deadline, cancel := context.WithTimeout(ctx, cfg.Timeout)
	defer cancel()
	if !cfg.JSON {
		fmt.Fprintf(out, "Library: %s\n", terminalText(cfg.DataDir))
	}
	switch o.command {
	case "library init":
		return 0, initLibrary(deadline, o, cfg, r, out)
	case "sources status", "sources pending", "sources inspect":
		return adminSources(o, cfg, r, out)
	}
	if _, err := os.Lstat(filepath.Join(cfg.DataDir, "library.sqlite")); errors.Is(err, os.ErrNotExist) {
		return 0, fmt.Errorf("library has no database at %s; select an existing library or run library init", cfg.DataDir)
	}
	write := o.command == "review" || o.command == "review inspect" || o.command == "review approve" || o.command == "review approve-fidelity" || o.command == "review publish" || (o.command == "library transfer-review" || o.command == "library import-artifact")
	s, err := store.Open(deadline, cfg.DataDir, write, false)
	if err != nil {
		return 0, err
	}
	defer s.Close()
	switch o.command {
	case "status", "library status", "library inspect":
		return showStatus(deadline, s, cfg, r, out)
	}
	if err := s.CheckSchema(deadline); err != nil {
		return 0, err
	}
	if err := s.CheckRegistry(deadline, r); err != nil {
		return 0, err
	}
	if o.command == "library import-artifact" {
		return importRetained(deadline, s, o, cfg, r, out)
	}
	if o.command == "library transfer-review" {
		return transferReview(ctx, t, s, o, cfg, r)
	}
	return reviewCommand(ctx, t, s, r, cfg, o)
}

func initLibrary(ctx context.Context, o options, cfg config.Config, r *catalog.Registry, out io.Writer) error {
	if _, err := os.Lstat(cfg.DataDir); err == nil {
		return fmt.Errorf("destination already exists: %s; use library status for this library", cfg.DataDir)
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if o.from != "" {
		return fmt.Errorf("archive cloning has been replaced by verified backup and restore with the current trusted withdrawal ledger")
	} else {
		if err := os.MkdirAll(filepath.Dir(cfg.DataDir), 0700); err != nil {
			return err
		}
		if err := os.Mkdir(cfg.DataDir, 0700); err != nil {
			return fmt.Errorf("reserve new library destination: %w", err)
		}
		s, err := store.Open(ctx, cfg.DataDir, true, true)
		if err != nil {
			return err
		}
		err = s.Migrate(ctx, r, Version)
		if err == nil {
			err = s.Verify(ctx)
		}
		if err = errors.Join(err, s.Close()); err != nil {
			return err
		}
	}
	if cfg.JSON {
		output(out, map[string]string{"data_dir": cfg.DataDir, "status": "initialized and verified"})
		return nil
	}
	_, err := fmt.Fprintln(out, "Production library initialized and verified.")
	return err
}

func adminSources(o options, cfg config.Config, r *catalog.Registry, out io.Writer) (int, error) {
	var list []catalog.Source
	for _, s := range r.Sources {
		if !s.CatalogueEligible() && o.source != s.ID {
			continue
		}
		if o.source != "" && s.ID != o.source {
			continue
		}
		if o.command == "sources pending" && s.Rights.Permissions.Allows("fetch", "store", "index", "display", "export", "redistribute") {
			continue
		}
		list = append(list, s)
	}
	if o.source != "" && len(list) == 0 {
		return 0, fmt.Errorf("unknown or unmatched source %s", o.source)
	}
	if cfg.JSON {
		return output(out, list), nil
	}
	for _, s := range list {
		fmt.Fprintf(out, "\n%s · %s (%s)\n", terminalText(s.Title), s.ID, s.Status)
		fmt.Fprintln(out, "Editorial status:", s.EditorialClass())
		printRights(out, s)
		if o.command == "sources inspect" {
			fmt.Fprintf(out, "Original source: %s\n", s.URL)
			if s.Publisher != nil {
				fmt.Fprintln(out, "Original publisher:", terminalText(*s.Publisher))
			}
			if s.Rights.License != nil {
				fmt.Fprintln(out, "Licence:", terminalText(*s.Rights.License))
			}
			if s.Rights.Attribution != nil {
				fmt.Fprintln(out, "Attribution:", terminalText(*s.Rights.Attribution))
			}
			for _, url := range s.Rights.Evidence {
				fmt.Fprintln(out, "Evidence:", terminalText(url))
			}
			if basis := s.Rights.Basis; basis != nil {
				fmt.Fprintln(out, "Rights holder:", terminalText(basis.Holder))
				fmt.Fprintln(out, "Holder evidence reference:", terminalText(basis.Reference))
				fmt.Fprintln(out, "Operator's recorded scope:", terminalText(basis.Scope), "·", basis.Recorded)
				fmt.Fprintln(out, "Update conditions:", terminalText(basis.Updates))
				fmt.Fprintln(out, "Withdrawal conditions:", terminalText(basis.Withdrawals))
			}
			for _, item := range s.Rights.Conditions {
				fmt.Fprintln(out, "Condition:", terminalText(item))
			}
		}
		for _, blocker := range s.Blockers {
			fmt.Fprintln(out, "Open:", terminalText(blocker))
		}
	}
	return 0, nil
}

func printRights(w io.Writer, s catalog.Source) {
	fmt.Fprintf(w, "Acquisition %s · storage %s · indexing %s · display %s · export %s · redistribution %s\n",
		s.Rights.Permissions["fetch"], s.Rights.Permissions["store"], s.Rights.Permissions["index"], s.Rights.Permissions["display"], s.Rights.Permissions["export"], s.Rights.Permissions["redistribute"])
}

func showStatus(ctx context.Context, s *store.Store, cfg config.Config, r *catalog.Registry, w io.Writer) (int, error) {
	v, err := s.Status(ctx, r)
	if err != nil {
		return 0, err
	}
	operations, err := s.MaintenanceStatus(ctx, r)
	if err != nil {
		return 0, err
	}
	if cfg.JSON {
		return output(w, struct {
			store.LibraryStatus
			Application string
			Operations  store.MaintenanceStatus
		}{v, Version, operations}), nil
	}
	mode := "production"
	if v.Development {
		mode = "synthetic development"
	}
	fmt.Fprintf(w, "%s · schema %03d · installed registry revision %d\n", mode, v.Schema, v.InstalledRevision)
	printMaintenance(w, operations)
	if !v.RegistryMatches {
		fmt.Fprintf(w, "Registry revision %d is available. Stop the server and run migrate for this data directory.\n", v.RegistryRevision)
	}
	for _, c := range []struct{ key, label string }{{"quran", "Quran"}, {"hadith", "Hadith"}, {"dua", "Duas"}, {"book", "Books"}, {"article", "Articles and lessons"}, {"fatwa", "Fatawa"}, {"scholars", "Scholar identities"}, {"approved-scholars", "Approved scholar identities"}, {"external-links", "External links"}} {
		fmt.Fprintf(w, "%s: %d\n", c.label, v.Counts[c.key])
	}
	fmt.Fprintln(w, "\nPublished editions")
	for _, e := range v.Editions {
		fmt.Fprintf(w, "  %s %s · %d readable / %d published · %s\n", terminalText(e.Title), terminalText(e.Version), e.Readable, e.Published, e.Release)
	}
	if len(v.Editions) == 0 {
		fmt.Fprintln(w, "  No editions published.")
	}
	fmt.Fprintf(w, "\nRetained import artifacts: %d · awaiting review: %d · approved: %d · validation failed: %d\n", v.Counts["artifacts"], v.Counts["awaiting-review"], v.Counts["approved"], v.Counts["validation-failed"])
	if len(v.Runs) > 0 {
		printQueue(w, v.Runs)
	}
	for _, check := range v.Checks {
		fmt.Fprintf(w, "\nProvider check: %s · pinned %s · %s\n", check.Source, terminalText(check.Pinned), check.State)
		if check.CheckedAt != "" {
			fmt.Fprintf(w, "  Recorded %s at %s · valid until %s\n", terminalText(check.Recorded), check.CheckedAt, check.ValidUntil)
		}
		fmt.Fprintf(w, "  Refresh explicitly: sources refresh --source %s --online\n", check.Source)
	}
	fmt.Fprintf(w, "\n%d sources with restrictions or outstanding requirements. Use sources pending for evidence and decisions.\n", len(v.Restricted))
	return 0, nil
}

func validateAdminOptions(o options) error {
	if o.confirm || o.file != "" || o.network || o.dryRun || o.online || o.reportHash != "" || o.identity != "" || o.ordinal >= 0 || o.recordVersion != "" || o.targetVersion != "" || o.evidence != "" || o.locator != "" {
		return fmt.Errorf("flags do not apply to this administration command")
	}
	if o.from != "" && o.command != "library init" && o.command != "library transfer-review" && o.command != "library import-artifact" {
		return fmt.Errorf("--from requires library init, import-artifact or transfer-review")
	}
	if o.command == "library import-artifact" && (o.from == "" || o.source == "") {
		return fmt.Errorf("import-artifact requires --from and --source")
	}
	if o.command == "library transfer-review" && (o.from == "" || (o.source == "") == (o.run == "")) {
		return fmt.Errorf("transfer-review requires --from and exactly one of --source or --run")
	}
	if o.command == "library init" && o.flags["data-dir"] == "" {
		return fmt.Errorf("library init requires an explicit unused --data-dir")
	}
	if o.run != "" && o.source != "" {
		return fmt.Errorf("choose either --run or --source")
	}
	if o.run != "" && !strings.HasPrefix(o.command, "review") && o.command != "library transfer-review" {
		return fmt.Errorf("--run requires an import review command")
	}
	if o.source != "" && !strings.HasPrefix(o.command, "review") && !strings.HasPrefix(o.command, "sources ") && o.command != "library transfer-review" && o.command != "library import-artifact" {
		return fmt.Errorf("--source requires review or source inspection")
	}
	if o.command == "sources inspect" && o.source == "" {
		return fmt.Errorf("sources inspect requires --source")
	}
	if (o.record != "" || o.position != 1) && o.command != "review inspect" {
		return fmt.Errorf("record selection requires review inspect")
	}
	if o.record != "" && o.position != 1 {
		return fmt.Errorf("choose a record ID or a numbered position")
	}
	switch o.command {
	case "review approve":
		if (o.reviewer != "" || o.attest || o.authorize) && (o.reviewer == "" || !o.attest || !o.authorize) {
			return fmt.Errorf("scripted approval requires --reviewer, --attest-reviewed and --authorize-publication")
		}
	case "review publish":
		if o.attest || o.reviewer != "" {
			return fmt.Errorf("publication requires an existing approval and --authorize-publication or an interactive confirmation")
		}
	case "library transfer-review":
		if o.attest || (o.reviewer != "") != o.authorize {
			return fmt.Errorf("scripted transfer requires --reviewer and --authorize-publication together")
		}
	default:
		if o.reviewer != "" || o.attest || o.authorize {
			return fmt.Errorf("reviewer and consent flags require an approval or publication operation")
		}
	}
	return nil
}
