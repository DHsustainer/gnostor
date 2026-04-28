#!/bin/bash
# Setup script to configure Mnemos MCP server in Gnostor

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
HERMES_HOME="${HERMES_HOME:-$HOME/.hermes}"
CONFIG_FILE="$HERMES_HOME/config.yaml"

echo "🔧 Configuring Mnemos MCP server in Gnostor..."
echo ""

# Check if config.yaml exists
if [ ! -f "$CONFIG_FILE" ]; then
    echo "❌ Config file not found: $CONFIG_FILE"
    echo "   Run 'gnostor setup' first to create initial configuration."
    exit 1
fi

# Check if mnemos binary exists
MNEMOS_BIN="$PROJECT_ROOT/mnemos/bin/mnemos"
if [ ! -f "$MNEMOS_BIN" ]; then
    echo "⚠️  Mnemos binary not found at: $MNEMOS_BIN"
    echo "   Building Mnemos..."
    "$SCRIPT_DIR/build-mnemos.sh"
fi

# Backup config
BACKUP_FILE="$CONFIG_FILE.backup.$(date +%Y%m%d_%H%M%S)"
cp "$CONFIG_FILE" "$BACKUP_FILE"
echo "📦 Backed up config to: $BACKUP_FILE"

# Add Mnemos MCP server configuration using Python
python3 << 'PYTHON_SCRIPT'
import yaml
from pathlib import Path

config_path = Path.home() / ".hermes" / "config.yaml"
project_root = Path.cwd()

# Load existing config
with open(config_path, 'r') as f:
    config = yaml.safe_load(f)

# Ensure mcp_servers exists
if config is None:
    config = {}
config.setdefault('mcp_servers', {})

# Add Mnemos server
config['mcp_servers']['mnemos'] = {
    'command': [str(project_root / 'mnemos' / 'bin' / 'mnemos')],
    'args': ['mcp'],
    'env': {},
    'disabled': False
}

# Save config
with open(config_path, 'w') as f:
    yaml.dump(config, f, default_flow_style=False, sort_keys=False)

print("✅ Mnemos MCP server configured")
PYTHON_SCRIPT

echo ""
echo "✅ Setup complete!"
echo ""
echo "To verify:"
echo "  gnostor mcp list"
echo ""
echo "To test connection:"
echo "  gnostor mcp test mnemos"
echo ""
echo "To start using memory tools:"
echo "  gnostor tools enable memory-core"
