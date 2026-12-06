# S3 performance qualification

Measurements use native Linux/amd64, AMD Ryzen 7 6800HS, 16 logical CPUs, kernel 7.0.0-44-generic, local ext4 and Go 1.27.4. Reader connections remain four, maintenance one; WAL, synchronous FULL, foreign keys, trusted-schema restrictions and the 1,000 ms busy timeout are unchanged. No durability or rights checks were weakened. [Historical S2 results](history/S2-PERFORMANCE.md).

## Controlled unchanged-corpus comparison

The S2 control has 92,744 readable records, including readable Qarai English, identical source specifications and rights, and the exact registry-12 manifest bytes from `dedc93a`. Both libraries were obtained through supported new-directory restoration. The optimized copy was migrated to 012 with that same manifest; no content was added. Reformatting a manifest changes its registry digest, so the exact historical bytes were used rather than a reserialized JSON approximation.

The unchanged fourteen-route workload includes home, coverage, Quran reference and reader, specific/common Arabic, English phrase, literal exact, explicit expansion, work filtering, official external metadata, topic, research catalogue and search continuation. Each worker level has 28 warm-ups followed by three repetitions of 224 requests. Fourteen routes therefore have sixteen observations each per repetition. The client has bounded deadlines and deliberate cancellation/deadline probes. Quantiles use observed samples, not a theoretical statistical guarantee. Local test/build/import jobs were stopped during the controlled runs. No privileged OS cache dropping was performed: first requests are cold within the server process, not guaranteed cold disk reads.

| Observed workload          | S2 baseline          | S3 optimization, unchanged corpus |
| -------------------------- | -------------------- | --------------------------------- |
| Single-reader mixed median | 22.87-23.59 ms       | 10.77-11.05 ms                    |
| Single-reader mixed p95    | 1,677.00-1,687.06 ms | 20.95-21.12 ms                    |
| Four-reader mixed median   | 36.20-37.80 ms       | 15.94-16.21 ms                    |
| Four-reader mixed p95      | 2,129.07-2,166.39 ms | 27.88-29.21 ms                    |
| Four-reader mixed p99      | 2,222.28-2,253.66 ms | 34.88-35.94 ms                    |
| Four-reader mixed maximum  | 2,642.88-2,682.99 ms | 36.41-48.80 ms                    |
| Four-reader throughput     | 4.46-4.55 requests/s | 220.77-223.62 requests/s          |
| Measurement errors         | 0                    | 0                                 |
| Server peak RSS            | 109,804 KiB          | 75,352 KiB                        |
| Server user/system CPU     | 532.966 / 44.369 s   | 27.435 / 2.973 s                  |

The observed warm four-reader target below 300 ms is achieved on this documented workload. This does not establish the same bound for arbitrary uncached queries or larger corpora. First optimized common Arabic was 792.43 ms, book-scoped common Arabic 780.38 ms, continuation 855.69 ms and topic 206.57 ms. The baseline first topic was 1,722.68 ms. Broad first requests still require substantial complete candidate evaluation.

## Why it improved

Runtime EXPLAIN from the pinned modernc driver showed repeated release eligibility materialization alongside full FTS candidates, per-version checks, grouping/diversification and temporary ordering trees. Migration 012 computes release-wide rights/admission/provider conditions once in a materializable eligible release set; version ownership and component permissions remain independent. Topic candidates now come from actual indexed classifications rather than a full version scan with correlated topic probes.

A 32-key read-service LRU retains only ranked passage/version/document identities and numeric relevance. It does not cache quotations. The same complete eligible candidate set is evaluated before deterministic tier, field, BM25, work diversification and stable identity ordering. Only the selected page is hydrated through current permission views. Concurrent identical requests share in-flight evaluation; no cache mutex is held over SQL. Generation, query/filter/dictionary identity and provider clock transitions invalidate keys. Lifetime shared locks exclude catalogue writes. Tests cover cancellation, current rights suppression, generation changes and complete deterministic multi-page traversal.

The existing offset bound allows navigation through 2,020 distinct documents. The UI now explicitly reports that limit and asks for narrowing when further matches exist. This is a navigation window after complete evaluation, not an undisclosed FTS candidate cutoff or a claim that all matching evidence fits in that window.

## Expanded corpus and remaining costs

The first expanded private library has 134,918 retrieval records, including 341 original-PDF metadata records; its two earlier failed private source-specification attempts remain retained. With the same unchanged fourteen-route workload, warm four-reader median was 19.12-20.17 ms, p95 31.35-32.35 ms, p99 37.35-39.62 ms and throughput 195.51-198.61 requests/s, with zero errors. Peak RSS was 79,020 KiB. First common Arabic was 1,083.66 ms, continuation 1,230.35 ms, topic 304.24 ms and coverage 1,205.11 ms. These are distinct from the frozen S2 comparison. Final clean production-restoration measurements are recorded with the production receipts.

An actual pinned-driver diagnostic on the expanded library recorded warm SQL common-Arabic p95 6.57 ms, exact English 6.30 ms, expanded spelling 7.07 ms and cached coverage 0.064 ms. A private test overlay changed only which query received EXPLAIN logging. The common-Arabic plan still materializes hits, eligible rows and the final page, with temporary ordering trees. A five-second CPU/allocation profile was diagnostic and overlapped operational work, so it is not substituted for the quiet HTTP comparison: SQLite VM execution accounted for about 90% cumulative CPU, and measured Go allocation space was about 20 MiB across the diagnostic run. Original source bodies were not copied into profiles as an application cache.

