> Historical S1 conversion record. These measurements and publication states predate S2. See [current validation](../VALIDATION.md).

# Shiapedia conversion validation

Dates: 2026-12-04 through 2026-12-05. Application: `0.8.0-dev.shiapedia`. Native host: Linux/amd64, kernel 7.0.0-44-generic, Ryzen 7 6800HS, 16 logical CPUs, local ext4. Go 1.27.4 and all dependency pins are unchanged. This record concerns software and digital preservation, not religious authentication or complete corpus availability.

## Preservation and conversion

The pre-conversion recovery branch points to `55cb211`. GitHub repository ID was unchanged by the rename. The existing schema-008 backup was verified and restored with a previously retained independent checkpoint into both the new production directory and a private qualification directory. The old production database, three original artifact files, independent ledger and two existing backup registrations match their pre-conversion SHA-256 fingerprints.

Full original row comparisons matched for artifacts, source revisions, documents, document versions, passages, citations, editorial reviews, import reviews, release admissions, editions, releases and Quran conventions. All 63 inherited source specifications remain identical. Migrations 001 through 008 remain unchanged. Migration 009 adds editorial traditions, person roles and immutable source-attested locators; it does not rewrite source passages or approvals.

The new library retains the three original publications: 6,236 Arabic Quran records, 6,236 Hilali-Khan records and 50 Wasitiyyah units. The restored English release awaits an explicit provider refresh before display. Five additional Arabic artifacts produced 33,831 structurally validated reading units awaiting qualified review. No new human approval, translation, numbered hadith corpus or real dossier publication was invented. See [coverage](https://github.com/lex0de/shiapedia/blob/1f8c9b82341589618d6c295c408a3e95b953b1ac/docs/COVERAGE.md) and [exact artifacts and reports](https://github.com/lex0de/shiapedia/blob/1f8c9b82341589618d6c295c408a3e95b953b1ac/docs/SOURCES.md).

## Executed engineering checks

The complete CGO-free tests passed with `go test -mod=readonly -count=1 -timeout 15m ./...`. The complete supported race suite passed with CGO enabled for testing and a 35-minute budget; the store package took 967 seconds. Production executables remain CGO-free. Formatting, vet and module verification passed. `govulncheck` v1.10.0 with `-test ./...` reported no vulnerabilities.

Eight-second, two-worker fuzz runs passed for keyed Quran JSONL, OpenITI structural parsing and safe search compilation. They executed 55,836, 87,895 and 210,808 cases respectively. Synthetic full-Persian Quran round-trip tests check all 6,236 keys without presenting their invented fixture strings as religious text. A synthetic Persian book test checks actual RTL rendering, explicit reviewed pairing and Persian-only reading without inventing a real translation. Synthetic semantic-locator publication and subsequent permission denial test private staging, exact version ownership and suppressed public access. Existing import, dossier, citation, backup, withdrawal, rollback and recovery regressions remain in the suite.

`./scripts/qualify-native.sh --smoke-only` passed on native Linux. It exercised selected SQLite, filesystem and recovery checks, synthetic initialization, backup, withdrawal, stale-checkpoint rejection, restoration, index verification, loopback HTTP and graceful SIGTERM. Its broader test and race skips are separate from the full runs above. No native FreeBSD execution or power-loss experiment was performed.

## Browser and administration

Native Firefox 161 with geckodriver 0.37.1 checked nine public routes at actual 1,280 and 390 CSS-pixel viewports. Quran RTL markup, wrapping without horizontal overflow, keyboard skip-link focus, 200% browser zoom and native PDF printing of the permission-checked Arabic Quran view passed. Print layout was reduced from eleven to three pages for Surah 112 by compacting provenance and printing byte-identical edition notices once, while retaining every verse, note, locator, version and original URL. Homepage and Quran screenshots were visually inspected. Authentication, source inventory and exact-report private Arabic preview passed in the separate graphical administrator. No attestation or publication form was submitted.

Actual browser testing found a `no-referrer` conflict with Firefox's native form Origin header. The administrator now uses `same-origin`, retaining strict Origin validation without disclosing cross-origin referrers. Unit tests cover authentication, Host, Origin, CSRF, repeated fields and GET mutation rejection. This is targeted engineering evidence, not a complete independent security audit or accessibility certification.

## Performance and builds

[Performance](https://github.com/lex0de/shiapedia/blob/1f8c9b82341589618d6c295c408a3e95b953b1ac/docs/PERFORMANCE.md) records three repetitions at one and four readers, with 1,080 measured HTTP requests and no request errors. Four-reader p95 was 121.79 to 129.92 ms. The five new Arabic editions remain staged and are not included in searchable-corpus measurements. English provider unavailability and absent Imami full-text corpora limit what those measurements establish.

Four CGO-free target builds passed, with identical output from two builds using the same source, toolchain and flags. [Release readiness](https://github.com/lex0de/shiapedia/blob/1f8c9b82341589618d6c295c408a3e95b953b1ac/docs/RELEASE-READINESS.md) records sizes, hashes and hosted workflow results. Cross-compilation is not native FreeBSD qualification.

## Retained evidence and open gates

Private evidence is under `$HOME/.local/share/shiapedia-conversion-20261204T172736Z`: original fingerprints, full preservation comparisons, acquisition inventories, exact staged reports, browser scripts, screenshots, print output and build metadata. Test logs also remain under `/tmp/shiapedia-*.log`; these temporary logs are not a durable backup strategy. No private ledger identity, head, login secret or source body is committed.

Open gates: qualified editorial review of the five acquired Arabic editions; actual English and Persian acquisitions; verified semantic numbering and source relationships; current QuranEnc verification; native FreeBSD runtime; physical purge; filesystem power-loss qualification; and any hosted workflow not actually completed. Unavailable corpus coverage is shown explicitly. Public deployment was not performed.

Hosted clean-cache diagnosis reproduced an offline full-module-graph inventory failure after the ordinary build-subset download. CI now prepares `go mod download all` before module verification and offline native qualification; no dependency version was changed. Failed synthetic native qualification now prints the last diagnostic log lines as well as retaining the private log path.

The clean-cache Linux operational smoke then passed with the complete pinned graph. Its Research and historical Refutation route checks use the current rendered title. Additional eight-second fuzz runs passed for dossier authoring, original-text highlighting and the independent ledger parser; native Firefox also passed synthetic Persian single-edition and reviewed parallel readers at both desktop and mobile widths.

## Completed hosted qualification

[GitHub Actions run 47459901522](https://github.com/lex0de/shiapedia/actions/runs/47459901522) passed all five jobs on code commit `fddb0e738b7bb041c6c26c80727c5e7a4d64431f`, including the complete supported race suite, clean-cache operational smoke and vulnerability scan. Earlier failed runs remain recorded; their fixture deadline, full-graph cache preparation and stale smoke-title findings were corrected without disabling integrity checks. Native FreeBSD, physical purge and power-loss qualification remain open.
