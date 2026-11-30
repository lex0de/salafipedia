# Salafipedia implementation progress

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
