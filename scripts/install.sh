#!/usr/bin/env bash
set -euo pipefail

REPO="${NRG_REPO:-NRGdigital/nrg-rune-minter}"
INSTALL_DIR="${INSTALL_DIR:-$HOME/.local/bin}"
BIN_NAME="nrg-rune-minter"
VERSION_PIN="${NRG_VERSION:-}"

ORANGE='\033[38;5;208m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m'

TMP_DIR=""
cleanup() {
  if [[ -n "$TMP_DIR" && -d "$TMP_DIR" ]]; then
    rm -rf "$TMP_DIR"
  fi
}
trap cleanup EXIT

for cmd in curl tar sha256sum install awk mktemp sed grep; do
  if ! command -v "$cmd" >/dev/null 2>&1; then
    echo -e "${RED}Error: Required command '${cmd}' is not installed.${NC}"
    exit 1
  fi
done

echo -e "${ORANGE}====================================================${NC}"
echo -e "${ORANGE}   NRG Rune Minter   |  Linux & WSL CLI Installer   ${NC}"
echo -e "${ORANGE}             NRG Digital / nrg.monster              ${NC}"
echo -e "${ORANGE}====================================================${NC}"

OS="$(uname -s | tr '[:upper:]' '[:lower:]')"
ARCH="$(uname -m)"

if [[ "$OS" != "linux" ]]; then
  echo -e "${RED}Error: This installer targets Linux & Windows WSL (detected: ${OS}).${NC}"
  echo "For native Windows (unsupported), download the Windows amd64 ZIP from GitHub Releases."
  exit 1
fi

case "$ARCH" in
  x86_64|amd64) GOARCH="amd64" ;;
  aarch64|arm64) GOARCH="arm64" ;;
  *)
    echo -e "${RED}Unsupported architecture: ${ARCH}${NC}"
    exit 1
    ;;
esac

if [[ -n "$VERSION_PIN" ]]; then
  TAG="$VERSION_PIN"
  echo "[1/4] Using pinned release version ${TAG} from github.com/${REPO}..."
else
  echo "[1/4] Fetching latest release metadata from github.com/${REPO}..."
  RELEASE_JSON="$(curl -fsSL "https://api.github.com/repos/${REPO}/releases/latest")"
  TAG="$(printf '%s\n' "$RELEASE_JSON" | grep -m1 '"tag_name":' | sed -E 's/.*"([^"]+)".*/\1/')"
fi

if [[ -z "$TAG" || ! "$TAG" =~ ^v[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?$ ]]; then
  echo -e "${RED}Could not determine a valid release tag (got '${TAG}'). Build from source with: go build ./cmd/nrg-rune-minter${NC}"
  exit 1
fi

TARBALL="${BIN_NAME}_${TAG}_linux_${GOARCH}.tar.gz"
BASE_URL="https://github.com/${REPO}/releases/download/${TAG}"
TMP_DIR="$(mktemp -d)"

echo "[2/4] Downloading ${TARBALL} and SHA256SUMS.txt..."
curl -fsSL "${BASE_URL}/${TARBALL}" -o "${TMP_DIR}/${TARBALL}"
curl -fsSL "${BASE_URL}/SHA256SUMS.txt" -o "${TMP_DIR}/SHA256SUMS.txt"

echo "[3/4] Verifying SHA256 checksum..."
EXPECTED_LINE="$(awk -v f="${TARBALL}" '$2 == f { print }' "${TMP_DIR}/SHA256SUMS.txt")"
if [[ -z "$EXPECTED_LINE" ]]; then
  echo -e "${RED}Error: Checksum entry for ${TARBALL} not found in SHA256SUMS.txt.${NC}"
  exit 1
fi
(
  cd "$TMP_DIR"
  printf '%s\n' "$EXPECTED_LINE" | sha256sum -c -
)

if command -v gh >/dev/null 2>&1; then
  echo "Optional: Verify SLSA build provenance with:"
  echo "  gh attestation verify ${TMP_DIR}/${TARBALL} --repo ${REPO}"
fi

echo "[4/4] Installing to ${INSTALL_DIR}/${BIN_NAME}..."
mkdir -p "$INSTALL_DIR"
tar -xzf "${TMP_DIR}/${TARBALL}" -C "$TMP_DIR"
install -m 0755 "${TMP_DIR}/${BIN_NAME}" "${INSTALL_DIR}/${BIN_NAME}"

echo ""
echo -e "${GREEN}Installed ${BIN_NAME} ${TAG} successfully!${NC}"

if ! printf '%s\n' "$PATH" | tr ':' '\n' | grep -qx "$INSTALL_DIR"; then
  echo -e "${YELLOW}Note: Add ${INSTALL_DIR} to your PATH:${NC}"
  printf "  echo 'export PATH=\"%s:\$PATH\"' >> ~/.bashrc && source ~/.bashrc\n" "$INSTALL_DIR"
fi

echo ""
echo "Mode 1 (v0.1.0) requires a synced Bitcoin Core mainnet node with wallet RPC enabled."
echo "Configure any P2P Tor privacy in Bitcoin Core itself."
echo ""
echo "Run the interactive setup wizard & animated dashboard:"
echo -e "  ${ORANGE}${BIN_NAME}${NC}"
echo ""
echo "Zero service fees (0 sats). Voluntary BTC or Runes donation: bc1qt0yfse6tx9d2zsnqedsklpwp5dxa742v2eymyd"
