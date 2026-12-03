# Restore into a new private library

Use a complete format-1 backup, the applicable current source manifest and the independently trusted current ledger. Retrieve the latest ledger identity and head from your operator record. The historical ledger bundled with a backup is evidence of the older state. It never supplies current authorization.

Stop the intended library before a controlled recovery drill. Keep the original directory. The owner already completed the first recovery drill at `$HOME/.local/share/salafipedia-recovery-drill`. The example uses a new path for another drill. Paste the 64-character SHA-256 hexadecimal head from your independently saved current ledger checkpoint.

```sh
(
	set -eu
	umask 077
	printf 'Independently recorded current ledger head: '
	IFS= read -r salafipedia_restore_head
	./bin/salafipedia backup verify \
		--file "$HOME/.local/share/salafipedia-backups/first-m6a-backup" \
		--ledger "$HOME/.local/share/salafipedia-production.operations" \
		--head "$salafipedia_restore_head" --timeout 3m
	./bin/salafipedia restore \
		--file "$HOME/.local/share/salafipedia-backups/first-m6a-backup" \
		--data-dir "$HOME/.local/share/salafipedia-m6b-recovery-drill" \
		--ledger "$HOME/.local/share/salafipedia-production.operations" \
		--head "$salafipedia_restore_head" --timeout 3m
	./bin/salafipedia verify --data-dir "$HOME/.local/share/salafipedia-m6b-recovery-drill" --timeout 3m
	./bin/salafipedia library status --data-dir "$HOME/.local/share/salafipedia-m6b-recovery-drill" --timeout 3m
	./bin/salafipedia serve --data-dir "$HOME/.local/share/salafipedia-m6b-recovery-drill" \
		--listen 127.0.0.1:8081 --base-url http://127.0.0.1:8081
)
```

The subshell stops on a failed verification or restore. A failed restore provides no verified destination for follow-up commands. If a destination exists, check it separately and select another unused path for this drill.

For example, the following **verification** intentionally fails with a clear digest-format diagnostic. It creates no restore directory.

```sh
./bin/salafipedia backup verify \
	--file "$HOME/.local/share/salafipedia-backups/first-m6a-backup" \
	--ledger "$HOME/.local/share/salafipedia-production.operations" \
	--head operator-name --timeout 3m
```

Open port 8081 locally and inspect `/quran/112/1`, `/books`, `/evidence?q=112%3A1-4`, `/refutations` and known immutable citations. Stop it with Ctrl-C. Then return to the original installation with `./bin/salafipedia serve --data-dir "$HOME/.local/share/salafipedia-production"`. For a genuine recovery, point the service at the verified destination only after reviewing it.

A structurally verified old copy may be quarantined. Backup directories and copied bound database files cannot serve directly. Only verified restore activates a new path. The current ledger must match its lineage and extend its historical checkpoint. Current storage denial or uncertainty blocks full restoration before creating a destination. If currently permitted retention is established, the complete copy can be restored with renewed withdrawal restrictions. Source and edition grants still control reading and search. A registry change may require a new source review before a changed edition becomes readable. Choose the appropriate current source manifest with `--manifest` on all commands if the installation uses a custom one.

A restored QuranEnc record remains published with its original verification evidence. Its body is unavailable until an operator confirms the currently issued version for the restored library. This prevents a previously valid backup stamp from overruling a newer version learned since the backup. The normal 24-hour window is unchanged.

```sh
./bin/salafipedia sources refresh --source quranenc-hilali-khan --online \
	--data-dir "$HOME/.local/share/salafipedia-m6b-recovery-drill" --timeout 2m
```

Synthetic snapshots require `--confirm-synthetic` and their own matching ledger. The old whole-database `library init --from` route is blocked. Use restore for existing libraries. The exact-artifact and narrowly bound review-transfer commands remain separate editorial operations.

If the external ledger or independently recorded trusted head cannot be established, keep the original and attempted recovery stopped and preserve the evidence. [Troubleshooting](RECOVERY.md)
