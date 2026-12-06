# Actual S3 library coverage

Production is `$HOME/.local/share/shiapedia-production`, verified on 2026-12-06 with schema 012 and registry revision 13. The original independent withdrawal authority is preserved. There are **28 readable editions and 134,918 retrieval records**. Of these, 341 are original-PDF publication/contents metadata; **134,577 are structured religious text records**, including 126,890 Arabic and 7,687 English records. Digital reading units, hadith reports, ayat and PDF navigation entries remain distinct types.

The unchanged Tanzil Arabic and Qarai English editions retain 6,236 keys each. The Arabic whole-book Four Books remain readable with their original citations; Tahdhib remains partial, missing V05P430-493. S3 adds 1,451 source-numbered English Al-Kafi reports, a separate 36-report Arabic chapter, four Arabic scholarly works, nine individual Arabic devotional texts and a complete original bilingual Nahj publication. No new Persian body edition is installed.

## Active editions

Counts below describe the stated record type, not universally numbered narrations or prayers.

| Source                                | Language | Record type             | Readable records | S3 addition |
| ------------------------------------- | -------- | ----------------------- | ---------------: | ----------- |
| openiti-imami-al-faqih                | ar       | Reading units           | 10,796           | Preserved   |
| openiti-imami-al-istibsar             | ar       | Reading units           | 10,206           | Preserved   |
| openiti-imami-al-kafi                 | ar       | Reading units           | 25,322           | Preserved   |
| openiti-imami-al-tibyan               | ar       | Reading units           | 35,115           | Yes         |
| openiti-imami-awail-maqalat           | ar       | Reading units           | 362              | Yes         |
| openiti-imami-mafatih-jinan           | ar       | Reading units           | 2,433            | Preserved   |
| openiti-imami-mufid-irshad            | ar       | Reading units           | 2,991            | Preserved   |
| openiti-imami-nahj-al-balaghah        | ar       | Reading units           | 2,657            | Preserved   |
| openiti-imami-nihaya                  | ar       | Reading units           | 4,223            | Yes         |
| openiti-imami-saduq-itiqadat          | ar       | Reading units           | 666              | Preserved   |
| openiti-imami-saduq-tawhid            | ar       | Reading units           | 1,757            | Preserved   |
| openiti-imami-sahifa-jamiah           | ar       | Reading units           | 3,429            | Preserved   |
| openiti-imami-tahdhib-cleaned-partial | ar       | Reading units           | 20,015           | Preserved   |
| openiti-imami-tashih-itiqadat         | ar       | Reading units           | 637              | Yes         |
| oxford-nahj-qutbuddin-2024            | en       | PDF navigation metadata | 341              | Yes         |
| tanzil-qarai-en                       | en       | Numbered ayat           | 6,236            | Preserved   |
| tanzil-uthmani-hafs                   | ar       | Numbered ayat           | 6,236            | Preserved   |
| thaqalayn-dua-al-iftitah-ar           | ar       | Individual Arabic text  | 1                | Yes         |
| thaqalayn-dua-nudba-ar                | ar       | Individual Arabic text  | 1                | Yes         |
| thaqalayn-dua-sabah-ar                | ar       | Individual Arabic text  | 1                | Yes         |
| thaqalayn-kafi-intelligence-ar        | ar       | Source-numbered reports | 36               | Yes         |
| thaqalayn-kafi-volume1-en             | en       | Source-numbered reports | 1,451            | Yes         |
| thaqalayn-kumayl-ar                   | ar       | Individual Arabic text  | 1                | Yes         |
| thaqalayn-sahifa-praise-ar            | ar       | Individual Arabic text  | 1                | Yes         |
| thaqalayn-ziyarat-ashura-ar           | ar       | Individual Arabic text  | 1                | Yes         |
| thaqalayn-ziyarat-jamia-kabira-ar     | ar       | Individual Arabic text  | 1                | Yes         |
| thaqalayn-ziyarat-warith-ar           | ar       | Individual Arabic text  | 1                | Yes         |
| thaqalayn-ziyrat-aale-yasin-ar        | ar       | Individual Arabic text  | 1                | Yes         |

