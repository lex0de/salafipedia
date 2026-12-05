# Shiapedia sources

Registry revision 11 contains 78 entries. The 63 Salafipedia specifications are unchanged; added entries distinguish qualified artifacts from providers and edition candidates. Existing human approvals remain exact-record evidence, not blanket provider admission.

## Qualified Arabic acquisition

All five staged editions use the individually pinned OpenITI release commit `cfc4157a3cf2054c0888f133970a4eaa3e22e58c`. OpenITI documents [CC BY-NC-SA 4.0](https://openiti.org/documentation/). Original artifacts and YAML are retained privately. Source-specific cleaned-version warnings and removed modern paratext remain review requirements.

| Source                         | Original artifact SHA-256                                          | Exact validation report SHA-256                                    | State           |
| ------------------------------ | ------------------------------------------------------------------ | ------------------------------------------------------------------ | --------------- |
| openiti-imami-al-kafi          | `7cd0df733916b9a32e4d6785d4d3f8f443905d988eaf1e4b2a5012902032fdd9` | `73dbebf8568412a9e9b10f65f01474c2e58b3072081bd498bd65351ea2a4e99f` | awaiting-review |
| openiti-imami-nahj-al-balaghah | `eae1127a8e95f90f85892086a29b5030196817be1ccce86164f118f0f1f3409f` | `a2c1a5052ed34fb3cd563625d0981c9161f5f673acfad9dfdd2f7bf19e644ab6` | awaiting-review |
| openiti-imami-saduq-itiqadat   | `f048f92fd9005e9258d01f5f483d117f726fed4572cda195f568ae17d0f7a2b0` | `07ef6b6a44c99485dd8aae518f9863f9513eb0b38add388816e747f7dd283a75` | awaiting-review |
| openiti-imami-saduq-tawhid     | `6515953d56b0270a1e35938451fab0b17506eb65b337818430dc8db7719b22bc` | `e0e891f2861329ed8f53bb9c17948598aae07696a80e296886973a726651e78f` | awaiting-review |
| openiti-imami-sahifa-jamiah    | `703cb6c475f410058d27106c30e35ea5129113eb01ac569814c9ac11ea70b5d5` | `10da09c2ff887fa994590c3e4df39eb444ba49eb4d91dda148c20024698f64d6` | awaiting-review |

Canonical retained originals are in `$HOME/.local/share/shiapedia-production/artifacts/sha256/`, using the exact hash above as filename. Additional original downloads, YAML, inventories and acquisition logs are in `$HOME/.local/share/shiapedia-conversion-20261204T172736Z/sources/`. No new edition has been human-reviewed or published.

## Other investigated routes

- [Thaqalayn terms](https://thaqalayn.com/terms): the current 2026-10-01 grant covers public library content and translations for rights held by the foundation, with attribution, source/licence links and change disclosure. It is not merely a software licence. The selected public chapter returned 403 and robots disallows API paths. No blocked access or third-party dump was used. An authorized export with exact edition/translator inventory is needed.
- [Al-Sistani official publications](https://www.sistani.org/english/book/48/): Islamic Laws fourth English edition is identified by the [translator preface](https://www.sistani.org/english/book/48/2115/) as Mohammed Ali Ismail, March 2023, updating the Persian 36th edition of 2021. Downstream storage, indexing and display permissions remain unresolved. The office and permitted factual links are available; no ruling body was acquired.
- [WOFIS notice](https://www.wofis.com/pdfs/books/5/AL-KAFI%20The%20Book%20of%20Reason%20and%20Ignorance.pdf): personal-study copies and limited attributed quotations are distinguished from website republication. The direct official PDF request returned 403, so no English artifact was retained. No alternative unauthorized mirror was acquired.
- Al-Islam.org Qarai, Shakir, Mir Ahmed Ali/Puya and Al-Mizan leads identify useful editions, but platform hosting permission is not treated as an unrestricted downstream licence. Translation, commentary, edition and update conditions remain independent.
- The acquired Masaha Irshad artifact is retained privately, but structural validation stops at an irregular heading depth on source line 4804. Its incomplete edition metadata and structural cautions require further comparison; it was not forced through validation.
- The expanded al-Abtahi Sahifah is explicitly distinguished from the standard collection and must not use its numbering silently.

No provider was contacted. [Unsent permission requests](PERMISSION-REQUESTS.md). [Coverage](COVERAGE.md).
