# Gnostor MCP Servers Configuration Example
# This shows how to configure MCP servers, including the integrated Mnemos memory engine

mcp_servers:
  # Mnemos: Integrated 3-layer memory engine
  mnemos:
    command: ["./mnemos/bin/mnemos"]
    args: ["mcp"]
    env: {}
    disabled: false

    # Alternative: Use mnemos from ~/.local/bin
    # command: ["mnemos"]
    # args: ["mcp"]

  # Example: Fetch MCP (web scraping)
  # fetch:
  #   command: ["uvx"]
  #   args: ["mcp-server-fetch", "mcp-server-fetch"]
  #   env: {}

  # Example: Filesystem MCP
  # filesystem:
  #   command: ["npx"]
  #   args: ["-y", "@modelcontextprotocol/server-filesystem", "/allowed/path"]
  #   env: {}
