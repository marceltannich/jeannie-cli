#!/bin/bash
# Jeannie Installation Script
# Usage: curl -sSL https://raw.githubusercontent.com/your-org/jeannie/main/install.sh | bash

set -e

INSTALL_DIR="${INSTALL_DIR:-$HOME/.jeannie}"
BIN_DIR="${BIN_DIR:-/usr/local/bin}"
VERSION="${VERSION:-latest}"
GITHUB_REPO="marceltannich/jeannie-cli"
RULES_REPO="${RULES_REPO:-https://github.com/marceltannich/jeannie-rules}"

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

echo -e "${BLUE}🧞 Installing Jeannie...${NC}"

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
    *)
        echo -e "${RED}Unsupported architecture: $ARCH${NC}"
        exit 1
        ;;
esac

case $OS in
    linux|darwin)
        ;;
    *)
        echo -e "${RED}Unsupported OS: $OS${NC}"
        exit 1
        ;;
esac

echo -e "${BLUE}Detected OS: $OS, Architecture: $ARCH${NC}"

# Create installation directory
mkdir -p "$INSTALL_DIR/bin"

# Download binary
BINARY_NAME="jeannie-${OS}-${ARCH}"
DOWNLOAD_URL="https://github.com/${GITHUB_REPO}/releases/latest/download/${BINARY_NAME}"

if [ "$VERSION" != "latest" ]; then
    DOWNLOAD_URL="https://github.com/${GITHUB_REPO}/releases/download/${VERSION}/${BINARY_NAME}"
fi

echo -e "${BLUE}Downloading from ${DOWNLOAD_URL}...${NC}"

if command -v curl > /dev/null; then
    curl -fsSL "$DOWNLOAD_URL" -o "$INSTALL_DIR/bin/jeannie"
elif command -v wget > /dev/null; then
    wget -q "$DOWNLOAD_URL" -O "$INSTALL_DIR/bin/jeannie"
else
    echo -e "${RED}Error: curl or wget is required${NC}"
    exit 1
fi

# Make binary executable
chmod +x "$INSTALL_DIR/bin/jeannie-cli"

# Try to install to system bin (optional)
if [ -w "$BIN_DIR" ]; then
    cp "$INSTALL_DIR/bin/jeannie-cli" "$BIN_DIR/jeannie-cli"
    echo -e "${GREEN}✅ Installed to $BIN_DIR/jeannie-cli${NC}"
else
    echo -e "${YELLOW}⚠️  Could not install to $BIN_DIR (permission denied)${NC}"
    echo -e "${YELLOW}Add $INSTALL_DIR/bin to your PATH:${NC}"
    echo -e "  export PATH=\"\$PATH:$INSTALL_DIR/bin\""
fi

# Download default rules to ~/.jeannie/rules
echo -e "${BLUE}Downloading default rules from ${RULES_REPO}...${NC}"
"$INSTALL_DIR/bin/jeannie-cli" rules pull "$RULES_REPO" || {
    echo -e "${YELLOW}⚠️  Could not pull rules automatically${NC}"
    echo -e "${YELLOW}Run manually: jeannie-cli rules pull${NC}"
}

echo -e "${GREEN}✅ Jeannie installed successfully!${NC}"
echo -e ""
echo -e "${BLUE}Usage:${NC}"
echo -e "  jeannie-cli check                    # Run all checks"
echo -e "  jeannie-cli scan                     # Scan current directory"
echo -e "  jeannie-cli rules list               # List installed rules"
echo -e "  jeannie-cli rules pull <repo-url>    # Pull/update rules from GitHub"
echo -e "  jeannie-cli version                  # Show version"
echo -e ""
echo -e "${BLUE}For WordPress installations, run from the root directory (where wp-config.php is located)${NC}"
echo -e ""
echo -e "${BLUE}To use custom rules:${NC}"
echo -e "  jeannie-cli rules pull https://github.com/your-org/custom-rules"
