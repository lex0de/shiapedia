Historical S2 receipt. For current operation use [S3 validation](../VALIDATION.md) and [current coverage](../COVERAGE.md).

# Shiapedia S2 validation

Executed on 2026-12-05 with `0.9.0-dev.s2`, Go 1.27.4 and unchanged dependency pins. Native host: Linux/amd64, kernel 7.0.0-44-generic, AMD Ryzen 7 6800HS, 16 logical CPUs, local ext4. This is engineering and source-reproduction evidence, not authentication of every religious assertion. The original conversion record is preserved in [history](CONVERSION-VALIDATION.md).

## Actual production result

The active installation is `$HOME/.local/share/shiapedia-production`, schema 011, registry 12. Its authority remains `$HOME/.local/share/salafipedia-production.operations`. No replacement ledger, fictitious legal withdrawal or physical purge was performed.

Search-index verification reports exactly 92,744 eligible and projected passages, zero missing, zero ineligible and zero dossier projections. The readable inventory is 92,744 documents in twelve editions: 80,272 Arabic book reading units and two complete 6,236-key Quran editions, Arabic Tanzil and English Qarai. Fourteen releases remain historically published, including two excluded releases. Seven of 29 retained external records are active; the former 22 are excluded. Forty Twelver/Ahl al-Bayt candidate profiles are public. Zero real dossiers are published. [Exact source inventory, limitations and artifact/report hashes](S2-COVERAGE.md).

Before maintenance, existing processes were inspected, the bound installation was verified, free space was checked and the supported pre-S2 operational backup was verified. The recovery branch `recovery/shiapedia-before-s2-20261205` preserves commit `1f8c9b82341589618d6c295c408a3e95b953b1ac` and was pushed. Development used supported private restores, not copied bound databases.

Full old-row comparisons against the pre-S2 backup found zero changed or missing original rows: all 14,279 citations and document versions, 14,998 passages, four source revisions, four actual human reviews and four original release admissions remain identical. All eight existing report digests remain unchanged. All thirteen recorded original file fingerprints still match, including the inactive Salafipedia database, independent ledger JSON and retained old/new production artifacts. New reference admission added ten distinct technical records without creating human reviews.

Migrations 001-009 are byte-identical to the pre-S2 commit. Migration 010 introduces editorial exclusion and technical reference evidence. Migration 011 adds the measured release/edition lookup index without changing originals. Exclusion is enforced through shared version eligibility and active source gates across readers, metadata, snippets, facets, citations, copying, printing, dossiers, import, rollback and old-backup restoration.

## Backup and recovery

The private verified backup paths are `$HOME/.local/share/shiapedia-backups/pre-s2-20261205`, `post-s2-20261205` and `post-s2-final-20261205`. The final package contains schema 011, fourteen artifacts and the preserved independent authority evidence. The first post-S2 package was restored through the supported command using an independently retained preexisting checkpoint into `[private S2 qualification location omitted]`, then migrated to 011. That restoration took 36.989 seconds and verified before success. The final schema-011 package was independently restored into a second new private directory in 34.283 seconds; all citation/version/passage, import, review, reference evidence and artifact comparisons matched again.

Production/restore comparisons matched all 99,030 citations and document versions, 99,749 passages, fourteen complete import runs, four human reviews, ten technical validations/publications, editorial classifications, provider checks and every artifact hash. Readability remained 92,744. An older pre-S2 backup was also restored and migrated with the current policy during qualification: former exclusions remained active. This does not establish power-loss durability or physical erasure.

## Executed engineering checks

Full native CGO-free tests passed, including the final index migration: `CGO_ENABLED=0 go test -count=1 -timeout 15m ./...`. The final complete local store run took 42.538 seconds and web run 15.168 seconds. The complete supported local race suite passed earlier S2 code with CGO enabled for testing; store took 979.060 seconds. Targeted final admission, catalogue and web race checks also passed. Hosted execution covers the final executable source independently below. Production builds remain CGO-free.

