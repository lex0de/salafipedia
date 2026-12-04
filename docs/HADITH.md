> Legacy technical reference carried forward from Salafipedia. Historical measurements and private archive paths below are not new Shiapedia qualification claims. See [Shiapedia validation](VALIDATION.md) and [conversion](CONVERSION.md) for current results and commands. The original version is preserved under `legacy-salafipedia/`.

# Hadith library

M3a implements a shared-database, offline hadith subsystem. Content admission is separate from engineering: **no real Arabic or English hadith edition has been acquired, approved or published**. All six canonical collections remain unavailable pending individual rights, edition, coverage and editorial qualification. Development records contain invented catalogue prose, never invented prophetic quotations or assessments attributed to real scholars.

## Collections and editions

The initial catalogue orders Sahih al-Bukhari, Sahih Muslim, Sunan Abi Dawud, Jami al-Tirmidhi, Sunan al-Nasa'i *(`al-Mujtaba`)* and Sunan Ibn Majah. Collection identities are independent of editions and numbering. Compiler/title metadata is navigation metadata, with [Sunnah.com's collection catalogue](https://sunnah.com/) as its source. Future works can use the same schema; their acquisition has not been authorized in this milestone.

Arabic and English editions have independent source, logical edition, release, upstream version, artifact, translator, original passages and document-version identities. The catalogue reports each edition's actual currently readable count and its reviewed `partial` or `complete` inventory scope. It does not add Arabic/English counts into a collection total. A complete flag means the reviewed export matches its explicitly pinned edition inventory; it is not certification of religious accuracy or complete correspondence with another edition.

Original continuous reports remain continuous. Only explicit source fields may be called isnad, matn or narrator. Notes and multiple attributed grades remain separate passages. Raw JSONL artifacts and canonical original record containers are private and immutable; normalized search fields are derived separately.

## Browsing

Implemented routes:

```text
/hadith
/hadith/{collection}
/hadith/{collection}/{edition}
/hadith/{collection}/{edition}/books
/hadith/{collection}/{edition}/books/{book}
/hadith/{collection}/{edition}/books/{book}/chapters/{chapter}
/hadith/{collection}/{edition}/reports/{document}?version={version}
```

The explicit `reports` segment avoids collisions with book navigation. A report's original identifier, including slashes, is stored exactly; its URL uses a stable opaque document ID instead of treating that identifier as a path. Book/chapter route IDs are bounded export identifiers. Report lists preserve supplied position, with 50 records per page and a validated `after` position. Source section metadata is bounded at 5,000 entries. No chapter renders an unbounded report collection.

Readers show source numbering, bibliographic fields, the revision actually read, original passages, separately attributed grades, source links, original notes, previous/next reports and the containing book. Arabic uses `lang="ar" dir="rtl"`; all imported strings are escaped and isolated. No external font, script, analytics or network request is needed. Browser shaping, mobile layout, keyboard and print inspection remain separate manual gates.

Reading modes are Arabic, English and bilingual. A second language appears only through an explicit verified `translation` relationship to an exact target version, with both versions independently permitted. Multiple possible correspondences require selection; parallel, related and unresolved relationships remain labelled links. There is no matching by array position, equal numeric identifiers or text similarity. Existing historical links resolve the cited version or fail closed; they never silently choose a newer release.

## References and search

The global search resolves curated collection aliases before lexical search. Examples are syntax examples, not claims about the report texts:

```text
Bukhari 1
Sahih al-Bukhari 1a
البخاري ١b
Muslim 1907a
Abu Dawood 1035
Tirmidhi 2516
Nasai 4990
Ibn Majah 224
Bukhari [EDITION_ID;provider] 12/45
Bukhari Book 1 Hadith 1
```

Western, Arabic-Indic and Persian digits are normalized only for lookup. The `book` syntax uses the explicitly supplied `in-book-N` numbering scheme; it does not manufacture that scheme when an edition lacks it. Bare references show available edition/numbering choices. A uniquely resolved reference redirects to its exact report version. Unknown aliases remain ordinary lexical searches. Malformed recognized numbers return HTTP 400. Existing Quran references retain their behavior.

`/search` accepts `corpus=hadith`, `edition`, `collection`, `book`, `chapter`, `language`, `narrator`, `scholar` and `grade`. Book/chapter values are export IDs. Narrator, scholar and grade filters match exact supplied fields. Filtering a grade requires a named scholar and a verified attribution; it is never an application authenticity verdict. Multiple assessments and disagreements remain distinct. Unverified assessments are labelled and do not qualify a verified grading-authority filter.

The existing FTS5 tokenizer and conservative normalization are unchanged. Original exact-phrase mode additionally checks the unchanged substring. Search groups passages by report, retains the matching original passage/role, shows permitted attributed assessments and orders deterministically by document ID. It has bounded cursors, result counts, concurrency, timeouts and cancellation. Rank is not religious significance. A query can appear in its own input field; that is not evidence that restricted content was returned.

## Citations and permissions

Full references include collection, compiler where recorded, source book/chapter labels, all supplied numbering schemes, edition, translator where recorded, upstream revision, source and immutable document/version permalink. Missing pages or publication dates are not invented. Grading citations retain the actual scholar, work, reference, assertion revision, qualification, provider and verification label.

Metadata-only reference copying does not export a body. Arabic/English and bilingual quotation controls include permitted original bodies and notes with full attribution. Every visible component must permit export for a complete edition quotation or application print view. Each grading copy control separately checks its export decision. The app cannot prevent operating-system copying of text already displayed; applicable provider terms still govern it.

Notes, narrators and grade components have independent storage, indexing, display and export decisions, intersected with their source and edition grants. Unknown is denied. A blocked grade cannot leak through search summaries, attribution filters, generic readers or the dedicated reader. Relationships require both exact versions to remain readable. Withdrawing a translation does not authorize showing it beside a permitted Arabic report.

The current local contract permits components only from the edition's qualified source. A separate provider's grading dataset needs its own qualified edition/artifact and explicit relationship; an imported `source_id` cannot borrow another provider's grant. There is no bulk redistribution route, HTML trust, anonymous administration or automated hadith authentication.

## Import and update

See [INGESTION.md](INGESTION.md) for shared acquisition/review commands and [HADITH-VALIDATION.md](HADITH-VALIDATION.md) for the exact local export contract, source findings, validation and current acceptance record. No raw Fawaz, AhmedBaset, Sunnah.com or HadeethEnc network importer is advertised. Their unresolved rights/access/edition contracts make a functional local, explicitly qualified export safer than a guessed provider adapter.

Explicit development demonstration:

```sh
./bin/shiapedia migrate --data-dir ./data/hadith-development --timeout 30s
./bin/shiapedia dev hadith-fixtures --confirm-synthetic \
	--data-dir ./data/hadith-development --timeout 30s
./bin/shiapedia verify --data-dir ./data/hadith-development --timeout 30s
./bin/shiapedia serve --data-dir ./data/hadith-development
```

This command creates the development marker and M1 synthetic samples if the library is empty, then uses the real acquire, stage, synthetic review and atomic promotion workflow for two six-record invented editions. Only their first report has an explicit bilingual correspondence; equal numbers elsewhere deliberately establish none. Two invented assessments belong to invented reviewers. One denied note tests isolation. The command is repeatable in that development database and cannot enable a production source. Existing production content causes refusal.

## Native FreeBSD acceptance

Cross-compilation is not native qualification. On an authorized, already provisioned FreeBSD host, use Go 1.27.4 without privilege changes:

```sh
umask 077
go version
go mod verify
CGO_ENABLED=0 go test -count=1 ./...
go vet ./...
CGO_ENABLED=0 go build -trimpath -o /tmp/salafipedia ./cmd/shiapedia
sha256 /tmp/salafipedia
hadith_native_dir=$(mktemp -d /tmp/salafipedia-hadith.XXXXXX)
/tmp/salafipedia migrate --data-dir "$hadith_native_dir" --timeout 30s
/tmp/salafipedia dev hadith-fixtures --confirm-synthetic --data-dir "$hadith_native_dir" --timeout 30s
/tmp/salafipedia verify --data-dir "$hadith_native_dir" --timeout 30s
/tmp/salafipedia serve --data-dir "$hadith_native_dir" \
	--listen 127.0.0.1:18080 --base-url http://127.0.0.1:18080 &
hadith_native_pid=$!
```

Once the server reports ready, inspect `/`, `/hadith`, `/hadith/bukhari`, `/hadith/bukhari/synthetic-hadith-ar/books/book-a/chapters/chapter-a` and a linked report. Check bilingual mapping only for the first record, exact version citations, print, RTL/LTR and unavailable collections. If curl is already installed:

```sh
curl -fsS http://127.0.0.1:18080/healthz
curl -fsS http://127.0.0.1:18080/readyz
curl -fsS --get --data-urlencode 'q=نص تجريبي' --data-urlencode 'corpus=hadith' http://127.0.0.1:18080/search
curl -fsS --get --data-urlencode 'q=Bukhari 1a' http://127.0.0.1:18080/search
curl -fsS http://127.0.0.1:18080/quran/112
kill -TERM "$hadith_native_pid"
wait "$hadith_native_pid"
/tmp/salafipedia verify --data-dir "$hadith_native_dir" --timeout 30s
```

Record native OS and architecture, exit codes, closed listener, database integrity, UTF-8 preservation, offline behavior and rendered UI checks. Use `./scripts/qualify-native.sh` for the full native suite, including the supported race run with a 35-minute test timeout. [Native qualification procedure](FREEBSD-QUALIFICATION.md)
