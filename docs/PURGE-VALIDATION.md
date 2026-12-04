> Legacy technical reference carried forward from Salafipedia. Historical measurements and private archive paths below are not new Shiapedia qualification claims. See [Shiapedia validation](VALIDATION.md) and [conversion](CONVERSION.md) for current results and commands. The original version is preserved under `legacy-salafipedia/`.

# Physical purge qualification

## Scope and current restriction

M6b retains withdrawal and a read-only purge inventory. The destructive command remains blocked pending reconstruction and transition qualification. A recorded withdrawal continues to suppress publication, historical bodies, dossier quotations and derived search. Denied or unknown storage continues to block another complete backup or restore.

A source identifier, optional edition and optional release define the SQL selection. The recorded storage decision and applicable source rights determine what may be retained. Review these independently of the display decision. A later destructive operation must bind the exact current ledger revision, installed registry, catalogue generation, original hashes and selected dependency graph. Explicit operator authorization must name the exact scope.

```sh
export SHIAPEDIA_DATA_DIR="$HOME/.local/share/salafipedia-production"
./bin/shiapedia sources purge --source tanzil-uthmani-hafs --dry-run --timeout 2m
./bin/shiapedia backup list
```

The inventory inspects releases, historical versions, passages, parsed staging rows, projections, review and citation IDs by scope, related dossiers, artifacts and registered backups. Shared artifact owners and generic scratch paths require separate inspection. Use every applicable rights-holder condition when determining what may remain.

## Required reconstruction

1. Acquire exclusive locks, validate the current external ledger and require its exact independent head. Recompute scope and fail closed on divergence.
2. Resolve shared artifacts, including those held by otherwise retained editions. If retention is prohibited, every associated body dependency must be excluded or the operation must stop. Do not make a safety backup of the prohibited bytes.
3. Construct an empty private schema and stream only retained rows. Preserve original identifiers and hashes, historical approvals, reports and provider checks for unaffected material. Audit all typed corpus tables, parsed staging, projections, references, dossier revision digests and attachments. Retain a scoped tombstone where its bibliographic metadata and evidence remain permitted.
4. Rebuild FTS from eligible retained bodies. Independently compare retained row counts, hashes and immutable citations. Inspect main and auxiliary SQLite files, admitted artifacts, controlled staging and the reconstruction files for unique synthetic markers.
5. Design a durable, independently recoverable transition that seals the new database and custody disposition of the old database together. Before activation, test interrupted copying, disk exhaustion, directory sync failure and interruption at each finalization step. Keep the bound withdrawal ledger identity and head unchanged.

The present schema has citations and dossier bindings that refer to immutable passages. Removing a body without damaging those bindings needs a reviewed tombstone model and corpus-specific closure checks. The existing vacuum and core/FTS secure-delete probes do not qualify that transition. See the prior operational results for the pinned SQLite probe. [M6a operations validation](OPERATIONS-VALIDATION.md)

SQLite marker scans provide evidence only for the files inspected. Older registered backups still require independent review and quarantine or disposition as required. Filesystem snapshots, deleted files, SSD storage and other copies remain outside application guarantees. [Withdrawal guide](WITHDRAWAL.md)
