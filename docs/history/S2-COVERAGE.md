Historical S2 receipt. For current operation use [S3 validation](../VALIDATION.md) and [current coverage](../COVERAGE.md).

# Actual library coverage

Production `$HOME/.local/share/shiapedia-production` was migrated and verified on 2026-12-05 using schema 011 and registry revision 12. There are 12 active readable editions: 10 Arabic books containing 80,272 digital reading units, 6,236 Tanzil Arabic ayat and 6,236 Ali Quli Qarai English translation records. Total readable documents: 92,744. This is a digital reference library, not a complete critically authenticated religious corpus.

All Four Books have whole-book Arabic reference coverage, but Tahdhib is explicitly partial, missing upstream markers V05P430-493. No hadith-level numbering, isnad/matn crosswalk or authenticity assessment is inferred from reading units. Nahj has four digital volumes; conventional sermon/letter/saying numbering has not been verified. The expanded al-Abtahi Sahifah and Mafatih are readable books, not independently mapped prayer catalogues. Conventional Sahifah candidates remain withheld.

Qarai English is complete for the 6,236-key inventory and independently selectable with Arabic. No English book translation, Persian body edition, complete transliteration, local Sistani manual, tafsir edition, numbered hadith edition or reviewed real research dossier is installed. Seven eligible external resources remain useful official links. None contains a locally stored answer. Forty Twelver/Ahl al-Bayt candidate profiles are publicly browsable; candidate identity is distinct from a human identity approval. No new identity review was fabricated.

## Active publication inventory

Counts describe parsed source units, never hadith, sermon or supplication totals.

| Source                                | Language | Digital volumes | Sections | Reading units/ayat | Admission                    |
| ------------------------------------- | -------- | --------------: | -------: | -----------------: | ---------------------------- |
| tanzil-uthmani-hafs                   | ar       | n/a             | n/a      | 6,236              | Preserved human approval     |
| openiti-imami-al-kafi                 | ar       | 8               | 2354     | 25,322             | S2 source-faithful reference |
| openiti-imami-nahj-al-balaghah        | ar       | 4               | 794      | 2,657              | S2 source-faithful reference |
| openiti-imami-saduq-itiqadat          | ar       | 1               | 47       | 666                | S2 source-faithful reference |
| openiti-imami-saduq-tawhid            | ar       | 1               | 69       | 1,757              | Preserved human approval     |
| openiti-imami-sahifa-jamiah           | ar       | 1               | 295      | 3,429              | S2 source-faithful reference |
| openiti-imami-al-faqih                | ar       | 4               | 729      | 10,796             | S2 source-faithful reference |
| openiti-imami-al-istibsar             | ar       | 4               | 939      | 10,206             | S2 source-faithful reference |
| openiti-imami-tahdhib-cleaned-partial | ar       | 10              | 421      | 20,015             | S2 source-faithful reference |
| openiti-imami-mufid-irshad            | ar       | 2               | 267      | 2,991              | S2 source-faithful reference |
| openiti-imami-mafatih-jinan           | ar       | 1               | 42       | 2,433              | S2 source-faithful reference |
| tanzil-qarai-en                       | en       | n/a             | n/a      | 6,236              | S2 source-faithful reference |

## Exact artifact and validation evidence

Production artifacts are private files in `[private content-addressed artifact store]`, named by the artifact hash. Reports are exact retained database evidence, accessible with `review show --source ID` through the guided Source Manager. No ordinary operation requires copying a hash. Each row below identifies the actual production run, not an earlier experimental report.

