// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/web/hadith.go

package web

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/lex0de/shiapedia/internal/catalog"
	"github.com/lex0de/shiapedia/internal/citation"
	"github.com/lex0de/shiapedia/internal/hadith"
	"github.com/lex0de/shiapedia/internal/search"
	"github.com/lex0de/shiapedia/internal/store"
)

type hadithShelf struct {
	hadith.Collection
	Editions   []store.HadithEdition
	References []store.ReferenceBook
}
type hadithText struct {
	store.HadithReader
	Citation, Copy, Path string
}
type hadithView struct {
	Shelves                              []hadithShelf
	Collection                           hadith.Collection
	Editions                             []store.HadithEdition
	Selected                             store.HadithEdition
	Sections                             []hadith.Section
	Links                                []store.HadithLink
	Reader                               *store.HadithReader
	Texts                                []hadithText
	Book, Chapter, Mode, Next, Reference string
	Print, CanPrint                      bool
	Filters                              search.Filters
	Choices                              []store.HadithReferenceChoice
	CombinedCopy, PrintURL               string
}

func reportPath(collection, edition, id, version string) string {
	path := "/hadith/" + collection + "/" + edition + "/reports/" + id
	if version != "" {
		path += "?" + url.Values{"version": {version}}.Encode()
	}
	return path
}
func hadithPath(d catalog.Document, collection string) string {
	return reportPath(collection, d.EditionID, d.ID, d.Version)
}

