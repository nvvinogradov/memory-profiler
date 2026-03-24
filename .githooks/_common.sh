#!/usr/bin/env sh
set -eu

repo_root() {
  git rev-parse --show-toplevel
}

require_command() {
  if ! command -v "$1" >/dev/null 2>&1; then
    echo "Required command not found: $1" >&2
    exit 1
  fi
}