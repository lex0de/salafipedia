// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/app/import.go

package app

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/lex0de/salafipedia/internal/catalog"
	"github.com/lex0de/salafipedia/internal/config"
	"github.com/lex0de/salafipedia/internal/ingest"
	"github.com/lex0de/salafipedia/internal/store"
)

func publicSources(ctx context.Context, cfg config.Config, r *catalog.Registry) ([]catalog.PublicSource, error) {
	if _, err := os.Lstat(filepath.Join(cfg.DataDir, "library.sqlite")); errors.Is(err, os.ErrNotExist) {
		var result []catalog.PublicSource
		for _, s := range r.Sources {
			result = append(result, s.Public())
		}
		return result, nil
	} else if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, cfg.Timeout)
	defer cancel()
	s, err := store.Open(ctx, cfg.DataDir, false, false)
	if err != nil {
		return nil, err
	}
	if err := s.CheckSchema(ctx); err != nil {
		return nil, errors.Join(err, s.Close())
	}
	if err := s.CheckRegistry(ctx, r); err != nil {
		return nil, errors.Join(err, s.Close())
	}
	result, err := s.RuntimeSources(ctx, r)
	return result, errors.Join(err, s.Close())
}

func isImportCommand(command string) bool {
	return command == "scholars approve" || command == "dua resolve" || strings.HasPrefix(command, "import") || command == "index rebuild" || command == "sources check"
}

func validateImportOptions(o options) error {
	if o.command == "import" && (o.source == "" || (o.file == "") == !o.network) {
		return fmt.Errorf("import requires --source and exactly one of --file or --network")
	}
	if (o.file != "" || o.network || o.dryRun) && o.command != "import" {
		return fmt.Errorf("acquisition flags require import")
	}
	if o.command == "sources check" && (o.source == "" || !o.online) {
		return fmt.Errorf("sources check requires --source and --online")
	}
	if o.online && o.command != "sources check" {
		return fmt.Errorf("--online requires sources check")
	}
	needsRun := o.command == "import approve" || o.command == "import promote" || o.command == "import show" || o.command == "import report" || o.command == "import revalidate"
	if needsRun && o.run == "" {
		return fmt.Errorf("--run is required")
	}
	if o.run != "" && !needsRun {
		return fmt.Errorf("--run requires an import inspection/review/promotion command")
	}
	if o.command == "import approve" && (o.reportHash == "" || o.reviewer == "" || !o.attest || !o.authorize) {
		return fmt.Errorf("approval requires --report-sha256, --reviewer, --attest-reviewed and --authorize-publication")
	}
	if o.command == "scholars approve" {
		if o.identity == "" || o.reviewer == "" || !o.attest || o.authorize || o.reportHash != "" || o.recordVersion != "" || o.targetVersion != "" || o.locator != "" || o.evidence != "" || o.ordinal >= 0 {
			return fmt.Errorf("scholar approval requires --id, --reviewer and --attest-reviewed")
		}
		return nil
	}
	if o.identity != "" {
		return fmt.Errorf("--id requires scholars approve")
	}
	if o.command == "dua resolve" {
		if o.recordVersion == "" || o.ordinal < 0 || o.targetVersion == "" || o.locator == "" || o.evidence == "" || o.reviewer == "" || !o.attest || o.reportHash != "" || o.authorize {
			return fmt.Errorf("resolve requires both exact versions, ordinal, locator, evidence and named attestation")
		}
		return nil
	}
	if o.recordVersion != "" || o.ordinal >= 0 || o.targetVersion != "" || o.locator != "" || o.evidence != "" {
		return fmt.Errorf("reference flags require dua resolve")
	}
	if (o.reportHash != "" || o.reviewer != "" || o.attest || o.authorize) && o.command != "import approve" {
		return fmt.Errorf("review flags require import approve")
	}
	return nil
}

func sourceByID(r *catalog.Registry, id string) (catalog.Source, error) {
	for _, s := range r.Sources {
		if s.ID == id {
			return s, nil
		}
	}
	return catalog.Source{}, fmt.Errorf("%w: unknown source", ingest.ErrPermission)
}

