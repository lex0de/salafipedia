# Implemented M1b storage and native acceptance

Date: 2026-11-30. Scope: production infrastructure with explicitly synthetic content only. This documents the implemented subset of [PLAN.md](PLAN.md), not a replacement final schema. The initial migration is [001_catalog.sql](../internal/store/migrations/001_catalog.sql). All original source text and derived search representations are separate.

## Package boundaries

`cmd/salafipedia` installs signal handling and delegates to `internal/app`. `app` parses standard-library flags, resolves configuration and composes the store and website. `config` has no database side effects. `catalog` validates the embedded/local registry and defines deliberate public metadata and document views. `rights` defines independent fail-closed capability decisions. `store` owns locks, SQLite, SQL, migrations, fixture publication and permission-filtered reads. `search` owns conservative normalization, safe literal query compilation and query concurrency/deadlines. `citation` formats metadata-only references. `web` owns `net/http`, escaped templates and embedded local assets.

Production packages never import `internal/qualification`. Its independent M1a tests remain regression evidence. The default registry is embedded by the small `sources` package so the executable remains usable outside the checkout. Development JSON is embedded under `internal/store/testdata`; no general corpus importer or future empty packages were created.

## Implemented tables

| Table                  | Responsibility and constraints                                                          |
| ---------------------- | --------------------------------------------------------------------------------------- |
| `schema_migrations`    | Number, exact SQL SHA-256, UTC application time and application version.                |
| `library_state`        | Single row: explicit development marker, catalogue generation and registry hash.        |
| `registry_snapshots`   | Exact private registry bytes keyed by SHA-256; included in closed database backups.     |
| `sources`              | Stable source ID, status, enabled/synthetic flags and public metadata whitelist.        |
| `rights_grants`        | Separate source and edition decisions for all six body capabilities and evidence.       |
| `agents`               | Stable people/contributor identities; fixture names explicitly invented.                |
| `agent_aliases`        | Many-to-many names; an alias is not unique across identities.                           |
| `works`                | Stable work title/type identity.                                                        |
| `work_contributors`    | Named author/editor roles, separate from provider.                                      |
| `editions`             | Work, source, language, edition statement and active release pointer.                   |
| `edition_contributors` | Translator/editor roles separate from work authorship.                                  |
| `source_revisions`     | Source, upstream version, manifest hash and actual retrieval/publication time.          |
| `artifacts`            | Revision, SHA-256, byte count, format, private locator and parser version.              |
| `edition_releases`     | Edition/source/revision identity, staged/published/withdrawn state and UTC publication. |
| `documents`            | Stable public ID; unique edition-specific upstream key.                                 |
| `document_versions`    | Immutable identity, release, artifact, title, actual source URL and record locator.     |
| `passages`             | Original UTF-8, SHA-256, language, version/source key and ordinal.                      |
| `editorial_reviews`    | Append-only decisions against exact versions, reviewer, UTC time and note.              |
| `citations`            | Stable resolver identity, immutable version and genuine record locator.                 |
| `search_projections`   | Passage key, normalized text, curated fixture aliases and normalizer version.           |

FTS5 also owns its internal shadow tables. `original_fts` indexes original candidates through the `indexed_originals` view, which contains only passages with projections. `normalized_fts` uses `search_projections` as external content. Neither FTS table determines publication permission. Index writes are explicit and transactional; no untrusted SQL or FTS triggers are executed. SQLite `STRICT` tables and checks reject invalid states and permission vocabulary. Composite foreign keys prevent document/release/edition/artifact revision mismatches.

The current fixture publisher uses one original passage per version. The schema permits ordered passages; general multi-passage reader/citation formatting is deferred to a corpus milestone. The current reader selects ordinal zero. Fixtures supply stable artificial record locators, not invented religious references or print page numbers. Hashes use SHA-256 over the exact UTF-8 bytes of each stored original string, without newline or Unicode normalization. Artifact hashes cover the exact embedded JSON bytes.

Update/delete triggers protect document versions and original passages. Review records are append-only. There is no HTTP or CLI command for editing those bodies. Rights/release status can suppress content without altering original text. Physical purge, corpus import jobs, withdrawal ledgers and superseded-release browsing are deferred. The synthetic review label certifies engineering data only; it never represents a human scholarly review.

## Publication and rights

Fixture publication validates a fixed embedded dataset, requires an empty content database, then creates provenance, sources, independent source/edition grants, authors, works, editions, releases, documents, versions, original hashes, reviews, citations and allowed indexes in one transaction. It publishes releases, activates their pointers and records the development generation atomically. Any failure rolls back the entire transaction, including FTS writes and the development marker. The CLI requires both `--confirm-synthetic` and an explicit `--data-dir`. Reseeding an existing collection is rejected.

