> Legacy technical reference carried forward from Salafipedia. Historical measurements and private archive paths below are not new Shiapedia qualification claims. See [Shiapedia validation](VALIDATION.md) and [conversion](CONVERSION.md) for current results and commands. The original version is preserved under `legacy-salafipedia/`.

# Review and publish a dossier

Dossiers require qualified editorial review even when every cited edition passed digital-fidelity review. The operator reviews the dossier's own framing and associations. Existing source approvals and their digests remain independent.

## Inspect the exact revision

From the repository root, select the library containing the draft:

```sh
export SHIAPEDIA_DATA_DIR="$HOME/.local/share/salafipedia-dossier-review"
./bin/shiapedia dossiers list
./bin/shiapedia dossiers show --id tawhid-terminology
./bin/shiapedia dossiers validate --id tawhid-terminology
```

The terminal displays editorial framing, evidence ties and reasons, permitted originals, source notices, permissions and version-bound context paths. `show --revision 1` can inspect an earlier revision. The selected version's complete permitted source record is available in the terminal up to the documented bound and through its stable reader. For a named publication decision, review the cited passages in their full relevant context and confirm the editorial fields contain no copied source bodies.

Assess accurate attribution of the actual argument, identity and language of the source, material limits and qualifications, the evidence's relationship to the claim, exact excerpt boundaries, and which known interpretations or counterpositions remain outside the available coverage. Include substantive findings for the record. If the dossier needs changes, choose `changes-requested` and record them.

## Record an actual review

```sh
./bin/shiapedia dossiers submit --id tawhid-terminology
./bin/shiapedia dossiers review --id tawhid-terminology
```

Submission checks structure, exact targets, active edition context and applicable permissions. It records an awaiting-review event. At review, select `reviewed` or `changes-requested`, type `qualified` only after performing the applicable review, and supply your actual name and findings. The application binds your decision to the displayed digest. Empty input, cancellation or any changed revision leaves the attempted decision unrecorded. Revising creates a fresh draft. Historical findings remain tied to their original revision.

## Authorize publication separately

```sh
./bin/shiapedia dossiers publish --id tawhid-terminology
```

An actual authorizing operator confirms the displayed exact revision using `publish`. Publication checks current dependencies and the existing qualified review. It updates the catalogue and editorial search index atomically. Prior active versions remain available as superseded revisions unless the dossier is withdrawn.

Use `./bin/shiapedia dossiers withdraw --id tawhid-terminology` to record withdrawal of the current dossier. Record your actual name and reason, then confirm `withdraw`. This suppresses previously published revisions and public search entries. The private ledger, original review and original source editions are retained.

When a cited edition, source permission, exact external record or QuranEnc check changes, the reader rechecks the original dependency and marks the dossier for review as appropriate. Use a new revision and qualified review before substituting or re-attesting a changed source dependency. A temporarily expired QuranEnc check suppresses its quotations and dependency matches immediately. A matching valid check can restore readability for the same exact version. Refresh remains an explicit operator action.

Write commands use the established maintenance lock. Stop serving the selected library before mutation. Read-only dossier inspection and source reading can run together. [Administration](ADMINISTRATION.md) · [Quick start](QUICK-START.md)
