> Legacy technical reference carried forward from Salafipedia. Historical measurements and private archive paths below are not new Shiapedia qualification claims. See [Shiapedia validation](VALIDATION.md) and [conversion](CONVERSION.md) for current results and commands. The original version is preserved under `legacy-salafipedia/`.

# Contemporary fatawa

Browse /fatawa by scholar, institution, editorial subject, language, source, Gregorian publication date and availability. The catalogue distinguishes a local, admitted record from an external destination. External destinations have independently written factual descriptions and a verification date. They use the provider's own public URL and need internet access to open. Their questions, answers and source-provided titles are not stored or searched. Local reading and searches make no outbound requests.

| Route                              | Contents                                |
| ---------------------------------- | --------------------------------------- |
| `/fatawa`                          | Local records and external destinations |
| `/fatawa/scholars/{id}`            | Records attributed to a scholar         |
| `/fatawa/institutions/{id}`        | Records attributed to an institution    |
| `/fatawa/topics/{id}`              | Records under a subject                 |
| `/fatawa/{source}/{document}`     | Reader with an optional exact version   |
| `/scholars/{slug}/fatawa`          | A scholar's related local and external records |

Local records have a stable document ID within an independently qualified edition. A citation supplies the exact version. When a date is known in two calendars, both originals can be shown. A Gregorian range filter uses only known ISO Gregorian dates. Questions and answers retain their original wording, paragraphs and roles. If a question was omitted upstream or is restricted, the reader reports it as unavailable. Collective answers identify the accountable institution and list individual signatories in source order.

Search accepts `corpus=fatwa`, `source`, `institution`, `author` *(scholar registry slug)*, `language`, `subject`, `edition`, and `field=question` or `field=answer`. Global direct search recognizes explicit `Fatwa <number>`, `فتوى <number>` and `فتوى رقم <number>`. Arabic-Indic, Persian and Western digits resolve with the same normalization. When a number matches more than one admitted edition or record, the page shows choices. The source filter and edition ID narrow lookup. Searching a source number does not establish correspondence between editions.

Only reviewed evidence may distinguish a translation, alternative opinion, qualification, explanation, commentary, revision or explicit disagreement. Readers follow the exact linked revision when it remains permitted. The source wording of an unresolved reference can still be displayed when its own rights permit. M4b gives no religious verdict on those relationships.

Metadata-only references identify the credited author or institution, record locator, edition and revision, and use the configured canonical base URL. Copying an individual quotation checks the source, edition and component export grants. The application print view is available only when the displayed body and annotations may be exported. Copy and print also retain applicable attribution. The HTML reader itself works without JavaScript.

## Development demonstration

Use a fresh directory to keep invented catalogue maintenance examples separate from religious material.

```sh
umask 077
demo=$(mktemp -d)
./bin/shiapedia migrate --data-dir "$demo"
./bin/shiapedia dev writing-fixtures --data-dir "$demo" --confirm-synthetic
./bin/shiapedia verify --data-dir "$demo"
./bin/shiapedia serve --data-dir "$demo" --listen 127.0.0.1:8080
```

Browse /fatawa and /articles and search for `Fatwa C-1`, `sorting drawer` or `بطاقة`. The fixture contains 8 catalogue maintenance Q&A records and 8 writing records across four independent editions. There are 4 edited transcript examples within the writing records. The material is invented, clearly labelled and contains no religious ruling or attribution to an actual scholar. Some components demonstrate denied display or export.

No production Q&A edition has qualified for local import. See [source findings](SOURCES.md#m4b-contemporary-sources) and [the local contract and qualification gate](FATAWA-VALIDATION.md).