`readable_versions` requires an enabled approved **synthetic** source, the development database marker, a currently active published release, synthetic review without a rejected review and affirmative storage/display grants at both source and edition level. Search also requires both indexing grants. Unknown decisions are never coerced to allow. All implemented reader, browse, snippet and citation routes use this boundary. Denied and missing records share a 404 response. There are no body export, print endpoint, administration or external content acquisition APIs.

The synthetic-only gate is deliberate M1b containment, not the final admission engine. It must be reviewed when a later milestone implements exact real-edition qualification. A source cannot be admitted merely by flipping a manifest field; M1b rejects enabled production entries. IslamQA.info must remain link-only with six body denials. Private evidence is retained only in the database/registry; public DTOs exclude acquisition paths, evidence URLs, blockers, correspondence and credentials.

The web source catalogue reports the validated startup registry plus explicit synthetic source metadata. It distinguishes desired coverage from locally admitted coverage. `sources list` and `sources verify` operate on the production registry without a database or network access. Metadata verification does not establish text integrity, upstream availability, complete coverage, rights or scholarly accuracy.

## Connections, migrations and maintenance

The reader has at most four pooled connections; the exclusive CLI writer has one. The DSN sets foreign keys, 1000 ms busy timeout, `synchronous=FULL` and `trusted_schema=OFF` for every physical connection. Reader connections additionally use `query_only=ON`. They open an existing database with `mode=rw` to permit SQLite recovery; read-only SQL policy is enforced per connection. WAL is required. Production builds use `CGO_ENABLED=0`.

Data directories must be real private directories, with database/sidecars private regular files. Rooted filesystem operations and no-follow lock creation protect the local boundary. Advisory `flock` locks are shared by readers for their whole lifetime and exclusive for maintenance. Lock waits honor `--timeout`. Do not bypass this protocol with other SQLite clients. Local filesystems are required; NFS/SMB are not qualified. No system installation or privileged operation is involved.

Migration 001 and registry synchronization execute transactionally. The history must be exactly the known version/checksum; unrecognized, changed, newer and empty histories in nonempty databases fail closed. `serve` never runs migrations and checks the registry digest. Existing schema/registry changes need a stopped service and a closed-file, hash-verified backup first. Current code has one migration: repeated unchanged invocation is a no-op. Before adding migration 002, extend the ordered migration loader/history compatibility checks and keep the existing backup gate; do not edit applied migration 001.

Backup files are private `backups/pre-migrate-<UTC timestamp>.sqlite` with JSON format/schema/database-hash metadata. Before copying, WAL is successfully truncated and all DB connections closed. The copy is synced, re-read and hash checked. Permission/review records and exact registry snapshots live inside the database. There are no external corpus artifacts to copy in M1b. The fixture artifact is embedded in the application. Restore tests reopen a new private destination and verify originals, permissions, indexes and the original registry digest. This is not an online backup, physical purge or power-loss certification.

`verify` checks migration history, current external registry identity, SQLite integrity, foreign keys, original hashes, projection/normalizer agreement, registry snapshot hashes and FTS external-content integrity. It acquires the exclusive maintenance lock because FTS integrity commands use SQLite write syntax. The web readiness probe checks reachability and schema compatibility; liveness remains independent of DB availability. Startup performs read integrity checks; exclusive CLI verification performs the additional FTS integrity commands.

## Search and citation behavior

Tokenizer: `unicode61 remove_diacritics 0 categories 'L* N* Co Mn Mc Me'`. The production normalizer is `conservative-v1`, based on the separately qualified behavior. It removes only the documented Arabic mark ranges/tatweel, Latin combining marks after Latin bases, folds typographic apostrophes and Arabic/Persian digits, lowercases and recomposes NFC. Hamzah, maddah, waslah, ayn and distinct Arabic letters remain distinct. Malformed bytes are repaired only within the pure derived-form function; original acquisition and query inputs reject invalid UTF-8. The fuzz regression records why that defensive repair is necessary.

Normalized search quotes each literal whitespace-delimited term and joins with application-owned AND operators. Exact mode quotes one entire phrase and postfilters with a case/space/punctuation-sensitive original substring check. Quotes and FTS operators supplied by a reader never become syntax. Limits: 256 runes, sixteen normalized terms, four simultaneous searches, configured timeout and twenty results per page. Ordering is document ID. Cursors bind query/mode and catalogue generation, rejecting stale or cross-query cursors. This deliberately avoids inventing a ranking model before real-corpus experiments.

