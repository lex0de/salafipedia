> Legacy technical reference carried forward from Salafipedia. Historical measurements and private archive paths below are not new Shiapedia qualification claims. See [Shiapedia validation](VALIDATION.md) and [conversion](CONVERSION.md) for current results and commands. The original version is preserved under `legacy-salafipedia/`.

# Quran validation and content acceptance

Date: 2026-11-30. **Two complete acquired editions passed structural/provider consistency checks; zero production Quran editions have been approved or published.** No complete independently reviewed, permission-cleared transliteration was acquired. Full M2 content acceptance remains open. Structural validation and engineering tests are not certification of religious accuracy.

## Exact acquired artifacts

| Field             | Arabic                                            | English                                                    |
| ----------------- | ------------------------------------------------- | ---------------------------------------------------------- |
| Provider          | Tanzil Project                                    | QuranEnc                                                   |
| Edition           | Uthmani Hafs                                      | English Translation - Hilali and Khan                      |
| Logical ID        | `tanzil-uthmani-hafs`                             | `quranenc-hilali-khan-english`                             |
| Provider version  | 1.1                                               | 1.1.3, CSV transcript 1.1.3-csv.1                          |
| Format            | Official XML with marks, sajdah and tatweel       | Official versioned CSV including original footnotes        |
| Bytes             | 1,541,387                                         | 1,624,620                                                  |
| Acquired UTC      | 2026-11-30 16:38:57                               | 2026-11-30 18:35:07                                        |
| Verse coverage    | 114 surahs / 6,236 numbered ayat                  | 114 surahs / 6,236 numbered records                        |
| Openings / notes  | 112 explicit unnumbered headings / no note blocks | No separate headings / 719 nonempty original note fields   |
| Human review      | Awaiting exact-artifact review                    | Awaiting exact-artifact review                             |
| Publication       | Not approved or promoted                          | Not approved or promoted                                   |

Arabic SHA-256:

```text
8c5aeae20363a98f6963720d29fce040ca8b56a8e75f8b564c257fce7f6d0417
```

English SHA-256:

```text
819ba5c14495ebd37c0b12005ed5d145bf9bdbfa0943e9224ac26cf077e3c9f8
```

Exact acquisition URLs, notices, conventions, known conditions and conditional grants are recorded in `sources/manifest.json`. The Arabic acquisition timestamp and completed English timestamp above are retained from the original acquired files. An earlier 30-second English attempt stopped at 1,097,710 bytes; it was not accepted as a complete artifact or substituted for the successful file.

## Persistent private review material

The stopped private review database, immutable artifacts, matching manifest and exact reports were retained outside Git at:

```text
/home/lex0de/.local/share/salafipedia-m2-review-20261130/
	library.sqlite
	manifest.json
	artifacts/sha256/8c5aeae20363a98f6963720d29fce040ca8b56a8e75f8b564c257fce7f6d0417
	artifacts/sha256/819ba5c14495ebd37c0b12005ed5d145bf9bdbfa0943e9224ac26cf077e3c9f8
	reports/arabic.json
	reports/english.json
```

The directory is 0700; files are 0600. Verification after the stopped copy passed. No production review row or publication was created. Two earlier parser-v2 runs remain private history in the database; use the parser-v3 IDs below. They are not interchangeable reports. The copied SQLite database is 11,517,952 bytes with four staged runs and no published Quran records; artifact files deduplicate identical source bytes. These are local review materials, not an approved distributable corpus.

| Current report | Run ID                             | Exact report SHA-256                                               |
| -------------- | ---------------------------------- | ------------------------------------------------------------------ |
| Arabic         | `55231b4c0e3453769131ec8034d0374e` | `9fe4e39686e6761fdb600896937101093349333f3c8b0bab4461a9af0f548d47` |
| English        | `d5f281e93c686d0ebe250cd3dc420191` | `17e74bb1d60046e71a4668038bf952708820f88e392340365dab1bf8805b59a5` |

Both reports use parser `quran-v3` and registry SHA-256:

```text
25ff224cac61d230cd0658c78deb58e55cf4968f3006927848015dee4be3201e
```

Export/verify the exact report bytes, including the trailing newline:

