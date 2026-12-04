# Shiapedia operator quick start

## Start the converted library

```sh
cd "$HOME/Projects/shiapedia"
export SHIAPEDIA_DATA_DIR="$HOME/.local/share/shiapedia-production"
./bin/shiapedia library status
./bin/shiapedia verify --timeout 5m
./bin/shiapedia serve
```

Open http://127.0.0.1:8080. Stop with Ctrl-C before maintenance. The old Salafipedia directory is preserved; do not rename it, copy database rows or run adoption again.

## Inspect the acquired batch

```sh
./bin/shiapedia sources inventory --language ar
./bin/shiapedia sources review-batch
./bin/shiapedia review
```

Select the edition by its displayed title. Inspect its original artifact, exact report, structural warnings, removed paratext, attribution and relevant source comparisons. Enter your real name only after performing the required review. Confirm both the attestation and publication authorization. Shiapedia binds the displayed report digest automatically.

The five new source IDs are `openiti-imami-al-kafi`, `openiti-imami-nahj-al-balaghah`, `openiti-imami-saduq-itiqadat`, `openiti-imami-saduq-tawhid` and `openiti-imami-sahifa-jamiah`. `review publish --source openiti-imami-saduq-itiqadat` selects a reviewed edition without copying run IDs or hashes. `sources publish-batch` can publish independently approved selections; it never approves them.

## Graphical administration

```sh
./bin/shiapedia admin --listen 127.0.0.1:8091
```

Enter the printed secret at http://127.0.0.1:8091. Use the authenticated source inventory, private previews, acquisition forms and explicit review/publication controls. Close the process when finished. It is a separate service from the read-only website and must not be reverse-proxied publicly.

## Provider verification

The restored Hilali-Khan edition remains published but requires an explicit current provider check before display. This command deliberately contacts QuranEnc:

```sh
./bin/shiapedia sources refresh --source quranenc-hilali-khan --online --timeout 2m
```

The 24-hour window is an application safeguard, not a provider-stated polling interval. Qarai, Shakir and Mir Ahmed Ali/Puya are candidates, not installed translations.

## Back up

Stop the reader and administrator. Choose a new backup destination:

```sh
./bin/shiapedia backup --output "$HOME/.local/share/shiapedia-backups/first-shiapedia-backup" --timeout 5m
./bin/shiapedia backup verify --file "$HOME/.local/share/shiapedia-backups/first-shiapedia-backup" --timeout 5m
./bin/shiapedia maintenance ledger
```

Independently retain the displayed ledger identity, sequence and head. Do not treat a value obtained only from the backup being restored as independent evidence. [Recovery drill](RESTORE.md).