The fixture aliases demonstrate spelling variants and ambiguity, not a production scholar-identity resolver. All returned excerpts are contiguous original prefixes; there is no normalized display or generated highlighting. Citations use recorded author/work/edition/translator/source/locator/document/version fields and the configured canonical origin. No Host or forwarded header contributes an absolute URL. Copying emits metadata only; no passage export is enabled. Unknown fields stay unknown. The resolver and historical-version route apply the same current rights/release checks as the reader.

## Deviations and deferred plan elements

These are scope reductions within M1b, not changes to the approved architecture or content policy:

- One numbered production migration is implemented, rather than a general migration framework. Future migrations must extend the explicit ordered loader and preserve hashes/backups.
- Registry snapshots are retained inside SQLite so M1b backups include exact private source provenance without a second configuration store.
- CLI metadata verification is offline and returns blocked-admission exit 3 for current candidates. It does not claim a remote source/edition audit.
- Only synthetic releases can enter readers. Real admission, source revocation/purge commands, corpus-specific models, import runs/jobs, translation mappings, real contributor evidence, topics and dossiers remain deferred.
- Deterministic ID ordering replaces the proposed future multi-tier relevance ranking. Generation-bound pagination is retained; match-prefix snippets are original text without highlighting.
- Only current active versions resolve; preservation of immutable history does not imply unrestricted historical display.
- No `.env` loader, font download, external CSS library, authentication, deployment services or optional empty packages were added.
- Native FreeBSD execution and browser visual/accessibility acceptance remain open separately from successful Linux HTTP tests and four cross-builds.

## Native FreeBSD acceptance

Run these commands on an actual FreeBSD host, using an unprivileged account, a private local disk and Go 1.27.4 already made available by the owner. No remote access or installation is implied. Check out the exact reviewed M1b files, then run the database procedure in [QUALIFICATION.md](QUALIFICATION.md#native-freebsd-instructions) and the application checks below. Native FreeBSD/amd64 and FreeBSD/arm64 require separate execution records.

```sh
uname -srm
go version
go env GOOS GOARCH CGO_ENABLED
env GOTOOLCHAIN=local go mod download
env GOTOOLCHAIN=local go mod verify
env GOTOOLCHAIN=local CGO_ENABLED=0 go test -count=1 ./...
env GOTOOLCHAIN=local go vet ./...
env GOTOOLCHAIN=local CGO_ENABLED=0 go build -trimpath -o /tmp/salafipedia ./cmd/salafipedia
wc -c /tmp/salafipedia
sha256 /tmp/salafipedia
freebsd_data=$(mktemp -d /tmp/salafipedia-native.XXXXXX)
/tmp/salafipedia migrate --data-dir "$freebsd_data" --timeout 10s
/tmp/salafipedia verify --data-dir "$freebsd_data" --timeout 10s
/tmp/salafipedia sources list --json
/tmp/salafipedia sources verify --source islamqa-info-links --json
# The preceding command must return 3: metadata is valid, body admission blocked.
/tmp/salafipedia dev fixtures --data-dir "$freebsd_data" --confirm-synthetic --timeout 10s
/tmp/salafipedia verify --data-dir "$freebsd_data" --timeout 10s
/tmp/salafipedia serve --data-dir "$freebsd_data" \
	--listen 127.0.0.1:18080 --base-url http://127.0.0.1:18080 &
freebsd_pid=$!
```

With the server ready, use a browser at that address or, if curl is already available, run:

```sh
curl -fsS http://127.0.0.1:18080/healthz
curl -fsS http://127.0.0.1:18080/readyz
curl -fsS http://127.0.0.1:18080/sources
curl -fsS http://127.0.0.1:18080/documents/synthetic-arabic
curl -fsS --get --data-urlencode 'q=مكتبة' http://127.0.0.1:18080/search
curl -fsS --get --data-urlencode 'q=quiet reading room' \
	--data-urlencode 'mode=exact' http://127.0.0.1:18080/search
curl -sS -o /dev/null -w '%{http_code}\n' http://127.0.0.1:18080/documents/synthetic-denied
# Expect 404 for the denied reader and its citation resolver.
curl -sS -o /dev/null -w '%{http_code}\n' http://127.0.0.1:18080/citations/cite-synthetic-denied
kill -TERM "$freebsd_pid"
wait "$freebsd_pid"
/tmp/salafipedia verify --data-dir "$freebsd_data" --timeout 10s
```

Record successful process exit, closed listener, original Arabic rendering, English phrase search, synthetic labels, denied paths, copyable version citations, desktop/mobile keyboard behavior and offline operation. On an already provisioned FreeBSD/amd64 development host, run `CGO_ENABLED=1 go test -race -count=1 ./...`; FreeBSD/arm64 race support is not assumed. Record compiler/tool availability and any skipped check. A cross-build or ELF ABI label is not native acceptance.
