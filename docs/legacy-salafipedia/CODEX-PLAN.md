# Codex task: Plan Salafipedia

Repository: `github.com/lex0de/salafipedia`

Read the root `AGENTS.md` first and comply with its project rules. Work in planning mode. Inspect the repository, identify any existing decisions or code and verify the available toolchain. The repository was empty when this brief was prepared; recheck before assuming that remains true.

Do not implement application code, provision services, push changes or bulk-download content yet. Produce a concrete implementation plan with evidence, decisions, risks, milestones and acceptance tests. If file creation is authorized, save the plan as `docs/PLAN.md`, the source audit as `docs/SOURCES.md` and proposed editorial policy as `docs/CONTENT_POLICY.md`. Otherwise return these as proposed documents. Stop for owner review before implementation.

## 1. Product requirements

Salafipedia is a self-hosted, bilingual Islamic research library with a Salafi/Athari editorial focus. Its primary function is direct browsing and searching of locally stored, permitted religious resources. Its secondary function is finding citable evidences and existing scholarly refutations quickly. It must work without an external AI service or live Internet connection for all locally imported content.

Plan these principal sections:

- Qur'an: all 114 surahs, Arabic Uthmani Hafs, Hilali-Khan English translation of the meanings including notes, and separately sourced Latin transliteration. Per-ayah and surah navigation, search, copy citation and shareable links. Permit optional additional translations/tafsir later without substituting them for the default.
- Hadith: Arabic and English editions of Sahih al-Bukhari, Sahih Muslim, Sunan Abi Dawud, Jami' al-Tirmidhi, Sunan al-Nasa'i and Sunan Ibn Majah. Extend to Muwatta Malik, Musnad Ahmad, Sunan al-Darimi, al-Arba'in al-Nawawiyyah, Riyad al-Salihin, Bulugh al-Maram and al-Adab al-Mufrad as verified sources permit. Preserve book/chapter, edition-specific numbering, text and named gradings.
- Duas and adhkar: Hisn al-Muslim by Sa'id ibn Ali al-Qahtani, with Arabic, English, transliteration, source references, repetition counts where attested and categories such as waking, morning/evening, prayer, travel and sleep.
- Fatawa: individual and institutional fatwas, question and answer, scholar, topic, date, source, edition, citations and source link. Include IslamQA.info as an explicit source, subject to rights below. Keep its editorial identity separate from IslamQA.org and other similarly named sites.
- Scholars and writings: searchable books, articles and permitted transcripts, indexed by author, work, section and subject. Support Arabic originals alongside separately identified English editions where available.
- Evidence finder: search across all enabled collections by exact reference, words, phrases, topic, scholar, language, source type and grade. Return original source extracts and stable citations, not generated religious rulings.
- Refutation library: editorially curated claim/topic dossiers linking original scholarly responses, evidences and relevant counterpositions. Distinguish source quotation from editorial explanation. Link to full context and offer copy-ready citations. Do not automate declarations about individuals or generate new refutations attributed to scholars.

Suggest navigational categories: aqidah, tawhid, iman, manhaj, fiqh, usul al-fiqh, hadith sciences, tafsir, ibadah, adab, seerah, comparative theology and common misconceptions. The owner approves categories and scholar selection. Avoid turning search ranking into a verdict on correctness.

## 2. Technical design

Proposed default: idiomatic Go modular monolith, `net/http`, `html/template`, SQLite via `database/sql` with FTS5, embedded HTML/CSS/JS, `log/slog`, native CLI ingestion and a configurable data directory. No SPA framework, Node runtime, mandatory Docker, or external search service. Evaluate `modernc.org/sqlite` and `github.com/mattn/go-sqlite3` against actual FTS5 and Linux/FreeBSD support; prefer CGO-free only if verified. Evaluate supported Go versions at execution time. Record chosen versions, alternative options and tradeoffs. Prefer minimal dependencies with maintained, compatible licences.

