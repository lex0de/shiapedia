Historical S2 receipt. For current operation use [S3 validation](../VALIDATION.md) and [current coverage](../COVERAGE.md).

# S2 release readiness

Shiapedia `0.9.0-dev.s2` is installed locally as a Twelver-only reference library with explicit source limits. It is not a complete authenticated corpus or a public deployment qualification. Production uses schema 011 and registry 12. [Actual coverage](S2-COVERAGE.md), [preservation and validation](S2-VALIDATION.md).

## Build evidence

Executable source commit: `34eec3efe2348e87457d63626e79529f04cf9815`. Go 1.27.4, unchanged module pins, `CGO_ENABLED=0`, flags `-trimpath -buildvcs=false -ldflags='-s -w -buildid='`. All four targets compiled. Linux/amd64 was built twice with the same source/toolchain/flags and produced identical bytes. Repeatability is demonstrated for that target; a single compilation is not claimed as a native FreeBSD runtime test. Build provenance is recorded separately because these flags omit the embedded VCS stamp.

| Target        | Bytes    | SHA-256                                                            |
| ------------- | -------: | ------------------------------------------------------------------ |
| linux/amd64   | 17395836 | `7a8be2b7aaa64481bb095ecc3a0c1fdd695222836870f811517c33e1546de74e` |
| linux/arm64   | 16253052 | `d925c53f85f23773ffbd4afbeb2efe8cf9c29efea352971a9fb407515a386aeb` |
| freebsd/amd64 | 17125510 | `a0854fad786d673cbd39f18bb8c5ff458db4195dfefe656313d902325853b046` |
| freebsd/arm64 | 15925382 | `43bb8ca201eb02a2625a2851717cef935028cac8a004dc91b8da12d4762b15b8` |

The regular operator `bin/shiapedia` build includes normal debug/build metadata and has a different size/hash. The stripped qualification binaries are retained privately under `[private S2 qualification location omitted]/`. Documentation-only commits do not change their executable source.

## Hosted CI

The pinned workflow retains formatting, module verification, vet, complete CGO-free tests, supported race tests, native Linux operational smoke, vulnerability scanning and four cross-builds. Admission implementation run [47533800143](https://github.com/lex0de/shiapedia/actions/runs/47533800143) passed. Final run [47560861876](https://github.com/lex0de/shiapedia/actions/runs/47560861876) passed all jobs on `c2becac01c1a0c6dca4495bf336db88e048897c0`, including the completed Linux race suite, operational smoke and vulnerability scan. The later receipt update is documentation only. Superseded cancelled runs are not passes. Workflow configuration alone is not qualification.

## Remaining gates

The expanded-corpus 300 ms four-reader p95 objective remains open: median is roughly 40-44 ms, but broad Arabic/topic queries produce p95 roughly 2.4 seconds. The prior smaller-corpus success is not a current large-library claim. [Exact measurements](S2-PERFORMANCE.md).

Native FreeBSD, physical purge and filesystem power-loss qualification remain open. Existing withdrawal, backup and restore safeguards remain active. Do not admit content requiring an unqualified physical-erasure guarantee. Preserve the original independent authority and its independently retained checkpoint; do not re-adopt or fork it to evade restrictions.

Conventional Sahifah prefatory rights, English book translations, Persian bodies, full hadith numbering/grades, tafsir, local jurisprudential manuals and source-attested devotional mappings remain content tasks. No new real research dossier or invented scholarly review is published. The S2 reference category accurately records technical evidence and owner editorial authorization without claiming independent scholarly authentication.

No public release, service installation, scheduled task, provider contact, remote-host access or public deployment was performed.
