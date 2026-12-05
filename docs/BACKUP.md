# Verified library backups

The converted canonical library is `$HOME/.local/share/shiapedia-production`. It is already operationally bound to the preserved independent authority at `$HOME/.local/share/salafipedia-production.operations`. Do not run adoption again or initialize a replacement ledger. The old production installation and its backups remain archives.

Stop the reader and administrator. Create a new private destination; an existing destination is rejected:

```sh
cd "$HOME/Projects/shiapedia"
export SHIAPEDIA_DATA_DIR="$HOME/.local/share/shiapedia-production"
./bin/shiapedia backup --output "$HOME/.local/share/shiapedia-backups/post-s2-owner-backup" --timeout 5m
./bin/shiapedia backup inspect --file "$HOME/.local/share/shiapedia-backups/post-s2-owner-backup" --timeout 5m
./bin/shiapedia backup verify --file "$HOME/.local/share/shiapedia-backups/post-s2-owner-backup" --timeout 5m
./bin/shiapedia backup list
./bin/shiapedia maintenance ledger
```

Choose a different unused backup name for later runs. Independently retain the displayed ledger identity, sequence and current 64-character SHA-256 head. Structural backup verification does not establish that an old backup may be served under current rights. [New-directory recovery drill](RESTORE.md).

## Format and integrity

Format 1 is an ordinary private directory containing `manifest.json`, `library.sqlite`, `artifacts/sha256/`, `evidence/withdrawal-ledger.json` and `checksums.sha256`. The manifest records the application, source-library identity, mode, UTC creation time, schema/checksums, exact registry snapshot, database/artifact hashes and sizes, release and pending-import inventory, reviews, dossier inventory and historical ledger checkpoint.

Creation takes exclusive maintenance, verifies SQLite and source storage rights, checkpoints the stopped database, creates a private incomplete destination, copies only required artifacts and evidence, synchronizes files and directories, verifies the package and finalizes without overwriting an existing path. Failure is reported; an incomplete sibling is not a successful backup. Originals and exact approvals are not replaced.

Inspection rejects unexpected paths, symlinks, hard links and nonregular files. Bounds include a 64-GiB database, 512-MiB individual artifacts and 32-MiB manifest. The package excludes credentials, unrelated files, logs, other backups and unreferenced private correspondence. Preserve separately retained source correspondence and original review archives separately under their applicable permissions.

Checksums detect corruption and inconsistent copies, not a malicious party replacing both package and manifest. Protect storage and independently retained trust evidence. Encryption is delegated to operator-managed encrypted storage; the application does not invent a key-management system. Off-host copying may need separate redistribution permission. Storage denial blocks a complete backup rather than silently omitting required content.

## Optional operator script

`SHIAPEDIA_BIN="$PWD/bin/shiapedia" ./scripts/backup-local.sh` creates a dated local backup while the library is stopped. It uses private permissions, explicit failures and no automatic retention deletion. It installs no cron job or service. Inspect its environment settings before using it in an operator-controlled Linux or FreeBSD schedule. New backup creation was tested with synthetic libraries; conversion qualification did not register a new real backup in the preserved old ledger.

## S2 evidence

The verified pre-operation backup is `$HOME/.local/share/shiapedia-backups/pre-s2-20261205`. The verified final schema-011 backup is `$HOME/.local/share/shiapedia-backups/post-s2-final-20261205`. They retain exact original approvals and current policy independently from the legal ledger. A supported post-S2 new-directory recovery drill preserved all 99,030 citation/version identities, four human reviews, ten technical admissions and fourteen artifacts. Current exclusions remain enforced after restoring historical data. [Executed validation](VALIDATION.md).
