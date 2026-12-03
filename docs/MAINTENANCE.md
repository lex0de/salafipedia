# Offline library maintenance

Use the normal production path and a timeout appropriate for the size of the library.

```sh
export SALAFIPEDIA_DATA_DIR="$HOME/.local/share/salafipedia-production"
./bin/salafipedia library status --timeout 2m
./bin/salafipedia maintenance status --timeout 2m
./bin/salafipedia index status --timeout 2m
./bin/salafipedia verify --timeout 3m
```

Status compares published with currently readable content. It performs a fresh SQLite quick check and reports ledger reconciliation, recorded backup inventory, free pages, stored artifact size, current provider checks and search projection status. JSON is available for all read commands. A recorded backup verification date is not a new check of that backup.

Stop the library for writes and full verification. `index verify` checks current eligibility, text projections and FTS5 integrity. An expired provider check can leave an ineligible projection until maintenance; search and readers enforce the live restriction independently. `index rebuild` transactionally replaces eligible corpus projections and the dossier editorial index. It preserves original text and advances catalogue generation.

```sh
./bin/salafipedia index rebuild --timeout 3m
./bin/salafipedia index verify --timeout 3m
./bin/salafipedia maintenance checkpoint --timeout 3m
./bin/salafipedia maintenance optimize --timeout 3m
./bin/salafipedia maintenance vacuum --timeout 3m
```

Checkpoint requires a free WAL lock. Optimize runs the native SQLite housekeeping pragma and checkpoints. Vacuum compacts the stopped database and checks integrity before and after. Plan for free space of up to twice the current database size, verify a backup first and type the exact library directory name when asked. Vacuum is not physical purge.

## Release rollback

`releases list` shows exact IDs, upstream versions, original publication state and the active release. Use `releases show --release ID` to inspect one. `releases rollback --edition ID --release ID` asks for the actual authorizing operator, reason and exact release ID. It verifies availability, admission and retained evidence. A historical release must still be permitted, within its edition and past the applicable version checks. Activation, audit event and index changes share one transaction. Published citations remain version-specific. This does not revert any schema migration or lift a withdrawal.

## Qualify natively on FreeBSD

From the repository root on an authorized FreeBSD host, check the application without touching an existing library. Use the tested Go pin and your unprivileged account.

```sh
mkdir -p bin
CGO_ENABLED=0 go build -trimpath -o bin/salafipedia ./cmd/salafipedia
CGO_ENABLED=0 go test -count=1 ./...
salafipedia_trial=$(mktemp -d)
export SALAFIPEDIA_DATA_DIR="$salafipedia_trial/library"
./bin/salafipedia migrate
./bin/salafipedia dev book-fixtures --confirm-synthetic
./bin/salafipedia maintenance adopt --actor "FreeBSD qualification operator" --confirm library
./bin/salafipedia backup --output "$salafipedia_trial/backup" --timeout 3m
salafipedia_trial_head=$(./bin/salafipedia maintenance ledger | sed -n 's/^Head: //p')
./bin/salafipedia backup verify --file "$salafipedia_trial/backup" \
	--ledger "$salafipedia_trial/library.operations" --head "$salafipedia_trial_head" --timeout 3m
./bin/salafipedia restore --file "$salafipedia_trial/backup" \
	--data-dir "$salafipedia_trial/restored" --ledger "$salafipedia_trial/library.operations" \
	--head "$salafipedia_trial_head" --confirm-synthetic --timeout 3m
./bin/salafipedia index verify --data-dir "$salafipedia_trial/restored" --timeout 3m
./bin/salafipedia serve --data-dir "$salafipedia_trial/restored" \
	--listen 127.0.0.1:8081 --base-url http://127.0.0.1:8081
```

Check `http://127.0.0.1:8081/books/synthetic-workbook` and `/readyz`, then stop with Ctrl-C. This drill uses a fresh synthetic ledger. For real recovery, use the separately established independent head instead of extracting the head from the only ledger copy.
