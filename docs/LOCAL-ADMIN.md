# Private graphical administration

Run `./bin/shiapedia admin --data-dir "$HOME/.local/share/shiapedia-production" --listen 127.0.0.1:8091` from the checkout. This is a separately initiated loopback-only HTTP process. Stop the reading server before exclusive maintenance. The terminal remains a complete alternative.

The process generates distinct cryptographically random login, session and CSRF secrets, expires after eight hours, and prints only its local login secret to the operator terminal. Enter it in the form, not a URL. Cookies are HttpOnly and SameSite Strict; HTTP is confined to the explicitly selected loopback IP. Host, remote address and POST Origin are validated. Requests and forms are bounded, imported content is template-escaped, and mutation requests need CSRF plus explicit confirmations. Only one administration action runs at once.

The authenticated interface provides source and language inventory, capability evidence, admission blockers, actual import states, provider prerequisites, private record inspection, original report data, qualified editorial attestations and publication. Acquisition uses the same source allowlists, hash pins and store checks as the CLI. It accepts an authorized local path or an already qualified provider export, never an arbitrary network URL. It does not serve artifact files or create public write endpoints.

No real review was recorded through this interface during qualification. Do not reverse-proxy it, share its secret, run it as root or leave it running unattended. Backup/restoration and independent checkpoint handling remain explicit terminal operations.
