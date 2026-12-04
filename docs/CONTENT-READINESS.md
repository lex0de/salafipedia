# Content admission queue

The converted library preserves all original Quran and Wasitiyyah publication evidence. The five new OpenITI sources are acquired and structurally validated, awaiting qualified exact-artifact review. Source IDs and report hashes are in [SOURCES.md](SOURCES.md); counts and translation gaps are in [COVERAGE.md](COVERAGE.md).

Start with Al-Itiqadat and Al-Tawhid, then Nahj al-Balaghah, the expanded Sahifah and Al-Kafi. Inspect source-specific YAML, removed paratext, original line boundaries and digital markers. Nahj compilation and individual passage attribution remain distinct. Kafi paragraph counts must not become invented hadith numbering. The Sahifah collection must not silently adopt standard prayer numbering.

```sh
cd "$HOME/Projects/shiapedia"
export SHIAPEDIA_DATA_DIR="$HOME/.local/share/shiapedia-production"
./bin/shiapedia sources review-batch
./bin/shiapedia review inspect --source openiti-imami-saduq-itiqadat
./bin/shiapedia review approve --source openiti-imami-saduq-itiqadat
./bin/shiapedia review publish --source openiti-imami-saduq-itiqadat
```

Approval commands require actual human assessment and explicit confirmations; the application does not supply a reviewer name. Repeat independently for each edition. The five source IDs are listed in Quick start. Existing low-level run/report commands remain available for reproducibility, but ordinary review needs no copied hashes.

Priorities are Qarai rights and complete keyed export; an authorized Thaqalayn Arabic/English numbered Al-Kafi export; independent Nahj and Sahifah English editions; Irshad structural/edition comparison; sourced devotional/transliteration editions; Sistani office/publisher permission and exact manuals; and individually qualified Al-Mizan volumes. Persian support exists, but no Persian artifact has been cleared and acquired. No generated translations fill these gaps.

The old transliteration, canonical Sunni hadith, Hisn al-Muslim, Osoul PDFs and M7a review queues remain preserved in their private archives for comparative work. They are not re-downloaded or retrospectively approved. Their inherited rights and integrity blockers are retained in the original manifest specifications and historical documentation. No blanket authorization is inferred for any provider. Physical purge remains unqualified; incompatible retention obligations must block admission.
