#!/bin/sh
# The gate: formatting, the linters, the tests, and the analyzer on its own source, each with no finding.
set -eu
cd "$(dirname "$0")"

diff=$(go tool -modfile=tools.mod golangci-lint fmt --diff)
if [ -n "$diff" ]; then
	printf '%s\n' "$diff"
	echo "gate: golangci-lint fmt --diff printed the diff above" >&2
	exit 1
fi
go tool -modfile=tools.mod golangci-lint run ./...
go test -count=1 ./...

bin=$(mktemp -d)
trap 'rm -rf "$bin"' EXIT
go build -o "$bin/globalwrites" ./cmd/globalwrites
go vet -vettool="$bin/globalwrites" ./...
echo "gate: passed"
