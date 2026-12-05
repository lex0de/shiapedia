# Private graphical administration

Run `./bin/shiapedia admin --data-dir "$HOME/.local/share/shiapedia-production" --listen 127.0.0.1:8091` from the checkout. This is a separately initiated loopback-only HTTP process. Stop the reading server before exclusive maintenance. The terminal remains a complete alternative.

The process generates distinct cryptographically random login, session and CSRF secrets, expires after eight hours, and prints only its local login secret to the operator terminal. Enter it in the form, not a URL. Cookies are HttpOnly and SameSite Strict; HTTP is confined to the explicitly selected loopback IP. Host, remote address and POST Origin are validated. Requests and forms are bounded, imported content is template-escaped, and mutation requests need CSRF plus explicit confirmations. Only one administration action runs at once.

The authenticated interface provides source and language inventory, capability evidence, admission blockers, actual import states, provider prerequisites, private record inspection, original report data, qualified editorial attestations and publication. Acquisition uses the same source allowlists, hash pins and store checks as the CLI. It accepts an authorized local path or an already qualified provider export, never an arbitrary network URL. It does not serve artifact files or create public write endpoints.

No real review was recorded through this interface during qualification. Do not reverse-proxy it, share its secret, run it as root or leave it running unattended. Backup/restoration and independent checkpoint handling remain explicit terminal operations.

## S2 workflow

The active inventory defaults to Twelver sources and shared Quran Arabic. Select published, ready for reference publication, acquired artifacts, awaiting validation, qualified-review required, parser/validation blocked, missing English, missing Arabic, rights unresolved, external-only or historical excluded states. A retained filename alone is explicitly unvalidated and cannot establish admission; symlinks are not treated as artifacts. Historical inspection does not grant acquisition or publication eligibility.

The expanded acquisition plan names each individually qualified artifact, byte count and licence before confirmation. Type `acquire` to acquire and validate eligible editions. Existing exact artifacts are checked and reused. Type `local-reference` to publish independently eligible reference editions under S2's recorded owner authorization. Every artifact, report, parser, current source specification, source-fidelity evidence and permission remains checked independently. A blocked edition does not approve itself through batch selection.

Private inspection shows the original report and a permission-checked bounded original preview. Genuine qualified review remains a separate form with an empty reviewer field and explicit attestations. No human review is synthesized by reference admission. Source limits, missing translation leads and unsupported parser paths remain visible.
