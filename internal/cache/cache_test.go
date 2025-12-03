package cache

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"mcpc/internal/registry"
)

// setupTestCache creates a cache with a temp directory and returns cleanup function
func setupTestCache(t *testing.T, ttl time.Duration) (*Cache, func()) {
	t.Helper()
	tmpDir := t.TempDir()

	// Override XDG_CACHE_HOME for testing
	oldEnv := os.Getenv("XDG_CACHE_HOME")
	_ = os.Setenv("XDG_CACHE_HOME", tmpDir)

	cache, err := NewCache(ttl)
	if err != nil {
		t.Fatalf("NewCache() error = %v", err)
	}

	cleanup := func() {
		_ = os.Setenv("XDG_CACHE_HOME", oldEnv)
	}

	return cache, cleanup
}

func TestNewCache(t *testing.T) {
	t.Run("creates cache with TTL", func(t *testing.T) {
		cache, cleanup := setupTestCache(t, time.Hour)
		defer cleanup()

		if cache.TTL() != time.Hour {
			t.Errorf("TTL() = %v, want %v", cache.TTL(), time.Hour)
		}
	})

	t.Run("creates cache directory", func(t *testing.T) {
		tmpDir := t.TempDir()
		_ = os.Setenv("XDG_CACHE_HOME", tmpDir)
		defer func() { _ = os.Setenv("XDG_CACHE_HOME", "") }()

		_, err := NewCache(time.Hour)
		if err != nil {
			t.Fatalf("NewCache() error = %v", err)
		}

		mcpcDir := filepath.Join(tmpDir, "mcpc")
		if _, err := os.Stat(mcpcDir); os.IsNotExist(err) {
			t.Error("Expected mcpc cache directory to be created")
		}
	})
}

func TestCache_SetAndGet(t *testing.T) {
	t.Run("stores and retrieves servers", func(t *testing.T) {
		cache, cleanup := setupTestCache(t, time.Hour)
		defer cleanup()

		servers := []registry.Server{
			{ID: "server1", Name: "Server 1"},
			{ID: "server2", Name: "Server 2"},
		}

		err := cache.Set(servers)
		if err != nil {
			t.Fatalf("Set() error = %v", err)
		}

		got, valid, err := cache.Get()
		if err != nil {
			t.Fatalf("Get() error = %v", err)
		}

		if !valid {
			t.Error("Get() valid = false, want true")
		}

		if len(got) != 2 {
			t.Errorf("Got %d servers, want 2", len(got))
		}

		if got[0].ID != "server1" {
			t.Errorf("First server ID = %q, want %q", got[0].ID, "server1")
		}
	})

	t.Run("returns not valid for non-existent cache", func(t *testing.T) {
		cache, cleanup := setupTestCache(t, time.Hour)
		defer cleanup()

		_, valid, err := cache.Get()
		if err != nil {
			t.Fatalf("Get() error = %v", err)
		}

		if valid {
			t.Error("Get() valid = true for non-existent cache, want false")
		}
	})

	t.Run("returns not valid for expired cache", func(t *testing.T) {
		cache, cleanup := setupTestCache(t, time.Millisecond)
		defer cleanup()

		servers := []registry.Server{{ID: "server1"}}
		_ = cache.Set(servers)

		// Wait for TTL to expire
		time.Sleep(10 * time.Millisecond)

		_, valid, err := cache.Get()
		if err != nil {
			t.Fatalf("Get() error = %v", err)
		}

		if valid {
			t.Error("Get() valid = true for expired cache, want false")
		}
	})

	t.Run("returns error for corrupted cache", func(t *testing.T) {
		cache, cleanup := setupTestCache(t, time.Hour)
		defer cleanup()

		// Write invalid JSON
		_ = os.WriteFile(cache.Path(), []byte(`{invalid`), 0o644)

		_, _, err := cache.Get()
		if err == nil {
			t.Error("Get() expected error for corrupted cache")
		}
	})

	t.Run("preserves server data through cache cycle", func(t *testing.T) {
		cache, cleanup := setupTestCache(t, time.Hour)
		defer cleanup()

		servers := []registry.Server{
			{
				ID:          "io.github.example/server",
				Name:        "example-server",
				Description: "A test server",
				Packages: []registry.Package{
					{
						RegistryType: "npm",
						Identifier:   "@example/server",
					},
				},
			},
		}

		_ = cache.Set(servers)
		got, _, _ := cache.Get()

		if got[0].ID != servers[0].ID {
			t.Error("ID not preserved")
		}
		if got[0].Name != servers[0].Name {
			t.Error("Name not preserved")
		}
		if got[0].Description != servers[0].Description {
			t.Error("Description not preserved")
		}
		if len(got[0].Packages) != 1 {
			t.Error("Packages not preserved")
		}
	})
}

