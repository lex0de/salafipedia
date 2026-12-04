> Legacy technical reference carried forward from Salafipedia. Historical measurements and private archive paths below are not new Shiapedia qualification claims. See [Shiapedia validation](VALIDATION.md) and [conversion](CONVERSION.md) for current results and commands. The original version is preserved under `legacy-salafipedia/`.

# Offline library maintenance

Use the normal production path and a timeout appropriate for the size of the library.

```sh
export SHIAPEDIA_DATA_DIR="$HOME/.local/share/salafipedia-production"
./bin/shiapedia library status --timeout 2m
./bin/shiapedia maintenance status --timeout 2m
./bin/shiapedia index status --timeout 2m
./bin/shiapedia verify --timeout 3m
```

Status compares published with currently readable content. It performs a fresh SQLite quick check and reports ledger reconciliation, recorded backup inventory, free pages, stored artifact size, current provider checks and search projection status. JSON is available for all read commands. A recorded backup verification date is not a new check of that backup.

Stop the library for writes and full verification. `index verify` checks current eligibility, text projections and FTS5 integrity. An expired provider check can leave an ineligible projection until maintenance; search and readers enforce the live restriction independently. `index rebuild` transactionally replaces eligible corpus projections and the dossier editorial index. It preserves original text and advances catalogue generation.

```sh
./bin/shiapedia index rebuild --timeout 3m
./bin/shiapedia index verify --timeout 3m
./bin/shiapedia maintenance checkpoint --timeout 3m
./bin/shiapedia maintenance optimize --timeout 3m
./bin/shiapedia maintenance vacuum --timeout 3m
```

Checkpoint requires a free WAL lock. Optimize runs the native SQLite housekeeping pragma and checkpoints. Vacuum compacts the stopped database and checks integrity before and after. It is refused when current rights or a withdrawal prohibit a temporary complete copy. Plan for free space of up to twice the current database size, verify a backup first and type the exact library directory name when asked. Vacuum is not physical purge.

## Release rollback

`releases list` shows exact IDs, upstream versions, original publication state and the active release. Use `releases show --release ID` to inspect one. `releases rollback --edition ID --release ID` asks for the actual authorizing operator, reason and exact release ID. It verifies availability, admission and retained evidence. A historical release must still be permitted, within its edition and past the applicable version checks. Activation, audit event and index changes share one transaction. Published citations remain version-specific. This does not revert any schema migration or lift a withdrawal.

## Native qualification

Run `./scripts/qualify-native.sh` on the selected native Linux or FreeBSD host. It creates its own isolated synthetic library and ledger. [Platform-specific checks and limits](FREEBSD-QUALIFICATION.md)
