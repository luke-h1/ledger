#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."

name="${1:-}"
if [[ ! "$name" =~ ^[A-Z][A-Za-z0-9]*$ ]]; then
  echo "usage: make swiftui-app NAME=<UpperCamelCaseName>" >&2
  exit 1
fi

dir="${APPS_DIR:-apps}/$(tr '[:upper:]' '[:lower:]' <<<"$name")"
if [[ -e "$dir" ]]; then
  echo "$dir already exists" >&2
  exit 1
fi

mkdir -p "$dir/Sources" "$dir/Config" "$dir/Resources/Assets.xcassets/AppIcon.appiconset" "$dir/Resources/Assets.xcassets/AccentColor.colorset"

cat >"$dir/project.yml" <<YAML
name: ${name}
options:
  bundleIdPrefix: dev.ledger
  deploymentTarget:
    iOS: "18.0"
  createIntermediateGroups: true
configFiles:
  Debug: Config/Debug.xcconfig
  Release: Config/Release.xcconfig
settings:
  base:
    SWIFT_VERSION: "6.0"
    MARKETING_VERSION: "0.1.0"
    CURRENT_PROJECT_VERSION: "1"
targets:
  ${name}:
    type: application
    platform: iOS
    sources: [Sources, Resources]
    info:
      path: Sources/Info.plist
      properties:
        LedgerAPIURL: \$(LEDGER_API_URL)
    settings:
      base:
        PRODUCT_BUNDLE_IDENTIFIER: dev.ledger.$(tr '[:upper:]' '[:lower:]' <<<"$name")
        ASSETCATALOG_COMPILER_APPICON_NAME: AppIcon
        ASSETCATALOG_COMPILER_GLOBAL_ACCENT_COLOR_NAME: AccentColor
        GENERATE_INFOPLIST_FILE: YES
        INFOPLIST_KEY_UILaunchScreen_Generation: YES
        INFOPLIST_KEY_UIApplicationSceneManifest_Generation: YES
YAML

cat >"$dir/Config/Shared.xcconfig" <<'XCCONFIG'
// "//" starts a comment in xcconfig, so URLs use "/$()/" to keep the double slash.
#include? "Local.xcconfig"
XCCONFIG

cat >"$dir/Config/Debug.xcconfig" <<'XCCONFIG'
LEDGER_API_URL = http:/$()/localhost:8080

#include "Shared.xcconfig"
XCCONFIG

cat >"$dir/Config/Release.xcconfig" <<'XCCONFIG'
LEDGER_API_URL =

#include "Shared.xcconfig"
XCCONFIG

cat >"$dir/Config/Local.xcconfig.example" <<'XCCONFIG'
// Copy to Local.xcconfig (gitignored) to override values on your machine only.
// For a device on your Wi-Fi, use your Mac's LAN address:
// LEDGER_API_URL = http:/$()/192.168.1.20:8080
XCCONFIG

cat >"$dir/Sources/${name}App.swift" <<SWIFT
import SwiftUI

@main
struct ${name}App: App {
    var body: some Scene {
        WindowGroup {
            ContentView()
        }
    }
}
SWIFT

cat >"$dir/Sources/ContentView.swift" <<'SWIFT'
import SwiftUI

struct ContentView: View {
    var body: some View {
        NavigationStack {
            Text("Hello, ledger")
                .navigationTitle("Ledger")
        }
    }
}

#Preview {
    ContentView()
}
SWIFT

cat >"$dir/Resources/Assets.xcassets/Contents.json" <<'JSON'
{ "info": { "author": "xcode", "version": 1 } }
JSON
cat >"$dir/Resources/Assets.xcassets/AppIcon.appiconset/Contents.json" <<'JSON'
{ "images": [{ "idiom": "universal", "platform": "ios", "size": "1024x1024" }], "info": { "author": "xcode", "version": 1 } }
JSON
cat >"$dir/Resources/Assets.xcassets/AccentColor.colorset/Contents.json" <<'JSON'
{ "colors": [{ "idiom": "universal" }], "info": { "author": "xcode", "version": 1 } }
JSON

cat >"$dir/.gitignore" <<'IGNORE'
*.xcodeproj/
Sources/Info.plist
Config/Local.xcconfig
buildServer.json
.build/
DerivedData/
IGNORE

bash scripts/xcodegen.sh "$dir"
