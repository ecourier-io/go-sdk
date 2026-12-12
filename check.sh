#!/bin/sh
set -eu

if [ -n "$(gofmt -l .)" ]; then
    gofmt -l .
    exit 1
fi

tools_file="$PWD/internal/devtools/go.mod"
lint() {
    go vet ./...
    go tool -modfile="$tools_file" staticcheck ./...
    go tool -modfile="$tools_file" revive -config "$config_file" ./...
}
config_file="$PWD/revive.toml"
lint
go tool -modfile="$tools_file" gocyclo -over 10 .
go test ./...

# Keep paths supplied by the contributor relative to the repository root.
case "${CONFORMANCE_DIR:-}" in
    ""|/*) ;;
    *) export CONFORMANCE_DIR="$PWD/$CONFORMANCE_DIR" ;;
esac
case "${CONFORMANCE_LOCK:-}" in
    ""|/*) ;;
    *) export CONFORMANCE_LOCK="$PWD/$CONFORMANCE_LOCK" ;;
esac
cd internal/checks
lint
go test -count=1 -v ./...
