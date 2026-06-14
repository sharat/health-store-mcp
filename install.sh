#!/usr/bin/env bash
set -euo pipefail

REPO="sarat/health-store-mcp"
DEFAULT_INSTALL_DIR="${HOME}/.local/bin"
INSTALL_DIR="${INSTALL_DIR:-$DEFAULT_INSTALL_DIR}"

# Detect OS and architecture.
OS=$(uname -s | tr '[:upper:]' '[:lower:]')
ARCH=$(uname -m)
case "$ARCH" in
    x86_64|amd64) ARCH="amd64" ;;
    i386|i686) ARCH="386" ;;
    arm64|aarch64) ARCH="arm64" ;;
    armv7l|armhf) ARCH="arm" ;;
    *) echo "Unsupported architecture: $ARCH" >&2; exit 1 ;;
esac

# Allow VERSION override, otherwise fetch latest release.
if [ -z "${VERSION:-}" ]; then
    VERSION=$(curl -fsSL "https://api.github.com/repos/${REPO}/releases/latest" | grep '"tag_name":' | head -n 1 | sed -E 's/.*"tag_name": "([^"]+)".*/\1/')
    if [ -z "$VERSION" ]; then
        echo "Could not determine latest release. Set VERSION manually, e.g. VERSION=v1.0.0 install.sh" >&2
        exit 1
    fi
fi

# Strip leading 'v' for tarball naming if needed.
ASSET="health-store-mcp_${VERSION#v}_${OS}_${ARCH}.tar.gz"
URL="https://github.com/${REPO}/releases/download/${VERSION}/${ASSET}"

echo "Installing health-store-mcp ${VERSION} for ${OS}/${ARCH}..."
echo "Download URL: ${URL}"

TMP_DIR=$(mktemp -d)
trap 'rm -rf "$TMP_DIR"' EXIT

curl -fsSL "$URL" -o "$TMP_DIR/${ASSET}"
tar -xzf "$TMP_DIR/${ASSET}" -C "$TMP_DIR"

mkdir -p "$INSTALL_DIR"
cp "$TMP_DIR/mcp-server" "$INSTALL_DIR/health-store-mcp"
chmod 755 "$INSTALL_DIR/health-store-mcp"

# Try to print a friendly next-steps message even if shell detection is fuzzy.
SHELL_NAME=$(basename "${SHELL:-sh}")
if [ "$SHELL_NAME" = "zsh" ] && [ -f "${HOME}/.zshrc" ]; then
    CONFIG="${HOME}/.zshrc"
elif [ "$SHELL_NAME" = "bash" ] && [ -f "${HOME}/.bashrc" ]; then
    CONFIG="${HOME}/.bashrc"
else
    CONFIG=""
fi

echo ""
echo "Installed to: ${INSTALL_DIR}/health-store-mcp"
if command -v health-store-mcp >/dev/null 2>&1; then
    echo "health-store-mcp is already on your PATH."
else
    echo "${INSTALL_DIR} is not on your PATH."
    if [ -n "$CONFIG" ]; then
        echo "Add this line to ${CONFIG}:"
        echo "  export PATH=\"${INSTALL_DIR}:\$PATH\""
    else
        echo "Add ${INSTALL_DIR} to your PATH manually."
    fi
fi

echo ""
echo "Next steps:"
echo "  health-store-mcp --help          # show usage"
echo "  just setup                        # create secure SQLite DB and seed data"
echo "  just run-sqlite                   # run the MCP server"
