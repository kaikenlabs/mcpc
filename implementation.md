# MCP CLI Tool - Implementation Plan

## Project Overview
Build a Go CLI tool called `mcpc` that helps users initialize `.mcp.json` configuration files by searching and selecting MCP servers from the official registry API.

## Technology Stack
- **CLI Framework**: `github.com/urfave/cli/v3`
- **TUI Framework**: `github.com/rivo/tview`
- **Registry API**: `https://registry.modelcontextprotocol.io/v0/servers`
- **Storage**: XDG Base Directory compliant
    - Config: `~/.config/mcpc/`
    - Cache: `~/.cache/mcpc/`

## Core Features

### 1. Interactive TUI Mode
**Workflow:**
1. Display paginated list of all MCP servers from registry
2. Provide search/filter capability
3. Allow multi-selection of servers
4. Review all configurations
5. Write to `.mcp.json` file

**Screens:**
- **Server List Screen**: Browse/search all servers with pagination
- **Server Configuration Screen**: Configure env vars, args for each selected server
- **Review Screen**: Final review before writing to file
- **Template Save Dialog**: Save current selection as template
- **Template Load Dialog**: Load existing template

### 2. Templates System
- **Purpose**: Save named lists of MCP servers for reuse
- **Template Structure**: List of server names/IDs (no configuration data)
- **Apply Workflow**: Load server list → prompt for configuration → write config
- **Storage Location**: `~/.config/mcpc/templates/<name>.json`

**Template File Format:**
```json
{
  "name": "my-dev-setup",
  "description": "My development environment servers",
  "servers": [
    "io.github.modelcontextprotocol/filesystem",
    "io.github.modelcontextprotocol/github",
    "io.github.slack/mcp-server"
  ]
}
```

### 3. Caching
- **Cache**: Registry server list data
- **Location**: `~/.cache/mcpc/registry.json`
- **Metadata**: Include timestamp, etag for cache freshness
- **Invalidation**: `mcpc cache clear` command
- **TTL**: Configurable (default: 1 hour)

**Cache File Format:**
```json
{
  "timestamp": "2025-12-02T10:30:00Z",
  "etag": "abc123",
  "servers": [...]
}
```

### 4. Configuration Generation
Transform registry metadata into `.mcp.json` format.

**Registry Package Types → Commands:**
- `npm` → `npx -y <identifier>`
- `pypi` → `uvx <identifier>`
- `nuget` → `dotnet tool run <identifier>`
- `docker` → `docker run <identifier>`

**Handle Transport Types:**
- `stdio`: Generate command/args for local package execution
- `sse`: Use remote URL with SSE transport
- `http`: Use remote URL with HTTP transport

**Extract from Registry:**
- Environment variables (with descriptions, required flags, secret flags)
- Package arguments (positional and named)
- Version information
- Transport configuration

**Output Format (.mcp.json):**
```json
{
  "mcpServers": {
    "server-name": {
      "command": "npx",
      "args": ["-y", "package-name"],
      "env": {
        "API_KEY": "your-key-here",
        "DEBUG": "false"
      }
    }
  }
}
```

## CLI Commands Structure

### Main Commands
```bash
# Interactive TUI (default: current directory)
mcpc init [directory]

# Non-interactive mode - add a server by name
mcpc add <server-name> [flags]
  --env KEY=VALUE          # Set environment variable
  --arg VALUE              # Add argument
  --output/-o FILE         # Output file (default: .mcp.json)

# Validate existing .mcp.json file
mcpc validate [file]
```

### Cache Management
```bash
# Clear cache
mcpc cache clear

# Show cache information
mcpc cache info
```

### Template Management
```bash
# List all saved templates
mcpc template list

# Show template details
mcpc template show <name>

# Delete a template
mcpc template delete <name>

# Apply template interactively (prompts for configuration)
mcpc template apply <name> [directory]
```

### Global Flags
```bash
--verbose, -v    # Verbose/debug output
--quiet, -q      # Minimal output
--output, -o     # Output file (default: .mcp.json in target directory)
```

## Project Structure

```
mcpc/
├── main.go                          # Entry point, CLI setup
├── cmd/
│   ├── init.go                      # Interactive TUI command
│   ├── add.go                       # Non-interactive add command
│   ├── validate.go                  # Validation command
│   ├── cache.go                     # Cache commands
│   └── template.go                  # Template commands
├── internal/
│   ├── registry/
│   │   ├── client.go                # API client for registry
│   │   ├── types.go                 # Registry API types
│   │   └── transform.go             # Transform to .mcp.json format
│   ├── config/
│   │   ├── types.go                 # .mcp.json types
│   │   ├── writer.go                # Write .mcp.json files
│   │   └── validator.go             # Validate .mcp.json files
│   ├── cache/
│   │   ├── cache.go                 # Cache management
│   │   └── xdg.go                   # XDG directory helpers
│   ├── template/
│   │   ├── template.go              # Template CRUD operations
│   │   └── types.go                 # Template types
│   ├── tui/
│   │   ├── app.go                   # Main TUI app
│   │   ├── server_list.go           # Server browsing/search view
│   │   ├── server_config.go         # Server configuration view
│   │   ├── review.go                # Configuration review view
│   │   ├── template_save.go         # Template save dialog
│   │   └── template_load.go         # Template load dialog
│   └── logger/
│       └── logger.go                # Logging utilities
├── go.mod
└── go.sum
```

## Detailed Implementation Steps

