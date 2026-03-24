#!/usr/bin/env sh
set -eu

ROOT=$(git rev-parse --show-toplevel)
cd "$ROOT"

git config core.hooksPath .githooks

echo "Configured Git hooks path: .githooks"