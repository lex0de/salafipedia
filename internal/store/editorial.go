// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/store/editorial.go

package store

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/lex0de/salafipedia/internal/catalog"
	"github.com/lex0de/salafipedia/internal/ingest"
)

// FidelityBasis reports pinned provider consistency evidence for the exact artifact.
// A new revision, transformed text, changed warning or unverified edition is ineligible.
func FidelityBasis(run ImportRun, source catalog.Source) string {
	if run.Synthetic || source.Quran == nil || !source.Quran.Qualified || run.ParserVersion != "quran-v3" ||
		!source.Rights.Permissions.Allows("fetch", "store", "index", "display") || run.SourceID != source.ID ||
		run.EditionID != source.Quran.EditionID || run.Version != source.Quran.Version ||
		run.ArtifactSHA256 != source.Quran.SHA256 || ingest.Hash([]byte(run.Report)) != run.ReportSHA256 {
		return ""
	}
	var report ingest.Report
	if json.Unmarshal([]byte(run.Report), &report) != nil || !report.Valid || report.Records != 6236 || report.Surahs != 114 || len(report.Counts) != 114 {
		return ""
	}
	const boundary = "Structural validation does not certify religious accuracy; exact-artifact human review and publication authorization remain required."
	arabicWarnings := []string{
		"Source-supplied basmalah heading differs from 1:1 at 95:1; retained exactly, requires review",
		"Source-supplied basmalah heading differs from 1:1 at 97:1; retained exactly, requires review",
		boundary,
	}
	switch {
	case source.ID == "tanzil-uthmani-hafs" && run.EditionID == "tanzil-uthmani-hafs" && run.Version == "1.1" &&
		run.ArtifactSHA256 == "8c5aeae20363a98f6963720d29fce040ca8b56a8e75f8b564c257fce7f6d0417" &&
		report.DatasetSHA256 == "d16a1847a8b0e05a9732f965fd67888e8e7ab6407442cc60617bd6867f1fd7a7" &&
		report.FrontMatterSHA256 == "df30b23987266b75dbb14236f7f0262af508223c71ab554772fb0f7d01c3b0f5" && report.Headers == 112 && report.NoteBlocks == 0 && slices.Equal(report.Warnings, arabicWarnings):
		return "Tanzil Uthmani Hafs 1.1: 6,236 keyed XML/TXT comparisons; source-documented basmalah forms at 95:1 and 97:1"
	case source.ID == "quranenc-hilali-khan" && run.EditionID == "quranenc-hilali-khan-english" && run.Version == "1.1.3" &&
		run.ArtifactSHA256 == "819ba5c14495ebd37c0b12005ed5d145bf9bdbfa0943e9224ac26cf077e3c9f8" &&
		report.DatasetSHA256 == "f9235fe959fb2a5fbd130dc48675e464de9eb86207017e468ceb31a27a499625" &&
		report.FrontMatterSHA256 == "e35b93a6fe9e46a0ebc8fc3efc7d4d0425361e8a67851ba2a24e4d1d16981019" && report.Headers == 0 && report.NoteBlocks == 719 && slices.Equal(report.Warnings, []string{boundary}):
		return "QuranEnc Hilali-Khan 1.1.3: complete CSV structure and original note fields; 12 keyed CSV/API comparisons of translations and notes"
	default:
		return ""
	}
}

// ApproveFidelity records inspection of technical findings and explicit authorization.
func (s *Store) ApproveFidelity(ctx context.Context, id, reportHash, operator string, acknowledged, authorized bool, source catalog.Source, registry string) error {
	if strings.TrimSpace(operator) == "" || len(operator) > 160 || !acknowledged || !authorized {
		return fmt.Errorf("%w: named inspection, warning acknowledgement and publication authorization required", ingest.ErrPermission)
	}
	run, err := s.ImportRun(ctx, id)
	if err != nil {
		return err
	}
	if run.State != "awaiting-review" || run.ReportSHA256 != reportHash {
		return fmt.Errorf("%w: unreviewable state or report hash", ingest.ErrIntegrity)
	}
	basis := FidelityBasis(run, source)
	if basis == "" {
		return fmt.Errorf("%w: this exact provider artifact has no qualifying fidelity evidence; use qualified editorial review", ingest.ErrPermission)
	}
	if err := s.validateRun(ctx, run, source, registry); err != nil {
		return err
	}
	return s.recordReview(ctx, run, operator, "Digital fidelity review. Operator inspected the exact report, acknowledged its warnings and applicable source conditions, and authorizes publication. Technical evidence: "+basis+". This attestation makes no independent religious authentication claim.")
}
