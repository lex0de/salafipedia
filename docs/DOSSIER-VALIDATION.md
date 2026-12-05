> Legacy technical reference carried forward from Salafipedia. Historical measurements and private archive paths below are not new Shiapedia qualification claims. See [Shiapedia validation](VALIDATION.md) and [conversion](CONVERSION.md) for current results and commands. The original version is preserved under `legacy-salafipedia/`.

# M5b dossier validation

## Exact production preservation

The canonical library was inspected read-only at `$HOME/.local/share/salafipedia-production`. It contained schema 006, registry revision 7, 6,236 Tanzil records, 6,236 Hilali-Khan records, 50 Arabic OpenITI Wasitiyyah reading units and 22 external catalogue entries. Twelve external entries are IslamQA language-specific. The canonical database remained 40,202,240 bytes with SHA-256 `fa3798ae23cbfc727ecbdac967d7308daa4856a1a05b0ee30212b4d9e2019648`.

The application copied the stopped production library and migrated the private copy to schema 007. Verification and a row-by-row comparison found all 3 source revisions, 3 artifacts, 3 import runs/reports, 3 approvals/admissions/releases, the provider verification record, 12,522 document versions and citations, 13,241 original passages and 22 external records identical. All three original artifact digests matched the private copy. The separate M2 and M4a archives and the Osoul PDF retained their established hashes. No artifact was reacquired. [Production release identities and exact report hashes](PRODUCTION-LIBRARY.md#existing-production-state)

## Real and synthetic demonstrations

The private production copy has **one unpublished revision awaiting review** and **zero dossier publications**. The canonical library has **zero dossiers**. The real draft, `al-ikhlas-reference-study` revision 1, is a reference and edition exercise with four individually selected Tanzil ayat, four individually selected Hilali-Khan translations and two original English note fields from 112:1–4. The picks used both Arabic-Indic and Western digits, separate edition scopes, and unchanged exact source records. The CLI showed original text, available notes, translator and edition metadata and versioned source context. The revision digest is:

```text
252ccf28ba56209ad837b054c1af47cba08b4cb698d724d81b5e27aa1067c99e
```

Structurally validated and submitted for review. No named review or publication event exists. Reading the draft through its public revision URL returned 404, and neither search nor topic routes exposed it. It makes no substantive doctrinal claim. Its private authoring file, source-selection data and terminal review preview are retained under `$HOME/.local/share/salafipedia-m5b.3bNC7u`.

An isolated synthetic library has **one published synthetic dossier**. It uses an invented Arabic catalogue passage with approved test export rights and one curated IslamQA metadata link. The shell exercised submission, a named synthetic review and separate explicit synthetic publication. HTTP exercised the catalogue, exact revision URL, context reader, independent evidence citation, external metadata and printable view. Separate automated fixtures exercised print denial, withdrawal, changes requested, cancellation, historical citations, source release changes, permission revocation, QuranEnc-shaped freshness expiry and private search exclusion.

## Measured performance

Warm loopback requests on Linux/amd64 with Go 1.27.4, an AMD Ryzen 7 6800HS and local NVMe storage. Most rows measure 24 requests each. Terminal validation includes process startup over 20 samples.

| Measured route or operation                          | Median ms | p95 ms |
| ---------------------------------------------------- | --------- | ------ |
| Production empty dossier catalogue                   | 0.42      | 0.54   |
| Synthetic published dossier catalogue                | 5.80      | 7.06   |
| Synthetic dossier reader                             | 4.14      | 4.86   |
| Synthetic versioned source context                   | 15.21     | 18.71  |
| Synthetic permission-sensitive citation lookup       | 6.23      | 8.72   |
| Production Quran source context                      | 11.05     | 12.49  |
| Synthetic global search with dossier results         | 10.63     | 11.36  |
| Synthetic Evidence Finder with dossier results       | 9.54      | 10.57  |
| Production Evidence Finder lexical search            | 112.11    | 120.89 |
| Real al-Ikhlas draft validation                      | 19.13     | 21.93  |

The production and synthetic mixed run used 48 requests and four workers. It reached 39.64 requests/s, 13.86 ms median and 313.06 ms p95. The separate production-only comparison used the M5a six-route shape over 36 requests and four workers. It reached 22.42 requests/s, 215.99 ms median and 309.78 ms p95. Both final concurrent samples leave the 300 ms objective open. The production and synthetic HTTP processes peaked at 76,660 KiB and 33,660 KiB RSS. The migrated production copy with its private draft used 40,321,024 database bytes. The synthetic database used 1,638,400 bytes. Dossier FTS shadow pages used 20,480 bytes in each database. The production copy held zero editorial index rows.

SQLite query-plan inspection showed a bounded candidate set, composite lookup on passage version/ordinal, keyed citation lookup and primary-key passage joins. Local targets, external targets and terminal context load in bounded batches. The empty dossier catalogue avoids preparing the deeper dependency search query. Existing production Evidence Finder coverage remains more expensive than dossier reads. Large public collections and operational load qualification belong to M6.

## Reproduce the private review inspection

Use the retained copy and original draft if available. These commands have no authoring or approval side effects.

```sh
export SHIAPEDIA_DATA_DIR="$HOME/.local/share/salafipedia-m5b.3bNC7u/production-copy"
./bin/shiapedia dossiers list
./bin/shiapedia dossiers pick --record '112:1-4' --source tanzil-uthmani-hafs
./bin/shiapedia dossiers pick --record '112:1-4' --edition quranenc-hilali-khan-english
./bin/shiapedia dossiers show --id al-ikhlas-reference-study
./bin/shiapedia dossiers validate --id al-ikhlas-reference-study
./bin/shiapedia verify --timeout 2m
```

These commands need the same admitted versions and any applicable current verification. Use the verified private-copy authoring procedure for a fresh demonstration. [Authoring guide](DOSSIER-AUTHORING.md)

## Visual verification

Native Firefox was inspected at 1,280 and 390 pixels. The synthetic catalogue and reader were checked for keyboard focus, Arabic direction and combining marks, original and editorial separation, no horizontal scroll at the narrow WebDriver width, 200% layout zoom and the explicit permitted print page. The local smoke servers used loopback only. Native FreeBSD and hosted CI remain outstanding.

## Executed checks

`CGO_ENABLED=0 go test -count=1 ./...` passed the complete native suite. `go test -race -count=1 -timeout 20m ./...` passed all packages. The store package took 725.695 s and the web package took 282.487 s. Targeted race follow-up on the final delivery code passed dossier storage, HTTP, CLI, authoring and provider-freshness cases. `go vet ./...`, `go mod verify`, formatting verification and `git diff --check` passed. The bounded `FuzzAuthoring` run passed after 68,975 executions. `govulncheck -test ./...` reported no vulnerabilities.

Native terminal and HTTP smoke checks exercised the private production copy and the separate synthetic catalogue. Both loopback servers exited cleanly on SIGTERM. No network call was needed to read dossiers or run local search.

## Native and cross-compiled executables

| CGO-free target   | Bytes      | Outcome                      |
| ----------------- | ---------- | ---------------------------- |
| Linux/amd64       | 23,906,743 | Built and exercised natively |
| Linux/arm64       | 22,477,949 | Cross-compiled               |
| FreeBSD/amd64     | 23,406,038 | Cross-compiled               |
| FreeBSD/arm64     | 21,895,924 | Cross-compiled               |
