# Content administration

The commands operate on the configured data directory and registry. Set `SALAFIPEDIA_DATA_DIR` or use `--data-dir`. On this installation use [the quick start](QUICK-START.md) for the canonical production path. Inspection of source permissions works offline before initialization. The library status command can inspect the installed snapshot and reports if an explicit registry update is pending. Mutation, review, preview and source checks require the appropriate private maintenance lock.

| Command                       | Purpose |
| ----------------------------- | ------- |
| `status`, `library status`   | Show the schema, installed registry, mode, readable and published counts, retained import artifacts, pending and failed runs, source restrictions and recorded provider checks |
| `library init`               | Initialize an unused destination, optionally from a stopped production archive with `--from` |
| `library import-artifact`    | Select a retained pinned artifact by source ID from a stopped archive |
| `library transfer-review`    | Verify and record reuse of a prior authorized review after explicit destination authorization |
| `review`                     | Choose a run and an action by number, source or exact run ID |
| `review list`, `review show` | Queue state, exact report, edition metadata, locator and checks |
| `review inspect`             | Page through privately authorized records, or select one with `--record` or `--position` |
| `review approve`             | Revalidate, collect actual review and publication attestations, bind the displayed report |
| `review publish`             | Verify eligibility and require confirmation before using atomic promotion |
| `sources status`, `sources pending`, `sources inspect` | Inspect the six independent manifest permissions, evidence and blockers |
| `sources refresh`           | Operator-initiated provider check with `--source` and `--online` |

Commands with a selected source or exact run can be used noninteractively. Use `--json` for structured output. For scripted review approval, supply `--reviewer` with the actual reviewer's name, `--attest-reviewed` and `--authorize-publication`. For scripted publication, supply `--authorize-publication` for an already approved edition. A scripted review transfer takes the actual operator authorizing reuse under `--reviewer`, together with `--authorize-publication`. Those flags are attestations by the operator. Test and automation scripts must not assert a review on a person's behalf. Use the low-level commands in [INGESTION.md](INGESTION.md) when the operator needs to specify an exact saved report digest explicitly.

An unanswered prompt, EOF or a declined confirmation records no approval or publication. When transfer supplies a previously absent artifact, the staged run remains private for subsequent review. The CLI explains that state. Private preview requires matching granted source and edition storage and display, and an affirmative component decision. The preview checks the retained run and opens one record at a time. It has no bulk export and the public application cannot access it. In a composite record, preview shows only independently eligible components from the selected edition's source. Use the verified source directly to compare other components.

Publication checks the exact approval, current source, applicable edition ownership, artifact identity, parser output and provider check. It reports the committed release and verification outcome. If the post-publication verification fails, consult `library status` before any retry. A committed release is still a committed release.

## Proposed refinement for official editions

The existing editorial policy continues to govern the project. This proposal needs an explicit owner policy decision before changing required review.

| Check | Suitable evidence |
| ----- | ----------------- |
| Underlying religious authority | Identify the recognized source and what the edition claims. The operator does not independently authenticate scripture or create a translation. |
| Edition provenance and rights | Official publisher identifier, version, direct export, notice and affirmative use decisions. An operator checks publisher and licence scope. |
| Acquisition and fidelity | Reproducible artifact and report hashes, exact UTF-8 bytes, stable verse keys, inventory, openings, notes and official-export comparison can establish technical fidelity. |
| Structured output | Automated counts and key matching distinguish integrity from content decisions. The operator checks warnings and signs for what was actually checked. |
| Ambiguity | A qualified reviewer resolves unexplained wording changes, editorial insertions, mismatched attribution, altered layout affecting meaning and unverified translations or transliterations. |
| Publication | The owner affirmatively authorizes the exact edition in the destination, including its use conditions and applicable expiry. |

For a pinned, unchanged Tanzil or QuranEnc official export, a proposed proportionate review would rely on reproducible technical comparisons for unchanged material, confirm provenance and notices, and require scholarly review only for unresolved ambiguity or substantive transformation. The owner still decides whether to activate the edition. Structural validation alone does not constitute an editorial attestation. Recorded approvals remain evidence specific to their exact reports. The application currently continues to require the existing actual-review and authorization gates.
