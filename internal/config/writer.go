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

// NewWriter creates a new config writer
func NewWriter(outputPath string) *Writer {
	return &Writer{outputPath: outputPath}
}

// Write writes the configuration to file
func (w *Writer) Write(cfg *MCPConfig) error {
	// Ensure directory exists
	dir := filepath.Dir(w.outputPath)
	if dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("failed to create directory: %w", err)
		}
	}

	// Marshal with indentation
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	// Add trailing newline
	data = append(data, '\n')

	// Write to file
	if err := os.WriteFile(w.outputPath, data, 0o644); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	return nil
}

// Read reads an existing configuration file
func (w *Writer) Read() (*MCPConfig, error) {
	data, err := os.ReadFile(w.outputPath)
	if err != nil {
		if os.IsNotExist(err) {
			return NewMCPConfig(), nil
		}
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	var cfg MCPConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	if cfg.MCPServers == nil {
		cfg.MCPServers = make(map[string]*ServerConfig)
	}

	return &cfg, nil
}

// Merge merges new servers into existing config
func (w *Writer) Merge(newServers map[string]*ServerConfig) error {
	existing, err := w.Read()
	if err != nil {
		return err
	}

	// Merge new servers
	for name, cfg := range newServers {
		existing.MCPServers[name] = cfg
	}

	return w.Write(existing)
}

// Exists checks if the config file exists
func (w *Writer) Exists() bool {
	_, err := os.Stat(w.outputPath)
	return err == nil
}

// Path returns the output path
func (w *Writer) Path() string {
	return w.outputPath
}
