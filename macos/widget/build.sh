#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
APP="${1:-$ROOT/bin/task-app.app}"
WIDGET_DIR="$ROOT/macos/widget"
TEAM_ID="${TASK_APP_TEAM_ID:-}"
IDENTITY="${TASK_APP_SIGN_IDENTITY:-}"

if [[ -z "$TEAM_ID" ]]; then
  echo "task-app: skipping widget; set TASK_APP_TEAM_ID and TASK_APP_SIGN_IDENTITY to enable it" >&2
  exit 0
fi
if [[ -z "$IDENTITY" ]]; then
  IDENTITY="$(security find-identity -v -p codesigning | awk -F'"' '/Apple Development|Developer ID Application/{print $2; exit}')"
fi
if [[ -z "$IDENTITY" || "$IDENTITY" == "-" ]]; then
  echo "task-app: skipping widget; a signing identity is required" >&2
  exit 0
fi
CERT_TEAM="$(security find-certificate -c "$IDENTITY" -p 2>/dev/null | openssl x509 -noout -subject 2>/dev/null | sed -n 's/.*OU=\([^,\/]*\).*/\1/p')"
if [[ -n "$CERT_TEAM" ]]; then
  TEAM_ID="$CERT_TEAM"
fi

SDK="$(xcrun --sdk macosx --show-sdk-path)"
APPEX="$APP/Contents/PlugIns/TaskAppWidget.appex"
GROUP_ID="${TEAM_ID}.group.local.task-app"
ENT_DIR="$(mktemp -d)"
trap 'rm -rf "$ENT_DIR"' EXIT

mkdir -p "$APPEX/Contents/MacOS" "$APP/Contents/Resources"
cp "$WIDGET_DIR/Info.plist" "$APPEX/Contents/Info.plist"
/usr/libexec/PlistBuddy -c "Add :TaskAppGroup string ${GROUP_ID}" "$APPEX/Contents/Info.plist" >/dev/null 2>&1 \
  || /usr/libexec/PlistBuddy -c "Set :TaskAppGroup ${GROUP_ID}" "$APPEX/Contents/Info.plist"
printf '%s\n' "$TEAM_ID" > "$APP/Contents/Resources/team-id"

cat > "$ENT_DIR/app.entitlements" <<EOF
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
    <key>com.apple.security.application-groups</key>
    <array>
        <string>group.local.task-app</string>
        <string>${GROUP_ID}</string>
    </array>
</dict>
</plist>
EOF

cat > "$ENT_DIR/widget.entitlements" <<EOF
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
    <key>com.apple.security.app-sandbox</key>
    <true/>
    <key>com.apple.security.application-groups</key>
    <array>
        <string>group.local.task-app</string>
        <string>${GROUP_ID}</string>
    </array>
</dict>
</plist>
EOF

swiftc \
  -parse-as-library \
  -sdk "$SDK" \
  -target arm64-apple-macosx14.0 \
  -O \
  -framework SwiftUI \
  -framework WidgetKit \
  -Xlinker -e -Xlinker _NSExtensionMain \
  -o "$APPEX/Contents/MacOS/TaskAppWidget" \
  "$WIDGET_DIR/TaskAppWidget.swift"

swiftc \
  -sdk "$SDK" \
  -target arm64-apple-macosx14.0 \
  -O \
  -framework WidgetKit \
  -o "$APP/Contents/MacOS/reload-widget" \
  "$WIDGET_DIR/reload.swift"

codesign --force --sign "$IDENTITY" --entitlements "$ENT_DIR/widget.entitlements" "$APPEX"
codesign --force --sign "$IDENTITY" "$APP/Contents/MacOS/reload-widget"
codesign --force --sign "$IDENTITY" --entitlements "$ENT_DIR/app.entitlements" "$APP"
