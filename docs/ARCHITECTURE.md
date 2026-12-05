# Shiapedia architecture

A Go modular monolith serves HTML through `net/http` and `html/template`, with local CSS and minimal optional JavaScript. The command entry point is `cmd/shiapedia`; the module is `github.com/lex0de/shiapedia`. Pinned modernc SQLite supplies FTS5 without CGO. Runtime network services, AI responses and frontend build systems are unnecessary.

The shared catalogue owns agents, works, independent editions, releases, immutable document versions, passages, citations and review evidence. Typed Quran, hadith, dua, book, writing and dossier services reuse it. Persian is a separate language and uses RTL presentation; normalization does not conflate Arabic and Persian letters.

Migration 009 adds editorial source-tradition membership, source-backed person roles and immutable scholarly locators. Tafsir ranges and devotional, Nahj and ruling locators attach to exact book versions and retain attribution evidence. Their text is read through the existing rights-aware source reader. JSONL semantic locators are part of the exact imported record and review digest. Migrations 001-009 remain byte-identical to the pre-S2 installation. Migration 010 separates immutable owner-policy decisions and source-fidelity evidence from human reviews, with a shared editorial eligibility gate. Migration 011 adds the measured release/edition lookup index.

Shared eligibility SQL excludes historical sources before ranking, pagination, context and quotation actions. Editorial policy is distinct from legal withdrawals. Curated alias expansion is explicit and versioned. Availability summaries retain generation, registry and provider-time boundary keys. No quotation cache is introduced.

The separate authenticated loopback administration process uses the same store and import/review/publication APIs as the terminal. A bounded operation slot and existing exclusive maintenance locks prevent competing writes. The ordinary website accepts only GET/HEAD.

Operational binding, verified backups, new-directory restoration, the independent withdrawal ledger and fail-closed recovery remain authoritative. Compatible schema-008 backups are verified against their actual migration prefix before destination migration; live serving still requires the current schema.
