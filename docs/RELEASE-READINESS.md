# Release readiness

Shiapedia `0.8.0-dev.shiapedia` is an engineering conversion with a usable local installation and explicit content gaps. It is not a complete authenticated Imami corpus or a public deployment qualification.

## Build evidence

Go 1.27.4, dependency pins unchanged, `CGO_ENABLED=0`, flags `-mod=readonly -trimpath -buildvcs=false`. Each target was built twice from the same source and toolchain and produced identical bytes. Build provenance is recorded separately; these flags deliberately omit an embedded VCS stamp. Documentation-only commits do not change these executables.

| Target        | Bytes    | SHA-256                                                            |
| ------------- | -------- | ------------------------------------------------------------------ |
| linux/amd64   | 24886129 | `4ed0e91e8481f31c2a0b8c7044a440b041af7ac8391e8a383911096afc49f46d` |
| linux/arm64   | 23308943 | `0ad269482493a9265d9c342fd9f0d3de97c8caefa88532845209e5aa1979759c` |
| freebsd/amd64 | 24395446 | `8e9c5fb8afda4f743067ab5da7a43ec87fba049d959b5ba165b7b7078b461894` |
| freebsd/arm64 | 22793524 | `ee01bc12dc264a50c0391be7bb86ee2d5ff08236fa9181a0964e3a8a667e8fc6` |

Native Linux tests, race tests, targeted fuzzing, vet, module verification, vulnerability scanning, operational smoke and actual Firefox checks passed. See [validation](VALIDATION.md). Cross-builds passed; native FreeBSD remains pending.

## Hosted workflow

The pinned GitHub Actions workflow retains formatting, verified modules, CGO-free tests, supported race tests, vet, vulnerability scanning, native Linux operational smoke and all four builds. The first hosted run passed ordinary Linux tests and all cross-builds, but a race fixture hit the default two-second initialization deadline. That setup now has an explicit 30-second budget, retaining the permission-denial assertions. Follow the [actual hosted run history](https://github.com/lex0de/shiapedia/actions) for completed results; workflow configuration alone is not a hosted pass.

## Remaining gates

Qualified human review of the five new Arabic editions remains outstanding. No new religious publication or real dossier was approved by the conversion agent. New English and Persian editions, Shia Quran translation permissions, numbered hadith mappings, tafsir and ruling editions, source-attested devotional mapping and verified multilingual alignments remain content tasks.

Native FreeBSD, physical purge and filesystem power-loss qualification remain open. Current withdrawal and backup restrictions still apply. Do not admit sources whose retention conditions require an unqualified physical-removal guarantee. The canonical Shiapedia library shares the preserved independent withdrawal authority with the old installation; do not fork or re-adopt it to evade restrictions.

No public release, public service, scheduled task, publisher contact or remote-host access was performed. Public deployment remains an operator decision after the relevant security and operational gates are closed.
