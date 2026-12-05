// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/catalog/editorial.go

package catalog

import "strings"

// EditorialPolicy identifies the owner decision, independently of legal rights.
const EditorialPolicy = "shiapedia-s2-twelver-reference-2026-12-05"

// EditorialClass separates active editions, general providers and retained history.
// Reserved historical identities cannot be reactivated by an old registry snapshot.
func (s Source) EditorialClass() string {
	if s.Synthetic() {
		return "development"
	}
	switch s.ID {
	case "quranenc-hilali-khan":
		return "historical-excluded"
	case "tanzil-latin-transliteration":
		return "historical-excluded"
	case "understandquran-transliteration":
		return "historical-excluded"
	case "eliyasee-publisher-edition":
		return "historical-excluded"
	case "risan-quran-json":
		return "historical-excluded"
	case "mushaf-learning-quran-translations":
		return "historical-excluded"
	case "fawaz-hadith-api":
		return "historical-excluded"
	case "sunnah-official-api":
		return "historical-excluded"
	case "ahmedbaset-hadith-json":
		return "historical-excluded"
	case "hadeethenc-selected":
		return "historical-excluded"
	case "uthumany-hisn-json":
		return "historical-excluded"
	case "wafaa-hisn-json":
		return "historical-excluded"
	case "islamhouse-hisn-2846907":
		return "historical-excluded"
	case "islamhouse-hisn-39062":
		return "historical-excluded"
	case "openiti-wasitiyya-jk":
		return "historical-excluded"
	case "openiti-majmu-shamela":
		return "historical-excluded"
	case "authenticilm-shamela":
		return "historical-excluded"
	case "ibntaymiyyah-retrieval-derivative":
		return "historical-excluded"
	case "islamqa-info-links":
		return "historical-excluded"
	case "islamqa-mcp-derivative":
		return "historical-excluded"
	case "islamqa-huggingface":
		return "historical-excluded"
	case "binbaz":
		return "historical-excluded"
	case "binothaimeen":
		return "historical-excluded"
	case "alifta":
		return "historical-excluded"
	case "albani":
		return "historical-excluded"
	case "fawzan":
		return "historical-excluded"
	case "muqbel":
		return "historical-excluded"
	case "abbaad":
		return "historical-excluded"
	case "badr":
		return "historical-excluded"
	case "al-fatawa-aggregator":
		return "historical-excluded"
	case "dorar-official-hadith-api":
		return "historical-excluded"
	case "openiti-canonical-hadith-candidates":
		return "historical-excluded"
	case "darussalam-hisn-print":
		return "historical-excluded"
	case "openiti-wasitiyyah-jk000359":
		return "historical-excluded"
	case "openiti-wasitiyyah-sham19":
		return "historical-excluded"
	case "openiti-wasitiyyah-shamela":
		return "historical-excluded"
	case "openiti-majmu-jk":
		return "historical-excluded"
	case "islamhouse-wasitiyyah-1880":
		return "historical-excluded"
	case "darussalam-wasitiyyah-9633":
		return "historical-excluded"
	case "suhaymi-official":
		return "historical-excluded"
	case "osoul-purity-en-pdf":
		return "historical-excluded"
	case "openiti-tawhid-jk006870":
		return "historical-excluded"
	case "openiti-usul-jk006872":
		return "historical-excluded"
	case "openiti-qawaid-jk006873":
		return "historical-excluded"
	case "openiti-kashf-jk006871":
		return "historical-excluded"
	case "openiti-lumat-jk000352":
		return "historical-excluded"
	case "openiti-sharh-sunna-jk000752":
		return "historical-excluded"
	case "openiti-hamawiyyah-shamela0018381":
		return "historical-excluded"
	case "openiti-tadmuriyyah-shamela0022666":
		return "historical-excluded"
	case "islamhouse-usul-rowad-en":
		return "historical-excluded"
	case "al-ibaanah-lumat-alarcon-en":
		return "historical-excluded"
	case "dar-al-salam-wasitiyyah-dagher":
		return "historical-excluded"
	case "darussalam-tawhid-en":
		return "historical-excluded"
	case "al-ihsan-kashf-en":
		return "historical-excluded"
	case "al-haneed-sharh-creed-burbank":
		return "historical-excluded"
	case "hamawiyyah-anwar-wright-intro":
		return "historical-excluded"
	case "sm-islamic-tadmuriyyah-en":
		return "historical-excluded"
	case "tanzil-uthmani-hafs":
		return "retained-shared-primary"
	case "islamhouse-library", "shamela-official", "quranpedia-dumps", "quranic-arabic-corpus", "alquran-cloud", "openiti-release":
		return "general-provider"
	}
	if strings.Contains(strings.ToLower(s.URL), "islamqa.info") {
		return "historical-excluded"
	}
	if s.Tradition == "imami" {
		return "active-twelver"
	}
	return "blocked-unclassified"
}

// EditoriallyEligible permits active corpus use, never granting any legal right.
func (s Source) EditoriallyEligible() bool {
	switch s.EditorialClass() {
	case "retained-shared-primary", "active-twelver", "development":
		return true
	}
	return false
}

// CatalogueEligible includes general providers, without admitting their contents.
func (s Source) CatalogueEligible() bool {
	return s.EditoriallyEligible() || s.EditorialClass() == "general-provider"
}