### Phase 1: Core Infrastructure

#### 1.1 Project Setup
```bash
go mod init github.com/yourusername/mcpc
go get github.com/urfave/cli/v3
go get github.com/rivo/tview
go get github.com/gdamore/tcell/v2
```

#### 1.2 Registry API Client (`internal/registry/`)

**types.go** - Define registry API response types:
```go
package registry

type ServerListResponse struct {
    Servers    []Server `json:"servers"`
    NextCursor *string  `json:"next_cursor,omitempty"`
}

type Server struct {
    ID          string     `json:"id"`
    Name        string     `json:"name"`
    Description string     `json:"description"`
    Status      string     `json:"status"`
    Version     string     `json:"version"`
    Packages    []Package  `json:"packages"`
    Remotes     []Remote   `json:"remotes,omitempty"`
    Repository  Repository `json:"repository,omitempty"`
}

type Package struct {
    RegistryType         string                `json:"registryType"`
    Identifier           string                `json:"identifier"`
    Version              string                `json:"version"`
    Transport            Transport             `json:"transport"`
    EnvironmentVariables []EnvironmentVariable `json:"environmentVariables,omitempty"`
    PackageArguments     []PackageArgument     `json:"packageArguments,omitempty"`
}

type Transport struct {
    Type string `json:"type"` // "stdio", "sse", "http"
}

type EnvironmentVariable struct {
    Name        string `json:"name"`
    Description string `json:"description"`
    IsRequired  bool   `json:"isRequired"`
    IsSecret    bool   `json:"isSecret"`
}

type PackageArgument struct {
    Type        string   `json:"type"` // "positional", "named"
    Name        string   `json:"name,omitempty"`
    Value       string   `json:"value,omitempty"`
    Description string   `json:"description,omitempty"`
    Default     string   `json:"default,omitempty"`
    Choices     []string `json:"choices,omitempty"`
}

type Remote struct {
    Type string `json:"type"` // "sse", "http"
    URL  string `json:"url"`
}

type Repository struct {
    URL    string `json:"url"`
    Source string `json:"source"`
}
```

**client.go** - Implement API client:
```go
package registry

import (
    "context"
    "encoding/json"
    "fmt"
    "net/http"
    "net/url"
)

type Client struct {
    baseURL    string
    httpClient *http.Client
}

func NewClient() *Client {
    return &Client{
        baseURL:    "https://registry.modelcontextprotocol.io",
        httpClient: &http.Client{Timeout: 30 * time.Second},
    }
}

// FetchAll retrieves all servers with pagination
func (c *Client) FetchAll(ctx context.Context) ([]Server, error) {
    var allServers []Server
    var cursor *string

    for {
        resp, err := c.FetchPage(ctx, cursor, 100)
        if err != nil {
            return nil, err
        }

        allServers = append(allServers, resp.Servers...)

        if resp.NextCursor == nil {
            break
        }
        cursor = resp.NextCursor
    }

    return allServers, nil
}

// FetchPage retrieves a single page of servers
func (c *Client) FetchPage(ctx context.Context, cursor *string, limit int) (*ServerListResponse, error) {
    u, _ := url.Parse(c.baseURL + "/v0/servers")
    q := u.Query()
    q.Set("limit", fmt.Sprintf("%d", limit))
    if cursor != nil {
        q.Set("cursor", *cursor)
    }
    u.RawQuery = q.Encode()

    req, err := http.NewRequestWithContext(ctx, "GET", u.String(), nil)
    if err != nil {
        return nil, err
    }

    resp, err := c.httpClient.Do(req)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()

    if resp.StatusCode != http.StatusOK {
        return nil, fmt.Errorf("registry API returned status %d", resp.StatusCode)
    }

    var result ServerListResponse
    if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
        return nil, err
    }

    return &result, nil
}

// Search searches for servers by keyword
func (c *Client) Search(ctx context.Context, query string) ([]Server, error) {
    u, _ := url.Parse(c.baseURL + "/v0/servers")
    q := u.Query()
    q.Set("search", query)
    q.Set("limit", "100")
    u.RawQuery = q.Encode()

    req, err := http.NewRequestWithContext(ctx, "GET", u.String(), nil)
    if err != nil {
        return nil, err
    }

    resp, err := c.httpClient.Do(req)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()

    if resp.StatusCode != http.StatusOK {
        return nil, fmt.Errorf("registry API returned status %d", resp.StatusCode)
    }

    var result ServerListResponse
    if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
        return nil, err
    }

    return result.Servers, nil
}

// GetByID retrieves a specific server by ID
func (c *Client) GetByID(ctx context.Context, id string) (*Server, error) {
    u := fmt.Sprintf("%s/v0/servers/%s", c.baseURL, id)

    req, err := http.NewRequestWithContext(ctx, "GET", u, nil)
    if err != nil {
        return nil, err
    }

    resp, err := c.httpClient.Do(req)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()

    if resp.StatusCode != http.StatusOK {
        return nil, fmt.Errorf("registry API returned status %d", resp.StatusCode)
    }

    var server Server
    if err := json.NewDecoder(resp.Body).Decode(&server); err != nil {
        return nil, err
    }

    return &server, nil
}
```

