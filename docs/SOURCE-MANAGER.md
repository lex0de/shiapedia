# Source Manager

```sh
cd "$HOME/Projects/shiapedia"
export SHIAPEDIA_DATA_DIR="$HOME/.local/share/shiapedia-production"
./bin/shiapedia sources manage
./bin/shiapedia sources inventory
./bin/shiapedia sources missing-translations --language en
./bin/shiapedia sources audit --json
```

The normal inventory contains active Twelver editions, the retained Arabic Quran and general providers. `sources audit` also shows historical exclusions and unclassified blockers. These are editorial states, independent of rights, structural validation, actual review and publication. Explicit inspection of a historical source is administrative provenance, not an admission or recommendation.

The guided menu supports source, corpus, scholar, work and language selection, proposed registrations, authorized local files, acquisition, import queues, previews, genuine review, publication and operator-initiated update checks. Source proposals default to Twelver discovery metadata; unknown rights remain unknown. `sources propose` writes a validated private manifest proposal and never silently applies it or grants permission.

## Batches

`./bin/shiapedia sources acquire-eligible` displays individually qualified network editions, exact pins, storage estimates and blockers. Confirm only after reading the plan. Unchanged retained originals are verified and reused. Downloads and local files use the same bounded artifact, parser and report workflow. Independent failures do not publish partial editions or invalidate other imports.

`./bin/shiapedia sources references` reparses pending editions and assesses individually pinned source-fidelity evidence. Existing published states are reported separately; use `verify` for the retained library integrity check. `./bin/shiapedia sources publish-references --confirm local-reference` records technical validations and publishes eligible editions under the S2 policy. It supplies neither a human reviewer nor an authenticity assessment. Current rights, withdrawals, exact report/specification integrity and edition compatibility remain mandatory.

Use `./bin/shiapedia review` for material requiring actual human assessment. `sources review-batch` inspects reports; `sources publish-batch` requires each edition's existing approval. Neither command can turn an unresolved rights decision into permission.

## Graphical alternative

`./bin/shiapedia admin --listen 127.0.0.1:8091` opens the separate authenticated local administrator. Filters include original-document, partial, whole-book references without narration mapping, published, reference-ready, available for acquisition, acquired, awaiting validation, qualified-review required, parser/validation blocked, missing English, missing Arabic, missing Persian, structured text candidates, rights unresolved, external-only and historical excluded. It shows original previews, conditions, edition metadata, technical eligibility and publication blockers. Acquisition and reference-publication batches have separate explicit confirmations. [Security model](LOCAL-ADMIN.md).

A source appearing in a provider catalogue does not establish a qualified edition. A similar title does not prove translation correspondence. No arbitrary URL fetch or force-import bypass is offered.

## S3 acquisition priorities

```sh
./bin/shiapedia sources acquire-eligible --language en
./bin/shiapedia sources acquire-eligible --corpus devotional
./bin/shiapedia sources references --language en
./bin/shiapedia sources publish-references --language en --confirm local-reference --timeout 5m
./bin/shiapedia sources publish-references --corpus devotional --confirm local-reference --timeout 5m
```

The filtered acquisition commands display exact editions, pins and storage requirements before confirmation. A local manifest-bearing bundle is not silently fetched from a speculative network endpoint. Already retained originals are reused. The graphical batch form has separate English and devotional scopes. Missing-translation discovery requires a complete currently readable counterpart; a partial English Al-Kafi volume does not conceal the remaining missing coverage.

Original-document entries show that search covers factual metadata, not extracted religious wording. Partial coverage, absent source mappings, rights blockers and failed parsers remain visible. The Arabic Thaqalayn full volume stays blocked despite the independent English volume being eligible. [English coverage](ENGLISH-EDITIONS.md), [original publications](ORIGINAL-PUBLICATIONS.md).

```sh
./bin/shiapedia sources inventory --corpus structured-text
./bin/shiapedia sources inventory --corpus original-document
./bin/shiapedia sources missing-translations --language fa
```

Structured-text inventory uses the same selection as acquisition. Persian candidate metadata does not imply an installed Persian translation.
