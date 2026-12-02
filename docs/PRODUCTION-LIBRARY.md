# Canonical production library

Use one private unprivileged data directory for production, such as `${XDG_DATA_HOME:-$HOME/.local/share}/salafipedia-production`. Keep review archives and all synthetic directories separate. Production rights, review states, IDs, article and fatwa records, books, Quran, hadith and supplications use one database. A development database cannot become a production catalogue by copying rows.

## Start from the published classical library

The strongest retained checkpoint is `~/.local/share/salafipedia-m4a-review/review-library`. It contains the Wasitiyyah edition and its recorded approval and publication, including the exact artifact. An empty earlier default directory at `~/.local/share/salafipedia` does not contain this edition. Preserve both. The following commands create a new production directory. Stop all services that might be using the archive or chosen destination. The checked archive had no outstanding WAL changes. For a different starting library, obtain a stopped verified backup under the normal application lock.

```sh
set -eu
umask 077
archive="$HOME/.local/share/salafipedia-m4a-review/review-library"
production="${XDG_DATA_HOME:-$HOME/.local/share}/salafipedia-production"
test ! -e "$production"
test ! -s "$archive/library.sqlite-wal"
cp -Rp "$archive" "$production"
CGO_ENABLED=0 go build -trimpath -o bin/salafipedia ./cmd/salafipedia
./bin/salafipedia migrate --data-dir "$production" --timeout 2m
./bin/salafipedia verify --data-dir "$production" --timeout 2m
./bin/salafipedia import show --run 23947350143e0853fa9d19cfb56c6700 --data-dir "$production"
./bin/salafipedia import report --run 23947350143e0853fa9d19cfb56c6700 --data-dir "$production" | sha256sum
```

The run should be published with report digest `4f54707efc25de8c6102d3e6122129e1c7e7106e60a22805e82618b6f6045fce`. Verify the 50 readable units, author, source attribution and digital locators on the local reader after starting the service. This procedure has been tested using a private copy. The archive's database SHA-256 remained `1063b99a0101ee467b3bbd27f2e504c3924c76a5a81392b0debdd05a86f96235`. The raw OpenITI SHA-256 remains `dc1e19adcacfcb5561ff01390b840305655edceb4596a899bbe073f343725d6f`. No new approval or acquisition is needed for this unchanged admission. The checked runtime source status and the stored approval govern admission. The unchanged manifest retains the edition’s review label from its original qualification snapshot.

If adding custom candidates, start from the current embedded registry as represented by `sources/manifest.json`, and use one cumulative reviewed manifest across maintenance and serve. Preserve exact applicable source objects for releases that should stay admitted. Applying a changed registry rebuilds the eligible indexes and backs up the previous state. Supply the same `--manifest "$MANIFEST"` with all subsequent commands whenever a custom registry is used. Do not edit a prior registry snapshot or approval record.

## Bring retained artifacts into the canonical library

The separate M2 archive and its original Quran reports remain intact. Both current runs remain awaiting review. Alternately, a library whose recorded approvals already include several corpora can be the starting checkpoint. The application has no supported operation for merging arbitrary databases or copying review rows across databases. The run ID participates in the exact report. A new destination run may compare against a different active release and will have different report bytes.

To reuse an artifact in a different library, import the closed archive's exact original hash-addressed file with `--file`. Keep the previous report and retained source specification alongside the new report. A reviewer who already assessed the original can reuse that work by verifying the same artifact, parsed content, inventory, parser version, edition and applicable rights plus the destination's release comparison. The destination requires a fresh attestation against the actual destination report. Never transplant approval from different content or an unapproved run. Starting from the complete stopped database is the supported way to preserve an existing approval and all IDs without another attestation.

```sh
archive="$HOME/.local/share/salafipedia-m2-review-20261130"
./bin/salafipedia import --source tanzil-uthmani-hafs --file "$archive/artifacts/sha256/$TANZIL_SHA" --data-dir "$production" --timeout 2m --json
./bin/salafipedia import --source quranenc-hilali-khan --file "$archive/artifacts/sha256/$HILALI_KHAN_SHA" --data-dir "$production" --timeout 2m --json
```

Set the two artifact hashes from [QURAN-VALIDATION.md](QURAN-VALIDATION.md). Use each new run ID with `import revalidate`, `import report`, and the exact review commands in [INGESTION.md](INGESTION.md). Stop for the applicable editorial and publication decision. Hilali-Khan still requires an explicit current-version check and the 24-hour safeguard applies after admission. Artifacts of later qualified collections can use the same workflow.

## Verify, back up and recover

Run `verify` on the stopped canonical database, retain the current registry and track admission state with `import list` and `sources verify`. Start with `serve --data-dir "$production"` on the default loopback address, and use `--base-url` if changing the citation origin. Maintenance requires the server to be stopped.

The migration snapshots preserve the closed database, exact hash and permitted artifacts. A stopped full-file copy with its matching manifest and hash inventory is an additional private backup. Restore into a new 0700 directory, verify the stored hashes and artifact permissions, migrate with the current approved registry, then run `verify` again before serving. Keep the previous directory until the restored library has been independently checked. The [backup and restoration procedure](INGESTION.md#backup-restoration-and-limits) gives the exact directory layout.
