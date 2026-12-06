# Shiapedia S3 qualification

Executed on 2026-12-05/06 with `0.10.0-dev.s3`, Go 1.27.4 and unchanged dependency pins. Native host: Linux/amd64, kernel 7.0.0-44-generic, AMD Ryzen 7 6800HS, 16 logical CPUs, local ext4. Source reproduction and software qualification do not constitute religious authentication. [Preserved S2 evidence](history/S2-VALIDATION.md).

## Engineering checks

The complete CGO-free native suite passed after the final source-identity corrections: store 37.313 seconds, web 12.614 seconds. The complete supported race suite passed: store 936.243 seconds, web 314.732 seconds. Final targeted race tests separately cover PDF access, source identity pins, explicit volume bounds and tafsir reference parsing. Production builds remain CGO-free; race testing uses the available native compiler.

Formatting, `git diff --check`, vet and module verification passed. Govulncheck v1.10.0 source/test and binary scans reported no vulnerabilities. The initial source scan failed loading Go 1.27 standard-library features because the system launcher supplied an older nonmodule language context. Selecting the actual Go 1.27.4 `bin` directory on PATH resolved it without dependency changes. This failure is not counted as a passing scan.

Eight-second two-worker fuzz sessions passed for public-page framing, OpenITI, query compilation and original-text highlighting. Counts are retained in private logs. These bounded fuzz runs are not exhaustive security proof.

The native Linux smoke script passed SQLite/FTS5, filesystem/locking and invented synthetic operational checks, backup, withdrawal/recovery, stale checkpoint rejection, restoration, index checks, loopback HTTP and graceful SIGTERM. Smoke-only skips do not substitute for the complete test/race executions above. Native FreeBSD execution was unavailable; all native FreeBSD gates remain open. Physical purge and filesystem power-loss durability are not claimed.

## Source and permission checks

Sixteen individually evidenced additions were acquired and staged in private supported restores before production work. Exact original artifacts, ordered parsed records, headers, inventories and full source specifications are pinned. A separate Arabic whole-volume attempt correctly fails on absent original fields rather than borrowing another edition's wording. Unknown English devotional attribution remains blocked. All previous source specifications remain unchanged.

Original-PDF tests reject private/unpublished files, altered artifacts, cross-edition ownership, source/component export denial and hard links. Range delivery, file-page bounds, sandbox/no-store headers and metadata-only search/dossier behavior pass. Public data-frame and ZIP tests cover malformed framing, duplicate references/members, unsafe paths, symbolic links, decompression bounds, missing fields, catalogue count disagreements and preservation of original attributed notes. No source JavaScript or upstream executable is run.

Existing exclusion, withdrawal, historical citation, provider freshness, component rights, cancellation, cursor invalidation, exact-text, Arabic/Persian distinction, dossier privacy and authenticated administration regressions remain enabled. Ranked caches hold identities/numeric relevance only; quotations are retrieved through current rights views. Complete candidate evaluation precedes deterministic ordering. The finite 2,020-document navigation window is explicitly disclosed when reached.

## Browser checks

Actual Firefox 161 and geckodriver 0.37.1 passed 18 public routes at 1,280 and 390 CSS pixels, with viewport overflow checks. Screenshots were inspected for Arabic reading, devotional and tafsir navigation and the actual 1,026-page original PDF viewer. Optional dark mode, reference-only local storage, clearing saved references, keyboard skip-link focus, 200% browser zoom and permission-checked printing passed. JavaScript is optional for core readers and forms. No real review attestation was created by browser tests.

## Production, recovery, builds and hosted execution

Final production inventories, preservation comparisons, backup/recovery results, build hashes and hosted execution are recorded with the completed S3 receipts. [Coverage](COVERAGE.md), [performance](PERFORMANCE.md), [release qualification](RELEASE-READINESS.md). Historical archives and the existing independent withdrawal identity remain preserved; no legal withdrawal is invented for editorial exclusion.

## Completed production and recovery receipts

Production has 28 readable editions and 134,918 retrieval records, including 341 original-publication metadata entries. The structured religious inventory is 134,577. The index has 134,990 eligible/projected passages, zero missing/ineligible records and zero dossier projections. Four actual human reviews remain unchanged; technical reference publications increase from ten to 26. There are 31 import runs: 30 historical/current publications and one genuinely failed Arabic-volume validation. No real dossier is published.

Every original pre-S3 row remains unchanged: all 99,030 original citations/document versions, 99,749 original passages, fourteen old import runs/source revisions, four human reviews/admissions and ten technical validations/publications are present with identical full-row digests. All eleven original migration rows and migration bytes remain unchanged. The old Salafipedia database, independent authority JSON and fourteen prior artifact fingerprints still match their pre-S3 hashes. No legal withdrawal, replacement authority, physical purge or arbitrary database copying occurred.

The final production census is 141,204 immutable citations/document versions, 141,995 passages, thirty source revisions and thirty retained artifact files. Registry revision 13 keeps every old source specification exact and adds seventeen individually investigated entries: sixteen admitted references and the genuinely incomplete Arabic volume.

`post-s3-final-20261206` was created and independently verified through the application. The first supported recovery verified before success in 79.271 seconds; a second new-directory drill with the final delivery code took 67.394 seconds. The final drill compared exact schema, artifacts, editions/releases, originals, citations, reports/runs, human reviews, technical reference evidence, source checks, editorial policy/classification and all dossier tables. Every compared row and all thirty artifact SHA-256 values match. Both restores used a genuinely preexisting independently retained checkpoint, not a value substituted from the authority being trusted. Its identity/history remains unchanged.

Actual production loopback readers and historical exclusions are checked separately; source-attested metadata confirms 43 commentary reading units covering 2:255 and the exact Nahj letter-53 contents entry. The English Al-Kafi four-part query resolves to its English edition; the Arabic chapter's local/composite schemes remain separate. Browser source management also passes authenticated mobile views for missing Persian and structured-text candidates. No real human attestation is generated by these checks.

The complete local race suite after the scholarly-query patch passed, including store 912.710 seconds and web 314.164 seconds. Final source-administration additions passed complete native tests and their own app race suite. Source/test vulnerability scanning remains clean with the actual Go toolchain selected. Full hosted results for final executable source are linked in [Release readiness](RELEASE-READINESS.md).

The final source-filter code was separately rebuilt and tested across all four targets with another identical Linux/amd64 repeat. Authenticated Firefox mobile inspection passed the actual missing-Persian and structured-text views, including exact-report private preview; no acquisition, human attestation or publication was submitted through that browser test. The current native smoke script also passes with the final code.

Final hosted run [47650329909](https://github.com/lex0de/shiapedia/actions/runs/47650329909) passed every job on executable source `7b2e0d2c33f771f58a901aa78d6ffe2ae698d6f4`, including complete native and race suites, final Linux operational smoke, source vulnerability scanning and all four cross-builds. The scan reported no vulnerabilities. Earlier successful S3 runs remain separate receipts; none is substituted for the final run. Final local smoke, production readers, mobile graphical filters, new-directory recovery and preservation checks also passed. The application is stopped after qualification.

On the final hosted runner, complete store/web tests took 45.095/17.492 seconds and complete race store/web tests 1,216.128/439.260 seconds. These are hosted observations, separate from the native Linux hardware measurements.
