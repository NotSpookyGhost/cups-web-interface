#!/bin/bash
set -euo pipefail
[[ "$(uname -s)" == Darwin ]] || { echo "Build on macOS with Xcode Command Line Tools." >&2; exit 1; }
here="$(cd "$(dirname "$0")" && pwd)"
root="$(cd "$here/../.." && pwd)"
out="${1:-"$root/dist"}"
mkdir -p "$out"
stage="$(mktemp -d)"
trap 'rm -rf "$stage"' EXIT
app="$stage/payload/CUPS Web UI.app"
mkdir -p "$app/Contents/MacOS" "$app/Contents/Resources"
# Pin the exact upstream universal server used for the first USB test.
rev=0cb42ce5580216c5dd3a53980e8565936a7d6dc2
binary="$app/Contents/MacOS/cups-webui"
/usr/bin/curl --fail --silent --show-error --location --proto '=https' \
  "https://raw.githubusercontent.com/PaperCutSoftware/cups-web-interface/$rev/bin/cups-webui" -o "$binary"
printf '%s  %s\n' '4ca7104596c154ce83e7e23f3b7b3dca8fcea6b9cc22ce834db9783b146cfd84' "$binary" | /usr/bin/shasum -a 256 -c
chmod 0755 "$binary"
cp "$root/LICENSE" "$root/THIRD_PARTY_NOTICES.md" "$app/Contents/Resources/"
cp "$here/Info.plist" "$app/Contents/"
/usr/bin/plutil -lint "$app/Contents/Info.plist"
for arch in arm64 x86_64; do
  /usr/bin/xcrun swiftc -swift-version 5 -target "$arch-apple-macos14.0" -O \
    "$here/Launcher.swift" -o "$stage/launcher-$arch"
done
/usr/bin/lipo -create "$stage/launcher-arm64" "$stage/launcher-x86_64" \
  -output "$app/Contents/MacOS/CUPSWebUILauncher"
/usr/bin/codesign --force --sign - "$app"
pkg="$out/CUPS-Web-UI-1.0.1-USB-Test-Unsigned.pkg"
# No installer scripts, login agent, or elevated server.
/usr/bin/pkgbuild --root "$stage/payload" --install-location /Applications \
  --identifier app.bytedev.cups-webui.field-test --version 1.0.1 "$pkg"
/usr/sbin/pkgutil --payload-files "$pkg"
printf '\nBuilt: %s\n' "$pkg"
