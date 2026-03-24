#!/usr/bin/env sh
set -eu

ROOT=$(git rev-parse --show-toplevel)
cd "$ROOT"

printf '%s\n' 'Running go test ./...'
go test ./...

printf '%s\n' 'Running golangci-lint run ./...'
golangci-lint run ./...

printf '%s\n' 'Running govulncheck ./...'
govulncheck ./...