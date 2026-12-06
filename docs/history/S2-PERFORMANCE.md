Historical S2 receipt. For current operation use [S3 validation](../VALIDATION.md) and [current coverage](../COVERAGE.md).

# S2 performance measurements

Measured on Linux/amd64 7.0.0-44-generic, Ryzen 7 6800HS, 16 logical CPUs, local ext4, Go 1.27.4. SQLite retains WAL, safe synchronization, per-connection foreign keys and four query-only readers. The M6b generation/registry/provider-bound availability optimization remains intact. No source quotations are cached and no rights checks are weakened.

## Actual workload

Both runs use a supported private production restore with 92,744 readable documents: 80,272 Arabic book reading units and 6,236 Arabic plus 6,236 Qarai English ayat. Excluded historical publications do not participate. Tahdhib is partial. English Quran is genuinely available, unlike the earlier small-corpus measurements. There are no local English books, Persian bodies, numbered hadith reports, tafsir or jurisprudential manuals.

The same fourteen-route loopback workload covers home, coverage, direct Quran references, ayah reading, specific and broad Arabic terms, English phrase and exact searches, expanded terminology, book-filtered search, official Sistani external metadata, topics, research catalogue and verified search pagination. Each concurrency level has three repetitions of 224 measured requests after first-request observations and 28 unmeasured warm-ups: 1,344 measurements per complete run. Requests and server queries are bounded; client cancellation/deadline behavior is verified. The harness refuses either canonical production path.

No privileged page-cache eviction or isolated-hardware claim is made. Brief local diagnostics and ordinary host activity remain possible sources of variance. Cross-build work completed during initial startup/warm-up, before final measured groups. Hosted CI runs elsewhere. These are repeated observed comparisons, not universal statistical guarantees.

## Before and after release lookup index

Migration 011 adds `document_versions(release_id,edition_id)`. EXPLAIN QUERY PLAN showed repeated automatic covering-index construction during permission-aware book and catalogue lookups. The persistent index replaces that work; originals, ranking, source permissions, source eligibility and provider freshness are unchanged. Migrations 001-010 were not edited.

| Stage   | Readers | Repeat | Median ms | p95 ms  | p99 ms  | Max ms  | Requests/s | Errors |
| ------- | ------: | -----: | --------: | ------: | ------: | ------: | ---------: | -----: |
| Before  | 1       | 1      | 592.74    | 1829.04 | 1889.58 | 1965.77 | 1.54       | 0      |
| Before  | 1       | 2      | 584.37    | 1820.72 | 1961.11 | 2070.61 | 1.56       | 0      |
| Before  | 1       | 3      | 574.66    | 1838.71 | 2187.22 | 2277.65 | 1.55       | 0      |
| Before  | 4       | 1      | 974.05    | 3071.93 | 3356.18 | 3753.25 | 3.01       | 0      |
| Before  | 4       | 2      | 1076.45   | 3205.65 | 3625.45 | 4251.15 | 2.85       | 0      |
| Before  | 4       | 3      | 940.00    | 2785.44 | 2913.56 | 3148.03 | 3.23       | 0      |
| Indexed | 1       | 1      | 26.17     | 1869.86 | 1924.74 | 2020.86 | 2.50       | 0      |
| Indexed | 1       | 2      | 25.22     | 1856.39 | 1926.33 | 1960.57 | 2.49       | 0      |
| Indexed | 1       | 3      | 26.27     | 1880.61 | 1982.74 | 1994.65 | 2.44       | 0      |
| Indexed | 4       | 1      | 44.32     | 2365.69 | 2493.93 | 3074.95 | 4.08       | 0      |
| Indexed | 4       | 2      | 42.85     | 2401.54 | 2655.62 | 3055.30 | 3.99       | 0      |
| Indexed | 4       | 3      | 39.99     | 2387.55 | 2532.26 | 2830.90 | 4.06       | 0      |

