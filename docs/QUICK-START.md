# Shiapedia operator quick start

## Build and select the existing library

```sh
cd "$HOME/Projects/shiapedia"
CGO_ENABLED=0 go build -trimpath -o bin/shiapedia ./cmd/shiapedia
export SHIAPEDIA_DATA_DIR="$HOME/.local/share/shiapedia-production"
./bin/shiapedia library status
```

The S3 installation uses migration 012 and registry revision 13. Do not initialize it again or adopt a replacement ledger. The preserved independent authority remains at `$HOME/.local/share/salafipedia-production.operations`.

## Read

```sh
./bin/shiapedia verify --timeout 5m
./bin/shiapedia serve --timeout 5s
```

Open http://127.0.0.1:8080. Stop with Ctrl-C before maintenance. The active library excludes former primary Sunni/Salafi content. Quran translation selection never falls back to an excluded edition.

## Manage sources

```sh
./bin/shiapedia sources manage
./bin/shiapedia sources inventory --language ar
./bin/shiapedia sources missing-translations --language en
./bin/shiapedia sources inventory --corpus original-document
./bin/shiapedia sources references --timeout 5m
```

For pending editions, the last command reparses retained originals and reports eligibility. Published states are shown separately; `verify` checks retained library integrity. Neither command invents a human review. Source rights and exact edition fidelity remain mandatory.

To acquire all individually qualified network editions, inspect the exact batch plan and answer its explicit confirmation:

```sh
./bin/shiapedia sources acquire-eligible --language en
./bin/shiapedia sources acquire-eligible --corpus devotional
```

Unchanged retained originals are verified and reused. Independent failures are reported per source. Acquisition stages content privately and never publishes it. Use `sources manage`, then `local`, to select an identified edition and an authorized original file.

To publish all individually eligible source-faithful editions under the recorded S2 authorization:

```sh
./bin/shiapedia sources publish-references --confirm local-reference --timeout 5m
```

Each edition is checked independently. Missing rights, changed reports, mismatched specifications and unresolved fidelity evidence remain blocking. This does not claim qualified scholarly authentication. For an edition requiring genuine human assessment, use `review`, inspect the findings, and enter a real reviewer name only after the assessment was performed. The original `review publish` and `sources publish-batch` commands remain available for exact human approvals.

## Graphical administration

```sh
./bin/shiapedia admin --listen 127.0.0.1:8091
```

Open http://127.0.0.1:8091 and enter the printed session secret. Keep the reader stopped for maintenance. Inspect sources, missing English editions, eligibility, original previews and the qualified acquisition plan. Batch publication requires typing `local-reference`; acquisition requires typing `acquire`. Genuine qualified-review controls remain separate. Never expose this administrator through a public proxy.

## Verified backup

Stop both processes. Use a new destination each time:

```sh
if ./bin/shiapedia backup --output "$HOME/.local/share/shiapedia-backups/post-s3-owner-backup" --timeout 5m &&
	./bin/shiapedia backup verify --file "$HOME/.local/share/shiapedia-backups/post-s3-owner-backup" --timeout 5m; then
	./bin/shiapedia maintenance ledger
else
	printf 'Backup was not verified. Preserve the diagnostics before continuing.\n' >&2
fi
```

If creation fails, resolve the error before running dependent steps. Independently retain the displayed authority identity, revision and SHA-256 checkpoint. Never use a username as a checkpoint or derive trust solely from the backup being restored. [Recovery instructions](RESTORE.md).

## Read the new editions

Open `/hadith/al-kafi` for independently selectable numbered reports, `/nahj-al-balaghah` for verified contents destinations and the bilingual original PDF, `/duas` or `/ziyarat` for admitted individual Arabic texts, and `/tafsir` for Al-Tibyan's source-supported verse ranges. Search examples are `Al-Kafi 1/1/0/1`, `Nahj al-Balaghah letter 53` and `Al-Tibyan 2:255`. These schemes belong to exact editions; do not translate their numbers into another edition without a verified crosswalk.

Light/dark mode, reading width, font size and saved references are optional browser-local controls. Religious text is not saved in browser storage. The complete conventional Sahifah and a current local Sistani manual are not installed. [Coverage](COVERAGE.md).
