#!/usr/bin/env zsh
# Regenerate the project and build it, resolving a simulator that actually
# exists on this machine. Mirrors:
#   xcodegen generate
#   xcodebuild -project Ledger.xcodeproj -scheme Ledger -destination '<sim>' build
set -euo pipefail
cd "$(dirname "$0")/.."
source scripts/_sim.sh

scheme=Ledger
device=''
clean=0

usage() {
  echo "usage: scripts/build.sh [--clean] [--scheme Ledger|LedgerKit|ledger-reflex] [--device NAME]" >&2
  exit 1
}

while (( $# )); do
  case "$1" in
    --clean) clean=1 ;;
    --scheme) scheme="$2"; shift ;;
    --device) device="$2"; shift ;;
    -h|--help) usage ;;
    *) usage ;;
  esac
  shift
done

xcodegen generate

build_args=(-project Ledger.xcodeproj -scheme "$scheme" -configuration Debug -skipPackagePluginValidation)
if [[ "$scheme" == Ledger ]]; then
  resolve_sim "$device" || { echo "no available iPhone simulator. list: xcrun simctl list devices available" >&2; exit 1; }
  echo "simulator: $SIM_NAME ($SIM_UDID)"
  build_args+=(-destination "id=$SIM_UDID")
else
  build_args+=(-destination 'platform=macOS')
fi

if (( clean )); then
  rm -rf ~/Library/Developer/Xcode/DerivedData/Ledger-*
  rm -rf Ledger.xcodeproj/project.xcworkspace/xcshareddata/swiftpm/Package.resolved
  xcodebuild -resolvePackageDependencies -project Ledger.xcodeproj -scheme "$scheme"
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
