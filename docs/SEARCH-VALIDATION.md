> Legacy technical reference carried forward from Salafipedia. Historical measurements and private archive paths below are not new Shiapedia qualification claims. See [Shiapedia validation](VALIDATION.md) and [conversion](CONVERSION.md) for current results and commands. The original version is preserved under `legacy-salafipedia/`.

# Evidence Finder validation

## Production inventory and preservation

Qualification used an application-controlled verified private copy of `$HOME/.local/share/salafipedia-production`. The production database was opened read-only for inspection. Schema 006, source registry revision 7, the released records, artifact hashes and exact approvals survived copying and verification. A separate M4a archive retains its original Wasitiyyah release and approval. No artefacts were reacquired or restaged.

| Active edition                             | Searchable records at the time of the test |
| ------------------------------------------ | ------------------------------------------ |
| Tanzil Uthmani Hafs 1.1                      | 6,236 |
| QuranEnc Hilali-Khan meanings 1.1.3          | 6,236 |
| OpenITI Wasitiyyah JK000359 Arabic v2025.1.9 | 50 |

The verified copy held 22 external resources including 12 IslamQA language entries covering eight identifiers. There were no pending runs in the canonical copy. The unadmitted Osoul PDF stays in its separate private review directory without a published conversion. No canonical hadith, dua, Quran transliteration or contemporary full text was available. At measurement time QuranEnc 1.1.3 was current under the recorded check expiring 2026-12-03 14:52:10 UTC. [Production edition and report identifiers](PRODUCTION-LIBRARY.md#existing-production-state)

The retained official-format comparison suite passed offline. Tanzil matched 6,236 keyed XML and TXT originals, and the QuranEnc CSV matched keyed translation and full note fields for 12 independently acquired API responses. Technical validation and test execution conferred no new editorial approval. [Comparison method](QURAN-VALIDATION.md#independent-official-format-comparisons)

## Retrieval observations

| Queries                                             | Observed result |
| --------------------------------------------------- | --------------- |
| `2:255`, `٢:٢٥٥`, `۲:۲۵۵`, `Al-Baqarah 255`        | Matched the ayah with both currently available editions identified. |
| `112:1-4`                                          | Matched the ayah range in the two available editions. |
| `Al-Aqidah al-Wasitiyyah`, `Ibn Taymiyyah`           | Matched the work and candidate identity catalogue entries. |
| `IslamQA 49030`                                    | Two linked language entries with provider URLs and factual descriptions. |
| `tawhid`, `tawheed`, `tawḥīd`, `التوحيد`             | Permitted metadata. Spelling expansion is labelled when used. No local original hit for this Arabic query in the tested collection. |
| `العقيدة`, `السنة`, `صفات الله`                     | One, 11 and four local grouped matches respectively in the tested copy. The Wasitiyyah heading matched `العقيدة` in its original text. |
| `البدعة`, `الاستواء`                                | No eligible matching record under strict normalization in this copy. |
| `Sahih al-Bukhari 1`, `Muslim 1907a`, `Abu Dawud 1035`, `Majmu al-Fatawa 3/25`, `Fatwa 123` | Recognized locators with accurate unavailable results. |
| `wiping over socks`, `morning adhkar`, `hadith authenticity` | No match in this library. |
| `prayer while travelling`                           | One lexical match, without a relevance or religious classification assertion. |
| `the heavens and the earth`                         | A full first page of 20 local matches. Exact mode separately checked literal fields. |

These are verified retrieval observations for this inventory, not an exhaustive doctrinal evaluation. Future editions make relevance and result counts change. Synthetic integration checks cover mixed book, writing and fatwa results, Quran versions, dua transliteration and numbering, independent hadith grades, ambiguity, escaped hostile fields, denied data, version-checked context, cursor expiry, cancellation and print permissions. Synthetic data evaluates behavior without assessing real-world religious relevance.

## Performance

Linux/amd64, AMD Ryzen 7 6800HS, Go 1.27.4, local SQLite on SSD. A warm loopback HTTP run took 24 timed requests per class while other qualification work ran on the machine. Timings include the full search response, coverage and HTML rendering.

| Operation                | Median ms | p95 ms |
| ------------------------ | --------- | ------ |
| Evidence coverage page   | 78.00     | 92.43 |
| Quran exact reference    | 74.62     | 77.82  |
| Exact English phrase     | 115.10    | 118.13 |
| Selective Arabic query   | 110.05    | 112.30 |
| Common Arabic query      | 134.53    | 137.89 |
| Expanded Tawheed query   | 106.57    | 109.00 |
| Versioned book context   | 25.06     | 26.29  |
| Ayah context             | 9.81      | 10.24  |

The tested single-reader routes were below the 300 ms p95 target. Four workers making 36 mixed lookup, context and lexical requests observed 21.13 requests/s, 226.60 ms median and 345.07 ms p95 under concurrent test load. Page facet aggregation on a 20-card synthetic page averaged 29,986 ns/op over 1,000 iterations. It performs no database-wide count.

The production copy used 40,202,240 database bytes and 2,920,448 bytes of FTS shadow pages. The 8,000-book-passage / 2,000-article synthetic mixed database used 40,103,936 bytes and 548,864 FTS bytes. The original M4b benchmark shapes now ranked the common synthetic `blue` query in about 254 ms mean. The final 20-sample store run measured 234.10 ms median and 237.02 ms p95 in that corpus. The same run measured p95 of 7.89 ms for the selective Arabic SQL search, 31.12 ms for the common Arabic SQL search and 11.26 ms for the exact English SQL search on the production copy. The standalone production coverage operation in that sequence reached 371.02 ms p95. The separate HTTP samples above reflect the warm server workload and elapsed timings can vary with reader activity. The mixed import, publication and benchmark process peaked at 97,272 KiB RSS. The comparable store-only measurement process used 32,404 KiB peak RSS for the production copy and 34,840 KiB for the synthetic copy.

`EXPLAIN QUERY PLAN` showed FTS virtual-index lookups followed by keyed passage and permission joins. Grouping and within-work ordering use temporary sorts over matching candidates. Coverage was a material part of HTTP latency. Named SQL is now parsed once, single-term searches skip the redundant phrase lookup and the verified Quran edition count avoids per-passage component probes. No rights or results cache was introduced. The broad synthetic workload remains slower than the prior unranked lookup. The native HTTP server peaked at 82,380 KiB RSS during the loopback exercise.

Reproduce the store measures on a new verified private copy with these commands from the repository root:

The following commands record the M5a procedure. For a current qualification copy, use the [M6a recovery drill](RESTORE.md).

```sh
CGO_ENABLED=0 go build -trimpath -o bin/shiapedia ./cmd/shiapedia
./bin/shiapedia library init --from "$HOME/.local/share/salafipedia-production" \
	--data-dir "$HOME/.local/share/salafipedia-search-qualification" --timeout 3m
SHIAPEDIA_EVIDENCE_BENCH_DIR="$HOME/.local/share/salafipedia-search-qualification" \
	CGO_ENABLED=0 go test -v ./internal/store -run '^TestEvidenceMeasurements$' -count=1
go test ./internal/web -run '^$' -bench '^BenchmarkEvidenceFacets$' -benchtime=1000x
```

The canonical source must be stopped for the verified copy. Choose an unused destination if the example one already exists.

## Visual and platform checks

Firefox 161 native headless captures were reviewed at 1,280 and 390 pixels. The narrow view exposed a long attribution that needed wrapping. The updated layout was checked with a real keyboard Tab action, visible focus on the skip link, Arabic highlighting, a mixed-language reference, Quranic marks, and 200% layout zoom at the minimum WebDriver viewport. Native HTTP smoke separately exercised the actual production copy, including source links, lexical results, contextual readers, readiness and graceful shutdown. Native execution qualifies Linux/amd64. Linux/arm64 and FreeBSD/amd64 and arm64 builds are compile checks. FreeBSD runtime and hosted CI remain separate gates.

| CGO-free executable | Bytes      | Result             |
| ------------------- | ---------- | ------------------ |
| Linux/amd64         | 23,651,917 | Built and executed |
| Linux/arm64         | 22,235,867 | Cross-compiled     |
| FreeBSD/amd64       | 23,146,916 | Cross-compiled     |
| FreeBSD/arm64       | 21,655,450 | Cross-compiled     |

## Executed checks

| Check | Result |
| ----- | ------ |
| `gofmt -l cmd internal sources` and `git diff --check` | Clean |
| `go vet ./...` and `go mod verify` | Passed |
| `CGO_ENABLED=0 go test -count=1 ./...` | Passed on the delivered state, including prior corpus suites |
| `go test -race -count=1 -timeout 20m ./...` | Passed. Store 737.478 s, web 306.896 s. Targeted race reruns passed after the final search, reader and policy adjustments. |
| Fuzz query compilation, normalization and highlighting | Passed. Recorded bounded runs completed 90,619, 2,113 and 42,694 executions respectively. |
| `govulncheck -test ./...` with Go 1.27.4 first on PATH | No vulnerabilities found |
| Official Quran format comparisons | Passed against retained private XML, TXT, CSV and API files |
| Private production clone, explicit migration and `verify` | Passed with exact existing reports, approvals and releases preserved |
| Native HTTP and SIGTERM | Passed. The local test server exited cleanly. |

Qualification logs, benchmarks and screenshots remain under the private `$HOME/.local/share/salafipedia-m5a.GP0rhX` directory. The original production database SHA-256 remained `fa3798ae23cbfc727ecbdac967d7308daa4856a1a05b0ee30212b4d9e2019648`. The original M2 and M4a archives and the Osoul PDF also retained their recorded hashes.


## M6b availability and security regression

A repeated 15-route comparison on one restored production inventory measured four-reader warm p95 of 574.20 ms at the M6a baseline and 97.70 ms for the M6b candidate, using the median of three runs. Canonical availability counts follow the generation and provider clock. No source body or query result is held in the cache. The exact, normalized and expanded query contract is unchanged. [Workload, full results and caveats](PERFORMANCE.md)
