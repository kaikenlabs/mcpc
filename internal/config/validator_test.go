package config

import (
	"testing"
)

func TestValidateBytes(t *testing.T) {
	tests := []struct {
		name       string
		input      []byte
		wantValid  bool
		wantErrors []string // partial matches for error messages
	}{
		{
			name: "valid config with command",
			input: []byte(`{
				"mcpServers": {
					"test-server": {
						"command": "npx",
						"args": ["-y", "test-package"]
					}
				}
			}`),
			wantValid:  true,
			wantErrors: nil,
		},
		{
			name: "valid config with url and transport",
			input: []byte(`{
				"mcpServers": {
					"remote-server": {
						"url": "https://example.com/mcp",
						"transport": "sse"
					}
				}
			}`),
			wantValid:  true,
			wantErrors: nil,
		},
		{
			name: "valid config with http transport",
			input: []byte(`{
				"mcpServers": {
					"http-server": {
						"url": "https://example.com/mcp",
						"transport": "http"
					}
				}
			}`),
			wantValid:  true,
			wantErrors: nil,
		},
		{
			name: "valid config with streamable-http transport",
			input: []byte(`{
				"mcpServers": {
					"streamable-server": {
						"url": "https://example.com/mcp",
						"transport": "streamable-http"
					}
				}
			}`),
			wantValid:  true,
			wantErrors: nil,
		},
		{
			name: "valid config with environment variables",
			input: []byte(`{
				"mcpServers": {
					"test-server": {
						"command": "npx",
						"args": ["-y", "test-package"],
						"env": {
							"API_KEY": "secret"
						}
					}
				}
			}`),
			wantValid:  true,
			wantErrors: nil,
		},
		{
			name: "valid config with multiple servers",
			input: []byte(`{
				"mcpServers": {
					"server1": {"command": "cmd1"},
					"server2": {"command": "cmd2"},
					"server3": {"url": "https://example.com", "transport": "sse"}
				}
			}`),
			wantValid:  true,
			wantErrors: nil,
		},
		{
			name:       "invalid JSON syntax",
			input:      []byte(`{not valid json}`),
			wantValid:  false,
			wantErrors: []string{"invalid JSON"},
		},
		{
			name:       "missing mcpServers field",
			input:      []byte(`{}`),
			wantValid:  false,
			wantErrors: []string{"missing mcpServers field"},
		},
		{
			name: "null mcpServers field",
			input: []byte(`{
				"mcpServers": null
			}`),
			wantValid:  false,
			wantErrors: []string{"missing mcpServers field"},
		},
		{
			name: "server with null config",
			input: []byte(`{
				"mcpServers": {
					"null-server": null
				}
			}`),
			wantValid:  false,
			wantErrors: []string{"server configuration is null"},
		},
		{
			name: "server with neither command nor url",
			input: []byte(`{
				"mcpServers": {
					"empty-server": {}
				}
			}`),
			wantValid:  false,
			wantErrors: []string{"must have either command or url"},
		},
		{
			name: "server with both command and url",
			input: []byte(`{
				"mcpServers": {
					"both-server": {
						"command": "npx",
						"url": "https://example.com"
					}
				}
			}`),
			wantValid:  false,
			wantErrors: []string{"cannot have both command and url"},
		},
		{
			name: "url without transport",
			input: []byte(`{
				"mcpServers": {
					"remote-server": {
						"url": "https://example.com/mcp"
					}
				}
			}`),
			wantValid:  false,
			wantErrors: []string{"url requires transport field"},
		},
		{
			name: "url with invalid transport",
			input: []byte(`{
				"mcpServers": {
					"remote-server": {
						"url": "https://example.com/mcp",
						"transport": "websocket"
					}
				}
			}`),
			wantValid:  false,
			wantErrors: []string{"invalid transport: websocket"},
		},
		{
			name: "multiple errors in different servers",
			input: []byte(`{
				"mcpServers": {
					"empty-server": {},
					"bad-transport": {
						"url": "https://example.com",
						"transport": "invalid"
					}
				}
			}`),
			wantValid:  false,
			wantErrors: []string{"must have either command or url", "invalid transport"},
		},
	}

	validator := NewValidator()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := validator.ValidateBytes(tt.input)
			if err != nil {
				t.Fatalf("ValidateBytes() returned error: %v", err)
			}

			if result.IsValid() != tt.wantValid {
				t.Errorf("IsValid() = %v, want %v", result.IsValid(), tt.wantValid)
				if !tt.wantValid {
					t.Logf("Errors: %+v", result.Errors)
				}
			}

			if !tt.wantValid && len(tt.wantErrors) > 0 {
				for _, wantErr := range tt.wantErrors {
					found := false
					for _, err := range result.Errors {
						if containsSubstring(err.Message, wantErr) {
							found = true
							break
						}
					}
					if !found {
						t.Errorf("Expected error containing %q, got errors: %+v", wantErr, result.Errors)
					}
				}
			}
		})
	}
}

