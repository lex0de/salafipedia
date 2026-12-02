# Acquisition, validation and publication

M2/M3a use one offline-first ingestion pipeline with provider-specific Quran parsers and a versioned, explicitly qualified local hadith export contract. It has no web write endpoints. Run maintenance as the unprivileged data-directory owner with the web service stopped. Do not bypass its exclusive maintenance lock with a separate SQLite writer.

## Admission boundaries

The embedded or explicitly supplied registry is the acquisition specification. Only individually qualified editions can use production adapters. Quran network adapters remain fixed provider exports; hadith ingestion currently accepts the documented local contract only. Fetch and storage permissions must both be affirmative before opening a local file or making an approved provider request. Full text remains private until an exact validation report is reviewed and publication explicitly authorized. A registry `approved` label, application architecture approval or successful structural check cannot replace this review.

The source specification, registry digest, upstream version, parser version, artifact SHA-256 and byte count are pinned per run. Production source objects are checked against the exact stored registry snapshot. Review records name the actual operator and retain the exact report hash, UTC time, attestation and publication authority. No reviewer, credentials or review date is supplied by the software. The CLI records an operator attestation; it cannot independently certify that person's scholarly competence.

Development databases have a persistent marker and reserved synthetic IDs. They refuse real Quran/hadith sources. Synthetic structure tests have separately marked reviews and cannot authorize production text. All unqualified candidates, including IslamQA full text, remain disabled. See [HADITH-VALIDATION.md](HADITH-VALIDATION.md) for hadith qualification and import syntax.

## Initialize and acquire

Build as described in [README.md](../README.md). These examples use a new production directory and the embedded registry. Add the same `--manifest PATH` to every command when using a reviewed external registry.

```sh
./bin/salafipedia migrate --data-dir ./data/library --timeout 30s
./bin/salafipedia import --source tanzil-uthmani-hafs --network \
	--data-dir ./data/library --timeout 2m --json
./bin/salafipedia import --source quranenc-hilali-khan --network \
	--data-dir ./data/library --timeout 2m --json
```

The only network artifact locations currently enabled are the exact Tanzil Uthmani XML selection and the version-pinned QuranEnc Hilali-Khan CSV in `sources/manifest.json`. Version metadata is checked before and after network acquisition. Proxies and redirects are disabled; each connection validates all resolved addresses as public and dials a validated address. HTTPS certificate validation remains enabled. A non-200 response fails without automatic retries. Respect a provider's Retry-After before another operator attempt. No arbitrary URL, archive extraction, source-supplied code or shell conversion is supported.

For previously acquired official files:

```sh
./bin/salafipedia import --source tanzil-uthmani-hafs \
	--file /private/path/tanzil-uthmani.xml --dry-run \
	--data-dir ./data/library --timeout 2m --json
./bin/salafipedia import --source tanzil-uthmani-hafs \
	--file /private/path/tanzil-uthmani.xml \
	--data-dir ./data/library --timeout 2m --json
```

Both paths require the registry's exact byte count and SHA-256. A failed/partial download is never accepted just because its filename or reported version matches. Local inputs must be regular non-symlink files; nonblocking opening rejects FIFOs. Outputs are created privately under rooted paths outside Git and the web root. Quran artifact limits cannot exceed 16 MiB; the two selected sources have 4 MiB limits. Hadith exports have separate pinned bounds up to a 256 MiB ceiling, with 1 MiB JSON lines and 256 KiB passages; a 19,562,386-byte synthetic export tests the larger streaming path. The Quran parser bounds individual records at 1 MiB, notices at 32 KiB, XML depth and CSV field counts. XML directives, external entities, unexpected structures and invalid UTF-8 are rejected. No upstream HTML is trusted.

## Files and run states

```text
DATA_DIR/
	library.sqlite
	maintenance.lock
	artifacts/sha256/HASH
	staging/RANDOM.partial
	backups/pre-migrate-TIMESTAMP.sqlite
	backups/pre-migrate-TIMESTAMP.sqlite.json
	backups/pre-migrate-TIMESTAMP.sqlite.artifacts/HASH
```

