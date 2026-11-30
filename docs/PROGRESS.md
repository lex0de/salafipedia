# Salafipedia implementation progress

Updated: 2026-11-30. Current milestone: **M0/M1a review checkpoint reached; native FreeBSD gate open**. Baseline commit: `7918db7` *(initial docs)*. No commit was made. This file is the persistent handoff record; update it when tasks, evidence or test results change.

## Authorization and architecture decisions

The owner approved [PLAN.md](PLAN.md), [SOURCES.md](SOURCES.md), [CONTENT_POLICY.md](CONTENT_POLICY.md) and the repository instructions. Execution is limited to M0 source qualification and M1a minimal Go/SQLite qualification. M1b, full application scaffolding, bulk corpus downloads, remote/privileged access, deployment, commits and pushes are not authorized.

Approved: modular Go monolith, standard library first, SQLite/FTS5 subject to qualification, modernc.org/sqlite preferred, separate original/search text, server-rendered HTML with minimal JS later, CLI administration, atomic publication, versioned citations/registry, native Linux/FreeBSD and offline reading after acquisition. Application software uses ISC; initial project use is noncommercial. Individual sources still need rights and editorial admission.

## Completed tasks

- Rechecked the clean repository baseline and applicable root instructions.
- Recorded owner approval in the planning document statuses without rewriting the plans.
- Rechecked public version metadata: Go 1.27.4, modernc.org/sqlite v1.63.0, x/text v0.44.0 and development-only x/vuln v1.10.0. These match current metadata; they were not selected solely from the previous plan.
- Created the 36-entry candidate registry with no enabled/admitted sources, distinct hadith edition identities and explicit IslamQA body denial.
- Added isolated synthetic SQLite experiments, SQL and 15 artificial records. Linux UTF-8/search/transaction/cancellation/WAL/restore and race tests pass.
- Cross-compiled CGO-free test executables for all four requested targets. Native execution remains limited to Linux/amd64.
- Verified source/test/binary vulnerability scans, the graph-wide advisory index/ranges, dependency retractions and module checksums. No applicable known advisory or selected-module retraction was found.
- Recorded all 26 external dependency versions/licences, target linkage differences, executable sizes and exact native FreeBSD instructions in [QUALIFICATION.md](QUALIFICATION.md).
- Added the required ISC software licence. No corpus, web scaffold, production importer or production migration was added.

## Outstanding tasks

- Run the recorded native FreeBSD/amd64 tests on a separately authorized host. FreeBSD/arm64 and Linux/arm64 native execution are also untested. Cross-builds are not runtime acceptance.
- Admit exact source editions only after rights, full key/count/notes/reference review and named human/editorial approval. Every registry entry remains disabled.
- Resolve a complete independently reviewed Latin transliteration. Understand Quran's dated preface supplies human credits; exact complete edition, rights and independent validation remain open. Eliyasee's print edition is another identified lead, not an approved export.
- Obtain separately authorized Sunnah.com access/rights if pursued; qualify the six Arabic/English editions, translators, numbering and grading sources.
- Qualify Hisn items 2846907/39062 and any selected scholarly works individually. No whole-corpus admission.
- Obtain subsequent owner approval before M1b. Source blockers do not block synthetic-data infrastructure; the open FreeBSD gate must remain explicit.

## Dependency versions

Installed system Go remains 1.26.8 linux/amd64. Qualification uses Go 1.27.4 with a `go 1.27.0` module directive. Direct dependencies: modernc.org/sqlite v1.63.0 and golang.org/x/text v0.44.0. The driver retains modernc.org/libc v1.80.1 and reports SQLite 3.54.1. Govulncheck v1.10.0 is a development tool installed outside the repository. The full 26-module graph and licence/linkage matrix are in [QUALIFICATION.md](QUALIFICATION.md#dependency-and-vulnerability-review); exact requirements and checksums are in `go.mod`/`go.sum`.

## Source qualification status

No production source is admitted. The [registry](../sources/manifest.json), schema version 1/revision 1, contains 36 candidates: 13 conditional, 14 unknown, six link-only and three rejected. Every entry is disabled with explicit blockers and null observed full-edition counts. QuranEnc Hilali-Khan version 1.1.3 was rechecked; the chosen hadith/dua/OpenITI repository commits are recorded. IslamQA.info's body fetch/store/index/display/export/redistribution are explicitly denied. No complete corpus was downloaded and no publisher/API-key request was sent. Initial noncommercial use does not waive edition-specific conditions.

## Test results

Passed under Go 1.27.4: gofmt, native CGO-free `go test -v ./...`, `go test -race -count=1 ./...`, `go vet ./...`, `go mod verify`, `CGO_ENABLED=0 go build ./...`, four target test-binary builds, Linux test-binary execution and source/test/binary vulnerability checks. FreeBSD-target static vulnerability analysis also passed. [QUALIFICATION.md](QUALIFICATION.md#commands-and-results) records actual command variants and results.

Final document/registry checks passed: five documents, 81 local links/anchors, two embedded JSON examples, manifest identity/status/permission invariants and `git diff --check`. `gofmt -l` returned no files. No application tests were repeated merely for documentation edits.

SQLite/FTS5 tests pass for original UTF-8 hashes, Arabic/English phrases, separate normalized text, transliteration/aliases, literal exact postfilter, parameter binding, eight fresh/recycled connection checks, concurrent snapshots and writes, rollback, context cancellation, unclosed WAL recovery, closed-file backup/restore and malformed queries. The standalone crash-writer skip is intentional; its parent test successfully executes and waits for the child.

Initial failures: unused test import; an incorrect fixture expectation for an attached Arabic conjunction; scanner package-loading version mismatch fixed by placing the exact selected Go binary first on PATH; module-only scanner invocation required `-C internal/qualification` with no patterns. All are recorded with the successful corrections; none was hidden by dropping a required feature or switching drivers.

## Known limitations

- No native FreeBSD environment is authorized or available in this session.
- Source permissions, exact edition coverage and human review remain incomplete.
- Supported-platform documentation and cross-compilation alone do not establish native runtime support.
- The qualifier is not a production query parser, reference resolver, rights engine, migration system or server. The registry encodes policy; no reader/importer exists yet.
- Raw unicode61 does not remove Arabic marks/tatweel, map digit scripts, strip Arabic conjunctions or resolve spelling aliases. The conservative separate projection passes the synthetic tests; full-corpus relevance remains unmeasured.
- No power-loss, live backup, physical purge, large-corpus performance or scholarly text accuracy certification was performed. Test executable sizes are not application release sizes.

## Next milestone

M1b can be proposed using the Linux-qualified primitives, subject to owner approval and an explicit decision about carrying the native FreeBSD gate. Full dual-platform M1a acceptance remains open. No architecture redesign or driver replacement is recommended. Stop here; do not start M1b automatically.

Suggested commit message: `Qualify Go SQLite FTS5 and seed source registry`
