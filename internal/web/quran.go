// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/web/quran.go

package web

import (
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/lex0de/shiapedia/internal/catalog"
	"github.com/lex0de/shiapedia/internal/citation"
	"github.com/lex0de/shiapedia/internal/quran"
	"github.com/lex0de/shiapedia/internal/search"
	"github.com/lex0de/shiapedia/internal/store"
)

type quranPanel struct {
	Label         string
	Text          *store.QuranText
	SourceDetails bool
}
type quranVerseView struct {
	Number int
	Link   string
	Panels []quranPanel
}
type copyField struct{ ID, Label, Value string }
type quranView struct {
	Surahs                                                                 []quran.Surah
	Surah                                                                  quran.Surah
	Editions                                                               []store.QuranEdition
	Rows                                                                   []quranVerseView
	Copies                                                                 []copyField
	Selections                                                             map[string]string
	Mode, ArabicSize, EnglishSize, Previous, Next, Whole, PrintURL, Filter string
	First, Last                                                            int
	Print, HasContent                                                      bool
}

var quranRoles = []string{"arabic", "transliteration", "translation"}
var roleLabels = map[string]string{"arabic": "Arabic text (Uthmani Hafs)", "translation": "Translation of the meanings (see selected translator and edition)", "transliteration": "Latin transliteration (reading aid)"}

