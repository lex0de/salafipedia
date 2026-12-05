> Legacy technical reference carried forward from Salafipedia. Historical measurements and private archive paths below are not new Shiapedia qualification claims. See [Shiapedia validation](VALIDATION.md) and [conversion](CONVERSION.md) for current results and commands. The original version is preserved under `legacy-salafipedia/`.

# Contemporary edition validation

## Local JSONL contract

Use one UTF-8 JSON object per physical line. The first object declares `salafipedia-writing-jsonl-v1`, collection/work ID, independent edition ID, language and upstream version. It includes an explicit `book.volumes` inventory and ordered `sections` using the shared section contract. A flat edition can identify one digital inventory volume and one named source section without claiming print pagination. Remaining objects each preserve one source record. Do not place website HTML into a trusted field. If a holder authorizes extraction, document the extraction tool, exact original artifact hash, output digest and mapping for every record. The application stores the validated JSONL artifact. It preserves a separately retained PDF or source export through its own provenance record and private archive.

```jsonl
{"format":"salafipedia-writing-jsonl-v1","collection_id":"synthetic-tray","edition_id":"synthetic-writing-demo-en","language":"en","version":"example-1","book":{"volumes":["unlabelled"]},"sections":[{"id":"records","kind":"section","position":1,"english":"SYNTHETIC filing cards"}]}
{"id":"card-1","position":1,"book":"","chapter":"records","numbers":[],"book_location":{"volume":"unlabelled","basis":"section"},"writing":{"type":"fatwa","number":"C-1","credits":[{"agent":"synthetic-editor-a","role":"author"}],"gregorian":"2001-01-02"},"passages":[{"role":"answer","language":"en","text":"SYNTHETIC. File the card in the blue tray.","source_id":"synthetic-writing-demo-en","permissions":{"fetch":"allow","store":"allow","index":"allow","display":"allow","export":"deny","redistribute":"deny"}},{"role":"question","language":"en","text":"SYNTHETIC. Which tray takes filing cards?","source_id":"synthetic-writing-demo-en","permissions":{"fetch":"allow","store":"allow","index":"allow","display":"allow","export":"deny","redistribute":"deny"}}],"url":""}
```

This is an invented maintenance record showing fields. For a ready synthetic library use `dev writing-fixtures`. For a qualified production export add a new registry source of kind `fatwa` or `article` and its independently identified edition. Supply `writing_ingestion` with the same pins as the local book format in [BOOKS.md](BOOKS.md), including the exact raw byte count and SHA-256, SHA-256 of newline-delimited stable record IDs in source order, SHA-256 of newline-delimited section IDs, expected counts, bounds and independently established inventory evidence. Set `acquisition.parser_version` to `writing-jsonl-v1`. This milestone permits local files only. A maximum of 256 MiB per artifact, 1 MiB per JSONL line, 256 KiB per original component, 100,000 records, 500 volumes and 5,000 sections applies. A smaller per-edition cap should be pinned.

The answer or article body is passage zero. Remaining roles are question *(Q&A only)*, answer/body paragraphs, title *(at most one)*, heading, note, reference or editorial. Original text includes spacing, punctuation, paragraphs and any angle brackets. Each component supplies its own independent capabilities. A transcript has `writing.transcript` with exact `revision` and `status` of verbatim, edited or unspecified, with optional `series`, `session`, `media_url` and `timestamp`. Source editorial metadata must use the appropriate role; source topics keep their original label under `origin: source`. Editorial topics use a reviewed taxonomy ID and no replacement source label. Optional `hijri` and `date_label` preserve the labels exactly. A Gregorian date is optional and must use a real ISO date if present.

Credits reference agent IDs with the corresponding role. A qualified production source can describe additional identities under `writing_ingestion.writing_contributors`. Each has `id` beginning with `credit-{source-id}-`, exact `name`, optional Arabic name, `kind` and an HTTPS `evidence` URL. That source-scoped namespace cannot replace existing scholar identities. The source specification and report must be reviewed before such credits enter the catalogue. A collective Q&A identifies the accountable institution and can include any named signatories. Official collective attribution is never inferred from the current chair. Relationships bind exact existing versions with evidence. A translation requires a different-language edition of the same work and resource type. A revision must refer to the same stable document. `book_location.references` links each original reference passage to a verified local version, safe verified external URL, or explicit unresolved or ambiguous state. A local grading assertion requires the exact hadith version and `target_ordinal` of a verified, permitted grade. The reader suppresses relationships whose targets are no longer permitted.