func TestValidateConfig(t *testing.T) {
	tests := []struct {
		name       string
		config     *MCPConfig
		wantValid  bool
		wantErrors []string
	}{
		{
			name: "valid config with command",
			config: &MCPConfig{
				MCPServers: map[string]*ServerConfig{
					"test": {Command: "npx", Args: []string{"-y", "pkg"}},
				},
			},
			wantValid:  true,
			wantErrors: nil,
		},
		{
			name: "valid config with url",
			config: &MCPConfig{
				MCPServers: map[string]*ServerConfig{
					"test": {URL: "https://example.com", Transport: "sse"},
				},
			},
			wantValid:  true,
			wantErrors: nil,
		},
		{
			name: "nil mcpServers",
			config: &MCPConfig{
				MCPServers: nil,
			},
			wantValid:  false,
			wantErrors: []string{"missing mcpServers field"},
		},
		{
			name: "nil server config",
			config: &MCPConfig{
				MCPServers: map[string]*ServerConfig{
					"test": nil,
				},
			},
			wantValid:  false,
			wantErrors: []string{"server configuration is null"},
		},
		{
			name: "empty server config",
			config: &MCPConfig{
				MCPServers: map[string]*ServerConfig{
					"test": {},
				},
			},
			wantValid:  false,
			wantErrors: []string{"must have either command or url"},
		},
		{
			name: "both command and url",
			config: &MCPConfig{
				MCPServers: map[string]*ServerConfig{
					"test": {Command: "cmd", URL: "https://example.com"},
				},
			},
			wantValid:  false,
			wantErrors: []string{"cannot have both command and url"},
		},
		{
			name: "url without transport",
			config: &MCPConfig{
				MCPServers: map[string]*ServerConfig{
					"test": {URL: "https://example.com"},
				},
			},
			wantValid:  false,
			wantErrors: []string{"url requires transport field"},
		},
		{
			name: "invalid transport",
			config: &MCPConfig{
				MCPServers: map[string]*ServerConfig{
					"test": {URL: "https://example.com", Transport: "grpc"},
				},
			},
			wantValid:  false,
			wantErrors: []string{"invalid transport"},
		},
	}

	validator := NewValidator()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := validator.ValidateConfig(tt.config)

			if result.IsValid() != tt.wantValid {
				t.Errorf("IsValid() = %v, want %v", result.IsValid(), tt.wantValid)
				if !tt.wantValid {
					t.Logf("Errors: %+v", result.Errors)
				}
			}

			if !tt.wantValid && len(tt.wantErrors) > 0 {
				for _, wantErr := range tt.wantErrors {
					found := false
					for _, err := range result.Errors {
						if containsSubstring(err.Message, wantErr) {
							found = true
							break
						}
					}
					if !found {
						t.Errorf("Expected error containing %q, got errors: %+v", wantErr, result.Errors)
					}
				}
			}
		})
	}
}

func TestValidationResult_AddError(t *testing.T) {
	result := &ValidationResult{}

	if !result.IsValid() {
		t.Error("New ValidationResult should be valid")
	}

	result.AddError("server1", "command", "missing command")

	if result.IsValid() {
		t.Error("ValidationResult with errors should not be valid")
	}

	if len(result.Errors) != 1 {
		t.Errorf("Expected 1 error, got %d", len(result.Errors))
	}

	if result.Errors[0].Server != "server1" {
		t.Errorf("Server = %q, want %q", result.Errors[0].Server, "server1")
	}

	if result.Errors[0].Field != "command" {
		t.Errorf("Field = %q, want %q", result.Errors[0].Field, "command")
	}

	if result.Errors[0].Message != "missing command" {
		t.Errorf("Message = %q, want %q", result.Errors[0].Message, "missing command")
	}
}

func TestValidationError_Error(t *testing.T) {
	tests := []struct {
		name string
		err  ValidationError
		want string
	}{
		{
			name: "error with server name",
			err:  ValidationError{Server: "my-server", Message: "invalid config"},
			want: "server my-server: invalid config",
		},
		{
			name: "error without server name",
			err:  ValidationError{Server: "", Message: "missing field"},
			want: "missing field",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.err.Error()
			if got != tt.want {
				t.Errorf("Error() = %q, want %q", got, tt.want)
			}
		})
	}
}

// Helper function for substring matching
func containsSubstring(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) == 0 ||
		(len(s) > 0 && len(substr) > 0 && findSubstring(s, substr)))
}

func findSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
