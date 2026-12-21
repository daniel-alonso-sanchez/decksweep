#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "${SCRIPT_DIR}/.." && pwd)"

mkdir -p "${PROJECT_ROOT}/bin"

echo "=== Building DeckSweep for Linux (Steam Deck native) ==="
cd "${PROJECT_ROOT}"
go build -ldflags="-s -w" -o "${PROJECT_ROOT}/bin/decksweep" ./cmd/decksweep
echo "Linux binary built: ${PROJECT_ROOT}/bin/decksweep"

if command -v x86_64-w64-mingw32-gcc &>/dev/null; then
  echo "=== Building DeckSweep for Windows (x86_64) ==="
  CGO_ENABLED=1 CC=x86_64-w64-mingw32-gcc GOOS=windows GOARCH=amd64 \
    go build -ldflags="-s -w -H=windowsgui" -o "${PROJECT_ROOT}/bin/decksweep.exe" ./cmd/decksweep
  echo "Windows binary built: ${PROJECT_ROOT}/bin/decksweep.exe"
else
  echo "Note: MinGW GCC not found. Skipping Windows cross-compilation."
  echo "On Windows, run: go build -ldflags='-H=windowsgui' -o bin/decksweep.exe ./cmd/decksweep"
fi

echo "=== Build Complete ==="
