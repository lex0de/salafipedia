# Qualified dossier review

A source edition's digital-fidelity approval does not validate a research dossier's framing, interpretation or use of evidence. Qualified editorial review must assess actual attribution, the precise question, source context, qualifications, counterpositions, edition differences and missing coverage.

After genuinely preparing the draft described in [authoring](DOSSIER-AUTHORING.md), stop the reader and administrator and select the converted library:

```sh
cd "$HOME/Projects/shiapedia"
export SHIAPEDIA_DATA_DIR="$HOME/.local/share/shiapedia-production"
./bin/shiapedia dossiers show --id imamah-research
./bin/shiapedia dossiers validate --id imamah-research
./bin/shiapedia dossiers submit --id imamah-research
./bin/shiapedia dossiers review --id imamah-research
```

Inspect the exact revision and full permitted source context. Enter the actual qualified reviewer's name and substantive findings. Request changes when attribution, interpretation or coverage is unresolved. The terminal binds the revision digest itself; it does not invent a reviewer, accept unanswered confirmations or treat structural validation as religious review.

Only after an actual successful review and explicit publication decision:

```sh
./bin/shiapedia dossiers publish --id imamah-research
```

Publication requires its own confirmation and rechecks current evidence and permissions. The reader appears under `/research/imamah-research`; historical `/refutations` links remain compatible. A revision, altered quotation boundary, changed relationship or substituted source version requires renewed review. Withdrawal suppresses affected quotations and marks the dependency for review without replacing the original citation.

No real dossier was reviewed or published during conversion. Test-only approvals concern clearly labelled invented synthetic engineering records. [Research](RESEARCH.md), [current validation](VALIDATION.md).
