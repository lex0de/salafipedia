# Canonical production library

Use one private data directory for production at `${XDG_DATA_HOME:-$HOME/.local/share}/salafipedia-production`. This installation already has `$HOME/.local/share/salafipedia-production`. Existing default directory selection stays in effect when no path is supplied. Keep the original review archives and separate development libraries.

## Existing production state

The M7a read-only inventory on 2026-12-03 verified schema 008 and the existing registry revision 7. It found two Quran publications with 6,236 records each, the 50-record OpenITI Wasitiyyah and 22 external entries. A supported private restore of the latest existing verified backup installed registry revision 8 and preserved the originals, immutable citations, artifacts and exact review evidence. The canonical database and independent ledger were preserved. The application-defined QuranEnc 24-hour check remains separate from publication state. Use `library status` for current readability and refresh only with the explicit provider command. [Preservation results](CONTENT-EXPANSION-VALIDATION.md)

| Production edition | Exact run | Exact retained report SHA-256 | Observed state |
| ------------------ | --------- | ---------------------------- | -------------- |
| Tanzil Uthmani Hafs 1.1 | `b878dcf9cd8c47df09b2e210e7795d36` | `63619af2a45b5e5d36a82587faea8d0820bf6d4fb68469f8c00972ae93be2db0` | Published |
| Hilali-Khan meanings 1.1.3 | `4580c4670e94c87de7d18450931e77ea` | `b71607547e5a54d048c70c1e54591d19369369737e80a3dfe56ffaeb6ade1cf2` | Published |
| OpenITI Wasitiyyah | `176321cc28a0ecb8c4bc6fc8be3a9a6d` | `0da2ef788454d92cc371209d979233c5b6c8d4a91effc72b7638d32cee3880f2` | Published |

The original Wasitiyyah is still published in `$HOME/.local/share/salafipedia-m4a-review/review-library`, with 50 passages, its archived run `23947350143e0853fa9d19cfb56c6700`, report SHA-256 `4f54707efc25de8c6102d3e6122129e1c7e7106e60a22805e82618b6f6045fce` and artifact SHA-256 `dc1e19adcacfcb5561ff01390b840305655edceb4596a899bbe073f343725d6f`. The production publication uses that exact artifact and its own destination authorization. Keep both runs.

The seven M7a staged originals and exact reports are in the new acquisition review library. Stop production and verify a backup before installing registry 8. Use the existing adopted lineage. The Source Manager can stage the originals as a batch and show the exact queue. Avoid reacquisition and reuse eligible review evidence through the established transfer command. [Exact owner workflow](SOURCE-ACQUISITION.md#bring-the-acquired-set-to-production)

## Restore the reviewed edition if a recovery library lacks it

The canonical directory already contains the release. The following procedure is for an existing recovery destination where this release is missing. Stop both libraries before transfer and select the intended recovery directory. The commands show the canonical path used for the original transfer.

```sh
export SALAFIPEDIA_DATA_DIR="$HOME/.local/share/salafipedia-production"
./bin/salafipedia migrate --timeout 2m
./bin/salafipedia library transfer-review \
	--from "$HOME/.local/share/salafipedia-m4a-review/review-library" \
	--source openiti-wasitiyyah-jk000359 --timeout 2m
./bin/salafipedia review publish --source openiti-wasitiyyah-jk000359 --timeout 2m
./bin/salafipedia verify --timeout 2m
```

Transfer checks the archived source snapshot, matching committed approval and release provenance, current applicable source specification, parser, edition, exact original bytes, staged record hashes and both report digests. The parsed dataset and front matter must match. The local operator sees the prior review and the exact destination report. Enter the actual person authorizing reuse and type `reuse` only if the prior review can be relied on and the shown destination edition is authorized. The destination record preserves the original reviewer's evidence separately from the operator's confirmation. It creates no claim that the operator reread the exact source. Publication requires the separate `publish` confirmation.

This procedure does not merge SQLite databases. A transfer stages or reuses the same artifact through the ordinary importer. The destination run has its own report, release and citation version. The original archive retains its publication, digital locators and original citation versions. Differences in the applicable source, parser or parsed content require review rather than transfer.

## New library or recovery

`library init` creates an unused production path. On M6a, adopt only the original current installation to establish its authoritative ledger and apply migration 008. The `library init --from` whole-database path is closed. Use a registered verified backup and the independently trusted current ledger and head for a new recovery directory. Synthetic backups require a separate development ledger and an explicit synthetic flag.

Registry snapshots, exact approvals, provider-check records and citations remain in the backup. The same ledger is shared by the original installation and recovery drill. After restoration, check provider versions explicitly as required. Choose the custom source manifest consistently if you use one. The original archives remain private and separate. [Backup](BACKUP.md) · [Restore](RESTORE.md) · [Recovery](RECOVERY.md)
