# Implemented storage and native acceptance

Date: 2026-11-30. Scope: M1b shared catalogue plus M2 Quran ingestion/publication and readers. This documents the implemented subset of [PLAN.md](PLAN.md), not a replacement final schema. [001_catalog.sql](../internal/store/migrations/001_catalog.sql) is unchanged; [002_quran.sql](../internal/store/migrations/002_quran.sql) adds the Quran domain and scoped admission. All original source text and derived search representations are separate. Actual production artifacts remain awaiting human review.

## Package boundaries

`cmd/salafipedia` installs signal handling and delegates to `internal/app`. `app` parses standard-library flags, resolves configuration and composes the store and website. `config` has no database side effects. `catalog` validates the embedded/local registry and defines deliberate public metadata and document views. `rights` defines independent fail-closed capability decisions. `store` owns locks, SQLite, SQL, migrations, fixture publication and permission-filtered reads. `search` owns conservative normalization, safe literal query compilation and query concurrency/deadlines. `citation` formats metadata-only references. `web` owns `net/http`, escaped templates and embedded local assets.

Production packages never import `internal/qualification`. Its independent M1a tests remain regression evidence. The default registry is embedded by `sources`. `internal/quran` owns explicit Hafs keys, attributed metadata and reference recognition; `internal/ingest` owns bounded acquisition and validation evidence, with provider parsers under `internal/ingest/quran`. Persistence and transactional publication remain in `store`; ingestion does not depend on HTTP. `internal/ingest/ingesttest` constructs invented test structures and is imported only by tests. No future corpus packages were created.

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

The M1b fixture publisher uses one original passage per version. M2 readers load all ordered passages; Quran verse fields use ordinal zero and note fields follow in original order. Fixtures supply artificial locators, never invented religious references or pages. Original hashes cover exact stored UTF-8 bytes without newline/Unicode normalization. Full acquired artifact hashes cover original file bytes, independently of decoded XML/CSV field hashes. The CSV parser preserves embedded CRLF deliberately; the standard library CSV reader would normalize it.

## Quran migration 002

| Table                       | Responsibility and constraints                                                |
| --------------------------- | ----------------------------------------------------------------------------- |
| `quran_numbering`           | Hafs keyspace identity, primary metadata URL and exact metadata SHA-256.      |
| `quran_surahs`              | Explicit scheme/surah key, expected verse count and attributed names/type.    |
| `quran_edition_conventions` | Independent edition role, numbering scheme, conventions and current checks.   |
| `import_runs`               | Exact source/specification/registry/artifact/parser, state, report and hash.  |
| `staged_quran`              | Private run/surah/ayah originals, source opening, notes, upstream ID, digest. |
| `import_reviews`            | Append-only named exact-report review, UTC time and publication authority.    |
| `release_admissions`        | Immutable release/run/review binding with production/synthetic separation.    |
| `source_checks`             | Explicit last-known provider version, verification time and expiry.           |
| `quran_verses`              | Immutable version/release/scheme/surah/ayah and original provider ID.         |
| `quran_edition_links`       | Explicit translation/transliteration relationship to Arabic edition IDs.      |
| `passage_roles`             | Original verse field versus ordered explanatory note.                         |
| `quran_headers`             | Unnumbered original opening per release/surah and exact text SHA-256.         |
| `quran_release_details`     | Immutable per-release notice, source front matter and conventions.            |

Quran keys have uniqueness and per-surah upper-bound checks, composite numbering foreign keys and document/release ownership guards. An import validates all 114 surahs and 6,236 explicit keys independently before publication. Translation and transliteration never inherit another edition's source numbering through array position. Headings are separate original fields, not additional numbered ayat. Their update/delete guards and staged-release insert gate preserve source text. Source-specific record IDs survive promotion. Source/front-matter strings and their hashes remain available in private runs and release details.

Edition IDs identify compatible logical editions; releases and source revisions identify exact provider versions/artifacts. Document IDs combine edition ID and explicit key. Version IDs add the immutable run identity; citation IDs identify that exact version. `quran_edition_links` records independently validated alignment relationships without merging text. Complete multi-edition pack acceptance still needs all three required editions and approvals.