## English and multilingual correspondence

Qarai English remains complete. The current digital Al-Kafi volume credits Muhammad Sarwar and provider revisions; it is 1,451 reports in four source books and 188 narration chapters, excluding the compiler introduction. It is not all eight English volumes. The original Qutbuddin/Brill 2024 Nahj PDF supplies complete independent Arabic-English parallel reading, 1,026 actual file pages. Its 341 metadata records are not a structured English quotation corpus. There is no fabricated paragraph alignment with OpenITI. [English editions](ENGLISH-EDITIONS.md).

The named Kafi scheme is `thaqalayn-volume-section-chapter-report`, including the source's chapter zero. Seventy Arabic chapter grading fields are separately attributed, unverified assertions; two English original notes are retained. Other Four Books do not gain inferred report numbers. Full Arabic Thaqalayn volume 1 fails validation because IDs 1867, 2224 and 2613 lack Arabic text. The original OpenITI Arabic edition is never used to repair it. [Hadith references](HADITH-REFERENCES.md).

Nahj has 340 checked numbered contents destinations: 232 orations, 78 letters and 30 sayings. These are source-specific mapped entries, not a universal numbering total or complete structured passage extraction. The independent OpenITI edition retains 2,657 reading units. [Nahj navigation](NAHJ-NAVIGATION.md).

## Devotion, tafsir and jurisprudence

Nine individual Arabic texts are available: Kumayl, Iftitah, Nudbah, Sabah, the conventional Sahifah's individual In Praise of God prayer, Ashura, Jamiah Kabirah, Warith and Al Yasin. The complete conventional Sahifah is not installed. Expanded al-Abtahi Sahifah and Mafatih whole-book references remain separate; unverified schedules, repetitions and English/transliteration fields are not invented. [Devotional reading](DEVOTIONAL-READING.md).

Al-Tibyan adds 35,115 commentary reading units with source-attested verse/range headings. Its upstream incomplete, commentary-only digital scope and absent verified print bibliography remain explicit. It is not a complete critically verified tafsir edition. Al-Nihayah adds 4,223 historical fiqh units; no current local Sistani practical manual or inferred ruling classifications are installed. [Tafsir](TAFSIR-EDITIONS.md), [jurisprudence](JURISPRUDENTIAL-EDITIONS.md).

## Exact artifact and report identities

These are actual production publication reports, not private trial runs. Original files remain private content-addressed artifacts, accessible for authorized administration through the Source Manager. Ordinary review/publication does not require copying these hashes.

