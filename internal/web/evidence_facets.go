// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/web/evidence_facets.go

package web

import (
	"encoding/json"
	"maps"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/lex0de/salafipedia/internal/search"
)

type evidenceFacet struct {
	Label   string
	Options []evidenceOption
}

type evidenceOption struct {
	Label, Path string
	Count       int
}

func evidenceFacets(cards []evidenceCard, external []externalEvidence, values url.Values, path string) []evidenceFacet {
	type tally struct {
		label string
		count int
	}
	counts := map[string]map[string]tally{}
	add := func(key, value, label string) {
		if value == "" {
			return
		}
		if counts[key] == nil {
			counts[key] = map[string]tally{}
		}
		n := counts[key][value]
		n.label = label
		n.count++
		counts[key][value] = n
	}
	for _, card := range cards {
		add("corpus", card.Kind, corpusLabel(card.Kind))
		add("availability", "local", "Local")
		add("language", card.Language, card.Language)
		add("edition", card.EditionID, card.Edition)
		add("source", card.SourceID, card.SourceID)
		add("work", card.WorkID, card.Work)
		add("collection", card.CollectionID, card.CollectionID)
		add("match", strconv.Itoa(card.MatchTier), search.TierLabel(card.MatchTier))
		var assertions []struct{ Scholar, Grade string }
		if json.Unmarshal([]byte(card.GradingFacets), &assertions) == nil {
			seen := map[string]bool{}
			for _, a := range assertions {
				key := a.Scholar + "\x00" + a.Grade
				if !seen[a.Scholar] {
					add("scholar", a.Scholar, a.Scholar)
					seen[a.Scholar] = true
				}
				if !seen[key] {
					add("grade", key, a.Scholar+" · "+a.Grade)
					seen[key] = true
				}
			}
		}
		for id := range strings.SplitSeq(card.AuthorIDs, ",") {
			label := card.Author
			if label == "" || strings.Contains(card.AuthorIDs, ",") {
				label = id
			}
			add("author", id, label)
		}
		for id := range strings.SplitSeq(card.Institutions, ",") {
			add("institution", id, id)
		}
		topics := map[string]bool{}
		for tag := range strings.SplitSeq(card.Classifications, ",") {
			if id, _, ok := strings.Cut(tag, "|"); ok && !topics[id] {
				topics[id] = true
				add("subject", id, topicLabel(id))
			}
		}
	}
	for _, item := range external {
		add("availability", "external", "External metadata")
		kind := item.Kind
		if kind == "catalogue" || kind == "lesson" {
			kind = "article"
		}
		add("corpus", kind, corpusLabel(kind))
		add("language", item.Language, item.Language)
		add("source", item.Source, item.Source)
		add("subject", item.Topic, topicLabel(item.Topic))
		add("match", strconv.Itoa(item.Tier), item.Match)
	}
	var facets []evidenceFacet
	for _, f := range []struct{ key, label string }{
		{"corpus", "Corpus"}, {"author", "Author"}, {"institution", "Institution"}, {"work", "Work"}, {"collection", "Collection"},
		{"edition", "Edition"}, {"subject", "Topic"}, {"language", "Language"}, {"source", "Source"}, {"match", "Match type"}, {"availability", "Availability"}, {"scholar", "Grading scholar"}, {"grade", "Attributed grade"},
	} {
		if len(counts[f.key]) == 0 {
			continue
		}
		row := evidenceFacet{Label: f.label}
		for _, key := range slices.Sorted(maps.Keys(counts[f.key])) {
			t := counts[f.key][key]
			href := ""
			next := maps.Clone(values)
			next.Del("cursor")
			switch f.key {
			case "grade":
				scholar, grade, _ := strings.Cut(key, "\x00")
				next.Set("scholar", scholar)
				next.Set("grade", grade)
			case "scholar":
				next.Del("grade")
				next.Set("scholar", key)
			case "match":
				keys := map[string]string{"1": "exact", "2": "phrase", "3": "terms", "4": "alias"}
				if keys[key] != "" {
					next.Set("match", keys[key])
				}
			default:
				next.Set(f.key, key)
			}
			if f.key != "match" || key != "5" {
				href = path + "?" + next.Encode()
			}
			row.Options = append(row.Options, evidenceOption{t.label, href, t.count})
		}
		facets = append(facets, row)
	}
	return facets
}

func corpusLabel(id string) string {
	for _, c := range corpusOptions {
		if c.ID == id {
			return c.Label
		}
	}
	return id
}

func topicLabel(id string) string {
	for _, t := range researchTopics {
		if t.ID == id {
			return t.Title
		}
	}
	return id
}
