package registry

import (
	"testing"

	"mcpc/internal/config"
)

func TestTransformToConfig(t *testing.T) {
	tests := []struct {
		name      string
		server    *Server
		envValues map[string]string
		want      *config.ServerConfig
		wantErr   bool
		errMsg    string
	}{
		{
			name: "npm package generates npx command",
			server: &Server{
				ID:   "test-server",
				Name: "test",
				Packages: []Package{
					{
						RegistryType: "npm",
						Identifier:   "@modelcontextprotocol/server-filesystem",
					},
				},
			},
			envValues: nil,
			want: &config.ServerConfig{
				Command: "npx",
				Args:    []string{"-y", "@modelcontextprotocol/server-filesystem"},
			},
			wantErr: false,
		},
		{
			name: "pypi package generates uvx command",
			server: &Server{
				ID:   "test-server",
				Name: "test",
				Packages: []Package{
					{
						RegistryType: "pypi",
						Identifier:   "mcp-server-fetch",
					},
				},
			},
			envValues: nil,
			want: &config.ServerConfig{
				Command: "uvx",
				Args:    []string{"mcp-server-fetch"},
			},
			wantErr: false,
		},
		{
			name: "nuget package generates dotnet command",
			server: &Server{
				ID:   "test-server",
				Name: "test",
				Packages: []Package{
					{
						RegistryType: "nuget",
						Identifier:   "McpServer.Example",
					},
				},
			},
			envValues: nil,
			want: &config.ServerConfig{
				Command: "dotnet",
				Args:    []string{"tool", "run", "McpServer.Example"},
			},
			wantErr: false,
		},
		{
			name: "docker package generates docker run command",
			server: &Server{
				ID:   "test-server",
				Name: "test",
				Packages: []Package{
					{
						RegistryType: "docker",
						Identifier:   "mcp/server:latest",
					},
				},
			},
			envValues: nil,
			want: &config.ServerConfig{
				Command: "docker",
				Args:    []string{"run", "--rm", "-i", "--network", "host", "mcp/server:latest"},
			},
			wantErr: false,
		},
		{
			name: "oci package generates docker run command",
			server: &Server{
				ID:   "test-server",
				Name: "test",
				Packages: []Package{
					{
						RegistryType: "oci",
						Identifier:   "ghcr.io/example/mcp-server:v1.0",
					},
				},
			},
			envValues: nil,
			want: &config.ServerConfig{
				Command: "docker",
				Args:    []string{"run", "--rm", "-i", "--network", "host", "ghcr.io/example/mcp-server:v1.0"},
			},
			wantErr: false,
		},
		{
			name: "oci package with runtimeArguments uses custom args",
			server: &Server{
				ID:   "test-server",
				Name: "test",
				Packages: []Package{
					{
						RegistryType: "oci",
						Identifier:   "ghcr.io/example/mcp-server:v1.0",
						RuntimeArguments: []PackageArgument{
							{Type: "positional", Value: "run"},
							{Type: "positional", Value: "--rm"},
							{Type: "positional", Value: "-i"},
							{Type: "named", Name: "-v", Value: "/data:/data"},
						},
					},
				},
			},
			envValues: nil,
			want: &config.ServerConfig{
				Command: "docker",
				Args:    []string{"run", "--rm", "-i", "-v", "/data:/data", "ghcr.io/example/mcp-server:v1.0"},
			},
			wantErr: false,
		},
		{
			name: "docker package with runtimeArguments uses custom args",
			server: &Server{
				ID:   "test-server",
				Name: "test",
				Packages: []Package{
					{
						RegistryType: "docker",
						Identifier:   "mcp/custom:latest",
						RuntimeArguments: []PackageArgument{
							{Type: "positional", Value: "run"},
							{Type: "positional", Value: "-it"},
							{Type: "named", Name: "--network", Value: "bridge"},
						},
					},
				},
			},
			envValues: nil,
			want: &config.ServerConfig{
				Command: "docker",
				Args:    []string{"run", "-it", "--network", "bridge", "mcp/custom:latest"},
			},
			wantErr: false,
		},
		{
			name: "custom package uses identifier as command",
			server: &Server{
				ID:   "test-server",
				Name: "test",
				Packages: []Package{
					{
						RegistryType: "custom",
						Identifier:   "/usr/local/bin/my-server",
						PackageArguments: []PackageArgument{
							{Type: "positional", Value: "--stdio"},
						},
					},
				},
			},
			envValues: nil,
			want: &config.ServerConfig{
				Command: "/usr/local/bin/my-server",
				Args:    []string{"--stdio"},
			},
			wantErr: false,
		},
		{
			name: "unsupported registry type returns error",
			server: &Server{
				ID:   "test-server",
				Name: "test",
				Packages: []Package{
					{
						RegistryType: "unsupported",
						Identifier:   "some-package",
					},
				},
			},
			envValues: nil,
			want:      nil,
			wantErr:   true,
			errMsg:    "unsupported registry type: unsupported",
		},
		{
			name: "environment variables are included when provided",
			server: &Server{
				ID:   "test-server",
				Name: "test",
				Packages: []Package{
					{
						RegistryType: "npm",
						Identifier:   "test-server",
						EnvironmentVariables: []EnvironmentVariable{
							{Name: "API_KEY", IsRequired: true},
							{Name: "OPTIONAL_VAR", IsRequired: false},
						},
					},
				},
			},
			envValues: map[string]string{
				"API_KEY": "secret-key",
			},
			want: &config.ServerConfig{
				Command: "npx",
				Args:    []string{"-y", "test-server"},
				Env: map[string]string{
					"API_KEY": "secret-key",
				},
			},
			wantErr: false,
		},
		{
			name: "required env var without value gets empty placeholder",
			server: &Server{
				ID:   "test-server",
				Name: "test",
				Packages: []Package{
					{
						RegistryType: "npm",
						Identifier:   "test-server",
						EnvironmentVariables: []EnvironmentVariable{
							{Name: "REQUIRED_KEY", IsRequired: true},
						},
					},
				},
			},
			envValues: map[string]string{},
			want: &config.ServerConfig{
				Command: "npx",
				Args:    []string{"-y", "test-server"},
				Env: map[string]string{
					"REQUIRED_KEY": "",
				},
			},
			wantErr: false,
		},
		{
			name: "positional argument with value",
			server: &Server{
				ID:   "test-server",
				Name: "test",
				Packages: []Package{
					{
						RegistryType: "npm",
						Identifier:   "test-server",
						PackageArguments: []PackageArgument{
							{Type: "positional", Value: "/path/to/dir"},
						},
					},
				},
			},
			envValues: nil,
			want: &config.ServerConfig{
				Command: "npx",
				Args:    []string{"-y", "test-server", "/path/to/dir"},
			},
			wantErr: false,
		},
		{
			name: "positional argument with default",
			server: &Server{
				ID:   "test-server",
				Name: "test",
				Packages: []Package{
					{
						RegistryType: "npm",
						Identifier:   "test-server",
						PackageArguments: []PackageArgument{
							{Type: "positional", Default: "/default/path"},
						},
					},
				},
			},
			envValues: nil,
			want: &config.ServerConfig{
				Command: "npx",
				Args:    []string{"-y", "test-server", "/default/path"},
			},
			wantErr: false,
		},
		{
			name: "named argument with value",
			server: &Server{
				ID:   "test-server",
				Name: "test",
				Packages: []Package{
					{
						RegistryType: "npm",
						Identifier:   "test-server",
						PackageArguments: []PackageArgument{
							{Type: "named", Name: "--config", Value: "config.json"},
						},
					},
				},
			},
			envValues: nil,
			want: &config.ServerConfig{
				Command: "npx",
				Args:    []string{"-y", "test-server", "--config", "config.json"},
			},
			wantErr: false,
		},
		{
			name: "remote SSE transport",
			server: &Server{
				ID:   "test-server",
				Name: "test",
				Remotes: []Remote{
					{
						Type: "sse",
						URL:  "https://example.com/mcp/sse",
					},
				},
			},
			envValues: nil,
			want: &config.ServerConfig{
				URL:       "https://example.com/mcp/sse",
				Transport: "sse",
			},
			wantErr: false,
		},
		{
			name: "remote HTTP transport",
			server: &Server{
				ID:   "test-server",
				Name: "test",
				Remotes: []Remote{
					{
						Type: "http",
						URL:  "https://example.com/mcp",
					},
				},
			},
			envValues: nil,
			want: &config.ServerConfig{
				URL:       "https://example.com/mcp",
				Transport: "http",
			},
			wantErr: false,
		},
		{
			name: "package takes precedence over remote",
			server: &Server{
				ID:   "test-server",
				Name: "test",
				Packages: []Package{
					{
						RegistryType: "npm",
						Identifier:   "test-server",
					},
				},
				Remotes: []Remote{
					{
						Type: "sse",
						URL:  "https://example.com/mcp/sse",
					},
				},
			},
			envValues: nil,
			want: &config.ServerConfig{
				Command: "npx",
				Args:    []string{"-y", "test-server"},
			},
			wantErr: false,
		},
		{
			name: "server with no packages or remotes",
			server: &Server{
				ID:   "test-server",
				Name: "test",
			},
			envValues: nil,
			want:      &config.ServerConfig{},
			wantErr:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := TransformToConfig(tt.server, tt.envValues)

			if tt.wantErr {
				if err == nil {
					t.Errorf("TransformToConfig() expected error, got nil")
					return
				}
				if tt.errMsg != "" && err.Error() != tt.errMsg {
					t.Errorf("TransformToConfig() error = %q, want %q", err.Error(), tt.errMsg)
				}
				return
			}

			if err != nil {
				t.Errorf("TransformToConfig() unexpected error: %v", err)
				return
			}

			if got.Command != tt.want.Command {
				t.Errorf("Command = %q, want %q", got.Command, tt.want.Command)
			}

			if !equalStringSlice(got.Args, tt.want.Args) {
				t.Errorf("Args = %v, want %v", got.Args, tt.want.Args)
			}

			if got.URL != tt.want.URL {
				t.Errorf("URL = %q, want %q", got.URL, tt.want.URL)
			}

			if got.Transport != tt.want.Transport {
				t.Errorf("Transport = %q, want %q", got.Transport, tt.want.Transport)
			}

			if !equalStringMap(got.Env, tt.want.Env) {
				t.Errorf("Env = %v, want %v", got.Env, tt.want.Env)
			}
		})
	}
}

