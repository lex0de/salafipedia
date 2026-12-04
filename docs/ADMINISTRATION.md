# Content administration

The commands operate on the configured data directory and registry. Set `SALAFIPEDIA_DATA_DIR` or use `--data-dir`. On this installation use [the quick start](QUICK-START.md) for the canonical production path. Inspection of source permissions works offline before initialization. The library status command can inspect the installed snapshot and reports if an explicit registry update is pending. Mutation, review, preview and source checks require the appropriate private maintenance lock.

Start with `./bin/salafipedia sources manage` to browse edition coverage, inspect permissions, propose a new manifest and start explicit local or network staging. For multiple reviewed editions, `sources publish-batch` shows the exact eligible selections and their activation differences. Each edition keeps its individual approval and publication record. [Source Manager commands](SOURCE-MANAGER.md)

| Command                       | Purpose |
| ----------------------------- | ------- |
| `status`, `library status`   | Show the schema, installed registry, mode, readable and published counts, retained import artifacts, pending and failed runs, source restrictions and recorded provider checks |
| `library init`               | Initialize an unused destination. Recover whole libraries with verified `restore`.                          |
| `library import-artifact`    | Select a retained pinned artifact by source ID from a stopped archive |
| `library transfer-review`    | Verify and record reuse of a prior authorized review after explicit destination authorization |
| `review`                     | Choose a run and an action by number, source or exact run ID |
| `review list`, `review show` | Queue state, exact report, edition metadata, locator and checks |
| `review inspect`             | Page through privately authorized records, or select one with `--record` or `--position` |
| `review approve`             | Revalidate, collect actual review and publication attestations, bind the displayed report |
| `review approve-fidelity`   | Inspect and acknowledge the pinned digital fidelity evidence for an eligible official artifact |
| `review publish`             | Verify eligibility and require confirmation before using atomic promotion |
| `sources status`, `sources pending`, `sources inspect` | Inspect the six independent manifest permissions, evidence and blockers |
| `sources refresh`           | Operator-initiated provider check with `--source` and `--online` |

Commands with a selected source or exact run can be used noninteractively. Use `--json` for structured output. For scripted review approval, supply `--reviewer` with the actual reviewer's name, `--attest-reviewed` and `--authorize-publication`. For scripted publication, supply `--authorize-publication` for an already approved edition. A scripted review transfer takes the actual operator authorizing reuse under `--reviewer`, together with `--authorize-publication`. Those flags are attestations by the operator. Test and automation scripts must not assert a review on a person's behalf. Use the low-level commands in [INGESTION.md](INGESTION.md) when the operator needs to specify an exact saved report digest explicitly.

An unanswered prompt, EOF or a declined confirmation records no approval or publication. When transfer supplies a previously absent artifact, the staged run remains private for subsequent review. The CLI explains that state. Private preview requires matching granted source and edition storage and display, and an affirmative component decision. The preview checks the retained run and opens one record at a time. It has no bulk export and the public application cannot access it. In a composite record, preview shows only independently eligible components from the selected edition's source. Use the verified source directly to compare other components.

Publication checks the exact approval, current source, applicable edition ownership, artifact identity, parser output and provider check. It reports the committed release and verification outcome. If the post-publication verification fails, consult `library status` before any retry. A committed release is still a committed release.

## Choose the review category

Use `review approve-fidelity` for a pinned official artifact when the application identifies an eligible fidelity basis. It revalidates the exact artifact and staging records. Read the report, enter your name, type `acknowledge` if you inspected the evidence and warnings, and type `authorize` if you authorize the edition's publication. This category is interactive. Existing approvals need no new attestation.

Use `review approve` for qualified editorial review, including unclear attribution, substantive transformations, OCR, doubtful correspondence or interpretation. The reviewer confirms `reviewed` and `authorize` after doing the applicable work. Both commands bind the exact report and require the same applicable rights. Activation remains a distinct `review publish` decision. [Evidence, eligibility and review boundaries](EDITORIAL-REVIEW.md)

## Research dossiers

Use `dossiers template`, `dossiers create` and `dossiers revise` to prepare private revisions. Use `dossiers pick` or interactive `dossiers add-evidence` to choose exact local or external sources. `dossiers list` distinguishes the latest working revision from the active publication. For a selected slug, `dossiers show`, `dossiers export` and `dossiers validate` inspect the revision, produce portable metadata and check dependencies.

`dossiers submit` records a review request. `dossiers review` records a named qualified decision and substantive findings. `dossiers publish` and `dossiers withdraw` require separate named operator confirmation. Stop serving for dossier writes. The workflow retains all previous records. [Portable format](DOSSIER-AUTHORING.md) · [Review decisions](DOSSIER-REVIEW.md)


## Operational actions

`library status` includes a fresh database quick check, active edition readability, provider freshness, index status, backup inventory and ledger diagnostics. If an unresolved withdrawal prevents opening, use `maintenance status` or inspect the trusted ledger directly. Use the stopped-library workflow for [backup and restore](BACKUP.md), [withdrawal and retention](WITHDRAWAL.md) and [index and release maintenance](MAINTENANCE.md). Operational authorization records the actual operator and requires an exact confirmation independently of source and dossier reviews.

## M6b operator diagnostics

`restore`, `backup verify` with a trusted checkpoint and `maintenance recover` distinguish an invalid SHA-256 head from a stale or mismatched checkpoint. Supply the latest independent operator record. The application's ledger display is available for inspection and does not supply an automatic default for recovery. A stopped and verified production library remains the starting point for routine snapshots. [Successful and failed recovery examples](RESTORE.md)
