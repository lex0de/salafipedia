> Legacy technical reference carried forward from Salafipedia. Historical measurements and private archive paths below are not new Shiapedia qualification claims. See [Shiapedia validation](VALIDATION.md) and [conversion](CONVERSION.md) for current results and commands. The original version is preserved under `legacy-salafipedia/`.

# Arabic and English editions

A work can have independently admitted Arabic and English editions. Each has its own translator or editor credit, publisher, source, exact release, original text and quotation permissions. The catalogue may also show edition leads. A common title or catalogue identity does not establish that an English volume translates every passage of a particular Arabic edition.

Use `/books/al-aqidah-al-wasitiyyah` to inspect the existing Arabic publication and the English leads. `sources inventory --work al-aqidah-al-wasitiyyah` shows their source records and rights. The first expansion batch retains two English PDF publications. One contains three separate treatises, including *Al-Usul al-Thalathah* and *Al-Qawa'id al-Arba'*. The other is an English translation of *Lum'at al-I'tiqad* with selected editorial notes. Both supply work-level relationships only. No real new pair has been admitted.

## Open a reviewed pair

Open an exact versioned book passage and use **Bilingual stacked**, **Bilingual side by side**, **Arabic** or **English**. Stacked and wide-screen side-by-side views place Arabic before English. Side-by-side views stack on smaller screens. The reader fetches only the current permitted portions of explicitly associated versions and retains independent citation and copy controls. An edition selection opens that edition's own table of contents and source ordering. Navigation carries the selected layout into an adjacent exact passage and checks its relationship independently.

The `reading` query accepts `arabic`, `english`, `stacked` or `side-by-side`. The previous `parallel=1` passage links still request the stacked view. A missing mapping gives an explicit availability message and independent permitted edition links. A requested language with no eligible passage is unavailable. The canonical `version` link still identifies the exact source revision.

For a local synthetic demonstration:

```sh
demo=$(mktemp -d "${TMPDIR:-/tmp}/salafipedia-bilingual.XXXXXXXX")
./bin/shiapedia migrate --data-dir "$demo" --timeout 2m
./bin/shiapedia dev book-fixtures --data-dir "$demo" --confirm-synthetic --timeout 2m
./bin/shiapedia serve --data-dir "$demo" --listen 127.0.0.1:8080 --timeout 5s
```

Open `/books/synthetic-workbook/synthetic-book-ar`, follow the first reading unit's exact locator and select a layout. The fixture explicitly relates one Arabic and English unit. Try the next passage to see the unaligned state. Use browser print only where all rendered components have permission. Rights can differ across the two editions and across notes.

## Record alignment

The catalogue relationship can identify an original, direct translation, abridged translation, commentary, explanation, adaptation, extracts or an unverified relationship. A reviewed passage alignment uses the existing `translation` relation in authorized book JSONL with an exact `target_version` and evidence. Import verification requires a permitted version of the same work in a different edition language. The relation is reviewed and approved with the submitted edition. A newly released translation requires its own exact relation where alignment changed. [JSONL and provenance](INGESTION.md) · [Review criteria](EDITORIAL-REVIEW.md)
