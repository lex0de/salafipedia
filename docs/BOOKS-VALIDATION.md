> Legacy technical reference carried forward from Salafipedia. Historical measurements and private archive paths below are not new Shiapedia qualification claims. See [Shiapedia validation](VALIDATION.md) and [conversion](CONVERSION.md) for current results and commands. The original version is preserved under `legacy-salafipedia/`.

# M4a validation

## Acquired edition

The single acquired classical artifact is Ibn Taymiyyah's Arabic **Al-Aqidah al-Wasitiyyah**, OpenITI `0728IbnTaymiyya.CaqidaWasitiyya.JK000359-ara1`, release `v2025.1.9`, commit `cfc4157a3cf2054c0888f133970a4eaa3e22e58c`. Its 48,960 bytes match Git blob `e8e87a898e637f72b5da9d71cdca968c219a7af6`. The original remains in a private directory outside Git. [Pinned OpenITI artifact](https://github.com/OpenITI/RELEASE/blob/cfc4157a3cf2054c0888f133970a4eaa3e22e58c/data/0728IbnTaymiyya/0728IbnTaymiyya.CaqidaWasitiyya/0728IbnTaymiyya.CaqidaWasitiyya.JK000359-ara1)

The exact digital identity comes from the release and its version YAML. Its underlying JK header reports the second edition, Riyadh, 1412 AH, issued by the General Presidency for Research and Ifta. An independent bibliography provides those same details and spells the named editor Ibn Mani'. The source header itself appears to have a typo in the editor's name. The application retains that header privately and refrains from asserting a verified printed-page mapping. [Version metadata](https://github.com/OpenITI/RELEASE/blob/cfc4157a3cf2054c0888f133970a4eaa3e22e58c/data/0728IbnTaymiyya/0728IbnTaymiyya.CaqidaWasitiyya/0728IbnTaymiyya.CaqidaWasitiyya.JK000359-ara1.yml) · [Independent bibliography, PDF page 91](https://boukharysrc.com/wp-content/uploads/2019/07/src31.pdf#page=91)

The YAML identifies removal of paratext by HRH and MGR in the 2023 OpenITI Clean operation. OpenITI's CC BY-NC-SA 4.0 terms permit the scoped noncommercial use of the cleaned file. Keep the exact OpenITI credits, URI, release, source-library acknowledgement, licence and change notices, including the rendering of structure. Any shared adaptation stays under the applicable share-alike terms. Permission does not extend to modern material omitted from this file or to an independent translation. [OpenITI licensing and citation](https://openiti.org/documentation/#how-can-i-use-openiti-what-license-is-used) · [CC BY-NC-SA 4.0](https://creativecommons.org/licenses/by-nc-sa/4.0/)

Structural validation processed every line. The inventory consists of **one digital volume, five source heading markers plus one navigation root, 46 labelled digital pages and 50 renderable reading units**. Page markers start at `PageV01P001` and continue from `PageV01P005` through `PageV01P049`. The parser does not fill missing labels. There were no separately supplied notes or resolved cross-corpus references in this artifact. An independent structural-token comparison against the retained original found 4,950 substantive whitespace-separated tokens in the same order. OpenITI's YAML length uses a different count and remains unchanged.

Bibliographic checking compared the named underlying issue with the independent bibliography. A limited cross-edition spot check found the same late chapter wording about following prophetic and early Muslim reports in the opened IslamHouse item 1880 after removing display diacritics in the comparison only. Item 1880 identifies a distinct review. Later live reads returned HTTP 429. A matching authoritative print scan and line-by-line or page-by-page collation remain open. [IslamHouse comparison edition](https://islamhouse.com/ar/books/1880)

## Retained review package

At `~/.local/share/salafipedia-m4a-review/`:

| Item                 | Local name or identifier                                           |
| -------------------- | ------------------------------------------------------------------ |
| Authored edition ID  | `wasitiyyah-openiti-jk000359-ar`                                   |
| Source ID            | `openiti-wasitiyyah-jk000359`                                      |
| Run                  | `23947350143e0853fa9d19cfb56c6700`                                 |
| Exact report         | `wasitiyyah-report.json`                                           |
| Acquisition original | `0728IbnTaymiyya.CaqidaWasitiyya.JK000359-ara1`                    |
| Staging library      | `review-library/library.sqlite`                                    |
| Stored original      | `review-library/artifacts/sha256/{artifact-sha256}`                |
| Inventory metadata   | `CaqidaWasitiyya.json`, `MajmucFatawa.json`, version YAML and tags |
| State                | Awaiting exact editorial review and publication authority          |

Artifact SHA-256

```text
dc1e19adcacfcb5561ff01390b840305655edceb4596a899bbe073f343725d6f
```

Report SHA-256

```text
4f54707efc25de8c6102d3e6122129e1c7e7106e60a22805e82618b6f6045fce
```

Use the existing run. After a qualified person has compared the digital text, omissions, annotations, credits and intended citation basis, the authorized operator can record that review. Publication of this cleaned digital edition can be evaluated independently of English admission or future print-page certification.

```sh
review="$HOME/.local/share/salafipedia-m4a-review"
run=23947350143e0853fa9d19cfb56c6700
report=4f54707efc25de8c6102d3e6122129e1c7e7106e60a22805e82618b6f6045fce
./bin/shiapedia import revalidate --run "$run" --data-dir "$review/review-library"
./bin/shiapedia import report --run "$run" --data-dir "$review/review-library" | sha256sum
# Run only after the named review and explicit publication authorization.
./bin/shiapedia import approve --run "$run" --report-sha256 "$report" \
	--reviewer "$REVIEWER" --attest-reviewed --authorize-publication --data-dir "$review/review-library"
./bin/shiapedia import promote --run "$run" --data-dir "$review/review-library"
./bin/shiapedia verify --data-dir "$review/review-library"
```

A fresh reimport in another production library uses `import --source openiti-wasitiyyah-jk000359 --file "$review/0728IbnTaymiyya.CaqidaWasitiyya.JK000359-ara1"` with that data directory and generates an exact report for that run. There are zero real published book editions and zero approved scholar identities in the retained review library.

## Remaining source blockers

- OpenITI alternate Wasitiyyah versions `Sham19Y0018098-ara1` and `Shamela0022665-ara1` need exact underlying editions and modern editorial-material rights.
- OpenITI Majmu versions `Shamela0007289-ara1` and `JK000381-ara1` have distinct byte size and blob digests. Both still need edition, paratext, volume and print-mapping review before body acquisition.
- IslamHouse 1880 includes modern critical material. Its attachment permissions and exact edition require confirmation. The Darussalam English product is a commentary lead with no established digital grant. A distinct translation, compatible edition and reviewed passage mapping remain open.
- Shamela and the AuthenticIlm derivative have catalogue and potential per-book formats. Their company, publisher and editorial rights have not cleared offline republication of a chosen edition. Quranpedia requires exact tafsir rights and edition matching. No matching university-hosted print scan was established in the inspected catalogue.
- Further foundational works remain in the acquisition queue. The one acquired OpenITI artifact was prioritized for an actual review package. [Source audit](SOURCES.md#m4a-individual-classical-editions)

## Measurements

Real staged file, native Linux/amd64 with Go 1.27.4: **0.07 s elapsed**, **20,092 KiB peak RSS**, and **1,019,904 bytes** for the stopped review database. Neither promotion duration nor production FTS latency applies before approval.

The larger synthetic benchmark processed 8,000 English-shaped catalogue cards across two volume identities and two hierarchical sections. Artifact size was 3,079,973 bytes. Staging took **0.93 s** and promotion **6.79 s**. The full test process reached **55,944 KiB peak RSS**. Twenty serial calls per path averaged **160.15 ms** for an all-record text match, **10.38 ms** for a bounded chapter and **8.90 ms** for a printed page. Four readers completed 48 mixed calls in **2.02 s**. These engineering measurements use synthetic text.

`EXPLAIN QUERY PLAN` exposed full permission-view materialization for three LEFT JOINs on reference and adjacent targets. The reader now uses bounded release/section or release/print-page index lookups and correlated primary-key permission checks. Before this change, the same synthetic chapter and page reads averaged about 403 ms per call. The query adjustment does not alter permissions.

The separate 96-record Arabic/English development library occupied **1,314,816 bytes**, with **32,768 bytes** in FTS shadow tables. The 8,000-record library occupied **29,630,464 bytes**, with **393,216 bytes** in FTS shadow tables. The real staging library's 32,768-byte FTS allocation is the empty index structure.

Mean loopback HTTP latency over 30 requests per route in the small development library was 12.05 ms for search, 2.80 ms for a scholar profile, 1.80 ms for the catalogue, 11.09 ms for a chapter and 9.68 ms for a printed page. Four HTTP clients completed 40 mixed requests in 164 ms. The native smoke test also ran against the real staging library and confirmed that the pending edition returned 404 on its direct reader route. Both servers exited zero on SIGTERM and stopped accepting requests.

| Target        | Executable bytes | Execution                |
| ------------- | ---------------- | ------------------------ |
| Linux/amd64   | 22,943,946       | Native smoke test passed |
| Linux/arm64   | 21,582,712       | CGO-free cross-build     |
| FreeBSD/amd64 | 22,446,785       | CGO-free cross-build     |
| FreeBSD/arm64 | 21,129,055       | CGO-free cross-build     |

The Linux executable SHA-256 is `76ad86045959ca539f10d42458e761ab5e24d7a0335d5a0bb1fb12640ccda449`. Native FreeBSD, hosted CI and browser appearance remain open. Browser discovery found no connected browser. Local template/HTTP checks covered the output.

Separate stopped copies of the M2 review, M3a hadith demonstration and M3b dua demonstration migrated and verified. Both original Quran reports reproduced their existing hashes after revalidation. The separate official comparison checked 6,236 Tanzil XML/TXT records and 12 QuranEnc CSV/API translation and note pairs. The original QuranEnc 24-hour application safeguard remains active.
