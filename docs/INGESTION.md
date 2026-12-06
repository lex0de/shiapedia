# Ingestion

All corpora share private SHA-256 artifacts, exact validation reports, staging, revalidation, separately recorded technical reference admission or genuine human review, and atomic promotion. Rights and current withdrawals are checked at each applicable step. Staged originals are inaccessible from public readers and search.

The book JSONL contract documented in [BOOKS.md](BOOKS.md) remains compatible, including the historical wire identifier `salafipedia-book-jsonl-v1`. Historical wire formats are not renamed indiscriminately. OpenITI v1 remains unchanged for older reviewed artifacts. The independently selected `imami-2026-v2` profile uses parser `openiti-v2` for observed BOM signatures, unprefixed paragraph boundaries, poetry separators, source HAD/QUR annotations and variable-width digital PageV markers. Exact originals and line ranges remain retained. No digital marker becomes an invented printed page.

The new `book_location.semantic` object supports source-attested tafsir ranges, sermon/letter/saying numbers, supplications, ziyarat and ruling classifications. It requires an exact original locator and evidence. All fields are part of the canonical imported record and review digest. Unknown references and missing mappings remain unavailable.

The local `shiapedia-quran-jsonl-v1` contract is one UTF-8 JSON object per numbered ayah: `surah`, `ayah`, `text`, `notes` and `source_id`. Notes are an array of exact strings. The pinned source specifies edition, translator, language, rights, conventions and artifact hash. The parser contract is `quran-jsonl-v1`; no network adapter is assumed. The full 114-surah/6,236-key inventory is mandatory. The existing Tanzil and QuranEnc parser versions remain unchanged. A synthetic format example is `{"surah":112,"ayah":1,"text":"SYNTHETIC card text, not a religious translation","notes":[],"source_id":"card-112-1"}`; one record alone is deliberately incomplete and cannot publish.

Individually pinned original PDFs now use the existing book workflow; EPUB and extracted religious PDF text remain separate qualification tasks. The retained Osoul PDFs and original Quran artifacts are not reacquired. No upstream scripts, OCR reconstruction or untrusted SQL are executed.

## S2 exact digital references

The `imami-2026-v3` OpenITI profile uses parser contract `openiti-v3`. It preserves literal irregular body prefixes, source endnotes and skipped heading depths. A skipped depth attaches to an actual existing ancestor; the parser does not invent a missing heading. Earlier parser contracts and their report hashes are unchanged.

Qarai uses `tanzil-translation-txt-v1` and `quran-tanzil-translation-v1`, a bounded keyed official TXT export with strict 114-surah/6,236-ayah inventory and source-footer checks. Its exact text was compared with the official XML export. Source-specific allowlisting does not authorize arbitrary translation downloads.

`reference_validations` records exact report and technical evidence digests under the S2 editorial policy. `reference_publications` binds this evidence to an immutable release. These are separate from actual human `import_reviews` and `release_admissions`. The complete source specification, metadata evidence, parser, header, ordered dataset and inventory digests must match individually investigated pins. Changed text, rights or specifications cannot reuse a previous technical admission. Newly discovered sources without such evidence remain eligible for acquisition only where permitted and require the appropriate genuine review or additional reproducible evidence implementation.

```sh
./bin/shiapedia sources references --data-dir "$HOME/.local/share/shiapedia-production" --timeout 5m
./bin/shiapedia sources publish-references --confirm local-reference --data-dir "$HOME/.local/share/shiapedia-production" --timeout 5m
```

No source is admitted merely because it carries a Twelver classification. [Source register](SOURCES.md) and [review policy](EDITORIAL-REVIEW.md).

## S3 versioned adapters

- `openiti-v4` is opt-in for unpaginated sections and explicit source-attested tafsir ranges. V1-v3 contracts remain unchanged.
- `original-pdf-v1` retains the unaltered publication and bounded factual navigation only. It requires exact source evidence, size/hash and actual file-page inventory.
- `thaqalayn-html-v1` parses a public chapter as bounded inert data, preserving exact numbered reports and notes.
- `thaqalayn-volume-v1` validates an exact ZIP of original public catalogue/chapter HTML plus per-file provenance. Catalogue counts and original fields define the inventory.
- `thaqalayn-devotion-v1` preserves the exact ordered Arabic segments of an individually identified public item. Unknown English translation attribution is not guessed.

No working scraper/API bypass, OCR reconstruction or independent ingestion database is introduced. The registered adapters use normal source permissions, artifact retention, exact reports, reference evidence and publication gates. [Numbering](HADITH-REFERENCES.md), [documents](ORIGINAL-PUBLICATIONS.md).
