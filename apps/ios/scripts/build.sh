#!/usr/bin/env zsh
set -euo pipefail
cd "$(dirname "$0")/.."

scheme=Ledger
destination='platform=iOS Simulator,name=iPhone 18 Pro'
clean=0

usage() {
  echo "usage: scripts/build.sh [--clean] [--scheme Ledger|LedgerKit|ledger-reflex] [--destination '<xcodebuild destination>']" >&2
  exit 1
}

while (( $# )); do
  case "$1" in
    --clean) clean=1 ;;
    --scheme) scheme="$2"; shift ;;
    --destination) destination="$2"; shift ;;
    *) usage ;;
  esac
  shift
done

xcodegen generate

if (( clean )); then
  rm -rf ~/Library/Developer/Xcode/DerivedData/Ledger-*
  rm -rf Ledger.xcodeproj/project.xcworkspace/xcshareddata/swiftpm/Package.resolved
  xcodebuild -resolvePackageDependencies -project Ledger.xcodeproj -scheme "$scheme"
fi

build_args=(-project Ledger.xcodeproj -scheme "$scheme" -configuration Debug)
if [[ "$scheme" == Ledger ]]; then
  build_args+=(-destination "$destination")
else
  build_args+=(-destination 'platform=macOS')
fi

log=$(mktemp -t ledger-xcodebuild)
trap 'rm -f "$log"' EXIT

if command -v xcbeautify >/dev/null 2>&1; then
  xcodebuild "${build_args[@]}" build | tee "$log" | xcbeautify
else
  xcodebuild "${build_args[@]}" build | tee "$log"
fi

if [[ "$scheme" == Ledger ]] && command -v xcode-build-server >/dev/null 2>&1; then
  xcode-build-server parse -a -o .compile "$log"
fi
