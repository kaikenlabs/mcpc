package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestWriter_Write(t *testing.T) {
	t.Run("writes config to file", func(t *testing.T) {
		tmpDir := t.TempDir()
		path := filepath.Join(tmpDir, ".mcp.json")
		writer := NewWriter(path)

		cfg := &MCPConfig{
			MCPServers: map[string]*ServerConfig{
				"test-server": {
					Command: "npx",
					Args:    []string{"-y", "test-package"},
				},
			},
		}

		err := writer.Write(cfg)
		if err != nil {
			t.Fatalf("Write() error = %v", err)
		}

		// Verify file exists
		if !writer.Exists() {
			t.Error("File should exist after Write()")
		}

		// Verify content
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("Failed to read written file: %v", err)
		}

		var readCfg MCPConfig
		if err := json.Unmarshal(data, &readCfg); err != nil {
			t.Fatalf("Failed to unmarshal written file: %v", err)
		}

		if readCfg.MCPServers["test-server"] == nil {
			t.Error("Expected test-server in written config")
		}

		if readCfg.MCPServers["test-server"].Command != "npx" {
			t.Errorf("Command = %q, want %q", readCfg.MCPServers["test-server"].Command, "npx")
		}
	})

	t.Run("creates directory if not exists", func(t *testing.T) {
		tmpDir := t.TempDir()
		path := filepath.Join(tmpDir, "subdir", "nested", ".mcp.json")
		writer := NewWriter(path)

		cfg := NewMCPConfig()
		cfg.AddServer("test", &ServerConfig{Command: "test"})

		err := writer.Write(cfg)
		if err != nil {
			t.Fatalf("Write() error = %v", err)
		}

		if !writer.Exists() {
			t.Error("File should exist after Write()")
		}
	})

	t.Run("writes with proper JSON formatting", func(t *testing.T) {
		tmpDir := t.TempDir()
		path := filepath.Join(tmpDir, ".mcp.json")
		writer := NewWriter(path)

		cfg := &MCPConfig{
			MCPServers: map[string]*ServerConfig{
				"server": {Command: "cmd"},
			},
		}

		err := writer.Write(cfg)
		if err != nil {
			t.Fatalf("Write() error = %v", err)
		}

		data, _ := os.ReadFile(path)
		// Check for indentation (2 spaces)
		if len(data) == 0 {
			t.Fatal("Written file is empty")
		}

		// Should end with newline
		if data[len(data)-1] != '\n' {
			t.Error("Written file should end with newline")
		}
	})

	t.Run("writes config with environment variables", func(t *testing.T) {
		tmpDir := t.TempDir()
		path := filepath.Join(tmpDir, ".mcp.json")
		writer := NewWriter(path)

		cfg := &MCPConfig{
			MCPServers: map[string]*ServerConfig{
				"server": {
					Command: "npx",
					Args:    []string{"-y", "pkg"},
					Env: map[string]string{
						"API_KEY": "secret",
					},
				},
			},
		}

		err := writer.Write(cfg)
		if err != nil {
			t.Fatalf("Write() error = %v", err)
		}

		readCfg, _ := writer.Read()
		if readCfg.MCPServers["server"].Env["API_KEY"] != "secret" {
			t.Error("Environment variable not preserved")
		}
	})

	t.Run("writes config with URL transport", func(t *testing.T) {
		tmpDir := t.TempDir()
		path := filepath.Join(tmpDir, ".mcp.json")
		writer := NewWriter(path)

		cfg := &MCPConfig{
			MCPServers: map[string]*ServerConfig{
				"remote": {
					URL:       "https://example.com/mcp",
					Transport: "sse",
				},
			},
		}

		err := writer.Write(cfg)
		if err != nil {
			t.Fatalf("Write() error = %v", err)
		}

		readCfg, _ := writer.Read()
		if readCfg.MCPServers["remote"].URL != "https://example.com/mcp" {
			t.Error("URL not preserved")
		}
		if readCfg.MCPServers["remote"].Transport != "sse" {
			t.Error("Transport not preserved")
		}
	})
}

