# Engineering qualification

Use [current validation](VALIDATION.md) for executed Shiapedia results, [performance](PERFORMANCE.md) for measured workloads and [release readiness](RELEASE-READINESS.md) for remaining gates. The earlier M0 through M7a records are preserved unchanged in [legacy-salafipedia](legacy-salafipedia/README.md); they are historical evidence, not new execution claims.

Run from the checkout with Go 1.27.4:

```sh
test -z "$(gofmt -l cmd internal sources scripts tools)"
CGO_ENABLED=0 go test -mod=readonly -count=1 -timeout 15m ./...
go vet ./...
go mod verify
CGO_ENABLED=1 go test -mod=readonly -race -count=1 -timeout 35m ./...
go run golang.org/x/vuln/cmd/govulncheck@v1.10.0 -test ./...
./scripts/qualify-native.sh --smoke-only
```

The race build requires a supported platform and existing C compiler. It is separate from CGO-free production. The synthetic native script neither opens production nor contacts religious providers. Browser testing requires actual rendering; HTTP tests alone do not establish typography, zoom, focus or print layout. [Native FreeBSD procedure](FREEBSD-QUALIFICATION.md).