func (s *site) quranRoute(w http.ResponseWriter, r *http.Request) {
	metadata, err := quran.Catalogue()
	if err != nil {
		s.error(w, r, 500, "Quran metadata could not be loaded.")
		return
	}
	values, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		s.error(w, r, 400, "Invalid Quran options.")
		return
	}
	for _, v := range values {
		if len(v) != 1 {
			s.error(w, r, 400, "Reading options must not repeat.")
			return
		}
	}
	editions, err := s.store.QuranEditions(r.Context())
	if err != nil {
		s.error(w, r, 503, "The library is unavailable.")
		return
	}
	view := &quranView{Surahs: metadata, Editions: editions, Selections: map[string]string{}, Mode: values.Get("mode"), ArabicSize: values.Get("arabic_size"), EnglishSize: values.Get("english_size"), Filter: values.Get("q")}
	p := page{Kind: "quran-catalogue", Title: "Quran library", Synthetic: s.synthetic, Quran: view}
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) == 1 {
		if len(view.Filter) > 512 {
			s.error(w, r, 400, "Filter is too long.")
			return
		}
		if view.Filter != "" {
			needle := search.Normalize(view.Filter)
			view.Surahs = nil
			for _, surah := range metadata {
				if strings.Contains(search.Normalize(surah.Arabic+" "+surah.Latin+" "+surah.English+" "+fmt.Sprint(surah.Number)), needle) {
					view.Surahs = append(view.Surahs, surah)
				}
			}
		}
		s.render(w, r, 200, p)
		return
	}
	if len(parts) < 2 || len(parts) > 3 {
		s.error(w, r, 404, "Quran route unavailable.")
		return
	}
	surah, e := strconv.Atoi(search.Normalize(parts[1]))
	if e != nil || surah < 1 || surah > 114 {
		s.error(w, r, 404, "Surah must be between 1 and 114.")
		return
	}
	view.Surah = metadata[surah-1]
	view.First, view.Last = 1, view.Surah.Count
	if len(parts) == 3 {
		ayah, e := strconv.Atoi(search.Normalize(parts[2]))
		if e != nil || ayah < 1 || ayah > view.Last {
			s.error(w, r, 404, "Ayah outside this surah.")
			return
		}
		view.First, view.Last = ayah, ayah
	}
	if values.Get("jump") != "" {
		reference, _, err := quran.Resolve(fmt.Sprintf("%d:%s", surah, values.Get("jump")))
		if err != nil {
			s.error(w, r, 400, err.Error())
			return
		}
		values.Del("jump")
		target := reference.Path()
		if len(values) > 0 {
			target += "?" + values.Encode()
		}
		http.Redirect(w, r, target, 303)
		return
	}
	for _, item := range []struct {
		key    string
		target *int
	}{{"from", &view.First}, {"to", &view.Last}, {"end", &view.Last}} {
		if value := values.Get(item.key); value != "" {
			n, e := strconv.Atoi(search.Normalize(value))
			if e != nil {
				s.error(w, r, 400, "Invalid ayah range.")
				return
			}
			*item.target = n
		}
	}
	if view.First < 1 || view.Last < view.First || view.Last > view.Surah.Count {
		s.error(w, r, 400, "Ayah range outside this surah.")
		return
	}
	if view.Mode == "" {
		view.Mode = "ar-en"
	}
	wanted, ok := readingRoles(view.Mode)
	if !ok {
		s.error(w, r, 400, "Unknown reading mode.")
		return
	}
	for _, size := range []*string{&view.ArabicSize, &view.EnglishSize} {
		if *size == "" {
			*size = "medium"
		}
		if *size != "small" && *size != "medium" && *size != "large" && *size != "extra" {
			s.error(w, r, 400, "Unknown reading size.")
			return
		}
	}
	view.Print = values.Get("print") == "1"
	if values.Get("print") != "" && !view.Print {
		s.error(w, r, 400, "Invalid print option.")
		return
	}
	selected := map[string]store.QuranEdition{}
	for _, e := range editions {
		if _, ok := selected[e.Role]; !ok || e.Role == "translation" && s.preferredQuranTranslation(e) {
			selected[e.Role] = e
		}
	}
	for _, role := range quranRoles {
		value := values.Get(role)
		if value == "" {
			continue
		}
		id, release, hasRelease := strings.Cut(value, "@")
		var candidate store.QuranEdition
		found := false
		if hasRelease {
			candidate, err = s.store.QuranEditionSelection(r.Context(), id, release)
			found = err == nil
		} else {
			for _, e := range editions {
				if e.ID == id {
					candidate = e
					found = true
					break
				}
			}
		}
		if !found || candidate.Role != role {
			s.error(w, r, 404, "Requested edition/release is unavailable under its current permissions.")
			return
		}
		selected[role] = candidate
	}
	if id := values.Get("edition"); id != "" {
		candidate, err := s.store.QuranEditionSelection(r.Context(), id, values.Get("release"))
		if err != nil {
			s.error(w, r, 404, "Requested immutable edition release is unavailable.")
			return
		}
		selected = map[string]store.QuranEdition{candidate.Role: candidate}
		if values.Get("mode") == "" {
			view.Mode = map[string]string{"arabic": "ar", "translation": "en", "transliteration": "tr"}[candidate.Role]
			wanted, _ = readingRoles(view.Mode)
		}
	}
	pinned := url.Values{"mode": {view.Mode}, "arabic_size": {view.ArabicSize}, "english_size": {view.EnglishSize}}
	for role, e := range selected {
		view.Selections[role] = e.ID + "@" + e.ReleaseID
		pinned.Set(role, view.Selections[role])
		found := false
		for _, known := range view.Editions {
			found = found || known.ID == e.ID && known.ReleaseID == e.ReleaseID
		}
		if !found {
			view.Editions = append(view.Editions, e)
		}
	}
	byVerse := map[int]map[string]store.QuranText{}
	var citations []string
	quotes := map[string][]string{}
	exportAll := true
	for _, role := range quranRoles {
		if !wanted[role] {
			continue
		}
		e, available := selected[role]
		if !available {
			exportAll = false
			continue
		}
		texts, err := s.store.QuranRead(r.Context(), surah, view.First, view.Last, e.ID, e.ReleaseID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				s.error(w, r, 404, "The selected release is unavailable.")
			} else {
				s.error(w, r, 503, "Quran reader unavailable.")
			}
			return
		}
		for _, text := range texts {
			text.VerifiedAt, text.ValidUntil = e.VerifiedAt, e.ValidUntil
			if view.Print && !text.CanExport {
				s.error(w, r, 403, "Printing this edition is not permitted.")
				return
			}
			if byVerse[text.Ayah] == nil {
				byVerse[text.Ayah] = map[string]store.QuranText{}
			}
			byVerse[text.Ayah][role] = text
			if !text.CanExport {
				exportAll = false
			}
			if text.CanExport {
				var fields []string
				fields = append(fields, fmt.Sprintf("%d:%d", surah, text.Ayah))
				if text.Header != "" {
					fields = append(fields, text.Header)
				}
				for _, passage := range text.Passages {
					fields = append(fields, passage.Original)
				}
				quotes[role] = append(quotes[role], strings.Join(fields, "\n\n"))
			}
		}
		first := texts[0]
		ref := citation.Quran(s.cfg.BaseURL, view.Surah.Latin, surah, view.First, view.Last, e.ID, e.Version, e.ReleaseID, e.SourceID, role, first.Translators)
		if catalog.SafeURL(first.SourceURL) {
			ref += " Original provider: " + first.SourceURL + "."
		}
		citations = append(citations, ref)
		if len(quotes[role]) == len(texts) {
			view.Copies = append(view.Copies, copyField{ID: "copy-" + role, Label: "Copy " + roleLabels[role], Value: strings.Join(quotes[role], "\n\n") + "\n\n" + first.Notice + "\n\n" + first.FrontMatter + "\n\n" + ref})
		}
		view.HasContent = true
	}
	printedDetails := make(map[[8]string]bool)
	for ayah := view.First; ayah <= view.Last; ayah++ {
		row := quranVerseView{Number: ayah, Link: fmt.Sprintf("/quran/%d/%d?%s", surah, ayah, pinned.Encode())}
		for _, role := range quranRoles {
			if !wanted[role] {
				continue
			}
			panel := quranPanel{Label: roleLabels[role]}
			if text, ok := byVerse[ayah][role]; ok {
				copy := text
				panel.Text = &copy
				// Repeated edition notices print once only when every field is
				// identical. Verse text, notes, locators and URLs remain separate.
				key := [8]string{text.EditionID, text.Translators, text.Title, text.Version, text.ReleaseID, text.Conventions, text.Notice, text.FrontMatter}
				panel.SourceDetails = !printedDetails[key]
				printedDetails[key] = true
			}
			row.Panels = append(row.Panels, panel)
		}
		view.Rows = append(view.Rows, row)
	}
	reference := fmt.Sprintf("Quran, %s %d:%d", view.Surah.Latin, surah, view.First)
	if view.Last != view.First {
		reference += fmt.Sprintf("-%d", view.Last)
	}
	refValues := url.Values{}
	for key, value := range pinned {
		refValues[key] = value
	}
	if view.First != view.Last {
		refValues.Set("end", fmt.Sprint(view.Last))
	}
	view.Copies = append(view.Copies, copyField{ID: "copy-reference", Label: "Reference only", Value: reference + ". " + s.cfg.BaseURL + fmt.Sprintf("/quran/%d/%d?%s", surah, view.First, refValues.Encode())})
	if len(citations) > 0 {
		view.Copies = append(view.Copies, copyField{ID: "copy-full", Label: "Full attributed citation (research / discussion)", Value: strings.Join(citations, "\n\n")})
	}
	if exportAll && len(quotes) > 1 {
		var combined []string
		for _, copy := range view.Copies {
			if copy.ID != "copy-reference" && copy.ID != "copy-full" {
				combined = append(combined, copy.Value)
			}
		}
		view.Copies = append(view.Copies, copyField{ID: "copy-combined", Label: "Combined attributed text", Value: strings.Join(combined, "\n\n")})
	}
	view.Whole = fmt.Sprintf("/quran/%d?%s", surah, pinned.Encode())
	printValues := url.Values{}
	for key, value := range pinned {
		printValues[key] = value
	}
	printValues.Set("from", fmt.Sprint(view.First))
	printValues.Set("to", fmt.Sprint(view.Last))
	printValues.Set("print", "1")
	if exportAll && view.HasContent {
		view.PrintURL = fmt.Sprintf("/quran/%d?%s", surah, printValues.Encode())
	}
	if len(parts) == 3 && view.First == view.Last {
		previousSurah, previousAyah := surah, view.First-1
		if previousAyah == 0 && surah > 1 {
			previousSurah--
			previousAyah = metadata[previousSurah-1].Count
		}
		if previousAyah > 0 {
			view.Previous = fmt.Sprintf("/quran/%d/%d?%s", previousSurah, previousAyah, pinned.Encode())
		}
		nextSurah, nextAyah := surah, view.Last+1
		if nextAyah > view.Surah.Count && surah < 114 {
			nextSurah++
			nextAyah = 1
		}
		if nextSurah <= 114 && nextAyah <= metadata[nextSurah-1].Count {
			view.Next = fmt.Sprintf("/quran/%d/%d?%s", nextSurah, nextAyah, pinned.Encode())
		}
	} else {
		if surah > 1 {
			view.Previous = fmt.Sprintf("/quran/%d?%s", surah-1, pinned.Encode())
		}
		if surah < 114 {
			view.Next = fmt.Sprintf("/quran/%d?%s", surah+1, pinned.Encode())
		}
	}
	p.Kind, p.Title = "quran-reader", fmt.Sprintf("%s %d:%d-%d", view.Surah.Latin, surah, view.First, view.Last)
	s.render(w, r, 200, p)
}

func readingRoles(mode string) (map[string]bool, bool) {
	switch mode {
	case "ar":
		return map[string]bool{"arabic": true}, true
	case "en":
		return map[string]bool{"translation": true}, true
	case "tr":
		return map[string]bool{"transliteration": true}, true
	case "ar-en":
		return map[string]bool{"arabic": true, "translation": true}, true
	case "ar-tr":
		return map[string]bool{"arabic": true, "transliteration": true}, true
	case "all":
		return map[string]bool{"arabic": true, "translation": true, "transliteration": true}, true
	}
	return nil, false
}

func (s *site) preferredQuranTranslation(e store.QuranEdition) bool {
	if e.Language != "en" {
		return false
	}
	for _, src := range s.registry.Sources {
		if src.ID != e.SourceID || src.Tradition != "imami" {
			continue
		}
		for _, translator := range src.Translators {
			if strings.Contains(search.Normalize(translator), "ali quli") {
				return true
			}
		}
	}
	return false
}
