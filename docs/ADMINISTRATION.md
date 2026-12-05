# Administration

All commands use the Shiapedia executable and `SHIAPEDIA_` namespace. The default is the new canonical library; old environment variables cannot select Salafipedia implicitly.

```sh
cd "$HOME/Projects/shiapedia"
export SHIAPEDIA_DATA_DIR="$HOME/.local/share/shiapedia-production"
./bin/shiapedia library status
./bin/shiapedia sources manage
./bin/shiapedia review
./bin/shiapedia verify --timeout 5m
./bin/shiapedia admin --listen 127.0.0.1:8091
```

Reading, identity approval, text review and source permission are distinct. Actual named attestations remain bound to exact reports. Digital-fidelity eligibility is constrained by reproducible official-edition evidence; qualified interpretive review remains necessary where specified. No real approval is fabricated by installation, migration, tests or the graphical interface.

Backups, restoration, current ledger checkpoints, release rollback, index maintenance and withdrawal retain the existing safeguards. Source editorial exclusion must never be recorded as fictitious rights withdrawal. Physical purge remains disabled. [Quick start](QUICK-START.md), [conversion](CONVERSION.md), [local administration security](LOCAL-ADMIN.md).

Offline commands default to a five-minute bounded operation deadline. The public reader keeps its two-second query deadline. Explicit `--timeout` takes precedence for either process.
