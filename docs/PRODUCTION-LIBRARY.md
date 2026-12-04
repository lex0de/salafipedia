# Production installations

The active new library is `$HOME/.local/share/shiapedia-production`. The old `$HOME/.local/share/salafipedia-production`, all prior review archives and old backups remain preserved. Do not copy bound databases or merge their rows.

Conversion used the supported restore operation from the existing verified schema-008 backup, with the independent checkpoint retained during M6b and cross-checked against the installed binding. The new library is on schema 009. It deliberately retains the existing independent ledger authority at `$HOME/.local/share/salafipedia-production.operations`; no replacement ledger or withdrawal history was created. Both installations are in that same legal-withdrawal lineage. The old installation is a preservation archive, not an independently administered competing ledger.

Restoration reads the independent ledger without rewriting it. Do not initialize `shiapedia-production.operations` as an empty substitute. Future operations must use the actual bound authority and independently retained current checkpoint. Any future ledger relocation needs an explicit verified continuity procedure.

The new library preserves the three original published editions and original reviews, while the acquired Imami batch remains private staging. Hilali-Khan display is held pending an explicit provider check. Owner-created new Shiapedia backups should include the new staging evidence through the existing storage-aware backup command. [Recovery](RESTORE.md), [conversion evidence](CONVERSION.md).
