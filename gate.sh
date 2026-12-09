#!/bin/sh
# The gate: formatting, the linters, known vulnerabilities, the tests, and the analyzer on its own source, each with
# no finding.
set -eu
cd "$(dirname "$0")"

diff=$(go tool -modfile=tools.mod golangci-lint fmt --diff)
if [ -n "$diff" ]; then
	printf '%s\n' "$diff"
	echo "gate: golangci-lint fmt --diff printed the diff above" >&2
	exit 1
fi
go tool -modfile=tools.mod golangci-lint run ./...
# govulncheck refuses a known vulnerability in a function the code reaches; it needs the network
go tool -modfile=tools.mod govulncheck ./...
go test -count=1 ./...

bin=$(mktemp -d)
trap 'rm -rf "$bin"' EXIT
go build -o "$bin/globalwrites" ./cmd/globalwrites
go vet -vettool="$bin/globalwrites" ./...
echo "gate: passed"
