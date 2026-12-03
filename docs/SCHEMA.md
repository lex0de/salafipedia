# Implemented storage and native acceptance

Updated: 2026-12-01. Scope: M1b shared catalogue, M2 Quran and M3a hadith ingestion/publication/readers. This documents the implemented subset of [PLAN.md](PLAN.md), not a replacement final schema. [001_catalog.sql](../internal/store/migrations/001_catalog.sql) and [002_quran.sql](../internal/store/migrations/002_quran.sql) remain unchanged; [003_hadith.sql](../internal/store/migrations/003_hadith.sql) adds the hadith domain and extends shared permission views. All original text and derived search representations remain separate. Production Quran artifacts await human review; no real hadith edition is admitted.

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

Run `./scripts/qualify-native.sh` first on the actual FreeBSD kernel using an unprivileged account, local storage and Go 1.27.4. Each architecture needs its own recorded run. The script and the full Go suite cover SQLite, backup, restore, withdrawal and synthetic corpus operations. The following manual M1b reader and route checks can supplement the script. [Current native procedure](FREEBSD-QUALIFICATION.md)

```sh
uname -srm
go version
go env GOOS GOARCH CGO_ENABLED
env GOTOOLCHAIN=local go mod download
env GOTOOLCHAIN=local go mod verify
env GOTOOLCHAIN=local CGO_ENABLED=0 go test -count=1 -timeout 15m ./...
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

Record successful process exit, closed listener, original Arabic rendering, English phrase search, synthetic labels, denied paths, copyable version citations, desktop/mobile keyboard behavior and offline operation. The current native script runs the 35-minute-bounded race suite on FreeBSD/amd64 when a configured C compiler is available. It reports the race skip on FreeBSD/arm64 and when the required compiler is unavailable.

## M3a implemented schema

Migration 003 extends the same database and numbered migration history. It does not modify 001 or 002. Quran parser/report version `quran-v3` is retained; the local hadith adapter has its own `hadith-jsonl-v1` version. Shared `import_runs`, `import_reviews`, `release_admissions`, provenance, editions, immutable document versions/passages, citations and FTS tables are reused. `front_matter` holds the canonical hadith export header for a hadith run; it is never published as raw private JSON.

| Table                    | Implemented responsibility                                                                                                                 |
| ------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------ |
| `hadith_collections`     | Stable work identity, Arabic/title/compiler navigation metadata and evidence. Six initial catalogue entries imply no imported coverage.    |
| `hadith_editions`        | Independent edition-to-collection identity and explicit conventions. Composite ownership key.                                              |
| `staged_hadith`          | Private run/source IDs, supplied position, canonical original record container and SHA-256. Unique keyed/order constraints.                |
| `hadith_release_details` | Immutable canonical header/hash, complete notice, reviewed partial/complete inventory scope and evidence.                                  |
| `hadith_sections`        | Release-scoped books/chapters, source numbers, independent Arabic/English titles, parent and source position.                              |
| `hadith_entries`         | Version/release/collection/edition ownership, original record identity, book/chapter, source order, original container/hash.               |
| `hadith_numbers`         | Textual numbering scheme/value plus separate normalized lookup. No float or integer-only report identifiers.                               |
| `hadith_components`      | Passage roles and separate storage/index/display/export decisions intersected with owning source/edition rights.                           |
| `grade_assertions`       | Actual scholar/work/reference/revision/qualification/verification for an unchanged original grade passage. Multiple assertions per report. |
| `hadith_relationships`   | Exact version-to-version translation, parallel, related or unresolved relationships, explicit evidence and verification.                   |

The proposed generic relationship subsystem did not exist in M2. A small version-bound hadith relationship table implements the required scope without creating empty dossier/future corpus tables. Its compound key permits one-to-many links. Insert guards require matching collection ownership and different language editions for translations. A target must exist; unresolved relationships do not create inferred bilingual displays. Independent grading datasets are not silently folded into another source's grants.

Ownership uses composite foreign keys and insert guards through edition/release/section/document identities. Original record containers, numbers, headers, section metadata, grades and relationship assertions have immutability guards. Component permission decisions can be reduced independently without rewriting original text or attribution. Historical versions remain subject to current source/edition/component decisions. Adding a new release preserves prior versions and exact citations.

`permitted_versions` retains source/edition storage/display gates, reviewed release admission, synthetic isolation and Quran current-version enforcement; it adds hadith-specific ownership/parser admission. `permitted_passages` filters component storage/display and exposes derived index/export booleans. All generic and dedicated readers, snippets, grade summaries, attribution filters and FTS rebuilds use these gates. Original private record JSON is not a reader DTO. FTS contains only eligible passages. Current read checks suppress revoked content even before the next stopped-service index rebuild.

Book/chapter browse queries select an exact active release and bounded source positions. Their separate fixed parameterized forms use `hadith_book_order`, `hadith_chapter_order` or the release/position unique index. An initial optional-filter form scanned the entry table; `EXPLAIN QUERY PLAN` demonstrated the improvement after splitting it. Shared editorial-review and import-release indexes support the admission predicates. No ORM, migration framework or service was added.

Registry migration now preserves an already admitted production source only when its complete typed source specification equals the previous retained snapshot and it still has an existing reviewed published admission. Changed/removed sources are disabled. Pending runs can be revalidated against an unchanged applicable source under a new registry hash; their original registry provenance and exact report bytes stay unchanged. `import revalidate --run ID` performs full checks without recording a review. See [QURAN-VALIDATION.md](QURAN-VALIDATION.md) for the copied M2 review compatibility procedure.

Automated tests cover fresh schema, existing M1b, reconstructed M2 empty/development schemas, modified/gapped/newer histories, rollback and repeated migration. A copy of the owner's retained actual M2 staged database was migrated and both parser-v3 Quran runs revalidated without changing the original directory. Native FreeBSD hadith commands are in [HADITH.md](HADITH.md#native-freebsd-acceptance); compile-only results do not close that runtime gate.

The optional actual grading-work edition is retained inside the artifact-bound original record container as `grading_edition` and read only for a permitted grade component. It is exposed in the reader and grading citation without inventing a catalogue edition identity or a missing print reference. This does not change existing Quran report formats or the shared citation schema. Repeated number values across distinct source record IDs can remain ambiguous; only duplicate record identities and duplicate number pairs within one report are rejected. The resolver returns choices instead of discarding legitimate reports.

## Migration 004: duas and adhkar

`dua_editions` binds an independent language edition to its collection, `dua_chapters` binds each original chapter to one release, and `dua_entries` binds a version, edition and chapter with composite ownership checks, source order, upstream ID, immutable original record and SHA-256. A chapter-order index serves bounded reads. Original numbers are preserved as textual pairs in each immutable record; its primary supplied number or stable upstream ID becomes the shared citation locator.

`dua_components` links each shared passage to its immutable role, typed evidence, optional topic and classification origin. Source/edition rights intersect with each component grant. Repetition shape, counts, context, reference state, notes, virtues and grade credits are validated in Go and preserved in the artifact-bound JSON. Original words remain in shared passages. A separately indexed topic supports daily lookup. `dua_mappings` connects exact versions within a collection, requires evidence, and checks target Arabic and source translation/transliteration roles. `dua_reference_reviews` stores append-only, attributed resolutions for specific reference passages. Readers select the latest reviewed relationship and check the target's current visibility.

Migration 004 extends the existing permitted-version and passage views for the dedicated parser and admission records. Staging, approval, release activation, artifacts, citations and FTS remain shared. Production and development import runs retain separate authority. Earlier migration bytes remain frozen.

## Migration 005 and scholarly records

`scholars` extends existing `agents` and `agent_aliases` with reviewable identity metadata. Attributed facts can coexist in one profile. `scholar_relationships` stores sourced teacher and student links. A named identity approval changes no edition grant.

`book_titles` and `book_work_links` extend existing works and contributors. A release owns separate volume and hierarchical section rows. `book_entries` maps an immutable document version to the exact release, upstream ID, original record hash, location basis and source order. For OpenITI it also records first and last artifact lines. One body and its original notes and references use shared `passages` and are gated by `book_components`. `passage_relationships` stores evidence separately from each cited reference and pins permitted local targets to an exact `document_versions.id`. An absent or revoked target does not change its original textual reference.

The shared permission views require a reviewed book admission and check the primary component before publication. Index eligibility includes the independent component decision. Root lookups use release/volume, release/section and release/page indexes. Reader references and adjacent versions use indexed lookups with fresh visibility checks. Existing migrations, source flag behavior and immutable Quran/hadith/dua snapshots retain their checksums.

## Migration 006 and contemporary writing

The first five SQL migration files are byte-for-byte unchanged. Migration 006 adds the following tables to the existing catalogue.

| Table                   | Purpose |
| ----------------------- | ------- |
| `institutions`        | Shared agent roles and attributed factual identity metadata |
| `writing_topics`      | Bilingual editorial taxonomy |
| `writing_entries`     | Exact version, edition, release, source order, stable source key, resource type, parsed date and reference keys, original record and digest |
| `writing_credits`     | Per-version, ordered author, institution, signatory, speaker, translator, editor, compiler, publisher and website operator roles |
| `writing_subjects`    | Attributed source category or reviewed editorial topic |
| `writing_components`  | Permission gates for original question, answer, title, text, reference, note and editorial roles |
| `writing_relationships` | Evidence-backed exact-version links, including grade ordinals and separately resolved external/unresolved references |
| `external_resources`  | Curated factual metadata and public destination URLs without document versions, bodies, passage rows or FTS projections |

Source, work, edition, release, artifact, publication approval, original text hashes, citation and search projections remain shared. The version and release ownership trigger rejects a row whose writing type or edition differs from its owning catalogue record. Immutable entry rows retain original date labels and transcript metadata within the canonical record. Component roles are immutable separately from their permission decisions. Author and institutional credits remain scoped to the version. External leads are only visible while their source still permits the identified link metadata.

The permission views include a writing only for a matching `writing-jsonl-v1` publication with affirmative source, edition and primary passage storage/display decisions. Non-primary writing components apply those same rights plus their own narrower grant for display, indexing or export. An exact historical relationship requires current permission on the target. A grading reference also checks the exact, still-permitted verified assessment. Routine readers and references use the existing FTS and the same provenance model as earlier corpora.

For the M4b native FreeBSD acceptance check, run the existing [Go/SQLite qualification](QUALIFICATION.md#native-freebsd-instructions) and the native application test on a suitable FreeBSD host. Use the same pinned Go release and an unprivileged account.

```sh
go version
CGO_ENABLED=0 go test -count=1 -timeout 15m ./...
CGO_ENABLED=0 go build -trimpath -o bin/salafipedia ./cmd/salafipedia
demo=$(mktemp -d)
./bin/salafipedia migrate --data-dir "$demo"
./bin/salafipedia dev writing-fixtures --data-dir "$demo" --confirm-synthetic
./bin/salafipedia verify --data-dir "$demo"
./bin/salafipedia serve --data-dir "$demo" --listen 127.0.0.1:8080 &
server=$!
fetch -qo /dev/null http://127.0.0.1:8080/healthz
fetch -qo /dev/null http://127.0.0.1:8080/fatawa
fetch -qo /dev/null http://127.0.0.1:8080/articles
fetch -qo /dev/null 'http://127.0.0.1:8080/search?q=tray&corpus=fatwa&field=answer'
kill -TERM "$server"
wait "$server"
./bin/salafipedia verify --data-dir "$demo"
```

Wait for the listening message before running the HTTP checks. Cross-built FreeBSD executables do not satisfy this runtime acceptance gate.

## M4c registry revision 7

Migrations 001–006 retain their exact bytes. The existing versioned registry update installs twelve IslamQA.info link rows in `external_resources` and one additional editorial topic. No new database schema is needed. The provider identifier and language are checked against the literal official answer URL. The approved curated input contains only ids, languages, independent descriptions, editorial topic ids and explicitly verified provider language links. The links have no `document_versions`, `passages`, FTS projections or local body citations.

Guided review uses `import_runs`, `import_reviews`, exact stage rows and `release_admissions`. Approval checks the exact displayed bytes and digest in the same transaction that creates the append-only review. Verified reuse retains both run identities and the original evidence in the destination review's structured attestation field. The new attestation distinguishes the original reviewer from the operator who authorizes using that review in this destination. Source and edition policy still gate current release visibility.

For the M4c native FreeBSD smoke check, build with pinned Go and use a newly chosen private directory. Keep production data separate.

```sh
CGO_ENABLED=0 go test -count=1 -timeout 15m ./...
CGO_ENABLED=0 go build -trimpath -o bin/salafipedia ./cmd/salafipedia
demo=$(mktemp -d)
./bin/salafipedia migrate --data-dir "$demo"
./bin/salafipedia library status --data-dir "$demo"
./bin/salafipedia verify --data-dir "$demo"
./bin/salafipedia serve --data-dir "$demo" &
server=$!
```

Wait for the listening message, then run:

```sh
fetch -qo /dev/null http://127.0.0.1:8080/readyz
fetch -qo /dev/null http://127.0.0.1:8080/fatawa/islamqa/en/49030
kill -TERM "$server"
wait "$server"
```

## M5a Evidence Finder and review categories

Schema 006 and registry revision 7 are unchanged. The ranked evidence query reads the original and normalized FTS indexes through active `readable_versions` and `permitted_passages`. Candidates group by version and sort deterministically. Cursor binding includes search inputs, library generation and provider freshness. Topic navigation reads existing book, writing and dua assignments with their source or editorial origin. Facets count the permission-filtered page.

Digital-fidelity approvals use the existing immutable `import_reviews.attestation` column. New attestations state the category and technical basis in their text. Prior reviews, report digests, citations and admissions retain their original values.

## M5b dossier revisions and publication

Migration 007 adds one dossier identity table and six typed structures for immutable revisions, section order, topics, evidence and append-only review/publication events. The canonical authoring JSON holds controlled editorial fields. Relational bindings identify the exact passage ID, ordinal via the version and citation, and the edition's active release at bind time. An external binding holds catalogue ID, canonical URL and the exact factual metadata fingerprint. A curator can remove an external catalogue row during a rights update without losing historical evidence bindings. The dossier digest binds both authoring and the ordered resolved references.

Review and publication events have a composite foreign key binding revision and digest. The public views allow only published revisions and suppress all prior publications after withdrawal. Save, revise and attach create sealed revisions. Publication records a named qualified review binding and explicit operator authorization, then updates the editorial FTS5 index in the same transaction. This index contains only current published editorial text. Typed lookup uses current permission views and secondary hadith source grants for cited evidence. Quotation bodies stay in source passages.

Migration 001–006 files, registry revision 7, digital-fidelity review and corpus release identities are unchanged. Backup, migration, verification and existing maintenance locks remain shared infrastructure.

## M6a operational administration

Migration 008 adds `operation_state`, an explicit binding to an authorized data directory, independent ledger identity and minimum sequence/digest. `withdrawal_entries` retains the applied append-only restriction suffix. Persistent guards prevent registry synchronization or publication from reactivating a withdrawn source or release. The shared-artifact view identifies retention conflicts across scope boundaries. Source bodies, report bytes and existing releases retain their identities.

`release_activations` appends an operator's exact release rollback without changing prior review history. `restore_provider_rechecks` suspends readability of restored current-version editions while preserving the original verification record. Ordinary version checks clear this marker and rebuild eligibility in one transaction. Ledger inventory and the trusted current checkpoint live outside replaceable SQLite snapshots. Migrations 001–007 stay immutable. [Operational recovery](RECOVERY.md)


## M6b availability accounting

Schema 008 remains current. The shared service lock excludes normal writes to a library while it is being read. The bounded in-memory summaries hold only edition and source metadata and counts. Durable catalogue generation, provider version and expiry state, the restore hold and registry identity govern recalculation. Historical body, rights and FTS checks still execute for the relevant result. [Method and measurements](PERFORMANCE.md)