func (s *site) hadithRoute(w http.ResponseWriter, r *http.Request) {
	values, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		s.error(w, r, 400, "Invalid hadith parameters.")
		return
	}
	for _, v := range values {
		if len(v) != 1 {
			s.error(w, r, 400, "Hadith parameters must not be repeated.")
			return
		}
	}
	parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/hadith"), "/")
	if parts[0] == "" {
		parts = parts[1:]
	}
	if len(parts) == 1 && parts[0] == "" {
		parts = nil
	}
	if !s.synthetic && len(parts) > 0 && !isPrimaryHadith(parts[0]) {
		s.error(w, r, 404, "This collection is outside the active Twelver catalogue.")
		return
	}
	v := &hadithView{Mode: values.Get("mode"), Print: values.Get("print") == "1"}
	if v.Mode == "" {
		v.Mode = "bilingual"
	}
	if v.Mode != "arabic" && v.Mode != "english" && v.Mode != "persian" && v.Mode != "bilingual" {
		s.error(w, r, 400, "Choose Arabic, English, Persian or paired reading.")
		return
	}
	p := page{Kind: "hadith", Title: "Hadith collections", Synthetic: s.synthetic, Hadith: v}
	all, err := s.store.HadithEditions(r.Context())
	if err != nil {
		s.error(w, r, 503, "Hadith editions could not be loaded.")
		return
	}
	collections, err := s.store.HadithCollections(r.Context())
	if err != nil {
		s.error(w, r, 503, "Collection metadata could not be loaded.")
		return
	}
	if len(parts) == 0 {
		references, err := s.store.ReferenceBooks(r.Context(), []string{"al-kafi", "al-faqih", "tahdhib-al-ahkam", "al-istibsar"})
		if err != nil {
			s.error(w, r, 503, "Reference editions unavailable.")
			return
		}
		for _, c := range collections {
			if !s.synthetic && !isPrimaryHadith(c.ID) {
				continue
			}
			sh := hadithShelf{Collection: c}
			for _, e := range references {
				if e.Work == c.ID {
					sh.References = append(sh.References, e)
				}
			}
			for _, e := range all {
				if e.Collection == c.ID {
					sh.Editions = append(sh.Editions, e)
				}
			}
			v.Shelves = append(v.Shelves, sh)
		}
		s.render(w, r, 200, p)
		return
	}
	for _, c := range collections {
		if c.ID == parts[0] {
			v.Collection = c
		}
	}
	if v.Collection.ID == "" {
		s.error(w, r, 404, "This collection is not available.")
		return
	}
	p.Title = v.Collection.Title
	for _, e := range all {
		if e.Collection == v.Collection.ID {
			v.Editions = append(v.Editions, e)
		}
	}
	if len(parts) == 1 {
		s.render(w, r, 200, p)
		return
	}
	if !catalog.ValidID(parts[1]) {
		s.error(w, r, 400, "Invalid edition identity.")
		return
	}
	for _, e := range v.Editions {
		if e.ID == parts[1] {
			v.Selected = e
		}
	}
	readerRoute := len(parts) == 4 && parts[2] == "reports"
	if readerRoute {
		reader, err := s.store.Hadith(r.Context(), parts[3], values.Get("version"))
		if err != nil {
			if errors.Is(err, r.Context().Err()) {
				s.error(w, r, 503, "The library is busy.")
			} else {
				s.error(w, r, 404, "This report version is unavailable.")
			}
			return
		}
		if reader.Collection != parts[0] || reader.Document.EditionID != parts[1] {
			s.error(w, r, 404, "This report belongs to another edition.")
			return
		}
		v.Reader = &reader
		v.Sections = reader.Sections
		p.Title = reader.Document.Title
		readers := []store.HadithReader{reader}
		var targets []store.HadithRelated
		for _, rel := range reader.Relations {
			if rel.Kind == "translation" && rel.Verified {
				targets = append(targets, rel)
			}
		}
		chosen := values.Get("translation")
		if chosen == "" && len(targets) == 1 {
			chosen = targets[0].Version
		}
		for _, rel := range targets {
			if chosen == rel.Version {
				paired, err := s.store.Hadith(r.Context(), rel.ID, rel.Version)
				if err != nil {
					s.error(w, r, 404, "The corresponding edition is unavailable.")
					return
				}
				if paired.Document.Language == reader.Document.Language {
					s.error(w, r, 409, "This mapping does not identify a different language edition.")
					return
				}
				readers = append(readers, paired)
				break
			}
		}
		v.CanPrint = true
		for _, read := range readers {
			if v.Mode == "arabic" && read.Document.Language != "ar" || v.Mode == "english" && read.Document.Language != "en" || v.Mode == "persian" && read.Document.Language != "fa" {
				continue
			}
			text := hadithText{HadithReader: read, Citation: citation.Hadith(s.cfg.BaseURL, read.Document, read.Collection, read.Numbers, sectionLabel(read)), Path: hadithPath(read.Document, read.Collection)}
			if read.Document.CanExport {
				for _, c := range read.Components {
					if c.Role == "continuous" || c.Role == "isnad" || c.Role == "matn" || c.Role == "note" {
						text.Copy += c.Text + "\n"
					}
				}
				text.Copy += "\n" + read.Notice + "\n" + text.Citation
			} else {
				v.CanPrint = false
			}
			v.Texts = append(v.Texts, text)
		}
		if len(v.Texts) == 2 && v.Texts[0].Copy != "" && v.Texts[1].Copy != "" {
			v.CombinedCopy = v.Texts[0].Copy + "\n\n" + v.Texts[1].Copy
		}
		printValues := url.Values{"version": {reader.Document.Version}, "mode": {v.Mode}, "print": {"1"}}
		if chosen != "" {
			printValues.Set("translation", chosen)
		}
		v.PrintURL = r.URL.Path + "?" + printValues.Encode()
		if v.Print && !v.CanPrint {
			s.error(w, r, 403, "Export permission is required for this print view.")
			return
		}
		v.Reference = reader.Document.Work + ", " + reader.Document.Locator + ". " + strings.TrimSuffix(s.cfg.BaseURL, "/") + hadithPath(reader.Document, reader.Collection)
		s.render(w, r, 200, p)
		return
	}
	if v.Selected.ID == "" {
		s.error(w, r, 404, "This edition is not admitted for display.")
		return
	}
	v.Sections, err = s.store.HadithSections(r.Context(), v.Selected.Release)
	if err != nil {
		s.error(w, r, 503, "The table of contents could not be loaded.")
		return
	}
	valid := len(parts) == 2 || len(parts) == 3 && parts[2] == "books"
	if len(parts) == 4 && parts[2] == "books" || len(parts) == 6 && parts[2] == "books" && parts[4] == "chapters" {
		v.Book = parts[3]
		for _, sec := range v.Sections {
			if sec.ID == v.Book && sec.Kind == "book" {
				valid = true
			}
		}
		if len(parts) == 6 {
			v.Chapter = parts[5]
			valid = false
			for _, sec := range v.Sections {
				if sec.ID == v.Chapter && sec.Kind == "chapter" && sec.Parent == v.Book {
					valid = true
				}
			}
		}
	}
	if !valid {
		s.error(w, r, 404, "This book or chapter is unavailable in this edition.")
		return
	}
	after := 0
	if values.Get("after") != "" {
		after, err = strconv.Atoi(values.Get("after"))
		if err != nil || after < 0 || after > 100000 {
			s.error(w, r, 400, "Invalid page position.")
			return
		}
	}
	var next int
	v.Links, next, err = s.store.HadithBrowse(r.Context(), v.Collection.ID, v.Selected.ID, v.Book, v.Chapter, after)
	if err != nil {
		s.error(w, r, 503, "The reports could not be loaded.")
		return
	}
	if next > 0 {
		values.Set("after", fmt.Sprint(next))
		v.Next = r.URL.Path + "?" + values.Encode()
	}
	s.render(w, r, 200, p)
}
func sectionLabel(r store.HadithReader) string {
	var labels []string
	for _, sec := range r.Sections {
		if sec.ID == r.Book || sec.ID == r.Chapter {
			labels = append(labels, sec.Kind+" "+sec.Number+" "+sec.English+" "+sec.Arabic)
		}
	}
	return strings.Join(labels, "; ")
}

func isPrimaryHadith(id string) bool {
	for _, c := range hadith.PrimaryCollections() {
		if c.ID == id {
			return true
		}
	}
	return false
}
