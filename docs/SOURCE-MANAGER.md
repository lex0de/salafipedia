# Source Manager

The Source Manager runs at the terminal and uses the current registry snapshot, local approvals and independent withdrawal ledger. It separates discovery, rights, acquisition, structural validation, review, publication and current readability. The ordinary web server remains read-only.

```sh
./bin/salafipedia sources manage
./bin/salafipedia sources inventory --corpus book --language en
./bin/salafipedia sources inventory --author 'Ibn Taymiyyah' --work al-aqidah-al-wasitiyyah
./bin/salafipedia sources inventory --source openiti-usul-jk006872 --json
```

The menu browses by corpus, scholar, work and language. `inspect` shows the selected edition, rights, evidence, current provider prerequisites and outstanding decisions. A counterpart entry identifies a work-level lead. Refer to the edition statement for its role and coverage. [Coverage matrix](CORPUS-COVERAGE.md)

## Register a new edition

```sh
umask 077
./bin/salafipedia sources propose \
	--output "$HOME/.local/share/salafipedia-private-editions.json" --timeout 2m
./bin/salafipedia sources inventory \
	--manifest "$HOME/.local/share/salafipedia-private-editions.json"
```

Enter the work and exact edition identifiers, titles, original author, publisher, language, translation and editing credits, provenance, version and coverage. Leave the local file prompt blank for a metadata-only proposal. Structured book proposals can inspect a local book JSONL or an exact OpenITI file and calculate its size, checksum, sections and record inventory. The file stays where it is until acquisition. An English book submitted for structure inspection needs an identified translator and its own edition ID.

Rights have six independent decisions. Leave a decision blank for `unknown`. To record an affirmative decision, identify the holder and edition-specific evidence, describe the authorized scope, and record attribution, conditions, updates and withdrawals. When the evidence is correspondence, keep the original in a private archive and enter an archive reference. The field for your interpretation is distinct from the evidence reference. Use this workflow only when the library can meet the applicable obligations. For a term requiring automated expiry, a monitoring interval, an unverifiable transformation or irreversible purge, leave the affected permission unknown until that condition is supported and reviewed.

The proposal validates the entire replacement snapshot, preserves its previous source specifications, increments the revision and requires confirmation before creating a new private file. Duplicate sources or editions and an existing output path are rejected. Review the proposal, back up the stopped library and run `migrate` with the proposed `--manifest` when ready. Pass that same path on later commands. Installation changes source registration. It leaves reviewing and publishing to the exact-artifact workflow. [Production procedure](PRODUCTION-LIBRARY.md)

## Stage, inspect and publish

- `acquire` takes exact source IDs. `local` takes an authorized file. `sources acquire --from` stages a retained batch using the documented names. Use `--dry-run` to validate without producing a run eligible for approval. It can retain a private original and report. [Acquisition examples](SOURCE-ACQUISITION.md)
- `queue` or `sources review-batch` summarizes each pending stage, shows the exact report and identifies counterpart candidates. `review` opens the existing guided preview and qualified review. Choose an actual reviewer and authorize each report separately. [Editorial review](EDITORIAL-REVIEW.md)
- `publish` or `sources publish-batch` previews eligible exact approvals, changed inventories, active and proposed releases, provider prerequisites and source conditions. Independent editions commit separately. The final summary reports each outcome. A batch cannot approve a pending report.
- `updates` requests an operator-confirmed provider check for Tanzil or Hilali-Khan. OpenITI imports already pin an immutable commit. Compare potential newer releases with provider documentation and prepare a candidate separately. The QuranEnc 24-hour safeguard is unchanged.

The batch commands accept up to 16 unique IDs and 512 MiB of pinned originals per batch. Omit unwanted sources from the selection. For a scripted operation, `--confirm` names the exact eligible IDs in the displayed order. A blocked or failed entry produces a nonzero batch result even if an independent entry succeeded. Inspect results before retrying. The terminal and JSON paths use the same gates. A separate browser administrator was considered. The terminal workflow covers M7a without adding sessions or write endpoints.
