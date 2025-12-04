package registry

import (
	"fmt"

	"mcpc/internal/config"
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
		case "docker", "oci":
			cfg.Command = "docker"
			// Use runtimeArguments if provided, otherwise use defaults
			if len(pkg.RuntimeArguments) > 0 {
				cfg.Args = []string{}
				for _, arg := range pkg.RuntimeArguments {
					switch arg.Type {
					case "positional":
						if arg.Value != "" {
							cfg.Args = append(cfg.Args, arg.Value)
						} else if arg.Default != "" {
							cfg.Args = append(cfg.Args, arg.Default)
						}
					case "named":
						cfg.Args = append(cfg.Args, arg.Name)
						if arg.Value != "" {
							cfg.Args = append(cfg.Args, arg.Value)
						} else if arg.Default != "" {
							cfg.Args = append(cfg.Args, arg.Default)
						}
					}
				}
				// Append the image identifier
				cfg.Args = append(cfg.Args, pkg.Identifier)
			} else {
				// Default docker run arguments
				cfg.Args = []string{"run", "--rm", "-i", "--network", "host", pkg.Identifier}
			}
		case "custom":
			// Custom servers use Identifier as the command directly
			cfg.Command = pkg.Identifier
			cfg.Args = []string{}
			// Add args from PackageArguments
			for _, arg := range pkg.PackageArguments {
				if arg.Value != "" {
					cfg.Args = append(cfg.Args, arg.Value)
				}
			}
		default:
			return nil, fmt.Errorf("unsupported registry type: %s", pkg.RegistryType)
		}

		// Add package arguments (skip for custom since they're already handled)
		if pkg.RegistryType != "custom" {
			for _, arg := range pkg.PackageArguments {
				switch arg.Type {
				case "positional":
					if arg.Value != "" {
						cfg.Args = append(cfg.Args, arg.Value)
					} else if arg.Default != "" {
						cfg.Args = append(cfg.Args, arg.Default)
					}
				case "named":
					cfg.Args = append(cfg.Args, arg.Name)
					if arg.Value != "" {
						cfg.Args = append(cfg.Args, arg.Value)
					} else if arg.Default != "" {
						cfg.Args = append(cfg.Args, arg.Default)
					}
				}
			}
		}

		// Add environment variables
		for _, envVar := range pkg.EnvironmentVariables {
			if val, ok := envValues[envVar.Name]; ok && val != "" {
				cfg.Env[envVar.Name] = val
			} else if envVar.IsRequired {
				// For required env vars without values, add placeholder
				cfg.Env[envVar.Name] = ""
			}
		}
	}

	// Handle remotes (SSE/HTTP transport)
	if len(server.Remotes) > 0 && cfg.Command == "" {
		remote := server.Remotes[0] // Use first remote
		cfg.URL = remote.URL
		cfg.Transport = remote.Type
	}

	// Clean up empty env map
	if len(cfg.Env) == 0 {
		cfg.Env = nil
	}

	return cfg, nil
}

// GetServerDisplayName returns a display-friendly name for a server
func GetServerDisplayName(server *Server) string {
	if server.Name != "" {
		return server.Name
	}
	return server.ID
}

// GetServerType returns the type of server (npm, pypi, docker, remote, etc.)
func GetServerType(server *Server) string {
	if len(server.Packages) > 0 {
		return server.Packages[0].RegistryType
	}
	if len(server.Remotes) > 0 {
		return server.Remotes[0].Type
	}
	return "unknown"
}