func TestCache_Clear(t *testing.T) {
	t.Run("removes cache file", func(t *testing.T) {
		cache, cleanup := setupTestCache(t, time.Hour)
		defer cleanup()

		// Create cache
		_ = cache.Set([]registry.Server{{ID: "server1"}})

		// Verify it exists
		if _, err := os.Stat(cache.Path()); os.IsNotExist(err) {
			t.Fatal("Cache file should exist before Clear()")
		}

		err := cache.Clear()
		if err != nil {
			t.Fatalf("Clear() error = %v", err)
		}

		// Verify it's gone
		if _, err := os.Stat(cache.Path()); !os.IsNotExist(err) {
			t.Error("Cache file should not exist after Clear()")
		}
	})

	t.Run("does not error for non-existent cache", func(t *testing.T) {
		cache, cleanup := setupTestCache(t, time.Hour)
		defer cleanup()

		err := cache.Clear()
		if err != nil {
			t.Errorf("Clear() error = %v, want nil for non-existent cache", err)
		}
	})

	t.Run("get returns not valid after clear", func(t *testing.T) {
		cache, cleanup := setupTestCache(t, time.Hour)
		defer cleanup()

		_ = cache.Set([]registry.Server{{ID: "server1"}})
		_ = cache.Clear()

		_, valid, _ := cache.Get()
		if valid {
			t.Error("Get() valid = true after Clear(), want false")
		}
	})
}

func TestCache_Info(t *testing.T) {
	t.Run("returns info for non-existent cache", func(t *testing.T) {
		cache, cleanup := setupTestCache(t, time.Hour)
		defer cleanup()

		info, err := cache.Info()
		if err != nil {
			t.Fatalf("Info() error = %v", err)
		}

		if info.Exists {
			t.Error("Exists = true, want false")
		}

		if info.Path != cache.Path() {
			t.Errorf("Path = %q, want %q", info.Path, cache.Path())
		}

		if info.TTL != time.Hour.String() {
			t.Errorf("TTL = %q, want %q", info.TTL, time.Hour.String())
		}
	})

	t.Run("returns info for existing cache", func(t *testing.T) {
		cache, cleanup := setupTestCache(t, time.Hour)
		defer cleanup()

		servers := []registry.Server{
			{ID: "server1"},
			{ID: "server2"},
			{ID: "server3"},
		}
		_ = cache.Set(servers)

		info, err := cache.Info()
		if err != nil {
			t.Fatalf("Info() error = %v", err)
		}

		if !info.Exists {
			t.Error("Exists = false, want true")
		}

		if info.Size == 0 {
			t.Error("Size should be > 0")
		}

		if info.ServerCount != 3 {
			t.Errorf("ServerCount = %d, want 3", info.ServerCount)
		}

		if info.Expired {
			t.Error("Expired = true, want false for fresh cache")
		}

		if info.Timestamp.IsZero() {
			t.Error("Timestamp should not be zero")
		}
	})

	t.Run("reports expired cache", func(t *testing.T) {
		cache, cleanup := setupTestCache(t, time.Millisecond)
		defer cleanup()

		_ = cache.Set([]registry.Server{{ID: "server1"}})
		time.Sleep(10 * time.Millisecond)

		info, err := cache.Info()
		if err != nil {
			t.Fatalf("Info() error = %v", err)
		}

		if !info.Expired {
			t.Error("Expired = false, want true for expired cache")
		}
	})

	t.Run("handles corrupted cache gracefully", func(t *testing.T) {
		cache, cleanup := setupTestCache(t, time.Hour)
		defer cleanup()

		// Write invalid JSON
		_ = os.WriteFile(cache.Path(), []byte(`{invalid json`), 0o644)

		info, err := cache.Info()
		if err != nil {
			t.Fatalf("Info() error = %v", err)
		}

		// Should still return basic file info
		if !info.Exists {
			t.Error("Exists = false, want true")
		}

		// Server count should be 0 for corrupted cache
		if info.ServerCount != 0 {
			t.Errorf("ServerCount = %d, want 0 for corrupted cache", info.ServerCount)
		}
	})
}

func TestCache_Path(t *testing.T) {
	cache, cleanup := setupTestCache(t, time.Hour)
	defer cleanup()

	path := cache.Path()
	if path == "" {
		t.Error("Path() returned empty string")
	}

	if filepath.Base(path) != "registry.json" {
		t.Errorf("Path() basename = %q, want registry.json", filepath.Base(path))
	}
}

func TestCache_TTL(t *testing.T) {
	tests := []struct {
		name string
		ttl  time.Duration
	}{
		{"1 hour", time.Hour},
		{"30 minutes", 30 * time.Minute},
		{"24 hours", 24 * time.Hour},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cache, cleanup := setupTestCache(t, tt.ttl)
			defer cleanup()

			if cache.TTL() != tt.ttl {
				t.Errorf("TTL() = %v, want %v", cache.TTL(), tt.ttl)
			}
		})
	}
}

func TestCacheData_JSONFormat(t *testing.T) {
	t.Run("marshals to expected format", func(t *testing.T) {
		cache, cleanup := setupTestCache(t, time.Hour)
		defer cleanup()

		servers := []registry.Server{{ID: "server1", Name: "Test"}}
		_ = cache.Set(servers)

		data, _ := os.ReadFile(cache.Path())

		var parsed map[string]interface{}
		_ = json.Unmarshal(data, &parsed)

		if _, ok := parsed["timestamp"]; !ok {
			t.Error("Expected timestamp field in cache JSON")
		}

		if _, ok := parsed["servers"]; !ok {
			t.Error("Expected servers field in cache JSON")
		}
	})
}
