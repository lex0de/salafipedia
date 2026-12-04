// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/web/dossiers.go

package web

import (
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/lex0de/shiapedia/internal/catalog"
	"github.com/lex0de/shiapedia/internal/dossiers"
	"github.com/lex0de/shiapedia/internal/search"
	"github.com/lex0de/shiapedia/internal/store"
)

type dossierView struct {
	Cards          []store.DossierCard
	Read           *store.Dossier
	Filter         store.DossierFilter
	Path, Citation string
	Print          bool
}

func dossierPath(slug string, number int) string {
	path := "/refutations/" + slug
	if number > 0 {
		path += "/revisions/" + strconv.Itoa(number)
	}
	return path
}

func dossierCitation(base string, d store.Dossier) string {
	return fmt.Sprintf("%s. %s. Shiapedia research dossier, revision %d. Reviewed %s. %s%s",
		d.Input.Author, d.Input.Title, d.Number, d.ReviewedAt, strings.TrimSuffix(base, "/"), dossierPath(d.Input.Slug, d.Number))
}

func (s *site) dossierRoute(w http.ResponseWriter, r *http.Request) {
	values, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		s.error(w, r, 400, "Invalid dossier parameters.")
		return
	}
	for key, items := range values {
		if len(items) != 1 || !slices.Contains([]string{"q", "topic", "language", "sort", "page", "print", "mode", "source", "edition", "author", "work", "citation"}, key) {
			s.error(w, r, 400, "Invalid dossier parameters.")
			return
		}
	}
	view := &dossierView{}
	p := page{Kind: "refutations", Title: "Research and Comparative Theology", Dossier: view, Synthetic: s.synthetic}
	if r.URL.Path == "/refutations" {
		view.Filter = store.DossierFilter{Term: values.Get("q"), Mode: values.Get("mode"), Topic: values.Get("topic"), Language: values.Get("language"),
			Sort: values.Get("sort"), Source: values.Get("source"), Edition: values.Get("edition"), Author: values.Get("author"), Work: values.Get("work"), Citation: values.Get("citation")}
		if value := values.Get("page"); value != "" {
			n, err := strconv.Atoi(value)
			if err != nil || n < 1 || n > 101 {
				s.error(w, r, 400, "Invalid dossier page.")
				return
			}
			view.Filter.Offset = (n - 1) * 20
		}
		cards, more, err := s.store.DossierCatalogue(r.Context(), view.Filter)
		if err != nil {
			if errors.Is(err, store.ErrCursor) {
				s.error(w, r, 400, "Invalid dossier filter.")
				return
			}
			s.error(w, r, 503, "Dossier catalogue unavailable.")
			return
		}
		view.Cards = cards
		p.Query = view.Filter.Term
		if more {
			values.Set("page", strconv.Itoa(view.Filter.Offset/20+2))
			p.Next = "/refutations?" + values.Encode()
		}
		s.render(w, r, http.StatusOK, p)
		return
	}
	parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/refutations/"), "/")
	if (len(parts) != 1 && len(parts) != 3) || !dossiers.Slug(parts[0]) {
		s.error(w, r, 404, "This dossier revision is unavailable.")
		return
	}
	number := 0
	if len(parts) == 3 {
		number, err = strconv.Atoi(parts[2])
		if parts[1] != "revisions" || err != nil || number < 1 || strconv.Itoa(number) != parts[2] {
			s.error(w, r, 404, "This dossier revision is unavailable.")
			return
		}
	}
	if len(values) > 1 || len(values) == 1 && values.Get("print") != "1" {
		s.error(w, r, 400, "Use print=1 on a dossier revision.")
		return
	}
	d, err := s.store.Dossier(r.Context(), parts[0], number, true)
	if errors.Is(err, sql.ErrNoRows) {
		s.error(w, r, 404, "This dossier revision is unavailable.")
		return
	}
	if err != nil {
		s.error(w, r, 503, "Dossier reader unavailable.")
		return
	}
	view.Print = values.Get("print") == "1"
	if view.Print && !d.CanPrint {
		s.error(w, r, 403, "Printing is unavailable because the exact evidence or its current export rights require review.")
		return
	}
	view.Read = &d
	view.Path = dossierPath(d.Input.Slug, d.Number)
	view.Citation = dossierCitation(s.cfg.BaseURL, d)
	p.Title = d.Input.Title
	s.render(w, r, http.StatusOK, p)
}

func (s *site) dossierMatches(r *http.Request, q search.Query) ([]store.DossierCard, error) {
	// Filters with no dossier-equivalent meaning must not be silently broadened.
	if q.Scholar != "" || q.Grade != "" || q.Narrator != "" || q.Section != "" || q.Volume != "" || q.Context != "" || q.Book != "" || q.Chapter != "" ||
		q.Field != "" || q.Resource != "" || q.Institution != "" || q.Collection != "" || q.Tier != 0 || q.Language == "ar-Latn" {
		return nil, nil
	}
	f := store.DossierFilter{Term: q.Original, Mode: q.Mode, Topic: q.Subject, Language: q.Language, Source: q.Source, Edition: q.Edition, Work: q.Work, Author: q.Author}
	if id := strings.TrimPrefix(q.Original, "/citations/"); strings.HasPrefix(id, "cite-") && catalog.ValidID(id) {
		f.Citation = id
	}
	rows, _, err := s.store.DossierCatalogue(r.Context(), f)
	return rows, err
}
