#!/usr/bin/env bash
set -euo pipefail

if command -v ironclaw >/dev/null 2>&1; then
  IRONCLAW_CMD="ironclaw"
elif [[ -x "./ironclaw" ]]; then
  IRONCLAW_CMD="./ironclaw"
else
  echo "IronClaw binary not found. Build or install it first:"
  echo "  go build -o ironclaw ."
  echo "  ./scripts/install-local.sh"
  exit 1
fi

if command -v konsole >/dev/null 2>&1; then
  konsole --workdir "${PWD}" -e bash -lc "${IRONCLAW_CMD}; exec bash"
else
  echo "Konsole not found. Running IronClaw in the current terminal."
  exec ${IRONCLAW_CMD}
fi
