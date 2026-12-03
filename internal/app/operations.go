// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/app/operations.go

package app

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/lex0de/salafipedia/internal/catalog"
	"github.com/lex0de/salafipedia/internal/config"
	"github.com/lex0de/salafipedia/internal/ingest"
	"github.com/lex0de/salafipedia/internal/store"
)

func isOperations(command string) bool {
	switch command {
	case "backup", "backup list", "backup inspect", "backup verify", "restore",
		"maintenance", "maintenance status", "maintenance adopt", "maintenance ledger", "maintenance recover",
		"maintenance checkpoint", "maintenance optimize", "maintenance vacuum",
		"sources withdraw", "sources withdrawals", "sources withdrawal-status", "sources purge",
		"releases list", "releases show", "releases rollback", "index status", "index verify", "index rebuild":
		return true
	}
	return false
}

func validateOperationsOptions(o options) error {
	if o.from != "" || o.record != "" || o.ordinal >= 0 || o.recordVersion != "" || o.targetVersion != "" || o.locator != "" || o.evidence != "" ||
		o.identity != "" || o.position != 1 || o.revision != 0 || o.run != "" || o.reportHash != "" || o.reviewer != "" || o.network || o.attest || o.authorize || o.online {
		return fmt.Errorf("flags do not apply to this operational command")
	}
	allowed := map[string]string{
		"backup": "output label", "backup inspect": "file ledger head", "backup verify": "file ledger head", "backup list": "ledger",
		"restore": "file ledger head synthetic", "maintenance ledger": "ledger", "maintenance adopt": "ledger head actor confirm",
		"maintenance recover": "ledger head", "maintenance vacuum": "confirm",
		"sources withdraw": "source edition release actor reason kind retention confirm", "sources withdrawals": "ledger",
		"sources withdrawal-status": "source edition release", "sources purge": "source edition release dry-run confirm",
		"releases list": "edition", "releases show": "edition release", "releases rollback": "edition release actor reason confirm",
	}
	for flag, value := range map[string]string{"output": o.output, "label": o.label, "file": o.file, "ledger": o.ledger, "head": o.head,
		"actor": o.actor, "reason": o.reason, "kind": o.scopeKind, "retention": o.retention, "source": o.source, "edition": o.edition, "release": o.release, "confirm": o.typed,
		"dry-run": opFlag(o.dryRun), "synthetic": opFlag(o.confirm)} {
		if value != "" && !strings.Contains(" "+allowed[o.command]+" ", " "+flag+" ") {
			return fmt.Errorf("--%s does not apply to %s", flag, o.command)
		}
	}
	for name, value := range map[string]string{"source": o.source, "edition": o.edition, "release": o.release} {
		if value != "" && !catalog.ValidID(value) {
			return fmt.Errorf("invalid --%s identity", name)
		}
	}
	switch o.command {
	case "backup":
		if o.output == "" {
			return fmt.Errorf("backup requires --output PATH, or choose backup list, inspect or verify")
		}
	case "backup inspect", "backup verify":
		if o.file == "" || (o.ledger == "") != (o.head == "") {
			return fmt.Errorf("supply --file and optionally both --ledger and --head")
		}
	case "restore":
		if o.file == "" || o.flags["data-dir"] == "" || o.ledger == "" || o.head == "" {
			return fmt.Errorf("restore requires --file, a new explicit --data-dir, --ledger and the independently recorded --head")
		}
	case "maintenance recover":
		if o.head == "" {
			return fmt.Errorf("recovery requires the trusted --head")
		}
	case "sources withdraw", "sources withdrawal-status", "sources purge":
		if o.source == "" || (o.release != "" && o.edition == "") || (o.dryRun && o.typed != "") {
			return fmt.Errorf("select --source, with --edition if using --release; choose dry run or exact confirmation")
		}
	case "releases show":
		if o.release == "" {
			return fmt.Errorf("releases show requires --release")
		}
	case "releases rollback":
		if o.edition == "" || o.release == "" {
			return fmt.Errorf("rollback requires --edition and --release")
		}
	}
	return nil
}

func opFlag(value bool) string {
	if value {
		return "set"
	}
	return ""
}