| Source                                | Artifact SHA-256                                                   | Production report SHA-256                                          |
| ------------------------------------- | ------------------------------------------------------------------ | ------------------------------------------------------------------ |
| openiti-imami-al-faqih                | `e9a5bd43b7414f01fd7abb47788c606dca6d1a254191fdc9ef06f3e73622f141` | `a2b61d6b09e6661a700cc31cb9e2f5bc343663e4c23b1aba04f1998cf1ed2e0f` |
| openiti-imami-al-istibsar             | `17d7fee567770f6d9a380ecaf7805806cb1d6f1268622ee39cf6e352fea8772f` | `9c5b3169d605a53da3f80d4b708150895eb42e2ccb994698153c2238ecdcdd34` |
| openiti-imami-al-kafi                 | `7cd0df733916b9a32e4d6785d4d3f8f443905d988eaf1e4b2a5012902032fdd9` | `73dbebf8568412a9e9b10f65f01474c2e58b3072081bd498bd65351ea2a4e99f` |
| openiti-imami-al-tibyan               | `2d2f7d2580943709fdac7f59924a1b8ba9996c10529cc07483e3b628f2d59384` | `ea4c79933b465c24690dabefc5da4b576565ca35d71fff5967965cbe10aa6914` |
| openiti-imami-awail-maqalat           | `f8a76d85a6fd5f20620f7e628791654284a6b5039187b84a48aa7cf55d1d1e68` | `42f93ed1e6cb5478c4abc6fb16f30ee67dc79f09e7dd309c8c025c8de7c05c4d` |
| openiti-imami-mafatih-jinan           | `3593a81f3a19b8adae9a60532c5de51d80b46606c6868d05ab95b281de619f3b` | `30da2f3cd7d31d93ea6fd766f372b4425a9f5fb2423380f820c867f9509b1686` |
| openiti-imami-mufid-irshad            | `eef5a3b5f7c84ef3903f0d440795c40b2e9a04989ea75ef7b0282efc6faf208c` | `8b3383535cd04a623e22f62c31d3745d1f6b4be8351e345a19ae48dcd55020a4` |
| openiti-imami-nahj-al-balaghah        | `eae1127a8e95f90f85892086a29b5030196817be1ccce86164f118f0f1f3409f` | `a2c1a5052ed34fb3cd563625d0981c9161f5f673acfad9dfdd2f7bf19e644ab6` |
| openiti-imami-nihaya                  | `cb40553112fda6c007a9d913727f7c97ee61172eacb68aabf9ba1f1b2990d08e` | `4f71ecdfc12eb67cb0710cd644caad10e0074632a6cc5b277114de517b676d90` |
| openiti-imami-saduq-itiqadat          | `f048f92fd9005e9258d01f5f483d117f726fed4572cda195f568ae17d0f7a2b0` | `07ef6b6a44c99485dd8aae518f9863f9513eb0b38add388816e747f7dd283a75` |
| openiti-imami-saduq-tawhid            | `6515953d56b0270a1e35938451fab0b17506eb65b337818430dc8db7719b22bc` | `e0e891f2861329ed8f53bb9c17948598aae07696a80e296886973a726651e78f` |
| openiti-imami-sahifa-jamiah           | `703cb6c475f410058d27106c30e35ea5129113eb01ac569814c9ac11ea70b5d5` | `10da09c2ff887fa994590c3e4df39eb444ba49eb4d91dda148c20024698f64d6` |
| openiti-imami-tahdhib-cleaned-partial | `caf76855b126f59973346d9d3e6ede6628f2d3127fbbcf4f27f217b278d43968` | `99da22dd2a2a71eccb8a5744ae5d8553c84ed8feac226678ca35ceb5bd551c1f` |
| openiti-imami-tashih-itiqadat         | `32c3103f290bd1b1231140231619cb058599f9e9e4be255c688cb280e2bcd995` | `d4be6f1aac0ee6a20d2b7beaf868c98279a4c5861fb3545c314e63e5694f3c85` |
| oxford-nahj-qutbuddin-2024            | `59b136fb7e4e36abe434b3253761f029e1b9415a7e4932e707b8805862276b63` | `13c69379d064d453dedcbbcb5fcbf93ba2fb7723673a0e318e3381bcc6e8ca9a` |
| tanzil-qarai-en                       | `1207b98ee7ae47891b4dd01b608416da2278820acf54cdaf3943d0a6f9823fdf` | `e86e902a1e355832c1cfc2b13aae280c31a25f575ec8c6568a66ef7d2ed516e7` |
| tanzil-uthmani-hafs                   | `8c5aeae20363a98f6963720d29fce040ca8b56a8e75f8b564c257fce7f6d0417` | `63619af2a45b5e5d36a82587faea8d0820bf6d4fb68469f8c00972ae93be2db0` |
| thaqalayn-dua-al-iftitah-ar           | `909369d39627929073423f6387163ac0414c19a23523d8cf710cbc9db289e5fe` | `62a2a4660e19d1981eb1dcd895a3f7f85aba5740ff7c9880074637816062f423` |
| thaqalayn-dua-nudba-ar                | `712715e258e93c026a91ceb9c3fbcf98ffffa1c5343f1dd828cd56ea16c01198` | `3da29bfdeadebc05dc97d8578be650eca66b8708919c64b5239a129f66dfd565` |
| thaqalayn-dua-sabah-ar                | `0fc3aca4e20d847d76dc46c81e44023c8d09dadc4ceb39a093cf245591e62d91` | `e61f075a951630dff0fc2da887aa64ed4af7089b3f0e7a2c299b7680899e61c1` |
| thaqalayn-kafi-intelligence-ar        | `d792cc3e157aab8df767af1fe5b9a037a7eb999a07e1ff49d19eeb600c1d6b05` | `d4cb6dc66957b19ba1e717bf800acfec8d5ea3dd4091fffd1af95a12ce9db4c2` |
| thaqalayn-kafi-volume1-en             | `099a403e2f5972ba9c48aefe064e303475dbef152be159194eec33e55866272a` | `0938789c45c403763f6eb51a7c5cbaf84366223e6a8cb1c456818a725128d8ee` |
| thaqalayn-kumayl-ar                   | `1869fa977d5489e27daeaf6621c6e725377366f746c0fc65ecfef60fda87cc9e` | `229b8a1a1433158520ee1e406fa4b408f1e1739fae3bc4834f9c91826c9ff63d` |
| thaqalayn-sahifa-praise-ar            | `68bb010b9e6cb335bcd8ff11458c25c4f7ddd4ffa2541beaadac4ecc8a0251ad` | `cf4cf989b52b5fc4d45ae14198b0193cc51f9d19dc3dabea0936d5422c1d5a45` |
| thaqalayn-ziyarat-ashura-ar           | `04f09d9d11771185b14289b6992de063e165e9e3ef70162c4a6a08a1e90858b9` | `58f87e6f472fab912c1577af2c19ebf4c645ac69b9166be5fb1237a85416dd95` |
| thaqalayn-ziyarat-jamia-kabira-ar     | `84b83798c1bdc209f587c73a5cf0134d68371b2e3edd8618b636377a1730b5c3` | `672e6b8af905b1acc8ef0445bee38cb62d0bd8c6caedfe27a3dbc6a0d2d07d1e` |
| thaqalayn-ziyarat-warith-ar           | `98a6dc2a9ac96bcebbe69b95b2867d503a28f26119f05ff6c78a722641ce4ecb` | `99045b6b1d96108e38d9751f6022751477834b4241f4b12e8138e409b30e0409` |
| thaqalayn-ziyrat-aale-yasin-ar        | `0ec2599ed4042375bfda905cff0de52d549bac05b924b333959820874f9b8de0` | `cb1298cd33bcb9571d6744049dc443c2db965911e7ad7e3ab8fc4bdf3103ac79` |

