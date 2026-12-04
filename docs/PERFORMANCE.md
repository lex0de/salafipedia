# Shiapedia performance

Conversion measurements were taken on 2026-12-04 using Go 1.27.4, Linux/amd64 7.0.0-44-generic, Ryzen 7 6800HS with 16 logical CPUs and local ext4. The four query-only SQLite readers, WAL, foreign keys, synchronization and permission-aware availability summaries remain unchanged. No quote cache, external search service or weaker rights check was introduced.

## Workload and method

The harness starts its own loopback server against a supported private restore, excludes both canonical production paths, performs 28 unmeasured warm-up requests and then three repetitions of 150 requests at each concurrency level. Startup and first requests are recorded separately. The 14-route workload includes home, coverage, Quran references and reading, Arabic search, English phrase and exact search, expanded terminology, book-filtered search, IslamQA metadata, topics, research catalogue and a verified second result page. Requests have bounded timeouts; client cancellation and deadlines were exercised.

The actual restored published inventory is 6,236 Arabic ayat, 6,236 published Hilali-Khan records and 50 Wasitiyyah units. English is held pending provider verification. Comparative books are deliberately excluded from default Imami searches. Empty book and English result states are part of these results; they do not establish performance for a large admitted bilingual Imami corpus. The new 33,831 staged Arabic units are not searchable yet. No privileged page-cache flushing or isolated-hardware claim is made.

| Readers | Repetition | Median ms | p95 ms | p99 ms | Maximum ms | Requests/s | Errors |
| ------- | ---------- | --------- | ------ | ------ | ---------- | ---------- | ------ |
| 1 | 1 | 41.92 | 89.17 | 93.27 | 105.82 | 27.93 | 0 |
| 1 | 2 | 42.32 | 89.17 | 94.04 | 94.98 | 28.02 | 0 |
| 1 | 3 | 43.18 | 89.29 | 96.28 | 96.53 | 27.59 | 0 |
| 4 | 1 | 65.41 | 143.79 | 176.00 | 178.67 | 55.59 | 0 |
| 4 | 2 | 64.67 | 133.20 | 168.16 | 178.93 | 57.94 | 0 |
| 4 | 3 | 64.70 | 131.15 | 171.17 | 174.51 | 57.45 | 0 |

All three four-reader observations meet 300 ms on this workload. This is 900 measured requests, not statistical proof of every endpoint's long-tail behavior. Process startup to ready was 474 ms, server user/system CPU 40.35/3.57 seconds and peak RSS 82,280 KiB. The benchmark database was 40,669,184 bytes; corpus FTS storage was 1,159,168 bytes. The new production database with pending imports was 77,877,248 bytes when inspected. Neither figure represents a fully published new acquisition batch.

The retained M6b availability-summary optimization remains in place. Its original controlled before/after results are preserved in [the historical performance record](legacy-salafipedia/PERFORMANCE.md). The current conversion workload and editorial eligibility differ, so those figures are not a new controlled speedup claim. Ranked retrieval, context reads and pagination remain scaling concerns as larger real editions are admitted.

## Reproduce

Use a private restore obtained with the current independently trusted ledger checkpoint, then run:

```sh
cd "$HOME/Projects/shiapedia"
go build -trimpath -o bin/bench-http ./scripts
./bin/bench-http --binary ./bin/shiapedia --data-dir "$HOME/.local/share/shiapedia-conversion-20261204T172736Z/qualification-library" --readers 1,4 --samples 150 --repeats 3 --port 18679
```

The existing conversion qualification directory is an operator-owned private copy, not production. Do not move a bound database manually. The harness records each route and aggregate, errors, startup, CPU and RSS, then shuts the server down. Larger synthetic measurements and their limitations remain in the archived record and regression benchmarks. New bilingual, numbered hadith, tafsir and ruling performance must be measured after genuine editions are admitted.
