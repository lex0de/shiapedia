# Tafsir

`/tafsir?surah=112&ayah=1` lists admitted commentary units whose explicit source range contains that ayah. Quran readers link directly to this catalogue. A commentary may span multiple verses or surahs; a one-to-one relationship is not assumed.

Book JSONL records can carry `book_location.semantic` with `kind: tafsir`, an original `locator`, `first_surah`, `first_ayah`, `last_surah`, `last_ayah` and nonempty `evidence`. Both endpoints must be genuine Hafs keys and ordered. Publication binds these fields to the exact original record and review digest. The reader opens the immutable source context through the existing permission-aware document route.

Al-Tibyan is admitted in its explicitly incomplete OpenITI commentary-only digital scope, with 35,115 reading units. Its source-attested headings establish the available verse/range links; no printed pagination is invented. Al-Mizan and Majma al-Bayan remain catalogue priorities. Al-Qummi, Al-Ayyashi and Al-Amthal remain acquisition priorities; incomplete translations and disputed attribution require individual documentation. See [the exact Al-Tibyan scope and parser evidence](TAFSIR-EDITIONS.md). `Al-Mizan 2:255` resolves only against explicit locators belonging to the identified Al-Mizan work, never against an arbitrary commentary.

`Al-Tibyan 2:255` resolves against actual admitted source ranges. Filtering to an ayah retrieves those locators directly; it does not recount the entire work or infer an interpretation.
