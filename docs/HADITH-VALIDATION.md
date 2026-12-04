> Legacy technical reference carried forward from Salafipedia. Historical measurements and private archive paths below are not new Shiapedia qualification claims. See [Shiapedia validation](VALIDATION.md) and [conversion](CONVERSION.md) for current results and commands. The original version is preserved under `legacy-salafipedia/`.

# Hadith qualification and validation

Reviewed: 2026-12-01. Baseline commit: `7b25dc0f54a46a2574bc3246fa491404fcfae0d3`. Engineering validation uses explicitly synthetic records. **Actual acquired Arabic reports: 0. Actual acquired English reports: 0. Verified real bilingual mappings: 0. Published real grading assertions: 0.** No complete canonical collection is admitted. Structural validation is not religious authentication.

## Source investigation

| Candidate                                                                                                                 | Verified finding                                                                                                                                                         | M3a disposition                                                                                                                                                                     |
| ------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| [Sunnah.com](https://sunnah.com/developers)                                                                               | Official API covers a checked portion of the provider's data; key required; offline dump described as not yet available.                                                 | No key requested. Permanent storage and all reuse rights, edition inventory, translator and snapshot completeness remain unresolved.                                                |
| [Official API specification](https://github.com/sunnah-com/api/blob/8fdbe7afcaa37abaf20e3d507522ce6c347acd2d/spec.v1.yml) | Versioned API-code specification describes authenticated, paginated access. A code revision is not a content revision or rights grant.                                   | No authenticated snapshot or page acquisition implemented without a qualified access/rights contract.                                                                               |
| [fawazahmed0/hadith-api](https://github.com/fawazahmed0/hadith-api/tree/df57907be35291c91ad6a6691180e22ca9920784)         | Twelve priority Arabic/English edition filenames confirmed by nonrecursive Git tree metadata. References cite heterogeneous providers and grading works.                 | Software Unlicense does not establish text/translation/grade permissions. No body acquired. Per-edition accuracy, translator gaps, numbering and correspondence remain unvalidated. |
| [AhmedBaset/hadith-json](https://github.com/AhmedBaset/hadith-json)                                                       | README identifies a Sunnah.com scrape; describes Arabic, English text/narrator and chapter/book identifiers. Its 50,884 total covers 17 works and is a maintainer claim. | Reuse rights, exact editions and grades unresolved. No dataset acquired or upstream script executed. Supplementary works are outside M3a acquisition authorization.                 |
| [HadeethEnc](https://hadeethenc.com/en/home/about)                                                                        | Selected explanation/translation anthology, not a complete six-collection edition. A fresh provider request returned 429; no retry/bypass.                               | Keep conditional and disabled; exact API authority, item permissions, update conditions and grading provenance remain open.                                                         |
| [Dorar official terms](https://dorar.net/index.php/api-services/terms)                                                    | Product-specific token access; bulk downloading and full-database storage prohibited; response caching limited to 24-48 hours.                                           | No permanent offline import. Its attribution, unchanged judgment and paired-report requirements would need a separately approved integration. No access request made.               |
| [IslamHouse FAQ](https://d1.islamhouse.com/html/faq.htm), [disclaimer](https://d1.islamhouse.com/html/disclaimer.htm)     | General publication/attribution statements coexist with third-party rights qualifications.                                                                               | No exact complete canonical publisher export was individually qualified. Broad site permission does not establish each modern translation's edition or rights.                      |
| [OpenITI terms](https://openiti.org/docs/Terms%20of%20Use.html)                                                           | Distinguishes project creative material from third-party material; exact edition and paratext still matter.                                                              | Work-specific Arabic qualification remains open; no English edition or six-collection completeness inferred. No corpus body acquired.                                               |

For Sunnah.com access, the owner can follow the developer page's API-key issue link at [sunnah-com/api/issues](https://github.com/sunnah-com/api/issues), describe the intended noncommercial offline library and request explicit permissions for acquisition, permanent local storage/backups, normalized indexing, Arabic/English display, quotations, printing, updates and any redistribution. Ask for exact collection/edition/translator inventories, numbering, page totals and a stable snapshot/version. A key alone is not those grants. No issue, email, publisher request or credential application was submitted on the owner's behalf.

The Git tree for Fawaz branch `1` resolved to commit `df57907be35291c91ad6a6691180e22ca9920784`. The first recursive response was truncated and was not used as a complete inventory. The nonrecursive `editions` tree `62a9b0d9c0929a111f409ec128ba1dceaa8b6670` was not truncated. It reports these file byte sizes, without downloading their bodies:

| Collection | Arabic JSON bytes | English JSON bytes |
| ---------- | ----------------- | ------------------ |
| Bukhari    | 9,770,083         | 5,181,725          |
| Muslim     | 8,685,140         | 4,296,152          |
| Abi Dawud  | 7,345,422         | 4,311,308          |
| Tirmidhi   | 7,120,806         | 3,124,797          |
| Nasa'i     | 7,152,291         | 4,033,923          |
| Ibn Majah  | 5,583,102         | 3,241,088          |

These are repository metadata measurements, not structural counts, verified coverage or artifact SHA-256 values. Git blob identifiers are not substituted for acquisition hashes. Metadata responses are retained privately in `/tmp/salafipedia-m3a.eZZzMG/fawaz-editions-tree.json`. No right to acquire the bodies was inferred from their public URLs.

## Working local export contract

The implemented adapter is **`salafipedia-hadith-jsonl-v1`**, parser **`hadith-jsonl-v1`**. This is an explicit reviewed local export format, demonstrated by deterministic synthetic fixtures. It is not advertised as a raw provider format or a substitute for provider permission. Raw Fawaz/AhmedBaset JSON and unauthenticated guessed Sunnah/HadeethEnc API endpoints are deliberately unsupported.

Each UTF-8 line is one JSON object. The first is a header:

```json
{"format":"salafipedia-hadith-jsonl-v1","collection_id":"bukhari","edition_id":"EXACT_EDITION_ID","language":"en","version":"EXACT_SOURCE_VERSION","sections":[{"id":"book-a","parent":"","kind":"book","number":"1","arabic":"","english":"SOURCE TITLE","position":1},{"id":"chapter-a","parent":"book-a","kind":"chapter","number":"1","arabic":"","english":"SOURCE TITLE","position":2}]}
```

Remaining lines are explicit records. This illustration is invented engineering prose:

```json
{"id":"synthetic-record-1","position":1,"book":"book-a","chapter":"chapter-a","numbers":[{"scheme":"provider","value":"1a"}],"passages":[{"role":"continuous","text":"SYNTHETIC catalogue description; not a hadith.","language":"en","source_id":"EXACT_SOURCE_ID","permissions":{"fetch":"allow","store":"allow","index":"allow","display":"allow","export":"deny","redistribute":"deny"}}],"url":""}
```

Replace labels only with genuinely supplied metadata; never invent missing source text. Number values and source record identifiers are JSON **strings**. Numeric JSON fields are rejected instead of being converted through floating-point arithmetic. Thus `9007199254740993`, `1a` and `12/45` survive exactly. Export identifiers must meet the documented application ID syntax; if an upstream record key contains other characters, use an explicit stable export ID and retain the genuine locator in `numbers`. Numbering schemes can contain source-specific book context, such as `in-book-1`. Do not assume a universal sequence or infer omissions from numeric gaps.

Passage roles are `continuous`, `isnad`, `matn`, `narrator`, `note` and `grade`. The first passage must identify original report text; it cannot be a note or assessment. Source-separated isnad/matn must be explicitly identified rather than inferred. All component languages and source identities must match the qualified independent edition. Artifact acquisition/storage must cover the entire artifact; component fetch/storage decisions must also be affirmative. Original body indexing/display must be permitted; optional attachments may have unknown/denied display/index/export decisions and remain private.

A grade additionally supplies `scholar`, `work`, `reference`, `revision`, `qualification` and `verification` *(`verified` or `unverified`)*, plus `grading_edition` when actually known. Exact grade wording is its unchanged `text`. A verified assertion requires a named scholar, work and reference; the exact-report review must verify that evidence. Unknown work/reference/scholar fields may remain empty for an explicitly unverified assertion. The software supplies no scholar, edition or grade. There is no application-defined sahih/da'if verdict.

Optional `relations` contain exact `target_version`, `kind` *(`translation`, `parallel`, `related`, `unresolved`)*, `evidence` and `verified`. A translation must be explicitly verified, relate different language editions of the same collection and resolve to an existing exact report version. Multiple outgoing/incoming relationships support one-to-many correspondence. Unresolved mappings remain labelled links, not bilingual text. A missing/wrong target causes the publication transaction to roll back.

## Qualification pins and bounds

A production registry source needs all normal identity, edition, publisher/translator where known, rights, evidence and review fields plus `hadith_ingestion`:

```json
{
	"collection_id":"bukhari",
	"edition_id":"EXACT_EDITION_ID",
	"language":"en",
	"version":"EXACT_SOURCE_VERSION",
	"format":"salafipedia-hadith-jsonl-v1",
	"sha256":"EXACT_LOWERCASE_SHA256",
	"bytes":123,
	"max_bytes":67108864,
	"expected_records":1,
	"inventory_sha256":"EXACT_ORDERED_INVENTORY_SHA256",
	"inventory_evidence":"GENUINE_EDITION_INVENTORY_REFERENCE",
	"conventions":"GENUINE_NUMBERING_AND_TEXT_CONVENTIONS",
	"notice":"COMPLETE_APPLICABLE_NOTICE",
	"acquisition_qualified":true,
	"coverage":"partial"
}
```

The example pins are placeholders, not an approved source. `acquisition.artifact_sha256` and `parser_version` must agree; network acquisition remains false for this contract. The logical edition must appear in the source's edition list with the correct language. An English edition requires independently attributed translators. Authors, rights evidence and affirmative fetch/storage decisions are required. Every source remains disabled at registry level; only an exact reviewed release can enable production publication. A synthetic ID/marker cannot qualify a real edition.

Compute the artifact hash/size with `sha256sum` and `wc -c` *(`sha256` on FreeBSD)*. Inventory SHA-256 hashes the ordered explicit record IDs, each followed by one LF byte. It must be independently checked against the actual edition inventory, not calculated from a suspect file and then treated as proof of completeness. Coverage may be accurately partial. No Go source edit is needed to import a qualified compatible local edition through an external manifest.

Bounds are per source: exact bytes/hash, maximum 256 MiB ceiling, at most 100,000 reports, 5,000 sections, 16 numbering entries and 128 components per report, 64 relationships per record, 1 MiB JSON line and 256 KiB original passage. The 256 MiB value is a ceiling, not an automatic allocation or a default permission; use the smallest reviewed `max_bytes` that accommodates the exact source. Quran limits remain 16 MiB ceiling/4 MiB selected sources. A streaming 1,000-record synthetic artifact exceeds 16 MiB and demonstrates the need for a distinct hadith bound. Duplicate keys, unknown fields, excessive nesting, invalid UTF-8, lone surrogate escapes, unsafe URLs, malformed number syntax and ownership/order errors fail validation. JSON/XML supplied scripts are never executed; XML is not accepted by this adapter.

Acquisition writes bounded chunks to a private temporary file and verifies hash/size before linking immutable artifacts. Parsing holds one record plus bounded inventory/number identity sets, not a full collection of bodies. Cancelled acquisition/staging does not publish. API checkpoint/resume is deferred because no authenticated, permitted paginated provider snapshot has been qualified; pretending to resume an unqualified API would not establish completeness.

## Review and publication

For a separately qualified local export and reviewed external manifest:

```sh
./bin/shiapedia migrate --manifest /private/manifest.json --data-dir /private/library --timeout 2m
./bin/shiapedia import --source EXACT_SOURCE_ID --file /private/edition.jsonl \
	--dry-run --manifest /private/manifest.json --data-dir /private/library --timeout 5m --json
./bin/shiapedia import --source EXACT_SOURCE_ID --file /private/edition.jsonl \
	--manifest /private/manifest.json --data-dir /private/library --timeout 5m --json
./bin/shiapedia import report --run RUN_ID --manifest /private/manifest.json --data-dir /private/library
./bin/shiapedia import revalidate --run RUN_ID --manifest /private/manifest.json --data-dir /private/library --timeout 5m
```

After actual human review of the exact original export, inventory, all notes/grades, numbering and relationship evidence:

```sh
./bin/shiapedia import approve --run RUN_ID --report-sha256 EXACT_REPORT_HASH \
	--reviewer 'ACTUAL REVIEWER NAME' --attest-reviewed --authorize-publication \
	--manifest /private/manifest.json --data-dir /private/library --timeout 5m
./bin/shiapedia import promote --run RUN_ID \
	--manifest /private/manifest.json --data-dir /private/library --timeout 5m
./bin/shiapedia verify --manifest /private/manifest.json --data-dir /private/library --timeout 5m
```

No production approval command was executed here. Dry runs cannot be approved. Promotion rehashes/reparses the artifact, checks staged digests, exact report/review, source/edition/collection ownership and current rights, then publishes provenance, records, components, numbers, grades, crosswalks, active pointer and FTS atomically. Idempotent imports reuse an unchanged run. Updated artifacts produce new reports and require renewed review. Diffs distinguish body, note, narrator, grading, numbering, mapping and ordering changes; common addition/removal counts cover all records while example key lists are bounded to 100. Metadata changes are reported separately. Historical text and artifact hashes remain retained.

## Engineering evidence and open gates

Executed commands, measurements, retained synthetic report hashes and build results are recorded in [PROGRESS.md](PROGRESS.md). Tests exercise the actual production store, HTTP routes and shared rights workflow, including malformed inputs, exact UTF-8, explicit mappings, multiple assessments, restricted content, atomic rollback, migrations, offline reading and Quran regressions. Synthetic measurements are engineering overhead only, not evidence of canonical-edition accuracy or search relevance.

Full M3a content acceptance requires individually qualified Arabic and English editions for every priority collection, actual counts against edition-specific inventories, verified cross-language correspondence and exact human approval. The owner must decide whether to pursue provider credentials/permissions or supply an authorized local export, and name actual reviewers. Native FreeBSD execution, browser visual review, Quran transliteration and existing Quran human approval remain open. No M3b or supplementary acquisition is authorized.
