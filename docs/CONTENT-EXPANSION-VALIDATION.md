> Legacy technical reference carried forward from Salafipedia. Historical measurements and private archive paths below are not new Shiapedia qualification claims. See [Shiapedia validation](VALIDATION.md) and [conversion](CONVERSION.md) for current results and commands. The original version is preserved under `legacy-salafipedia/`.

# M7a content expansion validation

## Actual acquisition and review state

The review library at `$HOME/.local/share/salafipedia-m7a.C8WhmbFd/review-library` has seven exact stages, 1,616 reading units, 310 section identities and seven digital volume identities. Section counts include their navigation roots. All seven are awaiting qualified editorial review and explicit publication. No real approval, real release or new real search projection was created. The source matrix distinguishes eight acquired Arabic originals, including the parser-blocked Tadmuriyyah, and two exact English PDFs retained outside structured ingestion. [Rights, artifact hashes and filenames](FOUNDATIONAL-WORKS.md)

| Source ID                           | Units / sections | Exact run                          | Exact report SHA-256                                               |
| ----------------------------------- | ---------------- | ---------------------------------- | ------------------------------------------------------------------ |
| `openiti-tawhid-jk006870`           | 220 / 137        | `c222b2512bba66df0eb31a579e56a93a` | `37868e89157c7b1dfe1bab12e50892783bb6e507fd276da2a3205a4f2ebbd18a` |
| `openiti-usul-jk006872`             | 15 / 5           | `ace0354b8211843317624ab365f5c484` | `a2d65539b54671042d93b31e273616de90014a72f8e09a97e4c5144cad916fd4` |
| `openiti-qawaid-jk006873`           | 7 / 5            | `48c62dd71b519a578cda2110264f29a7` | `3e6d25e19b7319a2292b5778d537c048c4a6b90ed4d5d29f8561decfa09262f9` |
| `openiti-kashf-jk006871`            | 28 / 3           | `7850c06b5a2b6efedb8355c5d5cfef37` | `fb69b643a780edffb6e96b577ba82de5eec4e143bf0e4e9c441c3195ec2927be` |
| `openiti-lumat-jk000352`            | 113 / 8          | `3293e26b77398ada03088b260f224916` | `716b33dcd72ccb4af850d6d39e11ae2e29bcab82256b7a120f5bf06c9de1f85a` |
| `openiti-sharh-sunna-jk000752`      | 165 / 1          | `4dc5593736fcfb2b36ee828b5ef00a7b` | `16dd19e2321fa26eec10a6e42ce28216bcb38b224b264050b2e0a0ab99a0ea3e` |
| `openiti-hamawiyyah-shamela0018381` | 1,068 / 151      | `c3e35cd191807c6d859309cceecf298f` | `764a0201b728d6d78d0b800b26354af7e778dae19bcb97e2e0ce31fc85bbd734` |

All original SHA-256 pins matched. Seven exact reports revalidated, and an independent token-order comparison of the originals and stored reading units matched all 66,074 tokens after excluding the documented OpenITI structural annotations. This is digital structural evidence. A comparison against the underlying print edition remains part of appropriate editorial review where the publication claims that identity. The English artifacts were inspected as exact files with 18 and 32 PDF pages respectively and no PDF JavaScript reported. The Al-Ibaanah file's copying and modification restrictions remain in force. Neither PDF has structured-stage reports or approved passage alignments.

The real Qawaid network acquisition used the canonical OpenITI work path. A second invocation reused the same artifact and exact report with no `connect` call in a traced Linux process. A mixed batch blocked the English PDF while independently retaining the already validated Qawaid stage. Actual limited preview and batch-report inspection ran on the private library. A separate synthetic test verified missing approval, exact confirmation and independent batch publication. [Owner commands](SOURCE-ACQUISITION.md)

## Production and operational preservation

The actual production inventory contained 6,236 Tanzil records, 6,236 Hilali-Khan records, 50 Wasitiyyah readings, 22 external links and zero dossiers. The existing independent withdrawal ledger remained at revision zero. The registered backup `20261203T150408Z` was verified with the existing independent trusted checkpoint on a private ledger copy. A supported restore installed registry revision 8 and kept schema 008. Exact comparisons in both directions across 15 retained tables matched, including original passages, versioned citations, artifacts, reviews, release admissions, provider checks and withdrawal history. The seven production file fingerprints matched before and after. The new review library's own operational backup verified and restored with all seven exact reports and parsed contents preserved, and zero approvals. The retained Wasitiyyah artifact and historical official Quran format comparisons passed again offline. No production content or approval was restaged.

