#!/usr/bin/env zsh
# Build, install and launch the Ledger app on an iOS Simulator, then keep it
# live. Default mode rebuilds and relaunches on every save (no extra tools).
# With InjectionIII installed and pointed at this repo, edits inject into the
# running app with state preserved, no relaunch.
set -euo pipefail
cd "$(dirname "$0")/.."
source scripts/_sim.sh

scheme=Ledger
device=''
mode=reload

usage() {
  cat >&2 <<'USAGE'
usage: scripts/run.sh [--device NAME] [--once] [--reload] [--inject]
  --device NAME   simulator device name (default: iPhone 18 Pro)
  --once          build, install, launch, then exit (no watching)
  --reload        rebuild + relaunch on every saved .swift (default)
  --inject        state-preserving hot reload via InjectionIII (must be installed)
USAGE
  exit 1
}

while (( $# )); do
  case "$1" in
    --device) device="$2"; shift ;;
    --once) mode=once ;;
    --reload) mode=reload ;;
    --inject) mode=inject ;;
    -h|--help) usage ;;
    *) usage ;;
  esac
  shift
done

resolve_sim "$device" || { echo "no available iPhone simulator. list: xcrun simctl list devices available" >&2; exit 1; }
udid=$SIM_UDID
echo "simulator: $SIM_NAME ($udid)"

build() {
  xcodegen generate >/dev/null
  local log; log=$(mktemp -t ledger-run)
  if command -v xcbeautify >/dev/null 2>&1; then
    xcodebuild -project Ledger.xcodeproj -scheme "$scheme" -configuration Debug -skipPackagePluginValidation \
      -destination "id=$udid" build | tee "$log" | xcbeautify
  else
    xcodebuild -project Ledger.xcodeproj -scheme "$scheme" -configuration Debug -skipPackagePluginValidation \
      -destination "id=$udid" build | tee "$log"
  fi
  command -v xcode-build-server >/dev/null 2>&1 && xcode-build-server parse -a -o .compile "$log" || true
  rm -f "$log"
}

product() {
  local s; s=$(xcodebuild -project Ledger.xcodeproj -scheme "$scheme" -configuration Debug -skipPackagePluginValidation \
    -destination "id=$udid" -showBuildSettings 2>/dev/null)
  local dir name
  dir=$(echo "$s" | awk -F' = ' '/ BUILT_PRODUCTS_DIR = /{print $2; exit}')
  name=$(echo "$s" | awk -F' = ' '/ FULL_PRODUCT_NAME = /{print $2; exit}')
  bundle_id=$(echo "$s" | awk -F' = ' '/ PRODUCT_BUNDLE_IDENTIFIER = /{print $2; exit}')
  app="$dir/$name"
}

launch() {
  xcrun simctl boot "$udid" 2>/dev/null || true
  xcrun simctl bootstatus "$udid" >/dev/null 2>&1 || true
  open -a Simulator --args -CurrentDeviceUDID "$udid"
  xcrun simctl install "$udid" "$app"
  xcrun simctl launch --terminate-running-process "$udid" "$bundle_id" >/dev/null
  echo "launched $bundle_id on $SIM_NAME"
}

build
product
launch

case "$mode" in
  once)
    exit 0
    ;;
  inject)
    if [[ -d /Applications/InjectionIII.app ]]; then
      open -a InjectionIII
      echo "InjectionIII open. In its menu choose 'Select Directory' -> $PWD once."
      echo "Save a .swift file to inject. State is preserved; no relaunch."
    else
      echo "InjectionIII not installed. Install with: brew install --cask injectioniii" >&2
      echo "Falling back to --reload." >&2
      mode=reload
    fi
    [[ "$mode" == inject ]] && { echo "Ctrl-C to stop."; while :; do sleep 3600; done; }
    ;;
esac

echo "watching for .swift changes (ctrl-C to stop)..."
stamp=$(mktemp -t ledger-run-stamp); : >"$stamp"
while :; do
  sleep 1
  changed=$(find Ledger Packages/LedgerKit/Sources -name '*.swift' -newer "$stamp" -print -quit 2>/dev/null)
  if [[ -n "$changed" ]]; then
    : >"$stamp"
    echo "change detected, rebuilding..."
    if build; then product; launch; else echo "build failed, waiting for next save" >&2; fi
  fi
done
