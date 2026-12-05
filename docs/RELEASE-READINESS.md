# Release readiness

Shiapedia `0.8.0-dev.shiapedia` is an engineering conversion with a usable local installation and explicit content gaps. It is not a complete authenticated Imami corpus or a public deployment qualification.

## Build evidence

Go 1.27.4, dependency pins unchanged, `CGO_ENABLED=0`, flags `-mod=readonly -trimpath -buildvcs=false`. Each target was built twice from the same source and toolchain and produced identical bytes. Build provenance is recorded separately; these flags deliberately omit an embedded VCS stamp. Documentation-only commits do not change these executables.

| Target        | Bytes    | SHA-256                                                            |
| ------------- | -------- | ------------------------------------------------------------------ |
| linux/amd64   | 24897121 | `0a74805844c030553956eba792d5196c54c3de3760209d66b5ae222d6a1a1eed` |
| linux/arm64   | 23311095 | `a9697f5b02396f287e8aeff32eb9b7012a7785aff65dd58d903640b4620bb4fb` |
| freebsd/amd64 | 24406070 | `2744a70800efd2b1b8260b7e54a50b07cf94a7ffb929eb645c68806a975895f0` |
| freebsd/arm64 | 22859772 | `8b5a2b59f84a0cd12beba58fe00d49fe730f16acc9fbe4ad7b625aa3fb6662f1` |

Native Linux tests, race tests, targeted fuzzing, vet, module verification, vulnerability scanning, operational smoke and actual Firefox checks passed. See [validation](VALIDATION.md). Cross-builds passed; native FreeBSD remains pending.

## Hosted workflow

The pinned GitHub Actions workflow retains formatting, verified modules, CGO-free tests, supported race tests, vet, vulnerability scanning, native Linux operational smoke and all four builds. The first hosted run passed ordinary Linux tests and all cross-builds, but a race fixture hit the default two-second initialization deadline. That setup now has an explicit 30-second budget, retaining the permission-denial assertions. The final [hosted qualification run](https://github.com/lex0de/shiapedia/actions/runs/47459901522) passed on code commit `fddb0e738b7bb041c6c26c80727c5e7a4d64431f` on 2026-12-05: Linux formatting, module verification, vet, full CGO-free tests, full race tests, native build, synthetic operational smoke, vulnerability scan and all four cross-build jobs. The subsequent documentation-only record changes no executable source; workflow configuration alone is not a hosted pass.

## Remaining gates

Qualified human review of the five new Arabic editions remains outstanding. No new religious publication or real dossier was approved by the conversion agent. New English and Persian editions, Shia Quran translation permissions, numbered hadith mappings, tafsir and ruling editions, source-attested devotional mapping and verified multilingual alignments remain content tasks.

Native FreeBSD, physical purge and filesystem power-loss qualification remain open. Current withdrawal and backup restrictions still apply. Do not admit sources whose retention conditions require an unqualified physical-removal guarantee. The canonical Shiapedia library shares the preserved independent withdrawal authority with the old installation; do not fork or re-adopt it to evade restrictions.

No public release, public service, scheduled task, publisher contact or remote-host access was performed. Public deployment remains an operator decision after the relevant security and operational gates are closed.
