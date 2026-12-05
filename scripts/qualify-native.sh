#!/bin/sh
# Shiapedia - Developed by lex0de (lex0de@tuta.com)
# shiapedia/scripts/qualify-native.sh

set -eu
umask 077
cd "$(dirname "$0")/.."

case "${1:-}" in
	"") mode=full ;;
	--skip-race) mode=skip-race ;;
	--smoke-only) mode=smoke ;;
	*) printf 'Usage: %s [--skip-race | --smoke-only]\n' "$0" >&2; exit 2 ;;
esac
[ "$#" -le 1 ] || exit 2

export GOTOOLCHAIN=go1.27.4 GOPROXY=off
unset GOOS GOARCH GOFLAGS
native_os=$(go env GOHOSTOS)
native_arch=$(go env GOHOSTARCH)
case "$native_os/$(uname -s)/$native_arch" in
	linux/Linux/amd64|linux/Linux/arm64|freebsd/FreeBSD/amd64|freebsd/FreeBSD/arm64) ;;
	*) printf 'Unsupported native environment: %s/%s\n' "$native_os" "$native_arch" >&2; exit 1 ;;
esac
case "$(go version)" in
	"go version go1.27.4 $native_os/$native_arch") ;;
	*) printf 'Native Go 1.27.4 is required. Observed %s\n' "$(go version)" >&2; exit 1 ;;
esac

trial=$(mktemp -d "${TMPDIR:-/tmp}/shiapedia-native.XXXXXXXX")
log="$trial/qualification.log"
printf 'Private qualification directory: %s\n' "$trial"
finish_qualification() {
	qualification_exit=$?
	trap - 0
	printf 'Qualification logs: %s\n' "$log" >&2
	if [ "$qualification_exit" -ne 0 ] && [ -f "$log" ]; then
		printf 'Last synthetic qualification diagnostics:\n' >&2
		tail -n 80 "$log" >&2
	fi
	exit "$qualification_exit"
}
trap finish_qualification 0
{
	printf 'Native mode: %s\n' "$mode"
	uname -a
	date -u
	go version
	git rev-parse HEAD
	git status --short
	go list -mod=readonly -m all
	if [ "$native_os" = freebsd ]; then
		df -T "$trial"
	else
		df -PT "$trial"
	fi
	go mod verify
	CGO_ENABLED=0 go build -mod=readonly -trimpath -o "$trial/shiapedia" ./cmd/shiapedia
	CGO_ENABLED=0 go build -mod=readonly -trimpath -o "$trial/bench-http" ./scripts
	go version -m "$trial/shiapedia"
	wc -c "$trial/shiapedia"
	if [ "$native_os" = freebsd ]; then
		sha256 "$trial/shiapedia"
	else
		sha256sum "$trial/shiapedia"
	fi

	if [ "$mode" != smoke ]; then
		test -z "$(gofmt -l cmd internal sources scripts)"
		go vet ./...
		CGO_ENABLED=0 go test -count=1 -timeout 15m ./...
	else
		printf 'Full native suite and vet skipped by --smoke-only.\n'
	fi
	CGO_ENABLED=0 go test -count=1 -v -timeout 8m ./internal/qualification
	CGO_ENABLED=0 go test -count=1 -v -timeout 8m ./internal/store -run '^(TestOperations|TestNativeFileGuards)'
	if [ "$mode" = full ]; then
		case "$native_os/$native_arch" in
			linux/amd64|linux/arm64|freebsd/amd64)
				compiler=$(go env CC)
				compiler=${compiler%% *}
				if command -v "$compiler" >/dev/null 2>&1; then
					CGO_ENABLED=1 go test -race -count=1 -timeout 35m ./...
				else
					printf 'Race skipped: configured C compiler %s unavailable.\n' "$compiler"
				fi
				;;
			*) printf 'Race skipped: Go race instrumentation unavailable on %s/%s.\n' "$native_os" "$native_arch" ;;
		esac
	else
		printf 'Race skipped by selected script mode.\n'
	fi

	shiapedia="$trial/shiapedia"
	export SHIAPEDIA_DATA_DIR="$trial/library"
	"$shiapedia" migrate --timeout 2m
	"$shiapedia" dev book-fixtures --data-dir "$SHIAPEDIA_DATA_DIR" --confirm-synthetic --timeout 2m
	"$shiapedia" maintenance adopt --actor "Synthetic native qualification" --confirm library --timeout 2m
	"$shiapedia" backup --output "$trial/before-withdrawal" --timeout 2m
	ledger="$trial/library.operations"
	"$shiapedia" maintenance ledger > "$trial/synthetic-genesis.txt"
	genesis=$(sed -n 's/^Head: //p' "$trial/synthetic-genesis.txt")
	"$shiapedia" backup verify --file "$trial/before-withdrawal" --ledger "$ledger" --head "$genesis" --timeout 2m
	"$shiapedia" sources withdraw --source synthetic-book-en --kind source-correction --retention allow \
		--actor "Synthetic native qualification" --reason "Synthetic restrictive replay test" --confirm synthetic-book-en --timeout 2m
	"$shiapedia" maintenance ledger > "$trial/synthetic-current.txt"
	current=$(sed -n 's/^Head: //p' "$trial/synthetic-current.txt")
	if "$shiapedia" restore --file "$trial/before-withdrawal" --data-dir "$trial/stale" \
		--ledger "$ledger" --head "$genesis" --confirm-synthetic --timeout 2m; then
		printf 'Stale synthetic checkpoint was accepted.\n' >&2
		exit 1
	fi
	test ! -e "$trial/stale"
	"$shiapedia" restore --file "$trial/before-withdrawal" --data-dir "$trial/restored" \
		--ledger "$ledger" --head "$current" --confirm-synthetic --timeout 2m
	"$shiapedia" maintenance recover --data-dir "$trial/restored" --head "$current" --timeout 2m
	"$shiapedia" verify --data-dir "$trial/restored" --timeout 2m
	"$shiapedia" index verify --data-dir "$trial/restored" --timeout 2m
	"$shiapedia" library status --data-dir "$trial/restored" --timeout 2m
	"$trial/bench-http" --smoke --binary "$shiapedia" --data-dir "$trial/restored" --port "${SHIAPEDIA_QUALIFY_PORT:-18668}"
	printf 'Selected native qualification checks completed on %s/%s.\n' "$native_os" "$native_arch"
} > "$log" 2>&1
