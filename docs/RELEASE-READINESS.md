# S3 release readiness

Shiapedia `0.10.0-dev.s3` is installed locally with schema 012 and registry 13. It is a source-faithful reference library with explicit coverage and rights limitations, not a complete authenticated corpus or public deployment qualification. [Coverage](COVERAGE.md), [preservation and validation](VALIDATION.md), [historical S2 readiness](history/S2-RELEASE-READINESS.md).

## Build evidence

Executable source commit: `7b2e0d2c33f771f58a901aa78d6ffe2ae698d6f4`. Go 1.27.4, unchanged module pins, `CGO_ENABLED=0`, flags `-mod=readonly -trimpath -buildvcs=false -ldflags='-s -w -buildid='`. All four targets compiled. Linux/amd64 was built twice with identical bytes. This demonstrates repeatability for that target and exact source/toolchain; it is not native FreeBSD execution. Build provenance is recorded separately because these flags omit the embedded VCS stamp.

| Target        | Bytes    | SHA-256                                                            |
| ------------- | -------: | ------------------------------------------------------------------ |
| linux/amd64   | 17993852 | `be0285db8fae398ac778131422908de028a5224cce944701d23a467b9db2eb5b` |
| linux/arm64   | 16777340 | `db2c48194d1d82b3fd22e0f7e28cd4ab042219b85bcc21288abbed152c14b464` |
| freebsd/amd64 | 17723526 | `489e840278808ee540d9394a9d933d64d2505780c77ab18f8b3087a070509b1c` |
| freebsd/arm64 | 16580742 | `7bfaf32802c6857683cd182700e56968c05c950fab626611fb9d087ed96756af` |

The installed `bin/shiapedia` is the unstripped CGO-free build with `-mod=readonly -trimpath -buildvcs=false`: 25823159 bytes, SHA-256 `16a2e09163abb66cc8fcd458c6346d94f0f66da6894dcdc17041c9ebc8692c4a`. The ordinary README build may retain a VCS stamp and therefore need not have this exact hash. No public release has been uploaded.

## Engineering and content status

The frozen S2 and clean expanded S3 workloads both meet the observed warm four-reader 300 ms p95 target. Cold broad queries and initial coverage can still take roughly 0.8-2.5 seconds; this is not a universal latency guarantee. [Measured protocol and route limits](PERFORMANCE.md).

Native Linux qualification, source admission, exact production preservation, verified backup/new-directory recovery and browser checks are recorded in [Validation](VALIDATION.md). Hosted runs [47600477810](https://github.com/lex0de/shiapedia/actions/runs/47600477810) and [47603410299](https://github.com/lex0de/shiapedia/actions/runs/47603410299) passed every job. The final source-filter delivery run [47650329909](https://github.com/lex0de/shiapedia/actions/runs/47650329909) passed every job on `7b2e0d2c33f771f58a901aa78d6ffe2ae698d6f4`: formatting, module verification, vet, complete native tests, complete race tests, Linux operational smoke, vulnerability scan and all four CGO-free cross-builds. The subsequent receipt commit changes documentation only.

Native FreeBSD execution, physical purge, filesystem power-loss durability and public deployment remain open. Existing legal withdrawals, editorial exclusions, backup trust and independent authority remain enforced. Do not admit sources requiring an unavailable physical-erasure guarantee. No service, scheduled job, public reverse proxy, remote-host access or provider contact was configured.

Complete English/Persian coverage, conventional Sahifah, remaining English Four Books volumes, complete numbered Arabic collections, complete Tahdhib, further tafsir and current local Sistani manuals remain content objectives. Interpretive dossiers still require genuine qualified review. Zero real dossiers are published. Reference admission never invents religious authentication or a human reviewer.
