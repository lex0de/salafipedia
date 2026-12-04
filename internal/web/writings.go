// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/web/writings.go

package web

import (
	"database/sql"
	"errors"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/lex0de/shiapedia/internal/catalog"
	"github.com/lex0de/shiapedia/internal/search"
	"github.com/lex0de/shiapedia/internal/store"
)

type writingsView struct {
	Path, Next, PrintURL, Citation, Reference, FullCopy, Section, Availability string
	Options                                                                    []store.WritingOption
	External                                                                   []store.ExternalResource
	Cards                                                                      []store.WritingCard
	Reading                                                                    *store.WritingReading
	Filter                                                                     store.WritingFilter
	Print, HasQuestion, CanPrint, ReferenceSearch                              bool
	Count                                                                      int
}

func (s *site) writingsRoute(w http.ResponseWriter, r *http.Request) {
	parts, values, ok := scholarlyParts(r)
	if !ok || len(parts) > 3 {
		s.error(w, r, 404, "Unknown contemporary library location.")
		return
	}
	kind, heading := "article", "Articles and lessons"
	base := "/" + parts[0]
	if parts[0] == "fatawa" || parts[0] == "scholars" && len(parts) == 3 && parts[2] == "fatawa" {
		kind, heading = "fatwa", "Fatawa"
	}
	if len(parts) == 3 && parts[0] != "scholars" && parts[1] != "scholars" && parts[1] != "institutions" && parts[1] != "topics" {
		s.writingReader(w, r, kind, parts[1], parts[2], values)
		return
	}
	if len(parts) == 2 {
		s.error(w, r, 404, "Unknown contemporary library location.")
		return
	}
	v := &writingsView{Path: r.URL.Path, Section: heading, Availability: values.Get("availability")}
	f := store.WritingFilter{PrimaryOnly: !s.synthetic && values.Get("comparative") != "1", Kind: kind, Source: values.Get("source"), Language: values.Get("language"), From: values.Get("from"), To: values.Get("to")}
	options, err := s.store.WritingOptions(r.Context())
	if err != nil {
		s.error(w, r, 503, "Contemporary catalogue unavailable.")
		return
	}
	if !s.synthetic && values.Get("comparative") != "1" {
		options = slices.DeleteFunc(options, func(o store.WritingOption) bool {
			if o.Kind == "topic" || o.ID == "sistani-office" {
				return false
			}
			return true
		})
	}
	v.Options = options
	browse := ""
	if len(parts) == 3 {
		switch {
		case parts[0] == "scholars":
			browse, f.Agent = "scholar", "scholar-"+parts[1]
		case parts[1] == "scholars":
			browse, f.Agent = "scholar", parts[2]
		case parts[1] == "institutions":
			browse, f.Agent = "institution", parts[2]
		case parts[1] == "topics":
			browse, f.Topic = "topic", parts[2]
		}
		found := false
		for _, option := range options {
			if option.Kind == browse && (option.ID == f.Agent || option.ID == f.Topic) {
				heading = option.Name + " · " + heading
				found = true
				break
			}
		}
		if !found && parts[0] == "scholars" {
			profiles, err := s.store.Scholars(r.Context())
			if err != nil {
				s.error(w, r, 503, "Scholar registry unavailable.")
				return
			}
			for _, profile := range profiles {
				if profile.ID == parts[1] {
					heading = profile.Name + " · " + heading
					found = true
					break
				}
			}
		}
		if !found {
			s.error(w, r, 404, "Catalogue identity unavailable.")
			return
		}
		base = r.URL.Path
	}
	if after := values.Get("after"); after != "" {
		f.After, err = strconv.Atoi(after)
	}
	if err != nil || f.Validate() != nil || v.Availability != "" && v.Availability != "local" && v.Availability != "external" {
		s.error(w, r, 400, "Invalid catalogue filters.")
		return
	}
	v.Filter = f
	if v.Availability != "external" {
		v.Cards, err = s.store.Writings(r.Context(), f)
		if err == nil && len(v.Cards) > 0 {
			v.Count = v.Cards[0].Count
			if len(v.Cards) == 21 {
				v.Cards = v.Cards[:20]
				values.Set("after", strconv.Itoa(f.After+20))
				v.Next = base + "?" + values.Encode()
			}
		}
	}
	if err == nil && v.Availability != "local" {
		v.External, err = s.store.ExternalResources(r.Context(), f, "")
	}
	if err != nil {
		s.error(w, r, 503, "Contemporary catalogue unavailable.")
		return
	}
	s.render(w, r, 200, page{Kind: "writings", Title: heading, Writings: v, Synthetic: s.synthetic})
}

