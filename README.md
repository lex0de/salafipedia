# Salafipedia

Salafipedia is a lightweight, self-hosted Islamic digital library and research platform grounded in the Quran, Sunnah, Athari aqidah and the manhaj of the Salaf al-Salih. It prioritizes preserved original text, traceable editions, direct reading and local Arabic and English search. It retrieves existing texts; it does not generate religious rulings or scholarly refutations.

The canonical production library contains published Tanzil Uthmani Hafs and Hilali-Khan Quran editions. The Arabic OpenITI Wasitiyyah is published in production and in its private review archive. Hadith, supplication and contemporary writing catalogues support edition-aware reading and search as content is admitted. See the [content admission queue](docs/CONTENT-READINESS.md).

The terminal Source Manager shows edition coverage and guides acquisition, review and publication. Seven additional Arabic foundational editions are privately staged for exact review. Two English publisher PDFs are retained separately. [Source Manager](docs/SOURCE-MANAGER.md) · [Foundational works](docs/FOUNDATIONAL-WORKS.md)

Evidence Finder searches local originals and curated external metadata. The Refutation Library publishes manually reviewed research dossiers with exact evidence and counterpositions. Its results identify the edition, exact reference and available context. Use the [operator quick start](docs/QUICK-START.md) to select and serve the production library.

## Contents

