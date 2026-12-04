# Ingestion

All corpora share private SHA-256 artifacts, exact validation reports, staging, revalidation, named review and atomic promotion. Rights and current withdrawals are checked at each applicable step. Staged originals are inaccessible from public readers and search.

The book JSONL contract documented in [BOOKS.md](BOOKS.md) remains compatible, including the historical wire identifier `salafipedia-book-jsonl-v1`. Historical wire formats are not renamed indiscriminately. OpenITI v1 remains unchanged for older reviewed artifacts. The independently selected `imami-2026-v2` profile uses parser `openiti-v2` for observed BOM signatures, unprefixed paragraph boundaries, poetry separators, source HAD/QUR annotations and variable-width digital PageV markers. Exact originals and line ranges remain retained. No digital marker becomes an invented printed page.

The new `book_location.semantic` object supports source-attested tafsir ranges, sermon/letter/saying numbers, supplications, ziyarat and ruling classifications. It requires an exact original locator and evidence. All fields are part of the canonical imported record and review digest. Unknown references and missing mappings remain unavailable.

The local `shiapedia-quran-jsonl-v1` contract is one UTF-8 JSON object per numbered ayah: `surah`, `ayah`, `text`, `notes` and `source_id`. Notes are an array of exact strings. The pinned source specifies edition, translator, language, rights, conventions and artifact hash. The parser contract is `quran-jsonl-v1`; no network adapter is assumed. The full 114-surah/6,236-key inventory is mandatory. The existing Tanzil and QuranEnc parser versions remain unchanged. A synthetic format example is `{"surah":112,"ayah":1,"text":"SYNTHETIC card text, not a religious translation","notes":[],"source_id":"card-112-1"}`; one record alone is deliberately incomplete and cannot publish.

PDF/EPUB facsimiles and extracted Arabic remain separate qualification tasks. The retained Osoul PDFs and original Quran artifacts are not reacquired. No upstream scripts, OCR reconstruction or untrusted SQL are executed.