Temporary acquisition files are removed on normal failure/cancellation. Immutable hash-addressed artifacts are linked only after complete size/hash verification, synced and reverified. The application never overwrites a different artifact at that name. Filesystem ownership still gives the owner access; integrity checks detect subsequent modification. An abrupt process death may leave a private `.partial` file, which is never an import input or a reader path.

Staged records and reports live in SQLite. Each staging transaction either commits a complete private run/report, commits a `validation-failed` report with its private partial rows, or rolls back on cancellation/SQL failure. Neither failure mode publishes text. Valid normal runs become `awaiting-review`; valid dry runs remain `dry-run` and cannot be approved or promoted. Repeating a normal import with the same source/artifact/parser/specification returns its existing reviewable or published run, including across unrelated registry updates. The current applicable source must still match its new registry snapshot. A changed applicable specification or parser requires a new run and review.

```sh
./bin/salafipedia import list --data-dir ./data/library
./bin/salafipedia import show --run RUN_ID --data-dir ./data/library
./bin/salafipedia import report --run RUN_ID --data-dir ./data/library > /private/path/report.json
sha256sum /private/path/report.json
```

`import report` emits the exact stored bytes including the final newline. Its SHA-256 must equal `report_sha256`; formatting it with another program changes that hash. On FreeBSD use `sha256 /private/path/report.json`. Reports contain identities, digests, counts, warnings and keyed differences, not religious bodies or private correspondence. `import list` is bounded at 100 entries; exact IDs remain inspectable. Keep report exports private because they identify local administrative runs.

## Review and publication

Before attesting, inspect the exact complete source artifact, all notes, the report, source permissions, edition conventions, current version and difficult references in [QURAN-VALIDATION.md](QURAN-VALIDATION.md). Structural correctness is not certification of religious accuracy. The named reviewer must actually have performed the required review. Supply their real name yourself:

```sh
./bin/salafipedia import approve --run RUN_ID --report-sha256 EXACT_REPORT_HASH \
	--reviewer 'ACTUAL REVIEWER NAME' --attest-reviewed --authorize-publication \
	--data-dir ./data/library --timeout 2m
./bin/salafipedia sources check --source quranenc-hilali-khan --online \
	--data-dir ./data/library --timeout 2m
./bin/salafipedia import promote --run RUN_ID --data-dir ./data/library --timeout 2m
./bin/salafipedia verify --data-dir ./data/library --timeout 30s
```

Approval and promotion separately recheck artifact integrity, current registry/source specification, parser identity, full Hafs structural validation, report hash and the independent staging-record digest. Promotion also checks the named matching review, production/synthetic separation, source and edition ownership, language/numbering/role compatibility, indexing/display/storage grants and applicable current-version condition. It does not silently activate an incompatible edition or substitute another translation.

Publication creates provenance, independent edition/release identities, immutable document versions, original ordered passages/notes, unnumbered headings, citations and derived indexes in one transaction. The active release pointer changes in that same transaction. A failure rolls everything back, including FTS; repeating a successful promotion is a no-op. Readers remain stopped under the maintenance lock during writes. Independent complete editions can be published separately with accurate unavailable labels; no complete three-edition Quran pack is claimed until all required editions and approvals exist.

Text export and redistribution remain distinct from local display/indexing. Copy and application print tools require affirmative source and edition export grants. No bulk redistribution command exists. The software cannot prevent a person using their browser or operating system to copy displayed pixels/text; the applicable terms remain their responsibility.

## Operator-initiated updates

Normal startup, reading and searching make no outbound calls. Check explicitly while stopped:

```sh
./bin/salafipedia sources check --source tanzil-uthmani-hafs --online \
	--data-dir ./data/library --timeout 2m
./bin/salafipedia sources check --source quranenc-hilali-khan --online \
	--data-dir ./data/library --timeout 2m
```

