#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"
DOCS_DIR="$ROOT_DIR/docs/packages"

mkdir -p "$DOCS_DIR"

gomarkdoc --output "$DOCS_DIR/demo.md" "./internal/demo"
gomarkdoc --output "$DOCS_DIR/version.md" "./internal/version"