- [Operator quick start](docs/QUICK-START.md)
- [Content administration](docs/ADMINISTRATION.md)
- [Source Manager and coverage](docs/SOURCE-MANAGER.md)
- [Requirements](#requirements)
- [Native compilation](#native-compilation)
- [Configuration](#configuration)
- [Initialize and run](#initialize-and-run)
- [CLI commands](#cli-commands)
- [Development fixtures](#development-fixtures)
- [Quran acquisition and review](#quran-acquisition-and-review)
- [Hadith imports and review](#hadith-imports-and-review)
- [Duas and daily adhkar](docs/DUAS.md)
- [Classical books and scholars](docs/BOOKS.md)
- [Contemporary fatawa and articles](docs/FATAWA.md)
- [Canonical production library](docs/PRODUCTION-LIBRARY.md)
- [Evidence Finder and topics](docs/EVIDENCE.md)
- [Refutation Library](docs/REFUTATIONS.md)
- [Dossier authoring](docs/DOSSIER-AUTHORING.md)
- [Editorial review](docs/EDITORIAL-REVIEW.md)
- [Reading and search](#reading-and-search)
- [Testing](#testing)
- [Backup and updates](#backup-and-updates)
- [Permissions and attribution](#permissions-and-attribution)
- [Platform limitations](#platform-limitations)

## Requirements

Build with [Go 1.27.4](https://go.dev/dl/). Pinned direct libraries are [modernc.org/sqlite v1.63.0](https://pkg.go.dev/modernc.org/sqlite@v1.63.0) and [golang.org/x/text v0.44.0](https://pkg.go.dev/golang.org/x/text@v0.44.0). SQLite reports 3.54.1 in the qualified driver. See [the dependency/licence review](docs/QUALIFICATION.md#dependency-and-vulnerability-review).

The production executable needs no C compiler, SQLite CLI, Docker, Node.js, Python, external search server, cloud account or network connection. Initial module/tool downloads and vulnerability scans need network access; native builds/tests can run offline once their dependencies are cached. Race tests additionally need a supported native C toolchain. See [native search measurements](docs/SEARCH-VALIDATION.md) for the tested corpus and hardware.

## Native compilation

From the repository root:

```sh
go version
go mod download
go mod verify
CGO_ENABLED=0 go build -trimpath -o bin/salafipedia ./cmd/salafipedia
./bin/salafipedia --version
./bin/salafipedia --help
```

Keep Go 1.27.4 first on PATH. The existing module uses `go 1.27.0` and `toolchain go1.27.4`; M4b retains the existing dependencies. HTML, CSS, optional citation JavaScript, attributed surah metadata and the default source registry are embedded. The executable can run outside this checkout.

## Configuration

Precedence is explicit CLI flags, then environment, then defaults. Configuration is validated before database operations. `.env.example` is a reference, not an automatically loaded shell file. No dotenv dependency is used. Set environment variables through your shell or service manager.

| Environment variable        | Default                                            | CLI override      |
| --------------------------- | -------------------------------------------------- | ----------------- |
| `SALAFIPEDIA_DATA_DIR`      | XDG data directory or `~/.local/share/salafipedia` | `--data-dir`      |
| `SALAFIPEDIA_LISTEN`        | `127.0.0.1:8080`                                   | `--listen`        |
| `SALAFIPEDIA_BASE_URL`      | `http://127.0.0.1:8080`                            | `--base-url`      |
| `SALAFIPEDIA_LOG_LEVEL`     | `info`                                             | `--log-level`     |
| `SALAFIPEDIA_READ_TIMEOUT`  | `10s`                                              | `--read-timeout`  |
| `SALAFIPEDIA_WRITE_TIMEOUT` | `15s`                                              | `--write-timeout` |

Without an explicit data directory, nonempty `XDG_DATA_HOME` must be absolute; the default data path is its `salafipedia` child. Otherwise the user home fallback applies. An explicit data directory or usable XDG default does not require HOME to be set. Duration values must be positive and at most five minutes. `--timeout` defaults to `2s` for lock acquisition, database operations and each web query. Increase it explicitly for slower maintenance work. HTTP header and idle timeouts are five and sixty seconds. Search accepts at most 256 characters and 16 normalized terms, with four concurrent searches and twenty results per page.

Use `--manifest PATH` to validate and use a local schema-one registry instead of the embedded registry. Exact qualified Quran exports and commit-pinned OpenITI work files can be acquired through their limited provider adapters. A manifest cannot directly admit an edition. Registry changes require stopping the service and explicitly running `migrate` with the same manifest. Starting the service requires the matching installed snapshot. [Register an edition](docs/SOURCE-MANAGER.md#register-a-new-edition)

## Initialize and run

Use an unprivileged account and a local filesystem. A newly created data directory is 0700 and database/sidecars are private. Existing directories/files with group/other permissions or symlinks at the database boundary are rejected. If supplying an existing empty directory, set it to 0700 yourself.

```sh
./bin/salafipedia migrate
./bin/salafipedia verify
./bin/salafipedia serve
```

Open **http://127.0.0.1:8080/**. The empty library and source catalogue work before any fixtures are installed. `serve` never seeds data, migrates schemas, downloads texts or resets an incompatible database. SIGINT or SIGTERM stops the listener and drains requests; normal server shutdown exits successfully.

For a different listener, also set the canonical citation origin explicitly:

```sh
./bin/salafipedia serve --listen 127.0.0.1:8088 --base-url http://127.0.0.1:8088
```

The base URL must be an HTTP(S) origin without credentials, path, query or fragment. Citation URLs never use the HTTP Host or forwarded headers. Public deployment is not part of M1b; it requires separate operator configuration, a TLS reverse proxy and access restrictions suitable for the installation. There are no web write/admin endpoints or accounts.

## CLI commands

Common options may appear before or after command words. `--json` enables machine-readable reports for maintenance/source commands. Logs and failures go to stderr; reports go to stdout. `serve` logs server lifecycle only and does not log search text.

| Command                                   | Behavior                                                                |
| ----------------------------------------- | ----------------------------------------------------------------------- |
| `--help`                                  | Show implemented commands and options.                                  |
| `--version`                               | Print application version.                                              |
| `migrate`                                 | Explicitly initialize/update schema and source metadata.                |
| `serve`                                   | Run the read-only local website.                                        |
| `sources list`                            | List public metadata and local admission when a DB exists.              |
| `sources verify --source ID`              | Validate local metadata and report the blocked admission state.         |
| `review approve-fidelity`                 | Inspect and authorize an eligible pinned official edition.              |
| `verify`                                  | Check schema, original/snapshot hashes, projections and FTS.            |
| `dev fixtures --confirm-synthetic`        | Publish the embedded invented dataset into an empty library.            |
| `dev dua-fixtures --confirm-synthetic`    | Publish three invented reading-card editions in development.            |
| `dev book-fixtures --confirm-synthetic`   | Add two invented multivolume book editions.                             |
| `dev hadith-fixtures --confirm-synthetic` | Add two isolated six-record invented hadith-shaped editions.            |
| `import --source ID --file PATH`          | Verify pinned local bytes and stage a private validation run.           |
| `import --source ID --network`            | Explicitly acquire only a qualified fixed provider export.              |
| `import list`                             | List at most 100 import runs.                                           |
| `import show --run ID`                    | Inspect run identities, state and report/artifact hashes.               |
| `import report --run ID`                  | Emit the exact hashed validation report bytes.                          |
| `import revalidate --run ID`              | Check retained artifacts/report/staging without rewriting or approving. |
| `import approve`                          | Record a named exact-report review and publication authority.           |
| `import promote --run ID`                 | Revalidate and atomically activate the approved edition release.        |
| `scholars approve`                        | Record an explicit identity review without admitting a work.            |
| `index status\|verify\|rebuild`           | Inspect, verify or rebuild currently eligible indexes.                  |
| `backup --output PATH`                    | Create and register a verified stopped-library backup.                  |
| `backup inspect\|verify\|list`            | Check a package or inspect the registered backup inventory.             |
| `restore --file PATH --data-dir NEW_PATH` | Restore with the trusted current withdrawal ledger and head.            |
| `maintenance status\|adopt\|recover`      | Inspect the library or administer its trusted ledger.                   |
| `sources withdrawals\|withdrawal-status`  | Inspect current withdrawals and affected content and backups.           |
| `releases list\|show\|rollback`           | Inspect or activate a permitted historical release.                     |
| `sources check --source ID --online`      | Record an explicit official current-version check.                      |

`sources verify` performs no network check, scholarly review or acquisition. It returns **3** when no local records are currently readable for that source. If a database exists, metadata commands check its schema/registry and current admission; without one they inspect the registry only. Synthetic source metadata is available through the website after fixture publication. All maintenance commands require a stopped service.

Exit codes: 0 success/no-op; 1 operational failure; 2 usage/configuration; 3 blocked source admission; 4 manifest/schema/integrity failure; 130 interrupted CLI work. Graceful cancellation of the server returns 0. JSON failures include `code`, `error` and `exit`; no body text, secret evidence or query is emitted.

Dossier administration is CLI-only. Create or revise a private JSON draft, attach an exact source citation, submit for qualified review and explicitly authorize publication. [Commands and format](docs/DOSSIER-AUTHORING.md) · [Review and publication](docs/DOSSIER-REVIEW.md)

## Development fixtures

Use a separate, explicitly named data directory. This command cannot fetch content, name a real source or grant permissions to any religious dataset. It refuses an existing content collection and is never invoked by startup.

```sh
./bin/salafipedia migrate --data-dir ./data/development
./bin/salafipedia dev fixtures --data-dir ./data/development --confirm-synthetic
./bin/salafipedia verify --data-dir ./data/development
./bin/salafipedia serve --data-dir ./data/development
```

The six records comprise four readable Arabic/English/transliteration/mixed-language samples and two stored records whose display/index decisions are denied or unknown. A fourth synthetic source is unavailable and has no documents. Invented authors share an ambiguous search alias; results retain their separate identities. A development database refuses production Quran admission. Automated Quran tests generate clearly synthetic 114-surah structures separately; no invented Quran verses, hadith or scholarly quotations are used.

Add the hadith development demonstration explicitly with `./bin/salafipedia dev hadith-fixtures --data-dir ./data/development --confirm-synthetic --timeout 30s`. It uses the shared staging/review/publication infrastructure with synthetic-only review labels. It refuses a nonempty production library and cannot authorize real content. Equal report numbers deliberately do not establish bilingual correspondence. The first report alone has an explicit synthetic translation mapping, two invented assessments and a denied note. Browse `/hadith` after starting the server.

To add invented Q&A, articles and transcript records, run `./bin/salafipedia dev writing-fixtures --data-dir ./data/development --confirm-synthetic`. Open /fatawa and /articles after starting the server. See [the complete demo](docs/FATAWA.md#development-demonstration).

## Quran acquisition and review

Use a production data directory separate from development fixtures. Stop the service before these commands. Acquisition and dry runs do not imply editorial approval:

```sh
./bin/salafipedia migrate --data-dir ./data/library --timeout 30s
./bin/salafipedia import --source tanzil-uthmani-hafs --network \
	--data-dir ./data/library --timeout 2m --json
./bin/salafipedia import --source quranenc-hilali-khan --network \
	--data-dir ./data/library --timeout 2m --json
./bin/salafipedia import list --data-dir ./data/library
./bin/salafipedia import report --run RUN_ID --data-dir ./data/library
```

For a local export use `--file PATH` instead of `--network`; the registry's exact artifact size and SHA-256 still apply. Add `--dry-run` to validate without creating an approvable run. The report includes all 114 verse counts, original-field digests, notes/headings counts, selected reference hashes and update differences. Review the complete original artifact and conventions before naming a reviewer. [INGESTION.md](docs/INGESTION.md) gives the required approval/promotion commands, update procedure and backup layout. [QURAN-VALIDATION.md](docs/QURAN-VALIDATION.md) identifies the actual private reports and their hashes from this session.

QuranEnc requires current updates. The application uses an explicit version check valid for 24 hours as a conservative operational policy. It makes no background requests: an expired check or a detected newer version hides that edition until conditions are met. Arabic reading remains offline; Hilali-Khan reading is offline within the recorded freshness window. This limit and historical-version restrictions are documented in [QURAN.md](docs/QURAN.md). Do not treat the application window as a provider-specified 24-hour rule.

## Hadith imports and review

Production hadith candidates remain disabled. No API key, publisher permission or derivative text licence is assumed. The working local export contract, qualification pins, source-specific limits and exact approval commands are in [HADITH-VALIDATION.md](docs/HADITH-VALIDATION.md). Only an individually qualified external manifest can enable local acquisition; dry-run, complete structural validation and exact-report human approval precede publication. No raw derivative dataset or guessed provider network adapter is advertised.

Use `import --source ID --file /private/edition.jsonl --manifest /private/manifest.json --data-dir /private/library --timeout 5m` after qualification. Then inspect `import report`, run `import revalidate`, perform the actual review, record its exact hash with `import approve` and explicitly `import promote`. [INGESTION.md](docs/INGESTION.md) explains the shared workflow. Existing Quran review material can migrate on a private copy without changing the report hashes when the applicable Quran specification is unchanged.

## Reading and search

Available routes include `/refutations`, `/refutations/{slug}`, `/evidence`, `/topics`, `/topics/{slug}`, `/books`, `/scholars`, `/fatawa`, `/articles`, `/duas`, `/adhkar/{routine}`, collection and chapter readers in [DUAS.md](docs/DUAS.md), `/quran`, `/quran/{surah}`, `/quran/{surah}/{ayah}`, `/hadith`, edition/book/chapter/report routes documented in [HADITH.md](docs/HADITH.md), `/`, `/library`, `/search`, `/sources`, `/sources/{id}`, `/documents/{id}`, `/documents/{id}/versions/{version}`, `/citations/{id}`, `/healthz` and `/readyz`. Quran, hadith and dua routes expose accurate unavailable states before admission. Contemporary catalogues separate external sites from locally admitted editions. Readers have server-rendered modes, version-aware citations, original notes and permission-checked copy/print tools.

Normalized word search combines literal terms with AND. It folds specified Arabic marks/tatweel, Latin diacritics/apostrophes and Arabic/Persian digits in a separate projection. It preserves hamzah, maddah, waslah, ayn, ta marbutah and alif maqsura distinctions. Exact phrase mode checks the original substring, including case, punctuation, spacing and marks, after FTS candidate selection. Operators supplied by a reader remain literal text. There is no stemming, fuzzy matching or generated answer.

References such as `2:255`, `٢:٢٥٥`, `۲:۲۵۵`, `Qur'an 2:255`, `Al Baqarah 255`, `البقرة 255`, `112` and `112:1-4` resolve before lexical search. `/search` supports `corpus=quran` and an edition ID. Results use deterministic tiers for exact wording, normalized phrases, all terms and explicit curated aliases. Evidence Finder highlights contiguous original excerpts, labels the matched field and separates local texts from external metadata. See [search modes and ranking](docs/SEARCH.md). Quran citations pin an exact release and never silently replace a cited revision. Current rights and QuranEnc conditions also apply to old releases. Text copy and print controls require export permission; complete original fields and notices accompany copied text. Reading, manual citation copying and navigation work without JavaScript.

Hadith references include `Bukhari 1a`, `البخاري ١`, `Muslim 1907a`, `Bukhari [EDITION_ID;provider] 12/45` and `Bukhari Book 1 Hadith 1`. Multiple edition/numbering matches produce choices. Hadith filters include `corpus=hadith`, collection, edition, book, chapter, language, source narrator field, grading scholar and exact attributed grade. A grade filter requires its named authority; no automatic authenticity verdict is generated. Original matched passages, source context and permitted assessments remain separate.

Contemporary search supports explicit fatwa numbers, author and institution filters, source, editorial subject, resource type and original question or answer fields. Linked-source matches contain only independently written metadata. See [the writing import, review and publication procedure](docs/FATAWA-VALIDATION.md).

## Testing

```sh
gofmt -l cmd internal sources scripts
CGO_ENABLED=0 go test -count=1 -timeout 15m ./...
go vet ./...
go mod verify
CGO_ENABLED=1 go test -race -count=1 -timeout 35m ./...
go install golang.org/x/vuln/cmd/govulncheck@v1.10.0
govulncheck -test ./...
go test ./internal/search -run '^$' -fuzz FuzzCompile -fuzztime=5s
go test ./internal/search -run '^$' -fuzz FuzzNormalize -fuzztime=5s
go test ./internal/catalog -run '^$' -fuzz FuzzManifest -fuzztime=5s
go test ./internal/ingest -run '^$' -fuzz FuzzQuranParsers -fuzztime=10s -parallel=2
go test ./internal/quran -run '^$' -fuzz FuzzReference -fuzztime=10s -parallel=2
go test ./internal/hadith -run '^$' -fuzz FuzzReference -fuzztime=5s -parallel=2
go test ./internal/ingest/hadith -run '^$' -fuzz FuzzLocalParser -fuzztime=5s -parallel=2
```

Put the selected Go `bin` directory first on PATH for govulncheck, as explained in [QUALIFICATION.md](docs/QUALIFICATION.md). The original SQLite qualification suite remains independent of production packages. See [PROGRESS.md](docs/PROGRESS.md) for executed results, smoke tests, build sizes and open gates. The GitHub workflow is added but has not been executed on GitHub in this session.

## Backup and updates

Stop the service for database writes, backup, restore preparation and withdrawal. If schema 008 is already bound to a ledger, continue using the existing lineage. Keep the canonical production directory. An unbound legacy installation requires the one-time `maintenance adopt` procedure on its verified predecessor. M6b preserves migrations 001–008. A populated legacy database cannot be opened for service until it has a trusted lineage.

Use `backup --output` to create a new verified package. Keep the current ledger and its latest trusted head separately. Restore with `restore` to a new directory and review the restored inventory on loopback first. Full backup and restoration honor current storage permissions, including retention decisions for withdrawn sources. Physical purge remains open. Routine startup is offline. [Backup](docs/BACKUP.md) · [Recovery drill](docs/RESTORE.md) · [Withdrawal](docs/WITHDRAWAL.md) · [Maintenance](docs/MAINTENANCE.md)

## Permissions and attribution

Application code and original artificial fixtures use [ISC](LICENSE). Third-party datasets and dependencies retain their own licences; the application licence grants no rights over religious texts. Dependency notices must accompany distributed binaries as applicable; [QUALIFICATION.md](docs/QUALIFICATION.md#dependency-and-vulnerability-review) identifies the reviewed notices.

Acquisition (`fetch`), storage, indexing, display, export and redistribution are distinct decisions. Unknown fails closed. No software licence, architecture approval or noncommercial intent admits a corpus. IslamQA.info remains factual link metadata only, with all body capabilities denied. Its questions, answers, title catalogue and snippets are not acquired or indexed. The 12 verified local language records store only factual metadata and external links. See the [permission evidence](docs/ISLAMQA-VALIDATION.md).

Quran text retains Tanzil's notice and link. Translations retain QuranEnc credits, version, original transcript information and all supplied explanatory material. Tanzil surah metadata v1.0 is marked CC BY, copyright 2008-2009 Tanzil.info. The canonical library already records approvals for both published Quran editions. A complete transliteration and additional corpus qualifications remain open. [Sources](docs/SOURCES.md) · [Content policy](docs/CONTENT_POLICY.md) · [Schema](docs/SCHEMA.md)

## Platform limitations

Run `./scripts/qualify-native.sh` for an isolated native Linux or FreeBSD check. It uses Go 1.27.4, a private synthetic library, the existing dependency cache and loopback HTTP. [Native procedure](docs/FREEBSD-QUALIFICATION.md) · [Performance](docs/PERFORMANCE.md) · [Release readiness](docs/RELEASE-READINESS.md)

Linux/amd64 is executed natively. CGO-free Linux/amd64, Linux/arm64, FreeBSD/amd64 and FreeBSD/arm64 executables cross-build. Other architectures have not been executed natively. **Native FreeBSD acceptance remains open.** See [the application smoke-test instructions](docs/SCHEMA.md#native-freebsd-acceptance) and the retained [database qualification procedure](docs/QUALIFICATION.md#native-freebsd-instructions). No SSH, privileged installation or remote runtime test has been performed.

M6b was inspected in Firefox at desktop and mobile widths. Native HTTP and automated permissions checks ran separately. The verified production copy contains both Quran editions and the Arabic OpenITI Wasitiyyah. Performance results distinguish actual sources from synthetic records. [Validation and remaining gates](docs/OPERATIONS-VALIDATION.md) · [Performance](docs/PERFORMANCE.md)
