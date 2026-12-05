# Native Linux and FreeBSD qualification

Cross-builds for Linux/amd64, Linux/arm64, FreeBSD/amd64 and FreeBSD/arm64 pass. Only Linux/amd64 has current native execution evidence. No remote machine was accessed, no FreeBSD results were invented and no service was installed.

On an actual FreeBSD kernel, use the checkout and Go 1.27.4 as an unprivileged user. Populate the pinned module cache beforehand if needed. The script then uses `GOPROXY=off`, creates a new private synthetic directory, records kernel, architecture, filesystem, commit, dependencies and logs, and never opens an existing library:

```sh
cd "$HOME/Projects/shiapedia"
go version
go mod download all
./scripts/qualify-native.sh
```

The full procedure builds a CGO-free executable, runs tests with a 15-minute budget, tests SQLite FTS5, Unicode, WAL, per-connection PRAGMAs, foreign keys, cancellation, filesystem restrictions, reader/maintenance locks, synthetic imports, backup, withdrawal recovery, restoration, index verification, loopback HTTP and graceful SIGTERM. Logs identify every executed check and skip. No religious corpus download or provider check is performed.

Supported race execution requires an existing compiler and has a 35-minute budget. FreeBSD/arm64 is outside the selected Go race toolchain's supported matrix; report that skip rather than a pass. `--skip-race` records an explicit skip; `--smoke-only` runs selected SQLite/operational checks and records that the full suite and race were skipped. Current Linux smoke qualification passed separately from full Linux test and race runs. Power-loss qualification remains open.

The script is portable POSIX shell and uses Go for application operations. Run independently on FreeBSD/amd64 and FreeBSD/arm64 to establish runtime evidence. Hosted Linux CI and cross-compilation do not close these gates. Retain the emitted private qualification directory and inspect failures before retrying. No third-party native runner or paid service has been configured.