```sh
quran_review_dir=/home/lex0de/.local/share/salafipedia-m2-review-20261130
./bin/shiapedia import show --run 55231b4c0e3453769131ec8034d0374e --data-dir "$quran_review_dir"
./bin/shiapedia import report --run 55231b4c0e3453769131ec8034d0374e --data-dir "$quran_review_dir" > /tmp/arabic-report.json
./bin/shiapedia import report --run d5f281e93c686d0ebe250cd3dc420191 --data-dir "$quran_review_dir" > /tmp/english-report.json
sha256sum /tmp/arabic-report.json /tmp/english-report.json
sha256sum "$quran_review_dir"/artifacts/sha256/*
./bin/shiapedia verify --data-dir "$quran_review_dir" --timeout 30s
```

Use `umask 077` before exporting private files. For another host, copy these private materials only within the applicable storage rights, or acquire/stage independently using [INGESTION.md](INGESTION.md). New runs get different IDs/report hashes even for identical source bytes; approve the actual newly generated report, never a hash copied from this document. A changed parser or applicable source specification requires a new run. Unrelated registry updates can revalidate unchanged source evidence without changing these report bytes; see the M3a procedure below.

## Structural and original-text checks

Each complete parser stream validated all 114 expected per-surah counts and all 6,236 unique explicit surah/ayah keys. No missing, extra, duplicate or out-of-order record passed. QuranEnc's original global IDs are sequential and retained separately; Tanzil records retain their surah/ayah locator. Inputs must be valid UTF-8 and bounded. Text, openings, original footnote fields and upstream IDs contribute to canonical keyed record hashes. A dataset digest binds the ordered list of explicit keys and record hashes; source bytes have a separate artifact digest. Original fields are not Unicode-, newline- or search-normalized.

The complete Arabic keyed dataset digest is:

```text
d16a1847a8b0e05a9732f965fd67888e8e7ab6407442cc60617bd6867f1fd7a7
```

The complete English keyed dataset digest is:

```text
f9235fe959fb2a5fbd130dc48675e464de9eb86207017e468ceb31a27a499625
```

These hashes cover parsed records, including source numbering/openings/notes, rather than only religious body strings. Original passage hashes independently cover each exact UTF-8 string. Reports retain all 114 counts and selected record digests for 1:1, 1:2, 1:6, 1:7, 2:255, 9:1, 27:30, 112:1-4 and 114:6. They also contain first-import additions of all 6,236 keys and no removals/changes. Updated imports compare existing originals/notes/headings and metadata by explicit key.

## Basmalah investigation

The first Arabic staging run failed at 95:1 because an initial validator required every unnumbered opening to equal 1:1. The original artifact was not edited. Tanzil's [primary explanation](https://tanzil.net/docs/a_note_on_bismillah) documents the added shadda on ba in openings 95 and 97. Inspection found 110 ordinary headings and two special forms, all explicit source fields. The parser/validator was revised and versioned to preserve these variants with review warnings.

Validated conventions are: numbered 1:1 remains Al-Fatihah's original basmalah; 112 ordinary-surah first verses have explicit unnumbered headings; At-Tawbah 9:1 has no heading; 27:30 retains its numbered internal occurrence. No basmalah was stripped, synthesized or silently corrected. The final Arabic report explicitly warns about the two documented source variants and the remaining human review requirement.

## Independent official-format comparisons

An official Tanzil TXT-2 export using the same Uthmani/marks/sajdah/tatweel selection was acquired for consistency comparison. Its SHA-256 is:

```text
6933e133dd56db778c801bf738848454e43648105a151e8d84d86a7cae39ec5f
```

All 6,236 TXT records matched XML by explicit key. For records with a source `bismillah` field, comparison used that exact field, the provider's documented single separating space and the exact verse field. It did not remove a guessed prefix from either source. The raw TXT retained its own copyright block privately.

Twelve QuranEnc official API responses were acquired for 1:1, 1:2, 1:6, 1:7, 2:255, 9:1, 27:30, 112:1, 112:2, 112:3, 112:4 and 114:6. Their source IDs, keys, complete translation strings and complete footnote strings match the CSV fields exactly, with no normalization. This includes multiple footnoted records. The checks demonstrate provider/export consistency; a human must still review accurate religious presentation and conventions.

