# Content admission queue

Production has Tanzil Arabic, Hilali-Khan English and the Arabic OpenITI Wasitiyyah. The separate review archives retain their reports and approval history. No Quran transliteration, hadith, dua or contemporary writing is published locally. The external catalogue contains 22 entries, including 12 IslamQA language entries.

## Next expansion priorities

1. Complete qualified human review of the seven newly staged Arabic editions, then separately authorize eligible publications. For English, obtain rights and independently verify the text and alignment of the two acquired PDFs. Prioritize the Dagher Wasitiyyah translation as the first missing English edition to request. [Exact acquisition and review choices](FOUNDATIONAL-WORKS.md) · [Operator commands](SOURCE-ACQUISITION.md)
2. Qualify one complete, independently reviewed Quran transliteration against all 6,236 keys.
3. Establish Bukhari Arabic and English edition, storage, indexing, display and bilingual correspondence rights.
4. Do the same for Muslim, including suffix references and parallel reports.
5. Qualify Abu Dawud, Tirmidhi, Nasa'i and Ibn Majah individually.
6. Obtain the exact Hisn al-Muslim structured editions and attest references and repetitions.
7. Pursue the retained Osoul PDF and one authorized, versioned contemporary Q&A subset.
8. Seek permission for an official IslamQA export only if the owner authorizes outreach. Until then, use the existing factual link catalogue.

M7a identified English edition leads for all nine priority works. Retain the Tadmuriyyah original privately until its OpenITI marker handling can be reviewed. The Rowad/Rabwah compilation and Al-Ibaanah translation are unchanged PDFs with independent conditions. No conversion, approval or local publication was recorded. [Full corpus matrix](CORPUS-COVERAGE.md) · [Unsent requests](SOURCE-ACQUISITION.md#unsent-permission-requests)

The current Sunnah.com developer page still describes a checked subset and a request-based offline channel. Any separately discovered dump needs first-party access and written edition-level rights evidence before acquisition. The current IslamHouse catalogue confirms an English Two Holy Mosques Hisn PDF for item 2846907. Exact translator, indexing, display and edition inventory remain outstanding. Quranpedia's December 1 terms retain third-party rights and correction obligations. These are discovery leads for separate work. [Sunnah.com developers](https://sunnah.com/developers) · [Hisn item](https://l.islamhouse.com/en/books/2846907) · [Quranpedia data terms](https://api.quranpedia.net/dumps/LICENSE.md)

## 1. Tanzil Arabic and 2. Hilali-Khan English

Both editions have actual reviews and publications in the canonical production library. Tanzil Uthmani Hafs 1.1 and QuranEnc Hilali-Khan 1.1.3 each have the 114-surah, 6,236-ayah inventory. The Arabic artifact preserves 112 unnumbered openings, including the documented variants at 95:1 and 97:1. The English edition preserves 719 original note fields. The earlier private Quran review archive retains its original staging and report history. The two production report hashes and the actual QuranEnc check are recorded in [PRODUCTION-LIBRARY.md](PRODUCTION-LIBRARY.md#existing-production-state).

No new review or acquisition is required for these exact published editions. Use the `review show` and `review inspect` commands in [QUICK-START.md](QUICK-START.md). Hilali-Khan readability continues to depend on a recorded matching successful current-version check. The 24-hour interval is an application-defined safeguard. Failed or offline checks do not renew it. Continue to use `sources refresh --source quranenc-hilali-khan --online` explicitly. The previous proposed change to disconnected handling remains a separate policy decision.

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

Production also published the same artifact under its exact report and destination authorization. No additional approval is needed for either existing run. **Rights holder:** clear any separately selected English translation or modern critical edition. [Production inventory](PRODUCTION-LIBRARY.md#existing-production-state) · [Retained Wasitiyyah provenance](BOOKS-VALIDATION.md#retained-review-package)

## 7. Contemporary material and institutional fatawa

Ten independently described external destinations are available as metadata. No local article, transcript or fatwa has received approval. The privately acquired English Osoul Center PDF of *The Purity* is one contemporary book candidate. It is credited to Abd Ar-Rahman bin Abd Al-Kareem Ash-Sheha; the 66-page PDF, SHA-256 `ca4ac0e14884d1ccbfd520275cadb7e889b1dd99edc248296c92d1f947e8fff4`, has an explicit unaltered reproduction notice. Its imprint describes 156 print pages. The PDF integrity report and path are recorded in [FATAWA-VALIDATION.md](FATAWA-VALIDATION.md#real-artifact-inspection). It has no approved converted edition.

**Owner:** select an appropriate holder to approach for one versioned Q&A subset and decide whether to pursue the Osoul work. **Publisher:** for the book, confirm the print-to-PDF coverage and contributor credits or supply the authorized structured master. For Q&A, identify the issuing scholar or committee, credited signatories and translation team, and grant the exact local acquisition/storage, indexing/display and quotation/print scope and conditions. **Reviewer:** compare the source file, notes, edition and locator basis, including correspondence where claimed. After validating an independently qualified export, run the shared import, report, approval and promotion commands. No publisher has been contacted. [Source decisions and rights evidence](SOURCES.md#m4b-contemporary-sources) · [Local validation commands](FATAWA-VALIDATION.md#review-and-publication)


## 8. IslamQA.info

Twelve factual link entries cover eight answer numbers. Each original remains with the provider. All six protected body capabilities are denied. A future authorized corpus requires separate rights for the exact source export, item attribution, multilingual edition evidence and a corrections/withdrawal procedure. The permission draft is unsent. [Rights, coverage and draft](ISLAMQA-VALIDATION.md)

## Dossier expansion order

The first exact-source demonstration is private and awaiting qualified review on a verification copy. The owner library has no dossier publication. The admitted Arabic Quran, Hilali-Khan and Arabic OpenITI Wasitiyyah provide a small research base. Their inventory alone cannot support broad dossiers or all material counterpositions. Prioritize work-by-work edition and permission evidence in this order:

1. *Kitab al-Tawhid*, *Al-Usul al-Thalathah* and *Al-Qawa'id al-Arba'*. Verify the precise Arabic base text, editor, rights and genuine locators. Keep exposition or commentary separate from the base edition.
2. *Lum'at al-I'tiqad* and *Sharh al-Sunnah*. Identify the exact author-attributed editions and their source context. Keep source notes and editor additions distinct.
3. *Al-Hamawiyyah* and *Al-Tadmuriyyah*. Qualify exact sourced Arabic editions and editorial material. Compare scope and referenced primary passages before dossier inclusion.
4. *Majmu' al-Fatawa*. Qualify one exact volume/page series. Previously identified OpenITI versions have distinct provenance and print equivalence remains a separate check.
5. *Tafsir Ibn Kathir* and *Tafsir al-Sa'di*. Identify exact Arabic editions, verse alignment and original notes. Label abridgements and translations independently.

Admitting a permission-cleared canonical hadith edition would allow exact report context, separately attributed grading, edition numbering and verified parallels. Versioned contemporary fatwa collections would add identifiable questions, original circumstances, response scope and verifiable counterpositions. Preserve current candidate constraints while gathering new evidence from appropriate editions. [Existing source qualifications](SOURCES.md#b4-priority-work-qualification-queue)