| Source                                | Artifact SHA-256                                                   | Production report SHA-256                                          |
| ------------------------------------- | ------------------------------------------------------------------ | ------------------------------------------------------------------ |
| tanzil-uthmani-hafs                   | `8c5aeae20363a98f6963720d29fce040ca8b56a8e75f8b564c257fce7f6d0417` | `63619af2a45b5e5d36a82587faea8d0820bf6d4fb68469f8c00972ae93be2db0` |
| openiti-imami-al-kafi                 | `7cd0df733916b9a32e4d6785d4d3f8f443905d988eaf1e4b2a5012902032fdd9` | `73dbebf8568412a9e9b10f65f01474c2e58b3072081bd498bd65351ea2a4e99f` |
| openiti-imami-nahj-al-balaghah        | `eae1127a8e95f90f85892086a29b5030196817be1ccce86164f118f0f1f3409f` | `a2c1a5052ed34fb3cd563625d0981c9161f5f673acfad9dfdd2f7bf19e644ab6` |
| openiti-imami-saduq-itiqadat          | `f048f92fd9005e9258d01f5f483d117f726fed4572cda195f568ae17d0f7a2b0` | `07ef6b6a44c99485dd8aae518f9863f9513eb0b38add388816e747f7dd283a75` |
| openiti-imami-saduq-tawhid            | `6515953d56b0270a1e35938451fab0b17506eb65b337818430dc8db7719b22bc` | `e0e891f2861329ed8f53bb9c17948598aae07696a80e296886973a726651e78f` |
| openiti-imami-sahifa-jamiah           | `703cb6c475f410058d27106c30e35ea5129113eb01ac569814c9ac11ea70b5d5` | `10da09c2ff887fa994590c3e4df39eb444ba49eb4d91dda148c20024698f64d6` |
| openiti-imami-al-faqih                | `e9a5bd43b7414f01fd7abb47788c606dca6d1a254191fdc9ef06f3e73622f141` | `a2b61d6b09e6661a700cc31cb9e2f5bc343663e4c23b1aba04f1998cf1ed2e0f` |
| openiti-imami-al-istibsar             | `17d7fee567770f6d9a380ecaf7805806cb1d6f1268622ee39cf6e352fea8772f` | `9c5b3169d605a53da3f80d4b708150895eb42e2ccb994698153c2238ecdcdd34` |
| openiti-imami-tahdhib-cleaned-partial | `caf76855b126f59973346d9d3e6ede6628f2d3127fbbcf4f27f217b278d43968` | `99da22dd2a2a71eccb8a5744ae5d8553c84ed8feac226678ca35ceb5bd551c1f` |
| openiti-imami-mufid-irshad            | `eef5a3b5f7c84ef3903f0d440795c40b2e9a04989ea75ef7b0282efc6faf208c` | `8b3383535cd04a623e22f62c31d3745d1f6b4be8351e345a19ae48dcd55020a4` |
| openiti-imami-mafatih-jinan           | `3593a81f3a19b8adae9a60532c5de51d80b46606c6868d05ab95b281de619f3b` | `30da2f3cd7d31d93ea6fd766f372b4425a9f5fb2423380f820c867f9509b1686` |
| tanzil-qarai-en                       | `1207b98ee7ae47891b4dd01b608416da2278820acf54cdaf3943d0a6f9823fdf` | `e86e902a1e355832c1cfc2b13aae280c31a25f575ec8c6568a66ef7d2ed516e7` |

All ten Arabic digital editions use the pinned OpenITI release `cfc4157a3cf2054c0888f133970a4eaa3e22e58c`, with CC BY-NC-SA 4.0 attribution and conditions. Printed pagination is not independently verified. Exact source URIs, provenance and known limitations remain in the registry and source-fidelity evidence. Qarai uses Tanzil's noncommercial translation permission; export and redistribution remain denied pending clarification.

## Retained history and pending work

Fourteen releases remain historically published in the database, including the two editorially excluded editions. Their 6,286 former body records remain retained for historical integrity and are inaccessible through current readers, citations, search, metadata, print or copy. The former 22 external records, including 12 language-specific entries from the excluded provider, remain inactive. The 46 former scholar candidates are not public. Logical exclusion is not physical erasure or a legal withdrawal.

The pre-S2 eight reports, four genuine reviews, original source specifications, 14,279 citations/document versions and 14,998 original passages were compared with the verified pre-S2 backup and remain unchanged. Ten technical reference-validation/publication records were added separately. Zero qualified human reviews were invented. All 14 production import runs are published; additional held candidates remain outside production in private source storage.

The conventional Sahifah's modern Sadr preface and an uncleaned Tahdhib's editorial/header discrepancies remain blocked. No English book or Persian edition is claimed merely because a download lead exists. Further acquisition priorities and precise rights/access blockers are in [Content readiness](../CONTENT-READINESS.md) and [Sources](../SOURCES.md).

## Source and language matrix

The 86 registry records comprise 23 active Twelver sources, one retained shared primary source, five general providers and 57 historical excluded sources. Provider discovery does not admit every work. For each individual work inspect Arabic, English and Persian counterpart leads, rights, acquisition, structural validation, reference eligibility and actual publication:

```sh
./bin/shiapedia sources inventory --data-dir "$HOME/.local/share/shiapedia-production"
./bin/shiapedia sources missing-translations --language en --data-dir "$HOME/.local/share/shiapedia-production"
./bin/shiapedia sources audit --json --data-dir "$HOME/.local/share/shiapedia-production"
```

The audit accounts for historical evidence without recommending it. [Complete registry classification](../SOURCES.md#complete-registry-classification), [validation](S2-VALIDATION.md).
