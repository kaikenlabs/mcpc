[![CI](https://github.com/kaikenlabs/mcpc/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/kaikenlabs/mcpc/actions/workflows/ci.yml)  
![Go](https://img.shields.io/badge/go-%2300ADD8.svg?style=for-the-badge&logo=go&logoColor=white)
[![Release](https://img.shields.io/github/v/release/kaikenlabs/mcpc?style=for-the-badge)](https://github.com/kaikenlabs/mcpc/releases/latest)

# mcpc - MCP Configuration Tool

A fast, interactive CLI tool for managing [Model Context Protocol](https://modelcontextprotocol.io) server configurations.

## What is mcpc?

`mcpc` helps you create and manage `.mcp.json` configuration files by browsing the official MCP server registry. Instead of manually writing JSON configs, use an interactive TUI to search, select, and configure MCP servers.

## Features

- 🔍 **Interactive TUI** - Browse and search the MCP registry with keyboard navigation
- ⚡ **Smart Caching** - Fast startup with intelligent caching (1-hour TTL)
- 📦 **Multi-Registry Support** - npm, PyPI, NuGet, Docker packages
- 🎯 **Templates** - Save and reuse server configurations across projects
- ✅ **Validation** - Validate existing `.mcp.json` files
- 🚀 **Both Interactive & CLI** - Use TUI or command-line mode

## Note from the author

Every-single-time I start a new project, I have to either copy or write my .mcp.json file. And when looking for specific
MCP servers, sometimes the configuration options are not that clear in the documentation.  
I started this tool to make that process easier for everyone who has the same problem as me.  

As a curiosity, this project was completely developed by **Claude Code**.
I acted, for all intents and purposes, 90% of the time as a product owner and 10% of the time as a software engineer to correct some very strange
decisions that Claude Code was making.

## Quick Start

### Installation

**Download pre-built binaries:**

```bash
# macOS (Intel)
curl -sL https://github.com/kaikenlabs/mcpc/releases/latest/download/mcpc_Darwin_x86_64.tar.gz | tar xz
sudo mv mcpc /usr/local/bin/

# macOS (Apple Silicon)
curl -sL https://github.com/kaikenlabs/mcpc/releases/latest/download/mcpc_Darwin_arm64.tar.gz | tar xz
sudo mv mcpc /usr/local/bin/

# Linux (amd64)
curl -sL https://github.com/kaikenlabs/mcpc/releases/latest/download/mcpc_Linux_x86_64.tar.gz | tar xz
sudo mv mcpc /usr/local/bin/

# Windows (PowerShell)
Invoke-WebRequest -Uri "https://github.com/kaikenlabs/mcpc/releases/latest/download/mcpc_Windows_x86_64.zip" -OutFile mcpc.zip
Expand-Archive mcpc.zip
# Add to PATH manually
```

**Or install with Go:**

```bash
go install github.com/kaikenlabs/mcpc@latest
```

**Or build from source:**

```bash
git clone https://github.com/kaikenlabs/mcpc.git
cd mcpc
make tools
make build
```

### Basic Usage

```bash
# Interactive mode - browse and select servers
mcpc init

# Search for specific servers
mcpc search filesystem

# Add a server non-interactively
mcpc add io.github.modelcontextprotocol/filesystem \
  --env BASE_PATH=/path/to/project

# Validate existing config
mcpc validate .mcp.json

# Use templates
mcpc template list
mcpc template apply my-dev-setup
```

## How To

### Create Your First Config

```bash
# 1. Start interactive mode
mcpc init

# 2. Use these keyboard shortcuts:
#    /      - Search for servers
#    Space  - Select/deselect
#    c      - Configure selected
#    w      - Write config
#    q      - Quit

# 3. Your .mcp.json is ready!
```

### Save a Template

```bash
# In interactive mode:
# 1. Select your servers
# 2. Press 't' to save as template
# 3. Name it (e.g., "python-dev")

# Reuse later:
mcpc template apply python-dev
```

### Add a Single Server

```bash
# For npm packages
mcpc add @modelcontextprotocol/server-github \
  --env GITHUB_TOKEN=your_token

# For Python packages
mcpc add mcp-server-sqlite \
  --env DB_PATH=/path/to/database.db

# For Docker containers
mcpc add custom/mcp-server:latest \
  --env API_KEY=secret
```

### Validate Configuration

```bash
# Check if your .mcp.json is valid
mcpc validate

# Validate specific file
mcpc validate /path/to/config.mcp.json
```

### Clear Cache

```bash
# Clear cached registry data
mcpc cache clear

# View cache info
mcpc cache info
```

## Configuration Format

`mcpc` generates standard `.mcp.json` files:

```json
{
  "mcpServers": {
    "filesystem": {
      "command": "npx",
      "args": ["-y", "@modelcontextprotocol/server-filesystem"],
      "env": {
        "BASE_PATH": "/Users/you/projects"
      }
    },
    "github": {
      "command": "npx",
      "args": ["-y", "@modelcontextprotocol/server-github"],
      "env": {
        "GITHUB_TOKEN": "ghp_..."
      }
    }
  }
}
```

## Keyboard Shortcuts (Interactive Mode)

| Key | Action |
|-----|--------|
| `/` | Focus search |
| `Space` | Toggle server selection |
| `Enter` | Confirm selection |
| `c` | Configure selected servers |
| `w` | Write configuration to file |
| `t` | Save current selection as template |
| `l` | Load template |
| `Esc` | Go back |
| `q` | Quit |

## Storage Locations

- **Config**: `~/.config/mcpc/` (templates, settings)
- **Cache**: `~/.cache/mcpc/` (registry data)
- **Output**: `.mcp.json` (in your project directory)

## Development

See [CLAUDE.md](CLAUDE.md) for development setup and guidelines.

```bash
# Quick development setup
make tools            # Install dev tools
make build            # Build binary
make test             # Run tests
make lint             # Check code quality

# Release testing (local)
make release-check    # Validate goreleaser config
make release-snapshot # Build snapshot release
make release-test     # Test release without publishing
```

## Why mcpc?

**Before mcpc:**
```bash
# Manual JSON editing, error-prone
{
  "mcpServers": {
    "filesystem": {
      "command": "npx",  # Is this right?
      "args": ["-y", "@modelcontextprotocol/server-filesystem"],  # What args?
      "env": {
        "BASE_PATH": "/path"  # What env vars are available?
      }
    }
  }
}
```

**With mcpc:**
```bash
mcpc init
# Interactive TUI shows:
# - All available servers
# - Required environment variables
# - Package types and versions
# - Configuration templates
```

## Supported Package Types

- **npm** → `npx -y <package>`
- **PyPI** → `uvx <package>`
- **NuGet** → `dotnet tool run <package>`
- **Docker** → `docker run <image>`

## Requirements

- Go 1.25.3 or newer
- Internet connection (for initial registry fetch)
- Optional: `graphviz` (for dependency graphs)

## Registry

`mcpc` uses the official MCP registry at:
- API: https://registry.modelcontextprotocol.io
- Docs: https://modelcontextprotocol.io

## Releases

Releases are automatically created on every merge to `main` using:
- **Semantic Versioning** (SemVer)
- **Conventional Commits** for version bumping:
  - `fix:` → patch (v1.0.0 → v1.0.1)
  - `feat:` → minor (v1.0.0 → v1.1.0)
  - `BREAKING CHANGE:` or `feat!:` → major (v1.0.0 → v2.0.0)

View all releases: [GitHub Releases](https://github.com/kaikenlabs/mcpc/releases)

## License

GPL-3.0 License - See [LICENSE.md](LICENSE.md) for details

## Contributing

Contributions welcome! See [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines.

## Links

- [MCP Protocol](https://modelcontextprotocol.io)
- [MCP Registry](https://registry.modelcontextprotocol.io)
- [Issue Tracker](https://github.com/kaikenlabs/mcpc/issues)
- [Discussions](https://github.com/kaikenlabs/mcpc/discussions)

---

Made with ❤️ by [Kaiken Labs](https://github.com/kaikenlabs)
