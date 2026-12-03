# Salafipedia content policy

Updated 2026-12-02. **Owner-approved through M5b**, including the proportionate review policy below. Initial use is noncommercial. Each exact edition needs documented rights, an applicable review category and explicit publication authorization. Policy approval grants no new source rights or edition approvals. [Editorial review procedure](EDITORIAL-REVIEW.md) · [Source evidence](SOURCES.md)

## Contents

- [Purpose and editorial scope](#purpose-and-editorial-scope)
- [Roles and approval](#roles-and-approval)
- [Scholar and source registry](#scholar-and-source-registry)
- [Text integrity and provenance](#text-integrity-and-provenance)
- [Quran editions](#quran-editions)
- [Hadith and grade assertions](#hadith-and-grade-assertions)
- [Duas, fatawa, books and transcripts](#duas-fatawa-books-and-transcripts)
- [Evidence and refutation dossiers](#evidence-and-refutation-dossiers)
- [Rights and permitted use](#rights-and-permitted-use)
- [Review, corrections and withdrawal](#review-corrections-and-withdrawal)
- [Search and reader presentation](#search-and-reader-presentation)
- [Admission checklist](#admission-checklist)
- [Remaining admission decisions](#remaining-admission-decisions)

## Purpose and editorial scope

Salafipedia is a self-hosted Islamic library and research platform grounded in the Quran, Sunnah, Athari aqidah and the manhaj of the Salaf al-Salih. It prioritizes reliable access to preserved texts, accurate citations, direct browsing and retrieval of existing scholarly evidence and responses.

It is not a mufti or an independent authority on religious rulings or hadith authenticity. Search results report what an identified source contains. An editorial dossier organizes existing arguments; it does not create a fatwa or claim a scholar's approval of a new conclusion. No external AI service is needed to read or search admitted content.

Classify content explicitly as Quran Arabic, translation of meanings, transliteration, prophetic hadith, athar, scholarly opinion, fatwa, book/commentary, transcript, editorial annotation or disputed attribution. An occurrence of a quoted hadith in a book is not a newly authenticated report. Distinguish a source's claim from the project's editorial description and from an unresolved question.

The editorial focus guides selection and navigation. It does not justify altered quotations, fabricated consensus, false attribution, omission of a material qualification or claiming that all classical authors used the modern Salafi label. Record disagreement and the scope of an author's statement. No automatic classification of people or communities as deviant, no automatic takfir and no ranking score presented as religious authority.

## Roles and approval

| Role             | Responsibility                                                                                                                                                     |
| ---------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Owner            | Approves scope, scholar/source registry, editorial criteria, intended uses and material policy changes.                                                            |
| Source reviewer  | Checks provenance, terms, edition identity, translators/publishers and specific permission evidence.                                                               |
| Text reviewer    | Compares the imported edition with an authoritative source, including notes, boundaries, numbering and omissions. Qualifications must fit the language and corpus. |
| Dossier reviewer | Reviews the claim framing, cited passages, context, counterpositions, source relationships and editorial notes.                                                    |
| Operator         | Executes approved imports, updates, backups and withdrawals, retaining reproducible reports. Inspects reproducible fidelity evidence where eligible and records only the checks actually performed.            |

One person may hold several roles, but the review record must identify which checks were performed and by whom. Qualified second review is preferred for Quran alignment/transliteration, disputed attribution and doctrinal dossiers. If such review is unavailable, leave the relevant item unverified or unpublished rather than implying approval. Do not invent reviewer names, credentials or dates.

Automation may verify structural invariants, compute hashes, find discrepancies and propose catalogue matches. It may not approve scholarly reliability, decide authenticity, silently correct original text or sign a human review. Every publication decision identifies an actual owner/reviewer and the exact artifact/version accepted.

### Review categories

**Digital fidelity.** This category verifies faithful reproduction of an established official digital edition. It requires an identified official provider, pinned edition/version and artifact, affirmative applicable rights, complete expected records, unchanged originals and notes, documented conventions, successful independent official-format comparisons where available and no unexplained substantive discrepancy. The operator inspects the evidence, acknowledges the warnings and source conditions, and explicitly authorizes publication. This attestation concerns the digital reproduction. [Exact eligible evidence and procedure](EDITORIAL-REVIEW.md)

**Qualified editorial review.** Obtain review by someone qualified for the source, language and question when textual ambiguity, unverified attribution, a substantial transformation, OCR, uncertain edition correspondence, an unverified translation or transliteration, unexplained discrepancies, unverified grading attribution or interpretive claims remain. Record the exact scope, uncertainty and supporting evidence. Keep uncertain portions unpublished where appropriate.

Both categories preserve all six independent rights decisions, edition provenance, immutable artifacts and exact reports, and separate activation. Previously recorded approvals retain their original language, reviewer, digest and scope.

## Scholar and source registry

Maintain a versioned registry of people, institutions, providers and editions. These are different identities. A website hosting a book is not necessarily its author or original publisher; an English translator is not the original Arabic author.

Each proposed scholar/institution entry needs its name and original-script spelling, carefully scoped aliases, identity/source evidence, known role, candidate/approved status, approval rationale, approved work/edition scope, reviewer/date and documented uncertainty. Optional biographical dates must retain source and calendar; omit unknown facts. Do not add biographical or faction labels from model memory.

Candidate scholars requested in the brief include Ahmad ibn Hanbal, al-Bukhari, al-Barbahari, Ibn Battah, al-Lalaka'i, Ibn Qudamah, Ibn Taymiyyah, Ibn al-Qayyim, Ibn Kathir, Muhammad ibn Abd al-Wahhab, Ibn Baz, al-Albani, Ibn Uthaymin, Salih al-Fawzan, Muqbil ibn Hadi al-Wadi'i, Abd al-Muhsin al-Abbad, Abd al-Razzaq al-Badr and the Permanent Committee. The tafsir work queue also includes al-Sa'di. These names are a research queue, not an approved list of every work or a claim of identical positions.

Apply selection criteria work by work:

1. Relevance to the stated library scope and a clear distinction between original work, commentary, compilation and translation.
2. Verifiable attribution and an identifiable edition with stable source locators.
3. Reliable provenance, preserved context and a review level appropriate to text quality.
4. Documented rights for the intended operations and compliance with source-specific conditions.
5. Honest description of disagreement, partial coverage and source limitations.

No faction-specific exclusion rule is approved by this policy. Material changes to selection criteria require the owner's decision and documented rationale. Sources included as counterpositions or historical context must be labelled for that purpose; inclusion is not endorsement. A scholar's admission does not admit all books attributed to that name or every third-party translation.

Proposed topics are aqidah, tawhid, iman, manhaj, fiqh, usul al-fiqh, hadith sciences, tafsir, ibadah, adab, seerah, comparative theology and common misconceptions. Approve bilingual labels/aliases before use. Topic tags created by editors must say so; do not present them as author-supplied headings.

## Text integrity and provenance

Preserve exact source Arabic, translations, transliterations, punctuation, diacritics, brackets, honorifics, source numbering, references and footnotes. Never use AI to reconstruct missing text or create a translation to fill an edition gap. Do not silently modernize spelling, correct typographical errors, merge parallel passages, omit chains of narration or shorten a religious quotation.

Immutable originals and display text are separate from normalized search data. Store the original artifact SHA-256 and exact text-field hashes, with a documented hashing convention. Retain the permitted original artifact so parsing/extraction can be audited. An unchanged religious text field must survive import and export without word, mark or punctuation changes. Format conversion may change container syntax, but must not change attributed text or erase source metadata.

For every imported record retain provider, original publisher, author/translator/editor roles, source URL and upstream ID, edition, source revision, artifact hash, record locator, retrieval timestamp, parser/version, original text hash, import run and review state. Keep source publication date separate from retrieval/import dates. Preserve uncertain, Hijri, Gregorian and approximate dates as supplied; any parsed/conversion value must identify its basis and precision.

Source HTML is untrusted. Preserve the permitted raw artifact, extract text/notes with reviewed rules and render escaped text or a small application-owned structure. A safe renderer may exclude executable markup, but must not silently discard substantive footnotes or words. If safe faithful display cannot be produced, quarantine the record and report the problem. Do not add editorial warnings inside original quotations.

Different editions remain distinct even if text is similar. Reviewed translation/parallel links may be many-to-many. Similarity, shared array position or a matching headline is not enough to assert identity. A digital character offset or sequential record ID is not a printed page number. Where pagination is absent, cite a stable section/record locator and say that print pagination is unavailable.

OCR text must retain an uncertainty label and extraction provenance. Do not publish raw unreviewed OCR as verified scholarly text. Source corrections create a new version with a visible change record; editors do not overwrite the old source silently. Content whose source is missing is unavailable, not a prompt for reconstruction.

## Quran editions

The required default is a verified Uthmani Hafs Arabic edition, Hilali-Khan English translation of the meanings including sourced explanations/notes, and a separately attributed Latin transliteration. Optional translations or tafsir may be added later with independent edition and permission records. They do not silently replace the default requirements.

Use explicit edition IDs, reading/numbering conventions and `(surah, ayah)` keys. The Hafs numbering target in the brief is 114 surahs and 6,236 numbered ayat. Check every key and per-surah count, not only totals or line count. Align Arabic, meanings and transliteration by those keys; never by array position. Record how each edition handles the opening basmalah, unnumbered surah headings and the basmalah inside 27:30. Do not strip or insert text through a generic heuristic.

Preserve all bracketed explanations, note markers and note bodies in the selected Hilali-Khan edition. Verify the actual text/notes against the official version. The name Hilali-Khan alone is not proof of a particular publisher, revision, full commentary or note completeness. Separate edition/version credits are mandatory on display and permitted export.

Transliteration is a reading aid, not the Arabic Quran and not an English translation. Require named provenance, a documented convention, rights and review by a qualified reader. The [current risan candidate](https://github.com/risan/quran-json) describes generated, unreviewed transliterations; those do not meet this default. Do not generate a substitute. If transliteration is missing or blocked, display the gap and keep the full Quran milestone open.

Respect the verbatim conditions of [Tanzil](https://tanzil.net/docs/Text_License) and the preservation/version/update conditions shown on [QuranEnc](https://quranenc.com/en/browse/english_hilali_khan). Search-only forms never become a displayed or downloadable Quran edition. Font rendering must preserve the selected text's encoding, marks and shaping; a font licence is reviewed independently.

## Hadith and grade assertions

Identify collection, edition, language, book/chapter, source report number and any alternate numbering schemes separately. Preserve suffixes, ranges, variant report divisions, narrator information and original Arabic/English text. Do not assume an Arabic and English record with the same array index contains the same report. Map only through documented keys or a reviewed crosswalk.

Preserve isnad and matn boundaries only when supplied by the source. If the source supplies a combined passage, retain it without an inferred split. Do not merge parallel reports, variant wordings or repeated reports across books. A related-report link may help navigation without changing either report's identity.

Each grade is a separate assertion with the actual named scholar or institution/source, exact terminology, source work/edition, reference, revision/date if known and provenance. Keep compound gradings and explanatory qualifications. A normalized filter category supplements the wording; it does not replace it. Users selecting a grade should see which grader it belongs to.

No grade means unknown. A collection title, dataset name or automated similarity match does not populate a missing grade. Do not resolve conflicting gradings into one project verdict. A scholar's later revision must be represented as a sourced revision, without pretending that the earlier assertion never existed. A reported grading with incomplete bibliographic evidence must be labelled accordingly and cannot be described as independently verified.

Validate coverage per edition. The six required Arabic/English collections and each extension need independent acceptance reports. A selected-hadith explanation service is an anthology, not complete collection coverage. The [documented omissions in the AhmedBaset candidate](https://github.com/AhmedBaset/hadith-json) prevent a complete Musnad Ahmad claim based on it.

## Duas, fatawa, books and transcripts

### Duas and adhkar

For Hisn al-Muslim and other admitted collections, retain the author/edition, source numbering, Arabic, separately sourced English/transliteration, context, references and repetitions where attested. A null count is unknown, not zero or one. Do not invent virtues, contexts, counts, authentication or source references. Derivative JSON lacking footnotes cannot be called a complete annotated edition.

Categories such as waking, morning/evening, prayer, travel and sleep can support navigation, with source/edited status recorded. Do not derive a prescription from an editorial category. Audio and timings are independent assets with independent rights; placeholder timestamps are not verified alignment and are outside MVP.

### Fatawa

Retain the exact question and answer, including qualifications, references and credited author/institution, publication date where known, original URL and record ID. Distinguish a website's editorial answer from an embedded quotation of another scholar. A named institution's answer must not automatically be assigned to a famous member or supervisor.

IslamQA.info and IslamQA.org are separate identities. For IslamQA.info preserve the actual credited source of each permitted catalogue entry or later authorized answer; do not attribute every answer to one scholar. Current full-text reuse remains blocked under the [terms reviewed in the source audit](https://islamqa.info/en/terms), pending appropriate permission. Do not fetch a third-party dump to avoid that restriction.

### Books and scholarly writings

Require author/title, attribution status, edition/publisher, translator/editor roles where relevant, volume and genuine page or stable section, source identifier and known omissions. Verify a base text against commentaries, abridgements and similarly named works. The shorthand *al-Ibanah* does not identify every work/edition bearing that name. Preserve title-page evidence and record disputed attributions rather than settling them automatically.

OpenITI versions and Shamela copies require individual checks. Removed editor material, uncorrected OCR and missing volumes affect completeness; do not restore missing footnotes from another edition without an explicitly separate edition/source. The [OpenITI documentation](https://openiti.org/documentation/) describes variable quality and removal of copyrighted paratext. A digital text can be useful while still being incomplete relative to its printed source.

An English search interface over Arabic is not an English translation. Do not admit machine-generated translations or citation labels as a scholarly edition. Book extraction from PDF/EPUB requires approved rights, extraction-tool/version provenance, original-page mapping where present and human comparison. Scanned page numbers and printed page labels may differ and must remain distinguishable.

### Transcripts

Record speaker, recording source/identifier, date where actually known, timestamp range, transcriber, reviewer, edition and authorization. A transcript is not automatically a book issued by the speaker. Do not create new transcripts from audio in MVP. Review scholar/publisher-specific restrictions: [al-Badr's site](https://al-badr.net/) warns against conversion of his audio lessons into printed books. Permission for one format or item does not imply permission for another.

## Evidence and refutation dossiers

Dossiers retrieve and organize existing attributed responses. They must address a defined doctrine, argument, interpretation or claim with context. They must not become tools for harassment, community targeting, incitement or calls to harm. No automatically generated verdicts about named people or groups.

Every published dossier needs:

- A clear claim/question, its provenance where quoted, topic and scope.
- Original evidence passages or approved external citations, each with exact author/work/edition/locator/version and source link.
- An explicit relationship for each passage. `supports`, `responds`, `context`, `related`, `counterposition`, `qualification` and `explanation` record the editor's purpose.
- Enough surrounding context to preserve conditions, qualifications and the argument's actual target.
- Separate editorial explanation, attributed to the project/editor rather than to a scholar.
- Relevant counterpositions or a statement that the current curation is partial, with disputed interpretations labelled.
- Reviewer identity, review status/date, dossier revision and cited source versions.

Relationships express an editor's reason for including a passage; they do not automatically prove or refute the claim. A retrieved occurrence of a word is not a scholarly response. Do not splice noncontiguous quotations into one apparent passage, omit a limiting clause or present a translation as the original Arabic wording.

Quotations must be rendered from the currently permitted cited version rather than an uncontrolled duplicated body. If the source changes or is withdrawn, mark the dossier for review and suppress blocked text immediately. External-only evidence remains a link with permitted factual citation information, not a reconstructed answer. No invented citations, page numbers, scholar endorsements or declarations of consensus.

New editorial commentary can explain navigation, terminology and the relationship between cited items. It cannot issue a new religious ruling or publish a generated refutation in a scholar's name. If no admitted evidence exists, say that the library currently has no matching admitted evidence. Absence from this library is not proof that no evidence exists.

Publication binds an immutable dossier digest to actual qualified findings and a separate authorization. Digital fidelity remains specific to eligible provider editions. Dossier editorial fields stay independently authored. Dependent quotations are rendered from current permissions and exact bindings. Temporary unavailability and materially changed dependencies are visible during reading and prevent printing. Public search indexes the current published editorial text and checks current permissions before matching source metadata. [Review procedure](DOSSIER-REVIEW.md)

## Rights and permitted use

Every source/edition/artifact needs documented rights before body acquisition and admission. The source record includes provider, original publisher, author/translator, URL, exact revision, format, rights/terms URL and evidence, attribution, review date, conditions, permission scope and status. Keep permission correspondence private while exposing appropriate public credits.

Evaluate capabilities independently:

| Capability   | Required decision                                                                               |
| ------------ | ----------------------------------------------------------------------------------------------- |
| Fetch        | Whether the chosen acquisition method, quotas, authentication and automated access are allowed. |
| Store        | Whether originals, parsed text, staging, caches and backups may be kept locally.                |
| Index        | Whether text-derived search representations may be created and retained.                        |
| Display      | Whether the reader, snippet, notes, dossier quotation and print view may show the text.         |
| Export       | Whether quotation-bearing citations, downloads or machine-readable copies may be delivered.     |
| Redistribute | Whether datasets/artifacts/backups may be supplied to another operator or included in releases. |

Unknown fails closed. A relevant deny overrides a broader allow. Composite records use the intersection of all applicable grants, including translation, notes and attachments. A source may be stored privately while excluded from display/search; a public reader must not disclose its body through result ranking/snippets, historical routes, error logs or dossier copies.

Statuses `approved`, `conditional`, `unknown`, `link-only` and `rejected` have the definitions in [SOURCES.md](SOURCES.md#evidence-and-status-rules). `Approved` is scoped to an exact edition and intended use; it is not a perpetual blanket grant. Unknown/restricted sources are disabled or separately reviewed factual links. Neither private hosting nor software licensing establishes content permission.

Honour attribution, no-alteration, noncommercial, share-alike, version/update and notice conditions. Do not relicense third-party content under Salafipedia's ISC licence. Commercial deployment and redistribution need separate review where a source imposes noncommercial conditions. Public-domain status of an old work does not establish rights over every translation, editor's notes, digital compilation or modern critical edition.

Prefer official bulk exports/APIs, then permission-backed versioned datasets, then permitted HTML extraction. No bypass of access controls, robots restrictions, quotas, authentication or verification challenges. No arbitrary user-supplied URL fetching, hidden crawling or automatic content download at startup. Respect Retry-After and stop on access-policy failures. Owning an API key establishes access only, not every reuse right.

For a link-only entry, admit only factual metadata whose collection/use has been reviewed: source identity, verified locator, source URL and owner-written description/labels. No scraped answer/question body, quotation snippet, embedding or blanket title catalogue. Link-only content is excluded from local full-text counts. The restriction applies equally to scraped mirrors, Hugging Face archives and local files obtained from them.

Provider-required updates need an operational plan compatible with offline use: explicit operator checks, visible version/review date, reviewed diffs and timely promotion. If the source requires currency that the operator cannot maintain, stop affected public display/export or obtain a documented alternative. No silent overwrite or invented permission for indefinite stale republication.

## Review, corrections and withdrawal

Use separate dimensions for rights status, text quality, coverage and editorial acceptance. A complete dataset may lack rights; a permitted dataset may be partial; a structurally valid record may be misattributed. Do not collapse them into a single green badge.

Proposed record/release states are candidate, staged, validation-failed, awaiting-review, reviewed, published, superseded and withdrawn. Rights status remains independent. A published release requires all applicable gates, not just a successful parse. Reviews are append-only records attached to exact versions/artifact hashes.

For updates, report additions, removals and changes to original text, notes, gradings, numbering, edition metadata, rights and cross-language links. A reviewer accepts the exact report/artifact set before promotion. If content changes during acquisition, restart or obtain a stable snapshot. Never make unexplained edits to reviewed quotations.

Report suspected source errors separately. Preserve the current source as supplied until an official correction or independently qualified replacement edition is accepted. Where provider conditions request feedback, the operator handles that communication with separate authorization. A local editorial correction note must be visibly outside the original text and cite its evidence; it cannot silently alter the quoted words.

Withdrawal takes effect before physical purge: suppress the source/edition from readers, search, snippets, print/export, historical-version routes, caches and dossier quotations. Display permitted tombstone metadata and safe removal status where possible. Mark dependent dossiers and citations for review. Do not redirect an old version silently to different wording.

Purge must account for artifacts, staging, database pages/WAL, FTS copies, caches, owned exports and backups, as specified in [PLAN.md](PLAN.md#withdrawal-and-purge). Verify cleanup rather than assuming SQL deletion removes all bytes. Restore applies the current withdrawal ledger before serving. Previously distributed copies cannot be remotely recalled by the application; record distribution obligations and operator action separately.

M6a binds restore to the independently controlled current withdrawal ledger and head. A storage decision is separate from public withdrawal. Unknown or denied retention blocks another full copy. Review exact scope, permissions, artifact sharing and affected backups before recording a restriction. Publication approvals remain evidence and cannot override current rights. Physical deletion is outside the available purge operation. [Withdrawal and retention](WITHDRAWAL.md)

Changed numbering needs a reviewed mapping with the original locator preserved. A dead source URL does not invalidate a well-preserved permitted citation, but its current availability must be shown honestly. A new domain or similar title is not automatically the same source. Recovery/rollback cannot revive content whose rights have been withdrawn.

## Search and reader presentation

Search must identify whether a result is a direct reference, exact phrase, normalized word/phrase or curated alias expansion. Normalized Arabic/transliteration is internal; the reader and snippets show original permitted text. Exact mode preserves meaningful spelling/mark distinctions. Do not present alias matching or rank as a theological finding.

Every result displays type, author/institution, title/collection, edition/translation, exact locator, source/version, original URL and grade attribution where applicable. Missing bibliographic fields are labelled unknown; source IDs and digital offsets must not be disguised as verified print citations. Quote extracts are contiguous and visibly excerpted, with access to full permitted context and notes.

Arabic RTL and English LTR coexist using correct language/direction metadata, accessible controls and mixed-direction identifier isolation. Translation of meanings and transliteration panels have separate labels and credits. Citation copying records immutable displayed versions; quotation text is included only with export permission. Source notices are visible in readers and carried with permitted exports.

The coverage page reports actual imported/validated editions, observed counts, known omissions, review dates and source limitations. Use `partial`, `unverified`, `external-only` or `unavailable` as appropriate. A list of desired works must never appear as a completed local collection. Successful Quran cardinality tests validate structure, not by themselves text authenticity.

No result means no match in the enabled, permitted library under the selected mode/filters. It does not establish a religious verdict or the absence of scholarship elsewhere. Search logs should not unnecessarily expose a reader's sensitive questions. No external analytics, generated answer blocks, mandatory login or hidden model calls.

## Admission checklist

Before publication, retain affirmative evidence for each applicable item:

1. **Identity:** provider, author/institution, work, edition, publisher, translator/editor roles and attribution uncertainty are verified or accurately labelled.
2. **Rights:** the actual acquisition and storage/index/display/export/distribution uses are allowed; notices and special conditions are implemented. Owner and rights-holder decisions are distinct.
3. **Revision:** exact upstream version/commit/artifact and terms evidence are pinned; SHA-256, retrieval time and parser version are recorded.
4. **Integrity:** original text, marks, notes, numbering and bibliographic locators round-trip unchanged; unsafe input is rejected without losing substantive content.
5. **Coverage:** observed counts, gaps, edition scope and required language mappings are validated; advertised totals alone are insufficient.
6. **Corpus rules:** Quran basmalah/keys, hadith crosswalks/grade references, dua counts, fatawa authorship/Q&A and book page/OCR status pass their specific reviews.
7. **Reader/search:** original extracts and citations are accurate, context/notes accessible, RTL/LTR usable, rank/match/coverage explained and no blocked body leaks.
8. **Operations:** dry-run/diff reviewed, promotion atomic, reimport idempotent, withdrawal/restore tested and applicable update obligations accepted.
9. **Decision:** actual reviewer/owner/date and exact accepted version are recorded. Any unmet mandatory item keeps the release unpublished or explicitly outside the completed scope.

## Remaining admission decisions

The owner approved this policy, the proposed registry criteria and initial noncommercial use. Name actual reviewers, approve exact editions and final topic labels, resolve the Latin transliteration review/rights gap, and decide how the operator will meet provider update obligations. Permission/access requests need separate authorization.

The [content admission queue](CONTENT-READINESS.md) records actual publications and unresolved prerequisites. Subsequent milestones require separate approval.