QuranEnc's latest-edition condition is enforced using a recorded matching upstream version and a 24-hour freshness window. This is Salafipedia's conservative operational policy, not a provider-stated interval. Expiry or a detected new version blocks translation readers, notes, historical citations, copy/print and search results. Detecting a new version also rebuilds eligible projections atomically. An expired check does not trigger a network call. There is no offline bypass flag. Arabic has no expiring visibility condition; version checks are still available. The policy limits prolonged offline English availability and needs owner review if a different documented provider arrangement is obtained.

For a new provider edition, recheck rights and obtain its official version, hash and size. Update the external manifest's upstream/acquisition/Quran pins, dates and parser identity while keeping the logical edition ID when the edition remains compatible. Set validation back to awaiting validation until actually checked. No Go source modification is required for a new compatible version of either enabled provider format. Stop, migrate with that manifest, acquire/stage and inspect a new report. Migration disables a changed or removed production source until renewed admission; unchanged source admissions survive unrelated registry changes. Archived versions are never silently recited as the new version.

The report compares explicit verse keys against the previous active release and lists additions/removals, changed original verses, changed original note blocks, changed openings and metadata changes. Incomplete updates fail full-edition validation. Every updated release requires fresh exact-report approval and promotion. Existing source artifacts and cited versions are retained, subject to current rights; QuranEnc's current-version condition can make an old cited version unavailable instead of substituting a different version.

```sh
./bin/salafipedia index rebuild --data-dir ./data/library --timeout 2m
./bin/salafipedia verify --data-dir ./data/library --timeout 30s
```

Rebuilding derives only eligible projections, preserves existing eligible curated aliases, updates both indexes and advances pagination generation atomically. It does not alter any original text. Registry migrations also rebuild eligible projections. Visibility queries always apply current rights even if an expired projection remains physically present until maintenance.

## Backup, restoration and limits

Before a changed schema/registry migration, the exclusive writer checkpoints/truncates WAL, closes all DB handles and creates a private verified database snapshot. Schema hashes and referenced artifact identities are recorded in its JSON manifest; permitted referenced artifacts are copied into the adjoining `.sqlite.artifacts` directory. The database contains the exact registry snapshots, staging, permission records, reviews and citations. An unpermitted artifact-storage grant prevents making that additional copy. Migration failure does not delete a prior backup.

To restore an automatic snapshot, stop all readers/writers. Create a new 0700 directory, copy the chosen `.sqlite` as `library.sqlite`, restore each adjoining artifact as `artifacts/sha256/HASH` and keep files 0600. Verify the database/file hashes against the backup manifest. Supply the matching external registry, then run `verify --timeout 2m`. Apply current restrictions with an explicit `migrate` before serving if the live registry has changed. Do not overwrite the working database or delete live sidecars. A manual full backup must retain the closed database, any remaining sidecars, artifacts and manifest together.

Backups are local private storage, not permission to redistribute datasets. A general backup/restore command, withdrawal ledger and controlled physical purge remain later operational work. Existing immutable-delete guards deliberately prevent ad hoc purging. Do not promise withdrawal-aware automated restoration. Native FreeBSD execution and visual Quran typography remain separate acceptance gates.

## M3a hadith workflow and retained Quran reviews

