#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
BIN_DIR="${HOME}/.local/bin"

cd "${ROOT_DIR}"
go fmt ./...
go build -o ironclaw .

mkdir -p "${BIN_DIR}"
install -m 0755 ironclaw "${BIN_DIR}/ironclaw"

echo "Installed IronClaw to ${BIN_DIR}/ironclaw"
echo "If needed, add this to your shell profile:"
echo "  export PATH=\"${BIN_DIR}:\$PATH\""