## Review and publication

Stop the library service first. The data directory and manifest must identify the same private library for every command. Stage only after checking both acquisition and storage rights, exact attribution and the source inventory.

```sh
export SHIAPEDIA_DATA_DIR="$HOME/.local/share/salafipedia-production"
./bin/shiapedia migrate --manifest "$MANIFEST" --timeout 2m
./bin/shiapedia import --source "$SOURCE" --file "$ARTIFACT" --manifest "$MANIFEST" --dry-run --timeout 5m
./bin/shiapedia import --source "$SOURCE" --file "$ARTIFACT" --manifest "$MANIFEST" --timeout 5m
./bin/shiapedia import revalidate --run "$RUN" --manifest "$MANIFEST" --timeout 5m
./bin/shiapedia import report --run "$RUN" --manifest "$MANIFEST" > "$REPORT"
sha256sum "$REPORT"
```

On FreeBSD use `sha256 "$REPORT"`. Compare the exact artifact and its paragraphs, separate questions and answers, notes, author or committee, signatories, translator, original dates, historical identifiers, and related opinions. Make sure the report records the intended complete or partial coverage. Review both originals and the mapping for each translated record. A change in the artifact, applicable source specification or parser contract requires a new exact report. After completing editorial review and authorizing publication, the authorized operator runs the following.

```sh
./bin/shiapedia import approve --run "$RUN" --report-sha256 "$HASH" --reviewer "$REVIEWER" --attest-reviewed --authorize-publication --manifest "$MANIFEST" --timeout 5m
./bin/shiapedia import promote --run "$RUN" --manifest "$MANIFEST" --timeout 5m
./bin/shiapedia verify --manifest "$MANIFEST" --timeout 2m
```

The shared stage report binds type, originals, notes, credits and cross-references through canonical record and dataset digests. A record-level change is shown under changed record/text in the update report. Promotion revalidates and checks edition ownership, approved report, registered contributors and exact permitted relationship targets before one transaction publishes the release and rebuilds FTS. These checks cannot certify the meaning or authenticity of a fatwa.

## Real artifact inspection

