# Evidence Finder

`/evidence` retrieves existing attributed material. It does not generate answers, authenticate narrations or determine a religious ruling. Arabic, English and Persian filters select independent original-language passages. Exact references take priority, followed by literal phrases, normalized phrases, all terms and explicitly selected terminology expansion.

Retrieval includes shared Quran Arabic and admitted Twelver sources only. Former comparative flags cannot reactivate excluded sources, metadata, quotations or historical citation bodies. Rights, edition identity and current availability remain checked independently.

| Query                       | Current behavior                                                                        |
| --------------------------- | --------------------------------------------------------------------------------------- |
| `2:255`, `٢:٢٥٥`, `۲:۲۵۵`   | Exact admitted Quran reference; translation availability is independently checked       |
| `112:1-4`                   | Exact edition-specific reading range                                                    |
| `Al-Kafi 1/2/3`             | Not equated with the four-part Thaqalayn scheme; unavailable if no exact source mapping |
| `Nahj al-Balaghah sermon 1` | Verified Qutbuddin original-PDF contents destination; not an OpenITI crosswalk          |
| `Al-Kafi 1/1/0/1`           | Exact English volume-1 report in its named source-attested scheme                       |
| `Al-Kafi, volume 1`         | Available numbered and whole-book edition choices                                       |
| `Al-Tibyan 2:255`           | Actual admitted source commentary-range navigation                                      |
| `Sahifa Sajjadiyya 20`      | Does not substitute the acquired expanded Sahifah for the standard numbering            |
| `Al-Mizan 2:255`            | Source-attested commentary-range lookup, currently unavailable                          |
| `Sistani ruling 1`          | Exact manual/ruling lookup, currently unavailable                                       |

Results distinguish original body matches, candidate catalogue metadata, external-only resources and editorial research dossiers. Original excerpts preserve spelling, diacritics, punctuation and attribution. Context links open the immutable version through the normal rights-aware reader. Bibliographic citation actions and quotation export remain separately checked. Unavailable or zero results describe local coverage, not the absence of Islamic evidence.

Use `/topics`, `/theology`, `/ahl-al-bayt`, `/maraji`, `/tafsir`, `/fiqh`, `/devotions` and `/research` for structured navigation. Reviewed source relationships are explicit; lexical similarity never becomes a claimed scholarly explanation or refutation. [Search rules](SEARCH.md), [actual coverage](COVERAGE.md), [validation](VALIDATION.md).

Original PDF contents results are explicitly metadata and never supply an apparent religious quotation. The public reader links to the unchanged, permission-checked original publication. [Hadith numbering](HADITH-REFERENCES.md), [Nahj contents](NAHJ-NAVIGATION.md), [performance and finite navigation bounds](PERFORMANCE.md).
