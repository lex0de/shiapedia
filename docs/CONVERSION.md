> Historical one-time S1 conversion procedure. Do not repeat it against the existing installation. Use [the S2 operator guide](QUICK-START.md).

# Conversion and preservation

The original repository `lex0de/salafipedia` was renamed to `lex0de/shiapedia` using GitHub's documented rename command. The repository ID and history were checked before and after; `main` remains the default branch. The pre-conversion recovery branch is `recovery/salafipedia-before-shiapedia-20261204` at `55cb211`. Existing branches and history were not rewritten.

Application identity is `Shiapedia`, executable `bin/shiapedia`, module `github.com/lex0de/shiapedia`, configuration `SHIAPEDIA_`. Legacy environment variables are intentionally ignored. Historical artifact names, source IDs, report hashes, wire contracts and backup formats are retained where they identify original evidence. The original documentation is archived unchanged under `docs/legacy-salafipedia`.

Before conversion, the actual old production state had schema 008, 12,522 document versions and citations, 13,241 passages, three published editions, three exact import reviews and 22 external catalogue records. It contained 6,236 Tanzil ayat, 6,236 Hilali-Khan records and 50 Wasitiyyah units. The ledger had no withdrawals. These were inspected rather than assumed.

The existing verified backup `salafipedia-backups/20261203T150408Z` was restored into the new Shiapedia destination with a previously retained independent M6b checkpoint that matched the installed operational binding. No ledger head was derived solely from the ledger being trusted. The original installation and ledger were not rewritten or adopted again. The new installation retains the same ledger authority and withdrawal history.

After restoration, complete row comparisons of original passages, document versions, citations, import reviews and release admissions matched. Current registry synchronization preserved all 63 legacy source specifications. The new source registry adds Imami candidates and acquisition evidence without retrospectively changing old review records. Pending new imports do not create public quotations. See [validation](VALIDATION.md) for final before/after fingerprints and actual qualification results.

The checkout was moved to `$HOME/Projects/shiapedia` after existing operations stopped. Git worktree metadata was repaired through the supported Git command; the retained detached M6b baseline still resolves to `5756983`. No original review library or operational ledger was moved.
