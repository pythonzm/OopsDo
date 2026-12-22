#!/usr/bin/env bash
set -euo pipefail

VERSION="${1:-0.2.5}"
VERSION="${VERSION#v}"
VERSION="${VERSION#V}"

OUT_DIR="build/darwin"
APP_BUNDLE="${OUT_DIR}/PinTodo.app"
DMG_STAGING="${OUT_DIR}/dmg-staging"
DMG_OUT="${OUT_DIR}/PinTodo-${VERSION}-darwin-universal.dmg"

rm -rf "${OUT_DIR}"
mkdir -p "${APP_BUNDLE}/Contents/MacOS" "${APP_BUNDLE}/Contents/Resources"

LDFLAGS="-w -s -X pintodo/internal/updater.CurrentVersion=${VERSION}"

echo "==> 1/4 Building macOS arm64 binary..."
CGO_ENABLED=1 GOOS=darwin GOARCH=arm64 \
  CGO_CFLAGS="-mmacosx-version-min=12.0" \
  CGO_LDFLAGS="-mmacosx-version-min=12.0 -framework UniformTypeIdentifiers" \
  go build -tags desktop,production -ldflags "${LDFLAGS}" -o "${OUT_DIR}/PinTodo-arm64" .

echo "==> 2/4 Building macOS amd64 binary..."
CGO_ENABLED=1 GOOS=darwin GOARCH=amd64 \
  CGO_CFLAGS="-mmacosx-version-min=12.0" \
  CGO_LDFLAGS="-mmacosx-version-min=12.0 -framework UniformTypeIdentifiers" \
  go build -tags desktop,production -ldflags "${LDFLAGS}" -o "${OUT_DIR}/PinTodo-amd64" .

echo "==> 3/4 Creating Universal Binary, AppIcon.icns, and .app bundle..."
lipo -create -output "${APP_BUNDLE}/Contents/MacOS/PinTodo" \
  "${OUT_DIR}/PinTodo-arm64" \
  "${OUT_DIR}/PinTodo-amd64"
chmod +x "${APP_BUNDLE}/Contents/MacOS/PinTodo"
rm -f "${OUT_DIR}/PinTodo-arm64" "${OUT_DIR}/PinTodo-amd64"

# Generate AppIcon.icns from build/appicon.png using native macOS sips + iconutil
ICONSET="${OUT_DIR}/AppIcon.iconset"
mkdir -p "${ICONSET}"
for sz in 16 32 128 256 512; do
  sips -z "${sz}" "${sz}" build/appicon.png --out "${ICONSET}/icon_${sz}x${sz}.png" >/dev/null
  sz2=$((sz * 2))
  sips -z "${sz2}" "${sz2}" build/appicon.png --out "${ICONSET}/icon_${sz}x${sz}@2x.png" >/dev/null
done
iconutil -c icns "${ICONSET}" -o "${APP_BUNDLE}/Contents/Resources/AppIcon.icns"
rm -rf "${ICONSET}"

sed "s/__APP_VERSION__/${VERSION}/g" packaging/darwin/Info.plist.tmpl > "${APP_BUNDLE}/Contents/Info.plist"

# Ad-hoc sign the bundle so Apple Silicon runs the universal binary cleanly
codesign --force --deep --sign - "${APP_BUNDLE}"

echo "==> 4/4 Packaging ${DMG_OUT}..."
mkdir -p "${DMG_STAGING}"
cp -R "${APP_BUNDLE}" "${DMG_STAGING}/"
ln -s /Applications "${DMG_STAGING}/Applications"

hdiutil create -volname "PinTodo" -srcfolder "${DMG_STAGING}" -ov -format UDZO "${DMG_OUT}"
rm -rf "${DMG_STAGING}"

ls -lh "${DMG_OUT}"
echo "macOS Universal DMG ready: ${DMG_OUT}"
