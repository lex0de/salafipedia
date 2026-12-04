# Corpus coverage

Registry revision 8 contains 63 source records, including all 47 existing records. The matrix separates exact artifacts and edition leads from general provider or derivative records. The **M7a state** column combines the verified production inventory and the new private staging results. For the current state of an individual library, use `sources inventory --json`. Six-character rights are ordered acquisition, storage, indexing, display, export and redistribution. **A** means allowed under the entry's exact conditions, **D** means denied and **?** means unresolved. An allowed column does not authorize any different edition or imply that the edition has been reviewed.

```sh
./bin/salafipedia sources inventory --corpus quran
./bin/salafipedia sources inventory --corpus book --language en
./bin/salafipedia sources inventory --source openiti-lumat-jk000352
```

| Exact source ID | Languages | Formats | Rights | M7a state |
| --------------- | --------- | ------- | ------ | --------- |
| `tanzil-uthmani-hafs` | ar | txt, xml | `AAAAAA` | Published in production |
| `quranenc-hilali-khan` | en | csv, xml, json, sqlite | `AAAAAA` | Published in production |
| `tanzil-latin-transliteration` | ar-Latn | txt, xml | `??????` | Candidate, rights or edition unresolved |
| `understandquran-transliteration` | ar, ar-Latn | pdf | `??????` | Conditional lead, no local edition |
| `eliyasee-publisher-edition` | ar-Latn | print | `??????` | Candidate, rights or edition unresolved |
| `risan-quran-json` | ar, en, ar-Latn | json | `??????` | Rejected derivative |
| `mushaf-learning-quran-translations` | en, ar-Latn | json, xml, txt | `??????` | Candidate, rights or edition unresolved |
| `fawaz-hadith-api` | ar, en | json | `??????` | Candidate, rights or edition unresolved |
| `sunnah-official-api` | ar, en | json | `??????` | Conditional lead, no local edition |
| `ahmedbaset-hadith-json` | ar, en | json | `??????` | Candidate, rights or edition unresolved |
| `hadeethenc-selected` | ar, en | json | `??????` | Conditional lead, no local edition |
| `uthumany-hisn-json` | ar, en, ar-Latn | json | `??????` | Candidate, rights or edition unresolved |
| `wafaa-hisn-json` | ar, en | json | `??????` | Candidate, rights or edition unresolved |
| `islamhouse-hisn-2846907` | en | pdf | `??????` | Conditional lead, no local edition |
| `islamhouse-hisn-39062` | en | pdf | `??????` | Conditional lead, no local edition |
| `islamhouse-library` | ar, en | json, html, pdf, epub | `??????` | Conditional lead, no local edition |
| `openiti-wasitiyya-jk` | ar | openiti-markdown, yaml | `??????` | Conditional lead, no local edition |
| `openiti-majmu-shamela` | ar | openiti-markdown, yaml | `??????` | Conditional lead, no local edition |
| `shamela-official` | ar | html, database | `??????` | Candidate, rights or edition unresolved |
| `authenticilm-shamela` | ar | jsonl, json, parquet | `??????` | Candidate, rights or edition unresolved |
| `ibntaymiyyah-retrieval-derivative` | ar | text, derived-passages | `??????` | Candidate, rights or edition unresolved |
| `islamqa-info-links` | ar, en | manual-metadata | `DDDDDD` | External only |
| `islamqa-mcp-derivative` | ar, en | json, sqlite | `DDDDDD` | Rejected derivative |
| `islamqa-huggingface` | Unestablished | tar.xz, embeddings | `DDDDDD` | Rejected derivative |
| `quranpedia-dumps` | ar, en | json.gz | `??????` | Conditional lead, no local edition |
| `quranic-arabic-corpus` | ar | structured-text | `??????` | Conditional lead, no local edition |
| `alquran-cloud` | ar, en, ar-Latn | json | `??????` | Conditional lead, no local edition |
| `binbaz` | ar | html, pdf | `??????` | External only |
| `binothaimeen` | ar | html, pdf | `??????` | External only |
| `alifta` | ar | html, pdf | `??????` | External only |
| `albani` | ar | html, pdf | `??????` | External only |
| `fawzan` | ar | html, pdf | `??????` | Candidate, rights or edition unresolved |
| `muqbel` | ar | html, pdf | `??????` | External only |
| `abbaad` | ar | html, pdf | `??????` | Candidate, rights or edition unresolved |
| `badr` | ar | html, pdf | `??????` | External only |
| `al-fatawa-aggregator` | ar | html, pdf | `??????` | External only |
| `dorar-official-hadith-api` | ar | json | `DD??DD` | Conditional lead, no local edition |
| `openiti-canonical-hadith-candidates` | ar | OpenITI-mARkdown, yaml | `??????` | Candidate, rights or edition unresolved |
| `darussalam-hisn-print` | en | print | `??????` | Conditional lead, no local edition |
| `openiti-wasitiyyah-jk000359` | ar | openiti-markdown | `AAAAAA` | Published in production |
| `openiti-wasitiyyah-sham19` | ar | openiti-markdown | `??????` | Conditional lead, no local edition |
| `openiti-wasitiyyah-shamela` | ar | openiti-markdown | `??????` | Conditional lead, no local edition |
| `openiti-majmu-jk` | ar | openiti-markdown | `??????` | Conditional lead, no local edition |
| `islamhouse-wasitiyyah-1880` | ar | PDF/DOC | `??????` | Conditional lead, no local edition |
| `darussalam-wasitiyyah-9633` | en | print | `??????` | Conditional lead, no local edition |
| `suhaymi-official` | ar | html, pdf | `??????` | External only |
| `osoul-purity-en-pdf` | en | pdf | `AA????` | Private original, structured admission blocked |
| `openiti-tawhid-jk006870` | ar | openiti-markdown | `AAAAAA` | Privately staged, exact review pending |
| `openiti-usul-jk006872` | ar | openiti-markdown | `AAAAAA` | Privately staged, exact review pending |
| `openiti-qawaid-jk006873` | ar | openiti-markdown | `AAAAAA` | Privately staged, exact review pending |
| `openiti-kashf-jk006871` | ar | openiti-markdown | `AAAAAA` | Privately staged, exact review pending |
| `openiti-lumat-jk000352` | ar | openiti-markdown | `AAAAAA` | Privately staged, exact review pending |
| `openiti-sharh-sunna-jk000752` | ar | openiti-markdown | `AAAAAA` | Privately staged, exact review pending |
| `openiti-hamawiyyah-shamela0018381` | ar | openiti-markdown | `AAAAAA` | Privately staged, exact review pending |
| `openiti-tadmuriyyah-shamela0022666` | ar | openiti-markdown | `AAAAAA` | Private original, structured admission blocked |
| `islamhouse-usul-rowad-en` | en | pdf | `AA????` | Private original, structured admission blocked |
| `al-ibaanah-lumat-alarcon-en` | en | pdf | `AA????` | Private original, structured admission blocked |
| `dar-al-salam-wasitiyyah-dagher` | en | print-catalogue | `??????` | Candidate, rights or edition unresolved |
| `darussalam-tawhid-en` | en | print-catalogue | `??????` | Candidate, rights or edition unresolved |
| `al-ihsan-kashf-en` | en | print-catalogue | `??????` | Candidate, rights or edition unresolved |
| `al-haneed-sharh-creed-burbank` | en | print-catalogue | `??????` | Candidate, rights or edition unresolved |
| `hamawiyyah-anwar-wright-intro` | en | print-catalogue | `??????` | Candidate, rights or edition unresolved |
| `sm-islamic-tadmuriyyah-en` | en | print-catalogue | `??????` | Candidate, rights or edition unresolved |