Design the package tree, boundaries, relational schema, indexing strategy, migration and transaction model, configuration and deployment. Separate author/work/edition/source/revision/document/passage identities; store Quran verses, hadith reports and editions, named grading assertions, duas, fatwas, book sections, topics, aliases, citations, claim dossiers and evidence relationships as appropriate. Avoid an overgeneralized schema: explain what is shared and what is specific to a corpus. Store original text separately from normalized search fields. Cite by stable source identifier and edition locator; track SHA-256 and import run. Specify how corrections, content removal, changed numbering and dead links are handled. Design permissions to enforce local storage, indexing, display and export independently.

Propose routes such as `/quran/2/255`, `/hadith/{collection}/{id}`, `/duas/{id}`, `/fatawa/{source}/{id}`, `/books/{work}/{section}`, `/scholars/{slug}`, `/topics/{slug}`, `/evidence`, `/refutations/{slug}`, `/search?q=...`, `/sources` and `/healthz`. IDs must be canonical and unambiguous across editions. Provide a low-JS, keyboard-accessible RTL/LTR layout and printable source pages. Include a mock navigation and example search result in the plan.

Search: compare FTS5 unicode61 behavior with Arabic normalization and phrase search, separate English/tokenization considerations, transliteration diacritic folding and explicit aliases. Plan direct reference parsing (including Arabic digits), exact vs normalized modes, BM25 or equivalent ranking, safe query grammar, bounded pagination and highlighting, deduplication without conflating editions, and filters. Include examples for `2:255`, `البِدْعَة`, `tawḥīd`, `tawheed`, `Sahih al-Bukhari 1`, `wiping over socks`, and `morning adhkar`. Benchmark rather than claim latency in advance; aim for p95 under 300 ms for typical local searches on a documented test system and measure import time, RAM and disk. Plan tests for false-positive normalization and correct references. Semantic search is optional future work, not a prerequisite.

Propose CLI commands: `serve`, `migrate`, `sources list`, `sources verify`, `import --source ID --dry-run`, `import --source ID --file PATH`, `import --source ID` (approved network fetch), `index rebuild`, `verify`, `backup`, `restore` and source withdrawal/purge. Define flags, output, exit codes and safe defaults. Imports must be explicit, versioned, resumable where appropriate, idempotent, bounded and transactional. No startup crawling. Plan CLI-only administration initially and optional native Linux systemd / FreeBSD rc.d deployment; provide backup/restore including SQLite WAL, manifests and content artifacts where permitted.

## 3. Research and audit source candidates

Use the seed inventory in `SOURCE-CANDIDATES.md` (if placed in the repository), and independently verify each candidate at its canonical upstream location. Use GitHub code/repository search, official APIs, data catalogues and primary publisher websites. Inspect README, exact tagged release/commit, schema, sample files, actual upstream copyright and terms, data provenance and known defects. Use small samples only with permission. Do not rely solely on repository labels, file names or API code licences. Do not run untrusted scripts from source repositories.

For every source report: upstream and canonical URL, exact version or commit, data format and file paths/endpoint, data languages and coverage, original publisher, author/translator, actual data terms URL and permission scope (fetch/storage/index/display/export/redistribute), required attribution, update method, estimated size if verifiable, parsing/conversion strategy in Go, validation tests, sample comparison and risk. Use statuses `approved`, `conditional`, `unknown`, `link-only`, `rejected`; only mark approved with evidence for the intended use. Identify missing rights or data and whether owner permission is needed. Keep third-party content outside Git by default. If permission is unclear, propose a disabled adapter or permitted metadata and links, not an unauthorized mirror. Specifically review IslamQA.info terms section 10 and seek authorization before full-text mirroring or reuse.