func runOperations(ctx context.Context, o options, cfg config.Config, r *catalog.Registry, in io.Reader, out io.Writer) (int, error) {
	t := terminal{ctx, bufio.NewScanner(in), out}
	work, cancel := context.WithTimeout(ctx, cfg.Timeout)
	defer cancel()
	switch o.command {
	case "backup inspect", "backup verify":
		m, err := store.InspectBackup(work, o.file)
		if err != nil {
			return 0, err
		}
		eligibility := "not assessed; supply the independently trusted current ledger and head"
		if o.ledger != "" {
			eligibility, err = store.RestoreAssessment(work, m, o.ledger, o.head, r)
		}
		code := describeBackup(out, cfg, m, o.file, eligibility)
		return code, err
	case "restore":
		m, err := store.Restore(work, r, Version, o.file, cfg.DataDir, o.ledger, o.head, o.confirm)
		if err != nil {
			return 0, err
		}
		if cfg.JSON {
			return output(out, map[string]any{"data_dir": cfg.DataDir, "backup": m.Identity, "status": "restored and verified"}), nil
		}
		fmt.Fprintf(out, "Restored and verified new library at %s. Provider freshness still controls current readability.\n", terminalText(cfg.DataDir))
		return 0, nil
	case "maintenance ledger", "sources withdrawals", "backup list":
		if o.ledger == "" {
			// Use the bound path for a restored library. An explicit ledger path also works without a database.
			s, err := store.OpenForOperations(work, cfg.DataDir)
			if err != nil {
				return 0, err
			}
			o.ledger, err = s.OperationsLedgerPath(work)
			if err := errors.Join(err, s.Close()); err != nil {
				return 0, err
			}
		}
		return showOperationalLedger(work, o, cfg, r, out)
	}
	if !cfg.JSON {
		fmt.Fprintf(out, "Library: %s\n", terminalText(cfg.DataDir))
	}
	return useOperationsLibrary(work, o, cfg, r, t)
}

func useOperationsLibrary(ctx context.Context, o options, cfg config.Config, r *catalog.Registry, t terminal) (code int, retErr error) {
	var s *store.Store
	var err error
	switch o.command {
	case "maintenance", "maintenance status", "maintenance adopt", "maintenance recover", "sources withdraw":
		s, err = store.OpenForOperations(ctx, cfg.DataDir)
	default:
		write := o.command != "releases show" && o.command != "releases list" && o.command != "index status" &&
			o.command != "sources withdrawal-status" && o.command != "sources purge"
		s, err = store.Open(ctx, cfg.DataDir, write, false)
	}
	if err != nil {
		return 0, err
	}
	defer func() { retErr = errors.Join(retErr, s.Close()) }()
	switch o.command {
	case "maintenance", "maintenance status":
		m, err := s.MaintenanceStatus(ctx, r)
		if err != nil {
			return 0, err
		}
		if cfg.JSON {
			return output(t.out, m), nil
		}
		printMaintenance(t.out, m)
		fmt.Fprintln(t.out, "Actions: backup --output, maintenance checkpoint, maintenance optimize, index verify, index rebuild.")
		return 0, nil
	case "maintenance adopt":
		if o.ledger == "" {
			o.ledger = cfg.DataDir + ".operations"
		}
		fmtCheck(t, cfg, "Use adoption only for the verified current predecessor. It starts this library's original withdrawal history.")
		if err := operationalAuthorize(t, cfg, &o, filepath.Base(cfg.DataDir), false); err != nil {
			return 0, err
		}
		if err := s.AdoptOperations(ctx, r, Version, o.ledger, o.actor, o.head); err != nil {
			return 0, err
		}
		return showOperationalLedger(ctx, options{command: "maintenance ledger", ledger: o.ledger}, cfg, r, t.out)
	case "maintenance recover":
		if err := s.RecoverOperations(ctx, o.ledger, o.head); err != nil {
			return 0, err
		}
		if err := s.CheckRegistry(ctx, r); err != nil {
			return 0, err
		}
		return opResult(t.out, cfg, o.command, s.Verify(ctx))
	}
	if err := s.CheckSchema(ctx); err != nil {
		return 0, err
	}
	if o.command == "sources withdraw" || o.command == "sources withdrawal-status" || o.command == "sources purge" {
		// A current manifest may already record the reason for a restrictive
		// operation. Requiring registry sync here could force a disallowed copy.
		return operateWithdrawal(ctx, o, cfg, r, t, s)
	}
	if err := s.CheckRegistry(ctx, r); err != nil {
		return 0, err
	}
	switch o.command {
	case "backup":
		m, err := s.Backup(ctx, r, Version, o.output, o.label)
		if err != nil {
			return 0, err
		}
		return describeBackup(t.out, cfg, m, o.output, "verified at creation; consult the current ledger before restoring"), nil
	case "releases list", "releases show", "releases rollback":
		return operateReleases(ctx, o, cfg, t, s)
	case "index status", "index verify", "index rebuild":
		return operateIndex(ctx, o, cfg, t, s)
	case "maintenance vacuum":
		fmtCheck(t, cfg, "Vacuum compacts the stopped database. Verify a backup and allow up to twice the database size in free space.")
		if err := operationalConfirm(t, cfg, o.typed, filepath.Base(cfg.DataDir)); err != nil {
			return 0, err
		}
		fallthrough
	case "maintenance checkpoint", "maintenance optimize":
		return opResult(t.out, cfg, o.command, s.Maintain(ctx, strings.TrimPrefix(o.command, "maintenance "), r))
	}
	return 0, fmt.Errorf("unavailable operational action")
}