The indexed four-reader p95 is 2,365.69-2,401.54 ms. The 300 ms objective remains open for this expanded workload. Median latency and throughput improve, but broad Arabic queries remain slow. The original small-library success is historical evidence, not a result for this inventory.

The final first-request observations include Quran direct reference 1.43 ms, specific Arabic 17.78 ms, English phrase 27.80 ms, exact English 25.93 ms, external metadata 10.08 ms and research catalogue 0.75 ms. A common Arabic word takes 1,172.86 ms and a topic takes 1,895.23 ms. These individual first requests are not p95 figures. The broad Arabic query has 34,385 FTS candidates. EXPLAIN identifies materialized candidates, per-passage eligibility checks and grouping/diversification sorts; topic retrieval also scans candidate metadata. Narrow permission-preserving candidate execution and topic-query planning are the next optimization priorities.

Full startup verification took 9,089.01 ms before opening the listener. The harness now waits up to five minutes for that verification, separately from request deadlines. This does not skip verification. First home/coverage queries populate permission-sensitive summaries and are recorded separately. Final process CPU was 9m48.716s user plus 51.482s system, peak RSS 108,416 KiB. Before indexing CPU was 15m56.535s plus 2m19.828s, peak RSS 126,752 KiB.

## Storage and publication

Final production database: 545,873,920 bytes. Fourteen original artifacts: 34,589,045 bytes. FTS/shadow-table storage including the empty dossier index: 26,365,952 bytes. The reference-admission batch took 169.538 seconds, including repeated exact revalidation, individual atomic publications and final verification. These are actual acquired-corpus observations, not synthetic estimates.

| Newly staged source                   | Import/validation seconds |
| ------------------------------------- | ------------------------: |
| openiti-imami-al-faqih                | 0.986                     |
| openiti-imami-al-istibsar             | 0.897                     |
| openiti-imami-tahdhib-cleaned-partial | 1.860                     |
| openiti-imami-mufid-irshad            | 0.377                     |
| openiti-imami-mafatih-jinan           | 0.379                     |
| tanzil-qarai-en                       | 0.385                     |

No publication time for a real dossier or unsupported bilingual book pair is claimed. Synthetic parser, publication, withdrawal and race regressions remain engineering tests and are separate from these actual-corpus measurements.

## Reproduce

The retained private recovery drill has the same active inventory and policy as production:

```sh
cd "$HOME/Projects/shiapedia"
go run ./scripts/bench-http.go \
	--binary "$HOME/Projects/shiapedia/bin/shiapedia" \
	--data-dir "[private S2 qualification location omitted]" \
	--samples 224 --repeats 3 --readers 1,4 --port 18667
```

Stop other local qualification jobs for comparison. Retain the printed version, inventory, provider-readability state, warm-up, per-route errors, timing and process resource output. The harness stops its own server with SIGTERM and verifies completion. [Current validation](S2-VALIDATION.md).

Five native Source Manager inventory invocations against the actual production library, including process startup and permission-aware status, took 969.04, 974.06, 967.42, 971.73 and 984.10 ms. These are individual terminal response observations, not a broad administrator p95 claim. Authenticated graphical filters and private inspection were exercised separately in Firefox.

## Direct runtime query check

A separate 20-sample read-only measurement used the application's pinned modernc SQLite driver on the final production restore. Specific normalized Arabic p95 was 8.919 ms, exact English 14.924 ms, expanded spelling 19.090 ms and common Arabic 1,302.379 ms. Cached coverage p95 was 0.063 ms. Actual runtime EXPLAIN output confirms FTS virtual-table scans, materialized candidates/eligible rows and temporary ordering trees. These SQL-only figures exclude HTTP/template/reference-resolution overhead and do not replace the repeated mixed-reader benchmark. The fixture-named `mixed synthetic` control in that test was a no-result `blue` query on the actual corpus, not a newly acquired synthetic corpus.