**transform.go** - Transform registry data to .mcp.json format:
```go
package registry

import (
    "fmt"
    "github.com/yourusername/mcpc/internal/config"
)

// TransformToConfig converts a registry Server to MCP config format
func TransformToConfig(server *Server, envValues map[string]string) (*config.ServerConfig, error) {
    cfg := &config.ServerConfig{
        Env: make(map[string]string),
    }

    // Handle packages (stdio transport)
    if len(server.Packages) > 0 {
        pkg := server.Packages[0] // Use first package

        // Generate command based on registry type
        switch pkg.RegistryType {
        case "npm":
            cfg.Command = "npx"
            cfg.Args = []string{"-y", pkg.Identifier}
        case "pypi":
            cfg.Command = "uvx"
            cfg.Args = []string{pkg.Identifier}
        case "nuget":
            cfg.Command = "dotnet"
            cfg.Args = []string{"tool", "run", pkg.Identifier}
        case "docker":
            cfg.Command = "docker"
            cfg.Args = []string{"run", pkg.Identifier}
        default:
            return nil, fmt.Errorf("unsupported registry type: %s", pkg.RegistryType)
        }

        // Add package arguments
        for _, arg := range pkg.PackageArguments {
            if arg.Type == "positional" {
                cfg.Args = append(cfg.Args, arg.Value)
            } else if arg.Type == "named" {
                cfg.Args = append(cfg.Args, arg.Name)
                if arg.Value != "" {
                    cfg.Args = append(cfg.Args, arg.Value)
                }
            }
        }

        // Add environment variables
        for _, envVar := range pkg.EnvironmentVariables {
            if val, ok := envValues[envVar.Name]; ok {
                cfg.Env[envVar.Name] = val
            } else if envVar.IsRequired {
                return nil, fmt.Errorf("required environment variable %s not provided", envVar.Name)
            }
        }
    }

    // Handle remotes (SSE/HTTP transport)
    if len(server.Remotes) > 0 {
        remote := server.Remotes[0] // Use first remote
        cfg.URL = remote.URL
        cfg.Transport = remote.Type
    }

    return cfg, nil
}
```

#### 1.3 Config Types and Writer (`internal/config/`)

**types.go** - Define .mcp.json structure:
```go
package config

// MCPConfig represents the root .mcp.json structure
type MCPConfig struct {
    MCPServers map[string]ServerConfig `json:"mcpServers"`
}

// ServerConfig represents a single server configuration
type ServerConfig struct {
    Command   string            `json:"command,omitempty"`
    Args      []string          `json:"args,omitempty"`
    Env       map[string]string `json:"env,omitempty"`
    URL       string            `json:"url,omitempty"`
    Transport string            `json:"transport,omitempty"`
}
```

**writer.go** - Write .mcp.json files:
```go
package config

import (
    "encoding/json"
    "fmt"
    "os"
    "path/filepath"
)

// Writer handles writing .mcp.json files
type Writer struct {
    outputPath string
}

func NewWriter(outputPath string) *Writer {
    return &Writer{outputPath: outputPath}
}

// Write writes the configuration to file
func (w *Writer) Write(cfg *MCPConfig) error {
    // Ensure directory exists
    dir := filepath.Dir(w.outputPath)
    if err := os.MkdirAll(dir, 0755); err != nil {
        return fmt.Errorf("failed to create directory: %w", err)
    }

    // Marshal with indentation
    data, err := json.MarshalIndent(cfg, "", "  ")
    if err != nil {
        return fmt.Errorf("failed to marshal config: %w", err)
    }

    // Write to file
    if err := os.WriteFile(w.outputPath, data, 0644); err != nil {
        return fmt.Errorf("failed to write file: %w", err)
    }

    return nil
}

// Merge merges new servers into existing config
func (w *Writer) Merge(newServers map[string]ServerConfig) error {
    var existing MCPConfig

    // Read existing file if it exists
    if data, err := os.ReadFile(w.outputPath); err == nil {
        if err := json.Unmarshal(data, &existing); err != nil {
            return fmt.Errorf("failed to parse existing config: %w", err)
        }
    } else {
        existing.MCPServers = make(map[string]ServerConfig)
    }

    // Merge new servers
    for name, cfg := range newServers {
        existing.MCPServers[name] = cfg
    }

    return w.Write(&existing)
}
```

**validator.go** - Validate .mcp.json files:
```go
package config

import (
    "encoding/json"
    "fmt"
    "os"
)

// Validator validates .mcp.json files
type Validator struct{}

func NewValidator() *Validator {
    return &Validator{}
}

// Validate validates a .mcp.json file
func (v *Validator) Validate(filePath string) error {
    data, err := os.ReadFile(filePath)
    if err != nil {
        return fmt.Errorf("failed to read file: %w", err)
    }

    var cfg MCPConfig
    if err := json.Unmarshal(data, &cfg); err != nil {
        return fmt.Errorf("invalid JSON: %w", err)
    }

    if cfg.MCPServers == nil {
        return fmt.Errorf("missing mcpServers field")
    }

    // Validate each server
    for name, server := range cfg.MCPServers {
        if err := v.validateServer(name, &server); err != nil {
            return err
        }
    }

    return nil
}

func (v *Validator) validateServer(name string, server *ServerConfig) error {
    // Check if server has either command or URL
    hasCommand := server.Command != ""
    hasURL := server.URL != ""

    if !hasCommand && !hasURL {
        return fmt.Errorf("server %s: must have either command or url", name)
    }

    if hasCommand && hasURL {
        return fmt.Errorf("server %s: cannot have both command and url", name)
    }

    // Validate remote config
    if hasURL {
        if server.Transport == "" {
            return fmt.Errorf("server %s: url requires transport field", name)
        }
        if server.Transport != "sse" && server.Transport != "http" {
            return fmt.Errorf("server %s: invalid transport %s", name, server.Transport)
        }
    }

    return nil
}
```

