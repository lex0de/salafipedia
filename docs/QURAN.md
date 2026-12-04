> Legacy technical reference carried forward from Salafipedia. Historical measurements and private archive paths below are not new Shiapedia qualification claims. See [Shiapedia validation](VALIDATION.md) and [conversion](CONVERSION.md) for current results and commands. The original version is preserved under `legacy-salafipedia/`.

# Quran library

M2 engineering supports independent Uthmani Hafs Arabic, Hilali-Khan English translation of the meanings and Latin transliteration editions. It does not generate religious text or transliteration. The Arabic and English artifacts acquired in this session each passed complete structural validation; neither has been published or assigned an invented human approval. No admissible transliteration has been established. Full M2 content acceptance remains open.

## Editions and attribution

| Role                | Provider and edition                           | Logical edition ID              | Current upstream | Actual acquired coverage  |
| ------------------- | ---------------------------------------------- | ------------------------------- | ---------------- | ------------------------- |
| Arabic              | Tanzil Uthmani Hafs                            | `tanzil-uthmani-hafs`           | 1.1              | 114 surahs, 6,236 ayat    |
| English meanings    | QuranEnc English Translation - Hilali and Khan | `quranenc-hilali-khan-english`  | 1.1.3-csv.1      | 114 surahs, 6,236 records |
| Transliteration aid | No admitted edition                            | None                            | Unknown          | None acquired/admitted    |

QuranEnc credits Taqi-ud-Din al-Hilali and Muhammad Muhsin Khan. The export does not establish original print publisher, edition date or pagination; these remain unknown. Its complete transcript information, bracketed explanations, parentheses, markers and all 719 nonempty footnote fields are retained. Each original footnote field remains an ordered note block, including its internal numbering and line breaks; it is not heuristically split or reconstructed.

Tanzil's downloaded copyright notice, link and verbatim-text terms accompany the artifact/release and copied text. The selected XML retains pause marks, sajdah signs and tatweel. Al-Fatihah 1:1 is a numbered verse. The explicit `bismillah` fields on the first ayah of 112 other surahs are unnumbered source fields, absent at At-Tawbah. The openings in surahs 95 and 97 contain Tanzil's documented additional shadda on ba. The numbered occurrence in 27:30 remains inside its original verse text. No opening is stripped or inserted through a string heuristic.

Logical edition IDs remain stable across compatible reviewed updates; source revisions, artifact hashes, release IDs and immutable document-version IDs distinguish the exact text. Arabic, translation and transliteration are never aligned by array position or merged into one mutable record. Each independently validates the same explicit Hafs surah/ayah keyspace. Relationships identify translation/transliteration relative to available Arabic editions without claiming textual identity or scholarly certification.

See [SOURCES.md](SOURCES.md), [QURAN-VALIDATION.md](QURAN-VALIDATION.md) and [INGESTION.md](INGESTION.md) for verified source evidence, actual reports, review commands and remaining conditions.

## Catalogue and readers

`/quran` lists all 114 surahs in canonical order, with Arabic name, provider transliteration, English meaning, count and the provider's Meccan/Medinan assertion. Names/counts/classifications come from Tanzil metadata v1.0, copyright 2008-2009 Tanzil.info, marked CC BY. The raw metadata SHA-256 and provider URL are retained in the embedded metadata and numbering table. These are source assertions, not newly inferred historical classifications. Filtering by supplied Arabic/English/transliterated names and number works through a server-rendered form.

`/quran/2` reads a surah; `/quran/2/255` reads an individual ayah. `#ayah-255` is a stable within-surah anchor. Each reader displays only currently permitted selected releases, with explicit unavailable panels for missing roles. It has previous/next navigation, jump-to-ayah, full-surah navigation, independent edition selectors and original source metadata. No different translation or unidentified transliteration fills a gap. Before admission the routes expose metadata and honest empty states.

Reading modes use `mode=ar`, `en`, `ar-en`, `ar-tr` or `all`; an additional `tr` mode identifies transliteration as a reading aid. Arabic and translation size choices are `small`, `medium`, `large` and `extra` through `arabic_size` and `english_size`. All controls work without JavaScript. Original explanatory notes are always displayed with the translation in M2, preserving QuranEnc's complete presentation; there is no notes-suppression option that could hide required material.

Arabic fields have `lang="ar" dir="rtl"`; English and transliteration fields retain their own language metadata. Original source fields remain separate from application headings and annotations. Locally available system Arabic fonts are used; no remote font or CDN is requested and no font asset is redistributed. The local Amiri Quran character set covers all 69 distinct code points in the acquired Tanzil text. This does not prove combining-mark placement, browser shaping, print layout or mobile readability. Desktop/mobile glyph review remains open because no browser was connected during this session.

`print=1` provides a print-friendly view only when all selected displayed editions permit export. Print CSS includes source provenance/notices and removes controls. Copy tools include Arabic, English, transliteration, combined attributed text, reference-only and full research/discussion citation fields as applicable. Text controls require affirmative export permissions and include every original note/heading and required notice. Metadata-only references remain available without text export. JavaScript only assists the clipboard; read-only textareas support manual copying. Browser/OS printing and selection cannot be technically revoked by a read-only library; application controls and terms remain explicit.

