#!/usr/bin/env sh
set -eu

if ! command -v go >/dev/null 2>&1; then
  echo "Go belum terpasang atau tidak ada di PATH. Pasang Go 1.22+ terlebih dahulu." >&2
  exit 1
fi

SCRIPT_DIR="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)"
cd "$SCRIPT_DIR"
exec go run ./cmd/rupa "$@"