## Permissions, exclusions and review

Source-faithful local-reference records retain the immutable S2 policy identity, exact artifact/specification/parser/report binding and an explicit unassessed scholarly-authentication state. Production has 26 technical reference publications and four preserved human reviews; S3 creates no human reviewer or interpretive dossier approval. There are zero real published dossiers and one genuinely failed Arabic-volume validation, with no pending unreviewed successful imports.

OpenITI requires attribution, noncommercial use and share-alike. Thaqalayn's applicable foundation-held public content is CC BY 4.0 with exact source/translator/revision notices. Its locally named public-snapshot series is not an asserted official provider release date; actual retrieval timestamps remain recorded. The unchanged Oxford/Brill PDF is CC BY-NC-ND 4.0 with its third-party caveat. Qarai permits qualified local acquisition/storage/index/display; quotation export and redistribution remain denied. [Exact source conditions](SOURCES.md).

There are 103 source records: 40 active Twelver entries, one retained shared primary source, five general providers and 57 historical exclusions. Candidate registrations are not installed editions. Seven of 29 retained external resources are active official/factual links, with no locally stored answer bodies. Forty Twelver/Ahl al-Bayt candidate profiles remain distinct from approved identities. Former IslamQA, Hilali-Khan and Salafi sources have no active reader, search, citation-body, print, download or acquisition path. Their historical originals remain logically excluded, not physically erased.

The verified search projection contains 134,990 eligible passages, including separately retained original notes/grades, with zero missing or ineligible projections. Passage counts therefore differ from document counts. No dossier quotation index is populated. [Qualification](VALIDATION.md), [remaining source requirements](CONTENT-READINESS.md).
