# M6a operational qualification

## Production preservation

The live production directory was inspected read-only at schema 007 and registry revision 7. The original `library.sqlite` remained 40,316,928 bytes and SHA-256 `cebf80649aef7d9f84e28b3ebb9b7928fbdde50b73040cf150bd48df85b66733` before and after these operations. No production withdrawal, purge, re-import, schema migration, provider request or approval occurred. The original M2 and M4a review library database digests and the Osoul Center PDF and inspection report matched earlier recorded values. The Wasitiyyah, Tanzil and Hilali-Khan artifact files retained the exact digests below in the original, migrated snapshot and restored library.

| Artifact              | SHA-256                                                          |
| --------------------- | ---------------------------------------------------------------- |
| Tanzil Uthmani Hafs   | `8c5aeae20363a98f6963720d29fce040ca8b56a8e75f8b564c257fce7f6d0417` |
| Hilali-Khan meanings  | `819ba5c14495ebd37c0b12005ed5d145bf9bdbfa0943e9224ac26cf077e3c9f8` |
| Wasitiyyah OpenITI    | `dc1e19adcacfcb5561ff01390b840305655edceb4596a899bbe073f343725d6f` |

The prior M5b stopped-library copier made the private predecessor before the M6a adoption. The format-1 backup, ledger and restored installation are under the private qualification directory `$HOME/.local/share/salafipedia-m6a.Pb2vCO`, with final paths `final-qualification`, `delivery-ledger`, `delivery-backup` and `delivery-restored`. These are qualification copies with a separate ledger. Use the live installation and its own dedicated ledger for production backups.

`backup inspect`, `backup verify` against the trusted current checkpoint, ordinary `sha256sum -c`, `restore` and standalone `verify` passed. Read-only SQL comparisons in both directions found these exact rows identical between the original and the verified restored database:

- 12,522 documents, 12,522 versions, 13,241 original passages and 12,522 versioned citations.
- Three source revisions, three artifacts, three editions and releases, three import runs with reports, three exact approvals including the retained Wasitiyyah transfer attestation, and three admissions.
- Two exact registry snapshots, 47 source records, 50 rights grants, one recorded provider check and 22 external entries, of which 12 are IslamQA language-specific.
- Zero real dossiers in both libraries. Dossier content, reviews and withdrawal dependencies were tested separately on a synthetic copy.

Tanzil and Wasitiyyah were immediately readable on the restored copy. The 6,236 Hilali-Khan translations remained published and were readable in the non-restored migration copy during the recorded 24-hour interval. The restored copy's English versioned reader returned 404 pending explicit provider verification, while it retained the original verification record exactly. No hidden check or online call occurred. Loopback also exercised the Quran reader, Wasitiyyah historical citation, Evidence Finder, factual IslamQA links and the empty Refutation Library.

## Failure and security cases

