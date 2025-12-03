# MCPC Project Guide

## Project Overview

**mcpc** is a Go CLI tool that helps users initialize `.mcp.json` configuration files by searching and selecting MCP servers from the official registry API. The tool provides both interactive TUI mode and non-interactive command-line operations.

## Quick Start for Development

```bash
# 1. Install development tools
make tools

# 2. Build the project
make build

# 3. Run the CLI
./bin/mcpc init

# 4. Run tests
make test

# 5. Check code quality
make lint
```

## Technology Stack

- **Language**: Go 1.25.3
- **CLI Framework**: `github.com/urfave/cli/v3`
- **TUI Framework**: `github.com/rivo/tview` with `github.com/gdamore/tcell/v2`
- **Registry API**: `https://registry.modelcontextprotocol.io/v0/servers`
- **Storage**: XDG Base Directory compliant
  - Config: `~/.config/mcpc/`
  - Cache: `~/.cache/mcpc/`
- **Build Tool**: Makefile for automation
- **Binary Output**: `./bin/mcpc`

## Project Structure

```
mcpc/
├── main.go                    # Entry point, CLI setup
├── cmd/                       # CLI command implementations
│   ├── init.go               # Interactive TUI command
│   ├── add.go                # Non-interactive add command
│   ├── search.go             # Search registry command
│   ├── validate.go           # Validation command
│   ├── cache.go              # Cache management commands
│   └── template.go           # Template management commands
├── internal/
│   ├── registry/             # Registry API integration
│   │   ├── client.go         # API client for registry
│   │   ├── types.go          # Registry API types
│   │   └── transform.go      # Transform to .mcp.json format
│   ├── config/               # Configuration management
│   │   ├── types.go          # .mcp.json types
│   │   ├── writer.go         # Write .mcp.json files
│   │   └── validator.go      # Validate .mcp.json files
│   ├── cache/                # Caching system
│   │   ├── cache.go          # Cache management
│   │   └── xdg.go            # XDG directory helpers
│   ├── template/             # Template system
│   │   ├── manager.go        # Template CRUD operations
│   │   └── types.go          # Template types
│   ├── tui/                  # TUI implementation
│   │   ├── app.go            # Main TUI app
│   │   ├── server_list.go    # Server browsing/search view
│   │   ├── server_config.go  # Server configuration view
│   │   ├── review.go         # Configuration review view
│   │   ├── template_save.go  # Template save dialog
│   │   ├── template_load.go  # Template load dialog
│   │   └── custom_server.go  # Custom server configuration
│   └── custom/               # Custom server types
├── go.mod
└── go.sum
```

## Key Commands

### Interactive Mode
```bash
mcpc init [directory]           # Interactive TUI (default: current directory)
```

### Non-Interactive Mode
```bash
mcpc add <server-name>          # Add a server by name
  --env KEY=VALUE               # Set environment variable
  --arg VALUE                   # Add argument
  --output/-o FILE              # Output file (default: .mcp.json)
```

### Search & Discovery
```bash
mcpc search <query>             # Search for MCP servers
```

### Validation
```bash
mcpc validate [file]            # Validate existing .mcp.json file
```

### Cache Management
```bash
mcpc cache clear                # Clear cache
mcpc cache info                 # Show cache information
```

### Template Management
```bash
mcpc template list              # List all saved templates
mcpc template show <name>       # Show template details
mcpc template delete <name>     # Delete a template
mcpc template apply <name>      # Apply template interactively
```

## Development Guidelines

### Code Organization

1. **Internal Packages**: All business logic in `internal/` to prevent external imports
2. **Separation of Concerns**: Clear boundaries between CLI, TUI, API, config, and cache layers
3. **Package Independence**: Minimize cross-package dependencies
4. **Error Handling**: Always return errors, never panic in library code

### Naming Conventions

- **Files**: lowercase with underscores (e.g., `server_list.go`)
- **Types**: PascalCase (e.g., `ServerConfig`, `MCPConfig`)
- **Functions**: camelCase for unexported, PascalCase for exported
- **Variables**: camelCase
- **Constants**: UPPER_SNAKE_CASE for exported, camelCase for internal