Formatting, `git diff --check`, `go vet ./...`, `go mod verify` and vulnerability scanning passed. The vulnerability scanner reported no vulnerabilities. Eight-second, two-worker fuzz runs passed: safe query compilation 18,246 executions; OpenITI 406,028; keyed translation 23,609; operational ledger 5,017. Fuzz duration and counts are observations, not universal security guarantees.

The retained full suite covers source capabilities, malformed input, parser contract preservation, exact report binding, immutable technical evidence, genuine-review preservation, edition ownership, original quotations, historical restrictions, provider expiry, cancellation, offline operation, withdrawal, backup, restoration, release rollback, index rebuilding, locks and local administration authentication/CSRF/Host/Origin boundaries. Invented approval fixtures remain synthetic and are not religious dossiers.

`./scripts/qualify-native.sh --smoke-only` passed on Linux. It exercised the selected native SQLite/filesystem/operational checks, invented fixture initialization, backup, withdrawal/recovery, stale checkpoint rejection, restore, index checks, loopback HTTP and graceful SIGTERM. The script's full-test/race skips in smoke-only mode are separate from the full executions above. No native FreeBSD kernel, privileged operation, remote host or provider contact was used.

## Browser evidence

Native Firefox 161 with geckodriver 0.37.1 passed eleven public routes at 1280 px and 390 px. Actual screenshots were inspected for Arabic Quran controls, original Arabic book reading, devotional navigation and authenticated administration. The mobile devotional-link overflow found during this run was fixed and rerun. All tested pages then fit their viewports. Keyboard skip-link focus, a native PDF print operation and actual 200% browser zoom passed.

Authenticated graphical source inventory, batch-plan controls, published filtering and exact-report private Arabic inspection passed. No real attestation or publication was submitted through the browser. Session secrets remain private. Public routes are read-only. Actual loopback HTTP checks returned 404 for former provider/source routes and exact old Hilali-Khan/Wasitiyyah document and citation URLs. The former comparative override returned no excluded provider link. Qarai English reading returned 200 and English print returned 403 because its export permission is denied. Regression tests cover the same boundaries.

## Builds, performance and hosted execution

[Release readiness](S2-RELEASE-READINESS.md) records exact four-target sizes, hashes and repeat-build evidence. [Performance](S2-PERFORMANCE.md) records the actual 92,744-document workload, query-plan findings and remaining broad-query regression. The old small-library p95 result is not reused as a claim about this corpus.

Hosted run [47533800143](https://github.com/lex0de/shiapedia/actions/runs/47533800143) passed all jobs for the admission implementation. Final hosted run [47560861876](https://github.com/lex0de/shiapedia/actions/runs/47560861876) passed every job on commit `c2becac01c1a0c6dca4495bf336db88e048897c0`: formatting, modules, vet, complete CGO-free tests, complete race tests, native Linux build/operational smoke, vulnerability scan and all four cross-builds. Hosted store tests took 29.929 seconds and the race store suite 954.063 seconds. The scanner reported no vulnerabilities. The subsequent qualification-receipt commit changes documentation only. Superseded runs were cancelled after replacement runs were started, not counted as passes.

Private logs, retained new artifacts, metadata comparisons and screenshots are under `[private S2 qualification location omitted]`. Earlier experimental copies are private evidence; they are not production admissions. Two initially investigated candidates were withheld after deeper prefatory/header inspection and never imported into production. No source body or private checkpoint was committed.

## Open gates

Native FreeBSD, physical purge, filesystem power-loss qualification, broad Arabic/topic search scaling, English book and Persian acquisitions, conventional Sahifah clearance, complete numbered Four Books mappings, tafsir, local jurisprudential manuals and genuine interpretive dossier review remain open. Logical exclusion retains historical bytes. No public deployment or religious verdict generation is claimed.
