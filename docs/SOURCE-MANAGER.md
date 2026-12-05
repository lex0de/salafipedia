# Source Manager

```sh
cd "$HOME/Projects/shiapedia"
export SHIAPEDIA_DATA_DIR="$HOME/.local/share/shiapedia-production"
./bin/shiapedia sources manage
./bin/shiapedia sources inventory --language ar
./bin/shiapedia sources inventory --language en
./bin/shiapedia sources inventory --language fa
./bin/shiapedia sources propose
./bin/shiapedia sources review-batch
```

The guided terminal reuses registry proposals, bounded artifact acquisition, structural validation, private previews, exact-report review and atomic promotion. Source readiness, permissions, review and publication are separate dimensions. A provider record does not qualify every work it hosts.

New proposals default to the Imami editorial collection. The wizard records exact work/edition metadata and separately records holder evidence and the operator's interpretation. Unknown rights stay unknown. It can inspect qualified local OpenITI, structured book JSONL and keyed English/Persian Quran translation JSONL. Unsupported PDF, EPUB, HTML, XML, DOCX or CSV formats can be registered as candidates without pretending that they are validated textual editions.

Manifest proposals are validated and saved privately; applying one requires stopping the server and explicitly migrating with that manifest. Unchanged prior source specifications and reviews remain reusable. OpenITI acquisition validates immutable commits, exact work paths and supported filename suffixes; arbitrary URLs are refused. Batch acquisition/publication require the exact displayed selections and independently valid permissions/reviews. No force-import option exists.

The five acquired sources already have retained originals and pending runs. Use `review` or `review-batch`; do not download or restage them simply to make them appear in a queue. [Admission details](CONTENT-READINESS.md), [graphical complement](LOCAL-ADMIN.md).

Offline administration defaults to a five-minute operation budget; `--timeout` overrides it. Public reading and search retain their separate two-second query deadline. This prevents a normal qualified book import from inheriting a short interactive-search timeout.
