#!/usr/bin/env bash
set -euo pipefail

APP_NAME="claude-hooks-listener"
APP_DISPLAY_NAME="Claude Hook Listener"
APPDIR="${APP_NAME}.AppDir"
ARCH="x86_64"
OUTPUT="build/linux/${APP_DISPLAY_NAME// /_}-${ARCH}.AppImage"
APPIMAGETOOL="build/tools/appimagetool-${ARCH}.AppImage"
APPIMAGETOOL_URL="https://github.com/AppImage/AppImageKit/releases/download/continuous/appimagetool-${ARCH}.AppImage"

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
PROJECT_ROOT="$(cd "${SCRIPT_DIR}/.." && pwd)"

cd "$PROJECT_ROOT"

echo "==> Building ${APP_DISPLAY_NAME}..."
WAILS="$(go env GOPATH)/bin/wails"
"$WAILS" build -tags webkit2_41

BINARY="build/bin/${APP_NAME}"
if [ ! -f "$BINARY" ]; then
    echo "ERROR: Binary not found at ${BINARY}"
    exit 1
fi

echo "==> Creating AppDir structure..."
rm -rf "$APPDIR"
mkdir -p "${APPDIR}/usr/bin"
mkdir -p "${APPDIR}/usr/lib"
mkdir -p "${APPDIR}/usr/share/applications"
mkdir -p "${APPDIR}/usr/share/icons/hicolor/256x256/apps"

cp "$BINARY" "${APPDIR}/usr/bin/${APP_NAME}"
cp "public/appicon.png" "${APPDIR}/${APP_NAME}.png"
cp "public/appicon.png" "${APPDIR}/usr/share/icons/hicolor/256x256/apps/${APP_NAME}.png"
cp "build/linux/${APP_NAME}.desktop" "${APPDIR}/${APP_NAME}.desktop"
cp "build/linux/${APP_NAME}.desktop" "${APPDIR}/usr/share/applications/${APP_NAME}.desktop"

cat > "${APPDIR}/AppRun" << 'APPRUN'
#!/usr/bin/env bash
SELF="$(readlink -f "$0")"
HERE="${SELF%/*}"
exec "${HERE}/usr/bin/claude-hooks-listener" "$@"
APPRUN
chmod +x "${APPDIR}/AppRun"

echo "==> Downloading appimagetool (if needed)..."
mkdir -p "build/tools"
if [ ! -s "$APPIMAGETOOL" ]; then
    rm -f "$APPIMAGETOOL"
    if command -v curl &> /dev/null; then
        curl -sL "$APPIMAGETOOL_URL" -o "$APPIMAGETOOL"
    elif command -v wget &> /dev/null; then
        wget -q "$APPIMAGETOOL_URL" -O "$APPIMAGETOOL"
    else
        echo "ERROR: curl or wget is required to download appimagetool"
        exit 1
    fi
    if [ ! -s "$APPIMAGETOOL" ]; then
        echo "ERROR: Failed to download appimagetool"
        exit 1
    fi
fi
chmod +x "$APPIMAGETOOL"

echo "==> Building AppImage..."
mkdir -p "$(dirname "$OUTPUT")"
ARCH="$ARCH" APPIMAGETOOL_APP_NAME="${APP_DISPLAY_NAME// /_}" ./"$APPIMAGETOOL" --appimage-extract-and-run "$APPDIR" "$OUTPUT"

rm -rf "$APPDIR"

if [ ! -s "$OUTPUT" ]; then
    echo "ERROR: AppImage was not created at ${OUTPUT}"
    exit 1
fi

echo ""
echo "==> AppImage created: ${OUTPUT}"
echo "    Run it with: ./${OUTPUT}"
