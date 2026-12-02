// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/catalog/writing.go

package catalog

import (
	"fmt"
	"strings"
)

// WritingContributor binds a locally qualified edition credit to attributed evidence.
type WritingContributor struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Kind     string `json:"kind"`
	Arabic   string `json:"arabic,omitempty"`
	Evidence string `json:"evidence"`
}

func (s Source) validateWriting() error {
	h := s.Writing
	if h == nil {
		return nil
	}
	if (s.Kind != "fatwa" && s.Kind != "article") || !validHash(h.ChapterInventory) ||
		h.Volumes < 1 || h.Volumes > 500 || h.ExpectedChapters < 1 || h.ExpectedChapters > 5000 || len(h.WritingContributors) > 500 {
		return fmt.Errorf("invalid contemporary edition inventory")
	}
	switch s.ID {
	case "scholars", "institutions", "topics", "islamqa":
		return fmt.Errorf("writing source identity conflicts with a catalogue route")
	}
	ids := map[string]bool{}
	for _, c := range h.WritingContributors {
		if !ValidID(c.ID) || !strings.HasPrefix(c.ID, "credit-"+s.ID+"-") || !SafeURL(c.Evidence) ||
			strings.TrimSpace(c.Name) == "" || len(c.Name) > 512 || len(c.Arabic) > 512 || ids[c.ID] {
			return fmt.Errorf("invalid or unscoped edition contributor")
		}
		switch c.Kind {
		case "person", "committee", "institution", "foundation", "publisher", "operator":
		default:
			return fmt.Errorf("invalid edition contributor kind")
		}
		ids[c.ID] = true
	}
	return nil
}
