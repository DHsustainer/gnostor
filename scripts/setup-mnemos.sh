#!/bin/bash
# Setup script for Gnostor with integrated Mnemos
# This script sets up both Python (Gnostor) and Go (Mnemos) components

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"

echo "🧠 Gnostor AI Agent - Setup Script"
echo "=================================="
echo ""

# Check Python
echo "1️⃣  Checking Python..."
if ! command -v python3.11 &> /dev/null && ! command -v python3.12 &> /dev/null; then
    echo "❌ Python 3.11+ is required but not installed."
    echo "   Install with: sudo apt install python3.11"
    exit 1
fi
PYTHON_CMD=$(command -v python3.11 || command -v python3.12)
echo "✅ Python found: $($PYTHON_CMD --version)"

# Check uv
echo ""
echo "2️⃣  Checking uv (Python package manager)..."
if ! command -v uv &> /dev/null; then
    echo "📦 Installing uv..."
    curl -LsSf https://astral.sh/uv/install.sh | sh
    export PATH="$HOME/.local/bin:$PATH"
fi
echo "✅ uv found: $(uv --version)"

# Setup Python environment
echo ""
echo "3️⃣  Setting up Python environment..."
cd "$PROJECT_ROOT"

if [ ! -d "venv" ]; then
    echo "📦 Creating virtual environment..."
    uv venv venv --python 3.11
fi

echo "📦 Installing Python dependencies..."
uv pip install -e ".[all,dev]"

# Check Go
echo ""
echo "4️⃣  Checking Go..."
if ! command -v go &> /dev/null; then
    echo "⚠️  Go is not installed. Mnemos memory engine requires Go 1.22+"
    echo "   Gnostor will work without Mnemos, but memory features will be disabled."
    echo ""
    echo "   Install Go (optional but recommended):"
    echo "   - Ubuntu/Debian: sudo apt install golang-go"
    echo "   - macOS: brew install go"
    echo "   - Download: https://go.dev/dl/"
    echo ""
    read -p "Continue without Go? (y/N) " -n 1 -r
    echo ""
    if [[ ! $REPLY =~ ^[Yy]$ ]]; then
        exit 1
    fi
else
    GO_VERSION=$(go version | awk '{print $3}' | sed 's/go//')
    echo "✅ Go found: version $GO_VERSION"

    # Build Mnemos
    echo ""
    echo "5️⃣  Building Mnemos memory engine..."
    "$SCRIPT_DIR/build-mnemos.sh"
fi

# Setup configuration
echo ""
echo "6️⃣  Setting up configuration..."
GOSTOR_DIR="$HOME/.gnostor"
mkdir -p "$GNOSTOR_DIR"

if [ ! -f "$GNOSTOR_DIR/mnemos.yaml" ]; then
    cat > "$GNOSTOR_DIR/mnemos.yaml" <<EOF
# Gnostor Mnemos Configuration

data_dir: $GNOSTOR_DIR
database_path: $GNOSTOR_DIR/mnemos.db

embeddings:
  provider: noop  # Options: noop, api, onnx
  model_path: $GNOSTOR_DIR/models/all-MiniLM-L6-v2.onnx
  api_url: ""
  api_key: ""
  model: ""
  dimensions: 384

layers:
  hot:
    ttl: 168h  # 7 days
    max_episodes: 10000
  warm:
    max_facts: 10000
    max_revisions: 20
  cold:
    importance_threshold: 7

synthesis:
  hot_to_warm_threshold: 5
  warm_to_cold_revisions: 3
  batch_size: 50
EOF
    echo "✅ Created config: $GNOSTOR_DIR/mnemos.yaml"
fi

# Initialize database
if command -v mnemos &> /dev/null; then
    echo ""
    echo "7️⃣  Initializing Mnemos database..."
    mnemos migrate 2>/dev/null || echo "Database will be created on first run"
fi

# Summary
echo ""
echo "✅ Setup complete!"
echo ""
echo "📝 Next steps:"
echo "   1. Activate Python environment:"
echo "      source $PROJECT_ROOT/venv/bin/activate"
echo ""
echo "   2. Configure your LLM provider:"
echo "      gnostor model"
echo ""
echo "   3. Start Gnostor:"
echo "      gnostor              # Interactive CLI"
echo "      gnostor gateway      # Messaging gateway"
echo ""
echo "   4. If Mnemos was built:"
echo "      mnemos mcp           # Start memory server (separate terminal)"
echo "      gnostor mcp connect mnemos"
echo ""

# Ask if user wants to activate now
read -p "Activate virtual environment now? (Y/n) " -n 1 -r
echo ""
if [[ ! $REPLY =~ ^[Nn]$ ]]; then
    echo "🔄 Activating..."
    echo ""
    echo "Run: source $PROJECT_ROOT/venv/bin/activate"
    echo "Then run: gnostor"
fi
