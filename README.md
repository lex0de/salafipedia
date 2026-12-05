# Shiapedia

Shiapedia (شيعابيديا) is a self-hosted Twelver Shia Islamic library, devotional catalogue and source-based research platform. It supports Arabic and English, with independent Persian editions, conservative multilingual search and immutable citations. Its editorial scope is mainstream Usuli Twelver scholarship, the Quran, the teachings of the Prophet and Ahl al-Bayt, and Ja'fari jurisprudence.

The application retrieves attributed material. It does not act as a marja', authenticate narrations, generate translations or issue religious rulings. Corpus availability is explicit: new Arabic books are staged for genuine review, and unavailable translations and references remain unavailable. Historical Sunni and Salafi material is retained separately for deliberate comparative research.

## Contents

- [Requirements](#requirements)
- [Build and run](#build-and-run)
- [Content administration](#content-administration)
- [Configuration](#configuration)
- [Sources and rights](#sources-and-rights)
- [Preservation and qualification](#preservation-and-qualification)

## Requirements

[Go 1.27.4](https://go.dev/), the pinned modules in [go.mod](go.mod), and a native Linux or FreeBSD environment. Production binaries are CGO-free. SQLite and FTS5 are embedded through [modernc.org/sqlite](https://pkg.go.dev/modernc.org/sqlite). Reading requires no network, JavaScript framework, external database or AI service.

## Build and run

```sh
cd "$HOME/Projects/shiapedia"
mkdir -p bin
CGO_ENABLED=0 go build -mod=readonly -trimpath -o bin/shiapedia ./cmd/shiapedia
export SHIAPEDIA_DATA_DIR="$HOME/.local/share/shiapedia-production"
./bin/shiapedia library status
./bin/shiapedia verify --timeout 5m
./bin/shiapedia serve
```

Open http://127.0.0.1:8080. For a new empty installation, explicitly run `library init` at a new destination before `serve`. The converted installation already exists; do not initialize it again. [Quick start](docs/QUICK-START.md) explains source review and safe backups.

## Content administration

```sh
./bin/shiapedia sources manage
./bin/shiapedia review
./bin/shiapedia admin --listen 127.0.0.1:8091
```

The separate graphical administrator prints a session secret for its local login form. Stop the reader before maintenance actions. Approval requires a real reviewer, explicit attestation and separate publication authorization. Neither a download nor structural validation publishes a book.

Public routes include `/quran`, `/tafsir`, `/ahl-al-bayt`, `/hadith`, `/maraji`, `/fiqh`, `/duas`, `/ziyarat`, `/devotions`, `/books`, `/scholars`, `/theology`, `/topics`, `/evidence`, `/research`, `/comparative` and `/sources`. Historical `/refutations` and version-specific citation routes remain supported.

## Configuration

| Variable                  | Default                                   |
| ------------------------- | ----------------------------------------- |
| SHIAPEDIA_DATA_DIR        | XDG data directory / shiapedia-production |
| SHIAPEDIA_LISTEN          | 127.0.0.1:8080                            |
| SHIAPEDIA_BASE_URL        | http://127.0.0.1:8080                     |
| SHIAPEDIA_LOG_LEVEL       | info                                      |
| SHIAPEDIA_READ_TIMEOUT    | 10s                                       |
| SHIAPEDIA_WRITE_TIMEOUT   | 15s                                       |

Public query deadlines default to two seconds; offline administration defaults to five minutes. `--timeout` overrides either. Explicit flags take precedence. Old `SALAFIPEDIA_` variables are intentionally ignored, preventing accidental selection of the old production library. Environment files are optional and are not automatically sourced. [Example configuration](.env.example).

## Sources and rights

Application code is ISC-licensed. Religious texts, translations, digitizations and third-party assets retain their own conditions. Acquisition, storage, indexing, display, export and redistribution are independently checked. OpenITI materials retain attribution, noncommercial and share-alike notices. IslamQA remains comparative and link-only with six body-operation denials. [Actual coverage](docs/COVERAGE.md), [source evidence](docs/SOURCES.md), [pending reviews](docs/CONTENT-READINESS.md).

## Preservation and qualification

The original Salafipedia installation and withdrawal ledger are preserved. Shiapedia was restored through the application-controlled process with an independently retained checkpoint; original approvals, texts and citation identities were compared. [Conversion record](docs/CONVERSION.md).

Use `backup`, `restore`, `verify`, `maintenance`, `index` and `releases` commands rather than SQLite row copying. Restore always requires a new destination and independently trusted current ledger checkpoint. Physical purge and power-loss qualification remain open. Cross-builds do not establish native FreeBSD execution. [Current validation](docs/VALIDATION.md), [architecture](docs/ARCHITECTURE.md), [native qualification](docs/FREEBSD-QUALIFICATION.md).
