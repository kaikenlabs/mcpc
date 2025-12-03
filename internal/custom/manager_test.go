package custom

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// setupTestManager creates a manager with a temp directory for testing
func setupTestManager(t *testing.T) *Manager {
	t.Helper()
	tmpDir := t.TempDir()

	return &Manager{
		configDir: tmpDir,
		filePath:  filepath.Join(tmpDir, "custom_servers.json"),
	}
}

func TestNewManager(t *testing.T) {
	t.Run("creates manager successfully", func(t *testing.T) {
		// Can't easily test NewManager without affecting real config dir
		// but we can verify the Manager struct works correctly
		mgr := setupTestManager(t)

		if mgr.configDir == "" {
			t.Error("configDir should not be empty")
		}

		if mgr.filePath == "" {
			t.Error("filePath should not be empty")
		}

		if filepath.Base(mgr.filePath) != "custom_servers.json" {
			t.Errorf("filePath basename = %q, want custom_servers.json", filepath.Base(mgr.filePath))
		}
	})
}

func TestManager_Save(t *testing.T) {
	t.Run("saves new server", func(t *testing.T) {
		mgr := setupTestManager(t)

		server := NewStdioServer("test-server", "Test description", "my-cmd", []string{"--arg1"}, nil)
		err := mgr.Save(server)
		if err != nil {
			t.Fatalf("Save() error = %v", err)
		}

		// Verify file exists
		if _, err := os.Stat(mgr.filePath); os.IsNotExist(err) {
			t.Error("Server file should exist after Save()")
		}

		// Verify content
		saved, err := mgr.Get("test-server")
		if err != nil {
			t.Fatalf("Get() error = %v", err)
		}
		if saved == nil {
			t.Fatal("Expected saved server to be retrievable")
		}
		if saved.Name != "test-server" {
			t.Errorf("Name = %q, want %q", saved.Name, "test-server")
		}
	})

	t.Run("updates existing server", func(t *testing.T) {
		mgr := setupTestManager(t)

		server1 := NewStdioServer("test-server", "First version", "cmd1", nil, nil)
		_ = mgr.Save(server1)

		server2 := NewStdioServer("test-server", "Second version", "cmd2", nil, nil)
		err := mgr.Save(server2)
		if err != nil {
			t.Fatalf("Save() error = %v", err)
		}

		saved, _ := mgr.Get("test-server")
		if saved.Description != "Second version" {
			t.Errorf("Description = %q, want %q", saved.Description, "Second version")
		}
		if saved.Command != "cmd2" {
			t.Errorf("Command = %q, want %q", saved.Command, "cmd2")
		}
	})

	t.Run("saves multiple servers", func(t *testing.T) {
		mgr := setupTestManager(t)

		_ = mgr.Save(NewStdioServer("server1", "Desc 1", "cmd1", nil, nil))
		_ = mgr.Save(NewStdioServer("server2", "Desc 2", "cmd2", nil, nil))
		_ = mgr.Save(NewRemoteServer("server3", "Desc 3", "https://example.com", "sse", nil))

		servers, err := mgr.List()
		if err != nil {
			t.Fatalf("List() error = %v", err)
		}

		if len(servers) != 3 {
			t.Errorf("Expected 3 servers, got %d", len(servers))
		}
	})

	t.Run("saves server with env vars", func(t *testing.T) {
		mgr := setupTestManager(t)

		env := map[string]string{
			"API_KEY": "secret",
			"DEBUG":   "true",
		}
		server := NewStdioServer("env-server", "With env", "cmd", nil, env)
		_ = mgr.Save(server)

		saved, _ := mgr.Get("env-server")
		if len(saved.Env) != 2 {
			t.Errorf("Expected 2 env vars, got %d", len(saved.Env))
		}
		if saved.Env["API_KEY"] != "secret" {
			t.Error("API_KEY not preserved")
		}
	})
}

