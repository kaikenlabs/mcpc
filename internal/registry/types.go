package registry

// ServerWrapper wraps a server with metadata as returned by the API
type ServerWrapper struct {
	Server Server      `json:"server"`
	Meta   *ServerMeta `json:"_meta,omitempty"`
}

// ServerMeta contains metadata about the server entry
type ServerMeta struct {
	Official *OfficialMeta `json:"io.modelcontextprotocol.registry/official,omitempty"`
}

// OfficialMeta contains official registry metadata
type OfficialMeta struct {
	Status      string `json:"status"`
	PublishedAt string `json:"publishedAt"`
	UpdatedAt   string `json:"updatedAt"`
	IsLatest    bool   `json:"isLatest"`
}

// ServerListResponse represents the paginated response from the registry API
type ServerListResponse struct {
	Servers  []ServerWrapper   `json:"servers"`
	Metadata *ResponseMetadata `json:"metadata,omitempty"`
}

// ResponseMetadata contains pagination metadata
type ResponseMetadata struct {
	NextCursor *string `json:"nextCursor,omitempty"`
	Count      int     `json:"count,omitempty"`
}

// Server represents an MCP server from the registry
type Server struct {
	ID          string     `json:"id"`
	Name        string     `json:"name"`
	Title       string     `json:"title,omitempty"`
	Description string     `json:"description"`
	Status      string     `json:"status"`
	Version     string     `json:"version"`
	Packages    []Package  `json:"packages"`
	Remotes     []Remote   `json:"remotes,omitempty"`
	Repository  Repository `json:"repository,omitempty"`
	IsLatest    bool       `json:"isLatest,omitempty"`
}

// DisplayName returns the title if available, otherwise the name
func (s *Server) DisplayName() string {
	if s.Title != "" {
		return s.Title
	}
	return s.Name
}

// Package represents a package distribution for an MCP server
type Package struct {
	RegistryType         string                `json:"registryType"`
	Identifier           string                `json:"identifier"`
	Version              string                `json:"version"`
	Transport            Transport             `json:"transport"`
	RuntimeHint          string                `json:"runtimeHint,omitempty"`
	RuntimeArguments     []PackageArgument     `json:"runtimeArguments,omitempty"`
	EnvironmentVariables []EnvironmentVariable `json:"environmentVariables,omitempty"`
	PackageArguments     []PackageArgument     `json:"packageArguments,omitempty"`
}

// Transport represents the transport configuration
type Transport struct {
	Type string `json:"type"` // "stdio", "sse", "http", "streamable-http"
}

// EnvironmentVariable represents an environment variable configuration
type EnvironmentVariable struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	IsRequired  bool   `json:"isRequired"`
	IsSecret    bool   `json:"isSecret"`
}

// PackageArgument represents a command-line argument for a package
type PackageArgument struct {
	Type        string   `json:"type"` // "positional", "named"
	Name        string   `json:"name,omitempty"`
	Value       string   `json:"value,omitempty"`
	Description string   `json:"description,omitempty"`
	Default     string   `json:"default,omitempty"`
	Choices     []string `json:"choices,omitempty"`
}

// Remote represents a remote server endpoint
type Remote struct {
	Type string `json:"type"` // "sse", "http"
	URL  string `json:"url"`
}

// Repository represents the source repository information
type Repository struct {
	URL    string `json:"url"`
	Source string `json:"source"`
}