#### 1.4 Cache Management (`internal/cache/`)

**xdg.go** - XDG directory helpers:
```go
package cache

import (
    "os"
    "path/filepath"
)

// GetCacheDir returns the XDG cache directory for mcpc
func GetCacheDir() (string, error) {
    cacheDir := os.Getenv("XDG_CACHE_HOME")
    if cacheDir == "" {
        home, err := os.UserHomeDir()
        if err != nil {
            return "", err
        }
        cacheDir = filepath.Join(home, ".cache")
    }

    mcpCache := filepath.Join(cacheDir, "mcpc")
    if err := os.MkdirAll(mcpCache, 0755); err != nil {
        return "", err
    }

    return mcpCache, nil
}

// GetConfigDir returns the XDG config directory for mcpc
func GetConfigDir() (string, error) {
    configDir := os.Getenv("XDG_CONFIG_HOME")
    if configDir == "" {
        home, err := os.UserHomeDir()
        if err != nil {
            return "", err
        }
        configDir = filepath.Join(home, ".config")
    }

    mcpConfig := filepath.Join(configDir, "mcpc")
    if err := os.MkdirAll(mcpConfig, 0755); err != nil {
        return "", err
    }

    return mcpConfig, nil
}
```

**cache.go** - Cache management:
```go
package cache

import (
    "encoding/json"
    "fmt"
    "os"
    "path/filepath"
    "time"

    "github.com/yourusername/mcpc/internal/registry"
)

type CacheData struct {
    Timestamp time.Time         `json:"timestamp"`
    ETag      string            `json:"etag,omitempty"`
    Servers   []registry.Server `json:"servers"`
}

type Cache struct {
    filePath string
    ttl      time.Duration
}

func NewCache(ttl time.Duration) (*Cache, error) {
    cacheDir, err := GetCacheDir()
    if err != nil {
        return nil, err
    }

    return &Cache{
        filePath: filepath.Join(cacheDir, "registry.json"),
        ttl:      ttl,
    }, nil
}

// Get retrieves servers from cache if valid
func (c *Cache) Get() ([]registry.Server, bool, error) {
    data, err := os.ReadFile(c.filePath)
    if err != nil {
        if os.IsNotExist(err) {
            return nil, false, nil // Cache doesn't exist
        }
        return nil, false, err
    }

    var cached CacheData
    if err := json.Unmarshal(data, &cached); err != nil {
        return nil, false, err
    }

    // Check if cache is still valid
    if time.Since(cached.Timestamp) > c.ttl {
        return nil, false, nil // Cache expired
    }

    return cached.Servers, true, nil
}

// Set saves servers to cache
func (c *Cache) Set(servers []registry.Server) error {
    cached := CacheData{
        Timestamp: time.Now(),
        Servers:   servers,
    }

    data, err := json.MarshalIndent(cached, "", "  ")
    if err != nil {
        return err
    }

    return os.WriteFile(c.filePath, data, 0644)
}

// Clear removes the cache file
func (c *Cache) Clear() error {
    if err := os.Remove(c.filePath); err != nil && !os.IsNotExist(err) {
        return err
    }
    return nil
}

// Info returns cache information
func (c *Cache) Info() (map[string]interface{}, error) {
    info := make(map[string]interface{})

    stat, err := os.Stat(c.filePath)
    if err != nil {
        if os.IsNotExist(err) {
            info["exists"] = false
            return info, nil
        }
        return nil, err
    }

    info["exists"] = true
    info["path"] = c.filePath
    info["size"] = stat.Size()
    info["modified"] = stat.ModTime()

    // Read cache data for additional info
    data, err := os.ReadFile(c.filePath)
    if err != nil {
        return info, nil
    }

    var cached CacheData
    if err := json.Unmarshal(data, &cached); err != nil {
        return info, nil
    }

    info["timestamp"] = cached.Timestamp
    info["server_count"] = len(cached.Servers)
    info["expired"] = time.Since(cached.Timestamp) > c.ttl

    return info, nil
}
```

#### 1.5 Template Management (`internal/template/`)

**types.go** - Template types:
```go
package template

type Template struct {
    Name        string   `json:"name"`
    Description string   `json:"description"`
    Servers     []string `json:"servers"` // List of server names/IDs
}
```

