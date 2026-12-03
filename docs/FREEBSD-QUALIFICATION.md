# Native platform qualification

Run the qualification from the repository root as an unprivileged user on the target kernel. Use local storage, Go 1.27.4 and the pinned authenticated module cache. The script sets `GOPROXY=off`. Prepare the Go toolchain and run `go mod download` beforehand on a suitable authorized machine if you need to populate the cache. The script creates an independent synthetic library and never opens any existing library.

```sh
go version
uname -a
./scripts/qualify-native.sh
```

The command reports its private log directory. Retain `qualification.log` with the native kernel, OS/architecture, Go version, checkout identity and dirty-state listing, dependency graph, filesystem and binary digest. Use `SALAFIPEDIA_QUALIFY_PORT=18669 ./scripts/qualify-native.sh` if the default loopback port is occupied. Check every failed command before retrying. A filesystem where file or directory synchronization fails is a qualification failure for these operations.

The default mode runs CGO-free build and full tests, dedicated SQLite tests, focused filesystem and ledger recovery tests, backup, withdrawal, stale checkpoint rejection, restore, index verification, loopback reader/search and graceful SIGTERM. Dedicated tests cover WAL recovery after an abruptly exited process, per-connection PRAGMAs, foreign-key enforcement and cancellation. The operational tests qualify hard-link, no-follow and shared reader/exclusive maintenance behavior. These tests model process interruption. Physical power-loss behavior needs separate evidence.

| Native target | CGO-free tests | Race |
| ------------- | -------------- | ---- |
| Linux/amd64   | Run by default | Run if the configured C compiler is available |
| Linux/arm64   | Run by default | Run if the configured C compiler is available |
| FreeBSD/amd64 | Run by default | Run if the configured C compiler is available |
| FreeBSD/arm64 | Run by default | Unsupported by this Go race toolchain |

The race executable uses CGO only for testing and has a 35-minute test timeout. The ordinary test budget is 15 minutes. `--skip-race` explicitly records a race skip. `--smoke-only` retains the SQLite and focused operational tests and records the broader suite and race skips. The production executable is CGO-free in all modes. [Go race toolchain support](https://go.dev/doc/articles/race_detector#requirements)

The full script passed on the Linux/amd64 development host, including the race suite, synthetic withdrawal and recovery, and graceful native HTTP shutdown. Its private log is `/tmp/salafipedia-native.3E9MWGeK/qualification.log`. The host had no provisioned FreeBSD guest or authorized FreeBSD host. The FreeBSD application and operational test binaries are compile evidence. Run the script separately on actual FreeBSD/amd64 and FreeBSD/arm64 installations to close the respective runtime gates. [Release readiness](RELEASE-READINESS.md) · [Executed Linux checks](OPERATIONS-VALIDATION.md#executed-checks-and-outstanding-evidence)

GitHub's official hosted and self-hosted runner OS lists omit FreeBSD. The current workflow retains pinned Linux actions and FreeBSD cross-builds. An operator-controlled native FreeBSD test host running this standalone script is the initial native automation option. Integrating an external service or runner requires a separate decision. [Hosted runner platforms](https://docs.github.com/en/actions/concepts/runners/github-hosted-runners) · [Self-hosted runner platforms](https://docs.github.com/en/actions/reference/runners/self-hosted-runners#supported-operating-systems)