func TestGetServerType(t *testing.T) {
	tests := []struct {
		name   string
		server *Server
		want   string
	}{
		{
			name: "server with npm package",
			server: &Server{
				Packages: []Package{
					{RegistryType: "npm"},
				},
			},
			want: "npm",
		},
		{
			name: "server with pypi package",
			server: &Server{
				Packages: []Package{
					{RegistryType: "pypi"},
				},
			},
			want: "pypi",
		},
		{
			name: "server with oci package",
			server: &Server{
				Packages: []Package{
					{RegistryType: "oci"},
				},
			},
			want: "oci",
		},
		{
			name: "server with remote only",
			server: &Server{
				Remotes: []Remote{
					{Type: "sse"},
				},
			},
			want: "sse",
		},
		{
			name: "server with neither packages nor remotes",
			server: &Server{
				ID:   "empty-server",
				Name: "empty",
			},
			want: "unknown",
		},
		{
			name: "package takes precedence over remote",
			server: &Server{
				Packages: []Package{
					{RegistryType: "docker"},
				},
				Remotes: []Remote{
					{Type: "http"},
				},
			},
			want: "docker",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := GetServerType(tt.server)
			if got != tt.want {
				t.Errorf("GetServerType() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestGetServerDisplayName(t *testing.T) {
	tests := []struct {
		name   string
		server *Server
		want   string
	}{
		{
			name: "returns name when set",
			server: &Server{
				ID:   "io.github.example/server",
				Name: "example-server",
			},
			want: "example-server",
		},
		{
			name: "returns ID when name is empty",
			server: &Server{
				ID:   "io.github.example/server",
				Name: "",
			},
			want: "io.github.example/server",
		},
		{
			name: "returns ID when name is not set",
			server: &Server{
				ID: "io.github.example/server",
			},
			want: "io.github.example/server",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := GetServerDisplayName(tt.server)
			if got != tt.want {
				t.Errorf("GetServerDisplayName() = %q, want %q", got, tt.want)
			}
		})
	}
}

// Helper functions for comparison

func equalStringSlice(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func equalStringMap(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if bv, ok := b[k]; !ok || bv != v {
			return false
		}
	}
	return true
}
