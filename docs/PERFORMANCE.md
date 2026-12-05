# Shiapedia performance

Conversion measurements were taken on 2026-12-04 using Go 1.27.4, Linux/amd64 7.0.0-44-generic, Ryzen 7 6800HS with 16 logical CPUs and local ext4. The four query-only SQLite readers, WAL, foreign keys, synchronization and permission-aware availability summaries remain unchanged. No quote cache, external search service or weaker rights check was introduced.

## Workload and method

The harness starts its own loopback server against a supported private restore, excludes both canonical production paths, performs 30 unmeasured warm-up requests and then three repetitions of 180 requests at each concurrency level. Startup and first requests are recorded separately. The 15-route workload includes home, coverage, Quran references and reading, Arabic search, English phrase and exact search, expanded terminology, book-filtered search, IslamQA metadata, topics, research catalogue and a verified second result page and an exact version-specific Wasitiyyah context read. Requests have bounded timeouts; client cancellation and deadlines were exercised.

The actual restored published inventory is 6,236 Arabic ayat, 6,236 published Hilali-Khan records and 50 Wasitiyyah units. English is held pending provider verification. Comparative books are deliberately excluded from default Imami searches. Empty book and English result states are part of these results; they do not establish performance for a large admitted bilingual Imami corpus. The new 33,831 staged Arabic units are not searchable yet. No privileged page-cache flushing or isolated-hardware claim is made.

| Readers | Repetition | Median ms | p95 ms | p99 ms | Maximum ms | Requests/s | Errors |
| ------- | ---------- | --------- | ------ | ------ | ---------- | ---------- | ------ |
| 1       | 1          | 36.40     | 78.53  | 81.44  | 82.43      | 31.42      | 0      |
| 1       | 2          | 36.44     | 78.20  | 81.98  | 82.16      | 31.60      | 0      |
| 1       | 3          | 35.06     | 75.13  | 82.16  | 84.01      | 32.35      | 0      |
| 4       | 1          | 57.43     | 129.92 | 155.85 | 166.61     | 71.95      | 0      |
| 4       | 2          | 54.02     | 121.79 | 139.88 | 142.23     | 77.66      | 0      |
| 4       | 3          | 54.97     | 126.06 | 136.03 | 163.10     | 75.70      | 0      |

All three four-reader observations meet 300 ms on this workload. This is 1,080 measured requests, not statistical proof of every endpoint's long-tail behavior. Process startup to ready was 1038.79 ms, server user/system CPU 42.74/3.55 seconds and peak RSS 86,480 KiB. The benchmark database was 40,669,184 bytes; corpus FTS storage was 1,159,168 bytes. The new production database with pending imports was 77,877,248 bytes when inspected. Neither figure represents a fully published new acquisition batch.

The retained M6b availability-summary optimization remains in place. Its original controlled before/after results are preserved in [the historical performance record](legacy-salafipedia/PERFORMANCE.md). The current conversion workload and editorial eligibility differ, so those figures are not a new controlled speedup claim. Ranked retrieval, context reads and pagination remain scaling concerns as larger real editions are admitted.

## Reproduce

Use a private restore obtained with the current independently trusted ledger checkpoint, then run:

```sh
cd "$HOME/Projects/shiapedia"
go build -trimpath -o bin/bench-http ./scripts
./bin/bench-http --binary ./bin/shiapedia --data-dir "$HOME/.local/share/shiapedia-conversion-20261204T172736Z/qualification-library" --readers 1,4 --samples 180 --repeats 3 --port 18679 --citation cite-book-wasitiyyah-openiti-jk000359-ar-028f91b361c90ea252a153f5-176321cc28a0ecb8c4bc6fc8be3a9a6d
```

The existing conversion qualification directory is an operator-owned private copy, not production. Do not move a bound database manually. The harness records each route and aggregate, errors, startup, CPU and RSS, then shuts the server down. Larger synthetic measurements and their limitations remain in the archived record and regression benchmarks. New bilingual, numbered hadith, tafsir and ruling performance must be measured after genuine editions are admitted.

## Supplemental Source Manager and portal checks

A separate private performance copy was prepared through supported original-artifact imports, retaining all five unapproved editions. Its 33,831 staged record payloads, artifact hashes, parser versions and exact source specifications matched the canonical staging library. Full report hashes intentionally differ with their private run and registry bindings; no human approval was transferred or generated. Five CLI Source Manager inventory requests measured 120.60, 106.52, 105.22, 106.36 and 106.44 ms, including process startup.

A separate 1,080-request portal workload covered the Twelve Imams directory, an Imam profile, the marja profile, source and candidate book catalogues, and honest empty tafsir, fiqh, hadith, devotional and ziyarat routes. These measurements do not establish full-text reader performance for those unavailable corpora.

| Readers | Repetition | Median ms | p95 ms | Errors |
| ------- | ---------- | --------- | ------ | ------ |
| 1 | 1 | 1.51 | 13.38 | 0 |
| 1 | 2 | 1.50 | 13.49 | 0 |
| 1 | 3 | 1.49 | 13.47 | 0 |
| 4 | 1 | 2.27 | 28.77 | 0 |
| 4 | 2 | 2.27 | 27.15 | 0 |
| 4 | 3 | 2.17 | 26.96 | 0 |
