#!/usr/bin/env sh
# One-line installer for agystatus (macOS & Linux)
# Usage: curl -fsSL https://raw.githubusercontent.com/shivanibaskar/agystatus/main/scripts/install.sh | sh
set -eu

REPO="${AGYSTATUS_REPO:-shivanibaskar/agystatus}"
INSTALL_DIR="${AGYSTATUS_INSTALL_DIR:-$HOME/.local/bin}"

OS="$(uname -s | tr '[:upper:]' '[:lower:]')"
ARCH="$(uname -m)"

case "$OS" in
  darwin|linux) ;;
  *)
    echo "Unsupported OS: $OS" >&2
    exit 1
    ;;
esac

case "$ARCH" in
  x86_64|amd64) ARCH="amd64" ;;
  arm64|aarch64) ARCH="arm64" ;;
  *)
    echo "Unsupported architecture: $ARCH" >&2
    exit 1
    ;;
esac

echo "Fetching latest agystatus release for ${OS}/${ARCH}..."
TAG="$(curl -fsSL "https://api.github.com/repos/${REPO}/releases/latest" | sed -n 's/.*"tag_name": *"\([^"]*\)".*/\1/p' | head -n 1)"
if [ -z "$TAG" ]; then
  echo "Could not resolve latest release tag from github.com/${REPO}" >&2
  exit 1
fi

VERSION="${TAG#v}"
ARCHIVE="agystatus_${VERSION}_${OS}_${ARCH}.tar.gz"
URL="https://github.com/${REPO}/releases/download/${TAG}/${ARCHIVE}"

TMPDIR="$(mktemp -d)"
trap 'rm -rf "$TMPDIR"' EXIT

curl -fsSL "$URL" -o "${TMPDIR}/${ARCHIVE}"
tar -C "$TMPDIR" -xzf "${TMPDIR}/${ARCHIVE}"

mkdir -p "$INSTALL_DIR"
install -m 0755 "${TMPDIR}/agystatus" "${INSTALL_DIR}/agystatus"

echo "✓ Installed agystatus ${TAG} to ${INSTALL_DIR}/agystatus"
case ":$PATH:" in
  *":${INSTALL_DIR}:"*) ;;
  *)
    echo "Add ${INSTALL_DIR} to your PATH:"
    echo "  export PATH=\"${INSTALL_DIR}:\$PATH\""
    ;;
esac
echo ""
echo "Next step: run \`agystatus init\` (or \`agystatus\` for the live TUI)."