func TestManager_Get(t *testing.T) {
	t.Run("returns existing server", func(t *testing.T) {
		mgr := setupTestManager(t)

		original := NewStdioServer("test-server", "Test description", "cmd", []string{"arg1", "arg2"}, nil)
		_ = mgr.Save(original)

		got, err := mgr.Get("test-server")
		if err != nil {
			t.Fatalf("Get() error = %v", err)
		}

		if got == nil {
			t.Fatal("Expected server, got nil")
		}

		if got.Name != original.Name {
			t.Errorf("Name = %q, want %q", got.Name, original.Name)
		}
		if got.Description != original.Description {
			t.Errorf("Description = %q, want %q", got.Description, original.Description)
		}
		if got.Command != original.Command {
			t.Errorf("Command = %q, want %q", got.Command, original.Command)
		}
		if len(got.Args) != len(original.Args) {
			t.Errorf("Args length = %d, want %d", len(got.Args), len(original.Args))
		}
	})

	t.Run("returns nil for non-existent server", func(t *testing.T) {
		mgr := setupTestManager(t)

		got, err := mgr.Get("non-existent")
		if err != nil {
			t.Fatalf("Get() error = %v", err)
		}

		if got != nil {
			t.Error("Expected nil for non-existent server")
		}
	})

	t.Run("returns remote server correctly", func(t *testing.T) {
		mgr := setupTestManager(t)

		original := NewRemoteServer("remote-server", "Remote desc", "https://example.com/mcp", "sse", nil)
		_ = mgr.Save(original)

		got, err := mgr.Get("remote-server")
		if err != nil {
			t.Fatalf("Get() error = %v", err)
		}

		if got.Type != "remote" {
			t.Errorf("Type = %q, want %q", got.Type, "remote")
		}
		if got.URL != "https://example.com/mcp" {
			t.Errorf("URL = %q, want %q", got.URL, "https://example.com/mcp")
		}
		if got.Transport != "sse" {
			t.Errorf("Transport = %q, want %q", got.Transport, "sse")
		}
	})
}

func TestManager_GetOriginal(t *testing.T) {
	t.Run("returns existing server", func(t *testing.T) {
		mgr := setupTestManager(t)

		_ = mgr.Save(NewStdioServer("test", "Desc", "cmd", nil, nil))

		got := mgr.GetOriginal("test")
		if got == nil {
			t.Fatal("Expected server, got nil")
		}
		if got.Name != "test" {
			t.Errorf("Name = %q, want %q", got.Name, "test")
		}
	})

	t.Run("returns nil for non-existent server", func(t *testing.T) {
		mgr := setupTestManager(t)

		got := mgr.GetOriginal("non-existent")
		if got != nil {
			t.Error("Expected nil for non-existent server")
		}
	})
}

func TestManager_List(t *testing.T) {
	t.Run("returns empty list when no servers", func(t *testing.T) {
		mgr := setupTestManager(t)

		servers, err := mgr.List()
		if err != nil {
			t.Fatalf("List() error = %v", err)
		}

		if len(servers) != 0 {
			t.Errorf("Expected 0 servers, got %d", len(servers))
		}
	})

	t.Run("returns all servers", func(t *testing.T) {
		mgr := setupTestManager(t)

		_ = mgr.Save(NewStdioServer("server1", "Desc 1", "cmd1", nil, nil))
		_ = mgr.Save(NewStdioServer("server2", "Desc 2", "cmd2", nil, nil))
		_ = mgr.Save(NewRemoteServer("server3", "Desc 3", "https://example.com", "http", nil))

		servers, err := mgr.List()
		if err != nil {
			t.Fatalf("List() error = %v", err)
		}

		if len(servers) != 3 {
			t.Errorf("Expected 3 servers, got %d", len(servers))
		}
	})

	t.Run("returns error for corrupted file", func(t *testing.T) {
		mgr := setupTestManager(t)

		// Write invalid JSON
		_ = os.WriteFile(mgr.filePath, []byte(`{invalid json`), 0o644)

		_, err := mgr.List()
		if err == nil {
			t.Error("Expected error for corrupted file")
		}
	})
}

func TestManager_Delete(t *testing.T) {
	t.Run("deletes existing server", func(t *testing.T) {
		mgr := setupTestManager(t)

		_ = mgr.Save(NewStdioServer("to-delete", "Desc", "cmd", nil, nil))

		err := mgr.Delete("to-delete")
		if err != nil {
			t.Fatalf("Delete() error = %v", err)
		}

		if mgr.Exists("to-delete") {
			t.Error("Server should not exist after Delete()")
		}
	})

	t.Run("preserves other servers when deleting", func(t *testing.T) {
		mgr := setupTestManager(t)

		_ = mgr.Save(NewStdioServer("server1", "Desc 1", "cmd1", nil, nil))
		_ = mgr.Save(NewStdioServer("server2", "Desc 2", "cmd2", nil, nil))
		_ = mgr.Save(NewStdioServer("server3", "Desc 3", "cmd3", nil, nil))

		_ = mgr.Delete("server2")

		servers, _ := mgr.List()
		if len(servers) != 2 {
			t.Errorf("Expected 2 servers, got %d", len(servers))
		}

		if !mgr.Exists("server1") {
			t.Error("server1 should still exist")
		}
		if mgr.Exists("server2") {
			t.Error("server2 should be deleted")
		}
		if !mgr.Exists("server3") {
			t.Error("server3 should still exist")
		}
	})

	t.Run("does not error for non-existent server", func(t *testing.T) {
		mgr := setupTestManager(t)

		err := mgr.Delete("non-existent")
		if err != nil {
			t.Errorf("Delete() error = %v, expected nil for non-existent server", err)
		}
	})
}