Uncached common-word candidate evaluation and initial coverage remain the main latency limits. Distinct broad queries that miss the LRU can still exceed 300 ms. Readers can narrow by work, edition or exact reference; the operator quick start uses an explicit five-second bounded query timeout. A mandatory search service, candidate truncation, rights bypass or architectural rewrite was not introduced.

## Reproduce

First complete the supported new-directory drill in [Restore](RESTORE.md). Do not benchmark the active production installation or copy its bound SQLite database.

```sh
cd "$HOME/Projects/shiapedia"
go run ./scripts/bench-http.go \
	--binary "$HOME/Projects/shiapedia/bin/shiapedia" \
	--data-dir "$HOME/.local/share/shiapedia-s3-owner-recovery-drill" \
	--samples 224 --repeats 3 --readers 1,4 --port 18667
```

The harness retains per-route median/p95/p99/max, errors, throughput, first requests, warm-up, cancellation, CPU, RSS and database size, and gracefully stops its own server. `--manifest` supports exact historical manifest controls. `--synthetic` selects the documented development-fixture queries separately; synthetic results never stand in for actual admitted Arabic/English content.

## Clean production-restoration receipt

The final supported production restore has the same 134,918 active records without the earlier private failed-specification duplicates. With the unchanged fourteen-route workload, three repetitions of 224 requests per worker level produced:

| Metric     | One reader             | Four readers             |
| ---------- | ---------------------- | ------------------------ |
| Median     | 13.42-13.77 ms         | 19.02-19.65 ms           |
| p95        | 21.76-22.01 ms         | 33.16-33.87 ms           |
| p99        | 22.83-23.30 ms         | 37.90-39.00 ms           |
| Maximum    | 23.41-24.07 ms         | 38.96-40.24 ms           |
| Throughput | 86.49-87.27 requests/s | 195.55-200.19 requests/s |
| Errors     | 0                      | 0                        |

Server peak RSS was 77,968 KiB; user/system CPU was 41.321/9.465 seconds. First requests on this clean restore were slower than the previously warmed private copy: common Arabic 1,932.99 ms, continuation 2,010.04 ms, coverage 2,541.20 ms and topic 1,428.74 ms. These first-request observations remain disclosed separately from warm quantiles. The quick start's explicit five-second timeout accommodates this measured cold work; the default two-second deadline is not a promise that every cold query will complete.

## Additional scholarly and devotional routes

A separate four-worker test issued 64 requests per route against actual admitted content, with source numbers and original PDF delivery verified. It is separate from the unchanged mixed workload. Locator-driven joins now look up exact document versions by primary key instead of enumerating unrelated permitted documents. Work shelves first select the requested active releases. An ayah-filtered commentary page does not recount the whole-work shelf. Component/source denial tests cover the same optimized paths.

| Route class                   | Earlier p95 | Optimized p95 |
| ----------------------------- | ----------: | ------------: |
| English report context        | 168.45 ms   | 175.70 ms     |
| Arabic report context         | 166.40 ms   | 175.80 ms     |
| Individual devotional context | 71.26 ms    | 69.18 ms      |
| Original PDF range request    | 14.58 ms    | 14.72 ms      |
| Numbered Al-Kafi              | 6.58 ms     | 6.11 ms       |
| Numbered Nahj                 | 874.33 ms   | 16.50 ms      |
| Numbered Al-Tibyan            | 640.75 ms   | 21.69 ms      |
| Ayah-filtered tafsir          | 1,288.01 ms | 17.85 ms      |
| Supplication catalogue        | 798.07 ms   | 19.74 ms      |
| Ziyarat catalogue             | 794.98 ms   | 13.33 ms      |
| Historical fiqh shelf         | 856.13 ms   | 68.19 ms      |

No improvement is claimed for the report readers' small observed variation. The actual modernc EXPLAIN for the optimized locator query records an outer locator scan followed by a primary-key document-version lookup, with current release/rights eligibility still present. Unfiltered whole-work shelves still calculate component-aware inventories and may cost more than a narrowed locator page.

Five complete Source Manager inventory processes took 789.21, 798.11, 802.00, 803.50 and 832.69 ms. The small isolated synthetic workbook control measured four-reader mixed p95 21.34-21.88 ms, throughput 314.58-322.95 requests/s and peak RSS 46,748 KiB. It is not a large religious-corpus claim. Initial synthetic attempts were rejected for a stale registry and for correctly withdrawn pagination material; neither was counted as a passing benchmark. A fresh synthetic fixture with its own authority supplied the final control.

Production database size is 856,616,960 bytes, retained artifacts 70,564,374 bytes in 30 original files, corpus FTS 39,374,848 bytes and empty dossier FTS 20,480 bytes. The verified post-S3 backup occupies 927,225,286 bytes. Actual production import/validation durations were recorded per source; Al-Tibyan was the largest. The full independent-reference publication batch, including repeated revalidation/index work and final verification, took 278.783 seconds. Backup creation/verification took 35.081/15.457 seconds, and the first new-directory recovery took 79.271 seconds. These operational observations were not taken as a controlled performance comparison.
