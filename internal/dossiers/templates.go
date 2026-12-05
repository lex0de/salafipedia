// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/dossiers/templates.go

package dossiers

import "fmt"

// TemplateAuthor is the placeholder used by private research templates.
const TemplateAuthor = "[Enter your editorial name]"

// Template produces an evidence-free authoring outline for one established research topic.
func Template(slug string) (Input, error) {
	presets := map[string]struct{ title, topic, question string }{
		"imamah-research":             {"Imamah: a source-based research question", "imamah", "Which attributed sources address the defined question, and what context and counterpositions must be examined?"},
		"ghadir-khumm":                {"Ghadir Khumm: sources and interpretations", "imamah", "Which exact reports, editions and attributed interpretations concern the question under investigation?"},
		"hadith-al-thaqalayn":         {"Hadith al-Thaqalayn: reports and interpretation", "hadith-sciences", "How do the identified narrations, wording, grading assertions and scholarly interpretations differ?"},
		"hadith-al-kisa":              {"Hadith al-Kisa: sources and attribution", "hadith-sciences", "Which exact source versions and attribution evidence are available, and what remains unverified?"},
		"succession-after-prophet":    {"Succession after the Prophet: historical research", "imamah", "Which documented sources and competing historical interpretations concern the precisely defined question?"},
		"divine-justice":              {"Divine justice: terminology and sources", "adl", "How do the named sources explain the selected question and qualify their arguments?"},
		"ismah-research":              {"Ismah: scope and attributed explanations", "aqidah", "How do the selected authors define the scope of the term, and which interpretations require comparison?"},
		"occultation-research":        {"The occultation and the Mahdi: source research", "imamah", "Which source-backed historical and theological claims are being examined, with what attribution limits?"},
		"ziyara-research":             {"Ziyarat: sources, attribution and context", "ziyarat", "Which exact devotional editions, narrated circumstances and attributed explanations support further study?"},
		"jafari-jurisprudence":        {"Ja'fari jurisprudence: an attributed ruling question", "fiqh", "Which exact jurist, manual edition, ruling number, conditions and precaution classifications concern this question?"},
		"comparative-theology":        {"Comparative theology: a defined research question", "comparative-theology", "How do accurately attributed positions and counterpositions address the defined question within their original contexts?"},
		"tawhid-terminology":          {"Tawhid and its terminology", "tawhid", "How do the selected editions use and explain the relevant terminology?"},
		"divine-names-and-attributes": {"Divine names and attributes", "aqidah", "Which named sources discuss the defined question about divine names and attributes?"},
		"quran-and-sunnah":            {"The relationship between Quran and Sunnah", "sunnah", "Which sources state the relevant relationship, and what context and qualifications do they give?"},
		"hadith-authority":            {"The authority of hadith", "hadith-sciences", "Which documented arguments address the specified question about the authority of hadith?"},
		"religious-innovation":        {"Religious innovation and its definitions", "religious-innovations", "How do the identified authors define the term in the passages under review?"},
		"following-the-salaf":         {"The meaning and scope of following the Salaf", "manhaj", "How do the cited authors define the practice and its scope?"},
		"scholarly-disagreement":      {"Scholarly disagreement and following a madhhab", "fiqh", "How do the selected authors describe the precise issue and the available interpretations?"},
		"intercession-and-tawassul":   {"Intercession and tawassul", "aqidah", "How do the named sources define the terms and distinguish the cases under discussion?"},
		"hadith-grading":              {"Hadith grading and differing assessments", "hadith-sciences", "Which attributed assessments concern the exact report, edition and numbering scheme?"},
	}
	p, ok := presets[slug]
	if !ok {
		return Input{}, fmt.Errorf("unknown research template %q", slug)
	}
	return Input{Schema: 1, Slug: slug, Title: p.title, Language: "en", Author: TemplateAuthor, Kind: "question",
		Question: p.question, Scope: "[Specify the question, editions and context.]", Limitations: "[Record missing sources, significant counterpositions and unresolved questions.]",
		Topics: []string{p.topic}, Sections: []Section{
			{ID: "background", Kind: "background", Title: "Background and terminology"},
			{ID: "evidence", Kind: "observations", Title: "Sources to assess"},
			{ID: "counterpositions", Kind: "counterpositions", Title: "Counterpositions and coverage"},
		}}, nil
}