**template.go** - Template CRUD operations:
```go
package template

import (
    "encoding/json"
    "fmt"
    "os"
    "path/filepath"

    "github.com/yourusername/mcpc/internal/cache"
)

type Manager struct {
    templatesDir string
}

func NewManager() (*Manager, error) {
    configDir, err := cache.GetConfigDir()
    if err != nil {
        return nil, err
    }

    templatesDir := filepath.Join(configDir, "templates")
    if err := os.MkdirAll(templatesDir, 0755); err != nil {
        return nil, err
    }

    return &Manager{
        templatesDir: templatesDir,
    }, nil
}

// Save saves a template
func (m *Manager) Save(template *Template) error {
    if template.Name == "" {
        return fmt.Errorf("template name cannot be empty")
    }

    filePath := filepath.Join(m.templatesDir, template.Name+".json")

    data, err := json.MarshalIndent(template, "", "  ")
    if err != nil {
        return err
    }

    return os.WriteFile(filePath, data, 0644)
}

// Load loads a template by name
func (m *Manager) Load(name string) (*Template, error) {
    filePath := filepath.Join(m.templatesDir, name+".json")

    data, err := os.ReadFile(filePath)
    if err != nil {
        return nil, err
    }

    var template Template
    if err := json.Unmarshal(data, &template); err != nil {
        return nil, err
    }

    return &template, nil
}

// List lists all templates
func (m *Manager) List() ([]*Template, error) {
    entries, err := os.ReadDir(m.templatesDir)
    if err != nil {
        return nil, err
    }

    var templates []*Template
    for _, entry := range entries {
        if entry.IsDir() || filepath.Ext(entry.Name()) != ".json" {
            continue
        }

        name := entry.Name()[:len(entry.Name())-5] // Remove .json
        template, err := m.Load(name)
        if err != nil {
            continue // Skip invalid templates
        }

        templates = append(templates, template)
    }

    return templates, nil
}

// Delete deletes a template
func (m *Manager) Delete(name string) error {
    filePath := filepath.Join(m.templatesDir, name+".json")
    return os.Remove(filePath)
}

// Exists checks if a template exists
func (m *Manager) Exists(name string) bool {
    filePath := filepath.Join(m.templatesDir, name+".json")
    _, err := os.Stat(filePath)
    return err == nil
}
```

### Phase 2: TUI Implementation (`internal/tui/`)

#### 2.1 Main TUI App (`app.go`)

```go
package tui

import (
    "github.com/gdamore/tcell/v2"
    "github.com/rivo/tview"
    "github.com/yourusername/mcpc/internal/cache"
    "github.com/yourusername/mcpc/internal/config"
    "github.com/yourusername/mcpc/internal/registry"
    "github.com/yourusername/mcpc/internal/template"
)

type App struct {
    app              *tview.Application
    pages            *tview.Pages
    registryClient   *registry.Client
    cache            *cache.Cache
    templateManager  *template.Manager
    selectedServers  []*registry.Server
    serverConfigs    map[string]*config.ServerConfig
    outputPath       string
}

func NewApp(outputPath string) (*App, error) {
    cache, err := cache.NewCache(1 * time.Hour)
    if err != nil {
        return nil, err
    }

    templateMgr, err := template.NewManager()
    if err != nil {
        return nil, err
    }

    return &App{
        app:             tview.NewApplication(),
        pages:           tview.NewPages(),
        registryClient:  registry.NewClient(),
        cache:           cache,
        templateManager: templateMgr,
        selectedServers: make([]*registry.Server, 0),
        serverConfigs:   make(map[string]*config.ServerConfig),
        outputPath:      outputPath,
    }, nil
}

func (a *App) Run() error {
    // Show server list as first screen
    serverList := NewServerListView(a)
    a.pages.AddPage("server-list", serverList.Layout(), true, true)

    a.app.SetRoot(a.pages, true)
    return a.app.Run()
}

func (a *App) ShowServerConfig(server *registry.Server) {
    configView := NewServerConfigView(a, server)
    a.pages.AddPage("config-"+server.ID, configView.Layout(), true, true)
}

func (a *App) ShowReview() {
    reviewView := NewReviewView(a)
    a.pages.AddPage("review", reviewView.Layout(), true, true)
}

func (a *App) ShowTemplateSave() {
    saveDialog := NewTemplateSaveDialog(a)
    a.pages.AddPage("template-save", saveDialog.Layout(), true, true)
}

func (a *App) ShowTemplateLoad() {
    loadDialog := NewTemplateLoadDialog(a)
    a.pages.AddPage("template-load", loadDialog.Layout(), true, true)
}

func (a *App) GoBack() {
    a.pages.RemovePage(a.pages.GetFrontPage())
}

func (a *App) Stop() {
    a.app.Stop()
}
```

#### 2.2 Server List View (`server_list.go`)

**Key Features:**
- Display all servers in a table with pagination
- Search/filter functionality
- Multi-select with checkboxes
- Keyboard shortcuts (Enter to select, / to search, Space to toggle, etc.)
- Actions: Configure selected, Load template, Save template, Write config

