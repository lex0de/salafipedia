> Legacy technical reference carried forward from Salafipedia. Historical measurements and private archive paths below are not new Shiapedia qualification claims. See [Shiapedia validation](VALIDATION.md) and [conversion](CONVERSION.md) for current results and commands. The original version is preserved under `legacy-salafipedia/`.

# Acquire and stage an edition

Work from the repository root with the current binary and an initialized private library. The original files for this milestone are in `$HOME/.local/share/salafipedia-m7a.C8WhmbFd/originals`. The accompanying review library already contains the seven validated Arabic runs. Inspect those runs directly before staging another copy. [Acquisition evidence](FOUNDATIONAL-WORKS.md)

```sh
./bin/shiapedia sources inventory --corpus book \
	--data-dir "$HOME/.local/share/salafipedia-m7a.C8WhmbFd/review-library" --timeout 30s
./bin/shiapedia sources review-batch \
	--data-dir "$HOME/.local/share/salafipedia-m7a.C8WhmbFd/review-library" --timeout 2m
./bin/shiapedia review inspect --source openiti-usul-jk006872 --position 1 \
	--data-dir "$HOME/.local/share/salafipedia-m7a.C8WhmbFd/review-library" --timeout 2m
```

To acquire a qualified, independently pinned OpenITI file, choose `acquire` in `sources manage` or run the following against a fresh or selected stopped library. The command previews privileges and the exact edition, then prompts for `acquire`. For a qualified local file, use `--file` instead. The application checks acquisition and storage rights before opening the file and validates the exact byte size and SHA-256 before staging. An already retained exact OpenITI artifact can resume without another download. Interrupted connections restart a single immutable file, keeping successful independent stages.

```sh
./bin/shiapedia sources acquire --source openiti-qawaid-jk006873 --timeout 2m
./bin/shiapedia sources acquire --source openiti-qawaid-jk006873 \
	--file "$HOME/.local/share/salafipedia-m7a.C8WhmbFd/originals/1206IbnCabdWahhab.QawacidArbaca.JK006873-ara1" \
	--dry-run --timeout 2m
```

For a batch, `--from` selects local originals by exact OpenITI URI or SHA-256 filename. It does not crawl directories or follow provider links. The preview lists bytes, providers, restrictions and qualification requirements. Omit unwanted IDs. The operation has a new timeout for each independent item.

## Bring the acquired set to production

The examples below make deliberate changes to the selected production library. Stop `serve`, verify a backup and confirm its current ledger first. Reuse the existing lineage. The installed revision advances from 7 to 8 without a schema migration. If you use a different private manifest, merge the edition additions by review and validate the proposed registry before installation. [Backups](BACKUP.md) · [Production library](PRODUCTION-LIBRARY.md)

```sh
(
	set -eu
	export SHIAPEDIA_DATA_DIR="$HOME/.local/share/salafipedia-production"
	./bin/shiapedia migrate --timeout 3m
	batch=openiti-tawhid-jk006870,openiti-usul-jk006872,openiti-qawaid-jk006873,openiti-kashf-jk006871,openiti-lumat-jk000352,openiti-sharh-sunna-jk000752,openiti-hamawiyyah-shamela0018381
	./bin/shiapedia sources acquire --source "$batch" \
		--from "$HOME/.local/share/salafipedia-m7a.C8WhmbFd/originals" --timeout 2m
	./bin/shiapedia sources review-batch --timeout 2m
	./bin/shiapedia review --timeout 2m
)
```

Use the actual reviewer for each exact report. If a qualified reviewer records approval in the private review library first, `library transfer-review --from "$HOME/.local/share/salafipedia-m7a.C8WhmbFd/review-library" --source openiti-usul-jk006872 --timeout 2m` verifies the retained source specification, artifact and report evidence before asking for authorization at the destination. Approval recorded in private does not activate production. Repeat the separate publication operation only for reviewed IDs. For example, once these two illustrative items both show one approved run:

```sh
export SHIAPEDIA_DATA_DIR="$HOME/.local/share/salafipedia-production"
./bin/shiapedia sources publish-batch \
	--source openiti-usul-jk006872,openiti-qawaid-jk006873 --timeout 3m
./bin/shiapedia verify --timeout 3m
./bin/shiapedia library status --timeout 30s
```

## File formats and document-only editions

The existing adapters cover specific Quran XML, CSV and transliteration TXT exports, plus typed JSONL for hadith, duas, books and writings. Source registration can compute pins for book JSONL and OpenITI. A matching extension alone does not qualify JSON, HTML, EPUB, DOCX or a PDF. This release has no local PDF or EPUB route. The two new English PDFs, and Osoul Center's retained *The Purity*, remain exact originals for private review. PDF inspection records file pages separately from printed pagination. *The Purity* remains 66 file pages versus 156 in the imprint. Conversion, downstream permission and qualified comparison remain separate gates. [Files and evidence](FOUNDATIONAL-WORKS.md) · [Parser contracts](INGESTION.md)

## Unsent permission requests

Prioritize requests that clear an identified dataset or translation. Use these drafts only if the owner elects to contact the provider.

**Sunnah.com and the relevant English edition publishers.** “May Shiapedia obtain your current checked Arabic and English release of Sahih al-Bukhari and Sahih Muslim? Please identify the text editions, translators, numbering and record keys, and specify whether we may privately acquire and store the release, index it offline, display and quote attributed passages, and retain verified private backups. Please specify correction, update, withdrawal and redistribution terms and any separate publisher approvals.” Start at [Sunnah.com developer documentation and contact](https://sunnah.com/developers) or [the official API specification](https://github.com/sunnah-com/api/blob/master/spec.v1.yml).

**Dar Al Salam, Darussalam and English foundational publishers.** “Please confirm who controls the exact English text and digital master for the Muhammad Dagher/Jamil Rashid *Wasitiyah* (ISBN 9789773426538), or the Darussalam English *Kitab At-Tauhid*, as applicable. Could you provide the exact edition and a human-reviewed structured export, together with separate permissions for offline storage, indexing, display, attributed quotations, printing, private backups and any onward redistribution?” The Dar Al Salam ISBN is distinct from Darussalam's commentary product. [Edition lead](https://kitaabun.com/shopping3/products_new.php?page=253) · [Darussalam official contact](https://darussalampublishers.com/contact-us/)

**IslamHouse, Rabwah and Al-Ibaanah.** “For the attached exact publisher identifiers, may we use an unchanged local facsimile, and is an edition-faithful accessible text export available? Please confirm the translation credits and whether a structured text rendition, indexing, display, excerpt export and private backup are covered. We will retain the notices and publish only after exact editorial review.” Refer to the [Rabwah notice](https://d1.islamhouse.com/data/en/ih_books/single3/en-three-fundamental-principles.pdf#page=2) and [Al-Ibaanah notice](https://abdurrahman.org/wp-content/uploads/2014/08/sufficiency-in-creed-al-maqdisee-al-ibaanah-com.pdf#page=2), including the publishers' contact information where provided.

**Hisn al-Muslim publishers and contemporary foundations.** “Can you identify and license the complete Arabic and English issue with its notes and source locators? For *Hisn al-Muslim*, include the author, translator, repetitions and a reviewed transliteration if offered. For contemporary writings, identify the author, institution or signatories, original publication date and the allowed text, media or transcript uses. Please specify private storage, index, display, print, redistribution, corrections and withdrawal terms.” [Two Holy Mosques edition](https://l.islamhouse.com/en/books/2846907) · [Dar-us-Salam pocket edition](https://dar-us-salam.com/english/prayer-supplication/056-fortress-of-the-muslim-pocket-size.html) · [IslamHouse contact information](https://d1.islamhouse.com/about.htm) · [Ibn Baz Foundation](https://binbazfoundation.sa/)

**IslamQA.info.** Use the existing [unsent exact-scope request](ISLAMQA.md) only if the owner chooses to proceed. The link-only policy and six body denials still apply.
