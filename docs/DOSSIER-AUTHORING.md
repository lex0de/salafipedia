> Legacy technical reference carried forward from Salafipedia. Historical measurements and private archive paths below are not new Shiapedia qualification claims. See [Shiapedia validation](VALIDATION.md) and [conversion](CONVERSION.md) for current results and commands. The original version is preserved under `legacy-salafipedia/`.

# Author a research dossier

Choose one defined question or one accurately attributed claim. Record the scope and what the available sources leave unresolved. Write commentary in your own words. Keep quotations in exact source selections. Reuse established bilingual topic labels.

## Create a private working copy

Select the verified library in which the evidence exists. To author on an isolated production copy, follow the [recovery drill](RESTORE.md) first. Keep the original server and all other copies of the same ledger stopped during maintenance.

```sh
export SHIAPEDIA_DATA_DIR="$HOME/.local/share/salafipedia-recovery-drill"
umask 077
./bin/shiapedia dossiers template --id tawhid-terminology > "$SHIAPEDIA_DATA_DIR/tawhid-draft.json"
```

The template has no selected sources. Use your own editorial name and complete the scope, context and coverage limitations in your text editor. Each template is private until an actual review and authorization. A draft can be created before all evidence is ready.

| Template ID                   | Research outline                               |
| ----------------------------- | ---------------------------------------------- |
| `tawhid-terminology`          | Tawhid and terminology                         |
| `divine-names-and-attributes` | Divine names and attributes                    |
| `quran-and-sunnah`            | The relationship between Quran and Sunnah      |
| `hadith-authority`            | The authority of hadith                        |
| `religious-innovation`        | Religious innovation and its definitions       |
| `following-the-salaf`         | The meaning and scope of following the Salaf   |
| `scholarly-disagreement`      | Scholarly disagreement and following a madhhab |
| `intercession-and-tawassul`   | Intercession and tawassul                      |
| `hadith-grading`              | Differing attributed grading assessments       |

```sh
./bin/shiapedia dossiers create --file "$SHIAPEDIA_DATA_DIR/tawhid-draft.json"
./bin/shiapedia dossiers pick --record '١١٢:١-٤' --source tanzil-uthmani-hafs
./bin/shiapedia dossiers pick --record '112:1-4' --edition quranenc-hilali-khan-english --json
```

The picker shows independently available editions and passage ordinals, including available note fields. It accepts a Quran ayah or range of up to 24 ayat, a typed hadith locator, a stable citation ID or `/citations/` path copied from Evidence Finder, and a verified external reference such as `IslamQA English 49030`. Inspect the source and its complete context first. You can attach one explicitly selected passage through the terminal.

```sh
./bin/shiapedia dossiers add-evidence --id tawhid-terminology \
	--record '112:1-4' --source tanzil-uthmani-hafs
./bin/shiapedia dossiers show --id tawhid-terminology
```

Choose a numbered passage, the section ID, relationship, reason and context. For a range, use a separately chosen passage record for each ayah or note to preserve its exact boundary. To edit several fields, export the authoring document, edit it, and create a new revision.

```sh
./bin/shiapedia dossiers export --id tawhid-terminology > "$SHIAPEDIA_DATA_DIR/tawhid-edited.json"
vi "$SHIAPEDIA_DATA_DIR/tawhid-edited.json"
./bin/shiapedia dossiers revise --file "$SHIAPEDIA_DATA_DIR/tawhid-edited.json"
./bin/shiapedia dossiers validate --id tawhid-terminology
```

## Portable schema 1

Files are UTF-8 JSON objects. Required fields are `schema`, `slug`, `title`, `language`, `editorial_author`, `kind`, `question`, `scope`, `limitations`, `topics` and `sections`. Include `arabic_title` or `contested` when applicable. Set `kind` to `question` or `attributed-claim`. An attributed claim also requires `claim_attribution` and a source in a `claim` section. Languages are `ar`, `en` and `mul`.

A section defines `id`, `kind`, `title`, optional `editorial` and an ordered `evidence` array. Kinds are `question`, `claim`, `background`, `quran`, `hadith`, `early-scholars`, `classical`, `contemporary`, `responses`, `counterpositions`, `observations`, `limitations` and `bibliography`. A contested dossier requires a counterpositions section with evidence or an honest coverage statement.

Each evidence record requires `relation`, `reason` and `context` along with one target:

- Local target. Use the picker's exact `citation`, `version` and zero-based `ordinal`. Optionally add an `excerpt` object with inclusive UTF-8 byte `start` and exclusive `end`. Split runes and combining sequences are rejected. Omitting the range selects the complete original passage. An optional `context_range` uses the same byte format and must contain the excerpt within the same original passage. Record cross-passage context in the editor note and attach the relevant passages separately.
- External target. Use the verified catalogue ID as `external`. The editor cannot supply arbitrary URLs or an excerpt. The library binds the reviewed URL and its factual metadata.

```json
{
	"citation": "cite-synthetic-arabic",
	"version": "synthetic-arabic-v1",
	"ordinal": 0,
	"relation": "context",
	"reason": "Explain the selected invented index entry.",
	"context": "The complete paragraph is a synthetic engineering fixture."
}
```

The application binds the canonical fields and independently verified evidence identities to the revision's digest. The file is limited to 512 KiB, with up to 24 sections, 12 topics and 96 selections. Selected quotations in total are limited to 512 KiB. Private terminal context has a separate 512 KiB and 256-field display limit. Follow the exact source reader for further context. Raw original bodies are excluded from portable exports and JSON inspection.

## Relationships

| Relationship      | Editorial meaning                                                                 |
| ----------------- | --------------------------------------------------------------------------------- |
| `supports`        | The editor cites the evidence in support of a specified claim or reading          |
| `responds`        | An attributed source addresses the defined argument                               |
| `context`         | The source supplies background or limits needed to read the dossier correctly     |
| `related`         | The source is relevant for further reading                                        |
| `counterposition` | The source presents an actual different interpretation or documented disagreement |
| `qualification`   | The source records a condition, exception or limit                                |
| `explanation`     | The source explains terminology, context or another cited source                  |

Assess whether a writer is quoting someone else or presenting their own position. Scholarly interpretation and relevance require review. [Review and publication](DOSSIER-REVIEW.md)