### Architecture Patterns

1. **Registry Package Types → Commands Mapping**:
   - `npm` → `npx -y <identifier>`
   - `pypi` → `uvx <identifier>`
   - `nuget` → `dotnet tool run <identifier>`
   - `docker` → `docker run <identifier>`

2. **Transport Types**:
   - `stdio`: Generate command/args for local package execution
   - `sse`: Use remote URL with SSE transport
   - `http`: Use remote URL with HTTP transport

3. **Configuration Format** (`.mcp.json`):
   ```json
   {
     "mcpServers": {
       "server-name": {
         "command": "npx",
         "args": ["-y", "package-name"],
         "env": {
           "API_KEY": "your-key-here"
         }
       }
     }
   }
   ```

4. **Template Format**:
   ```json
   {
     "name": "my-template",
     "description": "Template description",
     "servers": [
       "io.github.modelcontextprotocol/filesystem",
       "io.github.modelcontextprotocol/github"
     ]
   }
   ```

### TUI Development Guidelines

1. **Component Structure**: Each view in separate file with own struct
2. **Layout Method**: Every view implements `Layout() tview.Primitive`
3. **Keyboard Shortcuts**: Consistent across all views
4. **Color Scheme**: Use tcell.Color constants
5. **Error Handling**: Show modal dialogs for errors

### Common TUI Shortcuts
- `Space`: Toggle selection
- `Enter`: Confirm/select
- `/`: Focus search
- `Esc`: Go back
- `q`: Quit
- `c`: Configure
- `w`: Write config
- `t`: Save template
- `l`: Load template

## Testing Strategy

### Unit Tests
- Test each package in isolation
- Mock external dependencies (API, filesystem)
- Focus on business logic and transformations

### Integration Tests
- Test CLI commands end-to-end
- Test TUI workflows with simulated input
- Test with real registry API (in CI/CD)

### Test Files
- Place tests alongside source: `*_test.go`
- Use table-driven tests for multiple scenarios
- Use subtests for clarity: `t.Run("scenario", func(t *testing.T) {...})`

## Build & Distribution

### Makefile Commands

The project includes a comprehensive Makefile for common development tasks:

```bash
make help                    # Display all available commands
make build                   # Build the binary (runs tidy first) → bin/mcpc
make tidy                    # Run go mod tidy
make tools                   # Install all development tools
make test                    # Run all tests with coverage
make race                    # Run tests with RACE detector
make lint                    # Run linters (gofumpt + golangci-lint)
make clean                   # Remove build artifacts and tools
make dependency-graph        # Generate dependency graph images
```

### Build Configuration

- **Binary Output**: `./bin/mcpc` (relative to project root)
- **GOBIN**: Set to `./bin` for local tool installation
- **Build Metadata**: Includes commit hash and build date

### Development Tools

The Makefile automatically installs these tools to `./bin/`:

| Tool | Purpose | Version |
|------|---------|---------|
| `gojq` | JSON processor | latest |
| `gofumpt` | Go formatter (stricter than gofmt) | v0.7.0 |
| `gotest` | Enhanced test runner | latest |
| `godepgraph` | Dependency graph generator | latest |
| `goimports` | Import organizer | latest |
| `golangci-lint` | Comprehensive Go linter | v2.6.2 |

**Install all tools**: `make tools`

### Local Development
```bash
make tools                   # First time: install development tools
make build                   # Build binary to ./bin/mcpc
./bin/mcpc init              # Run the built binary
go run main.go init          # Or run directly without building
```

### Testing Workflow
```bash
make test                    # Standard tests with coverage
make race                    # Race condition detection
make lint                    # Code quality checks
```

### Code Quality Workflow
```bash
make lint                    # Format code and run linters
                            # - gofumpt: Stricter formatting
                            # - golangci-lint: Multiple linters
```

