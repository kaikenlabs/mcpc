package config

// MCPConfig represents the root .mcp.json structure
type MCPConfig struct {
	MCPServers map[string]*ServerConfig `json:"mcpServers"`
}

// ServerConfig represents a single server configuration
type ServerConfig struct {
	Command   string            `json:"command,omitempty"`
	Args      []string          `json:"args,omitempty"`
	Env       map[string]string `json:"env,omitempty"`
	URL       string            `json:"url,omitempty"`
	Transport string            `json:"transport,omitempty"`
}

// NewMCPConfig creates a new empty MCP configuration
func NewMCPConfig() *MCPConfig {
	return &MCPConfig{
		MCPServers: make(map[string]*ServerConfig),
	}
}

// AddServer adds a server configuration
func (c *MCPConfig) AddServer(name string, server *ServerConfig) {
	if c.MCPServers == nil {
		c.MCPServers = make(map[string]*ServerConfig)
	}
	c.MCPServers[name] = server
}

// RemoveServer removes a server configuration
func (c *MCPConfig) RemoveServer(name string) {
	delete(c.MCPServers, name)
}

// HasServer checks if a server exists
func (c *MCPConfig) HasServer(name string) bool {
	_, ok := c.MCPServers[name]
	return ok
}
