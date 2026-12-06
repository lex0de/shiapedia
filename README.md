# Shiapedia

Shiapedia *(شيعابيديا)* is a self-hosted Twelver Shia Islamic library, devotional catalogue and source-based research platform. It supports Arabic and English, with independent Persian editions, conservative multilingual search and immutable citations. Its editorial scope is mainstream Usuli Twelver scholarship, the Quran, the teachings of the Prophet and Ahl al-Bayt, and Ja'fari jurisprudence.

The application retrieves attributed material. It does not act as a marja', authenticate narrations, generate translations or issue religious rulings. The active library is exclusively Twelver. Individually evidenced source-faithful digital editions can be admitted under the owner's S2 policy without inventing a scholarly review. Former primary Sunni/Salafi sources remain inactive historical records. Actual coverage and source limitations are explicit.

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
./bin/shiapedia serve --timeout 5s
```

Open http://127.0.0.1:8080. For a new empty installation, explicitly run `library init` at a new destination before `serve`. The converted installation already exists; do not initialize it again. [Quick start](docs/QUICK-START.md) explains source review and safe backups.

## Content administration

```sh
./bin/shiapedia sources manage
./bin/shiapedia sources references
./bin/shiapedia sources acquire-eligible --language en
./bin/shiapedia sources missing-translations --language en
./bin/shiapedia sources publish-references --confirm local-reference
./bin/shiapedia admin --listen 127.0.0.1:8091
```

The separate graphical administrator prints a session secret for its local login form. Stop the reader before maintenance actions. Source-faithful reference admission records exact technical evidence and owner-policy authorization separately from genuine human reviews. Downloads remain private staging. Rights, fidelity defects and qualified-review requirements cannot be bypassed.

Optional local reading preferences support typography, themes and stable bookmarks without saving original quotations. Readers and search remain usable without JavaScript.

Public routes include `/quran`, `/tafsir`, `/ahl-al-bayt`, `/hadith`, `/maraji`, `/fiqh`, `/duas`, `/ziyarat`, `/devotions`, `/books`, `/scholars`, `/theology`, `/topics`, `/evidence`, `/research` and `/sources`. Historical `/refutations` and version-specific citation routes remain supported.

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

The Quran retains the exact Tanzil Uthmani Hafs Arabic and complete Ali Quli Qarai English editions. S3 adds 1,451 numbered English Al-Kafi reports, an independently identified bilingual Nahj al-Balaghah PDF, nine individual Arabic devotional texts, Al-Tibyan tafsir, Tashih al-Itiqadat, Awail al-Maqalat and Al-Nihayah. Whole-book Four Books references remain distinct from numbered narrations; Tahdhib remains partial. PDF contents metadata is distinct from structured religious text. [Actual coverage and limitations](docs/COVERAGE.md), [English editions](docs/ENGLISH-EDITIONS.md).

Application code is ISC-licensed. Religious texts, translations, digitizations and third-party assets retain their own conditions. Acquisition, storage, indexing, display, export and redistribution are independently checked. OpenITI materials retain attribution, noncommercial and share-alike notices. Excluded historical sources have no active catalogue, reader or search access. [Actual coverage](docs/COVERAGE.md), [source evidence](docs/SOURCES.md), [pending reviews](docs/CONTENT-READINESS.md).

## Preservation and qualification

The original Salafipedia installation and withdrawal ledger are preserved. Shiapedia was restored through the application-controlled process with an independently retained checkpoint; original approvals, texts and citation identities were compared. [Conversion record](docs/CONVERSION.md).

Use `backup`, `restore`, `verify`, `maintenance`, `index` and `releases` commands rather than SQLite row copying. Restore always requires a new destination and independently trusted current ledger checkpoint. Physical purge and power-loss qualification remain open. Cross-builds do not establish native FreeBSD execution. [Current validation](docs/VALIDATION.md), [architecture](docs/ARCHITECTURE.md), [native qualification](docs/FREEBSD-QUALIFICATION.md).