### Cross-Platform Build
```bash
# Manual cross-compilation (not in Makefile)
GOOS=linux GOARCH=amd64 go build -o bin/mcpc-linux-amd64
GOOS=darwin GOARCH=amd64 go build -o bin/mcpc-darwin-amd64
GOOS=darwin GOARCH=arm64 go build -o bin/mcpc-darwin-arm64
GOOS=windows GOARCH=amd64 go build -o bin/mcpc-windows-amd64.exe
```

### Clean Build Environment
```bash
make clean                   # Remove ./bin directory
make build                   # Fresh build
```

### Dependency Analysis
```bash
make dependency-graph        # Generate dependency graph PNG images
                            # Output: docs/images/dep-graph-*.png
                            # Excludes: stdlib, vendor, and filters third-party libs
```

**Dependency Graph Configuration**:
- Excludes: `go.uber.org`, `github.com`, `google.golang.org`
- Flags: `-novendor -nostdlib -s`
- Requires: `graphviz` (for `dot` command)

## Important Implementation Details

### Registry API Integration

- **Base URL**: `https://registry.modelcontextprotocol.io`
- **Pagination**: Use cursor-based pagination with `next_cursor`
- **Caching**: 1-hour TTL by default, stored in XDG cache directory
- **Error Handling**: Graceful fallback when API unavailable

### Configuration Generation

1. Extract package metadata from registry
2. Map registry type to appropriate command
3. Collect environment variables from user
4. Transform to `.mcp.json` format
5. Validate before writing

### Template System

- **Storage**: `~/.config/mcpc/templates/<name>.json`
- **Content**: Server IDs only (no configuration data)
- **Workflow**: Load server list → prompt for config → write config
- **Purpose**: Reusable server collections for different projects

### Cache Management

- **Location**: `~/.cache/mcpc/registry.json`
- **Format**: JSON with timestamp and etag
- **Invalidation**: Manual via `mcpc cache clear` or TTL expiry
- **Benefits**: Faster startup, offline operation

## Common Development Workflows

### First-Time Setup
```bash
# Clone the repository
git clone <repo-url>
cd mcpc

# Install all development tools
make tools

# Build the project
make build

# Verify installation
./bin/mcpc --help
```

### Daily Development Workflow
```bash
# 1. Pull latest changes
git pull

# 2. Tidy dependencies (if go.mod changed)
make tidy

# 3. Make your changes...

# 4. Format and lint
make lint

# 5. Run tests
make test

# 6. Build and test locally
make build
./bin/mcpc init

# 7. Commit changes
git add .
git commit -m "Your message"
```

### Pre-Commit Checklist
```bash
make lint                    # ✓ Code formatting and linting
make test                    # ✓ All tests pass
make race                    # ✓ No race conditions
make build                   # ✓ Project builds successfully
```

### Release Workflow
```bash
# 1. Run full test suite
make test
make race

# 2. Update version/changelog

# 3. Build for all platforms
GOOS=linux GOARCH=amd64 go build -o bin/mcpc-linux-amd64
GOOS=darwin GOARCH=amd64 go build -o bin/mcpc-darwin-amd64
GOOS=darwin GOARCH=arm64 go build -o bin/mcpc-darwin-arm64
GOOS=windows GOARCH=amd64 go build -o bin/mcpc-windows-amd64.exe

# 4. Tag and push
git tag v1.0.0
git push origin v1.0.0
```

## Common Development Tasks

### Adding a New CLI Command

1. Create new file in `cmd/` directory
2. Implement command function returning `*cli.Command`
3. Register in `main.go` commands slice
4. Add tests in `cmd/*_test.go`
5. Update documentation

### Adding a New TUI View

1. Create new file in `internal/tui/`
2. Define view struct with app reference
3. Implement `Layout() tview.Primitive` method
4. Add keyboard shortcuts in `SetInputCapture`
5. Register in `app.go` navigation flow

### Modifying Registry Types

1. Update `internal/registry/types.go`
2. Update transformation logic in `transform.go`
3. Add tests for new fields
4. Update documentation

