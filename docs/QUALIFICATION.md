# M0 and M1a qualification record

Date: 2026-11-30. Scope: approved source qualification and synthetic Go/SQLite experiments only. Baseline: `7918db7`. Current state and handoff are in [PROGRESS.md](PROGRESS.md). No web application, production migrations, corpus importer, deployment or commit was created.

## Contents

- [Decision and limits](#decision-and-limits)
- [Versions and environment](#versions-and-environment)
- [SQLite qualification](#sqlite-qualification)
- [Search observations and recommendation](#search-observations-and-recommendation)
- [Commands and results](#commands-and-results)
- [Platform builds and executable sizes](#platform-builds-and-executable-sizes)
- [Dependency and vulnerability review](#dependency-and-vulnerability-review)
- [Native FreeBSD instructions](#native-freebsd-instructions)
- [Source admission checkpoint](#source-admission-checkpoint)
- [M1b readiness](#m1b-readiness)

## Decision and limits

**modernc.org/sqlite and FTS5 pass the specified synthetic qualification on native Linux/amd64.** Arabic, English, transliteration and alias searches pass with the separate projection described below; original UTF-8 bytes remain unchanged. All four requested CGO-free test executables compile. FreeBSD/amd64 and FreeBSD/arm64 have not been executed natively. Keep that acceptance gate open.

Retain the approved Go/SQLite architecture and the preferred driver. No driver switch or schema redesign is required by these results. Carry forward explicit connection initialization, conservative normalization, literal exact-match postfiltering, stopped-service backups and transactional index maintenance. These tests qualify primitives, not the final catalogue/schema, scholarly accuracy, complete Quran/hadith editions, physical purge, public deployment, power-loss durability or performance at corpus scale.

The isolated package [internal/qualification](../internal/qualification/) contains only experiments. Its [schema](../internal/qualification/schema.sql) is not an application migration. The 15 [synthetic fixture records](../internal/qualification/testdata/synthetic.json) are artificial language/identity examples, not religious quotations or rulings. Alias mappings are engineering examples pending future editorial approval. There is no `cmd/salafipedia`; that scaffold belongs to M1b.

## Versions and environment

Current versions were rechecked against [Go downloads](https://go.dev/dl/?mode=json), the [supported-release policy](https://go.dev/doc/devel/release), upstream package documentation and Go proxy metadata before creating `go.mod`:

| Item                      | Observed selection                                                          |
| ------------------------- | --------------------------------------------------------------------------- |
| Native host               | Linux/amd64, kernel `7.0.0-44-generic`                                      |
| System Go at entry        | 1.26.8, left in place                                                       |
| Qualification Go          | 1.27.4, downloaded through Go toolchain selection                           |
| Module language           | `go 1.27.0`, toolchain `go1.27.4`                                           |
| Direct SQLite driver      | modernc.org/sqlite v1.63.0                                                  |
| Embedded SQLite runtime   | 3.54.1, returned by `sqlite_version()`                                      |
| Direct Unicode dependency | golang.org/x/text v0.44.0, needed for canonical decomposition/recomposition |
| Driver libc pin           | modernc.org/libc v1.80.1, unchanged from the driver's requirements          |
| Development scanner       | govulncheck v1.10.0, installed outside the repository                       |
| Vulnerability database    | `https://vuln.go.dev`, scanner reported update 2026-11-24 15:56:00 UTC      |
| Compiler for race tests   | `/usr/bin/cc`; production/normal qualification builds use CGO disabled      |

The inspected [SQLite](https://proxy.golang.org/modernc.org/sqlite/@v/v1.63.0.mod) and [x/text](https://proxy.golang.org/golang.org/x/text/@v/v0.44.0.mod) module requirements are compatible with Go 1.27.4. No x/net, HTML parser, CLI framework, ORM, migration library or SQLite alternative was added. Unicode normalization is the demonstrated reason for x/text. Go supplies the rest of the harness and process/file operations.

## SQLite qualification

| Requirement                      | Actual evidence                                                                                                                                                                                      | Result                     |
| -------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------- |
| Database creation and reopen     | Private temporary database with a filename containing spaces; close/reopen, query original index and run integrity checks.                                                                           | Pass                       |
| FTS5 availability                | Create both original and normalized external-content FTS5 tables and run their queries.                                                                                                              | Pass                       |
| Original UTF-8                   | Byte comparison and SHA-256 comparison of every fixture before/after storage; precomposed/decomposed Latin, Arabic marks, quotation marks and a direction mark included. Repeated after restoration. | Pass                       |
| Arabic and English indexing      | Multiword Arabic and English phrases, reversed phrase negatives and case handling.                                                                                                                   | Pass                       |
| Separate normalized text         | Diacritics/tatweel/annotation, digits and transliteration are searched through `normalized`; `original` remains unchanged.                                                                           | Pass                       |
| Transliteration and aliases      | All six requested terminology/name groups, multiple Latin spellings, Arabic labels and apostrophe forms.                                                                                             | Pass on synthetic mappings |
| Exact phrases                    | FTS candidates plus bound `instr(original, ?)` reject punctuation/case differences that token phrases alone admit.                                                                                   | Pass                       |
| Parameterized execution          | Bound insert values and bound MATCH expressions; SQL-looking text round-trips as text.                                                                                                               | Pass                       |
| Foreign keys on every connection | Hold four distinct physical connections, verify foreign keys/trusted schema/full sync and reject orphan writes; retire idle connections and repeat with four new ones.                               | Pass                       |
| Concurrent readers/writer        | Four held reader snapshots remain at the old count while a separate writer commits; fresh readers see the complete new document/index.                                                               | Pass                       |
| Transactions and rollback        | An intentional duplicate-key failure is followed by explicit rollback; document and both FTS indexes remain consistent.                                                                              | Pass                       |
| Context cancellation             | Already-cancelled write rejected; a running billion-step recursive query interrupted by a 50 ms deadline, observed near 50 ms. Database remains usable.                                              | Pass                       |
| WAL recovery                     | Child commits one indexed record, starts another transaction, then exits without closing handles. Parent verifies process exit and nonempty WAL, reopens and recovers only the committed record.     | Pass                       |
| Backup and restore               | Explicit checkpoint and handle closure, streaming copy to a new backup/destination, matching file hashes, reopen and verify all originals, FTS and foreign keys.                                     | Pass                       |
| Malformed search input           | Empty, punctuation-only, invalid UTF-8, control characters and oversized queries rejected; quotes/operators/SQL-looking inputs are literal and cannot alter SQL/FTS structure.                       | Pass                       |
| Database/index consistency       | SQLite integrity/foreign-key checks plus FTS external-content integrity checks after writes, rollback, recovery and restore.                                                                         | Pass                       |
| Race detection                   | Native Linux suite including the child-process scenario.                                                                                                                                             | Pass                       |

The standalone `TestCrashWriter` reports a skip in the parent test listing because it is only a subprocess helper. `TestWALRecoveryAfterProcessExit` invokes it and requires exit status 23; the recovery scenario ran successfully. This is abrupt process exit, not a simulated power cut or storage-controller failure.

The pool is bounded at four connections. DSN `_pragma` parameters initialize `foreign_keys(1)`, `busy_timeout(1000)`, `synchronous(FULL)` and `trusted_schema(0)` per new connection. WAL is enabled explicitly for each test database. Original/index writes occur in the same transaction through fixed, bound statements. There are no FTS triggers or source-controlled SQL execution paths in the harness.

Backups cover the approved stopped-service strategy only. This does not qualify live snapshot APIs, dataset/artifact distribution rights, full application recovery or a production restore CLI. Temporary test databases and compiled executables stay outside Git.

## Search observations and recommendation

### Tokenizer behavior

Raw `unicode61 remove_diacritics 0` over one synthetic record produced these observations:

| Query pair             | Raw-index result                                                                   |
| ---------------------- | ---------------------------------------------------------------------------------- |
| `البِدْعَة` / `البدعة` | Marked query matched; unmarked did not.                                            |
| `تـطـويـل` / `تطويل`   | Plain spelling did not match stored tatweel form.                                  |
| `أَلَم` / `ألم`        | Removing vowel marks in the query alone did not match the raw marked tokenization. |
| `٢:٢٥٥` / `2:255`      | Arabic digits matched; Western digits did not.                                     |
| `Tawḥīd` / `Tawhid`    | Marked Latin matched; plain Latin did not with diacritic removal disabled.         |
| `Bidʼah` / `Bid'ah`    | Modifier-apostrophe form matched; straight-apostrophe form did not.                |

Use the demonstrated tokenizer for both qualified indexes:

```text
unicode61 remove_diacritics 0 categories 'L* N* Co Mn Mc Me'
```

Including combining marks in token categories prevents meaningful retained marks from breaking words. Do Arabic/Latin folding explicitly in the separate projection. The exact index remains an FTS candidate source; it is not proof of literal string equality. The experiment showed that `alpha, beta`, `alpha beta` and `Alpha beta` are normalized token-phrase matches, while the exact postfilter accepts only `alpha beta` for that literal query. See [FTS5 tokenization documentation](https://sqlite.org/fts5.html).

### Conservative projection

The tested projection uses canonical decomposition, removes only an explicit Arabic search-mark set and tatweel, folds Latin combining diacritics and case, converts Arabic-Indic/Persian digits to ASCII, normalizes three apostrophe variants, then canonically recomposes. The original is stored and displayed separately. No projection is a religious edition or export text.

| Input class                     | Experiment decision                                                                                                                                                                                                       |
| ------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Arabic vocalization/annotations | Remove U+0610-U+061A, U+064B-U+0652, U+0670, U+06D6-U+06DC, U+06DF-U+06E4, U+06E7-U+06E8 and U+06EA-U+06ED from search projection only. This is a finite tested starting set, not a claim to cover all Quranic encodings. |
| Tatweel                         | Remove U+0640 from the projection.                                                                                                                                                                                        |
| Alif/hamzah/maddah/wasla        | Preserve distinctions; `ألم` and `الم` remain separate. Plain alif does not automatically match `آ`, `إ` or `ٱ`.                                                                                                          |
| Ta marbuta/ha, maqsura/ya, ayn  | Preserve; negative tests distinguish `رحمة`/`رحمه`, `على`/`علي` and `علم`/`ألم`.                                                                                                                                          |
| Latin transliteration           | Canonically fold Latin accents, so `Tawḥīd` searches as `tawhid`; preserve ayn/hamzah letters rather than treating them as generic punctuation.                                                                           |
| Apostrophes                     | U+2018, U+2019 and U+02BC map to ASCII apostrophe in the projection. Apostrophe removal is not a universal equivalence rule; `Bidah` variants use explicit aliases.                                                       |
| Digits                          | Arabic-Indic and Persian digits map to Western digits in the projection; original spelling is preserved. This does not implement a reference parser.                                                                      |
| Name variants                   | Explicit synthetic alias groups match the requested Ibn Taymiyyah and Ibn al-Qayyim spellings/Arabic names. Future identity resolution must handle ambiguity and editorial review.                                        |

No stemming, general letter conflation, automatic Arabic/English translation or fuzzy matching was added. An initial assertion expecting `آثار` to match stored `وآثار` failed: the conjunction is part of the token. The artificial fixture was corrected for the intended maddah-isolation test. This finding supports explicit aliases/expanded search later, not hidden prefix stripping now.

The experimental query helper accepts a bounded literal phrase and escapes quotes before binding MATCH. It deliberately does not implement the planned production query grammar, Boolean operators, ranking, reference resolver, pagination or normalization-aware highlight maps. Malformed syntax is either rejected by input validation or interpreted as literal text, never passed through as executable FTS syntax. Production exact matching still needs bounded candidate handling and pagination design from the plan.

## Commands and results

Actual commands ran from the repository root unless stated otherwise. The scanner was installed under `/tmp/salafipedia-m1a.axbihl/tools`; builds went to `/tmp/salafipedia-m1a.axbihl`. These paths are session artifacts, not required future locations.

| Command                                                                                                                                                      | Result                                                                                                                         |
| ------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------ |
| `GOTOOLCHAIN=go1.27.4 go version`                                                                                                                            | Downloaded/selected Go 1.27.4 linux/amd64 without replacing system Go.                                                         |
| `GOTOOLCHAIN=go1.27.4 go mod download` / `go mod tidy`                                                                                                       | Passed; generated exact indirect requirements and `go.sum`.                                                                    |
| `GOTOOLCHAIN=go1.27.4 gofmt -w internal/qualification/qualification.go internal/qualification/qualification_test.go internal/qualification/recovery_test.go` | Applied; final `gofmt -l internal/qualification` returned no filenames.                                                        |
| `GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0 go test -v ./...`                                                                                                        | Passed after the two development corrections below; native suite about 0.10 s in the recorded run. Not a search benchmark.     |
| `GOTOOLCHAIN=go1.27.4 CGO_ENABLED=1 GOMAXPROCS=2 go test -race -count=1 ./...`                                                                               | Passed, recorded package duration 1.680 s.                                                                                     |
| `GOTOOLCHAIN=go1.27.4 go vet ./...`                                                                                                                          | Passed.                                                                                                                        |
| `GOTOOLCHAIN=go1.27.4 go mod verify`                                                                                                                         | Passed: all modules verified.                                                                                                  |
| `GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0 go build ./...`                                                                                                          | Passed for the experiment package; no application executable exists.                                                           |
| `GOTOOLCHAIN=go1.27.4 GOBIN=/tmp/salafipedia-m1a.axbihl/tools go install golang.org/x/vuln/cmd/govulncheck@v1.10.0`                                          | Passed; development tool only, not a project dependency.                                                                       |
| `govulncheck ./...` with selected Go first on PATH                                                                                                           | Passed: no vulnerabilities found.                                                                                              |
| `govulncheck -test ./...` with selected Go first on PATH                                                                                                     | Passed: no vulnerabilities found.                                                                                              |
| `GOOS=freebsd GOARCH=amd64 CGO_ENABLED=0 govulncheck -test ./...` with selected Go first on PATH                                                             | Passed: no vulnerabilities found; static analysis, not native execution.                                                       |
| `govulncheck -mode=binary /tmp/salafipedia-m1a.axbihl/qual-linux-amd64.test`                                                                                 | Passed: no vulnerabilities found.                                                                                              |
| `govulncheck -C internal/qualification -scan=module -show=verbose` with selected Go first on PATH                                                            | Passed; checked the selected package's nine external Linux modules and standard library, not every unused module in the graph. |
| `go build ./cmd/salafipedia`                                                                                                                                 | Not run: application scaffold is outside M0/M1a and the path does not exist.                                                   |

Development failures retained in this record: the first test build rejected an unused import; the next run exposed the attached-conjunction fixture expectation. Both were corrected. The initial source vulnerability scan with only `GOTOOLCHAIN=go1.27.4` failed loading Go 1.27 syntax in standard-library packages. Putting the exact selected toolchain's `bin` directory first on PATH and using `GOTOOLCHAIN=local` resolved the package-loading failure. No application dependency was changed to hide it. Module-only scanner invocation also rejected `./...` patterns and then the root with no Go files; `-C internal/qualification` was the working invocation. These failed attempts are not counted as successful scans.

The successful source scan used:

```sh
PATH=/home/lex0de/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.4.linux-amd64/bin:$PATH \
	GOTOOLCHAIN=local /tmp/salafipedia-m1a.axbihl/tools/govulncheck ./...
```

Registry validation also passed: valid JSON, schema/revision 1, unique source IDs, six operation decisions per source, no enabled/admitted/complete sources, nonempty blockers and explicit IslamQA body denial. No source-validation test used copyrighted full text.

## Platform builds and executable sizes

All four outputs are **unstripped test executables**, including the test runtime, synthetic fixtures and SQLite, not application release binaries. `file` reports statically linked ELF for each. Only Linux/amd64 was executed; its test binary passed independently of `go test`.

| Target        | CGO-free compile | Native execution         | Executable bytes |
| ------------- | ---------------- | ------------------------ | ---------------- |
| linux/amd64   | Pass             | Pass on this host        | 12,903,745       |
| linux/arm64   | Pass             | Not available            | 12,351,806       |
| freebsd/amd64 | Pass             | Not available; gate open | 12,385,371       |
| freebsd/arm64 | Pass             | Not available; gate open | 11,829,424       |

Observed SHA-256 values:

```text
linux/amd64   a91a39921aa3f01f90fcc64b1c0dca209f1ddb830dd48b321d4ac4e1f33a6504
linux/arm64   4ceda91b51614d0ef15b0b6806965457c0868eef8b32ada9d5fd942c148ea194
freebsd/amd64 4f491c5bf0c76533b25ae1d9ce6b0768318d0497d4d2c44485cc10d749f44ab6
freebsd/arm64 ed0893602c329479a8393d978c898b2dd3e04475c90b6a21e7d02423ce1d23d4
```

Reproduction command used for each target:

```sh
GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0 GOMAXPROCS=2 \
	GOOS=freebsd GOARCH=amd64 go test -c -trimpath -p 2 \
	-o /tmp/salafipedia-m1a.axbihl/qual-freebsd-amd64.test ./internal/qualification
```

Substitute the target OS/architecture/output name for the other rows. No emulation, remote host, SSH credential, privileged operation or native FreeBSD claim is involved. ELF metadata mentioning a FreeBSD ABI floor is not a tested minimum OS version. The driver [documents all four OS/architecture combinations](https://pkg.go.dev/modernc.org/sqlite@v1.63.0); native qualification remains required.

## Dependency and vulnerability review

The full selected module graph has **26 external modules**. Two are direct; the rest are driver/Unicode dependency-graph requirements. The linked-module sets were examined using `go list -deps -test` for all four targets. The direct driver includes generated SQLite/libc code; a short direct dependency list is not evidence of a tiny transitive footprint.

`All targets` below means compiled into the qualification test binary for each target. `FreeBSD` means compiled there but not into the Linux binaries. `Graph only` means not linked into these test executables; some are upstream development/test/transpiler dependencies. It does not mean their licences can be discarded from a source redistribution that includes them.

| Module                             | Selected version                      | Inspected licence                           | Qualification linkage |
| ---------------------------------- | ------------------------------------- | ------------------------------------------- | --------------------- |
| modernc.org/sqlite                 | v1.63.0                               | BSD-3-Clause; embedded SQLite public domain | All targets, direct   |
| golang.org/x/text                  | v0.44.0                               | BSD-3-Clause, patent notice retained        | All targets, direct   |
| modernc.org/libc                   | v1.80.1                               | BSD-3-Clause plus inherited notices         | All targets           |
| modernc.org/mathutil               | v1.7.1                                | BSD-3-Clause                                | All targets           |
| modernc.org/memory                 | v1.12.1                               | BSD-3-Clause and mmap/Go notices            | All targets           |
| golang.org/x/sys                   | v0.49.0                               | BSD-3-Clause                                | All targets           |
| github.com/dustin/go-humanize      | v1.1.0                                | MIT                                         | All targets           |
| github.com/google/uuid             | v1.6.0                                | BSD-3-Clause                                | All targets           |
| github.com/remyoudompheng/bigfft   | v0.0.0-20230129092748-24d4a6f8daec    | BSD-3-Clause                                | All targets           |
| github.com/mattn/go-isatty         | v0.0.24                               | MIT                                         | FreeBSD               |
| github.com/ncruces/go-strftime     | v1.1.0                                | MIT                                         | FreeBSD               |
| github.com/google/pprof            | v0.0.0-20261016150608-1facf8f91b50    | Apache-2.0 plus BSD notices                 | Graph only            |
| github.com/hashicorp/golang-lru/v2 | v2.0.7                                | MPL-2.0 plus BSD notices                    | Graph only            |
| golang.org/x/mod                   | v0.42.0                               | BSD-3-Clause                                | Graph only            |
| golang.org/x/sync                  | v0.25.0                               | BSD-3-Clause                                | Graph only            |
| golang.org/x/tools                 | v0.52.0                               | BSD-3-Clause                                | Graph only            |
| modernc.org/cc/v4                  | v4.30.6-0.20261101114202-1b9d1a076f6b | BSD-3-Clause                                | Graph only            |
| modernc.org/ccgo/v4                | v4.38.1                               | BSD-3-Clause                                | Graph only            |
| modernc.org/fileutil               | v1.4.0                                | BSD-3-Clause, additional notices            | Graph only            |
| modernc.org/gc/v2                  | v2.6.5                                | BSD-3-Clause, additional Go notices         | Graph only            |
| modernc.org/gc/v3                  | v3.2.0                                | BSD-3-Clause, additional Go notices         | Graph only            |
| modernc.org/goabi0                 | v0.2.0                                | BSD-3-Clause                                | Graph only            |
| modernc.org/opt                    | v0.2.0                                | BSD-3-Clause                                | Graph only            |
| modernc.org/sortutil               | v1.2.1                                | BSD-3-Clause                                | Graph only            |
| modernc.org/strutil                | v1.2.1                                | BSD-3-Clause                                | Graph only            |
| modernc.org/token                  | v1.1.0                                | BSD-3-Clause                                | Graph only            |

Licence review used downloaded pinned module `LICENSE` files, relevant additional `LICENSE-*`/`PATENTS` files and the driver's flattened [third-party notice inventory](https://gitlab.com/cznic/sqlite/-/blob/v1.63.0/LICENSE-3RD-PARTY.md). Libc carries musl, go-netdb and NixOS-related permissive notices; memory carries Go/mmap notices. Preserve those when distributing binaries or vendored source. The driver also describes sqlite-vec and a VFS bridge, but neither optional package is imported here. No vector dependency is needed by the architecture. The MPL component is graph-only for this package; it must be re-evaluated if future imports bring it into a distributed work. Salafipedia's own files remain ISC and do not relicense dependencies.

Native test results and four cross-builds validate the imported dependency paths for those targets. They do not certify every unused module/package in the graph on every OS. Versions are pinned with checksums; the exact driver libc requirement was retained. Source/test/binary vulnerability results are reported above; scanner success covers known database advisories and its analysis scope, not an exhaustive security audit. The extra govulncheck build dependencies are isolated outside project `go.mod`/`go.sum`.

To cover graph-only modules as well, all 26 paths were compared with the official [module advisory index](https://vuln.go.dev/index/modules.json.gz), and all nine matching advisory records' affected ranges were inspected. Only x/mod, x/sys and x/text had index entries. Selected x/mod v0.42.0 is beyond the v0.40.0 fixes for [GO-2026-6179](https://vuln.go.dev/ID/GO-2026-6179.json) and GO-2026-6180. Selected x/sys v0.49.0 is beyond the fixed ranges for GO-2022-0493 and [GO-2026-5024](https://vuln.go.dev/ID/GO-2026-5024.json). Selected x/text v0.44.0 is beyond the fixed ranges for GO-2020-0015, GO-2021-0113, GO-2022-1059, GO-2026-5970 and [GO-2026-6629](https://vuln.go.dev/ID/GO-2026-6629.json), whose newest fix is v0.41.0. The other 23 module paths had no records in that index at review time. This review found no applicable known advisory; it is not a guarantee against undisclosed or unindexed defects.

The retraction check `go list -m -u -json all` returned no `Retracted` entries for the selected graph. No indirect version was upgraded independently merely because a newer version existed.

## Native FreeBSD instructions

The acceptance gate is open because no suitable native environment was authorized or available. Run the following **on the actual FreeBSD host**, under an unprivileged account, from an exact copy of this reviewed repository state. Use a local disk, not NFS/SMB. An operator must make Go 1.27.4 available first; these instructions perform no system package installation or remote access.

With the selected Go directory first on PATH, verify the version before continuing:

```sh
uname -srm
go version
go env GOOS GOARCH CGO_ENABLED
env GOTOOLCHAIN=local go mod download
env GOTOOLCHAIN=local go mod verify
env GOTOOLCHAIN=local CGO_ENABLED=0 go test -count=1 -v -timeout=2m ./...
env GOTOOLCHAIN=local go vet ./...
env GOTOOLCHAIN=local CGO_ENABLED=0 go build ./...
env GOTOOLCHAIN=local CGO_ENABLED=0 go test -c -trimpath \
	-o /tmp/salafipedia-freebsd-qualification.test ./internal/qualification
/tmp/salafipedia-freebsd-qualification.test -test.v -test.timeout=2m
wc -c /tmp/salafipedia-freebsd-qualification.test
sha256 /tmp/salafipedia-freebsd-qualification.test
```

For an already provisioned FreeBSD/amd64 development host with a suitable C compiler, also run:

```sh
env GOTOOLCHAIN=local CGO_ENABLED=1 go test -race -count=1 -timeout=2m ./...
qualification_tools=$(mktemp -d /tmp/salafipedia-tools.XXXXXX)
env GOTOOLCHAIN=local GOBIN="$qualification_tools" \
	go install golang.org/x/vuln/cmd/govulncheck@v1.10.0
env GOTOOLCHAIN=local "$qualification_tools/govulncheck" -test ./...
```

The scanner is installed in a private temporary tools directory outside the checkout. `-race` requires CGO and a C compiler and is [supported on FreeBSD/amd64, not FreeBSD/arm64](https://go.dev/doc/articles/race_detector). A missing compiler or unsupported race target is a recorded skip, not permission to install packages or a native test pass. The normal binary remains CGO-free. Scanner use needs network access; offline execution of the tests does not.

Retain OS/release/architecture, filesystem, Go/scanner/SQLite versions, all command output/exit codes and binary size/hash. Confirm Arabic exact/normalized searches, four fresh/recycled connection checks, simultaneous snapshots, cancellation, unclosed WAL recovery and restored originals/indexes. Report failures verbatim; do not switch drivers or declare another architecture supported based on cross-compilation. Repeat on native FreeBSD/arm64 before qualifying that secondary runtime target.

## Source admission checkpoint

The registry has 13 conditional, 14 unknown, six link-only and three rejected candidates. All 36 remain disabled; zero are admitted or verified complete. Detailed provenance and the new transliteration/Hisn leads are in [SOURCES.md](SOURCES.md#m0-qualification-record).

Remaining blockers include complete Quran artifact/key/basmalah/notes validation; independently reviewed and permission-backed Latin transliteration; hadith API access/edition rights, translators, numbered crosswalks and grade references; Hisn translation/reference/repetition qualification; selected literature edition/rights review; and provider update obligations. IslamQA.info body operations are denied in the registry, including for scraped derivatives. The initial noncommercial decision does not bypass those checks. No publisher was contacted and no complete corpus was acquired.

## M1b readiness

Subsequent approval: the owner authorized M1b using Linux-qualified primitives while retaining native FreeBSD as an open acceptance gate. The paragraphs below preserve the original M1a checkpoint. Current application results and acceptance are recorded in [PROGRESS.md](PROGRESS.md) and [SCHEMA.md](SCHEMA.md).

The Linux-tested primitives are sufficient to propose beginning M1b's minimal scaffold after subsequent owner approval. Native FreeBSD acceptance, all production source admissions, real-corpus relevance/performance, production migrations/rights enforcement and full application backup/purge remain open. Under the original M1a acceptance wording, the milestone is not fully qualified across both native platforms yet. The owner may run the FreeBSD instructions first or explicitly approve carrying that gate into M1b.

Stop at this checkpoint. No M1b package tree, production server, bulk data, deployment, commit or push is authorized by completion of these experiments.
