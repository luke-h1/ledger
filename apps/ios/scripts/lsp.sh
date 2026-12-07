#!/usr/bin/env zsh
# Regenerates Ledger.xcodeproj and buildServer.json so SourceKit-LSP can
# resolve the Ledger app target. Run after any change to project.yml.
set -euo pipefail
cd "$(dirname "$0")/.."

if ! xcrun --find sourcekit-lsp >/dev/null 2>&1; then
  echo "xcode-select points at a missing Xcode. Run:" >&2
  echo "  sudo xcode-select -s /Applications/Xcode.app" >&2
  exit 1
fi

xcodegen generate
xcode-build-server config -project Ledger.xcodeproj -scheme Ledger