## Reference syntax and search

Verified references resolve before lexical search:

```text
2:255
٢:٢٥٥
۲:۲۵۵
Quran 2:255
Qur'an 2:255
Al-Baqarah 255
Al Baqarah 255
البقرة 255
112
112:1-4
```

Arabic-Indic and Persian digits are mapped in the query representation only. Names match verified metadata and explicitly curated Al-Baqarah/Al-Fatihah spellings, ignoring spaces, hyphens and supported apostrophes. Unverified approximate names do not become references. Ambiguous matching names return choices rather than a guessed identity. Ranges are contiguous, ordered and within one surah; invalid explicit references return HTTP 400. Readers reject out-of-range keys. Ordinary search strings containing a colon, such as an FTS-looking `body:word`, remain literal lexical input.

Use `/search?corpus=quran` to restrict lexical search, and `edition=ID` for an independently identified edition. Exact reference redirects retain an explicitly selected available edition/release. Arabic and English lexical matching, transliteration folding and original-text exact phrase mode use the existing qualified FTS5 tokenizer:

```text
unicode61 remove_diacritics 0 categories 'L* N* Co Mn Mc Me'
```

`conservative-v1` removes documented vowel/annotation ranges and tatweel from a separate projection, folds Latin diacritics/apostrophes, lowercases and normalizes Arabic/Persian digits. It preserves hamzah, maddah, waslah, ayn and distinct Arabic letters. Originals are never normalized. Exact mode postfilters an FTS candidate using the original case/spacing/punctuation/mark-sensitive substring. Queries are compiled as bounded literals, not user-supplied FTS syntax. There is no stemming, broad letter conflation, fuzzy match, semantic answer or ranking by religious authority.

Search includes eligible verse fields and notes, identifying note matches separately. An excerpt comes from the permitted original matching passage. If both body and note match, the verse field is preferred deterministically. Results retain edition, source, locator and immutable document links; Quran document routes resolve to the exact Quran release reader. Pagination binds mode, query, edition/corpus filters and catalogue generation, with 20 results per page and configured cancellation/timeouts. Search ordering is stable document ID, not a relevance claim. No actual admitted-corpus relevance measurement is claimed while human review remains outstanding.

## Permanent links and citations

A version-pinned Quran link uses:

```text
/quran/2/255?edition=tanzil-uthmani-hafs&release=RELEASE_ID
/quran/112/1?edition=tanzil-uthmani-hafs&release=RELEASE_ID&end=4
```

Multi-edition reading URLs pin each selected role as `arabic=EDITION@RELEASE`, `translation=EDITION@RELEASE` and `transliteration=EDITION@RELEASE`. Reading controls may select a different edition explicitly; navigation preserves selected release identities. A missing or restricted requested release returns unavailable rather than silently resolving to the current edition. Generic document/version and citation IDs retain their immutable relationships.

Attributed Quran citations include surah name/number, ayah or range, role, edition ID, upstream version, release, original source identity, actual translator where recorded and a stable local permalink. The original provider URL and edition conventions are visible in the reader metadata. Canonical links use `SHIAPEDIA_BASE_URL` or `--base-url`; an untrusted HTTP Host/forwarded header is never used. Missing print publication details stay unknown. Bilingual citations list both independently versioned editions; combined text preserves explanations/notes. No corpus-specific page reference is invented.

## Offline operation and current conditions

Reading/search startup has no network dependency once software and permitted artifacts are acquired. Arabic can remain readable offline. QuranEnc requires latest updates; M2's conservative implementation admits English visibility only while a matching explicit version check is less than 24 hours old. This policy is stricter than a simple last-known-version record and limits extended offline English reading. The interval is an application choice, not a provider-specified deadline. No hidden startup request or offline override exists.

An expired check or detected newer version suppresses all affected edition paths, including old release citations, notes, snippets, text-copy and print. It does not change any stored original. A version-specific link can therefore report unavailable under current conditions. Explicit source checks and renewed reviewed imports restore availability where appropriate. The owner should review the 24-hour operational choice or establish provider permission for a different offline arrangement; this does not block engineering tests or Arabic development.

## Acceptance and later work

Full content acceptance requires three complete, independently identified and reviewed editions aligned over all 6,236 keys, affirmative applicable rights and recorded exact-artifact/publication approvals. The current private staging of two complete editions does not meet that gate. Transliteration is supported by parser/model/search/reader tests using invented fixtures, with no automatic or unidentified edition admitted.

Native Linux application and database tests are separate from native FreeBSD acceptance. Cross-compilation does not establish FreeBSD runtime behavior. [SCHEMA.md](SCHEMA.md#native-freebsd-acceptance) and [QUALIFICATION.md](QUALIFICATION.md#native-freebsd-instructions) contain the host commands. M3a, hadith/duas/tafsir/fatawa ingestion, public deployment and bulk redistribution are not part of M2 and have not been started.