### Adding Cache Features

1. Extend `CacheData` struct in `cache.go`
2. Update `Get()` and `Set()` methods
3. Add validation in `Info()` method
4. Test cache invalidation scenarios

## Performance Considerations

- **Lazy Loading**: Load registry data only when needed
- **Pagination**: Handle large server lists efficiently
- **Caching**: Minimize API calls with intelligent caching
- **Parallel Requests**: Consider concurrent API requests for multiple servers
- **Memory Management**: Stream large responses instead of loading entirely

## Security Considerations

- **Environment Variables**: Mark sensitive vars as secrets in forms
- **Input Validation**: Validate all user inputs before processing
- **File Permissions**: Use appropriate permissions (0644 for files, 0755 for dirs)
- **API Security**: Use HTTPS for all registry API calls
- **Template Validation**: Validate template contents before loading

## Error Handling Best Practices

1. **Descriptive Errors**: Always provide context in error messages
2. **User-Friendly Messages**: Translate technical errors for TUI display
3. **Graceful Degradation**: Continue operation when possible
4. **Error Wrapping**: Use `fmt.Errorf("context: %w", err)` for error chains
5. **Recovery**: Provide clear recovery steps in error messages

## Troubleshooting

### Build Issues

**Problem**: `make build` fails with "command not found"
```bash
# Solution: Ensure Go is installed and in PATH
go version                   # Should show Go 1.25.3 or newer
```

**Problem**: `make tools` fails
```bash
# Solution: Check GOBIN is set correctly
echo $GOBIN                  # Should show <project-root>/bin
make clean                   # Clear any corrupted binaries
make tools                   # Reinstall tools
```

**Problem**: `make lint` fails with golangci-lint errors
```bash
# Solution: Reinstall golangci-lint
rm ./bin/golangci-lint
make tools
```

**Problem**: Dependency graph generation fails
```bash
# Solution: Install graphviz
# macOS:
brew install graphviz

# Linux:
sudo apt-get install graphviz  # Debian/Ubuntu
sudo yum install graphviz      # RedHat/CentOS
```

### Test Failures

**Problem**: Race condition detected
```bash
# Solution: Run race detector for detailed info
make race
# Fix any reported race conditions
```

**Problem**: Tests fail after dependency updates
```bash
# Solution: Clean and rebuild
make clean
make tidy
make tools
make build
make test
```

### Runtime Issues

**Problem**: Binary not found after `make build`
```bash
# Solution: Check GOBIN
ls -la ./bin/mcpc            # Verify binary exists
echo $GOBIN                  # Verify GOBIN points to ./bin
```

**Problem**: Cache or config issues
```bash
# Solution: Clear XDG directories
rm -rf ~/.cache/mcpc
rm -rf ~/.config/mcpc
```

## Future Enhancements

- Auto-update checking for CLI
- Server recommendations based on project analysis
- Workspace support for multiple `.mcp.json` files
- Export to other MCP client formats
- Server connection testing before config write
- Interactive server capability preview
- Diff view for config changes
- Import from existing configurations

## Resources

- **Implementation Plan**: See `implementation.md` for detailed specifications
- **Go Modules**: See `go.mod` for dependency versions
- **Registry API**: https://registry.modelcontextprotocol.io
- **MCP Protocol**: https://modelcontextprotocol.io
- **tview Documentation**: https://pkg.go.dev/github.com/rivo/tview
- **cli/v3 Documentation**: https://cli.urfave.org

## Project Philosophy

1. **User Experience First**: Intuitive interface, clear feedback, helpful errors
2. **Standards Compliance**: Follow XDG, JSON schema, MCP protocol standards
3. **Performance**: Fast startup, responsive UI, efficient caching
4. **Reliability**: Comprehensive error handling, graceful degradation
5. **Maintainability**: Clean code, clear separation of concerns, good documentation
6. **Flexibility**: Support both interactive and non-interactive workflows

---

**Note**: This project is under active development. Refer to `implementation.md` for the complete technical specification and development roadmap.
