// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/catalog/hadith.go

package catalog

import (
	"encoding/hex"
	"fmt"
	"strings"
)

// HadithSource pins a single independently qualified edition and its inventory.
// JSONL is an explicit local export contract, not a claim to a provider API.
type HadithSource struct {
	CollectionID      string `json:"collection_id"`
	EditionID         string `json:"edition_id"`
	Language          string `json:"language"`
	Version           string `json:"version"`
	Format            string `json:"format"`
	SHA256            string `json:"sha256"`
	Bytes             int64  `json:"bytes"`
	MaxBytes          int64  `json:"max_bytes"`
	ExpectedRecords   int    `json:"expected_records"`
	InventorySHA256   string `json:"inventory_sha256"`
	InventoryEvidence string `json:"inventory_evidence"`
	Conventions       string `json:"conventions"`
	Notice            string `json:"notice"`
	Qualified         bool   `json:"acquisition_qualified"`
	Synthetic         bool   `json:"synthetic,omitempty"`
	Coverage          string `json:"coverage"`
}

func validHash(s string) bool {
	b, err := hex.DecodeString(s)
	return err == nil && len(b) == 32 && s == strings.ToLower(s)
}
func (s Source) canStageHadith() bool {
	h := s.Hadith
	return h != nil && h.Qualified && (s.Status == "conditional" || s.Status == "approved") && s.Rights.Permissions.Allows("fetch", "store") && ValidID(h.CollectionID) && ValidID(h.EditionID) && len(h.EditionID) <= 80 && h.Version != "" && validHash(h.SHA256) && validHash(h.InventorySHA256) && h.Bytes > 0 && h.Bytes <= h.MaxBytes && h.MaxBytes <= 256<<20 && h.ExpectedRecords > 0 && h.ExpectedRecords <= 100000 && h.Format == "salafipedia-hadith-jsonl-v1" && (h.Language == "ar" || h.Language == "en") && h.Conventions != "" && h.Notice != "" && h.InventoryEvidence != "" && (h.Coverage == "partial" || h.Coverage == "complete")
}
func (s Source) validateHadith() error {
	h := s.Hadith
	if h.Synthetic || !s.CanStage() || s.Acquisition.Network || s.Acquisition.Hash == nil || *s.Acquisition.Hash != h.SHA256 || s.Acquisition.Parser == nil || *s.Acquisition.Parser != "hadith-jsonl-v1" || len(s.Rights.Evidence) == 0 || len(s.Authors) == 0 {
		return fmt.Errorf("invalid hadith qualification: %s", s.ID)
	}
	foundLanguage := false
	for _, language := range s.Languages {
		foundLanguage = foundLanguage || language == h.Language
	}
	if !foundLanguage {
		return fmt.Errorf("hadith language missing from source metadata")
	}
	for _, e := range s.Editions {
		if e.ID == h.EditionID && e.Language == h.Language && (h.Language != "en" || len(e.Translators) > 0) {
			return nil
		}
	}
	return fmt.Errorf("independent hadith edition/translator missing: %s", h.EditionID)
}

// ArtifactPins returns the shared acquisition bounds without changing corpus rules.
func (s Source) ArtifactPins() (hash string, bytes, limit int64) {
	if h := s.Hadith; h != nil {
		return h.SHA256, h.Bytes, h.MaxBytes
	}
	if q := s.Quran; q != nil {
		return q.SHA256, q.Bytes, q.MaxBytes
	}
	return "", 0, 0
}

// Synthetic identifies development imports separately from production grants.
func (s Source) Synthetic() bool {
	return s.Hadith != nil && s.Hadith.Synthetic || s.Quran != nil && s.Quran.Synthetic
}
