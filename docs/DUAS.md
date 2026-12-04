> Legacy technical reference carried forward from Salafipedia. Historical measurements and private archive paths below are not new Shiapedia qualification claims. See [Shiapedia validation](VALIDATION.md) and [conversion](CONVERSION.md) for current results and commands. The original version is preserved under `legacy-salafipedia/`.

# Duas and daily adhkar

The collection catalogue at `/duas` identifies Hisn al-Muslim by Sa'id ibn Ali ibn Wahf al-Qahtani. Each admitted edition has its own language, revision, source and local record count. The default installation has zero admitted editions. Conditional counts, virtues, variants, grades and explanatory notes appear only when supplied and permitted.

## Try the reader

```sh
CGO_ENABLED=0 go build -trimpath -o bin/shiapedia ./cmd/shiapedia
demo=$(mktemp -d)
./bin/shiapedia migrate --data-dir "$demo"
./bin/shiapedia dev dua-fixtures --data-dir "$demo" --confirm-synthetic
./bin/shiapedia verify --data-dir "$demo"
./bin/shiapedia serve --data-dir "$demo"
```

Open `http://127.0.0.1:8080/duas`. The development command creates five invented catalogue cards in each of three editions. Their resemblance to an annotated source is structural. All examples concern cards and labels. Real data and retained staging databases belong in separate directories.

Use the collection page, then an edition and its original chapter. Daily pages are `/adhkar/morning`, `/adhkar/evening`, `/adhkar/waking`, `/adhkar/sleeping` and `/adhkar/after-salah`. A permitted source classification determines membership in a routine. A reviewed mapping can supply other admitted language readings for that record. Other visible source and editorial categories are reachable at `/duas/topics/{topic}`. Each instruction retains its original wording, context and reference. An optional on-page counter starts at zero and resets on request or navigation; it records no personal history. A missing instruction produces no counter.

Individual readers use `/duas/hisn-al-muslim/{edition}/{document}?version={version}`. Chapter pages use `/duas/hisn-al-muslim/{edition}/chapters/{chapter}`. Explicitly reviewed mappings connect separate language editions. Each edition retains its own number, credit and citation. Reading modes are `combined`, `arabic` and `english`, with four text sizes. Server-rendered reading and manual citation copying work offline without JavaScript. The print link requests the whole selected chapter or routine; the server checks export permissions before rendering. A 16 MiB reading-response text budget bounds large selections.

Global search accepts `corpus=dua`, `collection`, `edition`, `language`, `chapter` and `context`. Passage labels distinguish the matched body, transliteration, original reference, note, supplied chapter title or context. The context passage records whether a category came from the source or editorial navigation. Exact mode requires the original wording. A missing or restricted component produces no snippet.

## Local edition contract

Use UTF-8 JSON Lines, one header followed by one original record per line. Parser `dua-jsonl-v1` uses the shared streaming, hashing and duplicate-key checks. See the [synthetic two-line example](../internal/ingest/dua/testdata/synthetic.jsonl) and [development fixture](../internal/ingest/dua/fixture.go) for annotated cases.

- Header fields are `format=salafipedia-dua-jsonl-v1`, `collection_id=hisn-al-muslim`, `edition_id`, `language`, `version` and ordered `sections`. A chapter has a unique stable ID, kind `chapter`, a one-based position, at least one original Arabic or English title and optional numbering. Chapter IDs and record IDs are separate inventories.
- A record supplies `id`, one-based source `position`, `chapter`, `attribution_kind` and ordered `passages`. Optional `numbers` hold original textual scheme/value pairs; without a supplied number the genuine source ID serves as locator. Optional `url` is HTTPS. Attribution values are `quranic`, `prophetic`, `transmitted`, `compiler`, `editorial` and `unknown`.
- The first passage is exactly one edition body, with `role` of `arabic`, `translation` or `transliteration` respectively for `ar`, `en` or `ar-Latn`. Each passage supplies exact `text`, `language`, `source_id` and all six permissions. Acquisition/storage must be affirmative for every component. Body indexing/display are required for this publication contract. Index, display and export for additional components may be denied or unknown. One artifact describes one source edition.
- Additional roles are `note`, `virtue`, `grade`, `reference`, `chapter-title`, `context` and `repetition`. An indexed chapter-title passage must equal a title in that record's identified source chapter. A virtue supplies its original `reference`; a grade identifies `scholar`, `work`, `reference`, `revision` and `verification`. Keep uncredited source prose as a note. No automated authentication occurs.
- A context passage carries `dua.topic`, `dua.origin` of `source` or `editorial`, and `dua.reference`. Separate context passages may classify the same record. Include exact original wording in `text`. Daily classification and repetition scopes are independent.
- Repetition evidence supplies `dua.topic`, `context`, `reference` and `count_kind` inside the `dua` object. An exact count requires positive integer `minimum` only. An inclusive range supplies positive `minimum` and larger `maximum`. Conditional instructions preserve the full condition in the original wording; no numeric target is inferred. Omit the passage entirely if the source prescribes no count.
- A reference passage preserves the exact printed citation and a `dua.state` of `verified-local`, `verified-external`, `unresolved`, `ambiguous` or `not-admitted`. Local verification requires an exact target version, resolver `locator` and evidence in `reference`. External verification requires an approved HTTPS target and evidence. An unavailable target retains its bibliographic text. A version-specific citation never redirects to a replacement release.
- An optional `relations` array on an English or Latin record identifies an exact Arabic `target_version`, kind `translation` or `transliteration`, explicit `evidence` and `verified:true`. Publish the reviewed Arabic target before staging dependent mappings. Shared numbers or array positions do not establish identity.
- Caps include 1 MiB per line, 256 KiB per passage, 5,000 chapters, 100,000 records, 128 passages and 64 mappings per record. Choose a smaller artifact limit suited to the exact source. The 256 MiB ceiling remains in place.