## Expansion queue

| Corpus | Arabic | English or transliteration | Next evidence needed |
| ------ | ------ | -------------------------- | -------------------- |
| Quran | Tanzil Uthmani Hafs published | Hilali-Khan published. None of Tanzil transliteration, Understand Quran or Eliyasee is admitted. | Confirm a complete independently reviewed edition, rights and verse numbering for transliteration. Apply the existing version safeguard to QuranEnc. Other English translations require separate authorization. |
| Tafsir | Ibn Kathir and al-Sa'di edition leads via Quranpedia | Investigate publisher-backed translations and identify any abridgement. | Individually qualify the exact text, editorial components and rights. Retain Arabic base editions separately. |
| Canonical hadith | Al-Bukhari, Muslim, Abu Dawud, al-Tirmidhi, al-Nasa'i and Ibn Majah remain candidates | No local canonical English edition | Establish authorized digest, exact editions and publisher/translator credits. Require checked cross-edition locators. Take Bukhari and Muslim first. |
| Supplementary hadith | Muwatta Malik, Musnad Ahmad, Sunan al-Darimi, Al-Adab al-Mufrad, Al-Arba'in al-Nawawiyyah, Riyad al-Salihin and Bulugh al-Maram | Exact translations pending | Qualify by work, edition, attribution, numbering and component rights. No M7a acquisition. |
| Duas | Hisn al-Muslim remains a verified title lead. Al-Adhkar, Al-Kalim al-Tayyib and Al-Wabil al-Sayyib are acquisition queue items. | Complete translations and any reviewed transliteration require individual qualification. | Obtain exact original, chapter/repetition map, separate translation and notes rights. |
| Classical literature | Wasitiyyah published. First foundational Arabic batch in private review. | Two English publisher PDFs retained. No admitted bilingual pair. | Begin with creed. Expand hadith sciences, tafsir, fiqh, usul, etiquette, purification and methodology by exact edition. |
| Contemporary literature | Catalogue leads for al-Albani, Ibn Baz, Ibn Uthaymin, Salih al-Fawzan, Muqbil al-Wadi'i, Abd al-Muhsin al-Abbad and Abd al-Razzaq al-Badr | Seek authorized translations with named credits. | Exact works and publication permissions. The retained Osoul title is PDF-only. |
| Fatawa and writings | Individual, institutional and authorized lecture-transcript leads | No admitted English corpus | Obtain authorized structured source, attribution, translation and scoped correction rights. IslamQA.info remains metadata-only. |

The registry has no complete Quran transliteration, canonical hadith, Hisn edition, contemporary body or new research dossier publication. Content qualification and engineering support remain distinct. [Foundational works](FOUNDATIONAL-WORKS.md) · [Exact current blockers](CONTENT-READINESS.md)