Update/delete triggers protect document versions, original passages and Quran headings. Review/admission records are append-only. There is no command for editing these bodies. Rights/release status can suppress content without altering originals. Physical purge and withdrawal ledgers remain deferred. M2 permits rights-qualified historical Quran release resolution without silently upgrading it. Synthetic review labels certify engineering data only.

## Publication and rights

Fixture publication validates a fixed embedded dataset, requires an empty content database, then creates provenance, sources, independent source/edition grants, authors, works, editions, releases, documents, versions, original hashes, reviews, citations and allowed indexes in one transaction. It publishes releases, activates their pointers and records the development generation atomically. Any failure rolls back the entire transaction, including FTS writes and the development marker. The CLI requires both `--confirm-synthetic` and an explicit `--data-dir`. Reseeding an existing collection is rejected.

Migration 002 replaces the synthetic-only view with `permitted_versions`. Its shared gates require an enabled approved source, a published release, no rejected version review and affirmative source/edition storage and display. Existing M1b samples additionally require the development marker, `kind=synthetic` and synthetic review. Quran text instead requires a matching published run, exact report review, explicit publication authority, matching edition/source/release ownership and matching synthetic class. Production sources cannot enter development databases. QuranEnc additionally requires a current matching unexpired source check. `readable_versions` restricts this boundary to the active release for browsing/search; explicit historical readers use `permitted_versions` without replacing revisions. Search checks both index grants; copy/application print checks both export grants. Denied and missing reader identities return 404. There are no web administration/acquisition APIs.

A manifest cannot directly enable an edition. M2 only qualifies the exact Quran adapters for acquisition; publication requires the exact review/promotion workflow. IslamQA.info remains link-only with six body denials. Private evidence stays in the database/registry; public DTOs exclude acquisition paths, evidence URLs, correspondence and credentials. Provider notices, edition conventions and current check times are public reading metadata.

The source catalogue intersects validated registry metadata with actual local readable counts/admission and separately labelled synthetic sources. CLI metadata commands do likewise when a database exists, otherwise they report registry candidates. They make no network request. Metadata verification does not establish scholarly accuracy; `sources check --online` is the separate explicit provider-version operation.

## Connections, migrations and maintenance

The reader has at most four pooled connections; the exclusive CLI writer has one. The DSN sets foreign keys, 1000 ms busy timeout, `synchronous=FULL` and `trusted_schema=OFF` for every physical connection. Reader connections additionally use `query_only=ON`. They open an existing database with `mode=rw` to permit SQLite recovery; read-only SQL policy is enforced per connection. WAL is required. Production builds use `CGO_ENABLED=0`.

Data directories must be real private directories, with database/sidecars private regular files. Rooted filesystem operations and no-follow lock creation protect the local boundary. Advisory `flock` locks are shared by readers for their whole lifetime and exclusive for maintenance. Lock waits honor `--timeout`. Do not bypass this protocol with other SQLite clients. Local filesystems are required; NFS/SMB are not qualified. No system installation or privileged operation is involved.

Numbered embedded migrations and registry synchronization execute in one transaction. Histories must be contiguous, ordered and checksummed; unrecognized, gapped, changed, newer and empty histories in nonempty databases fail closed. Fresh databases receive 001 then 002. Existing M1b databases receive only 002 after backup, preserving 001 exactly. `serve` never migrates and checks the registry digest. Repeating an unchanged invocation is a no-op. Changed registries conservatively disable production admission and rebuild eligible projections transactionally; renewed review is required before publication.

Backup files are private `backups/pre-migrate-<UTC timestamp>.sqlite` with JSON format/application/applied-schema/database-hash metadata. Before copying, WAL is truncated and all DB connections closed. The database copy is synced, re-read and hash checked. M2 copies referenced permitted immutable artifacts into an adjoining `.sqlite.artifacts` directory and records their hashes/sizes. Permission/review records and exact registry snapshots live inside the database. Restore tests reopen a new private destination and verify original Quran hashes, artifacts, indexes and registry. [INGESTION.md](INGESTION.md) documents restoration. This is not an online backup, physical purge or power-loss certification.

`verify` checks migration history, current external registry identity, SQLite integrity, foreign keys, original hashes, projection/normalizer agreement, registry snapshot hashes and FTS external-content integrity. M2 additionally reconstructs each published Quran release's keyed record digest and cardinalities from original fields, verifies headings/report hashes and retained artifact bytes. It acquires the exclusive lock because FTS integrity commands use write syntax. Startup performs read integrity checks; CLI verification performs additional FTS integrity commands. Readiness checks DB reachability/schema; liveness remains independent.

