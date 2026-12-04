# Salafipedia source audit

Updated 2026-12-03. Registry revision 8 preserves the previous 47 records and adds 16 scoped foundational edition records. Both Quran editions and Wasitiyyah are published in the canonical library. Seven additional Arabic texts have private staged reports. Two English PDFs and the Arabic Tadmuriyyah original are retained separately. Earlier source audits remain dated evidence. [Foundational acquisition](FOUNDATIONAL-WORKS.md) · [Coverage and rights matrix](CORPUS-COVERAGE.md) · [Production state](PRODUCTION-LIBRARY.md)

## Contents

- [Evidence and status rules](#evidence-and-status-rules)
- [Recommended source order](#recommended-source-order)
- [Quran and transliteration](#quran-and-transliteration)
- [Hadith](#hadith)
- [Duas and adhkar](#duas-and-adhkar)
- [Fatawa and scholarly websites](#fatawa-and-scholarly-websites)
- [Books and text corpora](#books-and-text-corpora)
- [Additional resources](#additional-resources)
- [Permission decisions](#permission-decisions)
- [Versioned manifest proposal](#versioned-manifest-proposal)
- [Import qualification and outstanding work](#import-qualification-and-outstanding-work)
- [M0 qualification record](#m0-qualification-record)

## Evidence and status rules

The root `AGENTS.md`, `CODEX-PLAN.md` and `SOURCE-CANDIDATES.md` were read in full. This audit covers every named seed candidate, plus additional resources discovered through primary documentation. Research used public documentation, repository metadata, small records and directory listings. No complete corpus was downloaded, application parser run, API key requested, publisher contacted or upstream code executed.

Verified observations below are narrower than upstream claims. A repository description or download counter does not establish completeness, authenticity or rights. An API returning a record does not establish that the record agrees with its printed edition. Except for the specific metadata and schema observations listed below, independent text comparison remains outstanding. No proposed dataset has passed production admission.

| Status        | Meaning                                                                                                                                           |
| ------------- | ------------------------------------------------------------------------------------------------------------------------------------------------- |
| `approved`    | Evidence covers the stated uses and exact edition; owner has accepted the entry and its validation report.                                        |
| `conditional` | A plausible grant or usable technical source exists, with named conditions or validation still outstanding. Disabled until those conditions pass. |
| `unknown`     | Rights, identity, format or coverage could not be established. No full-text admission.                                                            |
| `link-only`   | Local catalogue of approved factual metadata and external links; no imported body, excerpt, answer or full-text index.                            |
| `rejected`    | Unsuitable for the stated use in this plan. Reconsider only with new evidence.                                                                    |

No entry is marked `approved` in this proposed registry. Permission decisions concern fetch, local storage, indexing, display, export and redistribution separately. A code licence applies only to material the licensor can license. Software remains ISC; third-party texts retain their own terms. Owner approval cannot replace permission from the rights holder.

For websites without an immutable release, the exact revision is **unversioned, reviewed 2026-11-30**, unless a version is specified. A future approved acquisition must save an artifact SHA-256, retrieval time, relevant terms evidence and parser version. No checksums are fabricated here. Unknown sizes are deliberately unestimated. Git repository sizes include history and are not corpus download sizes.

## Recommended source order

| Corpus                       | Preferred route                                          | Fallback                                         | Present blocker                                                                                         |
| ---------------------------- | -------------------------------------------------------- | ------------------------------------------------ | ------------------------------------------------------------------------------------------------------- |
| Uthmani Hafs Arabic          | Tanzil official TXT/XML                                  | Separately cleared official Hafs export          | Approve exact release, search representation and rendering; validate all verse keys.                    |
| Hilali-Khan meanings         | QuranEnc official versioned CSV or surah JSON            | Authorized publisher copy                        | Complete notes/edition comparison and owner acceptance of update conditions.                            |
| Latin transliteration        | A named, reviewed edition from Tanzil or its publisher   | Another permission-backed human-reviewed edition | No complete attributed edition cleared. Current risan generated editions fail the default quality gate. |
| Six hadith collections       | Sunnah.com authorized API or publisher export            | Edition-cleared fawazahmed0 JSON                 | Access, translation rights, coverage and numbering crosswalks remain unresolved.                        |
| Selected hadith explanations | HadeethEnc official API                                  | Cleared official local export                    | Confirm current endpoint contract and platform policy authority. This is not the six collections.       |
| Hisn al-Muslim               | Publisher-backed IslamHouse edition/export               | Cleared JSON derivative after edition comparison | JSON candidates lack sufficient source references and rights evidence.                                  |
| Books                        | Selected OpenITI Arabic versions and IslamHouse editions | Authorized local files                           | Work-by-work rights, edition identification and text review.                                            |
| Fatawa                       | Primary scholar/institution sources with permission      | Approved factual link catalogue                  | No general mirroring grant verified for the named scholar websites.                                     |
| IslamQA.info                 | Link catalogue                                           | Permission-backed local/API adapter later        | Section 10 requires prior consent for repurposing downloaded content.                                   |

The source target and the deliverable coverage must stay separate. Rights delays do not authorize silently substituting another translation, a selected hadith anthology or an incomplete book for a required corpus.

## Quran and transliteration

### Q1. Tanzil Arabic

- Upstream: [official download](https://tanzil.net/download/), [download release information](https://tanzil.net/pub/download/index.php), [text terms](https://tanzil.net/docs/Text_License). Observed published release: **1.1, February 2021**. Provider: Tanzil Project; choose Uthmani Hafs explicitly. TXT/XML are suitable for `bufio` or `encoding/xml` in Go.
- Rights: the page names CC BY 3.0 and additional verbatim-use requirements. It permits application display and copying, requires Tanzil attribution, a source link and its notice, and prohibits changing the text. Preserve the notice outside verse bodies as well as in permitted exports. Do not treat this as permission for Tanzil translations.
- Status: `conditional`. Preserve source bytes; any search-only normalization must be documented as an internal representation, never a replacement edition. Obtain clarification if the intended derived/exported representation exceeds the grant. No normalized text export by default.
- Coverage: advertised complete Quran; not counted in this audit. Before admission check 114 surahs, all 6,236 numbered Hafs ayat, per-surah counts, unique verse keys, basmalah conventions and source text hashes. Never remove a basmalah string by heuristic. Artifact byte size and SHA-256 await authorized acquisition.

### Q2. QuranEnc Hilali-Khan

- Upstream: [edition page and embedded conditions](https://quranenc.com/en/browse/english_hilali_khan), [API documentation](https://quranenc.com/en/home/api/), [English edition inventory](https://quranenc.com/api/v1/translations/list/en). Provider: QuranEnc. Translators returned by the API: Taqi-ud-Din al-Hilali and Muhammad Muhsin Khan. Preserve the edition's own publisher/credit information; the inventory alone does not identify a print edition.
- Observed live version: **1.1.3**, `last_update=1793779302`. The inventory offers [versioned CSV](https://quranenc.com/downloads/csv/english_hilali_khan_v1.1.3-csv.1.csv), reported **1,624,620 bytes**, and [versioned XML](https://quranenc.com/downloads/xml/english_hilali_khan_v1.1.3-xml.1.xml), **2,101,140 bytes**. It also lists SQLite ZIP/direct SQLite; those paths are mutable. These are upstream metadata sizes, not downloaded or verified artifacts.
- The inspected [1:1 API record](https://quranenc.com/api/v1/translation/aya/english_hilali_khan/1/1) has `id`, `sura`, `aya`, `arabic_text`, `translation`, `footnotes`; its footnotes field is empty. This verifies the schema of one record, not note completeness. The documented surah endpoint is `/api/v1/translation/sura/english_hilali_khan/{surah}`. Prefer versioned CSV if it retains all fields; otherwise use bounded per-surah JSON, checking the edition version before and after acquisition.
- Conditions allow unchanged republication with publisher/source credits, version and document information, correction feedback and updates; unsuitable adjacent advertising is forbidden. The separate conditions URL returned HTTP 429; conditions were readable on the edition page. Status: `conditional`, including an explicit offline-update policy decision. Compare 1:1, 1:7, 2:255, note-bearing verses, 9:1, 27:30 and 114:6 against the official reader, then validate every key. Full bracketed explanations and notes are mandatory; no alternative translation is an implicit fallback.

### Q3. Mushaf-Learning/quran-translations

[Repository](https://github.com/Mushaf-Learning/quran-translations), inspected commit `40377ccdf6c0eb46cb075f7d21946528eb5f90cb`. [Pinned README](https://github.com/Mushaf-Learning/quran-translations/blob/40377ccdf6c0eb46cb075f7d21946528eb5f90cb/README.md) lists `en.hilali` and `en.transliteration`, JSON/XML/TXT layouts and Tanzil provenance. The root listing includes an index and download scripts. The advertised language and verse counts were not independently checked.

The current README explicitly distinguishes MIT scripts from translation rights and retracts an earlier blanket MIT claim. Status: `unknown` for ingestion; useful discovery index only. Fetch an exact cleared edition from its original provider instead of trusting a redistributed copy. Do not run its scripts or import generated SQL. A Go adapter would stream the edition's own keyed JSON/XML, retaining translator, revision and notices. Author/rights of `en.transliteration` remain unresolved.

### Q4. risan/quran-json

[Repository](https://github.com/risan/quran-json), commit `6523a9ad3b73bb7e8cb3a9cdf0ea774b8bab3123`; [pinned README](https://github.com/risan/quran-json/blob/6523a9ad3b73bb7e8cb3a9cdf0ea774b8bab3123/README.md). Current published layout includes `/manifest.json`, `/translations/index.json`, `/transliteration/index.json`, `/meta/sources.json`, `/meta/qa.json` and per-chapter JSON. These endpoint descriptions were inspected; a complete emitted manifest was not independently audited.

The README describes three project-generated transliterations, `id-skb`, `en` and `en-simple`, derived from Kemenag text and not reviewed by a qualified reader. Status: `rejected` as the default verified transliteration. The repository's CC BY-SA 4.0 label does not remove underlying source conditions. Other Arabic/translation editions are `conditional` discovery candidates only. Pin each source snapshot; inspect correction history and underlying notices. The legacy `v3.1.2` package is a separate revision requiring its own audit, not a presumed safe fallback. Never align arrays by position as in the quick-start example.

### Q5. Tanzil transliteration

[Translation catalogue and terms](https://tanzil.net/trans/): UTF-8 exports and a separate noncommercial-use policy, with translator/publisher permission needed for other uses. The page also restricts republication of its translation list. Do not copy that list into Salafipedia.

Status: `unknown` pending exact transliteration authorship, revision, completeness, intended-use rights and qualified review. Arabic text terms are not a blanket grant. Go can parse keyed TXT or XML without an SDK, but the parser must first establish the actual numbering and header conventions. A 6,236-line file alone cannot prove correct alignment or pronunciation. This remains a named M2 blocker.

## Hadith

### H1. fawazahmed0/hadith-api

[Repository](https://github.com/fawazahmed0/hadith-api), commit `df57907be35291c91ad6a6691180e22ca9920784`; [edition inventory](https://github.com/fawazahmed0/hadith-api/blob/df57907be35291c91ad6a6691180e22ca9920784/editions.json), [provenance references](https://github.com/fawazahmed0/hadith-api/blob/df57907be35291c91ad6a6691180e22ca9920784/References.md).

The inspected inventory includes Arabic and English editions for Bukhari, Muslim, Abu Dawud, Tirmidhi, Nasa'i and Ibn Majah, plus Malik and selected forties. It does not establish coverage of every extension collection in the brief. English Bukhari credits Muhsin Khan; Muslim credits Abdul Hamid Siddiqui. Several other edition authors are `Unknown` and `source` values are empty. The `ara-...1` variants are explicitly stripped of diacritics; these cannot replace the preserved Arabic edition.

The small [English Abu Dawud 1035 record](https://github.com/fawazahmed0/hadith-api/blob/df57907be35291c91ad6a6691180e22ca9920784/editions/eng-abudawud/1035.json) contains `hadithnumber`, `arabicnumber`, `text`, `reference.book`, `reference.hadith` and three separate named grades. Their presence is verified; their underlying scholarly references were not independently collated. Keep each grade, including compound terminology, as an assertion. Do not turn the `reference.book` field into a print volume.

Repository licence: Unlicense; content provenance spans multiple sites and publishers. It does not establish translation/grade republication rights. Status: `unknown` for full-text admission, technically promising after clearance. Go can stream `editions/{edition}.json`, recording the pinned commit instead of a moving CDN branch. Validate section ranges, empty/missing records, suffixes, duplicate IDs, Arabic/English crosswalks and grade citations. Actual complete-edition counts and sizes remain unverified. No Node service or CDN is needed locally.

### H2. AhmedBaset/hadith-json

[Repository](https://github.com/AhmedBaset/hadith-json), commit `70b83d6d21995bb32f8d7271cd75501be5a922a7`; [pinned README](https://github.com/AhmedBaset/hadith-json/blob/70b83d6d21995bb32f8d7271cd75501be5a922a7/README.md). It reports **50,884 records across 17 books**, scraped from Sunnah.com, with Arabic and English. This is a maintainer count, not an audited edition total.

Layouts: `db/by_book/` and `db/by_chapter/`; README schema includes `id`, `chapterId`, `bookId`, `arabic`, `english.narrator`, `english.text`. That documented shape does not include named grades or sufficient print-edition/translation metadata. The advertised `types/index.d.ts` fetch returned 404 at the inspected commit; resolve the actual schema before writing an adapter.

The README specifically reports **Musnad Ahmad chapters 8 through 30 missing** from its source. No complete Musnad claim is acceptable. No repository licence file appeared in the inspected root listing. Status: `unknown` for storage/display, `rejected` as evidence of complete collection coverage. Use bounded streaming JSON after rights and schema qualification; do not execute the scraper. Inspect actual source locators instead of assuming numeric dataset IDs equal Sunnah.com IDs.

### H3. Sunnah.com official API

[Developers page](https://sunnah.com/developers), [official repository](https://github.com/sunnah-com/api), commit `8fdbe7afcaa37abaf20e3d507522ce6c347acd2d`; [OpenAPI file](https://github.com/sunnah-com/api/blob/8fdbe7afcaa37abaf20e3d507522ce6c347acd2d/spec.v1.yml).

The site offers a manually checked **portion** of its data and requires a requested API key. Its page says an offline dump may be requested but is not available yet. No authenticated request or permission request was made. The schema documents paginated collection/book/chapter routes and an API-key security scheme. It is an API implementation, not proof of an openly licensed complete corpus.

Status: `conditional` on access, current quotas and explicit storage/index/display/export rights for each translation/edition. Actual accessible collections, record counts and sizes are unknown. Prefer an authorized official export if available later; otherwise stream approved API pages with checkpoints. Keep keys outside URLs/logs where the contract allows. Preserve HTML-derived text, all identifiers and named grades without trusting HTML. Do not deploy upstream Python/MySQL in Salafipedia. A native Go HTTP client is sufficient.

### H4. HadeethEnc

[Official project description](https://hadeethenc.com/en/home/about), [API documentation](https://documenter.getpostman.com/view/5211979/TVev3j7q), [API hub policy](https://github.com/IslamHouse-API/multilingual-quran-hadith-islamic-content-database-api-hub/blob/2d8afef6ad3b994f2e21f06671497157b0b8cf1e/README.md).

It selects frequently used prophetic hadiths and supplies translations and explanations. Arabic/English are present in its language navigation. It is an anthology, not a complete replacement for the six books. The official site links developer documentation, but Postman yielded no readable schema here; the speculative `/api/v1/hadeeths/list/` probe returned 404. That route is **not verified** and must not be built into the plan as working.

Status: `conditional`. The hub explicitly grants offline storage, display and indexing under attribution, preservation and update conditions; establish its authority through an official platform confirmation/link and check record-level exceptions before admission. Discover the current documented endpoint, authentication, pagination and limits at M0/M3. Save actual Arabic and English response versions and explanatory-source credits. Record count, exact content revision, publisher details per record and artifact size remain unknown. Use Go JSON/HTTP once qualified.

## Duas and adhkar

### D1. uthumany/hisn-al-muslim-api

[Repository](https://github.com/uthumany/hisn-al-muslim-api), commit `1bbf6249fbec6d0ed6872e7887f0ad8327438258`; [README](https://github.com/uthumany/hisn-al-muslim-api/blob/1bbf6249fbec6d0ed6872e7887f0ad8327438258/README.md), [metadata](https://github.com/uthumany/hisn-al-muslim-api/blob/1bbf6249fbec6d0ed6872e7887f0ad8327438258/api/v1/meta.json), [item 1](https://github.com/uthumany/hisn-al-muslim-api/blob/1bbf6249fbec6d0ed6872e7887f0ad8327438258/api/v1/items/1.json).

Metadata reports **267 items and 132 chapters**, static API version `v1`. The inspected item has Arabic/English text; `transliteration` and `footnote` are null, while transliteration-like material is under `LANGUAGE_ARABIC_TRANSLATED_TEXT.raw`. Chapter Arabic/title fields are also null. These are actual observed gaps, despite the general feature list. Do not fill these fields from model knowledge or infer source references/repetitions from prose.

The README credits wafaaelmaandy's repository and claims MIT, but the root listing has no licence file. Neither establishes rights over the book/translation. Status: `unknown`; incomplete metadata prevents verified Hisn admission. Stream static chapter/item JSON in Go; compare against an authorized edition, preserving footnotes and source-specific numbering. Do not run Express, copy audio or use placeholder audio timings. `items.json` is documented as only its first page, not the full collection.

### D2. wafaaelmaandy/Hisn-Muslim-Json

[Repository](https://github.com/wafaaelmaandy/Hisn-Muslim-Json), commit `d0dcf9d5736ac3bc73b38fe5015b74c081d00d58`. The inspected root contains only `husn_en.json`, **284,245 bytes** according to GitHub metadata; no README or licence. The repository describes Arabic/English Hisn data. Full content and edition completeness were not downloaded or independently checked.

Status: `unknown`. Require original translator/publisher, rights, reference and repetition coverage. A Go JSON adapter is straightforward only after field-level inspection; this audit does not invent that schema. It is not independent confirmation of D1, which cites it as its source.

### D3. Publisher-backed Hisn edition

The [IslamHouse English books catalogue](https://islamhouse.com/index.php/ar/books/en/1) identifies an English PDF of *Hisn al-Muslim min adhkar al-kitab wa-al-sunnah*, by Sa'id ibn Ali ibn Wahf al-Qahtani, published through the Two Holy Mosques message service. It verifies a discovery route, not the PDF's translator, embedded permission notice, notes or complete text.

Status: `conditional`. Prefer a publisher text/EPUB export or request one. If only PDF exists, defer full-text ingestion until page-aligned extraction and human comparison are approved. Publisher references are more useful than restoring missing references from a derivative JSON. No PDF downloaded in this audit.

## Fatawa and scholarly websites

### F1. IslamQA.info

[Terms](https://islamqa.info/en/terms), unversioned, inspected 2026-11-30. Section 10 reserves content rights and limits redistribution, modification and repurposing without prior consent. The site wording names International Islamic Academy Society; retain the actual terms evidence rather than inferring ownership or contacts from that name. Personal reading does not authorize a full-text research mirror.

Status: `link-only`. Allow owner-written factual catalogue fields, answer ID, verified credited author/institution, language and source URL when permitted. No scraped question, answer, title catalogue, snippet, embedding or cached page body by default. Review metadata permissions separately; do not assume the terms grant bulk metadata scraping. Link-only content is absent from full-text coverage and remains external when offline.

An authorized full-text adapter is deferred, not implemented as a crawler. Any later permission must name allowed acquisition, storage, search, display, export and distribution, with attribution and update/withdrawal conditions. Attribute each answer to its actual credited source; do not assign every answer to one scholar. IslamQA.org is a separate service and is outside this candidate entry.

### F2. ovehbe/islamqa-mcp

[Repository](https://github.com/ovehbe/islamqa-mcp), commit `25c3672ec87c4124c031af88af8f617d7dfa96e9`; [README](https://github.com/ovehbe/islamqa-mcp/blob/25c3672ec87c4124c031af88af8f617d7dfa96e9/README.md). Describes a non-affiliated scraper for roughly 32,000 English/Arabic answers, local JSON/SQLite and external embeddings. Corpus files are described as gitignored, not an included authorized dump.

Status: `rejected` as a content source under current evidence. GPL-3.0-only code does not clear upstream answers. Schema ideas can inform provenance requirements without copying its implementation. Do not execute scripts, obtain embeddings or adopt a required model service. Size and corpus completeness are unknown.

### F3. Hugging Face IslamQA/islamqa

[Dataset card](https://huggingface.co/datasets/IslamQA/islamqa), revision `4d33a08077ea2cebde97f354ec365c1719e26b2b`; repository last modified 2024-09-22. The card describes April 2024 scraped questions, answer embeddings and metadata across multiple languages. It mentions truncated-answer and sentence embeddings. Listed files are two TAR.XZ archives; displayed total is about **1.1 GB**. No archive downloaded. The viewer fails and API `cardData` is null.

Status: `rejected` for full-text admission. No permission from IslamQA.info was established; a Hugging Face namespace is not proof of publisher affiliation. Embeddings cannot reconstruct exact cited answers and are outside the proposed architecture. Actual answer-text coverage/schema are unverified.

### F4. IslamHouse and its API hub

[IslamHouse](https://islamhouse.com/), [v3 documentation](https://documenter.getpostman.com/view/7929737/TzkyMfPc), [hub repository](https://github.com/IslamHouse-API/multilingual-quran-hadith-islamic-content-database-api-hub), commit `2d8afef6ad3b994f2e21f06671497157b0b8cf1e`.

The hub is documentation and policy, not a bulk text database: inspected root has README files and a licence. Its policy expressly covers offline storage, republication, search and indexing, with preserved text/credits/version and updates. MIT covers its technical material separately. It also limits claims of exclusive ownership/new editions and excessive pricing. Confirm official authority and item-level publisher/attachment conditions before applying that grant to a particular book or translation.

Status: `conditional`; strongest official-platform discovery route for multilingual books, articles and fatawa. Site requests sometimes returned 429 and Postman produced no readable endpoint schema. Authentication, quotas, current endpoint contract and attachment formats remain to be established. Do not invent v3 URLs or include API keys from examples. A catalogue item can be HTML text, PDF, EPUB or other attachment, not necessarily searchable text. Prefer metadata followed by selected permitted text attachments, streamed in Go. Validate authors, translators, publishers, item IDs, dates and versions individually.

### F5. Primary scholar and institutional sites

All rows below are proposed discovery entries, not a preapproved scholar registry. Exact revision: unversioned, reviewed 2026-11-30. No official bulk API or blanket full-text grant was verified for these sites. Sizes and complete edition coverage are unknown. Use approved factual links initially; a future HTML/file adapter requires permission, robots/terms checks and a sample edition audit. Do not infer an API from hidden application routes.

| Source                                                         | Observation and provenance limit                                                                                                                                                            | Proposed status |
| -------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------- |
| [Ibn Baz](https://binbaz.org.sa/)                              | Arabic fatawa, book and lesson navigation readable; homepage examples carry collection references. Preserve actual author, question/answer and cited volume/page.                           | `link-only`     |
| [Ibn Uthaymin](https://binothaimeen.net/)                      | Page title identifies the official site; fetched page had no readable body. No text schema/terms verified.                                                                                  | `unknown`       |
| [Permanent Committee / al-Ifta](https://alifta.gov.sa/ar/home) | Seed domain redirects here; response requires JavaScript. Institution, edition and original committee signatories need record-level review.                                                 | `unknown`       |
| [Al-Albani heritage portal](https://www.al-albany.com/)        | Arabic books, audio, transcripts and grading sections readable. Site identifies a heritage portal; legal publisher authority and individual edition rights remain unverified.               | `link-only`     |
| [Salih al-Fawzan](https://www.alfawzan.af.org.sa/)             | Current fetch timed out; indexed pages included a suspended-account response. Canonical operation and rights need rechecking.                                                               | `unknown`       |
| [Muqbil al-Wadi'i](https://muqbel.net/)                        | Arabic book/fatwa/audio routes readable; portal also links warnings about unauthorized print editions. Do not confuse a separate empty MediaWiki subdomain with an authoritative export.    | `link-only`     |
| [Abd al-Muhsin al-Abbad](https://al-abbaad.com/)               | Verification challenge prevented inspection. Do not bypass it. Operator authority, terms and current content remain unverified.                                                             | `unknown`       |
| [Abd al-Razzaq al-Badr](https://al-badr.net/)                  | Books/articles and lessons readable. Site warns against converting his audio lessons into printed books. This is not a general grant for transcription or republication.                    | `link-only`     |
| [al-fatawa.com](https://al-fatawa.com/en/)                     | Multi-scholar aggregator advertises linked sources and AI/smart search. Translation and indexing methodology, source rights and completeness not verified. Not a primary edition authority. | `link-only`     |

For HTML after clearance, use `golang.org/x/net/html`, retain the original permitted artifact and extract reviewed semantic blocks. Display escaped plain text or a small application-owned structure. Never use imported HTML as `template.HTML`. Preserve all footnotes; sanitization must not silently erase scholarly text.

## Books and text corpora

### B1. OpenITI RELEASE

[Release repository](https://github.com/OpenITI/RELEASE), tag **v2025.1.9**, commit `cfc4157a3cf2054c0888f133970a4eaa3e22e58c`; [documentation](https://openiti.org/documentation/). Tag resolution was checked against the public tags API. Use per-work files and metadata, not a multi-gigabyte repository clone.

Provider: Open Islamicate Texts Initiative; largely Arabic, with version URIs identifying digitization provenance. Format: UTF-8 OpenITI mARkdown plus author/work/version metadata. The project states CC BY-NC-SA 4.0 for releases, variable text quality and removal of copyrighted editorial material during annotation. A cleaned transcription therefore may omit a printed edition's footnotes or front matter. Neither release size nor old README statistics establishes current completeness.

Status: `conditional` for selected noncommercial uses after edition and rights review. Cite exact release, URI, underlying edition and annotators where documented; keep notices and applicable share-alike material separate from ISC software. Commercial use needs separate clearance. Preserve explicit volume/page markers and record absent sections. A native Go line parser can handle headers, section markers and page boundaries; use a constrained metadata parser, or a reviewed conversion of metadata into the source manifest. Never treat metadata scalar text as executable YAML or instructions.

Verified file discovery:

| Work/version URI                                   | Evidence                                                                                                                                                                                                                                       | Qualification gap                                                                                                              |
| -------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------ |
| `0728IbnTaymiyya.MajmucFatawa.Shamela0007289-ara1` | [Pinned directory](https://github.com/OpenITI/RELEASE/tree/cfc4157a3cf2054c0888f133970a4eaa3e22e58c/data/0728IbnTaymiyya/0728IbnTaymiyya.MajmucFatawa); file metadata reports 29,192,521 bytes.                                                | Version YAML contains placeholder bibliographic fields. Print edition, volumes, page mapping and completeness not established. |
| `0728IbnTaymiyya.MajmucFatawa.JK000381-ara1`       | Same directory; separate file, 28,662,193 bytes.                                                                                                                                                                                               | Do not merge or treat as interchangeable with the Shamela version.                                                             |
| `0728IbnTaymiyya.CaqidaWasitiyya.JK000359-ara1`    | [Pinned directory](https://github.com/OpenITI/RELEASE/tree/cfc4157a3cf2054c0888f133970a4eaa3e22e58c/data/0728IbnTaymiyya/0728IbnTaymiyya.CaqidaWasitiyya); 48,960 bytes. Version YAML labels it cleaned and says paratext was removed in 2023. | Underlying edition attribution needs verification; disclose removed paratext. It is not a complete facsimile.                  |

These are directory/YAML observations. No full book was downloaded or page-by-page collated. Page sizes are not RAM estimates. For an approved import, stream one selected version, retain the raw transcription and hash segments without modifying its text.

### B2. Shamela and AuthenticIlm/Shamela4_Full_DB

[Shamela](https://shamela.ws/) identifies itself as the official library and exposes Arabic full-text books with edition metadata. Free reading/copying does not establish third-party mirror rights.

[AuthenticIlm dataset](https://huggingface.co/datasets/AuthenticIlm/Shamela4_Full_DB), revision `07554bee488a12955dd5231d08487ae7ce767d1e`, modified 2026-05-19. The card reports an extraction dated 2026-04-26 with **8,589 books**, roughly **7.6 million pages**, and about **19 GB** of text; displayed total is **19.8 GB**. These are publisher/uploader claims, not counted here. Metadata API lists 34,373 files. Paths include per-book `manifest.json`, `book_metadata.json`, `toc.jsonl` and `pages.jsonl`, with cross-corpus metadata offered in JSONL/Parquet.

Status: `unknown`, disabled. The card's MIT badge conflicts with its prose reserving compilation/digitization rights and limiting use to research/personal purposes while respecting editors/publishers. That is insufficient for blanket display/export rights. No corpus downloaded. If an edition is separately cleared, stream its JSONL in Go and preserve page IDs, print-pagination flags and notes. Do not import arbitrary SQLite schemas or execute bundled SQL. Avoid a Parquet dependency by using the offered JSONL. Dataset title does not prove complete coverage of every requested work or edition.

### B3. IbnTaymiyyahMajmu/IbnTaymiyyah

[Repository](https://github.com/IbnTaymiyyahMajmu/IbnTaymiyyah), commit `8c8bbde2f4d8ed24e325bae46a7b349ed49e8807`; [README](https://github.com/IbnTaymiyyahMajmu/IbnTaymiyyah/blob/8c8bbde2f4d8ed24e325bae46a7b349ed49e8807/README.md). Claims OpenITI-derived Arabic *Majmu' al-Fatawa*, Ibn Qasim/King Fahd 1416/1995 edition, 35 text volumes and 16,436 passages, with two further index volumes excluded. Those edition/coverage claims were not independently verified. It describes multilingual retrieval over Arabic, not proof of an English translation of the work.

Status: `unknown` as a text source. Prefer the exact original OpenITI version and separately clear edition rights. The inspected root has no licence file. Generated citation recognition and cross-language retrieval are not scholarly verification. Do not import generated labels, translations or passage citations without source comparison. No need to adopt Python, Streamlit, model embeddings or its architecture.

### B4. Priority work qualification queue

This queue preserves the owner's requested scope. It does not certify authorship, a particular digital edition or its rights. Each row requires title-page/source metadata, editor, publisher, edition date, translator if any, volume structure, print/section locators and permission evidence before enablement. A commentary, abridgement and base text require separate work/edition records.

| Requested author/work group                                                                                       | Evidence available now                                                                                                                                      | Admission work still required                                                                                              |
| ----------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------- |
| Ahmad ibn Hanbal; al-Bukhari                                                                                      | Hadith inventories above; no independent writings pack qualified.                                                                                           | Distinguish collection, narrated creed texts and later commentaries; identify exact editions and transmission attribution. |
| Al-Barbahari, *Sharh al-Sunnah*; Ibn Battah, *al-Ibanah*; al-Lalaka'i, *Sharh usul i'tiqad ahl al-sunnah*         | Requested discovery targets. No exact edition cleared here.                                                                                                 | Verify precise title, attribution, scope of *al-Ibanah* and editor's material.                                             |
| Ibn Qudamah, *Lum'at al-I'tiqad*                                                                                  | Requested discovery target.                                                                                                                                 | Separate base text from explanations and select a permission-backed Arabic/English edition.                                |
| Ibn Taymiyyah, *al-Aqidah al-Wasitiyyah*, *al-Hamawiyyah*, *al-Tadmuriyyah*, *Majmu' al-Fatawa*                   | OpenITI directory verified for Wasitiyyah/Majmu'; other titles remain candidates.                                                                           | Exact edition identities, authentic attribution, volume/page review and independent English rights.                        |
| Ibn al-Qayyim, *I'lam al-Muwaqqi'in*, *Zad al-Ma'ad*                                                              | Requested discovery targets.                                                                                                                                | Identify exact critical edition, editorial content, all volumes and machine-readable provenance.                           |
| Ibn Kathir, tafsir; al-Sa'di, tafsir                                                                              | Quranpedia dump catalogue/official platform discovery routes.                                                                                               | Select exact tafsir/version; distinguish abridgements, base Arabic and translated editions.                                |
| Muhammad ibn Abd al-Wahhab, *Kitab al-Tawhid*, *al-Usul al-Thalathah*, *al-Qawa'id al-Arba'*, *Kashf al-Shubuhat* | [IslamHouse catalogue](https://islamhouse.com/en/books/en/2) confirms a named English Three Fundamental Principles item and publisher.                      | Exact item IDs, translators, complete attachments, rights, and base-text/commentary distinctions for each work.            |
| Al-Albani, *Silsilat al-Ahadith al-Sahihah* and *al-Da'ifah*                                                      | [Heritage portal bibliography](https://www.al-albany.com/books/mualafatuh/index-269) lists weak-hadith series volumes; portal also lists abridged editions. | Exact full titles, complete editions and publisher rights; preserve differing and revised grades.                          |
| Ibn Baz, Ibn Uthaymin, al-Fawzan, Muqbil, al-Abbad, al-Badr, Permanent Committee fatawa/writings                  | Websites assessed above.                                                                                                                                    | Owner-approved scholar registry and individual collection/transcript/translation clearance.                                |

Do not infer universal agreement or use a modern ideological label as a historical authorship fact. Inclusion criteria are defined in [CONTENT_POLICY.md](CONTENT_POLICY.md).

## Additional resources

### A1. Quranpedia official dumps

[API documentation](https://api.quranpedia.net/), [official dumps](https://api.quranpedia.net/dumps?lang=en), [manifest](https://api.quranpedia.net/dumps/manifest.json), [data terms](https://api.quranpedia.net/dumps/LICENSE.md). Provider identifies itself as Quranpedia, operated by OsoulCenter. Observed manifest and licence version: **2026-11-24**; manifest generation time `2026-11-24T03:32:02+00:00`.

It offers versioned JSON/GZIP files and checksums, preferable to API crawling. API policy specifically discourages bulk scraping and directs full-dataset users to dumps; documented limits are 120 requests/minute and 10,000/day. The data terms permit app use and require source/version credits for downloadable dataset republication, with updates through a changes feed. Translations/contemporary works and third-party morphology retain separate rights.

Status: `conditional`, useful Arabic/tafsir fallback after exact file review. Stream gzip with compressed/decompressed limits in Go. Validate selected Hafs numbering, dump checksums and edition page markers. Do not combine other qira'at with Hafs verse numbers. No full dump was downloaded; exact selected-file coverage and sizes await selection. Prefer Tanzil/QuranEnc for the fixed defaults to avoid unnecessary source mixing.

### A2. Quranic Arabic Corpus

[Official download page](https://corpus.quran.com/download/), **version 0.4**, credits Kais Dukes and University of Leeds; maintained by the Quran.com team according to the page. It offers morphological/syntactic annotation based on Tanzil, with a contact-email download step. Terms label GNU GPL and also impose verbatim/notice/source-link requirements. Do not resolve their interaction by assuming generic GPL alone.

Status: `conditional` for later linguistic research, outside MVP. No form submitted or corpus acquired. Source is useful for explicit word/verse identifiers, not a replacement Quran text or authority for automatic religious interpretation. Review complete licence/version and desired use first. Go can parse a cleared structured text export line by line; actual file schema/size were not inspected. No Java API runtime is required.

### A3. Al Quran Cloud

[API](https://alquran.cloud/api), [terms dated 2026-11-13](https://alquran.cloud/terms-and-conditions). The API documents edition, surah and ayah JSON routes. Terms distinguish Quran text use from translation/recitation ownership and recommend contact for full mirroring. Status: `conditional` as a secondary metadata/reference check; not cleared for the default transliteration or every hosted translation. Confirm original edition provenance and mirroring terms. It cannot provide independent corroboration when its text is derived from the same upstream source. No complete API corpus downloaded.

## Permission decisions

Proposed enforcement below is conservative and operation-specific. `C` means grant evidence exists but conditions/admission are outstanding; `U` means evidence unresolved; `B` means blocked for this plan. `L` means only separately approved factual link metadata. None means a source is automatically enabled.

| Source family                              | Fetch body         | Store body       | Index body       | Display body     | Export body              | Redistribute body        |
| ------------------------------------------ | ------------------ | ---------------- | ---------------- | ---------------- | ------------------------ | ------------------------ |
| Tanzil Arabic                              | C                  | C                | C, internal only | C, verbatim      | C, verbatim with notices | C, verbatim with notices |
| QuranEnc Hilali-Khan                       | C                  | C                | C                | C                | C                        | C                        |
| Human-reviewed transliteration candidate   | U                  | U                | U                | U                | U                        | U                        |
| risan unreviewed generated transliteration | B                  | B                | B                | B                | B                        | B                        |
| Hadith JSON mirrors                        | U                  | U                | U                | U                | U                        | U                        |
| Sunnah.com API                             | C, access required | U                | U                | U                | U                        | U                        |
| HadeethEnc / IslamHouse                    | C                  | C                | C                | C                | C                        | C                        |
| Hisn JSON derivatives                      | U                  | U                | U                | U                | U                        | U                        |
| IslamQA.info and scraped derivatives       | B                  | B                | B                | B                | B                        | B                        |
| IslamQA factual link catalogue             | L                  | L                | L, metadata only | L                | L                        | L                        |
| Individual scholar sites                   | U                  | U                | U                | U                | U                        | U                        |
| Selected OpenITI text                      | C, noncommercial   | C, noncommercial | C, noncommercial | C, noncommercial | C, licence review        | C, licence review        |
| Shamela/AuthenticIlm bulk corpus           | U                  | U                | U                | U                | U                        | U                        |
| Quranpedia selected dump                   | C                  | C                | C                | C                | C, source/version        | C, source/version        |

For composite records, the effective grant is the intersection of every applicable artifact, edition, translator and attachment restriction. An explanatory footnote may have different rights from the base text. No grant to index implies a grant to show snippets. No display grant implies downloadable bulk exports. Backup is a storage operation; delivery to another operator can additionally be redistribution.

QuranEnc/platform policies requiring current versions create a real offline-operation tension. Proposed resolution: explicit operator update checks, visible last-verified version, review of diffs, and disable public display/export if the operator cannot meet required currency. No hidden startup requests. The owner must accept this operational condition or obtain a written alternative. Do not silently keep a stale public mirror or overwrite reviewed content.

## Versioned manifest proposal

This is a **synthetic design example**, not an importable approved manifest. `null` means unknown, not permission. Capability values must be `allow`, `deny` or `unknown`; unknown fails closed. An approved record needs non-null revision/hash evidence and an owner decision. Credentials must never appear here.

```json
{
	"schema_version": 1,
	"source_id": "example-hilali-khan",
	"provider": "QuranEnc",
	"original_publisher": null,
	"authors": [],
	"translators": ["Taqi-ud-Din al-Hilali", "Muhammad Muhsin Khan"],
	"content_type": "quran-translation",
	"languages": ["en"],
	"edition_id": "example-hilali-khan-edition",
	"canonical_url": "https://quranenc.com/en/browse/english_hilali_khan",
	"upstream_revision": "1.1.3",
	"format": "csv",
	"artifact_url": "https://quranenc.com/downloads/csv/english_hilali_khan_v1.1.3-csv.1.csv",
	"artifact_sha256": null,
	"artifact_bytes": null,
	"parser_id": "quranenc-csv",
	"parser_version": null,
	"rights": {
		"terms_url": "https://quranenc.com/en/browse/english_hilali_khan",
		"terms_revision": "reviewed-2026-11-30",
		"evidence_sha256": null,
		"capabilities": {
			"fetch": "unknown",
			"store": "unknown",
			"index": "unknown",
			"display": "unknown",
			"export": "unknown",
			"redistribute": "unknown"
		},
		"attribution": "Preserve translator, original publisher, QuranEnc and version credits",
		"conditions": ["verbatim-text", "retain-notes", "version-credit", "required-updates"],
		"permission_record": null
	},
	"reviewed_at": "2026-11-30",
	"reviewer": null,
	"owner_approved_at": null,
	"status": "conditional",
	"enabled": false,
	"coverage": {
		"expected_surahs": 114,
		"expected_numbered_ayat": 6236,
		"observed_records": null,
		"validation_report": null
	}
}
```

Each approved import adds immutable artifact and import-run records, retrieval timestamp, HTTP validator where available, upstream record ID/URL/locator, original text hash, parser version, rights decision and validation report. Distinguish a provider from a translator or author. Store source notices and permissions outside the web root; publish appropriate credits, not private correspondence.

## Import qualification and outstanding work

1. Confirm exact source authority and intended uses. Review current terms, robots rules, access method and item exceptions. No outreach is authorized by this audit.
2. Approve a small fixture and its rights. Compare it with the official edition, including a difficult note/reference case, not just the first record. Independent corroboration must not reuse the same derivative source.
3. Pin the artifact/revision, validate checksum, inspect schema and compute observed counts. Perform full-book/full-edition checks only after acquisition is authorized.
4. Resolve every blocking field: translator, publisher, edition, page/verse/report locators, missing material and rights. Preserve genuine unknowns; exclude an item if its citation would mislead.
5. Run the native Go dry-run and integrity checks defined in [PLAN.md](PLAN.md). Produce a record-level diff for updates; obtain editorial acceptance before promotion.

The owner has approved the selection criteria and initial noncommercial use. Remaining admission decisions are the exact edition shortlist, human-reviewed transliteration path, update obligations and named reviewers. External dependencies are Sunnah.com access/rights, Hisn edition metadata, and any desired IslamQA full-text permission. None blocks the authorized synthetic-data experiments; each blocks claims that the affected corpus is complete.

Planning audit limitations: some sites were rate-limited, challenged, JavaScript-only or unavailable; these were recorded, not bypassed. The initial planning audit ran no Go import, FTS5 experiment, native FreeBSD run, corpus integrity suite or performance benchmark. Subsequent synthetic M1a results are recorded separately in [QUALIFICATION.md](QUALIFICATION.md); no corpus integrity or scholarly accuracy certification follows from them.

## M0 qualification record

The initial [versioned registry](../sources/manifest.json) records 36 candidate entries and remains disabled for body ingestion/network acquisition. Its source statuses are separate from the owner's architecture approval. The two priority hadith provider entries carry independent candidate Arabic/English edition IDs for each of the six collections. No report-number equivalence or common grading authority is inferred. The registry's `complete: false` and null observed counts mean that no complete corpus has been validated.

Fresh checks on 2026-11-30 confirmed QuranEnc's Hilali-Khan API version 1.1.3 and translators, and unchanged inspected Git revisions for fawazahmed0, risan, uthumany and OpenITI. Sunnah.com's developers page still describes a checked subset, key-required access and an unavailable offline dump. No key request, publisher outreach or complete-edition acquisition was performed. Synthetic SQLite qualification results are separate and recorded in [QUALIFICATION.md](QUALIFICATION.md).

### Additional transliteration leads

[Understand Quran Academy's three-page introduction](https://download.understandquran.com/fileadmin/user_upload/vocabulary/transliteration/Introduction%20and%20Transliteration%20Table.pdf), dated 2006-01-19, identifies a word/syllable transliteration compilation. It names Abul Bashar, Tareq Maghrabi, Naseer Imtiaz, Mrs. and Mr. Waseem A. Khan, and Abdulazeez Abdulraheem as compilers, credits AbdulGhafoor Parekh and Aisha Fozia with text contributions, and Samah Abdulazeez with a final check. It describes adapting references including Eliyasee. This supplies human provenance absent from the Tanzil catalogue, but is not independent certification. Its word boxes must be read in right-to-left order while Latin text inside each box reads left-to-right, making naive PDF extraction unsafe.

Status: `conditional` as a lead only. No complete parts were acquired; exact underlying Arabic edition, all 6,236 keyed verses, independent accuracy review and reuse permissions remain unverified. Attempted resources/terms URLs were unavailable. Seek a permission-backed publisher text export before considering reviewed conversion. No artificial reconstruction or automatic box rearrangement is authorized.

[Darussalam US's catalogue entry](https://darussalamus.com/collections/quran-english-transliteration/products/9788190583299) identifies Roman-script transliteration by M. A. H. Eliyasee in a 2014 Saeed International edition, ISBN 9788190583299. This is an edition-identifiable acquisition lead, not evidence of a licensed machine-readable export or independent accuracy review. Status: `unknown`. Verify title-page/copyright evidence, rights and transliteration conventions; the associated Yusuf Ali translation is not a substitute for Hilali-Khan. Do not assign this author's identity to Tanzil's unnamed transliteration without evidence.

### Hisn edition identities

The official catalogue now provides two separately identified leads: [item 2846907](https://islamhouse.com/en/books/2846907/) lists al-Qahtani's Hisn with the Two Holy Mosques message service as publisher and a 2.21 MB PDF attachment; [item 39062](https://islamhouse.com/en/books/39062/) is an older Fortification of the Muslim item dated 2007-07-05. Neither attachment was acquired. Translator identity, complete references/repetitions, Arabic/transliteration inclusion and attachment-specific rights remain unresolved. One attachment date is rendered `2026-16-11`; preserve that source uncertainty rather than guessing its interpretation. Do not merge these items because their work titles refer to Hisn.

### Literature and link-only policy

Noncommercial use is now approved for the project, so selected OpenITI versions can proceed to individual edition qualification under their applicable conditions. The registry names Wasitiyyah JK000359 and Majmu al-Fatawa Shamela0007289 separately, retaining the removed-paratext and placeholder-metadata blockers. This does not approve all OpenITI/Shamela works. IslamHouse attachments and official scholar sites still need exact publisher/translator/edition and rights evidence.

IslamQA.info's registry entry explicitly denies body fetch, storage, indexing, display, export and redistribution; it permits only the separately reviewed factual-link policy described above. Scraped derivatives remain rejected. This encodes the approved policy in M0 metadata; no web catalogue or importer exists at M1a. All production source admission gates remain open, without blocking synthetic infrastructure development.

## M2 acquired Quran sources and follow-up research

On 2026-11-30, the official [Tanzil text licence](https://tanzil.net/docs/Text_License), [download selection](https://tanzil.net/download/), [QuranEnc Hilali-Khan edition and reuse conditions](https://quranenc.com/en/browse/english_hilali_khan) and [official translation inventory](https://quranenc.com/api/v1/translations/list/en) were checked before the relevant body acquisition. The selected versions remain Tanzil Uthmani 1.1 and QuranEnc `english_hilali_khan` 1.1.3. The owner accepted QuranEnc's attribution/update conditions. Original print publisher details remain unknown; no alternative English edition was substituted.

Registry schema 1/revision 2 retains all 36 candidates. Only these two sources now have individually qualified acquisition specifications, exact artifact pins and conditional affirmative capability decisions. `enabled=false`, `owner_admitted=false` and the absence of exact-artifact reviews still prevent publication. Coverage `complete=true` records the observed complete structural keyspace, not human certification of religious accuracy. Source status remains conditional. Every unrelated candidate keeps its previous admission restrictions.

| Source                   | Official artifact                                                                                                                             | Bytes     | Structural result                           |
| ------------------------ | --------------------------------------------------------------------------------------------------------------------------------------------- | --------- | ------------------------------------------- |
| Tanzil Uthmani Hafs 1.1  | [Selected XML export](https://tanzil.net/pub/download/index.php?quranType=uthmani&outType=xml&marks=true&sajdah=true&tatweel=true&agree=true) | 1,541,387 | 114 surahs, 6,236 ayat, 112 source openings |
| Hilali-Khan 1.1.3-csv.1  | [Official versioned CSV](https://quranenc.com/downloads/csv/english_hilali_khan_v1.1.3-csv.1.csv)                                             | 1,624,620 | 114 surahs, 6,236 records, 719 note fields  |

Exact hashes, acquisition times and parser identity are in `sources/manifest.json`; private validation reports and their hashes are identified in [QURAN-VALIDATION.md](QURAN-VALIDATION.md). Each original note field is preserved completely, including multiple numbered footnotes where present. The first CSV row's full transcript/publisher information is also retained. No report or structural check has been attributed to a human reviewer who did not perform it.

Tanzil's [basmalah note](https://tanzil.net/docs/a_note_on_bismillah) documents the additional shadda in surahs 95 and 97. These source variants initially exposed an overstrict validation assumption, which was corrected without editing the acquired text. All 6,236 XML records match the independent official TXT export by explicit key, reconstructing the TXT field from the source-supplied heading plus its documented separator and verse. Twelve selected QuranEnc API records match CSV translation and note fields exactly. These comparisons establish extraction consistency with the providers, not independent scholarly certification.

[Tanzil metadata v1.0](https://tanzil.net/res/text/metadata/quran-data.xml), copyright 2008-2009 Tanzil.info, is marked `cc-by`; its precise licence version is not stated in that file. Only the relevant 114 surah metadata rows are embedded, with source, version, notice and raw artifact digest. Classifications remain provider assertions. Source Quran bodies are outside Git and the public web root.

Capability interpretation is conditional: original text storage, reading, copying and internal indexing operate within the providers' stated app/use terms and attribution conditions. A separate normalized index is an application search aid; it is never displayed or exported as revised religious text. That indexing interpretation is not a separately negotiated grant. No bulk redistribution command exists. QuranEnc's latest-edition condition is enforced with operator checks and a conservative 24-hour application window; the provider does not specify that interval. Expiry/new-version detection suppresses affected reader/search/citation/copy/print paths. This limits extended offline English access and is an explicit policy choice for owner review.

### Transliteration findings

No complete Latin transliteration was acquired or admitted during M2. The data model and keyed parser are exercised with invented test prose only.

- [Tanzil's catalogue](https://tanzil.net/trans/) labels the contributor simply as English Transliteration. Its [change log](https://tanzil.net/trans/log/en.transliteration) describes 6,236 lines in the initial 2010 release and later corrections. It does not identify an independently accountable author/reviewer. The catalogue states noncommercial use and restricts redistribution of its list; do not silently reinterpret that list wording as an unambiguous prohibition or grant for every underlying text. Authorship, complete edition review and precise offline redistribution terms still need clarification. The Arabic CC BY notice must not be applied to the transliteration automatically.
- [Understand Quran's preface](https://download.understandquran.com/fileadmin/user_upload/vocabulary/transliteration/preface.pdf) identifies the previously recorded compilers; it does not establish a complete, keyed and permission-cleared 6,236-verse machine-readable edition. The preface and print/PDF resources are leads, not an admitted corpus. No OCR or LLM reconstruction was performed.
- M. A. H. Eliyasee/Eliasii remains a publisher/edition lead. A named print attribution alone does not establish the right to digitize, index or redistribute a specific complete copy. Exact publisher-backed digital provenance, review and grants remain unresolved.
- [amrayn/quran-text's README](https://github.com/amrayn/quran-text/blob/main/README.md) describes Arabic verse text; its `transliteration` property belongs to surah names. It supplies no full Latin verse transliteration for this requirement. Repository permission does not fill that missing edition.
- [Kristories/quran's README](https://github.com/Kristories/quran/blob/master/README.md) credits Islamic Network and Tanzil as initial providers and lists Muhammet Abay's Turkish transliteration. That catalogue does not establish a human-reviewed, cleared English-oriented Latin edition for Salafipedia. No corpus was downloaded.
- [ousmaan/quran-dataset's README](https://github.com/ousmaan/quran-dataset/blob/main/README.md) states that its safe profile publishes zero transliterations and labels the optional Kemenag romanisation's licence unknown. Its maintainers' review is a useful lead, not the underlying rights holder's grant. It does not meet the permission gate.
- Quran Foundation resource 57 remains insufficiently attributed/cleared for this complete offline use. Existing Quran Foundation API/terms findings above remain applicable; an accessible endpoint is not permission to retain an entire edition.

The owner needs an independently attributed, complete, human-reviewed and affirmatively permitted edition before full M2 content acceptance. No automatic transliteration was generated, no alternative English translation was imported and no unrelated corpus was acquired.

## M3a hadith qualification and QuranEnc policy review

Registry revision 3 adds metadata-only Dorar and OpenITI hadith candidates, for 38 sources. The first two Quran source objects, artifact pins, source conventions and parser `quran-v3` are unchanged. No hadith candidate has affirmative complete acquisition/storage rights plus the edition evidence necessary for M3a acquisition. All remain disabled. See the detailed, linked [source audit](HADITH-VALIDATION.md#source-investigation), measured repository file metadata and owner credential/permission instructions. No derivative body, supplementary collection, publisher contact or credential request was acquired/performed.

Dorar's [official terms](https://dorar.net/index.php/api-services/terms) rule out bulk offline mirroring; no unofficial API was used to evade them. Sunnah.com's official [developer page](https://sunnah.com/developers) requires access approval and describes only partial checked API coverage. HadeethEnc remains a selected anthology. The raw derivative JSON repositories lack individually qualified text/translation/grade grants. OpenITI and IslamHouse still need exact work/edition qualification rather than blanket corpus admission.

The retained QuranEnc provider page `/tmp/salafipedia-m2.lakF0P/quranenc-edition.html` states latest-version updating alongside unchanged content, attribution, version and transcript requirements. It specifies no 24-hour polling/display-expiry interval. A fresh provider page request returned HTTP 429; no bypass or automatic retry was attempted. The current 24-hour expiry remains an application policy, not a claimed provider mandate.

**Proposed policy, not enabled without owner review:** keep explicit operator checks and visible last-successful-check/version information; check before publication, when connectivity resumes and before an operator republishes or exports a previously offline edition; immediately suppress a known superseded version until renewed exact-artifact review/promotion. Failed checks must not be represented as successful or grant a fictional grace period. Obtain provider clarification for prolonged disconnected republication if needed. This would remove an unsupported automatic daily blackout while retaining the duty to update, but the provider's terms do not define an offline exception. Existing fail-closed 24-hour enforcement remains in code until the owner approves an adequately documented operational arrangement. No mandatory provider condition has been removed.

## M3b Hisn edition review

Darussalam's publisher listing illustrates Arabic, transliteration and English, making its matching print issue a comparison lead. Obtain the issue identifier, named English translator and responsible transliteration editor from its title and credits pages. A print purchase or sample page does not grant offline database publication rights. Registry revision 4 records the lead with unknown capabilities. [Darussalam print listing](https://darussalam.pk/products/fortress-of-muslim)

The prior IslamHouse observations for 2846907 and 39062 identify different items. Both item-page checks returned HTTP 429 this time. No attachment was retrieved. The uthumany repository documents derived JSON; wafaaelmaandy identifies a bilingual JSON file. Neither supplies verified edition-level provenance and clearance for all required components. HadeethEnc describes a translated hadith encyclopedia; a topical result there cannot establish the chapter inventory of Hisn. [IslamHouse 2846907](https://islamhouse.com/en/books/2846907/) · [IslamHouse 39062](https://islamhouse.com/en/books/39062/) · [uthumany](https://github.com/uthumany/hisn-al-muslim-api) · [wafaaelmaandy](https://github.com/wafaaelmaandy/Hisn-Muslim-Json) · [HadeethEnc](https://hadeethenc.com/en/home)

The deen2u edition advertises an EPUB/PDF, its own English translation and transliteration, and an inventory of 267 readings in 132 chapters. It describes its ordering as following the fourth Perisai Muslim edition. Matching that inventory does not prove fidelity to a Darussalam or IslamHouse print issue. Project-wide acquisition, storage and republication of the complete layered export have not been cleared. HisnulMuslim.org offers a second-edition English lead; the indexed preface identifies a 23rd Arabic edition. Obtain explicit credits, issue and permission evidence. The khalid-hussain repository explicitly reserves third-party PDF ownership and describes the remaining repository as awaiting a licence. No edition body or supplementary work was acquired. [deen2u edition](https://deen2u.com/hisn-al-muslim/) · [source statement](https://deen2u.com/sources/) · [terms](https://deen2u.com/terms/) · [HisnulMuslim.org](https://hisnulmuslim.org/) · [XML repository](https://github.com/khalid-hussain/hisnulMuslimDB)

For a permission-qualified PDF, keep its original bytes and SHA-256, edition/title pages, physical PDF page index and any distinct printed page label. Extract one page at a time into a private derivative with the converter/version recorded. A reviewer must compare visual Arabic shaping, combining marks, reading order, section boundaries, footnotes, references and counts against each page before forming a JSONL release. Record PDF digest and genuine page locators in the edition conventions and record provenance. Scanned or ambiguous pages need manual comparison. No PDF extraction, OCR or page-level verification has been performed for Hisn.

QuranEnc's public conditions were accessible independently of the rate-limited edition page. They require the latest source version and specify no polling interval. Current enforcement and the outstanding offline-policy decision are in [CONTENT-READINESS.md](CONTENT-READINESS.md). [Official publication conditions](https://quranenc.com/en/home/about/conditions)

## M4a individual classical editions

OpenITI's tags API still identifies **v2025.1.9**, commit `cfc4157a3cf2054c0888f133970a4eaa3e22e58c`, as the newest tag. Pinned work directories confirmed `0728IbnTaymiyya.CaqidaWasitiyya.JK000359-ara1` at 48,960 bytes and the two distinct Majmu files at 29,192,521 and 28,662,193 bytes. A selected Wasitiyyah file was acquired after its version metadata documented removal of modern paratext. The corpus licence supports scoped noncommercial acquisition and use with attribution and share-alike. Site terms also preserve third-party rights. The two Majmu files and the alternate Wasitiyyah versions Sham19Y0018098 and Shamela0022665 stay metadata-only pending edition and editorial-material clearance. [Release](https://github.com/OpenITI/RELEASE/tree/v2025.1.9) · [Licensing and citation](https://openiti.org/documentation/#how-can-i-use-openiti-what-license-is-used) · [Terms](https://openiti.org/docs/Terms%20of%20Use.html)

The official Shamela catalogue remains a source of bibliographic facts. AuthenticIlm's current Hugging Face dataset terms describe research/personal use alongside a software licence badge. Per-book metadata, table-of-contents JSONL and page JSONL are possible inputs after exact rights review. No bulk file or SQL was downloaded or executed. [Shamela](https://shamela.ws/) · [AuthenticIlm](https://huggingface.co/datasets/AuthenticIlm/Shamela4_Full_DB)

IslamHouse item 1880 describes a separate manuscript-reviewed Arabic Wasitiyyah edition credited to Ibn Taymiyyah and reviewer Alwi al-Saqqaf, with DOC and PDF attachments. The platform policy and attachment-specific modern critical material require separate review. Darussalam's English ISBN 9789960899633 identifies a commentary product, with translation credit and a digital grant still to be established. Treat the publisher listings as bibliographic leads. [IslamHouse item 1880](https://islamhouse.com/en/books/1880) · [Darussalam](https://darussalamstore.com/products/sharh-al-aqeedat-il-wasitiyah)

Arabic Collections Online is a university-backed public-domain scan catalogue. No matching 1412 AH title-page and page sequence for this Wasitiyyah artifact was established there. Quranpedia's official dumps terms now show 2026-12-01. Its provision for third-party content means specific tafsir editions still need evaluation of text, scope, edition and rights. No university volume, Quranpedia dump or supplementary work was acquired. [NYU Arabic Collections Online](https://aco.dlib.nyu.edu/about) · [Quranpedia data terms](https://api.quranpedia.net/dumps/LICENSE.md)

## M4b contemporary sources

| Provider or holder | Edition evidence and disposition |
| ------------------ | -------------------------------- |
| Ibn Baz | The official catalogue exposes Q&A and *Majmu' Fatawa wa-Maqalat Mutanawwi'ah*. IslamHouse item 179315 is the Arabic lead; item 402981 describes 30 translated volumes; item 1871 identifies *Al-Durus al-Muhimmah* and is primarily an Arabic item. Credits and page inventories need edition-level checks. The Ibn Baz Foundation claims rights on behalf of his heirs. Catalogue links only. [Official catalogue](https://binbaz.org.sa/majmou-fatawa) · [Arabic collection](https://islamhouse.com/ar/books/179315/) · [English collection](https://islamhouse.com/ar/books/402981/) · [Lessons](https://islamhouse.com/ar/books/1871/) · [Foundation](https://binbazfoundation.sa/) |
| Ibn Uthaymin | The foundation's static catalogue displays an all-rights-reserved notice. Its publishing report identifies the foundation as responsible for issuance. *Majmu' Fatawa wa-Rasa'il*, *Al-Qawl al-Mufid*, the Wasitiyyah commentary, *Al-Sharh al-Mumti'* and *Al-Usul min Ilm al-Usul* remain individual edition leads; no clearance or export established. [Official catalogue](https://binothaimeen.net/static/) · [Foundation](https://foundation.binothaimeen.net/) |
| Permanent Committee and General Presidency | The Presidency documents the committee's role. Keep each collective answer, signatory, original publication and translations separate. The Presidency’s regulations require prior permission for republication and reprinting of its publications, and written permission for journal republication. Its data-sharing policy is a request process. No open-data licence covering the Q&A bodies or versioned snapshot was located. [Committee](https://alifta.gov.sa/ar/fatwa-committee) · [Presidency](https://alifta.gov.sa/ar/about) · [Publication regulations](https://alifta.gov.sa/en/regulations) · [Data sharing](https://alifta.gov.sa/data-sharing) |
| Al-Albani | The attributed portal separates books, articles, recordings, transcriptions and fatawa. *Sifat Salat al-Nabi*, *Ahkam al-Jana'iz*, *Tamam al-Minnah*, *Sahih al-Jami*, the two *Silsilat* collections and *Irwa al-Ghalil* need exact publication, modern editorial/translation rights and machine-readable scope. A portal listing gives no blanket rights. [Author's bibliography portal](https://www.al-albany.com/books/mualafatuh) · [Fatwa recordings](https://www.al-albany.com/videos/fatawa) |
| Salih al-Fawzan | Official scholar site probes did not yield a usable export. The Presidency page identifies him; this is identity evidence only. *Al-Mulakhkhas al-Fiqhi*, *I'anat al-Mustafid* and the *Sharh al-Sunnah* commentary still need edition-specific permissions. [Scholarly site lead](https://www.alfawzan.af.org.sa/) · [Official committee page](https://alifta.gov.sa/ar/fatwa-committee) |
| Muqbil al-Wadi'i | The site presents fatawa and an Arabic *Tuhfat al-Mujib* record; its web posting and an individual publication date do not identify every print version. *Al-Makhraj min al-Fitnah* is still a work lead. No archive reuse grant was established. [Scholar site](https://muqbel.net/) · [Tuhfat record](https://muqbel.net/files.php?file_id=5) |
| Al-Abbad and al-Badr | Al-Abbad's site timed out during this check. Al-Badr has author-site book entries and explicitly prohibits converting recorded lessons into printed books. Some separate works reserve printing rights. Use an authorized existing text, with exact scope; no inferred transcript or converted text rights. [Al-Abbad site lead](https://al-abbaad.com/) · [Al-Badr work entry](https://al-badr.net/ebook/1) · [Recording notice](https://www.al-badr.net/muqolat/7815) |
| Mustafa al-Adawi and Abd al-Salam al-Suhaymi | IslamHouse identifies individual works and editorial roles for al-Adawi. Al-Suhaymi has an official author catalogue; IslamHouse 76198 credits the French Hajj translator/editor separately. No corresponding authorized Arabic/English structured edition was verified. [Al-Adawi author page](https://islamhouse.com/ar/author/385562/) · [Al-Suhaymi site](https://al-suhaimy.com/) · [French edition](https://islamhouse.com/ar/books/76198/) |
| Remaining priority identities | The existing candidate registry retains evidence for Abd Allah al-Sa'd, Sulayman al-Alwan, Abd al-Aziz al-Tarifi, Muhammad ibn Adam al-Ityubi, Abd al-Karim al-Khudayr, Muhammad al-Amin al-Shinqiti and Abd al-Rahman al-Sa'di. No new exact revision or reuse grant was established for their work candidates. Profile approval remains independent. [Scholar evidence](../internal/store/catalogue/scholars.json) |
| Al-Fatawa aggregator | The service labels an AI-assisted search mode and aggregates other providers. It is not a substitute for original question text, named contributor, exact edition or rights from the primary holder. No acquisition. [Aggregator interface](https://al-fatawa.com/) |
| Osoul Center English *The Purity* | A single publisher-distributed 66-page PDF by Abd Ar-Rahman bin Abd Al-Kareem Ash-Sheha qualified for private acquisition and storage. PDF page 7 grants Sunni Muslims free, unchanged reproduction with acknowledgement. PDF page 3 credits Rabwah's 1438H copyright and describes a 156-page print edition, so printed correspondence and complete textual conversion are open. No text admission. [Edition notice](https://d1.islamhouse.com/data/en/ih_books/single3/en-the-purity.pdf#page=7) · [Exact validation records](FATAWA-VALIDATION.md#real-artifact-inspection) |

### IslamHouse API

Rechecked the official hub at commit `2d8afef6ad3b994f2e21f06671497157b0b8cf1e`. The technical MIT licence covers examples and documentation. The separately stated content policy permits offline storage, indexing, redistribution and unchanged display under attribution, update and other conditions. Retain the author, translator, original source, publisher, version, credit and notes. Review edition-specific and third-party restrictions independently. Request an applicable withdrawal/contact policy per edition where the work is not solely controlled by the platform. Do not serve a superseded edition where its terms require updates. [Pinned hub and content conditions](https://github.com/IslamHouse-API/multilingual-quran-hadith-islamic-content-database-api-hub/tree/2d8afef6ad3b994f2e21f06671497157b0b8cf1e)

The documented public v3 JSON routes use `https://api3.islamhouse.com/v3/{documented-public-key}/` and expose `main/get-item/{id}/{lang}/json`, `main/get-item-translations/{id}/{lang}/json`, and paginated catalogue routes for books, articles and fatawa. The author scope documents `main/get-author-items/{id}/{type}/{language}/{source-language}/{page}/{limit}/json`. An official example supplies the public key as a path segment. This does not require obtaining private credentials. The language-metadata-only test returned HTTP 403 from this environment; it did not establish body availability or a limit. The public Postman guide resolved but did not expose readable text here. No numeric rate limit or dependable snapshot/revision contract was verified. Metadata and attachment roles may differ by item. No API body was acquired and no speculative provider adapter was enabled. [Official endpoint reference](https://github.com/islamhouse-dev/islamhouse-api/blob/main/README.md) · [Published v3 examples](https://github.com/IslamHouse-API/multilingual-quran-hadith-islamic-content-database-api-hub/discussions/4) · [Postman guide](https://developers.islamhouse.com/)

## M4c IslamQA.info and production updates

The official IslamQA.info terms and website contact route were rechecked on 2026-12-02. The existing six body-operation denials remain in registry revision 7. The manually authored external seed contains 12 independently verified language entries for eight locators. It checks explicit provider language menus for two demonstrated relationships, without declaring full-text equivalence. No public licensed developer export or supported query parameter contract was verified. [IslamQA source evidence and unsent draft](ISLAMQA-VALIDATION.md)

The local canonical library now has published Tanzil and Hilali-Khan editions and a staged Wasitiyyah artifact already published in a separate archive. The active report hashes, provenance and readiness gates come from the local database. [Verified production state](PRODUCTION-LIBRARY.md#existing-production-state)