## Measured performance and storage

The six-local-file staging batch took 0.28 s with 28,052 KiB peak RSS. The network Qawaid acquisition and stage took 0.38 s with 22,948 KiB peak RSS. Independent revalidation of all seven reports took 0.24 s with 23,328 KiB peak RSS. The review database occupied 3,305,472 bytes, managed staged originals 594,223 bytes and the verified review package 3,908,522 bytes. All ten retained original files occupy 1,816,617 bytes. The review database has zero indexed records. It uses 16,384 original and 16,384 normalized FTS shadow bytes for the initialized index structures.

The private production restore occupied 40,357,888 bytes. It held the same published corpus and QuranEnc restoration hold as the M6b reading measurement. Three runs of 150 requests per reader setting on the existing loopback workload had zero errors. One-reader p95 was 48.57 ms. Four-reader p95 was 99.44 ms with 75.34 requests/s. These results measure existing published texts and new catalogue metadata. The batch is awaiting review, so there is no new-real-edition publication, post-publication search or real bilingual timing claim. [M6b benchmark details and host](PERFORMANCE.md)

Staging the same seven originals alongside the existing publications on that private restore took 0.32 s and 27,680 KiB peak RSS. It reused database pages and left the file size and 6,286 eligible projections unchanged, with 659,456 original and 499,712 normalized FTS bytes. The same mixed benchmark after staging reported 45.11 ms one-reader p95 and 93.78 ms four-reader p95, with zero errors. The runs preceded the final edition relationship labels. Only published, currently readable records contribute to the measured search workload.

Twenty fresh Source Manager inventory invocations had a median of 30.43 ms for the review library and 121.91 ms for the production restore. p95 was 43.02 ms and 199.70 ms respectively. The synthetic book fixture's combined staging and publication command took 0.20 s with 23,644 KiB peak RSS. It used a 1,691,648-byte database and had 104 eligible projections. The separate synthetic mixed workload measured 32.80 ms four-reader p95. Forty warm exact bilingual passage requests measured 16.64 ms median and 19.27 ms p95.

Firefox 161 verified two columns at 1280 CSS pixels, stacked panels at 390 CSS pixels without horizontal overflow, explicit Arabic RTL and English LTR, independent version-specific citations, and the permission-checked print view. The synthetic HTTP service stopped cleanly. The terminal and database regressions were exercised independently of the browser.

## Executed checks

- The native Linux/amd64 CGO-free suite passed on the delivered tree. The full CGO-enabled race suite passed with a 35-minute test timeout. The store and web packages took 811.596 s and 291.786 s respectively. Final targeted race checks passed after the edition relationship labels were added. The original hard-coded registry inventory assertion was updated from 47 to 63 and both suites were rerun.
- Formatting, `git diff --check`, `go vet ./...`, `go mod verify` and `govulncheck -test ./...` with Go 1.27.4 first on PATH passed. Bounded `FuzzManifest` and `FuzzOpenITI` passed with 18,907 and 48,473 executions. Migrations 001–008 and dependency pins are unchanged.
- The native smoke script exercised the SQLite and operational suites, synthetic withdrawal and restoration, and graceful loopback shutdown. Its private log is `/tmp/salafipedia-native.cbbgfERl/qualification.log`. Final delivery HTTP smoke verified the existing Quran and Wasitiyyah, public metadata for the English edition leads, and refusal to expose staged text or a raw PDF path. The original format comparison checks ran separately with retained files.

## Build evidence

All four targets were built with Go 1.27.4, `CGO_ENABLED=0`, `-mod=readonly -trimpath -buildvcs=true` and the existing dependency pins. Only Linux/amd64 ran natively.

| Target        | Executable bytes | SHA-256                                                            |
| ------------- | ---------------- | ------------------------------------------------------------------ |
| Linux/amd64   | 24,613,072       | `d8c73b9951047002e6915103e9092fefbcde0a9bd9be9f0f038bfb6ccde35dab` |
| Linux/arm64   | 23,070,742       | `8c66d465018d9208cd7f7284a1c9626881184f37e5ea51c1506702c43ed859f9` |
| FreeBSD/amd64 | 24,116,837       | `1e716cd0a57a4e1c845affa76855071dc4f1865df25c52b7781a5b9b48a65226` |
| FreeBSD/arm64 | 22,556,299       | `bc757cbc5f40e8e71af8ff68805cdadfb0a5f09081564fa8f11d50aebb63c981` |

Native FreeBSD, hosted CI, physical purge and filesystem power-loss qualification remain outstanding.