func TestManager_Exists(t *testing.T) {
	t.Run("returns false for non-existent server", func(t *testing.T) {
		mgr := setupTestManager(t)

		if mgr.Exists("non-existent") {
			t.Error("Exists() = true, want false")
		}
	})

	t.Run("returns true for existing server", func(t *testing.T) {
		mgr := setupTestManager(t)

		_ = mgr.Save(NewStdioServer("exists", "Desc", "cmd", nil, nil))

		if !mgr.Exists("exists") {
			t.Error("Exists() = false, want true")
		}
	})
}

func TestNewStdioServer(t *testing.T) {
	t.Run("creates stdio server with all fields", func(t *testing.T) {
		env := map[string]string{"KEY": "value"}
		args := []string{"--flag", "value"}

		server := NewStdioServer("test", "Test desc", "my-command", args, env)

		if server.Name != "test" {
			t.Errorf("Name = %q, want %q", server.Name, "test")
		}
		if server.Description != "Test desc" {
			t.Errorf("Description = %q, want %q", server.Description, "Test desc")
		}
		if server.Type != "stdio" {
			t.Errorf("Type = %q, want %q", server.Type, "stdio")
		}
		if server.Command != "my-command" {
			t.Errorf("Command = %q, want %q", server.Command, "my-command")
		}
		if len(server.Args) != 2 {
			t.Errorf("Args length = %d, want 2", len(server.Args))
		}
		if server.Args[0] != "--flag" {
			t.Errorf("Args[0] = %q, want %q", server.Args[0], "--flag")
		}
		if server.Env["KEY"] != "value" {
			t.Errorf("Env[KEY] = %q, want %q", server.Env["KEY"], "value")
		}
	})

	t.Run("handles nil args and env", func(t *testing.T) {
		server := NewStdioServer("test", "Desc", "cmd", nil, nil)

		if server.Args != nil {
			t.Error("Args should be nil")
		}
		if server.Env != nil {
			t.Error("Env should be nil")
		}
	})
}

func TestNewRemoteServer(t *testing.T) {
	t.Run("creates remote server with all fields", func(t *testing.T) {
		env := map[string]string{"TOKEN": "secret"}

		server := NewRemoteServer("remote", "Remote desc", "https://example.com/mcp", "sse", env)

		if server.Name != "remote" {
			t.Errorf("Name = %q, want %q", server.Name, "remote")
		}
		if server.Description != "Remote desc" {
			t.Errorf("Description = %q, want %q", server.Description, "Remote desc")
		}
		if server.Type != "remote" {
			t.Errorf("Type = %q, want %q", server.Type, "remote")
		}
		if server.URL != "https://example.com/mcp" {
			t.Errorf("URL = %q, want %q", server.URL, "https://example.com/mcp")
		}
		if server.Transport != "sse" {
			t.Errorf("Transport = %q, want %q", server.Transport, "sse")
		}
		if server.Env["TOKEN"] != "secret" {
			t.Errorf("Env[TOKEN] = %q, want %q", server.Env["TOKEN"], "secret")
		}
	})

	t.Run("creates http transport server", func(t *testing.T) {
		server := NewRemoteServer("http-server", "HTTP server", "https://example.com", "http", nil)

		if server.Transport != "http" {
			t.Errorf("Transport = %q, want %q", server.Transport, "http")
		}
	})

	t.Run("creates streamable-http transport server", func(t *testing.T) {
		server := NewRemoteServer("stream-server", "Stream server", "https://example.com", "streamable-http", nil)

		if server.Transport != "streamable-http" {
			t.Errorf("Transport = %q, want %q", server.Transport, "streamable-http")
		}
	})
}

