# Salafipedia

Salafipedia is a lightweight, self-hosted Islamic digital library and research platform grounded in the Quran, Sunnah, Athari aqidah and the manhaj of the Salaf al-Salih. It prioritizes preserved original text, traceable editions, direct reading and local Arabic and English search. It retrieves existing texts; it does not generate religious rulings or scholarly refutations.

M1b provides the native executable, explicit migrations, source catalogue, read-only website and synthetic document/search/citation demonstration. **No religious corpus is imported or admitted.** All 36 production candidates remain disabled. The optional development dataset is invented engineering prose, visibly labelled throughout the interface.

## Contents

- [Requirements](#requirements)
- [Native compilation](#native-compilation)
- [Configuration](#configuration)
- [Initialize and run](#initialize-and-run)
- [CLI commands](#cli-commands)
- [Development fixtures](#development-fixtures)
- [Reading and search](#reading-and-search)
- [Testing](#testing)
- [Backup and updates](#backup-and-updates)
- [Permissions and attribution](#permissions-and-attribution)
- [Platform limitations](#platform-limitations)

## Requirements

Build with [Go 1.27.4](https://go.dev/dl/). Pinned direct libraries are [modernc.org/sqlite v1.63.0](https://pkg.go.dev/modernc.org/sqlite@v1.63.0) and [golang.org/x/text v0.44.0](https://pkg.go.dev/golang.org/x/text@v0.44.0). SQLite reports 3.54.1 in the qualified driver. See [the dependency/licence review](docs/QUALIFICATION.md#dependency-and-vulnerability-review).

The production executable needs no C compiler, SQLite CLI, Docker, Node.js, Python, external search server, cloud account or network connection. Initial module/tool downloads and vulnerability scans need network access; native builds/tests can run offline once their dependencies are cached. Race tests additionally need a supported native C toolchain. No RAM, disk-capacity or real-corpus performance recommendation has yet been measured.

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

Keep Go 1.27.4 first on PATH. The existing module uses `go 1.27.0` and `toolchain go1.27.4`; no dependency versions were changed for M1b. HTML, CSS, optional citation JavaScript and the default source registry are embedded. The executable can run outside this checkout.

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

Use `--manifest PATH` to validate and use a local version-one registry instead of the embedded registry. No arbitrary URL is accepted. M1b rejects enabled production sources and network acquisition. Registry changes require stopping the service and explicitly running `migrate` with the same manifest; startup rejects a mismatched snapshot. The running process uses the validated startup registry, so editing an external file does not change an already running service.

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

| Command                            | Behavior                                                        |
| ---------------------------------- | --------------------------------------------------------------- |
| `--help`                           | Show implemented commands and options.                          |
| `--version`                        | Print application version.                                      |
| `migrate`                          | Explicitly initialize/update schema and source metadata.        |
| `serve`                            | Run the read-only local website.                                |
| `sources list`                     | List public production candidate metadata, without opening DB.  |
| `sources verify --source ID`       | Validate local metadata and report the blocked admission state. |
| `verify`                           | Check schema, original/snapshot hashes, projections and FTS.    |
| `dev fixtures --confirm-synthetic` | Publish the embedded invented dataset into an empty library.    |

`sources verify` performs no network check, scholarly review or content acquisition. Its exit code is **3** for every current unadmitted candidate, even though local metadata validation succeeds. `sources list` lists the production registry; synthetic source metadata is available through the website after fixture publication.

Exit codes: 0 success/no-op; 1 operational failure; 2 usage/configuration; 3 blocked source admission; 4 manifest/schema/integrity failure; 130 interrupted CLI work. Graceful cancellation of the server returns 0. JSON failures include `code`, `error` and `exit`; no body text, secret evidence or query is emitted.

## Development fixtures

Use a separate, explicitly named data directory. This command cannot fetch content, name a real source or grant permissions to any religious dataset. It refuses an existing content collection and is never invoked by startup.

```sh
./bin/salafipedia migrate --data-dir ./data/development
./bin/salafipedia dev fixtures --data-dir ./data/development --confirm-synthetic
./bin/salafipedia verify --data-dir ./data/development
./bin/salafipedia serve --data-dir ./data/development
```

The six records comprise four readable Arabic/English/transliteration/mixed-language samples and two stored records whose display/index decisions are denied or unknown. A fourth synthetic source is unavailable and has no documents. Invented authors share an ambiguous search alias; results retain their separate identities. Synthetic permissions are isolated by reserved source IDs, a persistent development marker, source/edition grants and a synthetic-only reader gate. Production candidate statuses are unchanged.

## Reading and search

Available routes are `/`, `/library`, `/search`, `/sources`, `/sources/{id}`, `/documents/{id}`, `/documents/{id}/versions/{version}`, `/citations/{id}`, `/healthz` and `/readyz`. Quran, Hadith, Duas/Adhkar, Fatawa, Books, Scholars, Topics, Evidence Finder and Refutations are labelled unavailable navigation sections, not imported collections.

Normalized word search combines literal terms with AND. It folds specified Arabic marks/tatweel, Latin diacritics/apostrophes and Arabic/Persian digits in a separate projection. It preserves hamzah, maddah, waslah, ayn, ta marbutah and alif maqsura distinctions. Exact phrase mode checks the original substring, including case, punctuation, spacing and marks, after FTS candidate selection. Operators supplied by a reader remain literal text. There is no stemming, fuzzy matching or generated answer.

Results use deterministic document-ID order and generation-bound cursors, not scholarly ranking. Excerpts are contiguous original-text prefixes; they are not match highlighting. Citation copying exports metadata and a stable version URL, never the passage body. JavaScript is optional: the copyable citation field and all reading/search controls work without it. Only active, published, permitted versions resolve in M1b; superseded-release browsing is deferred.

## Testing

```sh
gofmt -l cmd internal sources
CGO_ENABLED=0 go test -count=1 ./...
go vet ./...
go mod verify
CGO_ENABLED=1 go test -race -count=1 ./...
go install golang.org/x/vuln/cmd/govulncheck@v1.10.0
govulncheck -test ./...
go test ./internal/search -run '^$' -fuzz FuzzCompile -fuzztime=5s
go test ./internal/search -run '^$' -fuzz FuzzNormalize -fuzztime=5s
go test ./internal/catalog -run '^$' -fuzz FuzzManifest -fuzztime=5s
```

Put the selected Go `bin` directory first on PATH for govulncheck, as explained in [QUALIFICATION.md](docs/QUALIFICATION.md). The original SQLite qualification suite remains independent of production packages. See [PROGRESS.md](docs/PROGRESS.md) for executed results, smoke tests, build sizes and open gates. The GitHub workflow is added but has not been executed on GitHub in this session.

## Backup and updates

Readers hold shared advisory maintenance locks for the service lifetime. `migrate`, `verify` and fixture publication acquire an exclusive lock with a timeout. Stop the service before maintenance. Do not run another SQLite writer outside this locking protocol.

Migrations are embedded, transactional and SHA-256 tracked. Modified/newer/unrecognized histories are rejected. Repeating `migrate` with the same schema and registry is a no-op. Before changing an existing registry snapshot, the CLI checkpoints WAL, closes SQLite, writes and re-reads a private backup, verifies its SHA-256, writes backup metadata, then reopens the database. Database snapshots contain permission/review records and exact private registry bytes; M1b has no external imported artifacts. Full backup/restore/purge commands are deferred.

For a manual backup, stop the server, wait for it to exit, run `verify` successfully, then copy the closed `library.sqlite` and all remaining SQLite sidecars together to a private destination. A lone main-file copy while WAL is live is unsafe. Preserve the external manifest if you use one. Never delete sidecars to force a checkpoint. Restore into a new 0700 directory, retain matching sidecars if present, supply the same manifest and run `verify` before serving. Do not overwrite the working directory or revive content whose grants have changed. Later corpus/artifact/withdrawal support will require its own operational acceptance.

## Permissions and attribution

Application code and original artificial fixtures use [ISC](LICENSE). Third-party datasets and dependencies retain their own licences; the application licence grants no rights over religious texts. Dependency notices must accompany distributed binaries as applicable; [QUALIFICATION.md](docs/QUALIFICATION.md#dependency-and-vulnerability-review) identifies the reviewed notices.

Acquisition (`fetch`), storage, indexing, display, export and redistribution are distinct decisions. Unknown fails closed. No software licence, architecture approval or noncommercial intent admits a corpus. IslamQA.info remains factual link metadata only, with all body capabilities denied. Its questions, answers, title catalogue and snippets are not acquired or indexed.

See [SOURCES.md](docs/SOURCES.md), [CONTENT_POLICY.md](docs/CONTENT_POLICY.md), [SCHEMA.md](docs/SCHEMA.md) and [PLAN.md](docs/PLAN.md). Missing Quran transliteration rights/review, complete edition/notes checks, hadith access/translation/grade provenance and selected work permissions remain external blockers.

## Platform limitations

Linux/amd64 is executed natively. CGO-free Linux/amd64, Linux/arm64, FreeBSD/amd64 and FreeBSD/arm64 executables cross-build. Other architectures have not been executed natively. **Native FreeBSD acceptance remains open.** See [the application smoke-test instructions](docs/SCHEMA.md#native-freebsd-acceptance) and the retained [database qualification procedure](docs/QUALIFICATION.md#native-freebsd-instructions). No SSH, privileged installation or remote runtime test has been performed.

Desktop/mobile browser inspection could not run because no connected browser was available. HTTP behavior and escaped rendered HTML were tested. Real-corpus relevance, physical purge, power-loss behavior, public deployment and production importer correctness remain outside M1b.
