#!/usr/bin/env bash
set -euo pipefail

APP_NAME="claude-hooks-listener"
APP_DISPLAY_NAME="Claude Hook Listener"
APPDIR="${APP_NAME}.AppDir"
ARCH="x86_64"
OUTPUT="build/linux/${APP_DISPLAY_NAME// /_}-${ARCH}.AppImage"
APPIMAGETOOL="build/tools/appimagetool-${ARCH}.AppImage"
APPIMAGETOOL_URL="https://github.com/AppImage/AppImageKit/releases/download/continuous/${APPIMAGETOOL}"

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
if [ ! -f "$APPIMAGETOOL" ]; then
    if command -v wget &> /dev/null; then
        wget -q "$APPIMAGETOOL_URL" -O "$APPIMAGETOOL"
    elif command -v curl &> /dev/null; then
        curl -sL "$APPIMAGETOOL_URL" -o "$APPIMAGETOOL"
    else
        echo "ERROR: wget or curl is required to download appimagetool"
        exit 1
    fi
    chmod +x "$APPIMAGETOOL"
fi

echo "==> Building AppImage..."
ARCH="$ARCH" ./"$APPIMAGETOOL" "$APPDIR" "$OUTPUT"

rm -rf "$APPDIR"

echo ""
echo "==> AppImage created: ${OUTPUT}"
echo "    Run it with: ./${OUTPUT}"
