#!/usr/bin/env bash
set -euo pipefail

dir="${1:?usage: scripts/xcodegen.sh <app dir>}"
cd "$dir"

xcodegen generate

project=$(basename "$(find . -maxdepth 1 -name '*.xcodeproj' | head -1)")
scheme="${project%.xcodeproj}"

xcodebuild -project "$project" -scheme "$scheme" \
  -destination 'generic/platform=iOS Simulator' \
  build >/dev/null

xcode-build-server config -project "$project" -scheme "$scheme"
echo "ready: open $dir in Zed, or run open $dir/$project"