```go
package tui

import (
    "context"
    "fmt"
    "strings"

    "github.com/gdamore/tcell/v2"
    "github.com/rivo/tview"
    "github.com/yourusername/mcpc/internal/registry"
)

type ServerListView struct {
    app         *App
    table       *tview.Table
    searchField *tview.InputField
    statusBar   *tview.TextView
    servers     []registry.Server
    filtered    []registry.Server
    selected    map[string]bool
}

func NewServerListView(app *App) *ServerListView {
    v := &ServerListView{
        app:      app,
        table:    tview.NewTable(),
        selected: make(map[string]bool),
    }

    v.setupTable()
    v.loadServers()

    return v
}

func (v *ServerListView) setupTable() {
    v.table.SetBorders(false)
    v.table.SetSelectable(true, false)
    v.table.SetFixed(1, 0) // Fix header row

    // Header
    headers := []string{"", "Name", "Description", "Type"}
    for i, header := range headers {
        v.table.SetCell(0, i,
            tview.NewTableCell(header).
                SetTextColor(tcell.ColorYellow).
                SetAlign(tview.AlignLeft).
                SetSelectable(false))
    }

    // Keyboard handlers
    v.table.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
        switch event.Key() {
        case tcell.KeyEnter:
            v.toggleSelection()
            return nil
        case tcell.KeyRune:
            switch event.Rune() {
            case ' ':
                v.toggleSelection()
                return nil
            case '/':
                v.app.app.SetFocus(v.searchField)
                return nil
            case 'c':
                v.configureSelected()
                return nil
            case 'w':
                v.writeConfig()
                return nil
            case 't':
                v.app.ShowTemplateSave()
                return nil
            case 'l':
                v.app.ShowTemplateLoad()
                return nil
            case 'q':
                v.app.Stop()
                return nil
            }
        }
        return event
    })
}

func (v *ServerListView) loadServers() {
    // Try cache first
    servers, hit, err := v.app.cache.Get()
    if err == nil && hit {
        v.servers = servers
        v.filtered = servers
        v.updateTable()
        return
    }

    // Fetch from API
    ctx := context.Background()
    servers, err = v.app.registryClient.FetchAll(ctx)
    if err != nil {
        // Handle error
        return
    }

    // Save to cache
    v.app.cache.Set(servers)

    v.servers = servers
    v.filtered = servers
    v.updateTable()
}

func (v *ServerListView) updateTable() {
    // Clear existing rows (keep header)
    v.table.Clear()
    
    // Re-add header
    headers := []string{"", "Name", "Description", "Type"}
    for i, header := range headers {
        v.table.SetCell(0, i,
            tview.NewTableCell(header).
                SetTextColor(tcell.ColorYellow).
                SetAlign(tview.AlignLeft).
                SetSelectable(false))
    }

    // Add server rows
    for i, server := range v.filtered {
        row := i + 1

        // Checkbox
        checkbox := "[ ]"
        if v.selected[server.Name] {
            checkbox = "[X]"
        }
        v.table.SetCell(row, 0, tview.NewTableCell(checkbox))

        // Name
        v.table.SetCell(row, 1, tview.NewTableCell(server.Name))

        // Description (truncated)
        desc := server.Description
        if len(desc) > 50 {
            desc = desc[:47] + "..."
        }
        v.table.SetCell(row, 2, tview.NewTableCell(desc))

        // Type (package or remote)
        serverType := "remote"
        if len(server.Packages) > 0 {
            serverType = server.Packages[0].RegistryType
        }
        v.table.SetCell(row, 3, tview.NewTableCell(serverType))
    }
}

func (v *ServerListView) toggleSelection() {
    row, _ := v.table.GetSelection()
    if row == 0 { // Header row
        return
    }

    serverIdx := row - 1
    if serverIdx >= len(v.filtered) {
        return
    }

    server := v.filtered[serverIdx]
    v.selected[server.Name] = !v.selected[server.Name]
    v.updateTable()
}

func (v *ServerListView) search(query string) {
    if query == "" {
        v.filtered = v.servers
    } else {
        v.filtered = make([]registry.Server, 0)
        query = strings.ToLower(query)
        for _, server := range v.servers {
            if strings.Contains(strings.ToLower(server.Name), query) ||
                strings.Contains(strings.ToLower(server.Description), query) {
                v.filtered = append(v.filtered, server)
            }
        }
    }
    v.updateTable()
}

func (v *ServerListView) configureSelected() {
    // Get selected servers
    v.app.selectedServers = make([]*registry.Server, 0)
    for _, server := range v.filtered {
        if v.selected[server.Name] {
            serverCopy := server
            v.app.selectedServers = append(v.app.selectedServers, &serverCopy)
        }
    }

    if len(v.app.selectedServers) == 0 {
        // Show error
        return
    }

    // Show configuration for first server
    v.app.ShowServerConfig(v.app.selectedServers[0])
}

func (v *ServerListView) writeConfig() {
    if len(v.app.serverConfigs) == 0 {
        // Show error: no servers configured
        return
    }

    v.app.ShowReview()
}

func (v *ServerListView) Layout() tview.Primitive {
    // Create search field
    v.searchField = tview.NewInputField().
        SetLabel("Search: ").
        SetFieldWidth(50).
        SetChangedFunc(v.search)

    // Create status bar
    v.statusBar = tview.NewTextView().
        SetDynamicColors(true).
        SetText("[yellow]Space[white]: Toggle | [yellow]c[white]: Configure | [yellow]w[white]: Write | [yellow]t[white]: Save Template | [yellow]l[white]: Load Template | [yellow]q[white]: Quit")

    // Layout
    flex := tview.NewFlex().
        SetDirection(tview.FlexRow).
        AddItem(v.searchField, 1, 0, false).
        AddItem(v.table, 0, 1, true).
        AddItem(v.statusBar, 1, 0, false)

    return flex
}
```

#### 2.3 Server Configuration View (`server_config.go`)

**Key Features:**
- Show current server being configured
- Forms for environment variables
- Forms for additional arguments
- Navigation to next/previous server
- Save and continue

