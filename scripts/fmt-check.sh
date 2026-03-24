#!/usr/bin/env sh
set -eu

ROOT=$(git rev-parse --show-toplevel)
cd "$ROOT"

FILES=$(git ls-files '*.go' | xargs gofmt -l)
if [ -n "$FILES" ]; then
  echo "$FILES" >&2
  exit 1
fi