Reproduce this optional offline comparison without downloading through a test:

```sh
SHIAPEDIA_QURAN_VALIDATION_DIR=/private/provider-comparisons \
	go test -count=1 -v ./internal/ingest/quran
```

The directory must contain `tanzil-uthmani.xml`, `tanzil-uthmani.txt`, `hilali-khan-complete.csv` and the twelve `quranenc-SURAH-AYAH.json` responses. Acquire only the qualified official exports and API `https://quranenc.com/api/v1/translation/aya/english_hilali_khan/SURAH/AYAH`. The TXT uses the XML acquisition selection with `outType=txt-2`. Preserve exact files; the test never fetches, rewrites or approves content. This session's comparison files remain in `/tmp/salafipedia-m2.lakF0P`; retain them privately before temporary-directory cleanup if needed. Without the environment variable only this external comparison test skips; deterministic synthetic pipeline tests still run normally.

## Review and activation commands

The owner must arrange actual qualified review of the complete artifacts, 719 full original note fields, attribution, source conventions and provider conditions. No reviewer credentials, publication details or review date has been invented. Only after the review has occurred, replace the name yourself and execute these exact current-run commands:

```sh
quran_review_dir=/home/lex0de/.local/share/salafipedia-m2-review-20261130
./bin/shiapedia import approve --run 55231b4c0e3453769131ec8034d0374e \
	--report-sha256 9fe4e39686e6761fdb600896937101093349333f3c8b0bab4461a9af0f548d47 \
	--reviewer 'ACTUAL REVIEWER NAME' --attest-reviewed --authorize-publication \
	--data-dir "$quran_review_dir" --timeout 2m
./bin/shiapedia import approve --run d5f281e93c686d0ebe250cd3dc420191 \
	--report-sha256 17e74bb1d60046e71a4668038bf952708820f88e392340365dab1bf8805b59a5 \
	--reviewer 'ACTUAL REVIEWER NAME' --attest-reviewed --authorize-publication \
	--data-dir "$quran_review_dir" --timeout 2m
./bin/shiapedia sources check --source quranenc-hilali-khan --online --data-dir "$quran_review_dir" --timeout 2m
./bin/shiapedia import promote --run 55231b4c0e3453769131ec8034d0374e --data-dir "$quran_review_dir" --timeout 2m
./bin/shiapedia import promote --run d5f281e93c686d0ebe250cd3dc420191 --data-dir "$quran_review_dir" --timeout 2m
./bin/shiapedia verify --data-dir "$quran_review_dir" --timeout 30s
./bin/shiapedia serve --data-dir "$quran_review_dir"
```

These approval/promotion commands have **not** been executed for real content. If the provider now reports a newer version, stop and follow renewed acquisition/diff/review; do not bypass the current-version condition. The Arabic and English editions can be admitted independently with missing roles labelled. This still cannot close the complete three-edition gate without a qualified transliteration.

## Measurements and limitations

Native Linux/amd64, AMD Ryzen 7 6800HS, Go 1.27.4, CGO disabled. `/usr/bin/time -v` measured the final local-file acquisition, artifact verification and complete staging/report transactions, with already cached OS input files:

| Actual acquired edition | Wall time | Peak resident memory |
| ----------------------- | --------- | -------------------- |
| Tanzil Uthmani 1.1      | 0.18 s    | 24,588 KiB           |
| Hilali-Khan 1.1.3       | 0.18 s    | 24,384 KiB           |

These are staging measurements, not network duration or admitted publication benchmarks. The private review database has 11,517,952 bytes because it retains two generations of staged parser runs. The two deduplicated original artifacts total 3,166,007 bytes. An earlier fresh database with one run per edition was 5,898,240 bytes. No actual Quran text has an FTS publication index yet; admitted-corpus search relevance, full-corpus publication duration and reader latency remain unmeasured until approval.

