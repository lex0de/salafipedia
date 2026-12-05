> Legacy technical reference carried forward from Salafipedia. Historical measurements and private archive paths below are not new Shiapedia qualification claims. See [Shiapedia validation](VALIDATION.md) and [conversion](CONVERSION.md) for current results and commands. The original version is preserved under `legacy-salafipedia/`.

# Operational qualification

## M6b production and recovery evidence

The canonical production installation and the owner's existing recovery drill were inspected read-only at schema 008. Both held 6,236 Tanzil records, 6,236 Hilali-Khan records, 50 Wasitiyyah reading units, 22 external entries including 12 IslamQA language records, and zero dossiers. Both had an applicable provider stamp and zero restoration holds at inspection. Publication and provider readability are separate checks.

The production SQLite file remained 40,357,888 bytes and SHA-256 `f1e7fef009b06268361508f9c0701e50cc5efddf596c9863759fcf732ec58927` before and after qualification. Seven file hashes matched, covering that database, the current independent withdrawal ledger, backup registration inventory, first backup manifest and all three production artifacts. The artifact digests in the M6a record below remain current. The retained M2 and M4a review database hashes and the M4b Osoul PDF hash also matched their earlier records. The ledger's private checkpoint is kept outside this repository.

The first registered M6a package verified under a private copy of the independent ledger and its installed checkpoint. The supported `restore` command created a new private production copy. Its independent `verify` and index checks passed. Exact comparisons in both directions across 22 tables confirmed 13,241 original passages, 12,522 document versions and citations, all three artifacts, import reports, approvals and admissions, both registry snapshots, rights grants, external entries, the prior provider stamp and the dossier inventory. Hash verification also passed for all restored artifacts. The copied translation remained published and had a fresh-verification hold. No online check was made for this copy. Loopback routes exercised Quran, the Wasitiyyah historical citation, Evidence Finder, factual IslamQA entries and the empty Refutation Library.

The Linux native script also created and verified a new synthetic backup, withdrew an English book source, rejected the older trusted head, restored with the current checkpoint, replayed recovery, verified the index and read the remaining Arabic document over loopback. SIGTERM stopped the test service cleanly. Dedicated checks exercised abrupt-process WAL recovery, per-connection PRAGMAs, FTS5, Unicode and cancellation. Other synthetic operations covered interrupted withdrawal, access to historical releases, release rollback, lock contention, path substitution, corrupt packages and SQLite `SQLITE_FULL` from a configured page limit. The page limit simulates storage exhaustion. Filesystem power-loss durability remains unqualified. [Native procedure](FREEBSD-QUALIFICATION.md)

The final Linux executable made a new 43,580,032-byte format-1 backup of the private production copy and restored it into another unused directory. One local sample measured backup at 1.09 s, inspection and verification at 0.43 s each, restore at 1.61 s and independent library verification at 0.46 s. Peak RSS was 35,216 KiB for backup and 37,660 KiB for restore. Index rebuild and verification took 0.86 s and 0.29 s. The 22 original-data comparisons still matched after rebuilding. The test rejected an existing destination, missing backup, missing ledger and malformed checkpoint without activating a directory. These are single operational samples taken while the native suite ran.

### Security and accessibility

- Medium, operator-local storage policy. `Store.Maintain` now checks current source and ledger storage grants before `VACUUM` can write a temporary full database. The regression denies a copy after a synthetic retention withdrawal. `VACUUM` remains a space-maintenance operation. [Purge scope](PURGE-VALIDATION.md)
- Low, operator-local file substitution. `Open` and `OpenStoppedArchive` reject multiply linked database and lock files. Nonblocking, no-follow opens reject nonregular maintenance or artifact files without waiting on a FIFO writer. Native tests exercise hard links, symlinks, a FIFO and shared readers excluding a maintenance writer. Existing rooted backup extraction and artifact integrity checks remain in use.
- Restore refused a username supplied as `--head` and explained how to retrieve the independently recorded SHA-256 checkpoint. Synthetic ledger checks distinguish stale revisions, different lineage and wrong current heads. Real restore still requires the operator's independent checkpoint.
- Firefox 161 at 1280 and 390 CSS pixels verified original Arabic combining marks, RTL and LTR, mixed citation isolation, visible keyboard focus, filters, highlights, an unavailable translation, empty states and synthetic dossier printing. At 200% layout zoom, the long branding label initially forced a horizontal scroll. The existing header now wraps at both widths. Quran and dossier checks repeated successfully on the final executable.

The application security pass also reviewed bounded request and query handling, SQL binding and FTS compilation, template escaping, no-store HTML and media policies, untrusted import metadata, rooted package validation, ledger replay, immutable source readers, dossier privacy, current rights and provider expiry. These paths retain their existing controls. Audit evidence comes from the local code and regression suite.

Retained offline format evidence passed separately. All 6,236 Tanzil XML/TXT records matched by explicit key, 12 Hilali-Khan CSV/API comparisons matched text and notes, and the Wasitiyyah parser confirmed 50 reading units, six sections, one digital volume and 46 page markers. No source files were reacquired.

### Executed checks and outstanding evidence

