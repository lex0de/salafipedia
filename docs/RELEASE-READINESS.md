# Release readiness

Shiapedia `0.8.0-dev.shiapedia` is an engineering conversion with a usable local installation and explicit content gaps. It is not a complete authenticated Imami corpus or a public deployment qualification.

## Build evidence

Go 1.27.4, dependency pins unchanged, `CGO_ENABLED=0`, flags `-mod=readonly -trimpath -buildvcs=false`. Each target was built twice from the same source and toolchain and produced identical bytes. Build provenance is recorded separately; these flags deliberately omit an embedded VCS stamp. Documentation-only commits do not change these executables.

| Target        | Bytes    | SHA-256                                                            |
| ------------- | -------- | ------------------------------------------------------------------ |
| linux/amd64   | 24897305 | `de714806a2cc95104e790b7c916c5fe5aaa228fb121f6b729de6c6eb528230c7` |
| linux/arm64   | 23310895 | `b614c7fa36aebe02d9097cc9b0d4a0851fcacbb465ef521202b03d3c9643b8ec` |
| freebsd/amd64 | 24406222 | `9b1074b92680581e5b3265c23bda2a36093b68d235d98d8e859dbc26bd13dd68` |
| freebsd/arm64 | 22859900 | `aa1fe0f5a12fad057fe150da8c7b9355e0a229b7ed3c66c45207fb3e57245efa` |

Native Linux tests, race tests, targeted fuzzing, vet, module verification, vulnerability scanning, operational smoke and actual Firefox checks passed. See [validation](VALIDATION.md). Cross-builds passed; native FreeBSD remains pending.

## Hosted workflow

The pinned GitHub Actions workflow retains formatting, verified modules, CGO-free tests, supported race tests, vet, vulnerability scanning, native Linux operational smoke and all four builds. The first hosted run passed ordinary Linux tests and all cross-builds, but a race fixture hit the default two-second initialization deadline. That setup now has an explicit 30-second budget, retaining the permission-denial assertions. Follow the [actual hosted run history](https://github.com/lex0de/shiapedia/actions) for completed results; workflow configuration alone is not a hosted pass.

## Remaining gates

Qualified human review of the five new Arabic editions remains outstanding. No new religious publication or real dossier was approved by the conversion agent. New English and Persian editions, Shia Quran translation permissions, numbered hadith mappings, tafsir and ruling editions, source-attested devotional mapping and verified multilingual alignments remain content tasks.

Native FreeBSD, physical purge and filesystem power-loss qualification remain open. Current withdrawal and backup restrictions still apply. Do not admit sources whose retention conditions require an unqualified physical-removal guarantee. The canonical Shiapedia library shares the preserved independent withdrawal authority with the old installation; do not fork or re-adopt it to evade restrictions.

No public release, public service, scheduled task, publisher contact or remote-host access was performed. Public deployment remains an operator decision after the relevant security and operational gates are closed.