func runImportCommand(ctx context.Context, o options, cfg config.Config, s *store.Store, r *catalog.Registry, out io.Writer) (int, error) {
	if o.command == "scholars approve" {
		if err := s.ApproveScholar(ctx, o.identity, o.reviewer); err != nil {
			return 0, err
		}
		return output(out, map[string]string{"identity": o.identity, "status": "approved"}), nil
	}
	if o.command == "dua resolve" {
		if err := s.ReviewDuaReference(ctx, o.recordVersion, o.ordinal, o.locator, o.targetVersion, o.evidence, o.reviewer); err != nil {
			return 0, err
		}
		return output(out, map[string]string{"status": "reference review recorded"}), nil
	}
	if o.command == "import list" {
		runs, err := s.ImportRuns(ctx)
		if err != nil {
			return 0, err
		}
		return output(out, runs), nil
	}
	if o.command == "sources check" {
		source, err := sourceByID(r, o.source)
		if err != nil {
			return 0, err
		}
		version, err := ingest.CheckVersion(ctx, source)
		if err != nil {
			return 0, err
		}
		if err := s.RecordSourceCheck(ctx, source.ID, version); err != nil {
			return 0, err
		}
		return output(out, map[string]string{"source": source.ID, "current_version": version, "pinned_version": source.Quran.Version, "status": "operator check recorded; a changed version requires renewed import review"}), nil
	}
	if o.command == "import" {
		source, err := sourceByID(r, o.source)
		if err != nil {
			return 0, err
		}
		run, err := acquireAndStage(ctx, s, cfg.DataDir, r.Hash, source, o.file, o.network, o.dryRun)
		if run.ID != "" {
			if code := output(out, map[string]string{"run": run.ID, "state": run.State, "report_sha256": run.ReportSHA256, "artifact_sha256": run.ArtifactSHA256}); code != 0 {
				return code, nil
			}
		}
		return 0, err
	}
	run, err := s.ImportRun(ctx, o.run)
	if err != nil {
		return 0, err
	}
	if o.command == "import report" {
		_, err := io.WriteString(out, run.Report)
		return 0, err
	}
	if o.command == "import show" {
		return output(out, map[string]any{"run": run.ID, "source": run.SourceID, "edition": run.EditionID, "version": run.Version, "state": run.State, "report_sha256": run.ReportSHA256, "artifact_sha256": run.ArtifactSHA256, "artifact_bytes": run.ArtifactBytes, "parser_version": run.ParserVersion, "release": run.ReleaseID}), nil
	}
	source, err := sourceByID(r, run.SourceID)
	if err != nil {
		return 0, err
	}
	switch o.command {
	case "import revalidate":
		err = s.RevalidateImport(ctx, run.ID, source, r.Hash)
	case "import approve":
		err = s.ApproveImport(ctx, run.ID, o.reportHash, o.reviewer, o.attest, o.authorize, source, r.Hash)
	case "import promote":
		err = s.PromoteImport(ctx, run.ID, source, r.Hash)
	}
	if err != nil {
		return 0, err
	}
	return output(out, map[string]string{"run": run.ID, "status": "ok", "command": o.command}), nil
}

func acquireAndStage(ctx context.Context, s *store.Store, dir, registry string, source catalog.Source, file string, network, dryRun bool) (store.ImportRun, error) {
	if err := s.CheckImportWithdrawal(ctx, source); err != nil {
		return store.ImportRun{}, err
	}
	check := network && source.Quran != nil
	if check {
		if err := checkAcquisitionVersion(ctx, s, source, false); err != nil {
			return store.ImportRun{}, err
		}
	}
	artifact, err := ingest.Acquire(ctx, dir, source, file, network)
	if err != nil {
		return store.ImportRun{}, err
	}
	if check {
		if err := checkAcquisitionVersion(ctx, s, source, true); err != nil {
			return store.ImportRun{}, err
		}
	}
	return s.StageImport(ctx, registry, source, artifact, dryRun)
}

func checkAcquisitionVersion(ctx context.Context, s *store.Store, source catalog.Source, acquired bool) error {
	version, err := ingest.CheckVersion(ctx, source)
	if err != nil {
		return err
	}
	changed := version != source.Quran.Version
	if acquired || changed {
		if err := s.RecordSourceCheck(ctx, source.ID, version); err != nil {
			return err
		}
	}
	if changed && acquired {
		return fmt.Errorf("%w: provider changed during acquisition", ingest.ErrIntegrity)
	}
	if changed {
		return fmt.Errorf("%w: provider version changed; update the registry and review new artifacts", ingest.ErrPermission)
	}
	return nil
}
