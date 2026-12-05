# Evidence Finder retrieval

The Evidence Finder and global search use one bounded Go search service, the existing SQLite FTS5 indexes and the same source, edition, release and passage permission checks. The evidence interface combines reference lookups, ranked originals and a separate catalogue metadata list. It interoperates with the existing corpus readers, relationship links and immutable citations.

## Modes and ranking

1. **Reference**. A known surah, exact numeric locator, named work, scholar alias or provider identifier is checked before lexical retrieval. Multiple compatible editions or numbering schemes are offered as choices. Unavailable references retain their status.
2. **Exact original phrase**. The exact mode asks FTS5 for phrase candidates and tests literal UTF-8 containment against the preserved original. Spelling, diacritics, punctuation, case and repeated spaces matter.
3. **Normalized phrase**. Consecutive normalized FTS tokens match in order. An exact literal occurrence rises above the normalized phrase.
4. **All terms**. Every compiled term occurs, with no requirement that the terms are adjacent.
5. **Expanded**. An explicitly selected, whole-query terminology alias becomes a lower tier. Matching attributable indexed aliases are labelled as such. Strict normalized mode does not expand to the dictionary.

Within a lexical tier, matching title, heading/reference, body and note roles influence order, followed by FTS5 BM25 using the existing original or normalized index. Normalized FTS uses weights 1.0 for preserved-body projection and 0.25 for the separate alias column. Results group by immutable edition version, retaining the best eligible matching passage. Within each tier, the first three documents per non-Quran work can appear before its next three. This limits long-work domination without merging independent editions. Quran verses can appear together under the same tier without a work quota. Document/version and passage identities break ties. External metadata measures matches within permitted metadata fields and has its own lane; its scores never compete with body passages.

Titles and source locators that are independently established resolve through the typed reference catalogues. Search also uses indexed source-supplied headings, questions, answers, notes and editorial components where present. The library has no separate corpus-wide editorial metadata FTS. Typed filters select bibliographic author, institution, edition, work and collection identities, original-language passages, subject tags and attributed hadith gradings. Filter by a named grader when specifying an exact grade. Page-local facet tallies include eligible local rows and displayed metadata; they are not whole-corpus counts.

## Unicode and terminology

The existing conservative normalization still removes the documented Arabic vowel and annotation marks and tatweel, normalizes Arabic-Indic and Persian digits, folds Latin diacritics and preserves hamzah, maddah, waslah, ayn, ya, alef maqsura, ta marbuta and ha distinctions. No stemming or broader Arabic letter folding is introduced. Persian ya and kaf remain distinct from Arabic forms; displayed text is never normalized.

The versioned `terminology-v2` list in `internal/search/aliases.go` records spellings separately from the curated Arabic concept form. For example `tawhid`, `tawheed` and `tawḥīd` belong to one spelling group whose Arabic navigation form is `التوحيد`. Aqidah and bid'ah have separate groups. A whole term can expand in either direction. Queries such as `wiping over socks` are ordinary English lexical searches and are not translated.

The response locates matches in original UTF-8 ranges. Accepted normalized matches highlight their unchanged original forms. If it cannot reliably identify an original range, it shows an unhighlighted contiguous excerpt. Truncation marks sit outside the quotation. Imported text is HTML-escaped; the application owns the mark element. The exact edition and revision remain in the citation even when a provider is temporarily unavailable.

## Bounds and limitations

Search accepts at most 256 UTF-8 characters and 16 normalized terms. It returns up to 20 grouped local records per page, with an offset limit of 2,000 and a request deadline. Cursors bind the compiled search and filters, library generation, index/ranking version and provider freshness. Rights and freshness are reapplied when the page or version-specific reader is opened. Metadata appears on the first page in a separately bounded list. There is no client or server copy of research selection state. Passage export and context permissions remain independent of citation copying. [Measured validation](SEARCH-VALIDATION.md)

## Twelver editorial scope

SQL eligibility excludes historical sources from every mode, grouping and page. Former comparative query flags cannot override this gate. Imami aliases include Ahl al-Bayt, Imamah, Ismah, Adl, Marja, Taqlid, Ijtihad, Wilayah, Ghaybah, Mahdawiyyah, Tawalla, Tabarra, Ziyarat and Irfan as separate navigation concepts. Expanded mode is explicit and labelled. Source-attested tafsir, Nahj, Sahifah and ruling references bind to their own work and immutable edition, never an arbitrary matching number. [Current examples](EVIDENCE.md).