Hadith imports use the same acquisition artifacts, import runs, exact-report review records, immutable releases, permission gates, exclusive maintenance lock and atomic FTS publication. See [the complete local JSONL contract and commands](HADITH-VALIDATION.md#working-local-export-contract). No real hadith edition is qualified yet. Provider API pagination/checkpoints remain deferred until a permitted, inspected snapshot contract exists; no nonfunctional API adapter is advertised.

Hadith validation pins explicit collection/edition/language, section ownership/source order, unique record identifiers, all source numbering and the independently reviewed inventory. It hashes exact originals, original notes/narrators/grade metadata and explicit relationship evidence. Gaps in numeric report identifiers and repeated bodies are not automatically errors. A complete inventory must be supplied for the reviewed scope, including accurately partial editions. Update reports separate bodies, notes, narrators, grades, numbers, mappings and ordering; no approval or text correction is automatic.

The `import revalidate --run ID` command checks retained artifact, original report hash, current applicable source, parser and staged records without altering the report or recording approval. Unrelated registry entries or migration 003 do not invalidate unchanged Quran source specifications. Their original registry digest remains provenance; the new current registry must independently contain the same applicable source. Actual source/parser changes still require renewed staging/review from the retained original artifact where compatible. An unchanged existing published admission is preserved during registry migration; changed or removed sources remain disabled.

The original `/home/lex0de/.local/share/salafipedia-m2-review-20261130` was not changed. A separate copy was migrated and both current parser-v3 runs revalidated successfully without approving either. Use the reproducible copy procedure in [QURAN-VALIDATION.md](QURAN-VALIDATION.md#m3a-preservation-and-revalidation). No need to download those original artifacts again merely to upgrade the schema.

## M3b local dua editions

The shared local-file path also accepts individually pinned Hisn editions under `dua_ingestion`. Exact source specification, artifact, inventory, section order, unchanged original records, component permissions, review and publication remain separate checks. Only explicit versioned links align independently sourced Arabic, English and Latin. The same staging table stores bounded JSONL rows keyed by their private import run; no existing Quran run is restaged by a registry-only change. The supported contract, sample, commands and post-admission reference reviews are in [DUAS.md](DUAS.md). PDF conversion, if separately cleared, is an offline editorial step. The application has no Hisn network or PDF adapter.

## M4a classical books

`openiti-v1` validates the pinned Arabic mARkdown profile and preserves its raw artifact and original section/page provenance. `book-jsonl-v1` admits separately qualified structured editions with explicit volumes, hierarchy, page basis, original annotations and reviewed references. Both reuse the shared acquisition, staging, review and atomic publication workflow. See [BOOKS.md](BOOKS.md) for the exact contract and [BOOKS-VALIDATION.md](BOOKS-VALIDATION.md) for the real review package.

## M4b contemporary writings

`writing-jsonl-v1` shares the structured streaming adapter and review/promotion path with books. It adds typed Q&A, scholarly works of short form and existing textual lessons, with exact versioned authorship and original questions and answers. It supports independent edition and component permissions, explicit evidence-backed links and bounded record updates. It never fetches linked resources or performs audio transcription. Ordinary books and commentaries still use the prior book import path. External catalogue metadata has no body import or FTS record.

See [FATAWA-VALIDATION.md](FATAWA-VALIDATION.md) for source pins, roles, attribution, report review, commands and the privately acquired Osoul PDF. See [PRODUCTION-LIBRARY.md](PRODUCTION-LIBRARY.md) to retain unchanged approvals when consolidating a library. Unchanged Wasitiyyah admission and both retained Quran reviews survived migration 006 checks on private copies. The 24-hour QuranEnc operator verification safeguard continues to apply.

## M4c guided review and retained artifacts

See [QUICK-START.md](QUICK-START.md) for the actual canonical production library and exact commands. Use `review` to inspect a run or review and activate it. These operations call the same exclusive maintenance, structural checks, approval, artifact hashing and atomic promotion as the commands above. The approval binds the exact displayed report. EOF or a declined confirmation does not advance review state.

`library import-artifact` uses the pinned file from a stopped private archive. It stages an artifact or returns the exact existing run without contacting its provider. `library transfer-review` can verify compatible existing review evidence and add a distinct, explicitly authorized destination approval. It never rewrites the archived review and never copies arbitrary SQL rows. [Review and transfer evidence](ADMINISTRATION.md) · [Production workflow](PRODUCTION-LIBRARY.md)

IslamQA.info remains link-only. A future permission-qualified full-text edition must use the existing writing JSONL contract and its own separately qualified source specification. [Proposed provider contract](ISLAMQA-VALIDATION.md#conditions-for-future-full-text)
