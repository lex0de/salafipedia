# Recover after an interrupted operation

1. Stop the affected service and preserve the directory, log and sidecars. Select the same data directory and applicable current manifest.
2. Run `maintenance status --timeout 2m` and identify whether the database, artifact or trusted ledger needs attention.
3. Check the trusted ledger and independent current head first. If it is ahead, use the commands below. If it is missing, divergent or older than the database checkpoint, re-establish the exact trusted ledger before proceeding.
4. Inspect or verify the backup and restore into a new private directory if required. [Recovery drill](RESTORE.md)

```sh
(
	set -eu
	export SHIAPEDIA_DATA_DIR="$HOME/.local/share/shiapedia-production"
	printf 'Independently recorded current ledger head: '
	IFS= read -r shiapedia_recovery_head
	./bin/shiapedia maintenance recover \
		--ledger "$HOME/.local/share/salafipedia-production.operations" \
		--head "$shiapedia_recovery_head" --timeout 3m
	./bin/shiapedia verify --timeout 3m
)
```

A username or any value of the wrong length fails the digest-format check. A known older digest gives a stale checkpoint error. A different lineage or unexplained mismatch needs the actual trusted current record. The command never fills the input from the current ledger file.

| Interrupted or damaged operation | Recovery                                                                                                                                                                                                                                                                         |
| -------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Backup or restore                | A temporary `.<name>.incomplete-*` sibling or an empty reservation is not a finished package. Keep it private for diagnosis. Retry with a new unused destination once you resolve the reported failure. Recheck the original separately.                                         |
| Snapshot or ledger write error   | Check the exact current head and any retained `.ledger-*` file. A synchronized live ledger entry may exist even if the database transaction failed. Do not replace it with the earlier ledger.                                                                                   |
| Withdrawal transaction           | Replay the trusted suffix using `maintenance recover`. SQLite changes are atomic. An unapplied ledger refuses ordinary opens.                                                                                                                                                    |
| Migration                        | Inspect history, registry and latest backup. SQLite rolls back an incomplete transaction. Retry under current rights or restore from a qualified format-1 package into a new directory. Legacy migration scratch copies are evidence, with no independent restore authorization. |
| Import or promotion              | Inspect `review list` and use `review show` or `import revalidate`. An interrupted transaction does not imply approval or partial publication. Keep the artifact and original report.                                                                                            |
| Missing or corrupt artifact      | Verify the expected digest and review storage rights. Recover the complete library from a verified backup, or revalidate the exact original artifact under the documented import workflow. Do not replace it with similar text.                                                  |
| Damaged search index             | Attempt `index rebuild`, followed by `index verify` and `verify`. If SQLite damage prevents safe rebuild, restore a verified copy.                                                                                                                                               |
| WAL recovery                     | Keep the matching WAL and database together. Stop applications before checkpointing. SQLite replays committed WAL records on open. Never attach a stale WAL from another database snapshot.                                                                                      |
| Insufficient disk space          | Inspect free space with `df -h` and existing maintenance files. Choose operator-controlled storage with sufficient space. Preserve review archives. Avoid repeated vacuum attempts.                                                                                              |

For a backup registration failure after finalization, use `backup verify --file` on the reported path. That directory may contain a complete package even though the inventory is incomplete. Keep the package identified and retain your operator record. A failed restore never updates the existing production directory.
