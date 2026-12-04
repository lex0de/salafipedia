# Salafipedia implementation progress

Updated 2026-12-03. **M7a ready for engineering and edition review.** Baseline `edebaa9` implements approved M6b. The canonical production library and its independent ledger were preserved. Native FreeBSD, physical purge, power-loss testing and hosted CI remain open.

## M7a implementation record

- The Source Manager provides filtered inventory, holder evidence and operator rights scope, validated registry proposals, bounded local or provider acquisition, batch review inspection and independent batch publication. It uses the existing review, authorization and withdrawal checks. Registry revision 8 preserves all 47 previous source specifications and adds 16 scoped foundational records. [Source Manager](SOURCE-MANAGER.md) · [Corpus coverage](CORPUS-COVERAGE.md)
- Eight Arabic OpenITI originals and two unchanged English publisher PDFs were acquired. Seven Arabic stages passed structural validation and revalidation with 1,616 reading units. Their exact reports await qualified review. Tadmuriyyah remains parser-blocked. English edition leads cover all nine priorities and no new real bilingual pair was admitted. [Artifacts and English edition evidence](FOUNDATIONAL-WORKS.md) · [Review and publication commands](SOURCE-ACQUISITION.md)
- The book reader supports independent editions and exact reviewed Arabic-English navigation, stacked and side-by-side layouts, and separate attribution and quotation controls. Firefox verified the synthetic pair at desktop and mobile widths. Existing Quran and Wasitiyyah publications and approvals compared exactly on a private migrated restore. [Bilingual editions](BILINGUAL-EDITIONS.md) · [Validation](CONTENT-EXPANSION-VALIDATION.md)
- Linux CGO-free, full race and final targeted race checks passed, along with vet, module verification, bounded fuzzing, vulnerability scanning and native smoke. Four CGO-free builds succeeded. Private staging alongside restored production measured 93.78 ms four-reader p95 on the documented local workload. M7b canonical hadith acquisition remains a separate permission and edition qualification decision. [Executed evidence and build sizes](CONTENT-EXPANSION-VALIDATION.md)

## M6b implementation record