## Search and citation behavior

Tokenizer: `unicode61 remove_diacritics 0 categories 'L* N* Co Mn Mc Me'`. The production normalizer is `conservative-v1`, based on the separately qualified behavior. It removes only the documented Arabic mark ranges/tatweel, Latin combining marks after Latin bases, folds typographic apostrophes and Arabic/Persian digits, lowercases and recomposes NFC. Hamzah, maddah, waslah, ayn and distinct Arabic letters remain distinct. Malformed bytes are repaired only within the pure derived-form function; original acquisition and query inputs reject invalid UTF-8. The fuzz regression records why that defensive repair is necessary.

Normalized search quotes each literal whitespace-delimited term and joins with application-owned AND operators. Exact mode quotes one entire phrase and postfilters with a case/space/punctuation-sensitive original substring check. Quotes and FTS operators supplied by a reader never become syntax. Limits: 256 runes, sixteen normalized terms, four simultaneous searches, configured timeout and twenty results per page. Ordering is document ID. Cursors bind query/mode and catalogue generation, rejecting stale or cross-query cursors. This deliberately avoids inventing a ranking model before real-corpus experiments.

Fixture aliases demonstrate spelling variants and ambiguity, not a scholar-identity resolver. Excerpts are original prefixes without generated highlighting. M2 recognizes exact verified Quran references first, applies corpus/edition filters and labels note matches separately. Cursors also bind those filters. Citations use actual metadata and the configured canonical origin. No Host or forwarded header contributes an absolute URL. Quran text-copy/print requires export permission and includes all notes/notices; other citations remain metadata only. Unknown fields stay unknown. Historical routes apply current rights and provider conditions.

## Deviations and deferred plan elements

M2 retains the approved architecture and content policy with these explicit scope choices:

- A small ordered migration loader replaces the M1b one-version runner; no framework was added.
- Registry snapshots are retained inside SQLite so M1b backups include exact private source provenance without a second configuration store.
- CLI metadata verification is offline; explicit fixed-provider version checks are separate.
- Quran admission is scoped to individually qualified sources and exact reports. Later corpus models, revocation/purge commands, withdrawal ledgers, topics and dossiers remain deferred.
- Deterministic ID ordering replaces the proposed future multi-tier relevance ranking. Generation-bound pagination is retained; match-prefix snippets are original text without highlighting.
- Historical Quran releases resolve only when current rights and provider conditions still allow them. QuranEnc's latest-version condition can block older citations.
- Independent partial Quran availability is labelled accurately; complete three-edition pack acceptance is not claimed. A separate pack-activation object is deferred while required transliteration/review is unavailable.
- A 24-hour QuranEnc version-check window conservatively enforces updates without startup traffic, limiting extended offline English reading. This application policy needs owner review; the provider does not specify that interval.
- No `.env` loader, font download, external CSS library, authentication, deployment services or optional empty packages were added.
- Native FreeBSD execution and browser visual/accessibility acceptance remain open separately from successful Linux HTTP tests and four cross-builds.

## Native FreeBSD acceptance

Run these commands on an actual FreeBSD host, using an unprivileged account, a private local disk and Go 1.27.4 already made available by the owner. No remote access or installation is implied. Use the exact reviewed M2 files, then run the database procedure in [QUALIFICATION.md](QUALIFICATION.md#native-freebsd-instructions) and the application checks below. Native FreeBSD/amd64 and FreeBSD/arm64 need separate execution records. The full Go suite includes M2 synthetic Quran import/promotion/read/search/rollback tests.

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
/tmp/salafipedia sources list --data-dir "$freebsd_data" --json
/tmp/salafipedia sources verify --data-dir "$freebsd_data" --source islamqa-info-links --json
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
curl -fsS http://127.0.0.1:18080/quran
curl -fsS http://127.0.0.1:18080/quran/2/255
curl -sS -o /dev/null -w '%{http_code}\n' --get --data-urlencode 'q=٢:٢٥٥' http://127.0.0.1:18080/search
# Expect a 303 reference redirect; no Quran body is admitted in this development DB.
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
