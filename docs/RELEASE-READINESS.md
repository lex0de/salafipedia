# M6b release readiness

The normal executable remains CGO-free. Candidate version `0.6.0-dev.m6b` was built from the M6b working tree based on `5756983eb2abfc32f48700ac0b8ba7defd93d469`, with Go 1.27.4 and the existing `go.mod` and `go.sum`. The executables embed the baseline commit and dirty working tree status. The build flags were `-mod=readonly -trimpath -buildvcs=true` and `CGO_ENABLED=0`, with explicit target OS and architecture.

| Target        | Executable bytes | SHA-256                                                          |
| ------------- | ---------------- | ---------------------------------------------------------------- |
| linux/amd64   | 24,356,265       | `f7401206ac17914ff53f24c73854586ca6f9852b636e953440ee4eb6daccd668` |
| linux/arm64   | 22,837,615       | `04946b64473a0b38d2c99914bec90dc74924e52276cce13f89974aa951b5c963` |
| freebsd/amd64 | 23,858,718       | `d93c29b8513b32db9c96c9ef521227e2dc43c8beefa5b6668426ee5423f09038` |
| freebsd/arm64 | 22,323,396       | `2e7c2953802299f28c440fbdd7955a271db6b8595d7309f1c945296330c30dc5` |

Each target was built twice with the same source and toolchain. The corresponding binaries were byte-identical with `cmp`. This demonstrates repeatability in the measured checkout. Building from the final commit changes embedded VCS metadata, so recompute release hashes after committing. The complete `go version -m` outputs were retained privately with the builds. The pinned direct modules remain SQLite `modernc.org/sqlite v1.63.0` and `golang.org/x/text v0.44.0`.

```sh
mkdir -p bin
CGO_ENABLED=0 GOOS=freebsd GOARCH=amd64 go build -mod=readonly -trimpath -buildvcs=true \
	-o bin/salafipedia-freebsd-amd64 ./cmd/salafipedia
go version -m bin/salafipedia-freebsd-amd64
```

Use the required target for the installed Go binary. On Linux use `sha256sum` for a local hash. On FreeBSD use the system `sha256` tool.

## Acceptance gates

| Gate | State |
| ---- | ----- |
| Native Linux | CGO-free test and operational smoke run on Linux/amd64. Test details are in the operational record. |
| Native FreeBSD | Pending for amd64 and arm64. Executables and store/SQLite test binaries cross-built. |
| Hosted CI | Workflow configuration updated. Hosted execution pending. |
| Performance | Four-reader production-copy target met on the documented Linux workload. Larger synthetic SQL and higher-concurrency variability are recorded. |
| Production safety | Existing schema-008 production, ledger and backup inventory verified read-only. Restore and destructive-path checks used isolated libraries. |
| Physical purge | Restricted to inventory and logical withdrawal. Reconstruction and power-loss evidence remain open. |
| Public deployment | Pending separate authorization and operational review. |

The current GitHub workflow verifies the pinned module graph, formats and tests source, runs vet and the supported Linux race build, checks known vulnerabilities and compiles four targets. The Linux job now has a 55-minute budget, with a bounded 35-minute race run. No FreeBSD job or unreviewed third-party action is configured. [FreeBSD qualification script and evidence](FREEBSD-QUALIFICATION.md) · [Performance](PERFORMANCE.md) · [Purge restrictions](PURGE-VALIDATION.md)
