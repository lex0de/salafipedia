# Operator quick start

## Build and select the existing library

From the repository root, with Go 1.27.4 installed:

```sh
mkdir -p bin
CGO_ENABLED=0 go build -mod=readonly -trimpath -o bin/salafipedia ./cmd/salafipedia
export SALAFIPEDIA_DATA_DIR="$HOME/.local/share/salafipedia-production"
./bin/salafipedia library status --timeout 30s
```

The first line identifies the selected library. The owner has already adopted the canonical production directory at schema 008 and completed the first restore drill. Continue using the existing ledger at `$HOME/.local/share/salafipedia-production.operations`. Stop the service for database maintenance and backups.

The M7a executable ships registry revision 8. If status still reports an installed revision of 7, stop the service and verify a backup before `./bin/salafipedia migrate --timeout 3m`. That step installs the new source snapshot and retains the existing schema and publication evidence. [Production procedure](SOURCE-ACQUISITION.md#bring-the-acquired-set-to-production)

```sh
./bin/salafipedia verify --timeout 3m
./bin/salafipedia serve
```

Check recorded provider freshness using `library status`. The [backup guide](BACKUP.md) covers one-time adoption for installations that have not yet established a ledger. For routine backups on the canonical installation, use [backup and verification](BACKUP.md#create-and-verify) and the [checked recovery drill](RESTORE.md). The drill requests the independently recorded current 64-character SHA-256 ledger head and returns to the original production directory after loopback testing.

## Review and publish

```sh
./bin/salafipedia review --timeout 2m
```

Choose the number or source ID shown by the queue. Choose `inspect` to read a record or `approve` to see the edition evidence and warnings. Approval requires the actual reviewer's name, `reviewed` to attest that the editorial review was done and `authorize` to authorize the edition for publication. If you did not perform the required review, exit or decline. The application binds the displayed report itself. For eligible official artifacts the menu also offers `approve-fidelity`. Inspect the technical findings and warnings, enter your actual name, then type `acknowledge` and `authorize` when those decisions are yours. [Review categories](EDITORIAL-REVIEW.md)

Once an approval exists, `./bin/salafipedia review publish --timeout 2m` lists approved runs. Select the edition and review its planned activation and prerequisites. Type `publish` only when it should become the active edition. Approval and activation are separate actions.

## Existing publications

The canonical library already contains both Quran editions and the Arabic OpenITI Wasitiyyah. The review archives hold the previous reports and evidence. Verify and serve the established library using the commands below. [Production inventory and recovery](PRODUCTION-LIBRARY.md)

## Review the foundational source batch

```sh
./bin/salafipedia sources manage \
	--data-dir "$HOME/.local/share/salafipedia-m7a.C8WhmbFd/review-library" --timeout 2m
```

Choose `queue` to see the seven exact reports. Choose `review` to inspect any staged passage. Only an actual qualified reviewer should enter the attestation and authorize an edition. When ready, use the documented production procedure to reuse the retained originals or transfer an applicable exact approval. [Acquisition and publication commands](SOURCE-ACQUISITION.md)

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

Open [the Refutation Library](http://127.0.0.1:8080/refutations) after verification. A new library shows an empty catalogue until it has actual authorized dossiers. M6b retains schema 008 and the existing exact approvals. Use the [private-copy authoring walkthrough](DOSSIER-AUTHORING.md#create-a-private-working-copy) and the [qualified review procedure](DOSSIER-REVIEW.md) to prepare a dossier.
