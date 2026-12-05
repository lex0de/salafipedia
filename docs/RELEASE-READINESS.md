# Release readiness

Shiapedia `0.8.0-dev.shiapedia` is an engineering conversion with a usable local installation and explicit content gaps. It is not a complete authenticated Imami corpus or a public deployment qualification.

## Build evidence

Go 1.27.4, dependency pins unchanged, `CGO_ENABLED=0`, flags `-mod=readonly -trimpath -buildvcs=false`. Each target was built twice from the same source and toolchain and produced identical bytes. Build provenance is recorded separately; these flags deliberately omit an embedded VCS stamp. Documentation-only commits do not change these executables.

| Target | Bytes | SHA-256 |
| ------ | ----- | ------- |
| linux/amd64 | 24894161 | `05d18b4848d81067e5729a00343c0021d37d0e385adbd90eb2689b219a19d024` |
| linux/arm64 | 23308847 | `39beed6d45b112af58e2802f6fb5d28630dcb940f32ab6e961390ebe2f4e8752` |
| freebsd/amd64 | 24403382 | `66312d34b5968d1c62d789d193e48876d5cc1304b113030f2af130262067db4b` |
| freebsd/arm64 | 22793228 | `4cbc65355b0fa9583873588657c6225267cbc41580be43a0f5041db3f263e173` |

Native Linux tests, race tests, targeted fuzzing, vet, module verification, vulnerability scanning, operational smoke and actual Firefox checks passed. See [validation](VALIDATION.md). Cross-builds passed; native FreeBSD remains pending.

## Hosted workflow

The pinned GitHub Actions workflow retains formatting, verified modules, CGO-free tests, supported race tests, vet, vulnerability scanning, native Linux operational smoke and all four builds. The first hosted run passed ordinary Linux tests and all cross-builds, but a race fixture hit the default two-second initialization deadline. That setup now has an explicit 30-second budget, retaining the permission-denial assertions. Follow the [actual hosted run history](https://github.com/lex0de/shiapedia/actions) for completed results; workflow configuration alone is not a hosted pass.

## Remaining gates

Qualified human review of the five new Arabic editions remains outstanding. No new religious publication or real dossier was approved by the conversion agent. New English and Persian editions, Shia Quran translation permissions, numbered hadith mappings, tafsir and ruling editions, source-attested devotional mapping and verified multilingual alignments remain content tasks.

Native FreeBSD, physical purge and filesystem power-loss qualification remain open. Current withdrawal and backup restrictions still apply. Do not admit sources whose retention conditions require an unqualified physical-removal guarantee. The canonical Shiapedia library shares the preserved independent withdrawal authority with the old installation; do not fork or re-adopt it to evade restrictions.

No public release, public service, scheduled task, publisher contact or remote-host access was performed. Public deployment remains an operator decision after the relevant security and operational gates are closed.
