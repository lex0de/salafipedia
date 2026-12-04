> Legacy technical reference carried forward from Salafipedia. Historical measurements and private archive paths below are not new Shiapedia qualification claims. See [Shiapedia validation](VALIDATION.md) and [conversion](CONVERSION.md) for current results and commands. The original version is preserved under `legacy-salafipedia/`.

# Classical book library

The [catalogue seed](../internal/store/catalogue/books.json) records the 20 priority work identities. Its subjects are editorial navigation labels. Independently admitted Arabic and English editions have separate release records and locators. An exact independently reviewed mapping is required to display paired passages. Tafsir uses the same structured book model.

## Reading and references

- `/books` and `/books/{work}` show candidate works, source leads and actually readable editions.
- `/books/{work}/{edition}` shows a bounded reading page and its outline. Add `/volumes/{volume}`, `/sections/{id}`, `/pages/{volume}/{page}` or `/markers/{volume}/{marker}` to restrict the reading. Printed labels and source digital markers have distinct routes.
- `/books/{work}/{edition}/passages/{document}?version={version}` pins a specific passage. `parallel=1` shows the exact reviewed counterpart when readable. `print=1` requires export permission for every displayed passage in the bounded selection.
- Global search resolves exact scholarly names and curated book titles first. `Majmu al-Fatawa 3/25`, `Majmoo al-Fatawa 3:25` and `مجموع الفتاوى ٣/٢٥` look for the same printed locator. `Title [edition-id] 3/25` restricts the edition. `Title section section-id` resolves a stable section. Possible editions are listed when numbering is ambiguous.
- Lexical search supports `corpus=book`, `author`, `work`, `edition`, `subject`, `language`, `volume` and `section`. Exact mode checks original text. The reader links to a stable passage and its adjacent permitted text.

Copying includes the version, edition credits, original source, locator and relevant notices. Software remains under ISC. OpenITI-derived content uses its own licence and notices. The site renders Arabic RTL and English LTR, reads locally and keeps source text separate from normalized search projections.

## OpenITI mARkdown

The bounded `openiti-v1` adapter reads the selected Arabic profile. It requires the opening signature and closing metadata marker. It retains the source header and assigns section IDs from original heading lines. Paragraph and continuation prefixes become structure. Page tags identify the closing page boundary, including within a paragraph. Original line ranges and the unchanged private artifact allow a passage to be traced back to its source. Identifiers are stable for the pinned source snapshot. A changed digital line layout can produce new IDs, while historical version links continue to address the existing release.

Known analytical markers are separated from substantive text. The retained file uses `ms01` through `ms17` and `@QB@`/`@QE@`. The parser also recognizes conventional milestone and simple entity tags while preserving the tagged words. An explicit editorial block has its own display role. Unsupported markup causes validation to fail and needs an edition-specific review. No citation is inferred from text similarity. Line wraps are joined by spaces and surrounding structural whitespace is removed. Token spelling, punctuation and order are preserved. Page labels such as `PageV01P005` stay digital locators until an exact printed edition has been collated. [OpenITI format documentation](https://maximromanov.github.io/mARkdown/)

The OpenITI file is read directly. No upstream scripts, YAML execution, PDF engine or arbitrary URL fetch is used. Original files and any allowed derivative exports must retain applicable notices and share-alike conditions. The terms for this artifact are documented in [BOOKS-VALIDATION.md](BOOKS-VALIDATION.md).

## Local structured editions

The format `salafipedia-book-jsonl-v1` uses one header followed by ordered records. A private registry entry under `book_ingestion` pins source, collection/work ID, edition, language, version, format, SHA-256, byte length, limits, inventory hashes and counts, coverage, conventions and notice. The shared acquisition keys select `book-jsonl-v1`, local file only. Both record IDs and section IDs are hashed in order with an LF after each ID. `expected_volumes` counts declared source volume labels. Optional contributor, subject and work-relationship fields are documented in the [source schema](../internal/catalog/book.go). Set edition metadata for translator, editor, publisher and publication date only when verified.

The header contains `format`, `collection_id`, `edition_id`, `language`, `version`, `book.volumes` and `sections`. Sections use `kind: "section"`, explicit IDs, one-based positions and an optional earlier parent ID. Each record supplies `id`, `position`, `chapter`, `book_location` and ordered `passages`. Its location carries `volume`, `basis` and optional `page`. Use `print` for independently established print labels, `digital` for explicit digital markers and `section` when the source has no pagination. A section locator omits `page`. The parser treats each record as one bounded reading unit.

The first passage is a body, heading or editorial passage. Additional passages are original notes or references. Each supplies original `text`, role, language, source ID and independent capability decisions. A reference row uses the zero-based passage ordinal, corpus kind, resolution state and explicit evidence. `verified-local` requires a currently permitted exact target version in the named corpus, and `verified-external` requires a safe HTTPS link. Ambiguous and unresolved references retain their original wording. Optional translation relations require the version of a permitted counterpart of the same work in a different language and evidence. Commentary, abridgement and related-work relationships preserve their own evidence on the work records.

Acquire and store only a permitted edition. The limits are 256 MiB per artifact at most, 1 MiB per record line, 256 KiB per passage, 500 volumes, 5,000 sections, 16 levels and 100,000 reading units. Use tighter per-source bounds where possible. Keep the original PDF/EPUB separately when a permitted manual conversion is necessary. Record converter/version, exact artifact hash, source section or physical and printed page labels, and verify OCR against the source before review. `[body, note, reference]` data stays independent of source-derived search projections.

```sh
./bin/shiapedia import --source "$SOURCE" --file "$ARTIFACT" --data-dir "$LIBRARY"
./bin/shiapedia import report --run "$RUN" --data-dir "$LIBRARY"
./bin/shiapedia import revalidate --run "$RUN" --data-dir "$LIBRARY"
# After actual exact-artifact review and publication authorization
./bin/shiapedia import approve --run "$RUN" --report-sha256 "$HASH" \
	--reviewer "$REVIEWER" --attest-reviewed --authorize-publication --data-dir "$LIBRARY"
./bin/shiapedia import promote --run "$RUN" --data-dir "$LIBRARY"
./bin/shiapedia verify --data-dir "$LIBRARY"
```

Use the same `--manifest` if you qualified a source with a private registry. Unchanged reimports reuse staging. Changed artifacts get a new report and a keyed diff.

## Development library

```sh
CGO_ENABLED=0 go build -trimpath -o bin/shiapedia ./cmd/shiapedia
demo=$(mktemp -d)
./bin/shiapedia migrate --data-dir "$demo"
./bin/shiapedia dev book-fixtures --data-dir "$demo" --confirm-synthetic
./bin/shiapedia verify --data-dir "$demo"
./bin/shiapedia serve --data-dir "$demo"
```

Open `http://127.0.0.1:8080/books/synthetic-workbook` and `/scholars`. The fixtures contain invented catalogue cards and annotations. The independent test library cannot admit a production source. On an authorized FreeBSD host, use the same commands and run `CGO_ENABLED=0 go test -count=1 ./...` to qualify native execution.
