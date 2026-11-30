# Salafipedia implementation progress

Updated: 2026-11-30. Current milestone: **M2 engineering implemented and validated on Linux, ready for review; Quran content admission and native FreeBSD acceptance remain open**. Reviewed repository baseline: `fde26f2e611e2e0a7bcb718fa57a1057fc868e32` *(`Implement M1b library scaffold and local search`)*. All requested repository files were read in full. This is the persistent implementation handoff. No commit, push or public deployment was performed.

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