Priority scholars and works to investigate (not a preapproved import list): Ahmad ibn Hanbal, al-Bukhari, al-Barbahari, Ibn Battah, al-Lalaka'i, Ibn Qudamah, Ibn Taymiyyah, Ibn al-Qayyim, Ibn Kathir, Muhammad ibn Abd al-Wahhab, Ibn Baz, al-Albani, Ibn Uthaymin, Salih al-Fawzan, Muqbil ibn Hadi al-Wadi'i, Abd al-Muhsin al-Abbad, Abd al-Razzaq al-Badr and the Permanent Committee. Prioritize Kitab al-Tawhid, al-Aqidah al-Wasitiyyah, al-Hamawiyyah, al-Tadmuriyyah, Majmu' al-Fatawa, Sharh al-Sunnah, Lum'at al-I'tiqad, al-Ibanah, I'lam al-Muwaqqi'in, Zad al-Ma'ad, Tafsir Ibn Kathir, Tafsir al-Sa'di, al-Usul al-Thalathah, al-Qawa'id al-Arba', Kashf al-Shubuhat, Silsilat al-Ahadith al-Sahihah and al-Da'ifah, and published fatawa collections. Verify precise titles, attributions, editions and rights. Do not treat the list as a claim of consensus or identical methodology among scholars. No faction-specific exclusion without owner-approved criteria.

For legacy formats, plan Go streaming parsers for JSON/NDJSON, CSV, XML, OpenITI mARkdown and SQLite reads. Prefer existing machine-readable sources to PDFs. If only PDF/EPUB/HTML exists, explain extraction, page alignment, footnote preservation, licensing and manual quality review; use an external conversion tool only when justified and documented, with no extra runtime requirement. Never publish raw unreviewed OCR or generated translations as verified scholarly text.

## 4. Required planning deliverables

1. Current repo assessment; product scope, personas and non-goals; decisions vs assumptions.
2. Architecture decision records and a proposed directory tree; dependency/licence/OS verification matrix.
3. Source audit matrix and a sample versioned manifest with permissions and provenance; preferred sources, fallback and blocking issues for each corpus.
4. Data schema with tables, key relationships, uniqueness and migrations, original-vs-search text handling, rights and citation fields, and representative JSON import records (synthetic placeholders clearly labelled).
5. Import flow, update/withdrawal/rollback flow, query/index design, UI routes and example interactions; Arabic/English layout and source citation examples.
6. Security threat model (untrusted datasets, SSRF, XSS, archive traversal, FTS syntax injection, administrative access, data loss); configuration, backup and deployment.
7. A test plan with corpus integrity, alignment, grade provenance, query relevance, permissions, offline behavior, security and portability; performance measurement methodology.
8. Ordered implementation milestones, task dependencies, files affected, review checkpoints, concrete acceptance criteria and remaining owner decisions. Estimate scope qualitatively rather than inventing work duration or performance.

## 5. Proposed milestone ordering

- M0: approve architecture, editorial policy, source rights/coverage, schema and representative fixtures. No full-text import without clearance.
- M1: minimal Go scaffold, configuration, database/migrations, local server, templates, health check and tests; native build/run docs.
- M2: Qur'an importer and reader, independent edition and verse validation, exact citation and local search. Accept only if all 114 surahs and 6,236 numbered verses of each required edition align and original text is preserved; if transliteration rights block it, explicitly report that unmet requirement.
- M3: verified Arabic/English hadith importer, browse and grade provenance, plus dua/adhkar collection. Confirm known references, no positional mismatches and no invented grading or count.
- M4: permitted books and fatawa importers, scholar catalogue, topics, source rights enforcement and IslamQA link catalogue or authorized local full text. Clearly distinguish coverage from target scope.
- M5: unified evidence search, filters, exact references, source context, citation export, manually reviewed refutation dossiers. Verify no invented citations and no leakage of restricted text.
- M6: backup/restore, native deployment, security audit, accessibility, measured performance and importer update/withdrawal regression tests. Document unsupported platforms and blocked corpora.

At every milestone, keep implementation in small reviewable changes. Never claim that a corpus is complete unless the actual edition and validation evidence support it. End the planning task with unresolved questions and a recommended next implementation step, then stop for approval.
