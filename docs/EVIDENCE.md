> Legacy technical reference carried forward from Salafipedia. Historical measurements and private archive paths below are not new Shiapedia qualification claims. See [Shiapedia validation](VALIDATION.md) and [conversion](CONVERSION.md) for current results and commands. The original version is preserved under `legacy-salafipedia/`.

# Evidence Finder

Start at [Evidence Finder on localhost](http://127.0.0.1:8080/evidence). Enter text in Arabic, English or Latin transliteration, or use an exact reference. Choose one or more corpora and optionally narrow by edition, source, topic, language, scholar, collection, institution or named grader. Selecting a facet applies it to a new search. Counts describe the current results page.

| Try                         | What to expect in the verified production copy |
| --------------------------- | --------------------------------------------- |
| `2:255`, `٢:٢٥٥`, `۲:۲۵۵` | The admitted Arabic and available English edition links for this ayah |
| `112:1-4`                  | Edition-specific reading ranges |
| `Al-Aqidah al-Wasitiyyah`   | Named work and admitted digital edition via the book catalogue |
| `Ibn Taymiyyah`             | The source-backed scholar identity catalogue entry |
| `IslamQA 49030`             | Verified external metadata and provider-linked languages |
| `Sahih al-Bukhari 1`        | A recognized locator with no current admitted match |
| `Majmu al-Fatawa 3/25`      | A recognized locator awaiting a locally verified edition |

Open **Full source context** to reach the same version-specific rights-aware reader used by the corpus. It supplies available surah or chapter context, source notes, named gradings, documented relationships and authorized translation and quotation actions. The **Permanent reference** route binds the immutable version. Bibliographic citations can be copied on Evidence Finder; copying quotations and verified translations is mediated by the relevant reader. A collapsed citation field also supports manual copying with JavaScript disabled.

Use [Research topics on localhost](http://127.0.0.1:8080/topics) to browse the bilingual navigation. Topic pages select existing source classifications and editorial tags and label their origin. A text match does not add a classification or assert a relationship. Some topics have only external resources or no eligible material.

All search and reading queries stay local. The external lane displays factual metadata and verified URLs, including IslamQA answer locators. Opening an original or the provider's own search is a deliberate external navigation. Current coverage and any QuranEnc freshness warning appear on every page. [Search details](SEARCH.md) · [Content admission queue](CONTENT-READINESS.md)

## Attach evidence to a dossier

Copy the stable citation ID or its `/citations/` path from Evidence Finder. Use `dossiers pick` to identify the exact version and passage ordinal, or `dossiers add-evidence` for a guided single attachment to a named dossier section. Review the source context and supply your own rationale and relationship. Published dossiers appear as a distinct editorial result class on Evidence Finder, global search and topic pages. [Authoring commands](DOSSIER-AUTHORING.md)
