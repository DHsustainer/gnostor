#!/bin/bash
# Build script for Mnemos memory engine
# Part of Gnostor AI agent

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
MNEMOS_DIR="$PROJECT_ROOT/mnemos"

echo "🧠 Building Mnemos memory engine..."

# Check if Go is installed
if ! command -v go &> /dev/null; then
    echo "❌ Go is not installed. Please install Go 1.22+ to build Mnemos."
    echo ""
    echo "Install Go:"
    echo "  Ubuntu/Debian: sudo apt install golang-go"
    echo "  macOS: brew install go"
    echo "  Or download from: https://go.dev/dl/"
    exit 1
fi

# Check Go version
GO_VERSION=$(go version | awk '{print $3}' | sed 's/go//')
REQUIRED_VERSION="1.22"

if [ "$(printf '%s\n' "$REQUIRED_VERSION" "$GO_VERSION" | sort -V | head -n1)" != "$REQUIRED_VERSION" ]; then
    echo "⚠️  Warning: Go version $GO_VERSION is older than recommended $REQUIRED_VERSION"
fi

# Build Mnemos
cd "$MNEMOS_DIR"

echo "📦 Building mnemos binary..."
go build -o "$PROJECT_ROOT/mnemos/bin/mnemos" ./cmd/mnemos

# Check if build was successful
if [ -f "$PROJECT_ROOT/mnemos/bin/mnemos" ]; then
    echo "✅ Mnemos built successfully: $PROJECT_ROOT/mnemos/bin/mnemos"

    # Create symlink in user's local bin if it doesn't exist
    LOCAL_BIN="$HOME/.local/bin"
    if [ -d "$LOCAL_BIN" ]; then
        ln -sf "$PROJECT_ROOT/mnemos/bin/mnemos" "$LOCAL_BIN/mnemos"
        echo "🔗 Symlinked to: $LOCAL_BIN/mnemos"
    fi

    # Show version
    echo ""
    echo "ℹ️  Mnemos version info:"
    "$PROJECT_ROOT/mnemos/bin/mnemos" version 2>/dev/null || echo "Version: dev"

else
    echo "❌ Failed to build Mnemos"
    exit 1
fi
