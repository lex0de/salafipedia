# M6b search and reader measurements

## Reproduce

Use [the supported restore procedure](RESTORE.md) to create a dedicated private qualification library. For both measured builds use the same library, options, query set and provider readability. The helper owns an IPv4 loopback server, refuses the canonical production path, follows redirects only on its owned loopback origin and stops its server with SIGTERM. Use the same hardware and leave code builds, other benchmarks and regression runs idle during a comparison.

```sh
mkdir -p bin
CGO_ENABLED=0 go build -mod=readonly -trimpath -o bin/bench-http ./scripts
CGO_ENABLED=0 go build -mod=readonly -trimpath -o bin/salafipedia ./cmd/salafipedia
./bin/bench-http --binary ./bin/salafipedia \
	--data-dir "$HOME/.local/share/salafipedia-m6b.lBPoCn/production-copy" \
	--citation cite-book-wasitiyyah-openiti-jk000359-ar-028f91b361c90ea252a153f5-176321cc28a0ecb8c4bc6fc8be3a9a6d \
	--samples 150 --repeats 3
```

The indicated path is the retained private qualification restore from this run. For another host, restore into that path or specify the actual private restore path. A corresponding synthetic workload uses `--synthetic` with the development library and optionally `--dossier synthetic-filing-study` after publishing the labelled synthetic dossier described in the [dossier qualification](DOSSIER-VALIDATION.md). Dedicated SQLite measurement uses `SALAFIPEDIA_EVIDENCE_BENCH_DIR` with the same verified private directory and `go test ./internal/store -run '^TestEvidenceMeasurements$' -count=1 -v`. Add `-cpuprofile` and `-memprofile` with private output paths. No profiling endpoint is exposed.

## Conditions

The tests ran on Linux/amd64, Ryzen 7 6800HS with 16 logical CPUs, local ext4 on NVMe, Go 1.27.4, modernc SQLite 3.54.1, four query-only pooled readers, WAL and full synchronization. M6a commit `5756983` and the M6b candidate used the same restored database and index, 40,357,888 database bytes plus 1,159,168 corpus FTS bytes and 20,480 dossier FTS bytes. The registry was revision 7. The explicit QuranEnc restore hold applied to both and no provider requests occurred. The production English queries therefore measure an honest unavailable-text condition. The distinct synthetic workload includes searchable English text, Arabic and a published synthetic dossier.

Each numbered reader level had three runs of 150 requests for the production-copy workload and three runs of 160 for the smaller synthetic library. Startup and first request timings precede two unmeasured warm-up passes. Reported warm figures are medians of the per-run statistics. The startup figures are process-cold with the OS page cache unmanaged. No privileged cache flushing was used. Client cancellation and deadline expiration were confirmed. Existing dedicated SQLite tests separately interrupt SQL work already in flight. Benchmark requests used a 5-second server budget and an 8-second client ceiling. The application default pool and timeout values were unchanged.

The 15-route production workload covers home, coverage, Quran reference and original verse, two Arabic lexical searches, English phrase, exact phrase, expanded terms, book-filtered search, exact versioned Wasitiyyah context, factual IslamQA links, topic and dossier catalogue, and a checked second search page. Final CSS testing occurred after the comparative runs. No full regression or profiling run was intentionally run alongside the comparison.

## Production-copy results

| Readers | Before median ms | Before p95 ms | After median ms | After p95 ms | After p99 ms | After max ms | Requests/s before → after |
| ------- | ---------------- | ------------- | --------------- | ------------ | ------------ | ------------ | ------------------------- |
| 1       | 102.35           | 177.08        | 34.62           | 46.54        | 48.08        | 48.63        | 11.38 → 35.86              |
| 2       | 141.17           | 276.22        | 41.29           | 67.71        | 73.56        | 73.66        | 16.02 → 57.48              |
| 4       | 269.09           | 574.20        | 54.50           | 97.70        | 119.66       | 119.74       | 15.85 → 82.51              |
| 8       | 522.11           | 829.23        | 99.54           | 168.92       | 206.46       | 245.51       | 15.47 → 82.12              |
| 16      | 956.87           | 1,719.13      | 182.44          | 299.25       | 359.12       | 382.86       | 15.87 → 84.08              |

There were zero HTTP errors in 2,250 requests for each build. The three four-reader p95s were 565.55–581.25 ms before and 94.77–105.87 ms after. All three optimized four-reader observations meet the 300 ms objective on this host and workload. The 16-reader p95 ranged 285.47–306.90 ms. The broader warm workload differs from the earlier M6a samples, which used fewer routes and requests.

Single-reader p95 fell from 193.21 to 46.05 ms for home, from 78.55 to 2.06 ms for coverage, from 75.66 to 2.03 ms for a direct Quran reference, from 115.07 to 36.70 ms for Arabic search and from 110.23 to 37.69 ms for the second page. The exact-phrase query with the provider hold fell from 112.98 to 34.73 ms. Version-specific Wasitiyyah context measured 31.52 versus 30.44 ms, and the original-only verse measured 49.54 versus 48.63 ms. Startup to ready took 367.96 and 388.31 ms. Across the warm and startup passes, server user/system CPU was 365.97/11.42 s before and 87.31/6.71 s after. Peak RSS was 89,048 KiB before and 87,812 KiB after.

## Query evidence and remaining work

The separate warmed store profile recorded 369.75 ms p95 for the original coverage query and 97.77 µs for the keyed summary. The original profile spent 54.9% of samples in Linux syscall entry, with SQLite VM execution and page reads prominent. Availability requests traversed and grouped the permission-aware record view. The home page also separately counted readable records by source. A materialized, grouped census shares the latter work across both home-page consumers. Reader-lifetime caches keep only source and edition summaries, with publication generation, provider thresholds, restore hold and registry identity in their validation keys. A cache fill rechecks its key before use, and the deadline is honored while waiting for a fill. The cache clock regression advances no catalogue generation.

`EXPLAIN QUERY PLAN` for ranked search shows FTS virtual-table scans, materialized hit and eligibility sets, and temporary ranking sorts. The ranked SQL and deterministic pagination remained in effect. Direct SQL Arabic search p95 was 6.93 versus 7.00 ms in the separate store samples. Original body, quotation and permission queries still execute on demand. Mixed pressure now shifts to uncached context and ranked reads rather than repeated coverage. No change to pool size, busy timeout, SQLite page cache/disk settings, foreign keys, WAL checkpoint policy or durability defaults was warranted.

## Synthetic reading workload

The synthetic HTTP fixture includes independent 48-unit book editions, hadith-shaped records, the original scaffold and one published invented dossier. The mixed p95 for 1, 2, 4, 8 and 16 readers was 20.74, 25.75, 41.31, 78.27 and 132.13 ms with zero measured errors. Four-reader throughput was 161.26 requests/s. Dossier reader p95 on one reader was 4.72 ms. This tests mechanics, not real-corpus relevance. Logs and profiles are retained in the private qualification directory.

A separate large synthetic SQL run loaded 8,000 book units and 2,000 article records into the mixed library. It used 40,255,488 database bytes and 548,864 corpus FTS bytes. Unfiltered mixed search averaged 303.12 ms and scoped book search averaged 258.09 ms. Forty-eight mixed reads at four workers took 3.04 s. The independent 8,000-unit books-only test measured 214.26 ms mean search, 10.12 ms mean chapter and 8.88 ms mean print page. These means came from different workloads while Linux qualification ran. They identify remaining ranking and grouping cost at larger corpus sizes. Future scaling work should start with the existing FTS plans and admitted corpus sizes.
