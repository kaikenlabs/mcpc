package config

import (
	"encoding/json"
	"fmt"
	"os"
)

// ValidationError represents a validation error
type ValidationError struct {
	Server  string
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	if e.Server != "" {
		return fmt.Sprintf("server %s: %s", e.Server, e.Message)
	}
	return e.Message
}

// ValidationResult contains all validation errors
type ValidationResult struct {
	Errors []ValidationError
}

// IsValid returns true if there are no validation errors
func (r *ValidationResult) IsValid() bool {
	return len(r.Errors) == 0
}

// AddError adds a validation error
func (r *ValidationResult) AddError(server, field, message string) {
	r.Errors = append(r.Errors, ValidationError{
		Server:  server,
		Field:   field,
		Message: message,
	})
}

// Validator validates .mcp.json files
type Validator struct{}

// NewValidator creates a new validator
func NewValidator() *Validator {
	return &Validator{}
}

// ValidateFile validates a .mcp.json file
func (v *Validator) ValidateFile(filePath string) (*ValidationResult, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	return v.ValidateBytes(data)
}

// ValidateBytes validates JSON bytes
func (v *Validator) ValidateBytes(data []byte) (*ValidationResult, error) {
	result := &ValidationResult{}

	var cfg MCPConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		result.AddError("", "json", fmt.Sprintf("invalid JSON: %v", err))
		return result, nil
	}

	if cfg.MCPServers == nil {
		result.AddError("", "mcpServers", "missing mcpServers field")
		return result, nil
	}

	// Validate each server
	for name, server := range cfg.MCPServers {
		v.validateServer(name, server, result)
	}

	return result, nil
}

// ValidateConfig validates an MCPConfig struct
func (v *Validator) ValidateConfig(cfg *MCPConfig) *ValidationResult {
	result := &ValidationResult{}

	if cfg.MCPServers == nil {
		result.AddError("", "mcpServers", "missing mcpServers field")
		return result
	}

	for name, server := range cfg.MCPServers {
		v.validateServer(name, server, result)
	}

	return result
}

func (v *Validator) validateServer(name string, server *ServerConfig, result *ValidationResult) {
	if server == nil {
		result.AddError(name, "", "server configuration is null")
		return
	}

	hasCommand := server.Command != ""
	hasURL := server.URL != ""

	if !hasCommand && !hasURL {
		result.AddError(name, "command/url", "must have either command or url")
		return
	}

	if hasCommand && hasURL {
		result.AddError(name, "command/url", "cannot have both command and url")
		return
	}

	// Validate command-based config
	// Command is present, args are optional (no additional validation needed)

	// Validate URL-based config
	if hasURL {
		if server.Transport == "" {
			result.AddError(name, "transport", "url requires transport field")
		} else if server.Transport != "sse" && server.Transport != "http" && server.Transport != "streamable-http" {
			result.AddError(name, "transport", fmt.Sprintf("invalid transport: %s (must be 'sse', 'http', or 'streamable-http')", server.Transport))
		}
	}
}
