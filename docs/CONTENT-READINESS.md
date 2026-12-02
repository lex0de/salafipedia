# Content admission queue

At the M4b checkpoint, production publication is zero for Quran, hadith and duas. The private classical library has one published Arabic Wasitiyyah edition with 50 readable units. The two Quran originals already exist. Start with them. Architecture approval, structural checks and synthetic reviews do not constitute approval of a religious edition.

## 1. Tanzil Arabic and 2. Hilali-Khan English

**Owner:** select a qualified reviewer and authorize publication after the reviewer checks each exact report. **Reviewer:** compare the Arabic Uthmani Hafs 1.1 source, openings and sajdah/orthographic marks; for Hilali-Khan 1.1.3 check meanings, all bracketed material, original footnotes, transcript and credits. Both runs contain 114 surahs and 6,236 numbered ayat. The Arabic file has 112 unnumbered headings; the English CSV has 719 nonempty note fields. The edition notices and previously accepted provider conditions still apply. No new download or repeat review of an unchanged, already approved run is needed.

The stopped originals are in `~/.local/share/salafipedia-m2-review-20261130/`. Inside are `artifacts/sha256/`, `reports/arabic.json`, `reports/english.json` and the matching database. Use a **new** private copy for review. Full artifact digests, key comparisons and notices are in [QURAN-VALIDATION.md](QURAN-VALIDATION.md).

```sh
umask 077
archive="$HOME/.local/share/salafipedia-m2-review-20261130"
review="$HOME/.local/share/salafipedia-review-m3b"
test ! -e "$review" || exit 1
cp -Rp "$archive" "$review"
export SALAFIPEDIA_DATA_DIR="$review"
./bin/salafipedia migrate
arabic=55231b4c0e3453769131ec8034d0374e
english=d5f281e93c686d0ebe250cd3dc420191
for run in "$arabic" "$english"; do
	./bin/salafipedia import revalidate --run "$run" --timeout 2m
	./bin/salafipedia import report --run "$run" | sha256sum
done
```

Expected report hashes in that order are `9fe4e39686e6761fdb600896937101093349333f3c8b0bab4461a9af0f548d47` and `17e74bb1d60046e71a4668038bf952708820f88e392340365dab1bf8805b59a5`. Use `sha256` on FreeBSD. After actual individual review, the authorized operator runs the corresponding block using the real reviewer's name:

```sh
./bin/salafipedia import approve --run "$arabic" --report-sha256 9fe4e39686e6761fdb600896937101093349333f3c8b0bab4461a9af0f548d47 --reviewer "$REVIEWER" --attest-reviewed --authorize-publication --timeout 2m
./bin/salafipedia import promote --run "$arabic" --timeout 2m

./bin/salafipedia sources check --source quranenc-hilali-khan --online
# Continue only for the matching provider version and a completed human review.
./bin/salafipedia import approve --run "$english" --report-sha256 17e74bb1d60046e71a4668038bf952708820f88e392340365dab1bf8805b59a5 --reviewer "$REVIEWER" --attest-reviewed --authorize-publication --timeout 2m
./bin/salafipedia import promote --run "$english" --timeout 2m
./bin/salafipedia verify --timeout 2m
```

### QuranEnc verification decision

