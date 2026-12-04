> Legacy technical reference carried forward from Salafipedia. Historical measurements and private archive paths below are not new Shiapedia qualification claims. See [Shiapedia validation](VALIDATION.md) and [conversion](CONVERSION.md) for current results and commands. The original version is preserved under `legacy-salafipedia/`.

# Verified library backups

## First-time setup

The canonical production library has already been adopted. Continue with [Create and verify](#create-and-verify). Apply the following one-time procedure only to an unbound, verified predecessor when upgrading from M5b. Stop Shiapedia, supply your actual operator name and type the library name when asked. Adoption checks storage rights, preserves the predecessor, applies migration 008, verifies the database and binds the new ledger. Existing editorial approvals remain in place.

```sh
export SHIAPEDIA_DATA_DIR="$HOME/.local/share/salafipedia-production"
./bin/shiapedia maintenance adopt --timeout 3m
./bin/shiapedia maintenance ledger
```

The default ledger directory is `$HOME/.local/share/salafipedia-production.operations`. Record its identity and exact head separately from both the database backups and the ledger itself. Repeat that independent recording after every withdrawal. See [Withdrawal and retention](WITHDRAWAL.md).

## Create and verify

Keep all app processes that use this library stopped. Use a private destination on storage under your control. The final directory must be unused.

```sh
(
	set -eu
	umask 077
	export SHIAPEDIA_DATA_DIR="$HOME/.local/share/salafipedia-production"
	mkdir -p "$HOME/.local/share/salafipedia-backups"
	salafipedia_backup_path="$HOME/.local/share/salafipedia-backups/production-$(date -u +%Y%m%dT%H%M%SZ)"
	./bin/shiapedia backup --output "$salafipedia_backup_path" --timeout 3m
	./bin/shiapedia backup inspect --file "$salafipedia_backup_path" --timeout 3m
	printf 'Independently recorded current ledger head: '
	IFS= read -r salafipedia_backup_head
	./bin/shiapedia backup verify --file "$salafipedia_backup_path" \
		--ledger "$HOME/.local/share/salafipedia-production.operations" \
		--head "$salafipedia_backup_head" --timeout 3m
	./bin/shiapedia backup list
)
```

Creation takes the exclusive library lock, checks current affirmative retention rights, verifies SQLite, provenance and FTS, checkpoints the database and copies the snapshot with its required artifacts. All files are synchronized and structurally verified before the final directory is activated. A backup may fail if any retained source or component cannot lawfully be copied. Investigate permissions and withdrawals before trying again.

## Directory format 1

| Entry                             | Contents |
| --------------------------------- | -------- |
| `manifest.json`                   | Format and application version, backup identity, UTC date, optional label, storage restrictions, sizes and digests, schema checksum sequence, exact registry digest, retained source and release scopes, artifacts, import run reports, review and dossier inventory, ledger identity and head |
| `library.sqlite`                  | Checkpointed database, including migration history, exact registry snapshots, original passages, provider checks, pending parsed imports, approvals, review transfers, dossier records and citations |
| `artifacts/sha256/<hash>`           | Each required retained external artifact once |
| `evidence/withdrawal-ledger.json`   | Historical ledger at the time of backup |
| `checksums.sha256`                | SHA-256 digests of each of the preceding files |

Artifacts must be referenced in the database and be present with their exact hashes. Embedded synthetic fixtures are covered by the database. Unreferenced filesystem artifacts, staging scratch files, credentials, application logs, old backups and prior databases are outside this package. Keep applicable separately retained review correspondence and qualified raw artifacts that have no database record in their existing private archives.

Backups and their files are private. The verifier has a fixed layout and rejects unexpected files, symlinks, hard links and nonregular files. The database limit is 64 GiB, individual external artifacts 512 MiB and manifest 32 MiB. Ordinary `sha256sum -c checksums.sha256` is an additional byte check where available. The Shiapedia verifier also checks the persisted inventory and trusted schema hashes.

The application inventory records completed backup locations in the separate ledger directory. `backup list` evaluates known current restrictions on registered backups and records the last successful creation-time verification. It cannot locate unregistered copies or tell whether a copy at a location has subsequently changed. Use `backup verify` before restoring.

## Storage and trust

Keep the backup destination and its parent under operator control. Format 1 has no key management or built-in encryption. Use appropriately managed encrypted local storage if needed. SHA-256 detects accidental corruption and inconsistent files. A party able to replace a package and all its checksums can forge the package. Protect filesystem permissions, physical access, backup inventory and the independent ledger checkpoint. Sending a backup to another operator or storage provider may require separate redistribution permission.

## Operator-controlled scripts

[scripts/backup-local.sh](../scripts/backup-local.sh) works for direct use and user cron on Linux and FreeBSD. It expects Shiapedia to be stopped, uses private paths and exits nonzero for failures. It installs no scheduled task and performs no retention deletion. For a local manual run:

```sh
SHIAPEDIA_BIN="$PWD/bin/shiapedia" ./scripts/backup-local.sh
```

For a user crontab, choose a window when the service is already stopped. Use absolute paths, for example:

```cron
30 2 * * 1 umask 077 && SHIAPEDIA_BIN=/home/lex0de/Projects/salafipedia/bin/shiapedia /home/lex0de/Projects/salafipedia/scripts/backup-local.sh >> "$HOME/.local/share/salafipedia-backup.log" 2>&1
```

On FreeBSD use the equivalent paths under the unprivileged operator's home. A running service or another maintenance command causes failure after the supplied timeout. Investigate the log and verify the latest registration rather than assuming a scheduled run succeeded.
