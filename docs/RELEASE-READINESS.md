# Release readiness

Shiapedia `0.8.0-dev.shiapedia` is an engineering conversion with a usable local installation and explicit content gaps. It is not a complete authenticated Imami corpus or a public deployment qualification.

## Build evidence

Go 1.27.4, dependency pins unchanged, `CGO_ENABLED=0`, flags `-mod=readonly -trimpath -buildvcs=false`. Each target was built twice from the same source and toolchain and produced identical bytes. Build provenance is recorded separately; these flags deliberately omit an embedded VCS stamp. Documentation-only commits do not change these executables.

| Target | Bytes | SHA-256 |
| ------ | ----- | ------- |
| linux/amd64 | 24886328 | `0d00e113434db3cd794bf8f01f36ce6db12eaed9031b8976f914df480f2a25a4` |
| linux/arm64 | 23309094 | `a85704876904acb08baaf7aacb767d270f0bb6860b11f0a7b73d297b13217ace` |
| freebsd/amd64 | 24395445 | `befbdccc0ddcba6c878faf1df305282c1dcafabe85552440473a70825835a54b` |
| freebsd/arm64 | 22792371 | `560ce941b88b5c2718f2815f1c6e851f7c33402030de3307b41ab7f5aafbf4b5` |

Native Linux tests, race tests, targeted fuzzing, vet, module verification, vulnerability scanning, operational smoke and actual Firefox checks passed. See [validation](VALIDATION.md). Cross-builds passed; native FreeBSD remains pending.

## Hosted workflow

The pinned GitHub Actions workflow retains formatting, verified modules, CGO-free tests, supported race tests, vet, vulnerability scanning, native Linux operational smoke and all four builds. Actual execution results will be recorded after pushing the conversion. Workflow configuration alone is not a hosted pass.

## Remaining gates

Qualified human review of the five new Arabic editions remains outstanding. No new religious publication or real dossier was approved by the conversion agent. New English and Persian editions, Shia Quran translation permissions, numbered hadith mappings, tafsir and ruling editions, source-attested devotional mapping and verified multilingual alignments remain content tasks.

Native FreeBSD, physical purge and filesystem power-loss qualification remain open. Current withdrawal and backup restrictions still apply. Do not admit sources whose retention conditions require an unqualified physical-removal guarantee. The canonical Shiapedia library shares the preserved independent withdrawal authority with the old installation; do not fork or re-adopt it to evade restrictions.

No public release, public service, scheduled task, publisher contact or remote-host access was performed. Public deployment remains an operator decision after the relevant security and operational gates are closed.
