# Administration

Use `bin/shiapedia` and the `SHIAPEDIA_` namespace. The active canonical directory is `$HOME/.local/share/shiapedia-production`; old environment variables cannot silently select the historical installation.

```sh
cd "$HOME/Projects/shiapedia"
export SHIAPEDIA_DATA_DIR="$HOME/.local/share/shiapedia-production"
./bin/shiapedia library status
./bin/shiapedia sources manage
./bin/shiapedia sources references
./bin/shiapedia sources missing-translations --language en
```

Owner editorial authorization, rights, technical fidelity and actual scholarly assessment are separate. `sources publish-references --confirm local-reference` independently evaluates each investigated edition, binds exact evidence and publishes eligible references. Expected blocked candidates remain blocked and are reported individually. No human reviewer or credentials are invented. `review` remains the guided workflow for actual qualified assessments; existing approvals retain their exact hashes and wording.

For graphical administration use `./bin/shiapedia admin --listen 127.0.0.1:8091`, then enter its printed session secret locally. Filters, original previews, rights, acquisition plans and independent publication controls use the same services and locks. The ordinary reading server remains read-only. [Local security](LOCAL-ADMIN.md).

Stop the reader before writes. Use `verify`, `backup`, `restore`, `maintenance`, `index` and `releases` for operations. Restoration needs a new destination and an independently trusted current ledger checkpoint; a username or the backup's own head is insufficient. Current exclusions, withdrawals and provider conditions apply after restoration and rollback. [Quick start](QUICK-START.md), [production](PRODUCTION-LIBRARY.md).

Startup verification has a bounded five-minute window for whole-library checks. Reader queries retain their configured short deadlines. No startup or normal reading operation fetches provider data.

## S3 scoped batches and reading

English and devotional acquisition are available through `sources acquire-eligible --language en` and `sources acquire-eligible --corpus devotional`; the authenticated graphical batch form offers the same scopes. Use `sources references --language en` to inspect eligibility and `sources publish-references --language en --confirm local-reference` to publish independently eligible editions. Unknown rights or missing text remain blocked. A missing complete English counterpart remains visible when only a partial edition is installed.

The public original-PDF route is read-only and requires export permission because it supplies original bytes. Source permissions, editorial exclusions and withdrawal checks are not relaxed by inline viewing. Private original files are not exposed through the source inventory. [Source Manager](SOURCE-MANAGER.md), [original documents](ORIGINAL-PUBLICATIONS.md).

The authenticated Source Manager includes missing Persian and structured-text views. The terminal equivalents are `sources missing-translations --language fa` and `sources inventory --corpus structured-text`. PDF-only publications remain separate from structured text; neither filter grants rights or supplies a review.