- Availability summaries are generation-aware and follow provider expiry and restoration holds. Four-reader mixed p95 in the reproducible production-copy workload improved from 574.20 to 97.70 ms. No storage or ranked-search schema change was required. [Performance](PERFORMANCE.md)
- The portable native script passed the Linux/amd64 full CGO-free and race suites, SQLite qualification, stopped backup, restoration, withdrawal, current-ledger replay and graceful loopback shutdown. Four CGO-free builds repeated byte for byte. FreeBSD runtime remains pending. [Qualification](FREEBSD-QUALIFICATION.md) · [Build records](RELEASE-READINESS.md)
- Restore identifies malformed and stale ledger heads, database and lock files reject hard links, artifact reads fail promptly on nonregular files, and vacuum requires rights to create its temporary copy. Purge reports staged rows and retains its execution restriction. [Purge and security](PURGE-VALIDATION.md)
- The actual production database, artifact hashes, independent ledger and existing registrations matched before and after. The owner recovery drill is already present. A second private backup and restore preserved the original passages, exact approvals, reports and versioned citations. [Operational evidence](OPERATIONS-VALIDATION.md)
- Native Firefox verified Quran and dossier reading at 1280 and 390 pixels, including keyboard focus, mixed direction and 200% layout zoom after a navigation wrapping fix. [Accessibility checks](OPERATIONS-VALIDATION.md#security-and-accessibility)

## M6a implementation record

- Added format-1 stopped backups, registered inventory, verification and new-directory restore. Migration 008 binds activation to the trusted external withdrawal ledger and data directory. Installed source registry revision 7, Go 1.27.4, modernc.org/sqlite v1.63.0 and golang.org/x/text v0.44.0 remain pinned. [Backup](BACKUP.md) · [Restore](RESTORE.md)
- Source, edition and release withdrawals apply current permissions to readers, search, dossier evidence and historical citations. A durable ledger entry precedes an atomic database replay. Scoped release rollback requires the previous exact approval, retained artifact and applicable current provider check. Rebuild, full verification, WAL checkpoint, optimize and vacuum are explicit commands. [Maintenance](MAINTENANCE.md) · [Recovery](RECOVERY.md)
- Canonical production remains at schema 007 with two 6,236-record Quran editions, 50 Wasitiyyah reading units and 22 external entries. Qualification used copied libraries. Restore preserved original review and citation rows. The restored English translation awaits the existing explicit provider check as a safety measure for recovered provider state. [Operations validation](OPERATIONS-VALIDATION.md)
- The full Linux and race suites, static checks, fuzzing, vulnerability scan and native smoke tests passed. All four CGO-free targets built. The same-inventory concurrent HTTP comparison measured 338.81 ms p95 against the 300 ms objective. [Tests and measurements](OPERATIONS-VALIDATION.md#executed-checks)
- Purge dry runs inventory affected versions, reviews, dossier dependencies, shared artifacts and backups. Physical deletion remains disabled pending verified reconstruction. The next owner step is to adopt the verified live production directory, record the independent head, make the first backup and run a recovery drill. [Quick start](QUICK-START.md) · [Withdrawal](WITHDRAWAL.md)

## M5b implementation record

- Migration 007 adds sealed editorial revisions, ordered evidence bindings, topics, named qualified review and independent publication or withdrawal. The existing rights model and digital-fidelity workflow remain in use. [Schema](SCHEMA.md#m5b-dossier-revisions-and-publication)
- The Refutation Library shows published dossiers with exact context, distinct editorial notes, versioned citations and permission-checked printing. Evidence Finder, global search and topics carry a separate editorial result class. Dependency changes suppress restricted evidence and warn the reader without substituting new text. [Public routes](REFUTATIONS.md)
- Production remains byte-identical. On a verified copy, one private al-Ikhlas reference draft is awaiting review with ten exact selections. No real dossier is published. One separate synthetic dossier exercised publication and printing. Original source releases, approvals, reports, artifacts and citations were preserved. [Preservation and examples](DOSSIER-VALIDATION.md)
- The synthetic reader measured 4.86 ms p95. Four workers on the production-only comparison measured 309.78 ms p95, above the 300 ms objective. [Measured qualification](DOSSIER-VALIDATION.md#measured-performance)
- The full native and race suites, final targeted race checks, formatting, vet, module verification, fuzzing, vulnerability scan and local smoke tests passed. All four CGO-free targets built. Firefox desktop and mobile verification passed. [Checks and platform results](DOSSIER-VALIDATION.md#executed-checks)
- Next owner action is the normal stopped-library upgrade when ready. For real dossier publication, follow the actual review and separate authorization workflow. Additional foundational texts, canonical hadith and scoped contemporary collections need their own edition and rights evidence. [Quick start](QUICK-START.md) · [Content admission](CONTENT-READINESS.md#dossier-expansion-order)

## M5a implementation record

- Evidence Finder provides reference-first retrieval, ranked original excerpts and separate curated external metadata. Research topics use established bilingual labels and identify classification origins. The existing versioned readers enforce rights for context, verse translations, related records, copy and print. Page facets count eligible matches only. [Evidence Finder](EVIDENCE.md) · [Search ranking](SEARCH.md)
- The approved review policy distinguishes pinned official digital fidelity from qualified editorial review. Guided commands preserve existing approval evidence and require actual acknowledgement and publication authorization. No new approval was recorded for a production edition. [Editorial review](EDITORIAL-REVIEW.md)
- The owner had already published Wasitiyyah in production. A verified private copy contained 6,236 Tanzil records, 6,236 Hilali-Khan records and 50 OpenITI Wasitiyyah records. The 22 external entries include 12 IslamQA language records. Both current Quran approvals and Wasitiyyah's exact production and archive evidence were preserved. No original review file or production database was modified. [Production inventory](PRODUCTION-LIBRARY.md)
- Benchmarking used that private copy and the prior mixed library shape with 10,000 invented book/article units. The documented selective Arabic p95 was 112.30 ms, and the concurrent four-worker mixed p95 was 345.07 ms. Native Firefox tested the narrow layout, focus, original Arabic highlighting and zoom. [Validation and measurements](SEARCH-VALIDATION.md)
- Go 1.27.4, modernc.org/sqlite v1.63.0 and golang.org/x/text v0.44.0 remain pinned. Schema 006 and registry revision 7 remain in use. There is no migration 007. M5b remains subject to separate approval. [Next admission priorities](CONTENT-READINESS.md#next-expansion-priorities)
- The full native regression and race suites passed, including targeted rechecks for final changes. Vet, formatting, module verification, fuzzing and advisory scanning passed. All four CGO-free targets built. The native Linux executable is 23,651,917 bytes. [Executed checks and platform sizes](SEARCH-VALIDATION.md#executed-checks)

## M4c implementation record

- Added the IslamQA.info factual-link catalogue and local Arabic and English metadata search. It contains 12 language entries for 8 answer identifiers and two independently verified site language relationships. The six body denials continue to apply. No licensed developer export was established. The provider has a deliberate external search link and an unsent permission request. [Verified source evidence](ISLAMQA-VALIDATION.md)
- Added guided terminal status, source permissions, inspection, approval, publication, initialization, retained artifact staging and exact review reuse. These use existing SQLite schema 006 and append-only approval evidence. The embedded registry is revision 7. Go 1.27.4, modernc.org/sqlite v1.63.0 and golang.org/x/text v0.44.0 remain pinned. [Administration](ADMINISTRATION.md) · [Quick start](QUICK-START.md)
- Read-only inspection found both Quran editions published in the canonical production library, with 6,236 records each. The original reports and approval records remained valid on a private migration copy. Production Wasitiyyah is already staged and its separate archive retains the authorized publication and 50 passages. Private copies verified identical artifact and parsed content for transfer. The actual transfer exercise declined confirmation. The approval and activation paths were tested on invented records. The archive clone preserved the original published run and review. [Exact production state](PRODUCTION-LIBRARY.md)
- The private terminal preview checked the 112-opening Arabic inventory, including 95:1 and 97:1, and the 719-note-field English inventory with a note preview at 1:2. Both retained Quran originals returned their exact existing runs. The application-defined QuranEnc expiry stays at 24 hours. Production and review database digests and the acquired Osoul PDF digest matched before and after the run.
- Remaining owner action is explicit Wasitiyyah review reuse and activation in the existing production directory. Verify and refresh QuranEnc as indicated by the recorded check. Full IslamQA text, complete Quran transliteration, canonical hadith editions, Hisn al-Muslim and qualified contemporary editions retain their separate outstanding requirements. [Content readiness](CONTENT-READINESS.md)

- Native terminal and HTTP smoke tests, the full CGO-free regression suite, the full race suite with targeted reruns for the final changes, vet, formatting, module verification, fuzzing and vulnerability scanning passed. All four CGO-free targets built. The Linux/amd64 executable is 23,409,424 bytes and the verified migrated copy is 39,800,832 bytes. [Executed checks and sizes](ISLAMQA-VALIDATION.md#executed-qualification)

## M4b implementation record

- Migration 006 and registry revision 6 extend the shared catalogue and local validation pipeline. Go 1.27.4, modernc.org/sqlite v1.63.0, golang.org/x/text v0.44.0 and all earlier migration bytes remain unchanged. The catalogue has 46 candidate scholars, zero recorded approved scholar identities, five production institutional records and ten curated links across eight sources. Fatawa, articles and scholar pages use the same permission-gated catalogue. [FATAWA.md](FATAWA.md) · [ARTICLES.md](ARTICLES.md) · [SCHEMA.md](SCHEMA.md)
- One contemporary book was acquired privately, the 7,418,218-byte English Osoul Center PDF of *The Purity*. SHA-256 `ca4ac0e14884d1ccbfd520275cadb7e889b1dd99edc248296c92d1f947e8fff4`. Its PDF inventory and page-digest report has SHA-256 `b5307494e1a6cf9fdfc20b017f313197f7f4ded45e2a61b4c3bee119c774b98d`. The original and report are in `~/.local/share/salafipedia-m4b-review`. The 66-file-page and 156-print-page inventories need reconciliation and a verified text master or comparison. There are zero acquired or published article, lesson and fatwa bodies. No automated source acquisition is enabled for writings. [FATAWA-VALIDATION.md](FATAWA-VALIDATION.md#real-artifact-inspection) · [SOURCES.md](SOURCES.md#m4b-contemporary-sources)
- The retained Wasitiyyah review library is already published, with one Arabic OpenITI edition, one volume, six sections, 50 reading units and 46 digital markers. The exact approval and report hash survived migration 006 on a private copy. Runtime `sources verify` reported 50 locally readable records and the production book reader displayed the required OpenITI attribution. The actual M2 staging archive and M3b synthetic review archive were separately copied, migrated and verified. The two primary Quran reports revalidated with byte-identical hashes and remain awaiting review. The 24-hour QuranEnc safeguard remains in effect. [PRODUCTION-LIBRARY.md](PRODUCTION-LIBRARY.md) · [CONTENT-READINESS.md](CONTENT-READINESS.md)
- Native Linux/amd64 HTTP tests exercised the production Wasitiyyah reader and synthetic writing catalogue, individual and collective record shapes, exact reference choices, question field search, safe text display, print allow/deny and earlier subsystem routes. The site was inspected in headless Firefox at 1280 and 390 pixel widths. Native FreeBSD runtime and hosted CI remain separate gates.
- The four-target build and measured performance details follow in [FATAWA-VALIDATION.md](FATAWA-VALIDATION.md). Outstanding content gates are edition-specific acquisition rights, conversion verification, exact editorial approval and publication authority for contemporary works and Q&A. Full Quran, hadith and Hisn content gates remain open. Next roadmap item is M4c after approval. No shared production directory was replaced or created as part of validation.

## M4a implementation record

- Migration 005 extends shared works, agents, passages, source release admission and FTS. There are 44 researched candidate identity records, zero approved identities and 20 prioritized work identities. The registry keeps approval separate from a work or edition. [SCHOLARS.md](SCHOLARS.md)
- The book pipeline supports the bounded OpenITI Arabic profile and versioned local JSONL. Readers distinguish printed pages, digital boundaries and sections. Reviewed exact references and counterpart editions remain permission-sensitive. The separate synthetic demonstration uses 48 invented records per language. [BOOKS.md](BOOKS.md)
- The real, permission-qualified Wasitiyyah artifact is held under `~/.local/share/salafipedia-m4a-review/`. One digital volume, five source headings, one navigation root, 46 digital markers and 50 reading units passed structural validation. Edition publication awaits exact review. The report SHA-256 is `4f54707efc25de8c6102d3e6122129e1c7e7106e60a22805e82618b6f6045fce`. [BOOKS-VALIDATION.md](BOOKS-VALIDATION.md)
- Native Linux smoke, registry snapshots, source and passage access, exact bibliographic links, version resolution, escaped footnotes, and graceful shutdown passed. The untranslated real staged edition remained unavailable by direct URL. [Performance and platform results](BOOKS-VALIDATION.md#measurements)
- Go 1.27.4, modernc.org/sqlite v1.63.0 and golang.org/x/text v0.44.0 remain pinned. Migrations 001–004 retain their bytes. Four CGO-free target builds succeeded. Native FreeBSD, hosted CI and browser visual review remain open.
- Both previous Quran reports reproduced the expected SHA-256 on a migrated copy. M3a hadith and M3b dua copies also migrated and verified. All three corpora retain their prior rights gates. [CONTENT-READINESS.md](CONTENT-READINESS.md)
- `CGO_ENABLED=0 go test -count=1 ./...`, `go vet ./...`, `go mod verify`, `git diff --check`, formatting and `govulncheck -test ./...` passed. `FuzzOpenITI` and `FuzzBookJSONLines` passed in 5-second runs. The full `go test -race -count=1 -timeout 20m ./...` run passed. Targeted race checks also passed after the final reader-query and catalogue changes.

## M3b checkpoint

Updated 2026-12-01. **M3b engineering is ready for review on native Linux.** M3a engineering is approved. Baseline commit `7b8841379be126de165ba859397fbddca428a64c` adds the versioned hadith library. Real Hisn acquisition and admission await edition-specific permissions. [Dua validation and measurements](DUAS-VALIDATION.md) · [Content admission queue](CONTENT-READINESS.md)

## M3b implementation record

- Migration 004 extends the shared catalogue, permissions, immutable versions and FTS. The local JSONL pipeline now validates separate Arabic, English and Latin dua editions with original chapter inventories, component permissions, attributed evidence and exact reviewed crosswalks. Historical Quran and hadith artifacts retain their original IDs, hashes, parser contracts and review states. Migrations 001–003 and dependency pins were preserved.
- The reader, chapter catalogue, source/editorial contexts, five daily routines, adjustable no-JavaScript reading modes, attributed copy/print views and optional resettable browser counter are implemented. Reference reviews append a resolution to an exact passage and target. Private operator commands and the reproducible demo are in [DUAS.md](DUAS.md).
- Dependency versions remain Go 1.27.4, modernc.org/sqlite v1.63.0 and golang.org/x/text v0.44.0. No new runtime dependency. Native Linux and all four CGO-free executables built. Linux/amd64 ran locally; native FreeBSD remains an acceptance gate.
- The persistent synthetic review directory is `~/.local/share/salafipedia-m3b-review-20261201/`. It holds three private artifacts, database, registry and exact reports. Five distinct invented cards occur in each of three editions. Zero real supplications, transliterations, references or repetitions have been verified. [Exact hashes and coverage](DUAS-VALIDATION.md#synthetic-engineering-evidence)
- Source research identified a publisher-backed print lead and edition-specific digital candidates. Rights and provenance still block real Hisn acquisition. Unsent permission drafts, owners of each decision, exact Quran approval commands and source-specific next actions are in [CONTENT-READINESS.md](CONTENT-READINESS.md). The official QuranEnc conditions specify current versions without a polling interval. The 24-hour application safeguard remains active pending clarification of longer disconnected use.
- Validation commands: `gofmt -l cmd internal sources`, `git diff --check`, `CGO_ENABLED=0 go test -count=1 ./...`, `go vet ./...`, `go mod verify`, `go test -race -count=1 -timeout 20m ./...`, and the existing pinned `govulncheck -test ./...`. The full regression and race suites passed; subsequent dua-specific checks cover final reader, print, permissions, parser and update changes. The scanner reported no vulnerabilities. `go test ./internal/ingest/dua -run '^$' -fuzz FuzzDuaExport -fuzztime 5s -parallel 2` passed with 231 executions in the recorded run.
- An initial migration regression fixture incorrectly left migration 004 present while reconstructing M2; the test now recreates the predecessor consistently. Actual M2 and M3a copies also upgraded. Both Quran reports revalidated with original hashes. The optional official Quran export comparison passed. Native HTTP smoke tests passed and the service stopped cleanly. No connected browser was available for visual checks.
- Next milestone is M4, subject to owner review and separate authorization. Remaining independent gates include real Quran human review/transliteration, bilingual hadith rights/admission, Hisn permissions/content review, native FreeBSD and browser inspection.

## M3a authorization and development record

The owner authorized the hadith subsystem and permission-qualified acquisition of editions of the six canonical collections. Supplementary collections, M3b, outreach, credential requests, remote access and deployment remain outside authorization. Dependency pins remain unchanged. The original M2 review directory is retained without modification; migration and compatibility checks use copies.

Migration 003, an explicit local JSONL export contract, bounded validation, independent component rights, source-ordered textual numbering and shared exact-report publication are implemented. The executed checks and remaining limitations are recorded below. Production hadith sources remain disabled; no hadith corpus body has been acquired. Rights and edition identity still require individual qualification. Quran parser `quran-v3` and migrations 001/002 remain unchanged.

QuranEnc's retained official terms require updates to the latest issued version but specify no 24-hour interval. Current enforcement remains unchanged while a documented offline-compatible policy is proposed for owner review. The provider returned HTTP 429 during this session's fresh page check; no retry or bypass was attempted. The retained provider page is the evidence for the interval finding.

Executed development check: `go test ./internal/store ./internal/search -run '^TestMigrations$|^TestUpgradeFromM1b$|^TestCompile$' -count=1` initially found the expected schema-count assertion still required 2 rather than 3; the assertion is being updated for the new numbered migration. This is not a final suite result.

## M2 authorization and decisions

The owner authorized M2 only and acquisition of its specific permission-qualified Quran datasets. Retain the qualified modular Go/SQLite architecture, dependency versions, server-rendered interface and security model. Native FreeBSD remains an open acceptance gate without blocking Linux development. No M3a, unrelated corpus acquisition, remote/privileged access, deployment, commit or push is authorized.

Go remains 1.27.4, with `go 1.27.0` and toolchain `go1.27.4`; modernc.org/sqlite remains v1.63.0 and golang.org/x/text v0.44.0. No runtime dependency, ORM, frontend/migration framework or service was added. The existing 26-module licence/platform review is in [QUALIFICATION.md](QUALIFICATION.md#dependency-and-vulnerability-review). `go.mod`, `go.sum` and applied migration 001 remain unchanged. Production never imports `internal/qualification`. ISC covers original application/test prose, not acquired religious text or upstream metadata.

M2 choices are documented in [SCHEMA.md](SCHEMA.md), [INGESTION.md](INGESTION.md) and [QURAN.md](QURAN.md): numbered sequential migrations; stable logical editions and immutable releases; exact-report named review before atomic promotion; independent explicit Hafs keys; complete original fields separated from normalized projections; source-specific fixed network adapters; and version-aware rights checks. Compatible partial Quran editions can be admitted independently with unavailable roles labelled. Complete three-edition pack acceptance remains separate. QuranEnc current-version checks expire after 24 hours under an application policy, not a provider-stated interval; this limits extended offline English reading and needs owner review.

## M2 completed engineering work

- Added bounded private artifact acquisition, immutable SHA-256 storage, streaming XML/keyed-text and CRLF-preserving CSV parsers, complete structural validation, versioned reports and keyed update comparisons under `internal/ingest`.
- Added import/list/show/report/approve/promote, explicit source update checks and atomic index rebuild commands. Acquisition never implies editorial approval; dry runs cannot be promoted. Exact artifacts/reports, registry/source/parser identity, staging digest, rights, edition compatibility and explicit review are rechecked at promotion.
- Extended the migration runner to ordered checksummed sequences and added 002 without editing 001. Added Quran numbering/surah metadata, edition conventions, private runs/staging/reviews, release admissions, explicit verse keys, original note roles/headings, provenance and condition checks. Migrations back up stopped databases and referenced permitted artifacts before changes.
- Implemented scoped production Quran admission while preserving development isolation. Source/edition storage, indexing, display, export and redistribution remain independent. Unknown/denied gates fail closed. All unrelated sources remain disabled; IslamQA stays link-only.
- Added the 114-surah catalogue, surah/ayah/range readers, edition/release selectors, five requested reading modes plus explicitly labelled transliteration-only mode, sizes, original explanatory notes, source attribution, jump/previous/next navigation, stable anchors, citations and permitted copy/print views.
- Added exact Arabic/Persian/Western-digit references and verified names/curated aliases before lexical search, edition/corpus filters and note-match labels. Conservative normalization/tokenization remain unchanged; originals are never normalized. Exact citations never silently upgrade a release. Historical contributor metadata comes from that release's exact source snapshot.
- Retained M1a/M1b regression tests and added complete invented Quran structures, malformed parser/fuzz cases, tampering/review/permission/isolation tests, update/idempotence/rollback/index consistency, immutable citations, historical attribution, freshness expiry, backup restoration, concurrent reads and production HTTP tests.
- Retained locally approved source artifacts/reports outside Git for owner review, and documented acquisition, human approval, publishing, updates, source conditions, schema and native platform instructions. No real approval or publication was invented.

## Actual Quran source status

Registry schema 1/revision 2 still contains 36 candidates. Only Tanzil Arabic and QuranEnc Hilali-Khan have individually qualified acquisition specifications. Both remain conditional, disabled by default and unapproved for publication. Other candidates retain their previous restrictions. Structural completeness is not scholarly certification.

| Acquired source          | Coverage                                    | Artifact bytes | Current publication |
| ------------------------ | ------------------------------------------- | -------------- | ------------------- |
| Tanzil Uthmani Hafs 1.1  | 114 surahs, 6,236 ayat, 112 source openings | 1,541,387      | Awaiting review     |
| Hilali-Khan 1.1.3-csv.1  | 114 surahs, 6,236 records, 719 note fields  | 1,624,620      | Awaiting review     |
| Latin transliteration    | No qualified complete edition               | None acquired  | Unavailable         |

All 6,236 Arabic XML records match the independent official TXT export by explicit key. Twelve difficult QuranEnc API records match the CSV translation and complete notes exactly. Tanzil's source-documented special openings at 95 and 97 are preserved with review warnings. See [QURAN-VALIDATION.md](QURAN-VALIDATION.md) for complete report identities, source/record digests, acquisition times, comparisons and exact human approval/promotion commands. [SOURCES.md](SOURCES.md#m2-acquired-quran-sources-and-follow-up-research) records the additional transliteration leads and unresolved provenance/rights/review.

Persistent private review directory: `/home/lex0de/.local/share/salafipedia-m2-review-20261130`, directory 0700, files 0600. It contains the stopped database, deduplicated artifacts, matching manifest and reports. Verification after copying passed. Current reports use parser `quran-v3` and registry digest `25ff224cac61d230cd0658c78deb58e55cf4968f3006927848015dee4be3201e`.

- Arabic run `55231b4c0e3453769131ec8034d0374e`, report SHA-256 `9fe4e39686e6761fdb600896937101093349333f3c8b0bab4461a9af0f548d47`.
- English run `d5f281e93c686d0ebe250cd3dc420191`, report SHA-256 `17e74bb1d60046e71a4668038bf952708820f88e392340365dab1bf8805b59a5`.

No production Quran edition is published. Two older parser-v2 runs remain private history; they cannot be approved by the current parser. A real network import of the qualified Tanzil export successfully verified the same artifact and returned the existing current review run without publishing or duplicating it. Official source checks confirmed 1.1 and 1.1.3. Normal reading/startup never performs those requests.

## M2 commands and actual results

Environment: native Linux 7.0.0-44-generic x86_64, unprivileged `lex0de`, Go 1.27.4. Temporary build/comparison logs remain in `/tmp/salafipedia-m2.lakF0P`. No SSH, sudo, doas, remote host or system installation was used.

| Command / operation                                                                        | Actual result                                                                      |
| ------------------------------------------------------------------------------------------ | ---------------------------------------------------------------------------------- |
| `gofmt -w` on changed Go; `gofmt -l cmd internal sources`                                  | Applied; final verification returned no files.                                     |
| `CGO_ENABLED=0 go test -count=1 ./...`                                                     | Pass, M1a/M1b and new M2 suites.                                                   |
| `go vet ./...`                                                                             | Pass.                                                                              |
| `go mod verify`                                                                            | Pass, all modules verified.                                                        |
| `CGO_ENABLED=0 go build -trimpath -o bin/salafipedia ./cmd/salafipedia`                    | Pass; actual native executable built and run.                                      |
| `go test -race -count=1 ./...`                                                             | Pass on the final code; store 456.255 s, web 208.478 s under race instrumentation. |
| `govulncheck -test ./...` with selected Go first on PATH                                   | Pass, no vulnerabilities found.                                                    |
| `govulncheck -mode=binary bin/salafipedia`                                                 | Pass, no vulnerabilities found.                                                    |
| `go test ./internal/ingest -run '^$' -fuzz '^FuzzQuranParsers$' -fuzztime=10s -parallel=2` | Pass; latest run 241,680 executions.                                               |
| `go test ./internal/quran -run '^$' -fuzz '^FuzzReference$' -fuzztime=10s -parallel=2`     | Pass; latest run 7,742 executions, no failure.                                     |
| `SALAFIPEDIA_QURAN_VALIDATION_DIR=... go test -count=1 -v ./internal/ingest/quran`         | Pass; 6,236 XML/TXT and twelve API/CSV comparisons without normalization.          |
| Committed M1b executable initializes empty and synthetic DBs; M2 `migrate` then `verify`   | Pass for both actual M1b databases, preserving original fixtures.                  |
| Private stopped Quran database/artifact backup and restoration test                        | Pass with published synthetic Quran records and artifact verification.             |
| Four `CGO_ENABLED=0 GOOS=... GOARCH=... go build -trimpath ...` application targets        | Pass; final outputs recorded below.                                                |

The optional external provider-comparison test skips without explicitly acquired private files; deterministic pipeline tests run without a network or real corpus. Race tests instrument modernc's Go SQLite engine heavily. The first full-edition HTTP race run hit its two-second test budget in three cases. The complete-edition test now explicitly uses a 30-second budget; production defaults remain two seconds and independent cancellation tests remain. A redundant superseded race run was stopped after further citation fixes; it is not counted as a pass. No driver/version change hid a failure.

Other development failures retained: the first `/quran` route regression still expected M1b's 404, and the first reference parser mistook arbitrary colon strings for references. The route test now verifies the implemented catalogue and the resolver leaves ordinary colon text to safe literal search. CLI metadata tests were isolated from the user's default data directory after runtime catalogue lookup was introduced. The Arabic validation failure at 95:1 was an overstrict source assumption, resolved from primary evidence without changing source text. The first source scanner invocation failed on Go 1.27 syntax through the system Go launcher; the already documented exact-toolchain PATH workaround resolved it.

Scanner environment: `PATH=/home/lex0de/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.4.linux-amd64/bin:$PATH GOTOOLCHAIN=local`, development scanner `/tmp/salafipedia-m1a.axbihl/tools/govulncheck` v1.10.0, advisory database last reported 2026-11-24 15:56 UTC. Scans cover their selected code/build configuration and known advisories, not undisclosed vulnerabilities. Runtime dependencies and licence obligations are unchanged. The pinned GitHub Actions workflow already includes all-package tests, race, vet, formatting, module verification, vulnerability scan and the four builds; it has not been run on GitHub in this session.

## Measurements and local execution

Final local-file complete acquisition/verification/staging took 0.18 seconds per actual edition. Peak RSS was 24,588 KiB Arabic and 24,384 KiB English. The retained database is 11,517,952 bytes with four private staged runs; two deduplicated source artifacts total 3,166,007 bytes. A fresh earlier one-run-per-edition database was 5,898,240 bytes. These are staging measurements; no actual Quran edition is indexed or published, so admitted-corpus search relevance, publication duration and reading latency remain unmeasured.

The reproducible synthetic benchmark uses one invented full-shaped English edition plus six M1b records: database 15,843,328 bytes; FTS shadow pages 483,328 bytes. The final query-plan experiment measured mean 1.75 ms per verse, 1.76 ms per four-record short surah, 6.38 ms per 286-record long surah, 57.38 ms per common-term search and parallel verse throughput 0.707 ms/op. Run `CGO_ENABLED=0 go test -v ./internal/store -run '^$' -bench '^BenchmarkSyntheticQuran$' -benchtime=50x -count=1`. These figures are not real-corpus relevance or percentile guarantees. A direct join introduced during historical attribution work made SQLite scan versions and increased single-record time to about 33 ms. `EXPLAIN QUERY PLAN` identified the scan; a keyed scalar lookup restored the efficient plan without a schema/dependency change.

The standalone executable initialized, verified and served the private unadmitted library at `http://127.0.0.1:18082/`. Actual HTTP probes returned 200 for home, surah catalogue/reader/range empty states, sources, search, embedded CSS, liveness and readiness; valid references returned 303 and invalid ranges 400. An untrusted Host was not used in citations. SIGTERM logged `library stopped`, exited 0 and closed the listener; post-shutdown verification passed. Full synthetic Quran bodies/citations/denied print/notes/search also pass production HTTP-handler integration tests. The default owner address remains `http://127.0.0.1:8080/` after explicit initialization and serving.

Browser skill setup and documented troubleshooting found no connected browser. Desktop/mobile screenshots, keyboard interaction, print layout and Quranic shaping remain unverified visually. The installed Amiri Quran charset covers all 69 code points in the actual Arabic file; no font is redistributed. Character coverage is not a visual rendering certification.

## Platform results and remaining gates

Only Linux/amd64 executed natively. CGO-free cross-builds cover linux/amd64, linux/arm64, freebsd/amd64 and freebsd/arm64. All four final outputs compiled; sizes and hashes are below. Native Linux/arm64 and both FreeBSD runtime gates remain unexecuted. [SCHEMA.md](SCHEMA.md#native-freebsd-acceptance) contains exact unprivileged test/build/smoke commands; [QUALIFICATION.md](QUALIFICATION.md#native-freebsd-instructions) retains the database procedure. Compilation is not native execution.

| Target        | Compile | Native execution | Bytes      |
| ------------- | ------- | ---------------- | ---------- |
| linux/amd64   | Pass    | Pass             | 22,122,038 |
| linux/arm64   | Pass    | Not available    | 20,786,380 |
| freebsd/amd64 | Pass    | Gate open        | 21,630,661 |
| freebsd/arm64 | Pass    | Gate open        | 20,342,739 |

`bin/salafipedia` is the statically linked unstripped Linux executable, 22,122,038 bytes. Final output SHA-256 values:

```text
linux/amd64   8c9bed5ee5cb3b13e2a675b5cab56c692015302ffd833f85cd7c44da0c1030a8
linux/arm64   879324d16a8b419e6d4b110ca35551cfb3a09a0e1943f592c820a3c61f557e1a
freebsd/amd64 a9f7c39c04a4244713dfe90e195520796f87a4ffb515c3df8322e9eacc3c6cbc
freebsd/arm64 364aab26d483fd1681eab885d5596c4380cc6ecbb8635d4e8a7583f1ab76254d
```

The final executable repeated the asserted HTTP smoke test against the persistent review directory at `127.0.0.1:18084`, including all fourteen expected route/status/body checks, denied unadmitted body checks and hostile Host/FTS-looking query checks. SIGTERM exited 0, the process and listener were confirmed closed, and `verify` passed again. No server is left running. Final documentation checks resolved 66 local file links; formatting, unchanged dependency/migration-001 checks and `git diff --check` passed.

Source/security review found no unresolved executable path to expose denied/unknown content in the implemented readers, search, notes, citations or application copy/print views. Exact hashes, source snapshots, production/synthetic isolation and transactional publication are covered by tests. The data-directory owner is trusted; integrity checks do not protect against an owner replacing application code/database/files. General physical purge, withdrawal-aware restore automation, a dedicated backup command and public deployment hardening remain later operational work.

Full M2 content acceptance needs actual named review/publication of both acquired editions and a complete independently attributed, human-reviewed, permission-cleared Latin transliteration aligned over all 6,236 keys. Source latest-version conditions, the 24-hour offline English tradeoff, unknown original print publisher details and visual Quran review remain explicit. Arabic/English validation does not close transliteration or human approval gates.

Next checkpoint: owner review of the validated M2 engineering and exact artifacts. Implementation has stopped at M2. M3a may be considered only with subsequent approval and its independent hadith qualification; no M3a work has begun. Native FreeBSD remains separate. Suggested commit message: `Add Quran ingestion, readers and versioned citations`.

## Historical M1b record

The following ledger describes M1b as completed before this M2 authorization. Its then-current authorization and deferral statements are historical and superseded by the M2 record above.

Updated: 2026-11-30. Current milestone: **M1b Linux implementation complete; native FreeBSD gate open**. Reviewed baseline: `1c14b3ddd2b00ec1bb0c162483e6dd159ca883ea` *(`Qualify Go SQLite FTS5 and seed source registry`)*. This is the persistent handoff record. No commit or push has been made during M1b.

## Authorization and architecture decisions

The owner approved M1b using the Linux-qualified Go/SQLite architecture, explicitly carrying native FreeBSD acceptance without blocking development. Work is limited to the native scaffold, production storage/rights/search foundation, CLI, source catalogue and synthetic website. **M2, corpus acquisition/import, remote or privileged access, deployment, commits and pushes are not authorized.**

Retained: modular monolith, standard library first, CGO-free SQLite/FTS5, separate originals/projections, escaped server-rendered HTML, embedded assets, optional citation JavaScript, CLI administration, atomic publication, versioned registry/citations, offline reading, ISC software and initial noncommercial use. No ORM, migration framework, frontend framework, external service or new runtime library was added. Production never imports `internal/qualification`.

## Completed tasks

- Read all seven requested files in full, reviewed the latest commit and qualification code, and confirmed a clean baseline.
- Implemented the executable and `app`, `config`, `catalog`, `rights`, `store`, `search`, `citation`, `web` and small registry embedding packages. No empty future packages were created.
- Implemented help/version, serve, migrate, sources list/verify, verify and separately confirmed development fixtures. Flags override environment and defaults; validation precedes database operations.
- Added checksummed embedded migration 001, strict shared catalogue/provenance tables, composite ownership foreign keys, immutable original/version guards, append-only reviews, independent source/edition grants and separate FTS projections.
- Added private rooted data handling, shared lifetime reader/exclusive maintenance locks, bounded pools, per-connection pragmas, query-only readers and WAL. Existing registry changes require checkpoint/close/hash-verified backup; unchanged migration invocation is a no-op.
- Integrated the unchanged production candidate registry with public DTO whitelists, offline metadata verification, registry digest checks and private exact snapshots inside backups. IslamQA.info remains link-only with six body denials.
- Added atomic synthetic publication: six invented records, four readable and two denied/unknown; multiple authors/editions, multilingual originals, ambiguous aliases and an unavailable source. Synthetic admission cannot name real sources.
- Added home, library, search, source, original/version reader, citation, health/readiness and embedded asset routes. Future corpus sections are visibly unavailable; local fixtures are labelled synthetic.
- Added safe literal search, conservative Arabic/transliteration/digit normalization, original excerpts, deterministic ordering, generation/query-bound pagination and metadata-only canonical citations.
- Added production unit/integration/fuzz tests and a retained malformed-UTF-8 fuzz regression. The original M1a qualification suite is unchanged.
- Added pinned CI, native README/config reference, minimal ignore rules, schema/platform instructions and planning status updates. Existing ISC licence and dependency pins were retained.

## Dependency versions and CI review

Selected Go: 1.27.4; module language directive `go 1.27.0`, toolchain `go1.27.4`. Direct libraries remain modernc.org/sqlite v1.63.0 and golang.org/x/text v0.44.0. Driver libc remains v1.80.1; qualified SQLite is 3.54.1. `go.mod`/`go.sum` have no M1b version changes. Govulncheck v1.10.0 remains a development tool outside the module.

The 26-module licence/advisory/linkage review remains in [QUALIFICATION.md](QUALIFICATION.md#dependency-and-vulnerability-review). No new runtime library was added. Current native/cross builds and source/test/binary scans cover production imports. Third-party notices remain applicable to binary distribution; project ISC does not relicense dependencies or content.

Official CI actions are pinned to verified release commits: checkout v7.0.1 `3d3c42e5aac5ba805825da76410c181273ba90b1`; setup-go v7.1.0 `d8cbb8045d7f43706b9177cceb36c1f91a6644d5`. Release refs and action inputs/runtime metadata were read through the GitHub connector. CI uses contents-read permissions, no persisted checkout credentials, Ubuntu 24.04, Go 1.27.4, explicit CGO modes and four compile-only targets. The workflow has not run on GitHub in this session. Hosted action runtimes are not an application Node.js requirement.

## Test commands and results

Executed on Linux 7.0.0-44-generic x86_64 with Go 1.27.4:

| Command                                                                                      | Actual result                                     |
| -------------------------------------------------------------------------------------------- | ------------------------------------------------- |
| `gofmt -w` on new Go files; `gofmt -l cmd internal sources`                                  | Applied; verification returned no files.          |
| `GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0 go test -count=1 ./...`                                  | Pass, production and retained M1a tests.          |
| `GOTOOLCHAIN=go1.27.4 go vet ./...`                                                          | Pass.                                             |
| `GOTOOLCHAIN=go1.27.4 go mod verify`                                                         | Pass: all modules verified.                       |
| `GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0 go build ./cmd/salafipedia`                              | Pass; standalone executable.                      |
| `GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0 go build -trimpath -o bin/salafipedia ./cmd/salafipedia` | Pass; binary built and executed.                  |
| `GOTOOLCHAIN=go1.27.4 CGO_ENABLED=1 go test -race -count=1 ./...`                            | Pass.                                             |
| `govulncheck -test ./...` with selected Go first on PATH                                     | Pass: no vulnerabilities found.                   |
| `go test ./internal/search -run '^$' -fuzz FuzzCompile -fuzztime=3s`                         | Pass.                                             |
| `go test ./internal/search -run '^$' -fuzz FuzzNormalize -fuzztime=5s`                       | Pass after fixing retained malformed UTF-8 input. |
| `go test ./internal/catalog -run '^$' -fuzz FuzzManifest -fuzztime=3s`                       | Pass.                                             |

Vulnerability environment: `PATH=/home/lex0de/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.4.linux-amd64/bin:$PATH GOTOOLCHAIN=local`, using `/tmp/salafipedia-m1a.axbihl/tools/govulncheck`. `govulncheck ./...` and `govulncheck -mode=binary <Linux executable>` also passed with no vulnerabilities found. No scanner or dependency download is part of application startup.

Production tests cover config precedence/rejection before mutation; CLI lifecycle/exit codes; missing/modified/newer migration rejection; repeat migration; backup/reopen/restore; rollback of originals/indexes/development marker; all held reader connections' pragmas; read-only enforcement; maintenance contention; concurrent readers; running/pre-cancelled query interruption; source/edition capability intersections; denied/unknown historical/browse/snippet/citation paths; stable citations; multilingual/digit searches; original hashes; exact case/spacing/Arabic marks; hostile operators; cursor generations; HTML/URL injection; headers/errors/HEAD/body limits; health/readiness; offline default-transport blocking; and actual server cancellation/listener closure. M1a additionally retains crash-WAL and concurrent reader/writer evidence.

Development failures: tests initially used temporary roots with permissions broader than 0700; tests were corrected to create private library children, retaining production checks. Fuzzing found `Normalize("\xf6ǵ")` was not idempotent because malformed UTF-8 interrupted decomposition. The derived function now repairs invalid byte sequences before NFD; original acquisition and queries reject invalid UTF-8. The exact generated failure remains in `internal/search/testdata/fuzz/FuzzNormalize`. Subsequent fuzzing passed. Final review also corrected explicit data-directory/XDG configuration unnecessarily requiring HOME; regression tests and an actual `env -u HOME` executable verification pass. No driver/version change hid a failure.

## Actual executable smoke test

Artifacts/data: `/tmp/salafipedia-m1b-review.EBl3Hm`. The final executable initialized `final-library`, explicitly published fixtures, verified it and served at `http://127.0.0.1:18080/`. Curl returned 200 for home, library, search, sources, individual sources, original/version readers, CSS/JS, liveness and readiness. Arabic `q=مكتبة` returned the Arabic fixture; exact `quiet reading room` returned the English fixture. Denied/unknown readers and denied citations returned 404. An untrusted Host did not enter canonical citations. SIGTERM logged `library stopped` and exited 0. The rebuilt `bin/salafipedia` subsequently verified the stopped final library successfully.

Both earlier and final smoke cycles completed; no server is intentionally left running. The normal owner address is `http://127.0.0.1:8080/` after following [README.md](../README.md). No outbound acquisition occurs during reading. Browser discovery and documented troubleshooting found no connected browser; desktop/mobile screenshot, keyboard and visual checks could not run. Rendered escaped HTML/HTTP checks are not claimed as visual inspection.

The final rebuilt binary also completed a fresh `reviewed-library` initialization, fixture publication, source-edition catalogue probe, Arabic search, denied reader probe and clean shutdown with HOME unset. Post-shutdown verification passed. Final documentation checks resolved 47 local file links; table alignment, `gofmt -l` and `git diff --check` passed.

## Application cross-builds

Each used `GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0 GOOS=<os> GOARCH=<arch> go build -trimpath -o <temporary output> ./cmd/salafipedia`. Outputs are statically linked, unstripped application executables with debug data. Only Linux/amd64 executed natively. `bin/salafipedia` is also 20,816,322 bytes.

| Target        | Compile | Native execution | Bytes      |
| ------------- | ------- | ---------------- | ---------- |
| linux/amd64   | Pass    | Pass             | 20,816,322 |
| linux/arm64   | Pass    | Not available    | 19,607,608 |
| freebsd/amd64 | Pass    | Gate open        | 20,317,609 |
| freebsd/arm64 | Pass    | Gate open        | 19,155,319 |

SHA-256 values:

```text
linux/amd64   90f46a6185bb98d7e0ec2bf3dc3265d69ec34d9399ee51d3d522fba33a26cbce
linux/arm64   16bcac8ff3b571721fcb850091f695e8b226e08b54bcaf620e21a223e3618873
freebsd/amd64 035536fc7260bec6d57d0972adb827e1f5d61cb52b16dad96399c5a3aac4e011
freebsd/arm64 a9a2b26923962ded03adfe084c01931ad5e17a54d65207def01f3713ec8aacf5
```

Native FreeBSD application commands are in [SCHEMA.md](SCHEMA.md#native-freebsd-acceptance); database commands remain in [QUALIFICATION.md](QUALIFICATION.md#native-freebsd-instructions). Cross-builds/ELF metadata do not establish a tested OS floor. No SSH, remote host or privileged operation was used.

## Source qualification and blockers

The unchanged production registry remains schema 1/revision 1: 36 candidates, 13 conditional, 14 unknown, six link-only and three rejected. All are disabled; none is body-admitted or certified complete. Synthetic sources are a separate marked local catalogue, not amendments to production grants. M0 provenance/rights findings remain in [SOURCES.md](SOURCES.md).

Outstanding: complete independently reviewed Latin transliteration and rights; exact Quran Arabic/Hilali-Khan artifacts, verse keys/basmalah/explanatory notes; Sunnah.com access/edition rights if pursued; six hadith Arabic/English translators/numbering/grade references; Hisn references/repetitions/transliteration; selected OpenITI/IslamHouse/Shamela/scholar works' rights and edition reviews; named human reviewers and provider update obligations. IslamQA body operations remain denied. No outreach or complete corpus download occurred.

## Known limitations and next milestone

- Native FreeBSD/amd64, FreeBSD/arm64 and Linux/arm64 execution is untested. Browser visual/keyboard/mobile acceptance remains open.
- Real corpus admission/relevance/performance, corpus-specific imports/citations, power-loss certification, physical purge, withdrawal-aware restore and operational backup/restore commands remain outside M1b.
- The migration runner supports one version. Add an ordered successor with backup/history tests before schema 002; never edit a deployed migration.
- Readers expose current active permitted versions. Full historical/multi-passage browsing, matching-span highlighting, scholar identity resolution and relevance ranking remain deferred.
- Registry permissions are a startup snapshot: stop, migrate and restart for changes. There are no accounts, public deployment services or acquisition adapters.
- [SCHEMA.md](SCHEMA.md) records exact schema/scope reductions. No architecture redesign or dependency switch was necessary.

The Linux foundation is ready for owner review before M2. M2 remains unauthorized and real-edition admission gates are unmet. Native FreeBSD acceptance remains separately open under the owner's carry-forward decision. Stop after M1b.

Suggested commit message: `Implement M1b library scaffold and local search`

## M3a checkpoint

Engineering is ready for owner review. Full content acceptance is open: **0 real Arabic reports, 0 real English reports, 0 verified real edition mappings and 0 admitted real grading assertions**. All six canonical collections remain accurately unavailable. No supplementary collection, M3b, outreach, credentials, remote host, privileged operation, commit, push or public deployment was performed.

Implemented production packages are `internal/hadith`, `internal/ingest/hadith` and the hadith extensions of the existing catalogue/store/search/citation/web/CLI. The shared database, original qualification suite, Go architecture and pinned dependencies remain. There is no second service/database or unimplemented provider adapter. The local export contract is usable through an external qualified manifest without changing Go source. Authenticated provider acquisition/checkpoints remain deferred until a permitted inspected snapshot contract exists.

Migration 003 adds independent collection/edition/release structure, source-ordered books/chapters/reports, text numbering, original containers/hashes, independent attachment permissions, multiple attributed grades and explicit exact-version relationships. Shared exact-report approval, artifact rehash/reparse, transactional publication/index activation, rollback and idempotence apply. Body originals, notes, narrator fields and grading wording are never normalized for display. Optional grading-work editions remain in the original hashed container and are shown without invented catalogue identities.

The website provides the six-collection catalogue, independent edition counts, books/chapters, bounded report lists, exact-version readers, source metadata, explicit bilingual selection, original passages/notes, separate assessments, previous/next navigation and permitted copy/print views. Global references support curated aliases, digit forms, suffix/slash numbers, named schemes, edition context and book/in-book references. Ambiguity produces choices. Search adds collection/edition/language/book/chapter/narrator/named-scholar/grade filters and permitted assessment summaries; it uses the qualified conservative normalizer/tokenizer. No grade filter produces an application authenticity verdict.

The source registry is revision 3 with 38 candidates. Quran source objects and acquisition pins remain unchanged. Hadith metadata research covers Sunnah.com, Fawaz, AhmedBaset, HadeethEnc, Dorar, IslamHouse and OpenITI. Rights/edition/access gaps prevented real acquisition. Dorar's official terms prohibit the requested bulk/permanent offline use. A software licence and an API key are not treated as content grants. Exact findings, metadata file sizes and owner access instructions are in [HADITH-VALIDATION.md](HADITH-VALIDATION.md).

### Retained review material

The original M2 directory remains untouched at `/home/lex0de/.local/share/salafipedia-m2-review-20261130`. Its DB SHA-256 remains `d55570bb90792a766cec3877985f5c1e3314a704c23e8433401fb693ef0356eb`; original manifest, artifacts and report hashes match the M2 record. A separate copy `/tmp/salafipedia-m3a.eZZzMG/quran-final` migrated to schema 003/registry 3 and both current runs revalidated successfully. Exported DB report hashes remained `9fe4e39686e6761fdb600896937101093349333f3c8b0bab4461a9af0f548d47` and `17e74bb1d60046e71a4668038bf952708820f88e392340365dab1bf8805b59a5`. No Quran review/approval/publication was created. The reproducible owner copy procedure is in [QURAN-VALIDATION.md](QURAN-VALIDATION.md#m3a-preservation-and-revalidation).

The explicit development library is retained separately at `/home/lex0de/.local/share/salafipedia-m3a-development-20261201`, directory 0700, files 0600. It contains the M1 examples plus two six-record hadith-shaped editions, four invented assessments and one explicit synthetic translation relationship. These are not religious reports or scholarly approvals. Its stopped SQLite database is 712,704 bytes.

| Synthetic edition | Run ID                             | Exact validation report SHA-256                                    |
| ----------------- | ---------------------------------- | ------------------------------------------------------------------ |
| Arabic            | `4bc1fef3d94b8784e0f87811813d0d92` | `4e6dfb8946a193fdee4139e77fbbefaadbc1a6bc4a3a0542f3af6f0601e4f78c` |
| English           | `56a1d99fd990e8f2837a5df8de1d781c` | `e811be3933f8758512406168304faa8d73c077769e51f742b91a4832b877cdbb` |

Reports are `reports/arabic-synthetic.json` and `reports/english-synthetic.json`. Artifact paths are `artifacts/sha256/86a3c3f42c78812ec59f2b3c561bd6349c2ccf63a8d6a4f0688da8d688bdabed` *(`5,090` bytes)* and `artifacts/sha256/ceccc65a9fcbbe532ea64031a467699df58f521a5d4bc3110feeff6283854206` *(`5,378` bytes)*. The workflow generated only explicitly synthetic review labels. All real hadith approvals remain absent.

### Executed tests and findings

Native host: Linux `7.0.0-44-generic`, amd64, AMD Ryzen 7 6800HS, Go 1.27.4. `go.mod`/`go.sum` remain unchanged: modernc.org/sqlite v1.63.0, golang.org/x/text v0.44.0 and the previously reviewed transitive graph. No new dependency or redistributed font was added.

| Executed command/check                                                                                    | Actual result                                                                                                                                                                                                                       |
| --------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `gofmt -l cmd internal sources`                                                                           | No unformatted Go files.                                                                                                                                                                                                            |
| `CGO_ENABLED=0 go test -count=1 ./...`                                                                    | Passed all packages; final store 23.046 s, web 11.520 s. Includes M1a/M1b/Quran and new hadith suites.                                                                                                                              |
| `go vet ./...`                                                                                            | Passed.                                                                                                                                                                                                                             |
| `go mod verify`                                                                                           | All modules verified.                                                                                                                                                                                                               |
| `go test -race -count=1 -timeout=15m ./...`                                                               | Passed all packages; store 472.743 s, web 215.365 s.                                                                                                                                                                                |
| Targeted race follow-ups after final metadata/numbering changes                                           | Passed hadith store/web/citation/parser, migration/backup/isolation and component-permission checks. Logs distinguish these follow-ups from the full race run.                                                                      |
| `govulncheck -test ./...` v1.10.0 with Go 1.27.4 first on PATH                                            | No vulnerabilities found.                                                                                                                                                                                                           |
| Hadith reference and local-parser fuzzing, 5 s each, two workers                                          | Passed, 13,678 and 76 executions in the recorded initial campaigns.                                                                                                                                                                 |
| Existing query, normalization, manifest and Quran-reference fuzzing, 5 s each                             | Passed, 35,160 / 14,352 / 9,754 / 9,698 executions in the recorded campaigns.                                                                                                                                                       |
| `SALAFIPEDIA_QURAN_VALIDATION_DIR=/tmp/salafipedia-m2.lakF0P go test -count=1 -v ./internal/ingest/quran` | All 6,236 explicit-key Tanzil XML/TXT comparisons and 12 QuranEnc CSV/API text-and-note comparisons passed without normalization.                                                                                                   |
| Actual standalone HTTP smoke test                                                                         | Home/catalogue/chapter/reader/print, Arabic/English search, source/reference routes and Quran regression states passed; health/readiness 200, exact reference 303, denied record 404. SIGTERM exit 0 and listener closure verified. |
| Browser discovery                                                                                         | No connected browser. Desktop/mobile layout, keyboard, Arabic shaping and print appearance remain unverified visually.                                                                                                              |

Transient failures were corrected before acceptance: schema/source-count assertions still expected 2 migrations/36 sources; a single-writer nested verification query deadlocked and was replaced with a single streaming query; the reconstructed M2 test needed to remove indexes belonging to 003; initial chapter SQL scanned the entry table. A pending-production-import guard now prevents the explicit development command converting a production review database. Rights tests cover unknown/denied decisions, restricted attachments, historical versions, snippets, citations and copy/print. No known unresolved content-exposure finding remains from these checks; this is not an independent security certification.

Logs and measurements were produced under `/tmp/salafipedia-m3a.eZZzMG`. Persistent copied logs are retained with the development library for review. No GitHub Actions run or native FreeBSD run was claimed.

### Measured synthetic performance

Executed a compiled CGO-free benchmark test binary under `/usr/bin/time -v`, excluding compiler memory. `BenchmarkSyntheticHadith`, `-test.benchtime=30x`, uses an invented 1,000-record English-shaped export of 19,562,386 bytes and no real religious text. Source identity sets are bounded; bodies stream one record at a time. Results are means under this development host's load, not cold/p95 guarantees or real-corpus relevance evidence.

| Measurement                                           | Result                                                                             |
| ----------------------------------------------------- | ---------------------------------------------------------------------------------- |
| Local acquisition/hash/copy                           | 29.43 ms                                                                           |
| Complete private staging/report                       | 366.00 ms                                                                          |
| Revalidation, synthetic review and atomic publication | 2.179 s                                                                            |
| Qualification process peak RSS                        | 36,360 KiB                                                                         |
| Database bytes                                        | 89,423,872                                                                         |
| FTS shadow-table bytes                                | 4,415,488                                                                          |
| Common-term search, first 20 matches                  | 39.36 ms/op                                                                        |
| Collection edition/count loading                      | 8.16 ms/op                                                                         |
| Chapter page, first 50 reports                        | 1.00 ms/op                                                                         |
| Individual report                                     | 5.65 ms/op                                                                         |
| Concurrent report throughput                          | 2.99 ms/op across the bounded four-connection pool; not individual-request latency |

`EXPLAIN QUERY PLAN` initially showed `SCAN h` and sorting. Separate fixed release-scoped browse queries now use `hadith_chapter_order (release_id,chapter_id,position)` plus existing primary/rights indexes. The measured chapter operation improved from roughly 9.7 ms to roughly 1 ms in these short synthetic campaigns. No architecture/dependency expansion was needed. Real canonical acquisition/import/relevance measurements remain unavailable because no real edition is admitted.

### Builds and remaining gates

Application version is `0.3.0-dev.m3a`. All production builds use `CGO_ENABLED=0 go build -trimpath`:

| Target        | Executable bytes | Runtime qualification                    |
| ------------- | ---------------- | ---------------------------------------- |
| linux/amd64   | 22,482,028       | Built and executed natively; static ELF. |
| linux/arm64   | 21,178,786       | Cross-compilation only.                  |
| freebsd/amd64 | 21,990,027       | Cross-compilation only.                  |
| freebsd/arm64 | 20,654,833       | Cross-compilation only.                  |

Use `CGO_ENABLED=0 go build -trimpath -o bin/salafipedia ./cmd/salafipedia`, explicitly `migrate --data-dir PATH --timeout 30s`, then `serve --data-dir PATH`. Default local address is `http://127.0.0.1:8080/`; no smoke-test server was left running. Use a separate development path and `dev hadith-fixtures --confirm-synthetic` for the invented demonstration. [HADITH.md](HADITH.md) and [HADITH-VALIDATION.md](HADITH-VALIDATION.md) document routes, local imports, exact-report approval/promotion and native FreeBSD smoke commands.

Remaining gates: individually qualified Arabic/English editions and permissions for all six collections; reliable edition inventories, grading provenance and human-reviewed correspondences; actual editorial approvals; the unchanged Quran human review/transliteration gap; visual/browser verification; native FreeBSD execution; and owner review of the proposed QuranEnc update policy. The existing application-defined 24-hour expiry remains enforced, with no undocumented grace period. API acquisition/resume, withdrawal/purge automation and a generic cross-corpus relationship framework remain outside this implementation.

Next milestone: **owner M3a engineering review, then M3b only with subsequent authorization**. Full hadith or Quran content acceptance is not claimed. Suggested commit message: `Add versioned hadith library and shared ingestion`.
