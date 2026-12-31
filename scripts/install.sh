#!/usr/bin/env sh
set -eu

REPO="${HELPER_TOOLS_REPO:-alex-my/helper-tools}"
INSTALL_DIR="${HELPER_TOOLS_INSTALL_DIR:-$HOME/.local/bin}"
VERSION="${HELPER_TOOLS_VERSION:-}"

if ! command -v curl >/dev/null 2>&1; then
    echo "error: curl is required" >&2
    exit 1
fi

if [ -z "$VERSION" ]; then
    LATEST_URL="$(curl -fsSL -o /dev/null -w '%{url_effective}' "https://github.com/$REPO/releases/latest")"
    VERSION="${LATEST_URL##*/}"
fi
if [ -z "$VERSION" ]; then
    echo "error: could not determine the latest release" >&2
    exit 1
fi

case "$(uname -s)" in
    Linux*) OS=linux ;;
    Darwin*) OS=darwin ;;
    *) echo "error: unsupported operating system" >&2; exit 1 ;;
esac
case "$(uname -m)" in
    x86_64|amd64) ARCH=amd64 ;;
    arm64|aarch64) ARCH=arm64 ;;
    *) echo "error: unsupported CPU architecture: $(uname -m)" >&2; exit 1 ;;
esac

ASSET="helper-tools_${VERSION}_${OS}_${ARCH}.tar.gz"
BASE_URL="https://github.com/$REPO/releases/download/$VERSION"
TMP_DIR="$(mktemp -d 2>/dev/null || mktemp -d -t helper-tools)"
trap 'rm -rf "$TMP_DIR"' EXIT

curl -fsSL "$BASE_URL/$ASSET" -o "$TMP_DIR/$ASSET"
curl -fsSL "$BASE_URL/SHA256SUMS" -o "$TMP_DIR/SHA256SUMS"
EXPECTED="$(awk -v file="$ASSET" '$2 == file { print $1; exit }' "$TMP_DIR/SHA256SUMS")"
if [ -z "$EXPECTED" ]; then
    echo "error: checksum not found for $ASSET" >&2
    exit 1
fi
if command -v sha256sum >/dev/null 2>&1; then
    ACTUAL="$(sha256sum "$TMP_DIR/$ASSET" | awk '{print $1}')"
elif command -v shasum >/dev/null 2>&1; then
    ACTUAL="$(shasum -a 256 "$TMP_DIR/$ASSET" | awk '{print $1}')"
else
    echo "error: sha256sum or shasum is required" >&2
    exit 1
fi
if [ "$EXPECTED" != "$ACTUAL" ]; then
    echo "error: checksum verification failed" >&2
    exit 1
fi

mkdir -p "$INSTALL_DIR"
tar -xzf "$TMP_DIR/$ASSET" -C "$TMP_DIR"
install -m 0755 "$TMP_DIR/h" "$INSTALL_DIR/h"
echo "Installed $INSTALL_DIR/h ($VERSION)"
case ":${PATH:-}:" in
    *:"$INSTALL_DIR":*) ;;
    *) echo "Add this directory to PATH: $INSTALL_DIR" ;;
esac