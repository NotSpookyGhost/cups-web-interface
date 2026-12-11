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
# Build the web UI into the server from this checkout.
(cd "$root/web" && npm ci && npm run build)
binary="$app/Contents/MacOS/cups-webui"
for arch in arm64 amd64; do
  (cd "$root" && CGO_ENABLED=0 GOOS=darwin GOARCH="$arch" \
    go build -trimpath -ldflags="-s -w" -o "$stage/server-$arch" ./cmd/cups-webui)
done
/usr/bin/lipo -create "$stage/server-arm64" "$stage/server-amd64" -output "$binary"
chmod 0755 "$binary"
cp "$root/LICENSE" "$root/THIRD_PARTY_NOTICES.md" "$here/AppIcon.icns" "$app/Contents/Resources/"
cp "$here/Info.plist" "$app/Contents/"
/usr/bin/plutil -lint "$app/Contents/Info.plist"
for arch in arm64 x86_64; do
  /usr/bin/xcrun clang -target "$arch-apple-macos14.0" -O2 -fblocks \
    "$here/Launcher.c" -o "$stage/launcher-$arch"
done
/usr/bin/lipo -create "$stage/launcher-arm64" "$stage/launcher-x86_64" \
  -output "$app/Contents/MacOS/CUPSWebUILauncher"
/usr/bin/codesign --force --sign - "$app"
pkg="$out/CUPS-Web-UI-1.0.7-Printer-Outline-Test-Unsigned.pkg"
# One interactive launch, never a login agent or elevated server.
mkdir -p "$stage/scripts"
cp "$here/postinstall" "$stage/scripts/"
chmod 0755 "$stage/scripts/postinstall"
/usr/bin/pkgbuild --root "$stage/payload" --scripts "$stage/scripts" --install-location /Applications \
  --identifier app.bytedev.cups-webui.field-test --version 1.0.7 "$pkg"
/usr/sbin/pkgutil --payload-files "$pkg"
printf '\nBuilt: %s\n' "$pkg"
