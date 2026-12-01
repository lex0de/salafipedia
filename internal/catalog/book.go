// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/catalog/book.go

package catalog

import (
	"fmt"
	"strings"
)

// BookLink documents a relationship at work level with exact source evidence.
type BookLink struct {
	Target   string `json:"target"`
	Kind     string `json:"kind"`
	Evidence string `json:"evidence"`
}

func (s Source) validateBook() error {
	b := s.Book
	if s.Kind != "book" || b.Volumes < 1 || b.Volumes > 500 || b.ExpectedChapters < 1 || b.ExpectedChapters > 5000 ||
		!validHash(b.ChapterInventory) || b.Language == "en" && len(s.Translators) == 0 || len(b.WorkLinks) > 32 {
		return fmt.Errorf("invalid book qualification")
	}
	if b.AuthorID != "" && !ValidID(b.AuthorID) || b.Subject != "" && !ValidID(b.Subject) {
		return fmt.Errorf("invalid book catalogue identity")
	}
	for _, r := range b.WorkLinks {
		if !ValidID(r.Target) || r.Target == b.CollectionID || strings.TrimSpace(r.Evidence) == "" || len(r.Evidence) > 2048 {
			return fmt.Errorf("invalid book relationship")
		}
		switch r.Kind {
		case "commentary", "abridgement", "translation", "related":
		default:
			return fmt.Errorf("unknown book relationship")
		}
	}
	return nil
}