- The final native build survived separate process interruptions during backup and restore. SIGKILL stopped the copied database at 229,376 and 163,840 bytes respectively. Neither final destination appeared. Both private libraries still verified. The retained temporary directories provide evidence of the interruption.
- A synthetic SQLite trigger interrupted withdrawal during index projection removal, after the external ledger commit. The transaction rolled back. Opening for ordinary reads failed while the ledger and its database prefix diverged. A supplied older head was refused, and replay with the trusted new head succeeded.
- In an older synthetic backup, an allow-retention withdrawal suppressed the historical quotation and removed eligible index entries upon recovery. The affected dossier flagged review, blocked print and kept its exact reference. A deny-retention withdrawal quarantined affected backups and blocked new copies. Sharing across other releases suppressed their use of the denied artifact.
- File corruption, truncation, unexpected paths, symlinks, hard links, missing current ledger evidence, stale heads, development/production mismatch, failed confirmation, destination collisions, lock contention, cancellation and unauthorized storage were exercised on private fixtures. Serving directly from a package or relocating a raw bound database was refused.
- Synthetic release rollback activated an earlier exact reviewed release. Wrong-edition and withdrawn releases were blocked. Existing Quran freshness and WAL recovery regression coverage ran with the application tests. A controlled SQLite page-count limit produced `SQLITE_FULL`; this was simulated capacity exhaustion rather than a filled production filesystem.
- The pinned SQLite 3.54.1 accepted core and FTS5 secure-delete settings in a temporary synthetic probe. No destructive physical implementation was enabled. A synthetic purge inventory ran against a withdrawn source and confirmed retained provenance. Filesystem power-loss behavior and physical erasure remain unqualified. [SQLite core capabilities](https://sqlite.org/pragma.html#pragma_secure_delete) · [FTS5 settings](https://sqlite.org/fts5.html#the_secure_delete_configuration_option)

## Operational measurements

One warm local Linux/amd64 run on an AMD Ryzen 7 6800HS with NVMe storage. RSS is peak process memory from GNU time. Real timings use private production copies. The synthetic product is an isolated development library containing two 48-unit book editions and small scaffold records.

| Operation                        | Seconds | Peak RSS KiB |
| -------------------------------- | ------- | ------------ |
| Adopt and migrate private copy   | 1.68    | 36,128       |
| Verified production-copy backup  | 1.27    | 35,656       |
| Backup inspect                   | 0.49    | 31,116       |
| Backup verify plus current ledger| 0.50    | 30,720       |
| Restore and internal verification| 1.66    | 38,816       |
| Separate restored library verify | 0.44    | 30,348       |
| Rebuild restored eligible index  | 0.79    | 34,912       |
| Verify restored index            | 0.27    | 26,820       |
| WAL checkpoint                   | 0.01    | 18,792       |
| SQLite optimize                  | 0.05    | 22,120       |
| Verified vacuum, private copy    | 1.13    | 38,220       |
| Synthetic backup                 | 0.12    | 29,220       |
| Synthetic withdrawal             | 0.05    | 19,592       |
| Synthetic purge inventory        | 0.01    | 19,760       |

The final backup used 43,580,104 file bytes, including a 40,357,888-byte database and 3,214,967 artifact bytes. The restored database was 40,357,888 bytes before compaction. The vacuumed qualification copy was 35,278,848 bytes. The synthetic database was 1,597,440 bytes. The restored index held 6,286 eligible projections during the provider refresh hold. FTS shadow storage was 659,456 original, 499,712 normalized and 20,480 editorial bytes. Preserve free space for a complete temporary package or restore. Vacuum estimates reserve up to twice the database size. No synthetic physical purge duration exists.

## Reader measurements

The same-content M5b and M6a private copies each had all three local editions readable. Each single-route case used 24 loopback requests. The mixed sample used 36 requests across six routes and four workers. Timings are sample observations while the broader local qualification was running.

| Library                                  | Verse p95 ms | Lexical p95 ms | Mixed p95 ms | Requests/s |
| ---------------------------------------- | ------------ | -------------- | ------------ | ---------- |
| M5b same-inventory baseline               | 12.61        | 109.32         | 341.90       | 20.29      |
| M6a same-inventory migration copy         | 11.19        | 110.43         | 338.81       | 20.67      |
| M6a restore with provider refresh pending | 50.37        | 111.06         | 335.92       | 17.79      |

The same-inventory samples showed similar ordinary search and reader timings. The restored verse route was slower with the provider refresh pending. The mixed 300 ms objective remains open and these samples are insufficient to draw broader capacity conclusions.

## Native and cross-build outputs

| CGO-free target | Bytes      | Result |
| --------------- | ---------- | ------ |
| Linux/amd64     | 24,328,678 | Built and ran natively |
| Linux/arm64     | 22,831,076 | Cross-compiled |
| FreeBSD/amd64   | 23,826,827 | Cross-compiled |
| FreeBSD/arm64   | 22,315,065 | Cross-compiled |

Native FreeBSD and hosted CI were not executed. The native Linux routine, maintenance and HTTP trials used no application provider requests. All three final loopback servers shut down cleanly on SIGTERM.

The example backup script created and registered a verified package on the private production copy. The schedule examples neither install nor execute a scheduled job.

## Executed checks

- `CGO_ENABLED=0 go test -count=1 ./...` passed, including the earlier corpus, permissions, citation, dossier and SQLite suites. The store and web packages reported 34.927 s and 13.101 s.
- `go test -race -count=1 -timeout 20m ./...` passed all packages. The store and web packages reported 780.271 s and 289.331 s.
- A targeted race run passed the operational store and terminal suites in 20.716 s and 4.225 s.
- `go vet ./...`, `go mod verify`, formatting, `git diff --check` and the POSIX script syntax check passed. Migration 001–007 checksums, the dependency pins and the source manifest matched HEAD.
- `FuzzOperationsLedger` passed with 4,764 executions after replaying 61 seeds in the final bounded run. `govulncheck -test ./...` reported no vulnerabilities.