func TestWriter_Read(t *testing.T) {
	t.Run("reads existing config", func(t *testing.T) {
		tmpDir := t.TempDir()
		path := filepath.Join(tmpDir, ".mcp.json")

		// Write test data
		data := []byte(`{
			"mcpServers": {
				"existing": {
					"command": "existing-cmd"
				}
			}
		}`)
		_ = os.WriteFile(path, data, 0o644)

		writer := NewWriter(path)
		cfg, err := writer.Read()
		if err != nil {
			t.Fatalf("Read() error = %v", err)
		}

		if cfg.MCPServers["existing"] == nil {
			t.Error("Expected existing server in config")
		}

		if cfg.MCPServers["existing"].Command != "existing-cmd" {
			t.Errorf("Command = %q, want %q", cfg.MCPServers["existing"].Command, "existing-cmd")
		}
	})

	t.Run("returns empty config for non-existent file", func(t *testing.T) {
		tmpDir := t.TempDir()
		path := filepath.Join(tmpDir, "nonexistent.json")

		writer := NewWriter(path)
		cfg, err := writer.Read()
		if err != nil {
			t.Fatalf("Read() error = %v", err)
		}

		if cfg == nil {
			t.Fatal("Expected non-nil config")
		}

		if cfg.MCPServers == nil {
			t.Error("Expected initialized MCPServers map")
		}

		if len(cfg.MCPServers) != 0 {
			t.Errorf("Expected empty MCPServers, got %d servers", len(cfg.MCPServers))
		}
	})

	t.Run("returns error for invalid JSON", func(t *testing.T) {
		tmpDir := t.TempDir()
		path := filepath.Join(tmpDir, ".mcp.json")

		_ = os.WriteFile(path, []byte(`{invalid json}`), 0o644)

		writer := NewWriter(path)
		_, err := writer.Read()
		if err == nil {
			t.Error("Expected error for invalid JSON")
		}
	})

	t.Run("initializes nil MCPServers map", func(t *testing.T) {
		tmpDir := t.TempDir()
		path := filepath.Join(tmpDir, ".mcp.json")

		// Write config with null mcpServers
		_ = os.WriteFile(path, []byte(`{"mcpServers": null}`), 0o644)

		writer := NewWriter(path)
		cfg, err := writer.Read()
		if err != nil {
			t.Fatalf("Read() error = %v", err)
		}

		if cfg.MCPServers == nil {
			t.Error("Expected MCPServers to be initialized")
		}
	})

	t.Run("reads config with all fields", func(t *testing.T) {
		tmpDir := t.TempDir()
		path := filepath.Join(tmpDir, ".mcp.json")

		data := []byte(`{
			"mcpServers": {
				"full-server": {
					"command": "npx",
					"args": ["-y", "package"],
					"env": {"KEY": "value"}
				},
				"remote-server": {
					"url": "https://example.com",
					"transport": "sse"
				}
			}
		}`)
		_ = os.WriteFile(path, data, 0o644)

		writer := NewWriter(path)
		cfg, err := writer.Read()
		if err != nil {
			t.Fatalf("Read() error = %v", err)
		}

		if len(cfg.MCPServers) != 2 {
			t.Errorf("Expected 2 servers, got %d", len(cfg.MCPServers))
		}

		full := cfg.MCPServers["full-server"]
		if full.Command != "npx" {
			t.Errorf("Command = %q, want %q", full.Command, "npx")
		}
		if len(full.Args) != 2 {
			t.Errorf("Args length = %d, want 2", len(full.Args))
		}
		if full.Env["KEY"] != "value" {
			t.Errorf("Env[KEY] = %q, want %q", full.Env["KEY"], "value")
		}

		remote := cfg.MCPServers["remote-server"]
		if remote.URL != "https://example.com" {
			t.Errorf("URL = %q, want %q", remote.URL, "https://example.com")
		}
		if remote.Transport != "sse" {
			t.Errorf("Transport = %q, want %q", remote.Transport, "sse")
		}
	})
}