func showOperationalLedger(ctx context.Context, o options, cfg config.Config, r *catalog.Registry, out io.Writer) (int, error) {
	if o.command == "backup list" {
		list, err := store.RegisteredBackups(ctx, o.ledger, r)
		if err != nil {
			return 0, err
		}
		if cfg.JSON {
			return output(out, list), nil
		}
		fmt.Fprintf(out, "Backup inventory at %s\n", terminalText(o.ledger))
		for _, b := range list {
			fmt.Fprintf(out, "%s · %s · %s\n", b.Created, terminalText(b.Location), b.Eligibility)
		}
		fmt.Fprintln(out, "Only backups registered by this application are listed.")
		return 0, nil
	}
	l, err := store.ReadWithdrawalLedger(ctx, o.ledger)
	if err != nil {
		return 0, err
	}
	seq, head := l.Head()
	if cfg.JSON {
		return output(out, map[string]any{"path": o.ledger, "revision": seq, "head": head, "ledger": l}), nil
	}
	fmt.Fprintf(out, "Withdrawal ledger: %s\nIdentity: %s\nRevision: %d\nHead: %s\n", terminalText(o.ledger), l.Identity, seq, head)
	if o.command == "sources withdrawals" {
		for _, w := range l.Entries {
			fmt.Fprintf(out, "%d  %s  %s  %s  %s  storage %s\n   %s · %s\n", w.Sequence, w.Source, w.Edition, w.Release, w.Kind, w.Retention, terminalText(w.Actor), terminalText(w.Reason))
		}
	} else {
		fmt.Fprintln(out, "Record the identity and head outside the backup and ledger directories.")
	}
	return 0, nil
}

func describeBackup(out io.Writer, cfg config.Config, m store.BackupManifest, path, eligibility string) int {
	if cfg.JSON {
		return output(out, map[string]any{"path": path, "structure": "verified", "compatibility": "compatible", "restore_eligibility": eligibility, "manifest": m})
	}
	fmt.Fprintf(out, "Backup verified: %s\nCreated %s · %s · schema %03d · %d database bytes · %d artifacts\n", terminalText(path), m.Created, terminalText(m.Application), len(m.Inventory.Schema), m.Database.Bytes, len(m.Inventory.Artifacts))
	fmt.Fprintf(out, "Ledger revision %d · %s\nImport runs: %d · review records: %d · dossiers: %d total, %d published\n",
		m.Revision, m.Head, len(m.Inventory.Runs), m.Inventory.Reviews, m.Inventory.Dossiers, m.Inventory.Published)
	for _, release := range m.Inventory.Releases {
		fmt.Fprintf(out, "  %s · %s · %s · %d records (%s)\n", release.Edition, release.Release, terminalText(release.Version), release.Records, release.State)
	}
	for _, run := range m.Inventory.Runs {
		if run.State != "published" {
			fmt.Fprintf(out, "  Pending or retained import %s · %s · %s\n", run.ID, run.Source, run.State)
		}
	}
	fmt.Fprintf(out, "Restoration: %s\n", eligibility)
	return 0
}

func fmtCheck(t terminal, cfg config.Config, message string) {
	if !cfg.JSON {
		fmt.Fprintln(t.out, message)
	}
}

func operationalAuthorize(t terminal, cfg config.Config, o *options, wanted string, reason bool) error {
	var err error
	if o.actor == "" {
		if cfg.JSON {
			return fmt.Errorf("scripted authorization requires --actor")
		}
		o.actor, err = t.ask("Name of the authorizing operator: ")
		if err != nil {
			return err
		}
	}
	if reason && o.reason == "" {
		if cfg.JSON {
			return fmt.Errorf("scripted authorization requires --reason")
		}
		o.reason, err = t.ask("Enter the actual reason and any applicable authorization reference: ")
		if err != nil {
			return err
		}
	}
	if strings.TrimSpace(o.actor) == "" || reason && strings.TrimSpace(o.reason) == "" {
		return fmt.Errorf("authorization requires a named operator and any required reason")
	}
	return operationalConfirm(t, cfg, o.typed, wanted)
}

func operationalConfirm(t terminal, cfg config.Config, typed, wanted string) error {
	if typed != "" {
		if typed == wanted {
			return nil
		}
		return fmt.Errorf("%w: confirmation must match %q", ingest.ErrPermission, wanted)
	}
	if cfg.JSON {
		return fmt.Errorf("scripted confirmation requires --confirm %q", wanted)
	}
	return t.confirm("Confirm the stopped-library operation.", wanted)
}

func opResult(w io.Writer, cfg config.Config, command string, err error) (int, error) {
	if err != nil {
		return 0, err
	}
	if cfg.JSON {
		return output(w, map[string]string{"command": command, "status": "ok"}), nil
	}
	_, err = fmt.Fprintln(w, command+": ok")
	return 0, err
}