## Qualify and publish a legitimate edition

First obtain a permitted publisher export and retain the original privately. The registry entry is one exact source and edition. Use a private copy of `sources/manifest.json`, update the registry revision, keep `enabled:false`, and set conditional status. Record the publisher, contributor credits, source URL, acquisition/storage evidence, applicable capability decisions and independent chapter/record inventory evidence. The corresponding edition record must identify its language and actual translator where applicable.

Add `dua_ingestion` with collection/edition IDs, language, format, version, artifact SHA-256 and byte count, bounded `max_bytes`, `expected_records`, `expected_chapters`, `inventory_sha256`, `chapter_inventory_sha256`, `inventory_evidence`, `conventions`, required `notice`, `coverage` of partial or complete, and `acquisition_qualified:true`. For Latin also set `transliteration_credit` to the responsible person or editorial body. The acquisition section pins that same SHA-256, parser `dua-jsonl-v1` and local-file acquisition with network disabled. Inventory hashes are SHA-256 over independently verified ordered UTF-8 IDs, each followed by LF, including the last. Preserve the actual edition's coverage, even when it differs from another edition.

```sh
export SHIAPEDIA_DATA_DIR=/private/path/to/production-library
manifest=/private/path/to/qualified-manifest.json
artifact=/private/path/to/authorized-edition.jsonl
source_id=YOUR_QUALIFIED_SOURCE_ID
./bin/shiapedia migrate --manifest "$manifest"
./bin/shiapedia import --source "$source_id" --file "$artifact" --dry-run --manifest "$manifest"
./bin/shiapedia import --source "$source_id" --file "$artifact" --manifest "$manifest"
./bin/shiapedia import list --manifest "$manifest"
# Set RUN from the staged import, not its dry run.
./bin/shiapedia import report --run "$RUN" --manifest "$manifest" > "$RUN.report.json"
sha256sum "$RUN.report.json"
./bin/shiapedia import revalidate --run "$RUN" --manifest "$manifest"
# Only after actual review of the exact evidence and publication authority:
./bin/shiapedia import approve --run "$RUN" --report-sha256 "$REPORT_SHA256" --reviewer "$REVIEWER" --attest-reviewed --authorize-publication --manifest "$manifest"
./bin/shiapedia import promote --run "$RUN" --manifest "$manifest"
./bin/shiapedia verify --manifest "$manifest"
```

Use a private directory and `umask 077` when writing reports. Add `--timeout 5m` for a larger edition. Unchanged imports reuse their run. Updated records are compared by upstream ID and canonical original-record hash; a change to notes, instructions or mappings counts as a changed record. Review the original artifact and diff before activating the new revision.

For a previously unresolved citation, a reviewer may append a local resolution after the referenced edition is published. The ordinal is the zero-based original passage index. The target must match the supplied Quran ayah or an exact hadith report reference, with explicit edition and numbering scheme where applicable. This reviews one relationship and retains previous review history without changing the source text or reapproving its entire release.

```sh
./bin/shiapedia dua resolve --record-version "$DUA_VERSION" --ordinal "$ORDINAL" \
	--target-version "$TARGET_VERSION" --locator "$VERIFIED_LOCATOR" \
	--evidence "$REFERENCE_EVIDENCE" --reviewer "$REVIEWER" --attest-reviewed --manifest "$manifest"
```

## Native FreeBSD check

On an authorized unprivileged FreeBSD host, install the pinned Go toolchain, run `CGO_ENABLED=0 go test -count=1 ./...`, then run the four demo commands above. In a second terminal use `fetch -qo - http://127.0.0.1:8080/readyz` and `fetch -qo - 'http://127.0.0.1:8080/adhkar/morning?print=1'`. Stop the foreground service with Ctrl-C, then run `./bin/shiapedia verify --data-dir "$demo"` in the first terminal. Record native OS, architecture and results independently from cross-compilation.