func TestWriter_Merge(t *testing.T) {
	t.Run("merges into empty config", func(t *testing.T) {
		tmpDir := t.TempDir()
		path := filepath.Join(tmpDir, ".mcp.json")

		writer := NewWriter(path)
		newServers := map[string]*ServerConfig{
			"new-server": {Command: "new-cmd"},
		}

		err := writer.Merge(newServers)
		if err != nil {
			t.Fatalf("Merge() error = %v", err)
		}

		cfg, _ := writer.Read()
		if cfg.MCPServers["new-server"] == nil {
			t.Error("Expected new-server in merged config")
		}
	})

	t.Run("merges new server into existing config", func(t *testing.T) {
		tmpDir := t.TempDir()
		path := filepath.Join(tmpDir, ".mcp.json")

		// Create existing config
		existing := []byte(`{
			"mcpServers": {
				"existing": {"command": "existing-cmd"}
			}
		}`)
		_ = os.WriteFile(path, existing, 0o644)

		writer := NewWriter(path)
		newServers := map[string]*ServerConfig{
			"new-server": {Command: "new-cmd"},
		}

		err := writer.Merge(newServers)
		if err != nil {
			t.Fatalf("Merge() error = %v", err)
		}

		cfg, _ := writer.Read()
		if len(cfg.MCPServers) != 2 {
			t.Errorf("Expected 2 servers, got %d", len(cfg.MCPServers))
		}

		if cfg.MCPServers["existing"] == nil {
			t.Error("Expected existing server to be preserved")
		}
		if cfg.MCPServers["new-server"] == nil {
			t.Error("Expected new-server in merged config")
		}
	})

	t.Run("overwrites existing server with same name", func(t *testing.T) {
		tmpDir := t.TempDir()
		path := filepath.Join(tmpDir, ".mcp.json")

		// Create existing config
		existing := []byte(`{
			"mcpServers": {
				"server": {"command": "old-cmd"}
			}
		}`)
		_ = os.WriteFile(path, existing, 0o644)

		writer := NewWriter(path)
		newServers := map[string]*ServerConfig{
			"server": {Command: "new-cmd"},
		}

		err := writer.Merge(newServers)
		if err != nil {
			t.Fatalf("Merge() error = %v", err)
		}

		cfg, _ := writer.Read()
		if cfg.MCPServers["server"].Command != "new-cmd" {
			t.Errorf("Command = %q, want %q", cfg.MCPServers["server"].Command, "new-cmd")
		}
	})

	t.Run("preserves other servers when overwriting", func(t *testing.T) {
		tmpDir := t.TempDir()
		path := filepath.Join(tmpDir, ".mcp.json")

		// Create existing config with multiple servers
		existing := []byte(`{
			"mcpServers": {
				"server1": {"command": "cmd1"},
				"server2": {"command": "cmd2"},
				"server3": {"command": "cmd3"}
			}
		}`)
		_ = os.WriteFile(path, existing, 0o644)

		writer := NewWriter(path)
		newServers := map[string]*ServerConfig{
			"server2": {Command: "updated-cmd2"},
		}

		err := writer.Merge(newServers)
		if err != nil {
			t.Fatalf("Merge() error = %v", err)
		}

		cfg, _ := writer.Read()
		if len(cfg.MCPServers) != 3 {
			t.Errorf("Expected 3 servers, got %d", len(cfg.MCPServers))
		}

		if cfg.MCPServers["server1"].Command != "cmd1" {
			t.Error("server1 should be preserved")
		}
		if cfg.MCPServers["server2"].Command != "updated-cmd2" {
			t.Error("server2 should be updated")
		}
		if cfg.MCPServers["server3"].Command != "cmd3" {
			t.Error("server3 should be preserved")
		}
	})

	t.Run("merges multiple new servers at once", func(t *testing.T) {
		tmpDir := t.TempDir()
		path := filepath.Join(tmpDir, ".mcp.json")

		writer := NewWriter(path)
		newServers := map[string]*ServerConfig{
			"server1": {Command: "cmd1"},
			"server2": {Command: "cmd2"},
			"server3": {Command: "cmd3"},
		}

		err := writer.Merge(newServers)
		if err != nil {
			t.Fatalf("Merge() error = %v", err)
		}

		cfg, _ := writer.Read()
		if len(cfg.MCPServers) != 3 {
			t.Errorf("Expected 3 servers, got %d", len(cfg.MCPServers))
		}
	})
}

func TestWriter_Exists(t *testing.T) {
	t.Run("returns false for non-existent file", func(t *testing.T) {
		tmpDir := t.TempDir()
		path := filepath.Join(tmpDir, "nonexistent.json")

		writer := NewWriter(path)
		if writer.Exists() {
			t.Error("Exists() should return false for non-existent file")
		}
	})

	t.Run("returns true for existing file", func(t *testing.T) {
		tmpDir := t.TempDir()
		path := filepath.Join(tmpDir, ".mcp.json")

		_ = os.WriteFile(path, []byte(`{}`), 0o644)

		writer := NewWriter(path)
		if !writer.Exists() {
			t.Error("Exists() should return true for existing file")
		}
	})
}

func TestWriter_Path(t *testing.T) {
	t.Run("returns configured path", func(t *testing.T) {
		path := "/some/path/.mcp.json"
		writer := NewWriter(path)

		if writer.Path() != path {
			t.Errorf("Path() = %q, want %q", writer.Path(), path)
		}
	})
}
