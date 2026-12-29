#!/bin/sh
# Builds dist/InkframeStudio-x86_64.AppImage on Linux (x86_64).
# Needs: Go 1.24+, Node 22.16+ (for npm), gtk4-devel, webkitgtk6.0-devel, curl, xz, ImageMagick (magick).
set -eu
cd "$(dirname "$0")"
NODE_VERSION=${NODE_VERSION:-24.24.0}
B=linux-build
APPDIR=$B/AppDir
TOOLS=$B/tools
OUT=../dist/InkframeStudio-x86_64.AppImage
# The AppImage tools run without FUSE when this is set.
export APPIMAGE_EXTRACT_AND_RUN=1

rm -rf "$APPDIR" && mkdir -p "$B" "$TOOLS" "$APPDIR/usr/bin" "$APPDIR/usr/share/inkframe/web" ../dist

# 1. The app: UI build, then production dependencies only (same as the Windows payload).
(cd .. && npm ci --no-audit --no-fund && npm run build)
rm -rf "$B/stage" && mkdir -p "$B/stage"
cp ../package.json ../package-lock.json "$B/stage/"
(cd "$B/stage" && npm ci --omit=dev --no-audit --no-fund)

# 2. Node runtime for Linux, checked against nodejs.org's SHASUMS.
NODE_DIR=$B/node-v$NODE_VERSION-linux-x64
if [ ! -x "$NODE_DIR/bin/node" ]; then
  F=node-v$NODE_VERSION-linux-x64.tar.xz
  curl -fsSL "https://nodejs.org/dist/v$NODE_VERSION/SHASUMS256.txt" -o "$B/SHASUMS256.txt"
  curl -fsSL "https://nodejs.org/dist/v$NODE_VERSION/$F" -o "$B/$F"
  (cd "$B" && grep " $F\$" SHASUMS256.txt | sha256sum -c -)
  tar -xJf "$B/$F" -C "$B"
fi

# 3. The shell: GTK 4 window with WebKitGTK 6, built with cgo.
CGO_ENABLED=1 go build -trimpath -ldflags="-s -w" -o "$APPDIR/usr/bin/inkframe-studio" .

# 4. The app folder, laid out as the server expects: server/, shared/, web/dist/, node_modules/.
cp -r ../server ../shared "$APPDIR/usr/share/inkframe/"
cp -r ../web/dist "$APPDIR/usr/share/inkframe/web/dist"
cp -r "$B/stage/node_modules" "$APPDIR/usr/share/inkframe/"
cp ../package.json "$APPDIR/usr/share/inkframe/"
find "$APPDIR/usr/share/inkframe" -name '*.map' -delete
cp "$NODE_DIR/bin/node" "$APPDIR/usr/bin/node"

# 5. Desktop entry and icon.
cat > "$B/inkframe-studio.desktop" <<'EOF'
[Desktop Entry]
Type=Application
Name=Inkframe Studio
Comment=AI production studio for anime and manga series
Exec=inkframe-studio
Icon=inkframe-studio
Categories=Graphics;
Terminal=false
EOF
magick -background none ../web/public/logo.svg -resize 256x256 "$B/inkframe-studio.png"

# 6. Tools: linuxdeploy (with its GTK plugin) and appimagetool.
fetch() { [ -f "$2" ] || curl -fsSL "$1" -o "$2"; chmod +x "$2"; }
fetch https://github.com/linuxdeploy/linuxdeploy/releases/download/continuous/linuxdeploy-x86_64.AppImage "$TOOLS/linuxdeploy-x86_64.AppImage"
fetch https://raw.githubusercontent.com/linuxdeploy/linuxdeploy-plugin-gtk/master/linuxdeploy-plugin-gtk.sh "$TOOLS/linuxdeploy-plugin-gtk.sh"
fetch https://github.com/AppImage/appimagetool/releases/download/continuous/appimagetool-x86_64.AppImage "$TOOLS/appimagetool-x86_64.AppImage"

# 7. Bundle the libraries. The WebKit helper processes are copied next to the shell, which finds them there.
WK=/usr/libexec/webkitgtk-6.0
PATH="$PWD/$TOOLS:$PATH" DEPLOY_GTK_VERSION=4 NO_STRIP=1 "$TOOLS/linuxdeploy-x86_64.AppImage" --appdir "$APPDIR" \
  -e "$APPDIR/usr/bin/inkframe-studio" \
  -e "$APPDIR/usr/bin/node" \
  -e "$WK/WebKitWebProcess" -e "$WK/WebKitNetworkProcess" -e "$WK/WebKitGPUProcess" \
  -d "$B/inkframe-studio.desktop" -i "$B/inkframe-studio.png" \
  --plugin gtk

# 8. Pack it.
ARCH=x86_64 "$TOOLS/appimagetool-x86_64.AppImage" "$APPDIR" "$OUT"
echo "Built $OUT"