For engineering overhead only, `CGO_ENABLED=0 go test -v ./internal/store -run '^$' -bench '^BenchmarkSyntheticQuran$' -benchtime=50x -count=1` measured one invented 6,236-record English-shaped edition plus the six M1b development records. Its database was 15,843,328 bytes and FTS shadow tables occupied 483,328 bytes. Mean times were 1.75 ms per verse, 1.76 ms per four-record short surah, 6.38 ms per 286-record long surah and 57.38 ms per common-term search returning the first 20 matches. Parallel verse throughput averaged 0.707 ms/op across the four-connection reader pool. These are synthetic microbenchmarks under concurrent development load, not real-corpus relevance evidence, percentile guarantees or memory recommendations.

HTTP smoke tests used the actual standalone executable on a private unadmitted library: catalogue/readers/empty states, source pages, reference redirects/range errors, search, CSS, liveness and readiness responded correctly, followed by SIGTERM exit 0 and a closed listener. Full synthetic Quran reader/search/rights paths also run through production HTTP-handler integration tests. Browser discovery/troubleshooting found no connected browser, so desktop/mobile layout, keyboard interaction, Quranic shaping and print output remain visually unverified. Local character-set coverage of the acquired Arabic file is not a substitute for that review.

Full native/cross-build/test/security results are recorded in [PROGRESS.md](PROGRESS.md). No FreeBSD host was accessed; native FreeBSD acceptance remains open. No M3a subsystem, unrelated corpus, public deployment, commit or push was performed.

## M3a preservation and revalidation

M2 engineering was approved for M3a development; Quran human approval and transliteration remain open. Migrations 001/002 and parser `quran-v3` are unchanged. Registry revision 3 retains both acquired Quran source specifications exactly. The original directory, reports, artifacts and review states were not modified. Its database SHA-256 remains `d55570bb90792a766cec3877985f5c1e3314a704c23e8433401fb693ef0356eb`; manifest and artifact/report hashes remain those recorded above.

Schema 003 and a registry revision need an explicit stopped-service migration before using the new executable. Preserve the M2 archive and work on a new private copy. The M2 command blocks above are historical; set `quran_review_dir` to the new copied directory when using the M3a binary:

```sh
umask 077
quran_original_dir="$HOME/.local/share/salafipedia-m2-review-20261130"
quran_review_dir="$HOME/.local/share/salafipedia-quran-review-m3a"
# The destination must not already exist. Choose another new name if needed.
test ! -e "$quran_review_dir" || exit 1
cp -Rp "$quran_original_dir" "$quran_review_dir"
./bin/shiapedia migrate --data-dir "$quran_review_dir" --timeout 30s
./bin/shiapedia import revalidate --run 55231b4c0e3453769131ec8034d0374e \
	--data-dir "$quran_review_dir" --timeout 30s
./bin/shiapedia import revalidate --run d5f281e93c686d0ebe250cd3dc420191 \
	--data-dir "$quran_review_dir" --timeout 30s
./bin/shiapedia import report --run 55231b4c0e3453769131ec8034d0374e \
	--data-dir "$quran_review_dir" > "$quran_review_dir/reports/arabic-revalidated.json"
./bin/shiapedia import report --run d5f281e93c686d0ebe250cd3dc420191 \
	--data-dir "$quran_review_dir" > "$quran_review_dir/reports/english-revalidated.json"
sha256sum "$quran_review_dir"/reports/*revalidated.json
./bin/shiapedia verify --data-dir "$quran_review_dir" --timeout 30s
```

Use `sha256` instead of `sha256sum` on FreeBSD. Revalidation must return success and the exported report hashes must remain `9fe4e39686e6761fdb600896937101093349333f3c8b0bab4461a9af0f548d47` and `17e74bb1d60046e71a4668038bf952708820f88e392340365dab1bf8805b59a5`. No review row or publication is created. A real source/parser change must not be forced through this compatibility path; stage the retained artifact against a newly qualified compatible specification and inspect the actual new report. Actual human approval and the unchanged QuranEnc current-version condition are still required before publication.

The provider's retained terms specify latest-version updating without a 24-hour interval. The existing daily expiry remains enforced while the owner reviews the operational proposal in [SOURCES.md](SOURCES.md#m3a-hadith-qualification-and-quranenc-policy-review). No undocumented grace period or offline exemption was introduced.
