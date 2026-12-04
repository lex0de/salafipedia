> Legacy technical reference carried forward from Salafipedia. Historical measurements and private archive paths below are not new Shiapedia qualification claims. See [Shiapedia validation](VALIDATION.md) and [conversion](CONVERSION.md) for current results and commands. The original version is preserved under `legacy-salafipedia/`.

# Scholar registry

The directory at `/scholars` presents Arabic and English identity labels for 46 candidate profiles, including the 44 M4a identities and added profiles for Mustafa al-Adawi and Abd al-Salam al-Suhaymi. All start as candidates. No approved scholar identity was found in the local publication archive reviewed for M4b. A candidate ID identifies the person under review and does not express approval of the person's positions, verify an attributed text or grant rights to a work.

The editable seed is [scholars.json](../internal/store/catalogue/scholars.json). Historical evidence includes pinned OpenITI author records, which vary in detail and sometimes retain placeholders. Publisher title pages, institutional catalogues and official scholarly sites supply further identity leads. Candidate labels and links are factual metadata. Where evidence only identifies a name or bibliographic record, dates and other biography fields remain empty.

Each profile can contain sourced factual assertions under `facts`, Arabic and transliteration aliases, optional navigation filters and attributed teacher/student relationships. Multiple conflicting facts can retain their own evidence. The Ibn Taymiyyah profile has separate Hijri and Gregorian sources. The Ibn Taymiyyah–Ibn al-Qayyim link cites Birgit Krawietz's study. This registry treats broad periods as editorial browsing filters. It assigns no modern movement label to a historical figure. [Source for the teacher and student relationship](https://knowledge.uchicago.edu/record/951/files/MSR_X-2_2006-Krawietz.pdf#page=1)

Search by part of a name on `/scholars`. The global exact resolver returns all matched identities when aliases are ambiguous. The directory filters by period, document language, region, specialization and local books. Optional filters match recorded data only. Profiles list selected work candidates and local status, leaving contemporary writings and fatawa for a later milestone.

After reviewing the exact identity, the owner or authorized reviewer can record approval locally:

```sh
./bin/shiapedia scholars approve --id ibn-taymiyyah \
	--reviewer "$REVIEWER" --attest-reviewed --data-dir "$LIBRARY"
```

Identity approval changes the local status only. A specific book edition still needs an exact artifact review and explicit publication authority. Migration 005 seeds the original identities. Migration 006 adds contemporary metadata without updating an existing scholar’s approval or replacing reviewed profile evidence. Future catalogue changes need a versioned update to preserve locally recorded approval and avoid silently replacing an already-reviewed identity.

The local contemporary seed is [writings.json](../internal/store/catalogue/writings.json). For a qualified edition, the registry can also identify additional source-scoped publication credits with exact evidence. An edition-specific contributor does not become an approved scholar identity simply by appearing in credits. The [local validation contract](FATAWA-VALIDATION.md) explains the evidence boundary.