- `./scripts/qualify-native.sh` passed on Linux/amd64. Its CGO-free full suite, dedicated SQLite suite, focused operational tests, CGO-enabled race suite and native terminal and HTTP exercise all completed. The race store suite took 946.203 s and web suite took 306.130 s. A final targeted web race check also passed in 330.156 s. The synthetic server returned success and exited cleanly.
- Final `gofmt`, `go vet ./...`, `go mod verify`, CGO-free `go test`, POSIX shell syntax and `git diff --check` passed. The dependency pins, source manifest and all eight migration files matched the baseline. `govulncheck -test ./...` found no vulnerabilities.
- Bounded fuzzing passed for `FuzzCompile` with 11,145 executions, `FuzzOperationsLedger` with 3,075, `FuzzAuthoring` with 18,910 and `FuzzQuranParsers` with 67,555. The default unit runs omit opt-in artifact comparisons and measured workloads, which were run separately with private files. The WAL writer helper ran as a subprocess of its parent recovery test.
- Native FreeBSD was unavailable and Linux/arm64 was cross-built only. Hosted Actions, physical purge and power-loss behavior remain unqualified. No public deployment or third-party service was exercised.

See the [performance record](PERFORMANCE.md) for repeatable HTTP and SQL measurements and the [release record](RELEASE-READINESS.md) for exact executable sizes, digests and outstanding platform gates.

## M6a operational qualification

## Production preservation

The live production directory was inspected read-only at schema 007 and registry revision 7. The original `library.sqlite` remained 40,316,928 bytes and SHA-256 `cebf80649aef7d9f84e28b3ebb9b7928fbdde50b73040cf150bd48df85b66733` before and after these operations. No production withdrawal, purge, re-import, schema migration, provider request or approval occurred. The original M2 and M4a review library database digests and the Osoul Center PDF and inspection report matched earlier recorded values. The Wasitiyyah, Tanzil and Hilali-Khan artifact files retained the exact digests below in the original, migrated snapshot and restored library.

| Artifact              | SHA-256                                                            |
| --------------------- | ------------------------------------------------------------------ |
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

| Operation                         | Seconds | Peak RSS KiB |
| --------------------------------- | ------- | ------------ |
| Adopt and migrate private copy    | 1.68    | 36,128       |
| Verified production-copy backup   | 1.27    | 35,656       |
| Backup inspect                    | 0.49    | 31,116       |
| Backup verify plus current ledger | 0.50    | 30,720       |
| Restore and internal verification | 1.66    | 38,816       |
| Separate restored library verify  | 0.44    | 30,348       |
| Rebuild restored eligible index   | 0.79    | 34,912       |
| Verify restored index             | 0.27    | 26,820       |
| WAL checkpoint                    | 0.01    | 18,792       |
| SQLite optimize                   | 0.05    | 22,120       |
| Verified vacuum, private copy     | 1.13    | 38,220       |
| Synthetic backup                  | 0.12    | 29,220       |
| Synthetic withdrawal              | 0.05    | 19,592       |
| Synthetic purge inventory         | 0.01    | 19,760       |

The final backup used 43,580,104 file bytes, including a 40,357,888-byte database and 3,214,967 artifact bytes. The restored database was 40,357,888 bytes before compaction. The vacuumed qualification copy was 35,278,848 bytes. The synthetic database was 1,597,440 bytes. The restored index held 6,286 eligible projections during the provider refresh hold. FTS shadow storage was 659,456 original, 499,712 normalized and 20,480 editorial bytes. Preserve free space for a complete temporary package or restore. Vacuum estimates reserve up to twice the database size. No synthetic physical purge duration exists.

## Reader measurements

The same-content M5b and M6a private copies each had all three local editions readable. Each single-route case used 24 loopback requests. The mixed sample used 36 requests across six routes and four workers. Timings are sample observations while the broader local qualification was running.

| Library                                   | Verse p95 ms | Lexical p95 ms | Mixed p95 ms | Requests/s |
| ----------------------------------------- | ------------ | -------------- | ------------ | ---------- |
| M5b same-inventory baseline               | 12.61        | 109.32         | 341.90       | 20.29      |
| M6a same-inventory migration copy         | 11.19        | 110.43         | 338.81       | 20.67      |
| M6a restore with provider refresh pending | 50.37        | 111.06         | 335.92       | 17.79      |

The same-inventory samples showed similar ordinary search and reader timings. The restored verse route was slower with the provider refresh pending. The mixed 300 ms objective remains open and these samples are insufficient to draw broader capacity conclusions.

## Native and cross-build outputs

| CGO-free target | Bytes      | Result                 |
| --------------- | ---------- | ---------------------- |
| Linux/amd64     | 24,328,678 | Built and ran natively |
| Linux/arm64     | 22,831,076 | Cross-compiled         |
| FreeBSD/amd64   | 23,826,827 | Cross-compiled         |
| FreeBSD/arm64   | 22,315,065 | Cross-compiled         |

Native FreeBSD and hosted CI were not executed. The native Linux routine, maintenance and HTTP trials used no application provider requests. All three final loopback servers shut down cleanly on SIGTERM.

The example backup script created and registered a verified package on the private production copy. The schedule examples neither install nor execute a scheduled job.

## Executed checks

- `CGO_ENABLED=0 go test -count=1 ./...` passed, including the earlier corpus, permissions, citation, dossier and SQLite suites. The store and web packages reported 34.927 s and 13.101 s.
- `go test -race -count=1 -timeout 20m ./...` passed all packages. The store and web packages reported 780.271 s and 289.331 s.
- A targeted race run passed the operational store and terminal suites in 20.716 s and 4.225 s.
- `go vet ./...`, `go mod verify`, formatting, `git diff --check` and the POSIX script syntax check passed. Migration 001–007 checksums, the dependency pins and the source manifest matched HEAD.
- `FuzzOperationsLedger` passed with 4,764 executions after replaying 61 seeds in the final bounded run. `govulncheck -test ./...` reported no vulnerabilities.