The provider requires keeping the translation current and retaining its wording, transcript, credits and version. Its published conditions give no polling interval and no explicit disconnected-display exception. The edition page returned HTTP 429 in this review; the official general conditions were accessible. [QuranEnc publication conditions](https://quranenc.com/en/home/about/conditions)

A scheduled **operator check** and **permission to display** serve different purposes. The application currently records the version and time of a successful explicit check and expires that check after 24 hours. A timeout, rate limit or offline host cannot renew it. A confirmed different upstream version suppresses the old release at once, including searches and historical citations. The new edition needs acquisition, comparison and review. Startup and ordinary reading make no network request.

**Recommendation to the owner:** retain current enforcement. Check before publication and again when connectivity returns. A configurable seven-day reminder could schedule an operator task; seven days of display without verification would be a separate policy change. Seek provider clarification on offline periods and acceptable verification cadence before extending the display interval. No scheduled job, grace period or new interval is enabled.

## 3. Quran transliteration

Tanzil's English transliteration is a machine-readable lead. Understand Quran and the printed M. A. H. Eliyasee edition are alternatives. Exact authorship of the machine-readable transcription, responsible human review, edition identity, all 6,236 keys and digital-use permissions must coincide in one edition. No qualifying artifact or report is held. **Owner:** choose a publisher-backed lead. **Rights holder:** identify the edition, permissions and notices. **Reviewer:** check the transliteration conventions, markers, difficult ayat and complete keyed alignment. Once qualified, use the approved local transliteration format and the exact-report commands in [INGESTION.md](INGESTION.md). No generated transliteration is eligible.

## 4. Six canonical hadith collections

The queue is Bukhari, Muslim, Abu Dawud, Tirmidhi, Nasa'i and Ibn Majah. Each has **zero** acquired or published real Arabic and English records. No verified local edition mappings, grading grants or review reports exist for these six. Sunnah.com is the first provider lead. Ask separately about each collection, exact Arabic edition, named English translation, grade provider, book/chapter inventory and numbering scheme. The official API provides a checked subset, requires an approved key and does not promise a complete offline snapshot. A key alone does not establish storage or publication rights. Derivative GitHub copies do not resolve those questions. [Provider access instructions](https://sunnah.com/developers)

**Owner:** decide whether to approach the provider or supply a publisher-authorized export. **Provider/rights holder:** confirm each use and supply edition-specific inventories, update rules and evidence for bilingual correspondence. **Reviewer:** compare suffixes, parallel reports, notes and differing grade assertions against those editions. Then use the local import/review/promotion procedure for each exact export in [HADITH-VALIDATION.md](HADITH-VALIDATION.md). Missing collections can remain unavailable independently.

## 5. Hisn al-Muslim

Darussalam lists a print edition with Arabic, transliteration and English. IslamHouse items 2846907 and 39062 offer separate publisher leads. The structured derivatives have no established chain of grants for the complete chosen edition. All six project capabilities remain unknown for the proposed digital artifacts. No production artifact, chapter inventory, validated count, exact review or publication exists. [Darussalam listing](https://darussalam.pk/products/fortress-of-muslim) · [IslamHouse 2846907](https://islamhouse.com/en/books/2846907/) · [IslamHouse 39062](https://islamhouse.com/en/books/39062/)

**Owner:** choose one exact edition and request the publisher export. **Rights holder:** identify translator and transliteration editor, permitted components, retention, indexing, display, copying/printing, redistribution, attribution and update conditions. **Reviewer:** compare actual chapters and records, references, repetitions in context, variant wordings, footnotes and cross-edition links. Follow [DUAS.md](DUAS.md) once the grants and inventory are established.

## Drafts for the owner

**Sunnah.com**

> I maintain Salafipedia, a noncommercial, self-hosted reference library. Could you identify which of the six canonical collections you can supply as versioned Arabic and English exports, with book/chapter inventories and edition-specific numbering? We would like written guidance on private acquisition and backup, offline indexing and display, attributed quotations and printing, and any permitted redistribution. Please distinguish your own material from publisher translations and third-party gradings. What attribution, API access, update and withdrawal conditions apply, and which other rights holders should we ask?

**Hisn publisher or authorized representative**

> We would like to preserve an exact Hisn al-Muslim edition in a noncommercial offline library. Which print issue and digital master can you authorize, and who prepared its English translation and Latin transliteration? Could you provide its chapter and item inventory, references, footnotes, repetition wording and alignment information? Please specify separately permission for obtaining and retaining the original, indexing, displaying, copying/printing attributed quotations and redistributing files, including any differing restrictions on individual components. We can retain your notices, report corrections and review updates against the original.

## 6. First classical work: OpenITI Wasitiyyah

The cleaned Arabic OpenITI `0728IbnTaymiyya.CaqidaWasitiyya.JK000359-ara1` from release `v2025.1.9` is published in the private `~/.local/share/salafipedia-m4a-review/review-library`. Run `23947350143e0853fa9d19cfb56c6700` has recorded publication authorization and exact report SHA-256 `4f54707efc25de8c6102d3e6122129e1c7e7106e60a22805e82618b6f6045fce`. A private migration copy retained that approval, 50 reading units, the digital locators and 46 digital markers. The exact edition uses OpenITI attribution, noncommercial use and share-alike. The verified admission does not certify printed page equivalence or authorize a modern English translation.

**Owner:** use the published archive as the starting checkpoint when consolidating the production library. Its unchanged admission needs no repeated review. **Rights holder:** clear any separately selected English translation or modern critical edition. [Canonical production procedure](PRODUCTION-LIBRARY.md) · [Retained Wasitiyyah provenance](BOOKS-VALIDATION.md#retained-review-package)

## 7. Contemporary material and institutional fatawa

Ten independently described external destinations are available as metadata. No local article, transcript or fatwa has received approval. The privately acquired English Osoul Center PDF of *The Purity* is one contemporary book candidate. It is credited to Abd Ar-Rahman bin Abd Al-Kareem Ash-Sheha; the 66-page PDF, SHA-256 `ca4ac0e14884d1ccbfd520275cadb7e889b1dd99edc248296c92d1f947e8fff4`, has an explicit unaltered reproduction notice. Its imprint describes 156 print pages. The PDF integrity report and path are recorded in [FATAWA-VALIDATION.md](FATAWA-VALIDATION.md#real-artifact-inspection). It has no approved converted edition.

**Owner:** select an appropriate holder to approach for one versioned Q&A subset and decide whether to pursue the Osoul work. **Publisher:** for the book, confirm the print-to-PDF coverage and contributor credits or supply the authorized structured master. For Q&A, identify the issuing scholar or committee, credited signatories and translation team, and grant the exact local acquisition/storage, indexing/display and quotation/print scope and conditions. **Reviewer:** compare the source file, notes, edition and locator basis, including correspondence where claimed. After validating an independently qualified export, run the shared import, report, approval and promotion commands. No publisher has been contacted. [Source decisions and rights evidence](SOURCES.md#m4b-contemporary-sources) · [Local validation commands](FATAWA-VALIDATION.md#review-and-publication)
