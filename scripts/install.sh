#!/bin/bash
# Quick installation script for Go-CRUD-API

set -e

VERSION=${1:-"latest"}
INSTALL_DIR=${2:-"/usr/local/bin"}

echo "Go-CRUD-API Installer"
echo "===================="
echo ""

# Detect OS and architecture
OS=$(uname -s | tr '[:upper:]' '[:lower:]')
ARCH=$(uname -m)

case $ARCH in
    x86_64)
        ARCH="amd64"
        ;;
    aarch64|arm64)
        ARCH="arm64"
        ;;
    armv7l)
        ARCH="arm"
        ;;
    *)
        echo "Unsupported architecture: $ARCH"
        exit 1
        ;;
esac

BINARY_NAME="go-crud-api-${OS}-${ARCH}"
if [ "$OS" = "windows" ]; then
    BINARY_NAME="${BINARY_NAME}.exe"
fi

echo "Detected: ${OS}/${ARCH}"
echo "Binary: ${BINARY_NAME}"
echo ""

# Download binary
if [ "$VERSION" = "latest" ]; then
    DOWNLOAD_URL="https://github.com/YOUR_USERNAME/go-crud-api/releases/latest/download/${BINARY_NAME}"
else
    DOWNLOAD_URL="https://github.com/YOUR_USERNAME/go-crud-api/releases/download/${VERSION}/${BINARY_NAME}"
fi

echo "Downloading from: ${DOWNLOAD_URL}"
echo ""

TMP_FILE="/tmp/go-crud-api-${OS}-${ARCH}"

if command -v wget &> /dev/null; then
    wget -q --show-progress -O "${TMP_FILE}" "${DOWNLOAD_URL}"
elif command -v curl &> /dev/null; then
    curl -L -o "${TMP_FILE}" "${DOWNLOAD_URL}"
else
    echo "Error: wget or curl is required"
    exit 1
fi

# Make executable
chmod +x "${TMP_FILE}"

# Install
if [ -w "$INSTALL_DIR" ]; then
    mv "${TMP_FILE}" "${INSTALL_DIR}/go-crud-api"
    echo "✓ Installed to: ${INSTALL_DIR}/go-crud-api"
else
    echo "Installing to ${INSTALL_DIR} (requires sudo)..."
    sudo mv "${TMP_FILE}" "${INSTALL_DIR}/go-crud-api"
    echo "✓ Installed to: ${INSTALL_DIR}/go-crud-api"
fi

# Download config files
echo ""
echo "Downloading configuration files..."

CONFIG_DIR="$HOME/.go-crud-api"
mkdir -p "$CONFIG_DIR"

wget -q -O "${CONFIG_DIR}/config.yaml" "https://raw.githubusercontent.com/YOUR_USERNAME/go-crud-api/main/config.yaml"
wget -q -O "${CONFIG_DIR}/.env.example" "https://raw.githubusercontent.com/YOUR_USERNAME/go-crud-api/main/.env.example"
wget -q -O "${CONFIG_DIR}/cors.txt" "https://raw.githubusercontent.com/YOUR_USERNAME/go-crud-api/main/cors.txt"
wget -q -O "${CONFIG_DIR}/firewall.txt" "https://raw.githubusercontent.com/YOUR_USERNAME/go-crud-api/main/firewall.txt"

if [ ! -f "${CONFIG_DIR}/.env" ]; then
    cp "${CONFIG_DIR}/.env.example" "${CONFIG_DIR}/.env"
fi

echo "✓ Configuration files in: ${CONFIG_DIR}"
echo ""
echo "Installation complete!"
echo ""
echo "Next steps:"
echo "  1. Edit ${CONFIG_DIR}/.env with your database credentials"
echo "  2. Edit ${CONFIG_DIR}/config.yaml if needed"
echo "  3. Run: cd ${CONFIG_DIR} && go-crud-api"
echo ""
echo "Or create a project directory:"
echo "  mkdir my-api && cd my-api"
echo "  cp ${CONFIG_DIR}/{config.yaml,.env.example,cors.txt,firewall.txt} ."
echo "  mv .env.example .env"
echo "  # Edit .env and config.yaml"
echo "  go-crud-api"
echo ""
echo "Documentation: https://github.com/YOUR_USERNAME/go-crud-api"