func TestServer_ToRegistryServer(t *testing.T) {
	t.Run("converts stdio server to registry server", func(t *testing.T) {
		env := map[string]string{"API_KEY": "secret"}
		args := []string{"--config", "test.json"}
		server := NewStdioServer("my-server", "My description", "/usr/bin/server", args, env)

		reg := server.ToRegistryServer()

		if reg.ID != "custom:my-server" {
			t.Errorf("ID = %q, want %q", reg.ID, "custom:my-server")
		}
		if reg.Name != "my-server" {
			t.Errorf("Name = %q, want %q", reg.Name, "my-server")
		}
		if reg.Title != "my-server" {
			t.Errorf("Title = %q, want %q", reg.Title, "my-server")
		}
		if reg.Description != "My description" {
			t.Errorf("Description = %q, want %q", reg.Description, "My description")
		}
		if reg.Version != "custom" {
			t.Errorf("Version = %q, want %q", reg.Version, "custom")
		}
		if !reg.IsLatest {
			t.Error("IsLatest should be true")
		}
		if len(reg.Packages) != 1 {
			t.Fatalf("Expected 1 package, got %d", len(reg.Packages))
		}

		pkg := reg.Packages[0]
		if pkg.RegistryType != "custom" {
			t.Errorf("Package RegistryType = %q, want %q", pkg.RegistryType, "custom")
		}
		if pkg.Identifier != "/usr/bin/server" {
			t.Errorf("Package Identifier = %q, want %q", pkg.Identifier, "/usr/bin/server")
		}
		if pkg.Transport.Type != "stdio" {
			t.Errorf("Package Transport Type = %q, want %q", pkg.Transport.Type, "stdio")
		}
		if len(pkg.EnvironmentVariables) != 1 {
			t.Errorf("Expected 1 env var, got %d", len(pkg.EnvironmentVariables))
		}
		if len(pkg.PackageArguments) != 2 {
			t.Errorf("Expected 2 package args, got %d", len(pkg.PackageArguments))
		}
	})

	t.Run("converts remote server to registry server", func(t *testing.T) {
		server := NewRemoteServer("remote-server", "Remote desc", "https://example.com/mcp", "sse", nil)

		reg := server.ToRegistryServer()

		if reg.ID != "custom:remote-server" {
			t.Errorf("ID = %q, want %q", reg.ID, "custom:remote-server")
		}
		if len(reg.Remotes) != 1 {
			t.Fatalf("Expected 1 remote, got %d", len(reg.Remotes))
		}

		remote := reg.Remotes[0]
		if remote.Type != "sse" {
			t.Errorf("Remote Type = %q, want %q", remote.Type, "sse")
		}
		if remote.URL != "https://example.com/mcp" {
			t.Errorf("Remote URL = %q, want %q", remote.URL, "https://example.com/mcp")
		}
	})

	t.Run("stdio server has no remotes", func(t *testing.T) {
		server := NewStdioServer("stdio", "Desc", "cmd", nil, nil)
		reg := server.ToRegistryServer()

		if len(reg.Remotes) != 0 {
			t.Errorf("Expected 0 remotes, got %d", len(reg.Remotes))
		}
	})

	t.Run("remote server has no packages", func(t *testing.T) {
		server := NewRemoteServer("remote", "Desc", "https://example.com", "http", nil)
		reg := server.ToRegistryServer()

		if len(reg.Packages) != 0 {
			t.Errorf("Expected 0 packages, got %d", len(reg.Packages))
		}
	})
}

func TestManager_JSONFormat(t *testing.T) {
	t.Run("saves as JSON array", func(t *testing.T) {
		mgr := setupTestManager(t)

		_ = mgr.Save(NewStdioServer("server1", "Desc", "cmd", nil, nil))

		data, err := os.ReadFile(mgr.filePath)
		if err != nil {
			t.Fatalf("Failed to read file: %v", err)
		}

		var servers []interface{}
		if err := json.Unmarshal(data, &servers); err != nil {
			t.Fatalf("Failed to parse JSON: %v", err)
		}

		if len(servers) != 1 {
			t.Errorf("Expected 1 server in array, got %d", len(servers))
		}
	})

	t.Run("preserves all fields in JSON", func(t *testing.T) {
		mgr := setupTestManager(t)

		env := map[string]string{"KEY": "value"}
		args := []string{"--flag"}
		_ = mgr.Save(NewStdioServer("full-server", "Full description", "my-command", args, env))

		data, _ := os.ReadFile(mgr.filePath)

		var servers []map[string]interface{}
		_ = json.Unmarshal(data, &servers)

		s := servers[0]
		if s["name"] != "full-server" {
			t.Error("name not preserved")
		}
		if s["description"] != "Full description" {
			t.Error("description not preserved")
		}
		if s["type"] != "stdio" {
			t.Error("type not preserved")
		}
		if s["command"] != "my-command" {
			t.Error("command not preserved")
		}
	})
}
