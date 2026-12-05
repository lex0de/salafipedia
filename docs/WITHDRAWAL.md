# Withdrawal, retention and source lifecycle

## Restrict publication

Withdrawal is an explicit operator operation for the stated scope. It is available for a whole source, one edition, or one release belonging to that edition. The terminal displays affected records, citations, projections, dossiers, artifacts and registered backups.

```sh
export SHIAPEDIA_DATA_DIR="$HOME/.local/share/shiapedia-production"
./bin/shiapedia sources withdrawal-status --source tanzil-uthmani-hafs --timeout 2m
./bin/shiapedia sources withdrawals
```

Use `sources withdraw --source ID` only when the stated scope really requires restriction. Specify the actual operator, reason and applicable authority. The terminal accepts `suspension`, `rights-withdrawal`, `edition-replacement`, `source-correction` or `permanent-prohibition`. Record storage separately as `allow`, `deny` or `unknown`. A typed confirmation matches the most specific target. An append-only event records scope, UTC time, authority, reason, retention, sequence and digest. A temporary suspension remains in force until a separately designed reinstatement procedure is available. It has no expiry or automatic reversal.

Under the exclusive library and trusted ledger locks, the application writes and synchronizes the new ledger, then applies visibility and rebuilds the current search projections in one SQLite transaction. This suppresses the affected releases and source links in current and versioned readers, search, detail counts, copying and printing. Dossier dependencies retain their exact references. When unavailable, the quotation is omitted and the existing review-required status and print restriction apply. Storage denial or uncertainty also suppresses other releases that use the same restricted artifact. It does not merge or erase their original reviews.

## Independent ledger

The converted installation deliberately retains its existing independent authority at `$HOME/.local/share/salafipedia-production.operations`. This is historical legal-withdrawal lineage, not a directory to rename or replace. It contains the separate private `ledger.json`, a lock file and a directory of backup registrations. The database records its authorized data directory, the ledger identity and minimum applied sequence and digest. A raw copy at another path cannot be opened as an active library. Every ledger entry is chained to the previous entry and the genesis includes the lineage and mode. A missing, divergent, older or unapplied ledger blocks ordinary opening of a bound database. Other running copies of the same library hold the ledger read lock. Stop them before recording new withdrawals.

After every withdrawal, independently record the current ledger identity, revision and head. Keep the actual latest ledger and that record separately under operator control. A hash chain detects inconsistent changes. The externally recorded latest trusted checkpoint prevents an older, internally consistent chain from being mistaken for the current one during restore. A malicious party with control of the process, directory and independent operator record is outside this model.

The converted installation is already bound. Do not repeat `maintenance adopt`. That command is only for an original verified installation at first rollout. It is an explicit trust decision for that predecessor. It cannot certify an archive of unknown lineage. An interrupted initial binding may use an independently recorded matching genesis via `maintenance adopt --head` with the same authority. Ordinary restore requires the exact current external head and rejects a backup directory as the current ledger. A snapshot with a known ledger cannot be rebound to a fresh genesis.

## Inventory and physical removal

```sh
./bin/shiapedia sources purge --source tanzil-uthmani-hafs --dry-run --timeout 2m
./bin/shiapedia backup list
```

The dry run inventories source records, retained passage versions, staged runs, provenance, dependencies, artifact identities, possible shared ownership, application backup registrations and scratch paths to inspect. It does not delete material. For legacy backups, filesystem snapshots, unregistered copies and exported files, inspect the storage you control separately.

A retention denial or unknown decision blocks another full backup or restoration that would copy those bytes. Such backups are flagged for quarantine or a separately authorized disposition. Existing files are never automatically removed.

Physical purge remains an operational acceptance gate. Even with exact typed confirmation, the command refuses destructive deletion. SQLite core `secure_delete` does not independently cover FTS shadow tables. FTS5 has its own setting and file format implications. Checkpointing and vacuuming reduce retained pages or sidecars but do not remove live immutable originals. A future qualified reconstruction must verify the material retained, including shared artifacts, provenance and citations, then handle all known backups independently. Neither SQLite nor Shiapedia can certify erasure from SSDs, filesystem snapshots or distributed copies. [SQLite secure_delete](https://sqlite.org/pragma.html#pragma_secure_delete) · [FTS5 secure-delete](https://sqlite.org/fts5.html#the_secure_delete_configuration_option)

The purge inventory includes pending run and parsed staging counts in purge inventory. Vacuum refuses a temporary complete copy if the current retention decision or storage grants forbid it. Physical purge remains blocked while the treatment of immutable citation and dossier dependencies and the recovery transition await qualification. [Purge verification and remaining tests](PURGE-VALIDATION.md)

Comparative editorial exclusion is separate from rights withdrawal. Do not record a legal withdrawal merely because an inherited work is outside the primary Imami scope. New tafsir, Nahj, devotional and ruling locators use the same current source rights, immutable readers and withdrawal checks.
