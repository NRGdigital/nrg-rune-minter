#!/usr/bin/env bash
set -euo pipefail

REPO="${NRG_REPO:-NRGdigital/nrg-runes-minter}"
INSTALL_DIR="${INSTALL_DIR:-$HOME/.local/bin}"
BIN_NAME="nrg-runes-minter"

ORANGE='\033[38;5;208m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m'

echo -e "${ORANGE}====================================================${NC}"
echo -e "${ORANGE}   NRG RUNES MINTER  |  Linux & WSL CLI Installer   ${NC}"
echo -e "${ORANGE}             NRG Digital / nrg.monster              ${NC}"
echo -e "${ORANGE}====================================================${NC}"

OS="$(uname -s | tr '[:upper:]' '[:lower:]')"
ARCH="$(uname -m)"

if [[ "$OS" != "linux" ]]; then
  echo -e "${RED}Error: This installer targets Linux & Windows WSL (detected: $OS).${NC}"
  echo "For native Windows (unsupported), download the windows-amd64.zip from GitHub Releases."
  exit 1
fi

case "$ARCH" in
  x86_64|amd64) GOARCH="amd64" ;;
  aarch64|arm64) GOARCH="arm64" ;;
  *)
    echo -e "${RED}Unsupported architecture: $ARCH${NC}"
    exit 1
    ;;
esac

echo "[1/4] Fetching latest release metadata from github.com/${REPO}..."
RELEASE_JSON="$(curl -fsSL "https://api.github.com/repos/${REPO}/releases/latest")"
TAG="$(echo "$RELEASE_JSON" | grep -m1 '"tag_name":' | sed -E 's/.*"([^"]+)".*/\1/')"

if [[ -z "$TAG" ]]; then
  echo -e "${RED}Could not determine latest release tag. Build from source with: go build ./cmd/nrg-runes-minter${NC}"
  exit 1
fi

TARBALL="${BIN_NAME}_${TAG}_linux_${GOARCH}.tar.gz"
BASE_URL="https://github.com/${REPO}/releases/download/${TAG}"
TMP_DIR="$(mktemp -d)"
trap 'rm -rf "$TMP_DIR"' EXIT

echo "[2/4] Downloading ${TARBALL} and SHA256SUMS.txt..."
curl -fsSL "${BASE_URL}/${TARBALL}" -o "${TMP_DIR}/${TARBALL}"
curl -fsSL "${BASE_URL}/SHA256SUMS.txt" -o "${TMP_DIR}/SHA256SUMS.txt"

echo "[3/4] Verifying SHA256 checksum..."
(
  cd "$TMP_DIR"
  grep " ${TARBALL}\$" SHA256SUMS.txt | sha256sum -c -
)

echo "[4/4] Installing to ${INSTALL_DIR}/${BIN_NAME}..."
mkdir -p "$INSTALL_DIR"
tar -xzf "${TMP_DIR}/${TARBALL}" -C "$TMP_DIR"
install -m 0755 "${TMP_DIR}/${BIN_NAME}" "${INSTALL_DIR}/${BIN_NAME}"

echo ""
echo -e "${GREEN}Installed ${BIN_NAME} ${TAG} successfully!${NC}"

if ! echo "$PATH" | tr ':' '\n' | grep -qx "$INSTALL_DIR"; then
  echo -e "${YELLOW}Note: Add ${INSTALL_DIR} to your PATH:${NC}"
  echo "  echo 'export PATH="\$HOME/.local/bin:\$PATH"' >> ~/.bashrc && source ~/.bashrc"
fi

echo ""
if command -v tor >/dev/null 2>&1; then
  echo -e "${GREEN}Tor detected on system.${NC} Ensure it is listening on 127.0.0.1:9050 for private broadcasts."
else
  echo -e "${YELLOW}Tip (Optional Tor Privacy on WSL/Ubuntu):${NC}"
  echo "  sudo apt update && sudo apt install -y tor && sudo service tor start"
fi

echo ""
echo "Run the interactive setup wizard & animated dashboard:"
echo -e "  ${ORANGE}${BIN_NAME}${NC}"
echo ""
echo "Donate BTC or Runes: bc1qt0yfse6tx9d2zsnqedsklpwp5dxa742v2eymyd"
