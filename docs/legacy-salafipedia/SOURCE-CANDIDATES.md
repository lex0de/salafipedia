# Salafipedia: initial source candidates

Initial discovery: 2026-11-30. This is a research seed, not an approved rights manifest. The listed pages describe available data or services; no complete datasets were downloaded, verified verse by verse or tested with Go. Confirm exact versions, terms and provenance before use. Treat all candidates as pending validation unless specifically cleared by the owner and the documented rights evidence.

| Corpus | Source | Format | Initial assessment |
| --- | --- | --- | --- |
| Quran Arabic | https://tanzil.net/download/ | TXT/XML | Preferred. Verbatim copies with attribution and copyright notice; no alteration of canonical text. See https://tanzil.net/docs/Text_License. |
| Hilali-Khan | https://quranenc.com/en/browse/english_hilali_khan | JSON API, CSV/XML/SQLite where offered | Preferred. API pattern `https://quranenc.com/api/v1/translation/sura/english_hilali_khan/{surah}`. Preserve notes, version and publisher. Review conditions at https://quranenc.com/en/home/about/conditions (direct fetch was rate-limited during discovery). |
| Quran alternatives | https://github.com/Mushaf-Learning/quran-translations | JSON/XML/SQL | README lists `en.hilali` and `en.transliteration`; audit each edition's original permissions. Prefer QuranEnc for Hilali-Khan. |
| Transliteration | https://github.com/risan/quran-json | JSON | Candidate; inspect current edition manifest and underlying transliteration source/terms; repo-level licence is insufficient. |
| Transliteration alternative | https://tanzil.net/trans/ | TXT/other exports | Inspect transliteration edition, authorship and rights separately from Arabic text. |
| Hadith | https://github.com/fawazahmed0/hadith-api | JSON, multilingual editions | Strong technical candidate. Compare named grades, Arabic/English record mappings, numbering and original translation rights. `editions.json` provides edition inventory. |
| Hadith alternative | https://github.com/AhmedBaset/hadith-json | JSON | Arabic/English collections derived from Sunnah.com; verify rights, known scraper/text omissions and complete citations. |
| Hadith official | https://sunnah.com/developers and https://github.com/sunnah-com/api | JSON API | API key required. Check coverage, rate limits and local caching/display permissions; access alone is not redistribution permission. |
| Selected hadith | https://hadeethenc.com/ and https://github.com/IslamHouse-API/multilingual-quran-hadith-islamic-content-database-api-hub | API | Candidate for selected authenticated explanations and translations; not a substitute for complete collections. |
| Duas | https://github.com/uthumany/hisn-al-muslim-api | JSON | Arabic, English, transliteration; review original book edition, translations, gradings and rights. |
| Duas alternative | https://github.com/wafaaelmaandy/Hisn-Muslim-Json | JSON | Arabic and English Hisn al-Muslim; verify completeness, references and permission. |
| IslamQA.info | https://islamqa.info/en/terms | HTML, permitted metadata | Link-only by default. Terms section 10 restricts repurposing and redistribution; obtain permission before full-text storage/index/display as applicable. |
| IslamQA dataset candidate | https://github.com/ovehbe/islamqa-mcp | Scraper / JSON pipeline | Technical schema reference only until upstream permission established. Do not assume GPL code rights cover the text. |
| IslamQA dataset alternative | https://huggingface.co/datasets/IslamQA/islamqa | Dataset | Scraped data candidate; not authorized for import without independent permission evidence. |
| Fatawa/books | https://islamhouse.com/ and https://github.com/IslamHouse-API/multilingual-quran-hadith-islamic-content-database-api-hub | JSON API/attachments | Preferred official candidate for multilingual books, articles and fatwas; verify actual item-level permissions and whether text or attachments are offered. |
| Classical books | https://github.com/OpenITI/RELEASE and https://openiti.org/documentation/ | OpenITI mARkdown + metadata | Major Arabic corpus. Release terms CC BY-NC-SA 4.0; audit edition rights, preserve attribution and separate content licence; no commercial redistribution under that grant. |
| Classical/modern books | https://shamela.ws/ and https://huggingface.co/datasets/AuthenticIlm/Shamela4_Full_DB | Database / dataset | Candidate; inspect rights at corpus and edition level, metadata and conversion path. Do not assume free reading means permission to mirror. |
| Ibn Taymiyyah | https://github.com/IbnTaymiyyahMajmu/IbnTaymiyyah | OpenITI-derived text / search tooling | Candidate reference for Majmu' al-Fatawa. Check edition completeness and distinguish sourced translations from generated text. |
| Scholar fatawa | https://al-fatawa.com/en/ | HTML | Multi-scholar index; audit provenance and permission before import. |
| Ibn Baz | https://binbaz.org.sa/ | Website | Primary-source candidate; verify terms and request access if required. |
| Ibn Uthaymin | https://binothaimeen.net/ | Website | Primary-source candidate; verify canonical site and permissions. |
| Permanent Committee | https://alifta.gov.sa/ | Website | Primary-source candidate; verify current endpoint, rights and editions. |
| Al-Albani and other scholars | Scholar/publisher sites identified during source audit | Varies | Locate canonical sites, authorized exports and editions; do not invent data URLs. |

## Go ingestion preferences

Use `encoding/json` (stream with `json.Decoder`), `encoding/csv`, `encoding/xml`, `bufio`, `io`, `archive/zip`, and `database/sql` as appropriate. Use parser-specific validation; use separate Go importer adapters for each upstream schema. For OpenITI, preserve work/version URIs and page markers, and parse sections without inventing print page numbers. For HTML, use a maintained parser and sanitize before display. For PDF-only materials, prioritize approved existing text editions or explicitly reviewed extraction.

## Key rights decisions

- Tanzil's Arabic text terms are not a blanket grant for every translation or transliteration listed on its site.
- QuranEnc publishes conditions for reusing translations; confirm exact conditions and track updates before enabling its importer.
- IslamQA.info explicitly limits redistribution and repurposing without consent. A public GitHub repository containing a scraped copy is not evidence of rights. Allow authorized imports only once permission is recorded; otherwise use permitted link metadata.
- Code and content rights are separate. Keep all third-party corpus notices independent of the project's ISC licence. Maintain source-by-source rights gates even for private deployments.
