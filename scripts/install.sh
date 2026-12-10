#!/usr/bin/env bash
# Build and install opencode-ci into a user bin directory.
#
# Usage: scripts/install.sh [DEST_DIR]
# Default destination: ~/.local/bin
set -euo pipefail

dest="${1:-${HOME}/.local/bin}"
root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

mkdir -p "$dest"
( cd "$root" && CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o "$dest/opencode-ci" ./cmd/opencode-ci )

echo "installed $dest/opencode-ci"
"$dest/opencode-ci" version
