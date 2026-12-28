#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
APP="${1:-$ROOT/bin/task-app.app}"
WIDGET_DIR="$ROOT/macos/widget"
APPEX="$APP/Contents/PlugIns/TaskAppWidget.appex"
SDK="$(xcrun --sdk macosx --show-sdk-path)"
IDENTITY="${TASK_APP_SIGN_IDENTITY:-}"
if [[ -z "$IDENTITY" ]]; then
  IDENTITY="$(security find-identity -v -p codesigning | awk -F'"' '/Apple Development/{print $2; exit}')"
fi
IDENTITY="${IDENTITY:--}"

mkdir -p "$APPEX/Contents/MacOS"
cp "$WIDGET_DIR/Info.plist" "$APPEX/Contents/Info.plist"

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

codesign --force --sign "$IDENTITY" --entitlements "$WIDGET_DIR/widget.entitlements" "$APPEX"
codesign --force --sign "$IDENTITY" "$APP/Contents/MacOS/reload-widget"
if [[ "$IDENTITY" != "-" ]]; then
  codesign --force --sign "$IDENTITY" --entitlements "$WIDGET_DIR/app.entitlements" "$APP"
else
  codesign --force --sign - "$APP"
fi