func (s *site) writingReader(w http.ResponseWriter, r *http.Request, kind, source, id string, values url.Values) {
	version := values.Get("version")
	printMode := values.Get("print")
	if version != "" && !catalog.ValidID(version) || printMode != "" && printMode != "1" {
		s.error(w, r, 400, "Invalid reader options.")
		return
	}
	d, err := s.store.ReadWriting(r.Context(), kind, source, id, version)
	if errors.Is(err, sql.ErrNoRows) {
		s.error(w, r, 404, "This edition or revision is unavailable.")
		return
	}
	if err != nil {
		s.error(w, r, 503, "Contemporary reader unavailable.")
		return
	}
	v := &writingsView{Reading: &d, Print: printMode == "1"}
	canonical := strings.TrimSuffix(s.cfg.BaseURL, "/") + d.Path
	citationTitle := d.Title
	for _, part := range d.Parts {
		if part.Role == "title" && !part.CanExport {
			citationTitle = d.Work
		}
	}
	v.Reference = strings.Join([]string{d.Author, citationTitle, d.Locator, canonical}, " · ")
	fields := []string{d.Author, citationTitle, d.Work, d.Edition, d.EditionStatement, d.Locator}
	for _, item := range []struct{ label, value string }{
		{"translator", d.Translator}, {"editor", d.Editor}, {"Gregorian date", d.Metadata.Gregorian},
		{"Hijri date", d.Metadata.Hijri}, {"source date", d.Metadata.DateLabel},
		{"fatwa number", d.Metadata.Number}, {"source", d.SourceID}, {"upstream revision", d.UpstreamVersion}, {"version", d.Version},
	} {
		if item.value != "" {
			fields = append(fields, item.label+" "+item.value)
		}
	}
	if catalog.SafeURL(d.SourceURL) {
		fields = append(fields, d.SourceURL)
	}
	fields = append(fields, canonical)
	v.Citation = strings.Join(fields, " · ")
	var copyParts []string
	var visible, exportable int
	for _, part := range d.Parts {
		v.HasQuestion = v.HasQuestion || part.Role == "question"
		if part.Role == "title" {
			continue
		}
		visible++
		if part.CanExport {
			exportable++
			if part.Role == "question" || part.Role == "answer" || part.Role == "body" {
				copyParts = append(copyParts, part.Original)
			}
		}
	}
	v.CanPrint = visible > 0 && visible == exportable
	if v.CanPrint {
		v.PrintURL = d.Path + "&print=1"
		v.FullCopy = strings.Join(copyParts, "\n\n") + "\n\n" + v.Citation
	}
	if v.Print && !v.CanPrint {
		s.error(w, r, 403, "This revision is unavailable for printing.")
		return
	}
	if v.Print {
		for _, part := range d.Parts {
			if part.Role == "title" && !part.CanExport {
				d.Title = d.Work
			}
		}
	}
	s.render(w, r, 200, page{Kind: "writing", Title: d.Title, Writings: v, Synthetic: s.synthetic})
}

func fatwaNumber(raw string) (string, bool) {
	raw = strings.TrimSpace(search.Normalize(raw))
	for _, prefix := range []string{"fatwa ", "فتوى رقم ", "فتوى "} {
		if n, ok := strings.CutPrefix(raw, prefix); ok && strings.ContainsAny(n, "0123456789") && len(n) <= 120 {
			return n, true
		}
	}
	return "", false
}
