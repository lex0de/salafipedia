# Salafipedia development plan

Updated 2026-12-03. **M6a engineering approved. M6b authorized.** The Refutation Library is a curated, immutable dossier workflow using existing source permissions, editions and versioned readers. Development and verification use private copies. Deployment and operations remain a subsequent milestone.

## Contents

- [Repository and research baseline](#repository-and-research-baseline)
- [Product scope](#product-scope)
- [Architecture decisions](#architecture-decisions)
- [Dependencies and platform qualification](#dependencies-and-platform-qualification)
- [Directory and package boundaries](#directory-and-package-boundaries)
- [Database design](#database-design)
- [Ingestion and publication](#ingestion-and-publication)
- [Search and citations](#search-and-citations)
- [Web interface](#web-interface)
- [CLI and configuration](#cli-and-configuration)
- [Security and operations](#security-and-operations)
- [Verification and performance](#verification-and-performance)
- [Implementation milestones](#implementation-milestones)
- [Owner decisions and next step](#owner-decisions-and-next-step)

## Repository and research baseline

The root `AGENTS.md`, `CODEX-PLAN.md` and `SOURCE-CANDIDATES.md` were read in their entirety, along with the applicable parent instructions. At inspection, those were the only project files, all untracked. The `main` branch had no commits. No existing application, module, schema, tests, licence file or nested instructions were present. Preserve those user-provided files.

Observed environment: Linux/amd64, kernel `7.0.0-44-generic`, `/usr/bin/go` reporting `go1.26.8 linux/amd64`. `go tool dist list` includes Linux and FreeBSD amd64/arm64 targets. `govulncheck` was not on PATH. No FreeBSD execution environment was used. These observations do not qualify an application or SQLite build.

Research inspected primary documentation, pinned GitHub revisions, public API metadata and small sample records. No complete corpus, dependency source bundle or upstream scripts were downloaded/executed. The three planning documents are the only requested repository writes. There is no application to test yet.

Key evidence affecting the plan:

- Tanzil permits unchanged Arabic text use under its notices and terms. QuranEnc exposes Hilali-Khan version 1.1.3 and a notes-bearing JSON schema. Exact edition integrity remains to be tested. See [source audit Q1/Q2](SOURCES.md#quran-and-transliteration).
- A cleared, qualified Latin transliteration is still missing. Risan's current generated transliterations are explicitly unreviewed; they do not satisfy the default. Complete bilingual hadith and Hisn admission also remains unresolved. See [SOURCES.md](SOURCES.md).
- IslamQA.info remains a factual link catalogue unless specific reuse permission is documented. Its scraped mirrors are not a rights workaround. See [the current terms](https://islamqa.info/en/terms).
- Proposed software choices have documentary support. Native SQLite FTS5 behavior, target OS support and performance are untested here and are explicit implementation gates.

All structures, commands, limits and acceptance criteria below are **proposals**, not existing features or measured results.

## Product scope

Salafipedia is a lightweight, self-hosted Arabic and English library grounded in the Quran, Sunnah, Athari aqidah and the manhaj of the Salaf al-Salih. It helps readers browse permitted local editions and find existing, accurately attributed evidences and scholarly responses quickly. It does not issue religious rulings, invent religious text or rank scholarly authority.

Primary users are a reader navigating a known reference, a student comparing attributed passages and grades, an editor curating evidence dossiers, and an operator importing/backing up approved source packs. Reading needs no local account. Editing, source approval, migrations and import are CLI-only initially.

| Section            | Required behavior                                                                                                                                        | Completion rule                                                                                                                       |
| ------------------ | -------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------- |
| Quran              | 114 surahs; Uthmani Hafs Arabic, Hilali-Khan meanings with notes, separately attributed Latin transliteration; verse/surah browse, search and citations. | All 6,236 numbered ayat of each required edition align by explicit keys. Missing transliteration means the requirement remains unmet. |
| Hadith             | Arabic/English Bukhari, Muslim, Abu Dawud, Tirmidhi, Nasa'i and Ibn Majah; books/chapters, edition-specific numbering and named grade assertions.        | Every enabled edition has a coverage report and reviewed crosswalks; do not assert completeness from a shared title.                  |
| Extensions         | Malik, Ahmad, Darimi, Nawawi's Forty, Riyad al-Salihin, Bulugh al-Maram, al-Adab al-Mufrad.                                                              | Add individually when provenance/rights/coverage pass. Incomplete Ahmad sources remain labelled incomplete.                           |
| Duas               | Hisn al-Muslim Arabic, English, sourced transliteration, references, contexts and attested counts.                                                       | Qualified edition comparison, not inferred fields or an API's feature list.                                                           |
| Fatawa             | Preserved questions/answers, credited individual/institution, references, dates when known and source links.                                             | Body only with permission; external-only catalogue entries never count as local full text.                                            |
| Books and scholars | Approved writings with author/work/edition/translator and genuine volume/page or section locators.                                                       | Distinguish original, commentary, abridgement, translation and transcript.                                                            |
| Evidence finder    | Unified exact-reference and lexical search, filters, original permitted passages, context and copy-ready citations.                                      | Coverage and match type visible; no generated religious answers.                                                                      |
| Refutation library | Manually reviewed claim/topic dossiers linking existing scholarly responses and relevant counterpositions.                                               | Explicit relationships, cited context, reviewer/date and separate editorial notes.                                                    |

Proposed topic navigation: aqidah, tawhid, iman, manhaj, fiqh, usul al-fiqh, hadith sciences, tafsir, ibadah, adab, seerah, comparative theology and common misconceptions. These are editorial navigation tags requiring owner approval, not machine-generated verdicts.

Non-goals: public posting/debate, automatic classification of people, automatic takfir or authenticity judgments, AI-generated fatawa/refutations/translations, cloud model calls, accounts/billing, audio hosting, mandatory containers, a separate search daemon, vector retrieval, OCR automation and importing everything available online. A later feature needs a separate review, not anticipatory scaffolding.

## Architecture decisions

| Decision            | Proposal and reason                                                                                                              | Alternative and revisit trigger                                                                     |
| ------------------- | -------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------- |
| ADR-01: application | One native Go executable, modular monolith, `net/http` and `html/template`. Shared catalogue/search services serve CLI and HTML. | Split services only after measured operational need.                                                |
| ADR-02: UI          | Embedded templates, separate CSS and optional vanilla JS. All browsing/search works without JS.                                  | SPA/frontend build rejected for MVP; no benefit established.                                        |
| ADR-03: storage     | `database/sql` with SQLite, FTS5, local filesystem. Prefer `modernc.org/sqlite` subject to native qualification.                 | `mattn/go-sqlite3` if correctness/support gates fail, with CGO/FTS5 build costs documented. No ORM. |
| ADR-04: import      | Explicit source-specific Go adapters, local-file import first, approved network retrieval second.                                | No browser crawler or application startup fetch.                                                    |
| ADR-05: rights      | Capability checks and immutable provenance at admission, search, reader and export boundaries.                                   | No global flag to bypass unclear rights.                                                            |
| ADR-06: text        | Immutable source artifacts and original religious text; independent versioned search projections.                                | No destructive normalization or silent editorial corrections.                                       |
| ADR-07: publication | Stage an edition release; atomically activate it and its index. Preserve stable document IDs and versioned citations.            | No partial batch publication. Larger corpora may later justify database generation swaps.           |
| ADR-08: operations  | CLI administration, loopback listener, explicit migrations, offline reading and native services.                                 | Remote admin/write routes need separate authorization and authentication/CSRF design.               |

```mermaid
flowchart LR
	Operator[Operator CLI] --> Import[Approved import adapters]
	Files[Approved local artifacts] --> Import
	Network[Allowlisted provider fetch] --> Import
	Import --> Stage[Private staging and validation]
	Stage --> Review[Edition diff and editorial review]
	Review --> Store[Transactional SQLite publication]
	Store --> Search[Reference resolver and FTS5]
	Store --> Catalogue[Readers and catalogue]
	Search --> HTTP[net/http and html/template]
	Catalogue --> HTTP
	HTTP --> Reader[Local browser]
```

The network path is used only by an explicit operator command. Serving a local page never waits for an external source. Link-only records identify that external reading requires a connection.

## Dependencies and platform qualification

Select **Go 1.27.4** for the initial implementation toolchain. The official [release history](https://go.dev/doc/devel/release) lists it as a supported 1.27 patch; Go supports a release until two newer major releases exist. The installed 1.26.8 was observed, not upgraded. Recheck current security patches at implementation approval. Proposed `go.mod`: `go 1.27.0`, with exact build/CI toolchain 1.27.4 and `GOTOOLCHAIN=local` in offline/reproducible environments. Do not create `go.mod` until implementation is approved.

| Dependency                    | Proposed pin                                              | Licence evidence                                                                                | Role and qualification                                                                                                                                    |
| ----------------------------- | --------------------------------------------------------- | ----------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Go standard library           | Go 1.27.4                                                 | [Go licence](https://go.dev/LICENSE)                                                            | HTTP/templates, CLI flags, JSON/CSV/XML, archives, hashing, logging, tests and embedding.                                                                 |
| `modernc.org/sqlite`          | v1.63.0                                                   | [Package/licence/platform documentation](https://pkg.go.dev/modernc.org/sqlite@v1.63.0)         | Preferred CGO-free SQL driver. Documentation lists Linux and FreeBSD amd64/arm64. FTS5 and durability tests required on native targets.                   |
| `modernc.org/libc`            | v1.80.1, driver-selected                                  | Driver [go.mod](https://proxy.golang.org/modernc.org/sqlite/@v/v1.63.0.mod) and bundled notices | Retain the exact driver dependency; upstream warns about independently changing this dependency. Audit all transitive notices and actual linked code.     |
| `golang.org/x/text`           | v0.44.0                                                   | [Package/licence](https://pkg.go.dev/golang.org/x/text@v0.44.0), BSD-3-Clause                   | Unicode normalization/case folding for search-only fields. Separate transliteration folding from Arabic rules.                                            |
| `golang.org/x/net/html`       | module v0.63.0, deferred until an HTML adapter is cleared | [Package/licence](https://pkg.go.dev/golang.org/x/net@v0.63.0), BSD-3-Clause                    | Parse HTML to application-owned text/blocks. Adds no browser or runtime service.                                                                          |
| `github.com/mattn/go-sqlite3` | Not selected or pinned                                    | [Upstream](https://github.com/mattn/go-sqlite3), MIT                                            | Evaluated alternative: requires CGO and an appropriate C toolchain; FTS5 uses `sqlite_fts5` build tag. Native Linux/FreeBSD qualification still required. |
| `govulncheck`                 | Development tool, pin during M1                           | [Official tool](https://pkg.go.dev/golang.org/x/vuln/cmd/govulncheck)                           | Not installed here; no vulnerability scan claimed. Not a runtime dependency.                                                                              |

Versions were checked through upstream package metadata and the Go module proxy. The inspected SQLite, x/text and x/net module files require Go 1.26.0, compatible with the proposed toolchain. They were not compiled or vulnerability-scanned here. Direct dependency count does not describe transitive weight: SQLite brings generated code and several modules. Record `go list -m all`, linked licences, binary size and memory before accepting it as lightweight. Commit exact module requirements and `go.sum` after approval. Recheck retract notices/advisories before pinning; no floating `latest` in builds.

Initial release targets: Linux/amd64 and FreeBSD/amd64. Linux/arm64 and FreeBSD/arm64 are planned secondary targets, released only after native qualification. Minimum OS versions must be recorded from the selected Go/driver support and actual test hosts in M1, rather than invented here. No claim of tested FreeBSD support is made.

M1 driver gate: native creation of FTS5 tables, multilingual phrase queries, cancellation, connection-scoped PRAGMAs, publication rollback, WAL reopen after interrupted writer, backup/restore and native unprivileged serving on both initial platforms. Cross-compilation checks buildability only. If either target fails, record the failure and review ADR-03 before switching drivers. Do not quietly drop FreeBSD.

## Directory and package boundaries

Proposed layout, created incrementally rather than all at once:

```text
salafipedia/
	AGENTS.md
	CODEX-PLAN.md
	SOURCE-CANDIDATES.md
	LICENSE
	README.md
	go.mod
	go.sum
	.gitignore
	.env.example
	cmd/salafipedia/main.go
	internal/
		app/
		config/
		catalog/
		rights/
		store/
			migrations/
		search/
		citation/
		ingest/
			quran/
			hadith/
			dua/
			fatwa/
			books/
		web/
			views/
			static/
	sources/manifest.json
	docs/
		PLAN.md
		SOURCES.md
		CONTENT_POLICY.md
	testdata/
	deploy/
```

`cmd` dispatches commands; `app` wires concrete dependencies. `config` validates configuration without side effects. `catalog` owns scholarly identities and edition models; `rights` evaluates capabilities; `citation` resolves locators. `store` owns SQL, transactions and migrations; it does not fetch URLs or render HTML. `search` owns reference parsing, normalization, safe query compilation and ranking. Adapters in `ingest` turn approved formats into validated records. `web` contains handlers/templates/assets and calls services, not importer internals. Add small consumption-side interfaces only when tests or multiple implementations require them.

Keep migrations under `internal/store/migrations` so `store` can embed them without invalid parent-directory embed patterns. Keep HTML/CSS/JS under their embedding package. Tests stay beside packages; `testdata` contains only small synthetic or cleared fixtures and notices. `sources/manifest.json` contains reviewed source records, not books or credentials. The `.env.example` documents environment variables; the application need not load `.env` files. No shell sourcing of `.env`.

Data directory outside Git and web root:

```text
DATA_DIR/
	library.sqlite
	library.sqlite-wal
	library.sqlite-shm
	artifacts/sha256/
	staging/
	import-reports/
	permissions/
	locks/
```

Private directories mode 0700 and files 0600 by default. Actual modes depend on operator deployment choices. No arbitrary path in a source record becomes a public file URL. The software licence is ISC with the required author attribution; source notices remain separate. Do not add runtime languages, SDKs, a frontend build or a service solely because an upstream dataset uses them.

## Database design

### Identities and boundaries

Use internal integer primary keys for joins, plus immutable opaque public identifiers/slugs. Natural uniqueness rules preserve source identity. Numbers from a publisher are text identifiers: `12a`, ranges, leading zeros and Arabic numbering are not coerced into a single integer. Quran verse numbers are validated integers within an explicit numbering scheme.

An author/person differs from a work, a translation differs from its Arabic edition, a provider differs from a publisher, and a source revision differs from a document version. A logical document keeps its identity across corrections; immutable versions preserve what a citation actually quoted. The shared passage layer carries text/provenance/citation mechanics. Corpus-specific tables hold religious structure, rather than an untyped JSON/EAV schema. This is the target logical schema: create each corpus-specific group only in its milestone. M1 needs only the shared identities, rights, release/provenance records and synthetic passages required to exercise publication.

### Shared catalogue and provenance tables

`PK` means primary key; all `_id` references below are foreign keys unless described otherwise. Every relevant status uses a constrained enum/CHECK. Timestamps are UTC; original publication dates and uncertainty are separate fields.

| Table                        | Main columns and rules                                                                                                                                                                                      |
| ---------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `schema_migrations`          | Version PK, migration SHA-256, applied time, application version. Reject edited or out-of-order applied migrations.                                                                                         |
| `agents`                     | ID PK, public ID UNIQUE, display name, kind `person/institution`, original-script name, approved status, identity evidence. Does not imply editorial endorsement.                                           |
| `agent_aliases`              | Agent, language, exact alias and normalized lookup; UNIQUE agent/language/alias. Ambiguous shared aliases return choices.                                                                                   |
| `works`                      | ID PK, public ID UNIQUE, type, original title, attribution status, original language, parent work if a commentary/abridgement.                                                                              |
| `work_contributors`          | Work, agent, role and evidence locator. Separate author, compiler and attributed author.                                                                                                                    |
| `editions`                   | ID PK, work, immutable public ID UNIQUE, language/script/reading, title, edition statement, original publication date/calendar/precision, numbering scheme, active release ID nullable.                     |
| `edition_contributors`       | Edition, agent, role `translator/editor/publisher/reviewer`, source evidence and ordering. Never infer credits from a website name.                                                                         |
| `sources`                    | ID PK, slug UNIQUE, provider, canonical URL, type, status, enabled flag, approved metadata scope and owner review.                                                                                          |
| `rights_grants`              | ID PK, source, optional edition scope, separate capability decisions, terms URL/revision/hash, attribution, conditions, evidence path, reviewer, review/expiry times. Unknown is denied.                    |
| `edition_rights`             | Edition and all applicable grants. Effective permissions are their intersection; restrictive source/record overrides win.                                                                                   |
| `source_revisions`           | ID PK, source, upstream revision, retrieval time, manifest hash, terms evidence reference; UNIQUE source/revision/manifest hash.                                                                            |
| `artifacts`                  | ID PK, revision, SHA-256, compressed/expanded byte counts, private relative path, format, retrieval validators and notice path. UNIQUE revision/hash. Never overwrite bytes at a hash path.                 |
| `import_runs`                | ID PK, source revision, parser ID/version, application build, options hash, status, start/end time, counters, checkpoint and report hash/path.                                                              |
| `edition_releases`           | ID PK, edition, source revision, import run, validation/review status, coverage report, created/published times. UNIQUE edition/revision/parser/options identity. Only reviewed releases can become active. |
| `documents`                  | ID PK, public ID UNIQUE, edition, upstream record key, kind; UNIQUE edition/upstream key. Logical identity, independent of mutable content.                                                                 |
| `document_versions`          | ID PK, document, release, artifact, source URL, original upstream locator/ID, text hash, original date and precision, review/rights override. UNIQUE document/release.                                      |
| `passages`                   | ID PK, document version, stable source-local key, ordinal, role, exact original text, original text hash, locator, optional parent passage. UNIQUE version/key; UNIQUE version/ordinal.                     |
| `notes`                      | ID PK, document version, exact note key/text/hash, original order and source locator. Keep note bodies distinct from editorial annotation.                                                                  |
| `passage_notes`              | Passage, note, exact reference marker and position if actually supplied. Reject orphan footnote references.                                                                                                 |
| `reference_aliases`          | Edition/numbering scheme, alias type/value, document/passage target, mapping evidence and review; uniqueness within the scheme. Never overwrite an alias to hide a numbering conflict.                      |
| `record_links`               | Two documents, relationship `translation/parallel/related`, mapping evidence, reviewer and status. Many-to-many permitted; links are not text merges.                                                       |
| `topics` / `document_topics` | Approved bilingual topic identity/labels, document association, editorial/source origin and reviewer.                                                                                                       |
| `editorial_reviews`          | Target type/ID, decision, reviewer, timestamp, evidence and notes; immutable review history.                                                                                                                |
| `tombstones`                 | Public document/version ID, removal reason safe for publication, time, permitted replacement link, rights generation. Preserve no forbidden body.                                                           |

Enforce active-release ownership with composite foreign keys or equivalent transactional checks: an edition cannot activate another edition's release; a version cannot refer to a release from another edition. Apply equivalent ownership checks to subtype rows, notes and citations. Optional date fields remain null when unknown; imported date strings are retained verbatim with a separate parsed value. A content hash is over specified original UTF-8 field bytes, not Go's reserialized JSON. Preserve the original artifact hash separately.

### Corpus-specific tables

| Table                       | Main columns and invariants                                                                                                                                                                                                                                             |
| --------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `quran_surahs`              | Numbering scheme, surah number, approved names and expected numbered verse count. UNIQUE scheme/surah. Version the count evidence.                                                                                                                                      |
| `quran_verses`              | Document version UNIQUE, release ID, numbering scheme, surah, ayah, Arabic/translation/transliteration role. UNIQUE release/scheme/surah/ayah; enforce version/release ownership. One edition per language/role; join on scheme/surah/ayah, never row order.            |
| `quran_edition_conventions` | Edition, reading/script, basmalah rule and evidence, front-matter handling, font requirement if any. Unnumbered basmalah headings stay outside numbered ayat.                                                                                                           |
| `hadith_collections`        | Work UNIQUE, collection slug UNIQUE and source-specific edition inventory. No global report count.                                                                                                                                                                      |
| `hadith_sections`           | Edition release, source key, parent, kind `book/chapter`, exact title, number string, order. UNIQUE release/source key.                                                                                                                                                 |
| `hadith_entries`            | Document version UNIQUE, collection, section, source report number, in-book locator, source Arabic/English linkage keys. Preserve isnad/matn as supplied passages; null boundary if absent.                                                                             |
| `hadith_numbers`            | Hadith entry, named numbering scheme, exact number and original locator. UNIQUE entry/scheme/number; scheme lookup may yield multiple suffix records.                                                                                                                   |
| `grade_assertions`          | Hadith entry, named scholar/source, exact grade text, grade source work/edition/reference, assertion revision/date if known, provenance and review. No single canonical grade column. Controlled filter tags supplement exact wording and identify the selected grader. |
| `dua_entries`               | Document version UNIQUE, source numbering, context/category, reference text, repetition count nullable, count evidence locator. Arabic/English/transliteration are linked editions or explicitly attributed passages, not inferred translations.                        |
| `fatwa_entries`             | Document version UNIQUE, source answer ID, exact question and answer passage references, credited author/institution, publication data, original URL. Original question and answer are separately identifiable.                                                         |
| `book_sections`             | Document version UNIQUE, parent section, source section key, original title, volume string, printed page label nullable, pagination basis `print/digital/section`, artifact locator, OCR status. A digital offset is never promoted to a print page.                    |
| `dossiers`                  | Public slug UNIQUE, claim text, topic, editorial notes, review status, reviewer/date and revision. Owner-authored data; no generated scholarly attribution.                                                                                                             |
| `dossier_evidence`          | Dossier revision, immutable passage/version or approved external citation, relation `supports/responds/context/related`, context range and editorial note. Quotation rendering always rechecks current rights.                                                          |
| `citations`                 | Referencing passage/dossier, target document version/passage or external locator, exact source reference text, resolution state and evidence. Unresolved references remain unresolved.                                                                                  |

Citation display derives bibliographic fields from immutable edition/version records. Store only source-supplied references or reviewed editorial mappings. An asserted connection is not a newly authenticated report. Grade assertions and source notes also need their own provenance and rights; excluding a note from display must not manufacture a complete-edition claim.

### Search projections and indexes

`search_rows` contains one row per eligible passage with passage/version/release IDs, field role, language, normalizer version, normalized text, metadata text and alignment data for highlighting. It is derived and rebuildable. `passages.original_text` remains authoritative. Maintain two FTS5 indexes: normalized retrieval and exact-mode candidate retrieval; details are in [Search and citations](#search-and-citations). Do not index stored-but-not-indexable text.

Index foreign keys and common lookups: active releases by edition; versions by document/release; passages by version/order; Quran scheme/surah/ayah; hadith collection/scheme/number; source/status; edition/language; contributor role/agent; topic joins; grade scholar/tag/entry. Review `EXPLAIN QUERY PLAN` for actual representative queries. Avoid speculative indexes and redundant full-text copies.

### SQLite lifecycle and migration rules

Use transactional, numbered, embedded SQL migrations with checksums; apply them only through `migrate`. `serve` checks compatibility and refuses unknown/newer/unmigrated schemas. No automatic destructive migration, reset or network access. Back up before schema changes; prefer forward migrations. Recover a failed migration transaction or restore a verified backup rather than attempting unsafe automatic down migrations.

Use local disk, WAL and `synchronous=FULL` as the proposed durability default. [SQLite WAL documentation](https://sqlite.org/wal.html) describes concurrent readers with a single writer and the local shared-memory requirement; do not place the live database on NFS/SMB. Configure `foreign_keys=ON`, a bounded busy timeout and defensive/trusted-schema settings for **each physical connection**, using tested driver initialization. A one-time `PRAGMA` on a pooled handle is insufficient. Verify returned PRAGMA values.

Start with one writer connection and a bounded reader pool, proposed maximum four. Readers use query-only handles; their WAL shared-memory needs and directory permissions must be tested. Operator mutation commands share an application advisory lock and SQLite's own write transaction locking. Import, migration, restore and purge must not compete. Use short reader transactions, context deadlines and bounded result sets. Close rows/connections and handle commit/rollback/close errors. Measure WAL growth and schedule explicit checkpoint maintenance; never truncate a WAL underneath active connections.

### Synthetic import record

The following record demonstrates identity and provenance only. It is **invented test data, not a Quran verse, hadith, fatwa or scholarly quotation**. Reject it from production source manifests. Actual adapters use typed corpus-specific records rather than this example as a universal schema.

```json
{
	"fixture_only": true,
	"source_id": "synthetic-test-source",
	"source_revision": "fixture-v1",
	"work_id": "synthetic-work",
	"edition_id": "synthetic-english-edition",
	"upstream_record_id": "record-12a",
	"kind": "book-section",
	"language": "en",
	"original_text": "Synthetic fixture text for parser testing.",
	"locator": {
		"section": "section-12a",
		"volume": null,
		"printed_page": null
	},
	"artifact_sha256": null,
	"original_text_sha256": null,
	"parser_version": "fixture-parser-v1",
	"notes": [],
	"rights_status": "fixture-only"
}
```

Null checksums here are intentional placeholders. Real approved records require computed values. Hadith fixtures additionally include two conflicting named assertions and suffix numbering; Quran fixtures use artificial text labelled synthetic with real structural boundary keys, never pretend to be a usable Quran edition.

## Ingestion and publication

### Acquisition and parsing

1. Resolve an operator-approved source/edition manifest. Check all required capability grants and current terms before fetching or retaining body text. Local-file import does not bypass rights.
2. Fetch only configured HTTPS hosts/paths, or open an operator-selected local regular file. Save permitted originals in private staging while hashing and counting bytes. Never run upstream scripts or execute imported SQL.
3. Parse incrementally using source-specific Go structs and validators. Record source IDs, URLs, revision, record locator, original field hashes and parser version. Validate UTF-8, duplicate keys/IDs, field lengths, note references, sequence and expected coverage. Do not silently replace malformed bytes or truncate religious text.
4. Write a private staging database and report. Quarantine malformed records with safe error metadata; retain rejected text only if storage is allowed. A required Quran/collection integrity failure blocks the whole release, not just the bad row.
5. Compare staged records with the active edition: additions, removals, changed text/notes/grades, numbering, mapping and rights. Emit deterministic counts and hashes. Reviewed content never changes through an unattended upsert.
6. Owner/editor reviews the report and exact artifact hash. A proposed `import approve --run ID --report-sha256 HASH` records approval. `import promote --run ID` rechecks hashes, grants and review state before publication.

Dry-run may create temporary staging files only when storage permits; it never alters live content or activates a source. Reports default to counts/locators/hashes; body diffs require storage/display permission and remain private. A validation-only source cannot leak text through diagnostics.

| Format        | Native Go approach                                                                                      | Required precautions                                                                                                                                                                                                                     |
| ------------- | ------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| JSON/NDJSON   | `json.Decoder` tokens and one bounded record at a time; line-bounded JSONL.                             | Never decode a full corpus array into memory. Detect duplicate identifiers/keys as required, depth/record limits, trailing garbage and malformed UTF-8.                                                                                  |
| CSV/TXT       | `encoding/csv`, bounded `bufio.Reader`, explicit encoding/delimiter/header contract.                    | Preserve field bytes/text and multiline notes; never assume one line equals one verse unless format guarantees it.                                                                                                                       |
| XML           | `encoding/xml.Decoder` tokens with strict expected elements.                                            | Reject directives/DOCTYPE and unknown entity use; no custom external entity resolver. Bound nesting and text size.                                                                                                                       |
| ZIP/TAR/GZIP  | Standard archive/compression readers, streaming extraction where possible.                              | Reject absolute paths, `..`, links, device entries, duplicate destinations, excessive entries/ratios and expanded size. Do not trust advertised sizes.                                                                                   |
| SQLite export | Separate read-only handle and fixed allowlisted SELECTs.                                                | Treat the database as hostile input; disable extension loading, trusted schema and writes, cap rows/time, inspect expected tables, never execute its schema/triggers or ATTACH it to the library. Prefer CSV/JSON over opaque databases. |
| OpenITI       | Bounded line parser for metadata, headers, sections and page markers.                                   | Keep work/version URI, explicit page boundaries and source omissions. Review metadata placeholders and uncorrected OCR.                                                                                                                  |
| HTML          | Deferred `x/net/html` tokenizer/parser; reviewed block extraction.                                      | Keep permitted raw artifact and exact text/notes. Render escaped text or application-owned blocks; unsafe markup does not become trusted HTML.                                                                                           |
| EPUB/PDF      | Prefer publisher JSON/XML/TXT/EPUB text. EPUB is bounded ZIP/XML/HTML. PDF text extraction is deferred. | No general PDF/OCR dependency in MVP. If necessary, approve a separate operator-side conversion with tool version/hash, page map and human review; no additional runtime language.                                                       |

Proposed initial limits, to be adjusted per approved source: one network fetch at a time, two parser workers maximum, bounded channel of 32 records, 30-second request deadline, three attempts maximum for retryable failures, and Retry-After within an explicit command budget. Retry authorization does not include bypassing a block. Operator cancellation stops promptly and preserves a safe checkpoint. No repeated authentication/terms failures.

Every manifest defines compressed, expanded, record and nesting limits before fetch; absence fails closed. A provisional small-pack budget is 64 MiB compressed, 256 MiB expanded, 1 MiB per record, 10,000 archive entries, depth 64 and maximum 100:1 expansion. Larger known works need explicit per-source limits, not global unlimited reads. Reject oversized records with a report, never truncate them. The limits are engineering starting points, not measured corpus requirements.

### Atomic publication and updates

Use disk staging to keep large parsing outside the writer transaction. A single promotion transaction inserts the validated immutable release, updates subtype/provenance records, replaces affected eligible search rows/FTS entries, switches the edition's active release and advances the catalogue generation. Do not attach/execute an untrusted staging schema; read validated staging rows and use fixed prepared writes. Readers see the old complete release or the new complete release.

For multi-edition alignment packs, such as the three required Quran editions, activation is one reviewed pack operation only after independent key validation. It may be developed/tested edition by edition, but a complete M2 claim requires all three. Single-language partial availability must be labelled accurately.

An unchanged source/artifact/parser/options identity is a no-op on reimport. Same public record identity with new text becomes a new immutable version. Resumption uses a pinned artifact hash and record/page checkpoint; changed artifacts or parser versions invalidate the checkpoint. API resumption also requires a consistent upstream version, otherwise reacquire rather than mixing snapshots. JSON streams without seek-safe checkpoints can restart from the beginning and deduplicate staged keys.

If promotion fails, rollback includes index and active pointers. Recovery never activates an incomplete release. Interrupted parsing leaves a resumable or failed run, not visible content. A source update removes records absent from the **declared complete update scope**; a partial API page is not an instruction to delete the rest. Renumbering needs a reviewed crosswalk, not automatic reassignment. Dead links preserve the verified citation and last known URL/date; no guessed redirects or automatic replacement edition.

Rollback of a published release is an explicit transaction restoring a previously validated release/index, subject to current rights. It cannot revive withdrawn material. Import approval, index rebuild and rollback all recheck permissions.

### Withdrawal and purge

First disable source/edition visibility in a transaction and advance the rights/catalogue generation; remove search projections and invalidate application caches and dossier quote rendering. Recheck generation before returning responses so an in-flight stale snapshot does not disclose newly blocked text. A changed grant must suppress stored excerpts, print views, citation text exports and historical-version routes as well as normal readers.

Then an explicit purge removes permitted-to-delete original body data, indexes, staging/artifacts where no other allowed edition depends on them, cached files and owned exports. Preserve only allowed tombstone/provenance metadata. Shared artifacts require reference checks; disable the dependent records if retaining the shared bytes is forbidden. Logical deletion is not physical erasure: purge needs FTS secure-delete support, SQLite page/WAL cleanup or a verified clean-database rewrite, with exclusive maintenance and crash-safe replacement. Test recovery and disk-space failure before claiming erasure.

Track issued backup/export manifests. Operator-owned backups that contain withdrawn content must be deleted, quarantined or rebuilt per the permission requirement. An application cannot remotely recall copies already delivered to another party; record their recipients/obligations when distribution is authorized. Restore must apply the current withdrawal ledger before serving, preventing old backups from resurrecting blocked text.

## Search and citations

### Reference-first retrieval

Parse reference forms before lexical search, including Arabic-Indic and Persian digits. `2:255` resolves through the Hafs verse key; `Sahih al-Bukhari 1` resolves a collection alias and named numbering scheme. Validate all ranges and suffixes. Ambiguous edition/numbering aliases produce a choice, not a silently chosen report. Exact-reference results rank first and show the selected edition. Do not resolve a quoted passage to a Quran/hadith reference by approximate similarity alone.

Proposed ranking tiers: direct reference, exact literal phrase, normalized phrase, all query terms, then explicit curated alias expansion. Within a tier use FTS5 BM25 and field weights for title/reference/context versus body, with stable document ID tie-breaking. [FTS5 documentation](https://sqlite.org/fts5.html) explains phrase queries, BM25 and tokenizers. Weights are relevance parameters to tune against reviewed queries, not a judgment of religious authority. No automatic fuzzy cross-language semantic search in MVP.

### Arabic, English and transliteration

`unicode61` is a tokenizer, not Arabic normalization or an Arabic stemmer. Its documented Latin diacritic option does not define the desired Arabic behavior. Combining marks can also affect token boundaries. Do normalization explicitly in Go into separate fields and version it.

| Mode            | Proposed behavior                                                                                                                                                                                                                                                                  |
| --------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Exact           | Preserve original letters, diacritics and punctuation. FTS candidate index uses `unicode61 remove_diacritics 0` with combining-mark categories included. Verify a literal UTF-8 match against original text before returning an exact result; FTS alone is not proof of exactness. |
| Arabic normal   | Search projection with reviewed Unicode canonical normalization, explicit Arabic vocalization/Quran annotation mark removal and tatweel removal. Preserve base letters initially. Test a documented codepoint set rather than deleting every nonspacing mark in all scripts.       |
| Arabic expanded | Optional labelled variants for alef/hamza/alef-wasla and ya/alef-maqsura, only after relevance review. Never globally conflate ta marbuta/ha or change display Arabic. Exact/strict results remain accessible.                                                                     |
| English         | Case-folded word and phrase retrieval using unicode61; no automatic stemming in the initial index. Porter is English-specific and can be evaluated later on a separate projection.                                                                                                 |
| Transliteration | Separate Latin case/diacritic folding, retaining original transliteration. Curated aliases link `tawḥīd`, `tawhid`, `tawheed` and approved Arabic topic aliases. Do not claim automatic translation of arbitrary English/Arabic queries.                                           |

Uthmani versus ordinary Arabic spelling can need explicit, tested aliases beyond mark removal. Any letter-expansion match is labelled. False-positive tests include distinctions such as `علم`/`ألم`, `رحمة`/`رحمه` and `على`/`علي`; exact mode must not merge them. Removing marks legitimately loses vocalization distinctions in normalized search, so the UI explains that loss and offers exact mode.

Query interface: words and quoted phrases, with structured URL/form filters for type, scholar, work, edition, collection, topic, language, source and named grader/grade. Initially all terms use AND; aliases expand only through reviewed dictionaries. Parse to a small typed query tree, reject unmatched quotes/unknown syntax, limit to 256 runes, 16 terms and bounded phrase lengths. Compile only validated literal tokens into quoted FTS syntax with correct quote escaping, and bind the resulting expression as a SQL parameter. Never pass raw user input to MATCH or interpolate SQL identifiers/FTS operators. Column/sort/filter choices come from application enums. Limit wildcards, OR fanout and query runtime; initially no user-controlled FTS operators or leading wildcard.

Return 20 results by default, maximum 50. Use deterministic cursors containing generation, tier, score and ID; reject/restart stale-generation pagination. Exact-mode postfiltering must happen before result counting/cursor selection. Bound candidate scans and report narrowing instructions if a query exceeds its budget; do not return an incomplete set as an exhaustive exact result. Avoid expensive full counts unless measured acceptable.

### Index and snippet safety

Keep only currently published, index-permitted and display-permitted passage bodies in the user-facing FTS projection. Index approved factual metadata separately for link-only records. A source whose text may be stored/indexed privately but not displayed does not participate in public body search. Apply rights checks again when fetching reader text and citations. Historical releases do not affect active search scores.

Normalized offsets do not match original Arabic bytes after marks are removed. Maintain a rune/byte span map or re-match candidates against the original within a bounded passage; test combining sequences. Never display FTS `snippet()` output taken from normalized text as a religious quotation. Render a contiguous original extract with visible truncation markers outside the quotation, full context link and attribution. If correct highlighting cannot be established, show an unhighlighted original extract. Escape all text and insert only application-owned `<mark>` elements. No missing-source or link-only answer snippets.

Group duplicate display hits by logical document within the same edition. Offer parallel editions/translations as separate records with explicit mapping evidence. Do not deduplicate different reports, omit differing grades or replace one edition's passage with another's text. Dossier results are separately labelled editorial curation, not a generated conclusion.

### Required query behavior

| Query                                     | Expected behavior to test                                                                                            |
| ----------------------------------------- | -------------------------------------------------------------------------------------------------------------------- |
| `2:255`, `٢:٢٥٥`, `۲:۲۵۵`                 | Same validated verse reference, first result; edition identities retained.                                           |
| `البِدْعَة`                               | Exact mode retains marks; normalized mode also finds cleared matching unvocalized forms without changing display.    |
| `tawḥīd`, `tawheed`                       | Same approved alias/topic group with expansion label; preserve literal matches and source words.                     |
| `Sahih al-Bukhari 1`                      | Named collection/reference resolver; no guessing which numbering scheme if ambiguous.                                |
| `wiping over socks`                       | Approved English passages/metadata containing the terms; quoted phrase narrows. No invented ruling if none imported. |
| `morning adhkar`                          | Approved Hisn/category aliases where present; show missing/partial collection coverage honestly.                     |
| FTS punctuation, empty query, huge tokens | Safe validation/400 or bounded empty-state behavior, never raw FTS errors or uncontrolled scans.                     |

### Stable citations

Citation identity includes source/provider, author, work/collection, edition/translation, exact locator, version, original URL and a local stable permalink. Public-friendly routes may resolve the active release, while copy citation always adds immutable edition and revision identity. For example, proposed `/quran/2/255?arabic=EDITION&translation=EDITION&revision=RELEASE` records actual displayed versions. The ordinary two-number route must visibly identify its current editions.

Hadith route `/hadith/{collection}/{edition}/{source-id}` keeps suffix IDs. A short `/hadith/{collection}/{id}` is only an alias resolver and displays an edition choice when necessary. Books use `/books/{work}/{edition}/{section}`; print page is added only if verified. Old version links remain readable only while current permissions allow; otherwise return a 410 notice with permitted bibliographic metadata. Changes never redirect an old quotation silently to altered text.

Proposed citation shape *(placeholders, not a completed citation)*:

```text
AUTHOR, WORK, EDITION / TRANSLATOR, SOURCE LOCATOR.
Provider: SOURCE; revision: REVISION; original: SOURCE URL.
Salafipedia: IMMUTABLE LOCAL PERMALINK.
```

A metadata-only copy action can remain available under its own grant. Including quotation text in copied/downloaded citations requires the relevant text export permission. If notes/edition metadata are required by the licence, retain them in the export. Plain-text citation copying works without JS through a selectable form; JS may add clipboard convenience. No mass content export in MVP.

## Web interface

Global navigation and a low-detail reader sketch:

```text
Salafipedia                         Arabic | English
Search [reference, words or phrase] [Search]
Quran | Hadith | Duas | Fatawa | Books | Scholars
Topics | Evidence | Refutations | Sources

Quran > Al-Baqarah > 2:255
Arabic edition [selected]   Meanings [Hilali-Khan + version]
[Arabic text: RTL, original source]
[English meanings: LTR, original source]
[Transliteration: separately attributed, when available]
Notes [all source notes]     Previous | Next | Surah
Source and edition details   Copy citation   Print
```

This is a layout sketch, not a source quotation. Missing text is a visible unavailable panel, never a generated placeholder in a real edition. Quran meanings and transliteration have distinct labels. A reader can hide an edition panel without altering the default requirement or joining by array position.

| Route                                                                    | Purpose                                                                    |
| ------------------------------------------------------------------------ | -------------------------------------------------------------------------- |
| `/`                                                                      | Search and direct access to sections, with actual coverage.                |
| `/quran`, `/quran/{surah}`, `/quran/{surah}/{ayah}`                      | Surah/verse browsing and explicit edition selection.                       |
| `/hadith`, `/hadith/{collection}`, `/hadith/{collection}/{edition}/{id}` | Collection/book/chapter navigation and exact report.                       |
| `/duas`, `/duas/{id}`                                                    | Reviewed contexts/categories and original references/counts.               |
| `/fatawa`, `/fatawa/{source}/{id}`                                       | Local Q&A or clearly identified external-only catalogue entry.             |
| `/books`, `/books/{work}/{edition}/{section}`                            | Edition table of contents, page/section navigation, context.               |
| `/scholars/{slug}`, `/topics/{slug}`                                     | Approved author/topic catalogue and enabled works.                         |
| `/evidence`, `/search?q=...`                                             | Shared search service; evidence page emphasizes filters/references.        |
| `/refutations`, `/refutations/{slug}`                                    | Reviewed dossiers with quoted source passages and editorial relationships. |
| `/sources`, `/sources/{id}`                                              | Attribution, terms, revisions, scope, omissions and last verification.     |
| `/healthz`                                                               | Minimal liveness; no paths, queries or source secrets.                     |
| `/readyz`                                                                | Database/schema/read-query readiness; no network dependency.               |

Example result *(synthetic UI example; no fabricated religious quotation)*:

```text
Match: direct reference    Type: Quran
Al-Baqarah 2:255
Arabic: [approved edition/version]
Meanings: Hilali-Khan [approved edition/version]
[contiguous permitted original extract would appear here]
Source: [verified URL] | Read verse and notes | Copy citation
```

Hadith results additionally show collection, edition-specific number, book/chapter and each relevant named grade/source. Books show actual author/translator/edition and print locator or clearly marked section locator. Fatawa show credited author/institution and source date/uncertainty. Every search page explains mode/ranking and local coverage; link-only results cannot imply that their answer body was searched.

Use semantic HTML, real links/buttons, skip navigation, visible focus, labelled filters, keyboard operation, useful page titles and form error messages. Target WCAG 2.2 AA, with manual keyboard/screen-reader review; no certification is claimed. Use `lang="ar" dir="rtl"` for Arabic, `lang="en" dir="ltr"` for English and `bdi` for mixed identifiers. Preserve direction controls in originals but isolate their display so imported text cannot reorder surrounding controls/citations. Test mobile stacking, long references, notes, zoom and print pagination.

Use system fonts initially. If Uthmani glyph testing shows missing marks or shaping problems, select a compatible locally served font with an inspected redistribution licence and exact version; font choice must match the source text encoding. Never insert a downloaded font/CDN merely by assuming it is free. JS is optional for clipboard or panel preferences, not reading/search. No remote embeds, trackers, ads or mandatory service worker/cache.

## CLI and configuration

One executable with standard `flag` subcommand parsing; avoid a CLI framework. The following commands are planned, not available now.

| Command                                        | Intended behavior and safe default                                                                                           |
| ---------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------- |
| `serve`                                        | Loopback HTTP; require compatible migrated database; no writes/imports/network fetch.                                        |
| `migrate`                                      | Show pending migrations; apply explicitly with exclusive operator lock and prior backup.                                     |
| `sources list`                                 | Status, edition/coverage and capability decisions; `--json` for automation.                                                  |
| `sources verify --source ID`                   | Validate local manifest/terms evidence/hashes; `--online` explicitly checks approved endpoints and current version metadata. |
| `import --source ID --file PATH --dry-run`     | Rights/schema/integrity validation, private report, no live publication.                                                     |
| `import --source ID --file PATH`               | Stage permitted records and diff; does not silently approve them.                                                            |
| `import --source ID --network`                 | Explicit approved provider retrieval; no arbitrary `--url`. A source without a fetch grant fails.                            |
| `import approve --run ID --report-sha256 HASH` | Record the authorized review of an exact validation report/artifact set.                                                     |
| `import promote --run ID`                      | Atomic release/index publication after approval and rights recheck.                                                          |
| `import resume --run ID`                       | Resume only against unchanged artifact/parser/options; otherwise fail with instructions.                                     |
| `index rebuild`                                | Build and validate a replacement eligible projection in a transaction; preserve the old usable index on failure.             |
| `verify`                                       | Foreign keys, database integrity, original hashes, edition counts, citations and FTS consistency; offline by default.        |
| `backup --output PATH`                         | Consistent private snapshot plus permitted artifacts/manifests, checksums and withdrawal ledger.                             |
| `restore --file PATH --data-dir NEW_PATH`      | Validate into a new empty destination; apply current withdrawal rules, verify before activation. No default overwrite.       |
| `sources withdraw --source ID`                 | Immediately suppress body/index/export and dependent dossier quotations.                                                     |
| `sources purge --source ID --confirm ID`       | Show affected resources, then explicit physical-content cleanup under exclusive maintenance.                                 |
| `releases rollback --edition ID --release ID`  | Restore a previously valid release only if still allowed.                                                                    |

Common flags: `--data-dir`, `--manifest`, `--json`, `--timeout`; source-specific byte limits come from the reviewed manifest. Unknown flags or incompatible options fail. Proposed exit codes: 0 success/no-op, 1 operation failure, 2 usage/configuration, 3 source permission/admission blocked, 4 integrity/validation failure, 130 interrupted. JSON reports include a stable error code and run ID, not religious body text or credentials. Use `log/slog` with structured progress counts, errors and durations.

| Variable                      | Proposed default                                                     | Validation                                                                                       |
| ----------------------------- | -------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------ |
| `SALAFIPEDIA_DATA_DIR`        | `$XDG_DATA_HOME/salafipedia` or user home `.local/share/salafipedia` | Resolve explicitly; writable private local filesystem, outside web root.                         |
| `SALAFIPEDIA_LISTEN`          | `127.0.0.1:8080`                                                     | Valid host/port. Public binding is an explicit operator configuration.                           |
| `SALAFIPEDIA_BASE_URL`        | `http://127.0.0.1:8080`                                              | Canonical origin for copy links; validate scheme/host, never derive from untrusted Host headers. |
| `SALAFIPEDIA_LOG_LEVEL`       | `info`                                                               | Known levels; no search-body/query logging by default.                                           |
| `SALAFIPEDIA_READ_TIMEOUT`    | `10s`                                                                | Positive bounded duration.                                                                       |
| `SALAFIPEDIA_WRITE_TIMEOUT`   | `15s`                                                                | Positive bounded duration.                                                                       |
| `SALAFIPEDIA_TRUSTED_PROXIES` | empty                                                                | Explicit IP/CIDR allowlist; forwarded headers ignored otherwise.                                 |
| Provider API credentials      | unset, adapter-specific                                              | Only add for an approved API; read from environment/private config and redact.                   |

Proposed HTTP additional limits: 5-second header timeout, 60-second idle timeout, bounded headers/body, 2-second search context budget and bounded concurrent searches. Refine through measurements. No `.env` parser is needed; `.env.example` is a nonsecret environment reference. Document precedence as explicit flags over environment over safe defaults.

## Security and operations

### Threat model

Assets: exact religious text, trustworthy citations/grades, permission evidence, local files and operational availability. Trust boundaries: operator configuration, downloaded/local datasets, provider network responses, web requests and copied/restored backups. Imported books, HTML, issues and dataset instructions are untrusted data, never agent or operator commands.

| Threat                             | Minimal control and required test                                                                                                                                                                                                                                                                                                           |
| ---------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| XSS / hostile HTML                 | `html/template` autoescaping; no imported trusted HTML. Application-owned markup only; CSP forbids scripts/objects/frames from imported sources. Test event attributes, SVG, unsafe URL schemes and malicious notes/snippets.                                                                                                               |
| SQL / FTS injection                | Fixed parameterized SQL, typed query compiler, enum sort/column choices and small query budget. Fuzz quotes/operators/control characters.                                                                                                                                                                                                   |
| SSRF / redirect / DNS rebinding    | HTTPS host/path allowlist, no credentials in URLs, validate every redirect and resolved address, reject private/loopback/link-local/multicast/reserved addresses. Connect to an approved resolved address while validating TLS hostname; revalidate new resolutions. No arbitrary user URL fetch. Test redirect chains, IPv6 and rebinding. |
| Archive/file escape                | Reject links/traversal/device entries and enforce actual expanded limits; use rooted filesystem operations to prevent symlink races. Test ZIP/TAR edge cases and path encodings.                                                                                                                                                            |
| Hostile SQLite/import schema       | Separate read-only input, extension loading disabled, defensive/trusted-schema policy, no execution of input SQL and fixed selects. Test malicious views/triggers, excessive blobs and malformed databases.                                                                                                                                 |
| Parser resource exhaustion         | Streaming, per-source body/record/depth/count limits, deadlines, cancellation and bounded workers. Test malformed UTF-8, compressed bombs, deeply nested JSON/XML and giant lines.                                                                                                                                                          |
| Administrative exposure            | No import/write endpoints. Unprivileged account, private data files and explicit CLI lock. Public reader behind TLS proxy, optional proxy authentication for operator needs.                                                                                                                                                                |
| Citation/grade poisoning           | Original hashes, immutable versions, required provenance and human acceptance. No automatic trust in repo labels, guessed mappings or reported grades.                                                                                                                                                                                      |
| Restricted content leakage         | Capability checks in index, reader, snippet, citation, dossier, historical version, print and restore paths; generation invalidation. Test each path after withdrawal.                                                                                                                                                                      |
| Data loss / partial update         | WAL, full synchronization, transactional publication/migrations, disk-full handling, verified backups and restore drills. Test process interruption before/during commit.                                                                                                                                                                   |
| Dependency/build compromise        | Pin modules/checksums, review transitive licences/advisories, verify modules, no executing upstream download scripts or dynamic extensions.                                                                                                                                                                                                 |
| Search privacy / denial of service | No analytics or routine query logging; request/result/concurrency limits and loopback default. Avoid attacker-controlled absolute links through Host/Forwarded headers.                                                                                                                                                                     |

Suggested CSP: `default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self'; font-src 'self'; connect-src 'self'; object-src 'none'; frame-src 'none'; base-uri 'none'; frame-ancestors 'none'; form-action 'self'`. Keep JS/CSS in local files. Also set `X-Content-Type-Options: nosniff`, a restrictive referrer policy and suitable permissions policy. HSTS belongs at the correctly configured TLS proxy, not plain local HTTP. No permissive CORS. CSRF and authentication must be designed before any future web mutation feature; CLI-only MVP has none.

### Native deployment

After approval, build with `CGO_ENABLED=0 go build -trimpath -o bin/salafipedia ./cmd/salafipedia` on qualified targets. Install the binary/assets as one executable; database and source packs stay separate. No SQLite CLI, Node, Python, Docker or external search server required at runtime. Document exact native build/test hosts, linked licences and binary hashes. Do not ship copyrighted corpora in source releases by default.

Run as an unprivileged user on a private local data path. Linux systemd and FreeBSD rc.d examples are optional M6 deliverables, with absolute paths, safe environment configuration and graceful SIGTERM handling. Service account creation/system installation is an operator action; no sudo/doas or remote hosts are authorized here. Public access requires explicit binding and a TLS reverse proxy. Trust proxy headers only from configured addresses. Offline mode must work with outbound access disabled after import.

### Backup, restore and recovery

M6a uses a versioned private directory and an independently controlled ledger. Backup creation uses the stopped-service lock. Only the current ledger and independently trusted head can authorize restorable state. Adopt only the known live predecessor. Restore checks storage before copying, applies the restrictive suffix before service, and requires a fresh provider verification where current-version terms apply. Scoped withdrawal updates both historical visibility and search atomically after committing the ledger. Physical purge requires a separately qualified reconstruction. [Backup](BACKUP.md) · [Restore](RESTORE.md) · [Withdrawal](WITHDRAWAL.md)

For the first version prefer a **stopped-service backup**: acquire exclusive maintenance lock, close all application database handles, checkpoint/close WAL through SQLite, verify success, then copy the consistent closed database, source manifest/review records, permissions, withdrawal ledger and permitted immutable artifacts. Include a format/schema/application version manifest and SHA-256 for each file. Do not claim a live copy of only `library.sqlite` is safe when its WAL contains committed data. SQLite documents consistent online backup as a future alternative in its [backup API](https://sqlite.org/backup.html).

Default backups are local/private, not public dataset exports. Permission checks apply to stored bodies and any distribution destination. Operators choose retention, encryption and offsite storage within their grants. Unknown retention requirements block deletion of the last known good backup except explicit withdrawal obligations.

Restore to a new directory only: verify manifest/hashes and path safety, check schema compatibility, apply the current external withdrawal ledger, run `integrity_check`/`foreign_key_check`, text/count/citation/index checks, then start on loopback for smoke testing before explicitly switching the service path. Preserve the existing directory for rollback only where retention is allowed. Do not merge an old WAL into a restored snapshot or replay source jobs automatically.

On startup after a crash, allow SQLite's own recovery and refuse serving on integrity/schema errors. Provide explicit offline diagnostics and restore instructions. Do not delete sidecars, reset the database or fetch a replacement corpus automatically. Recovery tests include interrupted backup/restore, disk exhaustion, bad hashes and incompatible newer backups.

## Verification and performance

### Required correctness suites

| Area         | Acceptance evidence                                                                                                                                                                                                                            |
| ------------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Quran        | Exactly 114 surahs and 6,236 numbered ayat per required edition, correct per-surah keys, duplicates/gaps rejected, basmalah conventions verified, all translations/transliteration aligned by keys, source strings/notes round-trip unchanged. |
| Hadith       | Edition-specific counts/omissions, numeric suffixes, chapter boundaries and reviewed bilingual crosswalks; differing grades retained with named sources/references; unknown is not sahih.                                                      |
| Duas         | Exact text, source references and attested repetitions; missing transliteration/reference remains missing; category assignments show editorial provenance.                                                                                     |
| Books/fatawa | Genuine author/translator/publisher/date/edition; source question/answer separation; print page versus digital section; OCR uncertainty and removed material visible.                                                                          |
| Import       | Idempotency, resumable pinned artifacts, duplicate keys, stale API versions, malformed-input rollback, cancelled jobs, no partial release, source update/renumbering diff and no-op repeat import.                                             |
| Rights       | Unknown/denied capability gates at every boundary; link-only records cannot produce body snippets; withdrawal suppresses historical/dossier/copy/print/export paths; purge/restore cannot resurrect blocked material.                          |
| Search       | All example queries above, Arabic combining marks and digit forms, alias ambiguity, false normalization matches, phrase verification, deterministic pagination/ranking and original-text highlighting.                                         |
| Storage      | Every pooled connection enforces foreign keys; migrations/checksums, FTS integrity, transactional activation, lock contention, cancellation, WAL reopen and crash/disk-full recovery.                                                          |
| Web/offline  | httptest routes/escaping/limits/headers, no outbound request on serve/search, broken-source link states, original citation resolution, keyboard/zoom/mobile/RTL/LTR and print review.                                                          |
| Portability  | Native Linux/FreeBSD reader/import/FTS/backup cycle on documented hosts; cross-builds separately recorded; no extra runtime process required.                                                                                                  |

Use table-driven `testing` and `httptest`, temporary SQLite databases and deterministic fixtures. Add fuzz targets for query compilation/reference parsing, Arabic normalization/span maps, path/archive handling and parser boundaries. Keep tests behavior-based; do not mirror internal implementation or copy unlicensed source dumps. Where genuine religious text is necessary, use small explicitly permitted fixtures and retain notices. Synthetic fields must be visibly artificial. Human reviewers compare source samples and scholarly attributions; tests cannot certify religious authenticity.

After application code exists, required commands are `gofmt` on changed Go files, `go test ./...`, `go vet ./...`, `go build ./cmd/salafipedia`, `go test -race ./...` on a supported native environment and `govulncheck ./...` where available. Add `go mod verify` to dependency acceptance. The [Go race detector](https://go.dev/doc/articles/race_detector) requires supported targets and a C compiler even when the production driver is CGO-free; document that development-only requirement. Report each skip with reason. No application tests or driver experiments have run during this planning task.

### Measurements

Target, not promise: p95 under 300 ms for typical local searches on a documented test system. Define the benchmark corpus by approved source versions, counts, language distribution and hashes. Include Quran plus realistic approved hadith/book packs; synthetic large fixtures can test engineering limits but cannot establish real-corpus search relevance.

Record CPU/cores, RAM, OS/filesystem/storage, Go/driver/SQLite versions, application commit, dataset/index bytes and connection/normalizer settings. Measure cold and warm runs separately, direct references, short/long Arabic phrases, English terms, aliases, filters, broad queries and concurrent readers. Use a fixed reviewed query set and repeated runs; report median/p95/p99, failures and timeouts, including exact-mode postfilter cost. Avoid using a hot single query as the whole benchmark.

Measure peak resident memory, allocations, import wall time/records per second, staging/WAL size, database/index/artifact size, binary size and backup/restore time. Test incremental imports and withdrawal with readers. Compare memory at increasing input sizes to confirm bounded processing. Use Go benchmarks/profiles and documented native OS measurements; profiling endpoints are private/development-only. No RAM/disk recommendations or latency claims until measured. Tune indexes/tokenization/batch sizes only against evidence.

## Implementation milestones

The owner has approved the roadmap and authorized M0, M1a and subsequently M1b on Linux, carrying the native FreeBSD gate. Each milestone is a sequence of small file-by-file changes with review opportunities. A schema, dependency or source-policy departure returns to review. Qualitative scope indicates complexity, not invented dates or effort estimates.

| Milestone                      | Dependencies and proposed files                                                                                                                              | Acceptance and review gate                                                                                                                                                                                     | Scope                                             |
| ------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------ | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------- |
| M0: approval and qualification | These docs; later approved entries in `sources/manifest.json`, permitted fixtures/notices in `testdata`.                                                     | Owner approves architecture/schema/editorial criteria, initial registry and exact intended uses. Source-specific rights/fixture evidence recorded; unresolved corpora stay disabled. No bulk content required. | Research and editorial decisions.                 |
| M1a: portability experiment    | M0 architecture approval; minimal `go.mod`, `go.sum`, store/FTS tests with synthetic data.                                                                   | Native Linux/FreeBSD FTS5, transaction/cancellation/WAL/backup evidence; dependency/licence/vulnerability review. Review driver before finalizing schema.                                                      | Small code, material validation.                  |
| M1b: native scaffold           | M1a; `cmd`, `app`, `config`, `store/migrations`, `rights`, `web` templates/assets, minimal README/ISC/.gitignore/.env.example and CI.                        | Unprivileged loopback server, migrations/health/readiness, bounded config/SQL, source gating and offline synthetic browse; required Go checks pass. Review initial migrations and headers.                     | Moderate foundation.                              |
| M2: Quran                      | M1 and individually cleared Arabic/Hilali-Khan/transliteration sources; Quran adapter, typed tables, reader/citation/basic search tests.                     | All three required editions pass 114/6,236 key alignment, basmalah/notes/hash checks and bilingual display/source review. If any edition is blocked, report partial progress and leave M2 acceptance open.     | Moderate engineering; source review may dominate. |
| M3a: hadith                    | M1 foundation; after M2 implementation review, cleared collection fixtures and permission-backed API/files. Hadith adapter/models/readers/grades/crosswalks. | Six Arabic/English collection editions qualified individually, authentic locators and separate grades, known references and failure cases tested. Extension coverage separately labelled.                      | Larger source-specific work.                      |
| M3b: Hisn                      | M3 review checkpoint; cleared Hisn edition, dua adapter/reader/context/count tests.                                                                          | Arabic/English/sourced transliteration, genuine references and attested counts; complete-edition evidence. Null derivative fields never invented.                                                              | Moderate, rights/edition dependent.               |
| M4a: scholars and classical books | Reviewable scholar identities, independent book editions, OpenITI and local JSONL imports. | Versioned readers and correct print/digital citations. At least one qualified and reviewed classical work for content acceptance. | Engineering approved. Wasitiyyah admission verified. |
| M4b: contemporary works and fatawa | Edition-specific permission for contemporary writing, commentary and Q&A. | Source-backed texts with preserved question, answer, author, date and references. | Engineering approved. |
| M4c: IslamQA.info and content administration | Factual linked records and terminal review, exact approval, publication and production transfer. | Link-only unless the applicable permissions are established. Preserve prior reviews and published content. | Engineering approved. |
| M5a: Unified Evidence Finder | Admitted corpus packs and shared verified references. | Multilingual retrieval, traceable citations and permission-sensitive cross-corpus evidence. | Engineering approved. |
| M5b: Refutation Library | Reviewed claims and source-backed dossiers. | Attributed arguments, counterpositions and context, without generated religious conclusions. | Engineering approved. |
| M6a: operational administration and recovery | Stopped private backups, new-directory restore, trusted withdrawals, maintenance and safe release rollback. | Verified production-copy and synthetic operations with physical purge qualified separately. | Engineering approved. |
| M6b: native qualification and hardening | Native tools, load measurement, operational diagnostics and safe withdrawal constraints. | Reproducible Linux and native FreeBSD evidence where available. | Authorized. |
| M6c: deployment checkpoint | Separate authorization and operational gates. | Deployment procedures reviewed against actual qualification evidence. | Pending owner review. |

Corpus clearance can proceed independently after M0, but each implementation milestone has its own review checkpoint. A blocked source does not justify broadening scope or rewriting the architecture. The owner may approve completing infrastructure with synthetic fixtures while external permissions are pending; that does not close a corpus milestone. Release notes must list actual enabled content, missing editions and untested platforms.

## Owner decisions and next step

Approval record: the owner accepted the architecture, database model, content policy, source selection criteria, versioned registry, citation model, transactional publication approach and roadmap on 2026-11-30. The initial project is noncommercial. No source was thereby admitted. Remaining decisions are:

1. Provide a separately authorized native FreeBSD qualification environment or run the documented tests there. No remote access is authorized now.
2. Name reviewers for attributions, bilingual text, transliteration, grades and dossiers. The named scholars remain work-specific candidates, not automatic imports.
3. Resolve edition-specific rights, human-reviewed transliteration and provider update obligations before public display. Noncommercial use alone does not clear these gates.
4. Decide whether to pursue Sunnah.com access and any IslamQA full-text permission. Outreach, credentials and full-text acquisition require separate authorization.

M4c uses the shared local fatwa contract for any future permission-qualified IslamQA edition. The current release stores curated metadata only. Guided approvals and publication reuse the existing exact report and release model. The [operator guide](QUICK-START.md) describes the current production recovery path. A unified Evidence Finder and Refutation Library remain separate milestones.

M5a uses the [documented retrieval tiers](SEARCH.md), permission-scoped context links and reviewed topic classification. The [approved editorial policy](EDITORIAL-REVIEW.md) preserves the same approval and release schema. No new migration is required.

M5b establishes [dossier authoring and qualified review](DOSSIER-AUTHORING.md), the [Refutation Library](REFUTATIONS.md) and [migration 007](SCHEMA.md#m5b-dossier-revisions-and-publication). The existing 300 ms concurrent search p95 remains an operational objective. Evidence projection rechecks and no source body duplication are required before optimizing read paths.

M6a added backup format 1 and migration 008. The owner adopted the canonical library, established its independent ledger and completed a new-directory restore drill. Routine backups and further drills continue using the existing lineage. [Operator guide](QUICK-START.md) · [Qualification](OPERATIONS-VALIDATION.md)


M6b retains schema 008 and the independent withdrawal ledger. The measured four-reader production-copy workload meets the concurrent search target on the documented Linux host. Native FreeBSD execution, physical purge qualification and hosted CI evidence remain open before deployment readiness. [Measured workload](PERFORMANCE.md) · [Native qualification](FREEBSD-QUALIFICATION.md) · [Physical purge](PURGE-VALIDATION.md)

## M7 content expansion

The owner approved M6b engineering and prioritized edition acquisition ahead of permanent deployment. M7a implements a terminal Source Manager, edition registration and rights recording, bounded individual and batch staging, review and independently authorized publication, and reviewed exact-version bilingual reading. The first acquisition batch is foundational Arabic texts plus individually cleared English originals. Keep the deployment and native platform gates open. [Operator workflow](SOURCE-MANAGER.md) · [First acquisitions](FOUNDATIONAL-WORKS.md)

M7b is a separate canonical hadith acquisition decision. Start with exact Bukhari and Muslim edition and permission evidence, then the other canonical collections. Expand supplementary hadith, supplications and scholarly literature through independently qualified editions. Corpus expansion and public deployment require their respective owner decisions. [Current coverage and queue](CORPUS-COVERAGE.md)