Private directory `~/.local/share/salafipedia-m4b-review/`. The downloaded English Osoul Center edition of *The Purity* has ISBN 978-603-90936-6-4, a Rabwah 1438H copyright line, 66 physical PDF pages and a 156-page count in the print CIP block. This discrepancy remains open. The credit visible on the cover is Abd Ar-Rahman bin Abd Al-Kareem Ash-Sheha. The name of an English translator has not been established. Exact copies retain the publisher notice on PDF page 7. The notice grants Sunni Muslims free reproduction with acknowledgement and an unaltered text. See [the original notice](https://d1.islamhouse.com/data/en/ih_books/single3/en-the-purity.pdf#page=7).

| Private file                        | SHA-256                                                            |
| ----------------------------------- | ------------------------------------------------------------------ |
| `osoul-the-purity-en.pdf`           | `ca4ac0e14884d1ccbfd520275cadb7e889b1dd99edc248296c92d1f947e8fff4` |
| `purity-pdf-structural-report.json` | `b5307494e1a6cf9fdfc20b017f313197f7f4ded45e2a61b4c3bee119c774b98d` |

The artifact is 7,418,218 bytes. The report inventories layout-extraction digests for all PDF pages with no text bodies. Rendered pages 3 and 7 confirmed the imprint and reuse notice. The layout extraction yielded no text on PDF pages 1 and 66 even though those pages have visible covers. It is insufficient for publishing an unchanged textual edition. A complete authorized digital master or a verified comparison and page mapping is the next action. No qualifying JSONL, app validation report, human approval or publication exists for this PDF. No Q&A artifact was acquired.

## Linux engineering checks

Executed on Linux/amd64 with Go 1.27.4. Formatting, `go vet ./...`, `go mod verify` and `git diff --check` passed. The native CGO-free test suite and the full race suite passed, including SQLite qualification and Quran, hadith, dua and book regressions. The full race run took 597.961 seconds in the store package and 272.257 seconds in the web package. The final external-link language correction was also checked with the full CGO-free suite and targeted race tests. `govulncheck -test ./...` found no vulnerabilities. The writing JSONL and FTS-query fuzz targets passed with 5,413 and 28,469 executions respectively; an OpenITI fuzz run passed with 65,909 executions. Native FreeBSD and hosted GitHub Actions remain open.

Local HTTP smoke covered readiness, catalogue routes, standalone writing readers, exact number choices, versioned links, filtered search, allowed and denied printing, escaped imported markup and existing Quran, hadith, dua and book routes. A second native server rendered the real Wasitiyyah on a migrated private copy with the preserved notice. Both smoke libraries reported the expected synthetic or production state. Services shut down on SIGTERM. Firefox headless screenshots covered the desktop catalogue and the mobile Arabic reader at 1,280 and 390 pixels. This visual check did not cover an admitted Quran or contemporary edition.

Migration 006 was applied to private copies of the actual M4a publication library, M2 Quran archive and M3b development review library. The original Wasitiyyah and Quran database hashes matched before and after. Both principal Quran runs revalidated with their earlier report digests. Wasitiyyah remained published with 50 readable records. The 15 synthetic dua records also survived their migration. Before any human attestation on a different library, follow [the canonical production procedure](PRODUCTION-LIBRARY.md).

## Measured synthetic performance

The isolated local benchmark used 8,000 book passages, 2,000 article/lesson records and smaller synthetic fatwa and multilingual writing fixtures. These measurements describe the engineering sample. The test uses the production SQLite and FTS instead of a search mock.

| Measurement                        | Result                         |
| ---------------------------------- | ------------------------------ |
| Book artifact and staging          | 3,079,973 bytes, 0.555 s       |
| Book publication                   | 5.001 s                        |
| Article artifact and staging       | 1,193,517 bytes, 0.173 s       |
| Article publication                | 1.767 s                        |
| Peak process RSS                   | 63,432 KiB                     |
| Mixed library database             | 40,108,032 bytes               |
| Both FTS index table sets          | 548,864 bytes                  |
| Mixed normalized search            | 155.56 ms mean                 |
| Book-only search in mixed library  | 140.13 ms mean                 |
| Fatwa reader                       | 2.24 ms mean                   |
| Article reader                     | 2.10 ms mean                   |
| Scholar profile data               | 2.52 ms mean                   |
| Article catalogue                  | 26.43 ms mean                  |
| 48 mixed reads on four workers     | 1.726 s elapsed                |
| Wasitiyyah migrated database       | 1,662,976 bytes                |
| Small synthetic smoke database     | 1,179,648 bytes                |

Each mean covers 20 reads. An initial mixed run showed 123.76 ms for a fatwa reader because the left join materialized the complete permitted-version view. `EXPLAIN QUERY PLAN` localized the cost to that join. The final reader checks the permission of the indexed target version directly. Global search still uses the FTS virtual-table index and groups matched document IDs for stable pagination. Under concurrent test load the mixed search averaged 209.66 ms and book-only search 178.35 ms. In isolation the comparable book-only query was below the earlier 160.15 ms classical run. No architecture or dependency changes were necessary.

Reproduce the benchmark in a fresh private directory with the pinned toolchain.

```sh
bench=$(mktemp -d)
go test -c -o "$bench/store.test" ./internal/store
SHIAPEDIA_WRITING_BENCH_DIR="$bench" /usr/bin/time -v "$bench/store.test" -test.run '^TestWritingPerformance$' -test.v
```

## Executables and platform gates

Each target was built with `CGO_ENABLED=0 go build -trimpath` using the pinned Go toolchain.

| Target        | Executable bytes | Qualification         |
| ------------- | ---------------- | --------------------- |
| Linux/amd64   | 23,145,106       | Native tests and HTTP |
| Linux/arm64   | 21,738,264       | Cross-build           |
| FreeBSD/amd64 | 22,650,049       | Cross-build           |
| FreeBSD/arm64 | 21,293,127       | Cross-build           |

Native FreeBSD remains open. [Native test commands](SCHEMA.md#native-freebsd-acceptance)
