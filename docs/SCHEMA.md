# Database schema

Migrations 001 through 009 retain their original bytes and checksums. They supply the shared catalogue, independent editions/releases, immutable passages/citations, artifacts/reports/reviews, Quran/hadith/dua/book/writing models, dossiers, operational binding and Imami source metadata.

Migration 010 adds:

- Immutable `editorial_policies` for the actual S2 owner authorization.
- Rebuildable `editorial_sources` classifications, separate from every rights grant and legal withdrawal.
- `active_sources`, used by readers, metadata, context and source eligibility.
- Immutable `reference_validations` binding technical evidence to exact run/report/specification/artifact/parser inventories and the owner policy, with scholarly assessment explicitly unassessed.
- Immutable `reference_publications` linking exact releases to those validations.
- `admitted_imports`, combining genuinely authorized human reviews and independently recorded technical reference admissions without inventing a human reviewer.
- Current `permitted_versions` and `readable_versions` enforcing editorial eligibility in addition to original source, edition, release, component, freshness and withdrawal restrictions.

Existing originals, report hashes, human review records, historical citations and legal ledger identities are not rewritten. A registry synchronization or old-backup restoration applies the current compiled historical-source exclusions; a legacy `imami` relabel cannot reactivate a reserved excluded identity. Search projections are rebuilt from eligible content. Physical history remains retained; this is logical exclusion, not erasure.

Migration 011 adds the rebuildable `document_version_release_edition` index on immutable document versions. Actual expanded-corpus query plans showed repeated automatic indexing of release/edition lookups. This changes no source, review or citation bytes. Migrations 001-010 remain unchanged.
