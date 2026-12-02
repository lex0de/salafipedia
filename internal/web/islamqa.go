// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/web/islamqa.go

package web

import (
	"net/http"

	"github.com/lex0de/salafipedia/internal/catalog"
	"github.com/lex0de/salafipedia/internal/store"
)

type islamqaView struct {
	Links                []store.IslamQALink
	Reference, Catalogue bool
	Language, Topic      string
}

func (s *site) islamqaRoute(w http.ResponseWriter, r *http.Request) {
	parts, params, ok := scholarlyParts(r)
	if !ok || len(parts) < 2 || len(parts) > 4 {
		s.error(w, r, 404, "Unknown IslamQA catalogue location.")
		return
	}
	ref := catalog.IslamQAReference{}
	if len(parts) > 2 {
		ref.Language = parts[2]
		if ref.Language != "ar" && ref.Language != "en" {
			s.error(w, r, 404, "Catalogue languages are Arabic and English.")
			return
		}
	}
	if len(parts) > 3 {
		ref.Number = parts[3]
		if !ref.Valid() {
			s.error(w, r, 404, "Unknown answer identifier.")
			return
		}
	}
	topic := params.Get("topic")
	if topic != "" && !catalog.ValidID(topic) {
		s.error(w, r, 400, "Invalid editorial topic identifier.")
		return
	}
	links, err := s.store.IslamQAResults(r.Context(), ref, topic)
	if err != nil {
		s.error(w, r, 503, "IslamQA metadata is temporarily unavailable.")
		return
	}
	if ref.Number != "" && len(links) == 0 {
		s.error(w, r, 404, "This answer reference has no verified local catalogue entry.")
		return
	}
	s.render(w, r, 200, page{Kind: "islamqa", Title: "IslamQA.info catalogue", Synthetic: s.synthetic,
		IslamQA: &islamqaView{Links: links, Catalogue: ref.Number == "", Language: ref.Language, Topic: topic}})
}
