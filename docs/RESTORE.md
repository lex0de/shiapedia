# Recovery drill

Restore only into a new directory. A matching checksum is not enough: independently establish the current trusted withdrawal ledger and checkpoint. The old backup's bundled ledger cannot establish current trust.

For this converted installation the authority remains `$HOME/.local/share/salafipedia-production.operations`. Record its current identity, sequence and 64-character SHA-256 checkpoint independently during normal operation. Do not enter a username in the checkpoint field and do not automatically read the head from the sole ledger copy being trusted.

After creating and verifying the new backup described in [Quick start](QUICK-START.md), stop the reader/administrator and run:

```sh
cd "$HOME/Projects/shiapedia"
printf 'Paste the independently retained current ledger checkpoint: '
IFS= read -r shiapedia_trusted_checkpoint
if ./bin/shiapedia restore \
	--file "$HOME/.local/share/shiapedia-backups/post-s3-final-20261206" \
	--data-dir "$HOME/.local/share/shiapedia-s3-owner-recovery-drill" \
	--ledger "$HOME/.local/share/salafipedia-production.operations" \
	--head "$shiapedia_trusted_checkpoint" --timeout 5m; then
	./bin/shiapedia verify --data-dir "$HOME/.local/share/shiapedia-s3-owner-recovery-drill" --timeout 5m
else
	printf 'Restoration failed. Do not serve or verify the incomplete destination. Preserve diagnostics.\n' >&2
fi
unset shiapedia_trusted_checkpoint
```

The checkpoint variable is populated explicitly from independently retained evidence; no private value is committed here. Existing destinations fail without overwriting them. Return to the original Shiapedia installation by selecting `$HOME/.local/share/shiapedia-production` again.

Schema-008 Salafipedia backup packages remain compatible: their exact schema prefix, original hashes, review evidence and inventory are verified before migration into the new destination. Live readers still require the current schema. Current withdrawals and storage denials fail closed. Current editorial exclusions apply even to historical editions and source snapshots. Generic provider rechecks remain enforced where applicable; refreshing an excluded source cannot reactivate it. Physical purge and power-loss durability remain unqualified.
