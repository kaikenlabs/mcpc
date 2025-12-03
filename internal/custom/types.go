package custom

import "mcpc/internal/registry"

// Server represents a user-defined custom MCP server
type Server struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Type        string `json:"type"` // "stdio" or "remote"

	// For stdio type
	Command string   `json:"command,omitempty"`
	Args    []string `json:"args,omitempty"`

	// For remote type
	URL       string `json:"url,omitempty"`
	Transport string `json:"transport,omitempty"` // "sse", "http", "streamable-http"

	// Common
	Env map[string]string `json:"env,omitempty"`
}

// ToRegistryServer converts a custom server to a registry.Server for display
func (s *Server) ToRegistryServer() registry.Server {
	server := registry.Server{
		ID:          "custom:" + s.Name,
		Name:        s.Name,
		Title:       s.Name,
		Description: s.Description,
		Version:     "custom",
		IsLatest:    true,
	}

	if s.Type == "stdio" {
		// Build environment variables from the Env map
		envVars := make([]registry.EnvironmentVariable, 0, len(s.Env))
		for k := range s.Env {
			envVars = append(envVars, registry.EnvironmentVariable{
				Name:       k,
				IsRequired: false,
			})
		}

		// Build package arguments from Args
		pkgArgs := make([]registry.PackageArgument, 0, len(s.Args))
		for _, arg := range s.Args {
			pkgArgs = append(pkgArgs, registry.PackageArgument{
				Type:  "positional",
				Value: arg,
			})
		}

		server.Packages = []registry.Package{{
			RegistryType: "custom",
			Identifier:   s.Command,
			Transport: registry.Transport{
				Type: "stdio",
			},
			EnvironmentVariables: envVars,
			PackageArguments:     pkgArgs,
		}}
	} else {
		server.Remotes = []registry.Remote{{
			Type: s.Transport,
			URL:  s.URL,
		}}
	}

	return server
}

// NewStdioServer creates a new stdio-based custom server
func NewStdioServer(name, description, command string, args []string, env map[string]string) *Server {
	return &Server{
		Name:        name,
		Description: description,
		Type:        "stdio",
		Command:     command,
		Args:        args,
		Env:         env,
	}
}

// NewRemoteServer creates a new remote custom server
func NewRemoteServer(name, description, url, transport string, env map[string]string) *Server {
	return &Server{
		Name:        name,
		Description: description,
		Type:        "remote",
		URL:         url,
		Transport:   transport,
		Env:         env,
	}
}