```go
package tui

import (
    "github.com/gdamore/tcell/v2"
    "github.com/rivo/tview"
    "github.com/yourusername/mcpc/internal/config"
    "github.com/yourusername/mcpc/internal/registry"
)

type ServerConfigView struct {
    app           *App
    server        *registry.Server
    serverIndex   int
    form          *tview.Form
    envValues     map[string]string
}

func NewServerConfigView(app *App, server *registry.Server) *ServerConfigView {
    v := &ServerConfigView{
        app:       app,
        server:    server,
        envValues: make(map[string]string),
    }

    v.setupForm()
    return v
}

func (v *ServerConfigView) setupForm() {
    v.form = tview.NewForm()

    // Add title
    v.form.SetTitle(fmt.Sprintf("Configure: %s", v.server.Name))
    v.form.SetBorder(true)

    // Add environment variable fields
    if len(v.server.Packages) > 0 {
        pkg := v.server.Packages[0]
        for _, envVar := range pkg.EnvironmentVariables {
            label := envVar.Name
            if envVar.IsRequired {
                label += " *"
            }
            if envVar.Description != "" {
                label += fmt.Sprintf(" (%s)", envVar.Description)
            }

            if envVar.IsSecret {
                v.form.AddPasswordField(label, "", 40, '*', nil)
            } else {
                v.form.AddInputField(label, "", 40, nil, nil)
            }
        }
    }

    // Add buttons
    v.form.AddButton("Save & Next", v.saveAndNext)
    v.form.AddButton("Skip", v.skip)
    v.form.AddButton("Cancel", v.cancel)

    v.form.SetButtonsAlign(tview.AlignCenter)
}

func (v *ServerConfigView) saveAndNext() {
    // Collect values from form
    v.collectFormValues()

    // Transform to config
    cfg, err := registry.TransformToConfig(v.server, v.envValues)
    if err != nil {
        // Show error
        return
    }

    // Save config
    v.app.serverConfigs[v.server.Name] = cfg

    // Move to next server or review
    v.serverIndex++
    if v.serverIndex < len(v.app.selectedServers) {
        nextServer := v.app.selectedServers[v.serverIndex]
        v.app.ShowServerConfig(nextServer)
    } else {
        v.app.ShowReview()
    }
}

func (v *ServerConfigView) skip() {
    // Move to next without saving
    v.serverIndex++
    if v.serverIndex < len(v.app.selectedServers) {
        nextServer := v.app.selectedServers[v.serverIndex]
        v.app.ShowServerConfig(nextServer)
    } else {
        v.app.ShowReview()
    }
}

func (v *ServerConfigView) cancel() {
    v.app.GoBack()
}

func (v *ServerConfigView) collectFormValues() {
    if len(v.server.Packages) == 0 {
        return
    }

    pkg := v.server.Packages[0]
    for i, envVar := range pkg.EnvironmentVariables {
        formItem := v.form.GetFormItem(i)
        
        var value string
        switch field := formItem.(type) {
        case *tview.InputField:
            value = field.GetText()
        }

        if value != "" {
            v.envValues[envVar.Name] = value
        }
    }
}

func (v *ServerConfigView) Layout() tview.Primitive {
    return v.form
}
```

#### 2.4 Review View (`review.go`)

```go
package tui

import (
    "fmt"

    "github.com/rivo/tview"
    "github.com/yourusername/mcpc/internal/config"
)

type ReviewView struct {
    app      *App
    textView *tview.TextView
}

func NewReviewView(app *App) *ReviewView {
    v := &ReviewView{
        app:      app,
        textView: tview.NewTextView(),
    }

    v.setupView()
    return v
}

func (v *ReviewView) setupView() {
    v.textView.SetBorder(true)
    v.textView.SetTitle("Review Configuration")
    v.textView.SetDynamicColors(true)

    // Build review text
    var text string
    text += "[yellow]Configured Servers:[white]\n\n"

    for name, cfg := range v.app.serverConfigs {
        text += fmt.Sprintf("[green]%s[white]\n", name)
        if cfg.Command != "" {
            text += fmt.Sprintf("  Command: %s\n", cfg.Command)
            text += fmt.Sprintf("  Args: %v\n", cfg.Args)
        }
        if cfg.URL != "" {
            text += fmt.Sprintf("  URL: %s\n", cfg.URL)
            text += fmt.Sprintf("  Transport: %s\n", cfg.Transport)
        }
        if len(cfg.Env) > 0 {
            text += "  Environment:\n"
            for k, v := range cfg.Env {
                text += fmt.Sprintf("    %s: %s\n", k, v)
            }
        }
        text += "\n"
    }

    text += "\n[yellow]Actions:[white]\n"
    text += "  [yellow]w[white]: Write to file\n"
    text += "  [yellow]t[white]: Save as template\n"
    text += "  [yellow]b[white]: Go back\n"
    text += "  [yellow]q[white]: Quit\n"

    v.textView.SetText(text)

    // Key handlers
    v.textView.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
        switch event.Rune() {
        case 'w':
            v.writeConfig()
            return nil
        case 't':
            v.app.ShowTemplateSave()
            return nil
        case 'b':
            v.app.GoBack()
            return nil
        case 'q':
            v.app.Stop()
            return nil
        }
        return event
    })
}

func (v *ReviewView) writeConfig() {
    // Create config
    mcpConfig := &config.MCPConfig{
        MCPServers: v.app.serverConfigs,
    }

    // Write to file
    writer := config.NewWriter(v.app.outputPath)
    if err := writer.Write(mcpConfig); err != nil {
        // Show error
        return
    }

    // Show success and quit
    modal := tview.NewModal().
        SetText(fmt.Sprintf("Configuration written to %s", v.app.outputPath)).
        AddButtons([]string{"OK"}).
        SetDoneFunc(func(buttonIndex int, buttonLabel string) {
            v.app.Stop()
        })

    v.app.pages.AddPage("success", modal, true, true)
}

func (v *ReviewView) Layout() tview.Primitive {
    return v.textView
}
```

