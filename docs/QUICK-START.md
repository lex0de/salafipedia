# Operator quick start

## Build and select the existing library

From the repository root, with Go 1.27.4 installed:

```sh
CGO_ENABLED=0 go build -trimpath -o bin/salafipedia ./cmd/salafipedia
export SALAFIPEDIA_DATA_DIR="$HOME/.local/share/salafipedia-production"
./bin/salafipedia library status --timeout 30s
```

The first line of each human-readable administration command identifies the selected library. The application still uses its existing default path if neither this environment variable nor `--data-dir` is supplied. Keep the existing production directory. Stop its server before migration, import, preview, approval, transfer or publication. From this version, the installed schema remains 006 and the embedded registry is revision 7.

```sh
./bin/salafipedia migrate --timeout 2m
./bin/salafipedia library status --timeout 30s
```

Only for a brand-new production installation, use `./bin/salafipedia library init --data-dir "$HOME/.local/share/salafipedia-production" --timeout 2m`. It reports an error if that path already exists.

## Review and publish

```sh
./bin/salafipedia review --timeout 2m
```

Choose the number or source ID shown by the queue. Choose `inspect` to read a record or `approve` to see the edition evidence and warnings. Approval requires the actual reviewer's name, `reviewed` to attest that the editorial review was done and `authorize` to authorize the edition for publication. If you did not perform the required review, exit or decline. The application binds the displayed report itself.

Once an approval exists, `./bin/salafipedia review publish --timeout 2m` lists approved runs. Select the edition and review its planned activation and prerequisites. Type `publish` only when it should become the active edition. Approval and activation are separate actions.

## Bring the already reviewed Wasitiyyah into production

The production copy already has the exact artifact staged. The archived publication supplies the original review. With both libraries stopped, run:

```sh
./bin/salafipedia library transfer-review \
	--from "$HOME/.local/share/salafipedia-m4a-review/review-library" \
	--source openiti-wasitiyyah-jk000359 --timeout 2m
./bin/salafipedia review publish --source openiti-wasitiyyah-jk000359 --timeout 2m
```

Verify that the command reports matching content and shows the destination report. If you choose to rely on the verified prior review, enter your name as the operator authorizing reuse and type `reuse`. The original reviewer remains credited in the private evidence. Type `publish` in the second command when ready to activate the edition in production. See [production preservation and recovery](PRODUCTION-LIBRARY.md).

## Inspect or import a retained Quran artifact

Both Quran editions already have production approvals and publications. Use the existing runs for inspection:

```sh
./bin/salafipedia review show --source tanzil-uthmani-hafs --timeout 30s
./bin/salafipedia review inspect --source tanzil-uthmani-hafs --record 95:1 --timeout 30s
./bin/salafipedia review inspect --source tanzil-uthmani-hafs --record 97:1 --timeout 30s
./bin/salafipedia review show --source quranenc-hilali-khan --timeout 30s
./bin/salafipedia review inspect --source quranenc-hilali-khan --record 1:2 --timeout 30s
```

For a different verified library that is missing either exact artifact, the following commands can reuse the originals. In the current production library they return the existing runs. No network request is needed.

```sh
./bin/salafipedia library import-artifact \
	--from "$HOME/.local/share/salafipedia-m2-review-20261130" \
	--source tanzil-uthmani-hafs --timeout 2m
./bin/salafipedia library import-artifact \
	--from "$HOME/.local/share/salafipedia-m2-review-20261130" \
	--source quranenc-hilali-khan --timeout 2m
```

## Check for updates and serve

Run the QuranEnc check before the recorded expiry or when status reports that a fresh check is required:

```sh
./bin/salafipedia sources refresh --source quranenc-hilali-khan --online --timeout 2m
./bin/salafipedia library status --timeout 30s
./bin/salafipedia verify --timeout 2m
./bin/salafipedia serve
```

Open [Salafipedia on localhost](http://127.0.0.1:8080/). The provider check is an explicit request. A changed version blocks the old release under the safeguard. To update the edition, qualify the new exact version and artifact under its terms, install the reviewed registry with `migrate`, stage the new artifact and complete review and publication again. See the [version update and local-file procedures](INGESTION.md). No step asks for a manually copied report hash in ordinary operation.
