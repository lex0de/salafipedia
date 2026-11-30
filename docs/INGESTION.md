# Acquisition, validation and publication

M2 introduces one offline-first ingestion pipeline with provider-specific Quran parsers. It has no web write endpoints. Run maintenance as the unprivileged data-directory owner with the web service stopped. Do not bypass its exclusive maintenance lock with a separate SQLite writer.

## Admission boundaries

The embedded or explicitly supplied registry is the acquisition specification. Only individually qualified Quran sources can use the production adapters. Fetch and storage permissions must both be affirmative before opening a local file or making an approved provider request. Full text remains private until an exact validation report is reviewed and publication explicitly authorized. A registry `approved` label, application architecture approval or successful structural check cannot replace this review.

The source specification, registry digest, upstream version, parser version, artifact SHA-256 and byte count are pinned per run. Production source objects are checked against the exact stored registry snapshot. Review records name the actual operator and retain the exact report hash, UTC time, attestation and publication authority. No reviewer, credentials or review date is supplied by the software. The CLI records an operator attestation; it cannot independently certify that person's scholarly competence.

Development databases have a persistent marker and reserved synthetic IDs. They refuse real Quran sources. Synthetic Quran structure tests have separately marked reviews and cannot authorize production text. All unrelated candidates, including IslamQA full text, remain disabled.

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

Both paths require the registry's exact byte count and SHA-256. A failed/partial download is never accepted just because its filename or reported version matches. Local inputs must be regular non-symlink files; nonblocking opening rejects FIFOs. Outputs are created privately under rooted paths outside Git and the web root. Configured artifact limits cannot exceed 16 MiB; the two selected sources have 4 MiB limits. The parser bounds individual records at 1 MiB, notices at 32 KiB, XML depth and CSV field counts. XML directives, external entities, unexpected structures and invalid UTF-8 are rejected. No upstream HTML is trusted.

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

Staged records and reports live in SQLite. Each staging transaction either commits a complete private run/report, commits a `validation-failed` report with its private partial rows, or rolls back on cancellation/SQL failure. Neither failure mode publishes text. Valid normal runs become `awaiting-review`; valid dry runs remain `dry-run` and cannot be approved or promoted. Repeating a normal import with the same source/artifact/parser/registry/specification returns its existing reviewable or published run. A changed specification or parser requires a new run and review.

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

For a new provider edition, recheck rights and obtain its official version, hash and size. Update the external manifest's upstream/acquisition/Quran pins, dates and parser identity while keeping the logical edition ID when the edition remains compatible. Set validation back to awaiting validation until actually checked. No Go source modification is required for a new compatible version of either enabled provider format. Stop, migrate with that manifest, acquire/stage and inspect a new report. Migration conservatively disables production releases until renewed admission; archived versions are never silently recited as the new version.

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