#### 2.5 Template Dialogs

**template_save.go** and **template_load.go** - Similar patterns for saving/loading templates with forms and list views.

### Phase 3: CLI Commands

#### 3.1 Main Entry Point (`main.go`)

```go
package main

import (
    "fmt"
    "os"

    "github.com/urfave/cli/v3"
    "github.com/yourusername/mcpc/cmd"
)

func main() {
    app := &cli.Command{
        Name:  "mcpc",
        Usage: "MCP server configuration tool",
        Commands: []*cli.Command{
            cmd.InitCommand(),
            cmd.AddCommand(),
            cmd.ValidateCommand(),
            cmd.CacheCommand(),
            cmd.TemplateCommand(),
        },
        Flags: []cli.Flag{
            &cli.BoolFlag{
                Name:    "verbose",
                Aliases: []string{"v"},
                Usage:   "verbose output",
            },
            &cli.BoolFlag{
                Name:    "quiet",
                Aliases: []string{"q"},
                Usage:   "minimal output",
            },
        },
    }

    if err := app.Run(os.Args); err != nil {
        fmt.Fprintf(os.Stderr, "Error: %v\n", err)
        os.Exit(1)
    }
}
```

#### 3.2 Commands (`cmd/`)

**init.go**:
```go
package cmd

import (
    "path/filepath"

    "github.com/urfave/cli/v3"
    "github.com/yourusername/mcpc/internal/tui"
)

func InitCommand() *cli.Command {
    return &cli.Command{
        Name:      "init",
        Usage:     "Initialize .mcp.json interactively",
        ArgsUsage: "[directory]",
        Flags: []cli.Flag{
            &cli.StringFlag{
                Name:    "output",
                Aliases: []string{"o"},
                Usage:   "output file path",
                Value:   ".mcp.json",
            },
        },
        Action: func(ctx *cli.Context) error {
            dir := ctx.Args().Get(0)
            if dir == "" {
                dir = "."
            }

            outputPath := ctx.String("output")
            if !filepath.IsAbs(outputPath) {
                outputPath = filepath.Join(dir, outputPath)
            }

            app, err := tui.NewApp(outputPath)
            if err != nil {
                return err
            }

            return app.Run()
        },
    }
}
```

**add.go** - Non-interactive add command
**validate.go** - Validation command
**cache.go** - Cache management commands
**template.go** - Template management commands

### Phase 4: Testing & Polish

#### 4.1 Unit Tests
- Test registry client
- Test config transformation
- Test cache operations
- Test template operations
- Test validation logic

#### 4.2 Integration Tests
- Test full TUI workflows
- Test CLI commands end-to-end
- Test with real registry API

#### 4.3 Documentation
- README with installation instructions
- Usage examples
- Screenshots of TUI
- Configuration file format documentation

#### 4.4 Build & Distribution
```bash
# Build for multiple platforms
GOOS=linux GOARCH=amd64 go build -o mcpc-linux-amd64
GOOS=darwin GOARCH=amd64 go build -o mcpc-darwin-amd64
GOOS=darwin GOARCH=arm64 go build -o mcpc-darwin-arm64
GOOS=windows GOARCH=amd64 go build -o mcpc-windows-amd64.exe
```

## Development Workflow

### Getting Started
```bash
# Clone and setup
git clone <repo>
cd mcpc
go mod download

# Run in development
go run main.go init

# Build
go build -o mcpc

# Install locally
go install
```

### Testing
```bash
# Run tests
go test ./...

# Run with coverage
go test -cover ./...

# Run specific test
go test -v ./internal/registry
```

## Success Criteria

1. **Functional Requirements**
    - ✅ Fetch and display servers from registry API
    - ✅ Interactive server selection with TUI
    - ✅ Configuration forms for env vars and args
    - ✅ Generate valid .mcp.json files
    - ✅ Template save/load functionality
    - ✅ Caching with invalidation
    - ✅ Both interactive and non-interactive modes
    - ✅ Validation of existing configs

2. **User Experience**
    - ✅ Intuitive keyboard navigation
    - ✅ Clear visual feedback
    - ✅ Helpful error messages
    - ✅ Fast response times (with caching)

3. **Code Quality**
    - ✅ Well-structured, maintainable code
    - ✅ Comprehensive error handling
    - ✅ Unit test coverage
    - ✅ Clear documentation

## Future Enhancements

- **Auto-update**: Check for CLI updates
- **Server recommendations**: Suggest servers based on project
- **Workspace support**: Manage multiple .mcp.json files
- **Export to other formats**: Generate configs for different MCP clients
- **Server testing**: Test server connections before writing config
- **Interactive server preview**: Show server capabilities before selection
- **Diff view**: Compare changes before overwriting existing configs
- **Import from existing configs**: Parse and import from other formats

## Notes for Implementation

1. **Error Handling**: Always provide clear, actionable error messages
2. **Performance**: Cache aggressively, paginate large lists
3. **UX**: Use colors and formatting to make TUI intuitive
4. **Flexibility**: Allow users to override defaults with flags
5. **Standards**: Follow XDG, JSON schema standards
6. **Testing**: Test with real registry API early and often
7. **Documentation**: Keep README and inline docs up to date

---

This plan provides a complete roadmap for building the MCP CLI tool. Start with Phase 1 (Core Infrastructure), then move to Phase 2 (TUI), Phase 3 (CLI Commands), and finally Phase 4 (Testing & Polish).