> Legacy technical reference carried forward from Salafipedia. Historical measurements and private archive paths below are not new Shiapedia qualification claims. See [Shiapedia validation](VALIDATION.md) and [conversion](CONVERSION.md) for current results and commands. The original version is preserved under `legacy-salafipedia/`.

# M3b validation and acceptance

## Production coverage

No Hisn al-Muslim artifact passed digital acquisition and storage qualification. The production library has zero admitted Arabic supplications, English translations, transliterations, chapters, crosswalks, reference assertions and repetition instructions. The two IslamHouse items, Darussalam listing and GitHub exports have distinct provenance questions. No real chapter inventory, record hash, difficult-record comparison, grading or publication approval can be reported. Neither 267 records nor 132 chapters is a built-in acceptance requirement. [Source investigation](SOURCES.md#m3b-hisn-edition-review) · [Owner actions](CONTENT-READINESS.md)

## Synthetic engineering evidence

The private, stopped review library is at `~/.local/share/salafipedia-m3b-review-20261201/`. It holds its manifest, `library.sqlite`, originals under `artifacts/sha256/{hash}`, and exact report files under `reports/`. All three editions are revision 1, parser `dua-jsonl-v1`, labelled synthetic. Each contains **five** invented reading cards in **two** source chapters. Correspondence is explicit for all five English and all five Latin records to their Arabic targets. The three edition counts refer to the same five demonstration cards.

Each edition contains five original catalogue references, five context labels and three instructions: one exact, one range and one conditional. Two records have no instruction. All five demo references remain unresolved; these are invented bibliographic labels. The private note remains stored but unreadable and unsearchable. There are zero real virtues, gradings or religious prescriptions. Tests separately exercise multiple references, editorial classifications, permission changes and source-attested metadata using invented prose.

| Edition | Source / report filename stem | Artifact bytes | Run ID                             |
| ------- | ----------------------------- | -------------- | ---------------------------------- |
| Arabic  | `synthetic-dua-ar`            | 7,793          | `b73abb9569d6bb48bc997e492ad6bddd` |
| English | `synthetic-dua-en`            | 8,842          | `38d2df1deeb0a10bfcfbbf6f7b5c2f91` |
| Latin   | `synthetic-dua-latin`         | 9,077          | `2f01d414cbf9a571dd4a8648b9c58228` |

Artifact SHA-256 values in the same order:

```text
5602a4508db7e9124d66449720b503ee7c1fe6fa5b9ef41b9a4f758ce872583f
cabbeefd193c5a495f9ee11e8ede5141c63f71a218c027208066c797fa896593
65f095c9b5944ff841eb71c1077e698618209d02415127aa956d91f58438ca36
```

Validation report SHA-256 values in the same order:

```text
a7c91b1cd394ef628db78256830acc6d2b2fa5afcfaffc9c92f3a864ae19782f
70453b7c55f3547fd9a1a59c14a5ed050a0f3d1bd040b7baf64a1f9534a59c42
957a4510b271f7b5d99bafe630fe0db565967f845ad8583840e3374874dc8f83
```

Reports retain counts, hashes, source identity, parser version and validation outcomes. English and Latin fixture artifacts bind exact Arabic target versions, so those bytes vary between independent fresh databases. The same stored data directory reuses immutable runs and reviews. Verify the retained demonstration with:

```sh
demo="$HOME/.local/share/salafipedia-m3b-review-20261201"
./bin/shiapedia verify --data-dir "$demo"
./bin/shiapedia import list --data-dir "$demo"
sha256sum "$demo"/reports/*.json
./bin/shiapedia serve --data-dir "$demo"
```

## Regression and permissions

Fresh, M1b and reconstructed M2 migrations were exercised by the Go suite. Separate stopped copies of the actual M2 production review database and actual M3a development library migrated to 004 and passed verification. On the M2 copy both retained runs revalidated and report exports matched the original SHA-256 values. The original archive database still hashed to `d55570bb90792a766cec3877985f5c1e3314a704c23e8433401fb693ef0356eb`. Original M3a development data was never used for M3b fixtures.

Go tests covered staged vs approved publication, invalid mappings, transactional rollback and FTS integrity, identical reimports, changed revisions, stable historical text, original UTF-8, missing fields, duplicate record IDs, overlong lines, invalid counts, cross-edition reading, native numeral references, source ordering, denied export and historical visibility. The reference review tests rejected an incorrect Quran locator and a hadith from the wrong collection. Revocation hid a previously visible target. Direct, search and daily paths omitted restricted components. A displayable edition with denied export remained readable while chapter/routine print requests returned 403 and body-copy controls were absent.

The optional retained-provider test compared 6,236 explicitly keyed Tanzil XML/TXT records and 12 QuranEnc CSV/API translation and note pairs. All matched. Production Quran approval and a reviewed transliteration remain open. All six real hadith collections still await rights, edition verification, coverage and approval. [Quran validation](QURAN-VALIDATION.md) · [Hadith validation](HADITH-VALIDATION.md)

## Measurements

Native Linux/amd64, Go 1.27.4, CGO disabled. The explicit fixture operation includes private acquisition, staging, review, publication, index updates and initial generic development examples. GNU time measured **0.20 s elapsed** and **21,456 KiB peak RSS**. The stopped database measured **892,928 bytes**; SQLite dbstat attributed **32,768 bytes** to the two FTS shadow-table sets. This small demo cannot measure search relevance or predict real-edition performance.

Thirty serial loopback HTTP GETs per route, including HTML rendering and response transfer, produced the following means during development checks. No cold-cache or percentile claim is made.

| Route / selection                           | Mean     |
| ------------------------------------------- | -------- |
| Transliteration search, first page          | 8.40 ms  |
| Two-card chapter with three linked editions | 14.43 ms |
| One card with three linked editions         | 12.76 ms |
| Morning routine with three edition records  | 19.50 ms |

`EXPLAIN QUERY PLAN` initially showed a scan of shared document versions for candidate selection. The final reader selects candidates using the chapter release/order index, the context/role index, or the document-version identity index before evaluating visibility. Permitted passages, citations and mappings are loaded together. The actual executable served home, catalogue, chapter, single record, five print routines, search, assets, Quran/hadith routes, readiness and health. SIGTERM exited 0, the listener closed and verification passed afterward.

| Target        | Executable bytes | Result                         |
| ------------- | ---------------- | ------------------------------ |
| Linux/amd64   | 22,644,593       | Native build and execution     |
| Linux/arm64   | 21,400,007       | CGO-free cross-build           |
| FreeBSD/amd64 | 22,155,920       | CGO-free cross-build           |
| FreeBSD/arm64 | 20,819,998       | CGO-free cross-build           |

Native executable SHA-256: `d001ef34819f38d0123434a30309ffb999ba9c7abcc40501e8b002d9348aa883`. Native FreeBSD qualification and desktop/mobile visual, keyboard, counter and print-layout verification remain open. Browser discovery found no connected browser. HTTP/template checks do not establish visual fidelity. See [DUAS.md](DUAS.md#native-freebsd-check) for native reproduction.
