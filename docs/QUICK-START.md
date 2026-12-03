# Operator quick start

## Build and select the existing library

From the repository root, with Go 1.27.4 installed:

```sh
CGO_ENABLED=0 go build -trimpath -o bin/salafipedia ./cmd/salafipedia
export SALAFIPEDIA_DATA_DIR="$HOME/.local/share/salafipedia-production"
./bin/salafipedia library status --timeout 30s
```

The first line identifies the selected library. Keep the existing production directory. Stop the prior server before maintenance. On the first M6a upgrade, run the following against the verified current production directory. Enter your actual name and type `salafipedia-production` when asked to authorize adoption of that directory.

```sh
./bin/salafipedia maintenance adopt --timeout 3m
./bin/salafipedia maintenance ledger
./bin/salafipedia verify --timeout 3m
```

Record the ledger identity and current head separately under your control. That head is required for recovery. Future migrations use this existing ledger. For a completely new installation, `library init` requires an unused directory. Adopt it before operational backups and before serving populated production content. [First backup](BACKUP.md) · [Recovery drill](RESTORE.md)

## Review and publish

```sh
./bin/salafipedia review --timeout 2m
```

Choose the number or source ID shown by the queue. Choose `inspect` to read a record or `approve` to see the edition evidence and warnings. Approval requires the actual reviewer's name, `reviewed` to attest that the editorial review was done and `authorize` to authorize the edition for publication. If you did not perform the required review, exit or decline. The application binds the displayed report itself. For eligible official artifacts the menu also offers `approve-fidelity`. Inspect the technical findings and warnings, enter your actual name, then type `acknowledge` and `authorize` when those decisions are yours. [Review categories](EDITORIAL-REVIEW.md)

Once an approval exists, `./bin/salafipedia review publish --timeout 2m` lists approved runs. Select the edition and review its planned activation and prerequisites. Type `publish` only when it should become the active edition. Approval and activation are separate actions.

## Existing publications

The canonical library already contains both Quran editions and the Arabic OpenITI Wasitiyyah. The review archives hold the previous reports and evidence. Verify and serve the established library using the commands below. [Production inventory and recovery](PRODUCTION-LIBRARY.md)

## Inspect or import a retained Quran artifact

Both Quran editions already have production approvals and publications. Use the existing runs for inspection:

```sh
./bin/salafipedia review show --source tanzil-uthmani-hafs --timeout 30s
./bin/salafipedia review inspect --source tanzil-uthmani-hafs --record 95:1 --timeout 30s
./bin/salafipedia review inspect --source tanzil-uthmani-hafs --record 97:1 --timeout 30s
./bin/salafipedia review show --source quranenc-hilali-khan --timeout 30s
./bin/salafipedia review inspect --source quranenc-hilali-khan --record 1:2 --timeout 30s
```

For a different verified library that is missing either exact artifact, the following commands can reuse the originals. In the current production library they return the existing runs. No network request is needed.

```sh
./bin/salafipedia library import-artifact \
	--from "$HOME/.local/share/salafipedia-m2-review-20261130" \
	--source tanzil-uthmani-hafs --timeout 2m
./bin/salafipedia library import-artifact \
	--from "$HOME/.local/share/salafipedia-m2-review-20261130" \
	--source quranenc-hilali-khan --timeout 2m
```

## Check for updates and serve

Run the QuranEnc check before the recorded expiry or when status reports that a fresh check is required:

```sh
./bin/salafipedia sources refresh --source quranenc-hilali-khan --online --timeout 2m
./bin/salafipedia library status --timeout 30s
./bin/salafipedia verify --timeout 2m
./bin/salafipedia serve
```

Open [Evidence Finder](http://127.0.0.1:8080/evidence). Try `2:255`, `Al-Aqidah al-Wasitiyyah` or `IslamQA 49030`. The provider check is an explicit request. A changed version blocks the old release under the safeguard. To update the edition, qualify the new exact version and artifact under its terms, install the reviewed registry with `migrate`, stage the new artifact and complete review and publication again. See the [version update and local-file procedures](INGESTION.md). No step asks for a manually copied report hash in ordinary operation.

## Research dossiers

Open [the Refutation Library](http://127.0.0.1:8080/refutations) after verification. A new library shows an empty catalogue until it has actual authorized dossiers. Use the [private-copy authoring walkthrough](DOSSIER-AUTHORING.md#create-a-private-working-copy) and the [qualified review procedure](DOSSIER-REVIEW.md) to prepare a dossier. Existing source approvals do not need renewal for this migration.
